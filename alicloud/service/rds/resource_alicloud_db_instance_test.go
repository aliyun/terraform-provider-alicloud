package rds_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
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

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rds"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"

	"github.com/PaesslerAG/jsonpath"
	util "github.com/alibabacloud-go/tea-utils/service"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/gocty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

// collection-order: bypass template_id_list -- pre-existing TypeList; this whole-product package migration moves files without changing schema, CRUD or list order semantics
func init() {
	resource.AddTestSweepers("alicloud_db_instance", &resource.Sweeper{
		Name: "alicloud_db_instance",
		F:    testSweepDBInstances,
	})
}

/*
"ssl_connection_string" There may be issues with circular dependencies, which cannot be tested in the case
"server_key","server_cert","ssl_certificate","ssl_password","tde_certificate","tde_private_key","tde_password","tde_db_name" These two parameters need to be generated offline and cannot be generated in online tests
*/

func testSweepDBInstances(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		// The data source documentation example names its instance "terraform-example".
		"terraform-example",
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
		if !sweep.SweepAll() {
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

func TestAccAliCloudRdsDBInstance_Mysql_8_0(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	connectionStringPrefix := tfacctest.RandString(8) + "rm"
	connectionStringPrefixSecond := tfacctest.RandString(8) + "rm"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceConfigDependence)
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
					"instance_type":            "mysql.n1e.small.1",
					"instance_storage":         "20",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"db_instance_storage_type": "cloud_ssd",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"db_is_ignore_case":        "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "MySQL",
						"engine_version":             "8.0",
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
						"instance_name":              name,
						"auto_upgrade_minor_version": "Auto",
						"db_instance_storage_type":   "cloud_ssd",
						"resource_group_id":          acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_param_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"sql_collector_status":     "Enabled",
					"ssl_connection_string":    "",
					"db_instance_storage_type": "cloud_essd",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_storage_type": "cloud_essd",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_storage": "25",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_storage": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "mysql.n2e.medium.1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "db_is_ignore_case"},
			},
			// test default port and there should not changes
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3306",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3306",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3333",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3333",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_string_prefix": connectionStringPrefix,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_string_prefix": connectionStringPrefix,
					}),
				),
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
					"instance_name": "${var.name}" + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "update",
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
					resource.ComposeTestCheckFunc(testAccCheckSecurityIpExists("alicloud_db_instance.default", ips)),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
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
					"instance_type":              "mysql.n1e.small.1",
					"instance_storage":           "60",
					"db_instance_storage_type":   "cloud_essd",
					"instance_name":              "${var.name}",
					"monitoring_period":          "60",
					"instance_charge_type":       "Postpaid",
					"security_group_ids":         []string{},
					"auto_upgrade_minor_version": "Manual",
					"parameters": []interface{}{
						map[string]interface{}{
							"name":  "delayed_insert_timeout",
							"value": "70",
						},
					},
					"encryption_key":           "${alicloud_kms_key.default.id}",
					"port":                     "3306",
					"connection_string_prefix": connectionStringPrefixSecond,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "MySQL",
						"engine_version":             "8.0",
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
						"db_instance_storage_type":   "cloud_essd",
						"instance_name":              name,
						"monitoring_period":          "60",
						"zone_id":                    acctest.CHECKSET,
						"instance_charge_type":       "Postpaid",
						"connection_string":          acctest.CHECKSET,
						"port":                       "3306",
						"connection_string_prefix":   connectionStringPrefixSecond,
						"security_group_id":          acctest.CHECKSET,
						"security_group_ids.#":       "0",
						"auto_upgrade_minor_version": "Manual",
						"parameters.#":               "1",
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
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action":       "Open",
					"force_encryption": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action":       "Open",
						"force_encryption": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action":       "Close",
					"force_encryption": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action":       "Close",
						"force_encryption": "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "db_is_ignore_case", "parameters", "encryption_key", "security_group_id", "storage_auto_scale", "storage_threshold", "storage_upper_bound"},
			},
		},
	})
}

func resourceDBInstanceConfigDependenceNetworkEngine(engine, engineVersion, category, storageType string) func(name string) string {
	return func(name string) string {
		return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "%s"
	engine_version = "%s"
	instance_charge_type = "PostPaid"
	category = "%s"
	db_instance_storage_type = "%s"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
	engine = "%s"
	engine_version = "%s"
    category = "%s"
	db_instance_storage_type = "%s"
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
`, name, engine, engineVersion, category, storageType, engine, engineVersion, category, storageType)
	}
}

func resourceDBInstanceIpArraysConfigDependence(engine, engineVersion, category, storageType string) func(name string) string {
	classExpr := "data.alicloud_db_instance_classes.default.instance_classes"
	if engine == "MySQL" {
		classExpr = "[for c in data.alicloud_db_instance_classes.default.instance_classes : c if length(regexall(\"^mysql\\\\.\", c.instance_class)) > 0]"
	}
	return func(name string) string {
		return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default" {
	engine                   = "%s"
	engine_version           = "%s"
	category                 = "%s"
	db_instance_storage_type = "%s"
	instance_charge_type     = "PostPaid"
}
resource "alicloud_vpc" "this" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}
data "alicloud_db_instance_classes" "default" {
  zone_id                  = local.zone_id
	engine                   = "%s"
	engine_version           = "%s"
    category                 = "%s"
	db_instance_storage_type = "%s"
	instance_charge_type     = "PostPaid"
}
resource "alicloud_vswitch" "this" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.this.id
  zone_id      = local.zone_id
  cidr_block   = "172.16.0.0/24"
}
locals {
  supported_zone_ids = data.alicloud_db_zones.default.zones[*].id
  zone_id            = local.supported_zone_ids[0]
  vswitch_id         = alicloud_vswitch.this.id
  ip_array_classes   = %s
}
`, name, engine, engineVersion, category, storageType, engine, engineVersion, category, storageType, classExpr)
	}
}

func resourceDBInstanceIpArraysSQLServerConfigDependence() func(name string) string {
	return func(name string) string {
		return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default" {
  engine = "SQLServer"
  engine_version = "2012_std_ha"
  instance_charge_type = "PostPaid"
  category = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}
resource "alicloud_vpc" "this" {
  vpc_name = var.name
  cidr_block = "172.16.0.0/16"
}
data "alicloud_db_instance_classes" "default" {
  zone_id = data.alicloud_db_zones.default.zones.0.id
  engine = "SQLServer"
  engine_version = "2012_std_ha"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type = "PostPaid"
  category = "HighAvailability"
}
resource "alicloud_vswitch" "this" {
 vswitch_name = var.name
 vpc_id = alicloud_vpc.this.id
 zone_id = data.alicloud_db_zones.default.zones.0.id
 cidr_block = "172.16.0.0/24"
}
locals {
  vswitch_id = alicloud_vswitch.this.id
  zone_id = data.alicloud_db_zones.default.zones.0.id
  ip_array_classes = [for c in data.alicloud_db_instance_classes.default.instance_classes : c if length(regexall("^mssql\\.", c.instance_class)) > 0]
}
`, name)
	}
}

func resourceDBInstanceConfigDependenceNetwork(engineVersion, category, storageType string) func(name string) string {
	return resourceDBInstanceConfigDependenceNetworkEngine("MySQL", engineVersion, category, storageType)
}

func resourceDBInstanceConfigDependence(name string) string {
	return resourceDBInstanceConfigDependenceNetwork("8.0", "Basic", "cloud_essd")(name) + `
data "alicloud_resource_manager_resource_groups" "default" {
	status = "OK"
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_kms_instances" "default" {
}

data "alicloud_kms_service" "default" {
  enable = "On"
}

resource "alicloud_kms_key" "default" {
  description = var.name
  pending_window_in_days  = 7
  status               = "Enabled"
  dkms_instance_id        = data.alicloud_kms_instances.default.ids.0
}
`
}

func resourceDBInstanceConfigDependenceSwitchDBInstanceHA(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "MySQL"
	engine_version = "8.0"
	instance_charge_type = "PrePaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

data "alicloud_db_instances" "default" { 
	name_regex = var.name
}
`, name)
}

func TestAccAliCloudRdsDBInstance_VpcId(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 999999)
	rand2 := tfacctest.RandIntRange(1, 255)
	name := fmt.Sprintf("tftestaccdbcreatemysql%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceHighAvailabilityConfigDependenceVpcId)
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
					"engine":                     "MySQL",
					"engine_version":             "5.7",
					"instance_type":              "rds.mysql.t1.small",
					"instance_storage":           "${data.alicloud_db_instance_classes.default.instance_classes[1].storage_range[0].min}",
					"instance_charge_type":       "Postpaid",
					"instance_name":              "${var.name}",
					"db_instance_storage_type":   "local_ssd",
					"target_minor_version":       "rds_20260228",
					"zone_id":                    "${local.zone_id}",
					"zone_id_slave_a":            "${local.zone_id}",
					"vpc_id":                     "${data.alicloud_vpcs.default.ids.0}",
					"vswitch_id":                 "${local.vswitch_id}",
					"monitoring_period":          "60",
					"sql_collector_status":       "Enabled",
					"sql_collector_config_value": "30",
					"force_restart":              false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "MySQL",
						"engine_version":             "5.7",
						"db_instance_storage_type":   "local_ssd",
						"instance_storage":           acctest.CHECKSET,
						"instance_name":              name,
						"sql_collector_config_value": "30",
						"sql_collector_status":       "Enabled",
						"tde_status":                 acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":         "Enabled",
					"role_arn":           "${data.alicloud_ram_roles.default.roles.0.arn}",
					"tde_encryption_key": "${alicloud_kms_key.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status": "Enabled",
						"role_arn":   acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sql_collector_config_value": "180",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sql_collector_config_value": "180",
					}),
				),
			},
			//UpgradeDBInstanceKernelVersion
			{
				Config: testAccConfig(map[string]interface{}{
					"upgrade_time":         "Immediate",
					"switch_time":          "2020-01-15T00:00:00Z",
					"target_minor_version": "rds_20260228",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_minor_version":            "rds_20260228",
						"target_minor_version_configured": "true",
						"current_minor_version":           acctest.CHECKSET,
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
					"vpc_id":             "${data.alicloud_vpcs.default.ids.0}",
					"vswitch_id":         "${local.vswitch_id}",
					"private_ip_address": fmt.Sprintf("${cidrhost(data.alicloud_vswitches.default.vswitches[0].cidr_block, %d)}", rand2),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "force_restart", "db_is_ignore_case", "tde_status", "role_arn", "tde_encryption_key", "target_minor_version_configured"},
			},
		},
	})
}

func resourceDBInstanceHighAvailabilityConfigDependenceVpcId(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "MySQL"
	engine_version = "5.7"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "local_ssd"
}
data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
	engine = "MySQL"
	engine_version = "5.7"
 	db_instance_storage_type = "local_ssd"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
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
resource "alicloud_ram_policy" "default" {
  policy_name = "${var.name}"
  policy_document = <<EOF
	{
	  "Statement": [
		{
          "Action": [
              "kms:List*",
              "kms:DescribeKey",
              "kms:TagResource",
              "kms:UntagResource"
          ],
          "Resource": [
              "acs:kms:*:*:*"
          ],
          "Effect": "Allow"
      	},
      	{
          "Action": [
              "kms:Encrypt",
              "kms:Decrypt",
              "kms:GenerateDataKey"
          ],
          "Resource": [
              "acs:kms:*:*:*"
          ],
          "Effect": "Allow",
          "Condition": {
              "StringEqualsIgnoreCase": {
                  "kms:tag/acs:rds:instance-encryption": "true"
              }
          }
      	}
	  ],
		"Version": "1"
	}
  EOF
  description = "this is a policy test"
  force = true
}
resource "alicloud_ram_role" "default" {
  name = "${var.name}"
  document = <<EOF
	{
	  "Statement": [
		{
		  "Action": "sts:AssumeRole",
		  "Effect": "Allow",
		  "Principal": {
			"Service": [
			  "rds.aliyuncs.com"
			]
		  }
		}
	  ],
	  "Version": "1"
	}
  EOF
  description = "this is a test"
  force = true
}
resource "alicloud_ram_role_policy_attachment" "default" {
  policy_name = "${alicloud_ram_policy.default.policy_name}"
  role_name = "${alicloud_ram_role.default.name}"
  policy_type = "${alicloud_ram_policy.default.type}"
}
data "alicloud_ram_roles" "default" {
  name_regex = "${alicloud_ram_role_policy_attachment.default.policy_name}"
}
resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_kms_instances" "default" {
}

data "alicloud_kms_service" "default" {
  enable = "On"
}

resource "alicloud_kms_key" "default" {
  description = var.name
  pending_window_in_days  = 7
  status            = "Enabled"
  dkms_instance_id        = data.alicloud_kms_instances.default.ids.0
}


`, name)
}

func TestAccAliCloudRdsDBInstance_Mysql_5_7_HighAvailabilityInstance(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBInstanceConfig_slave_zone"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceHighAvailabilityConfigDependence)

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
					"engine_version":           "5.7",
					"instance_type":            "rds.mysql.t1.small",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[1].storage_range[0].min}",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "local_ssd",
					"zone_id":                  "${local.zone_id}",
					"zone_id_slave_a":          "${local.zone_id}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"security_group_ids":       "${alicloud_security_group.default.*.id}",
					"category":                 "HighAvailability",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MySQL",
						"db_instance_storage_type": "local_ssd",
						"category":                 "HighAvailability",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version": "8.0",
					"effective_time": "Immediate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "8.0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "db_is_ignore_case", "effective_time"},
			},
		},
	})
}

func resourceDBInstanceHighAvailabilityConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "MySQL"
	engine_version = "5.7"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "local_ssd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
	engine = "MySQL"
	engine_version = "5.7"
 	db_instance_storage_type = "local_ssd"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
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

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}
`, name)
}

func TestAccAliCloudRdsDBInstance_SQLServer(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap4)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	connectionStringPrefix := tfacctest.RandString(8) + "rm"
	connectionStringPrefixSecond := tfacctest.RandString(8) + "rm"
	name := "tf-testAccDBInstanceConfig"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceSQLServerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                     "SQLServer",
					"engine_version":             "2012_std_ha",
					"instance_type":              "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":           "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"db_instance_storage_type":   "cloud_essd",
					"instance_charge_type":       "Postpaid",
					"instance_name":              "${var.name}",
					"vswitch_id":                 "${local.vswitch_id}",
					"monitoring_period":          "60",
					"category":                   "HighAvailability",
					"time_zone":                  "China Standard Time",
					"collation":                  "Chinese_PRC_CI_AS",
					"sql_collector_status":       "Enabled",
					"sql_collector_config_value": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "SQLServer",
						"engine_version":             "2012_std_ha",
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
						"db_instance_storage_type":   "cloud_essd",
						"category":                   "HighAvailability",
						"time_zone":                  "China Standard Time",
						"collation":                  "Chinese_PRC_CI_AS",
						"sql_collector_status":       "Enabled",
						"sql_collector_config_value": "30",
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
					"instance_storage": "50",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_storage": "50",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "mssql.x4.medium.s2",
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
					"port": "3306",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3306",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3333",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3333",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_string_prefix": connectionStringPrefix,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_string_prefix": connectionStringPrefix,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeyValueInMaps(ips, "security ip", "security_ips", "10.168.1.12,100.69.7.112"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"collation": "SQL_Latin1_General_CP1_CI_AS",
					"time_zone": "UTC",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"collation": "SQL_Latin1_General_CP1_CI_AS",
						"time_zone": "UTC",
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
						"ssl_action":       "Open",
						"force_encryption": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action":       "Close",
					"force_encryption": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action":       "Close",
						"force_encryption": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sql_collector_status":       "Enabled",
					"sql_collector_config_value": "180",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sql_collector_status":       "Enabled",
						"sql_collector_config_value": "180",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "SQLServer",
					"engine_version":           "2012_std_ha",
					"instance_type":            "mssql.x4.large.s2",
					"instance_storage":         "50",
					"db_instance_storage_type": "cloud_essd",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"security_group_ids":       []string{"${alicloud_security_group.default.0.id}"},
					"monitoring_period":        "300",
					"category":                 "HighAvailability",
					"connection_string_prefix": connectionStringPrefixSecond,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "SQLServer",
						"engine_version":           "2012_std_ha",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         "50",
						"db_instance_storage_type": "cloud_essd",
						"instance_name":            "tf-testAccDBInstanceConfig",
						"monitoring_period":        "300",
						"zone_id":                  acctest.CHECKSET,
						"instance_charge_type":     "Postpaid",
						"connection_string":        acctest.CHECKSET,
						"port":                     acctest.CHECKSET,
						"security_group_id":        acctest.CHECKSET,
						"security_group_ids.#":     "1",
						"category":                 "HighAvailability",
						"connection_string_prefix": connectionStringPrefixSecond,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version": "2016_std_ha",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "2016_std_ha",
					}),
				),
			},
		},
	})
}

func resourceDBInstanceSQLServerConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
  engine = "SQLServer"
  engine_version = "2012_std_ha"
  instance_charge_type = "PostPaid"
  category = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
  zone_id = data.alicloud_db_zones.default.zones.1.id
  engine = "SQLServer"
  engine_version = "2012_std_ha"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type = "PostPaid"
  category = "HighAvailability"
}

resource "alicloud_vpc" "this" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}
resource "alicloud_vswitch" "this" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.this.id
  zone_id      = data.alicloud_db_zones.default.zones.1.id
  cidr_block   = "172.16.0.0/24"
}
locals {
  vswitch_id = alicloud_vswitch.this.id
  zone_id = data.alicloud_db_zones.default.ids[length(data.alicloud_db_zones.default.ids)-1]
}

resource "alicloud_security_group" "default" {
	count = 2
	name   = var.name
	vpc_id = alicloud_vpc.this.id
}
`, name)
}

func TestAccAliCloudRdsDBInstance_SQLServer_AutoUpgradeMinorVersion(t *testing.T) {
	var instance map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap4)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBInstanceSQLServerAutoUpgrade"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceSQLServerAutoUpgradeConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                     "SQLServer",
					"engine_version":             "2012_std_ha",
					"instance_type":              "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":           "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"db_instance_storage_type":   "cloud_essd",
					"instance_charge_type":       "Postpaid",
					"instance_name":              "${var.name}",
					"vswitch_id":                 "${local.vswitch_id}",
					"category":                   "HighAvailability",
					"auto_upgrade_minor_version": "Auto",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "SQLServer",
						"auto_upgrade_minor_version": "Auto",
						"current_minor_version":      acctest.CHECKSET,
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "instance_type", "data.alicloud_db_instance_classes.default", "instance_classes.0.instance_class"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "db_is_ignore_case"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_upgrade_minor_version": "Manual",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_upgrade_minor_version": "Manual",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "db_is_ignore_case"},
			},
		},
	})
}

func resourceDBInstanceSQLServerAutoUpgradeConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
  engine = "SQLServer"
  engine_version = "2012_std_ha"
  instance_charge_type = "PostPaid"
  category = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
  zone_id = data.alicloud_db_zones.default.zones.1.id
  engine = "SQLServer"
  engine_version = "2012_std_ha"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type = "PostPaid"
  category = "HighAvailability"
}

resource "alicloud_vpc" "this" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}
resource "alicloud_vswitch" "this" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.this.id
  zone_id      = data.alicloud_db_zones.default.zones.1.id
  cidr_block   = "172.16.0.0/24"
}
locals {
  vswitch_id = alicloud_vswitch.this.id
}
`, name)
}

func TestAccAliCloudRdsDBInstance_PostgreSQL_12_0(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instancePostgreSQLBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	connectionStringPrefix := tfacctest.RandString(8) + "rm"
	connectionStringPrefixSecond := tfacctest.RandString(8) + "rm"
	name := "tf-testAccDBInstanceConfig"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstancePostgreSQLConfigDependence)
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
					"engine":                     "PostgreSQL",
					"engine_version":             "12.0",
					"instance_type":              "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":           "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"db_instance_storage_type":   "cloud_essd",
					"zone_id":                    "${data.alicloud_db_instance_classes.default.instance_classes[0].zone_ids[0].id}",
					"instance_charge_type":       "Postpaid",
					"instance_name":              "${var.name}",
					"vswitch_id":                 "${local.vswitch_id}",
					"monitoring_period":          "60",
					"category":                   "HighAvailability",
					"sql_collector_status":       "Enabled",
					"sql_collector_config_value": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "PostgreSQL",
						"engine_version":             "12.0",
						"instance_storage":           acctest.CHECKSET,
						"instance_type":              acctest.CHECKSET,
						"db_instance_storage_type":   "cloud_essd",
						"category":                   "HighAvailability",
						"sql_collector_status":       "Enabled",
						"sql_collector_config_value": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_storage_type": "cloud_essd2",
					"instance_storage":         "500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_storage_type": "cloud_essd2",
						"instance_storage":         "500",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "${data.alicloud_db_instance_classes.default.instance_classes[1].instance_class}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"pg_hba_conf": []interface{}{
						map[string]interface{}{
							"type":        "host",
							"user":        "all",
							"address":     "192.168.126.3",
							"database":    "all",
							"method":      "md5",
							"priority_id": "0",
							"mask":        "0",
							"option":      "ldapbasedn=CN=Users",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"pg_hba_conf.#": "1",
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
					"connection_string_prefix": connectionStringPrefix,
					"babelfish_port":           "1433",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_string_prefix": connectionStringPrefix,
						"babelfish_port":           "1433",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Open",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action": "Open",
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
					testAccCheckKeyValueInMaps(ips, "security ip", "security_ips", "10.168.1.12,100.69.7.112"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sql_collector_status":       "Enabled",
					"sql_collector_config_value": "180",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sql_collector_status":       "Enabled",
						"sql_collector_config_value": "180",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "PostgreSQL",
					"engine_version":           "12.0",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "500",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"security_group_ids":       []string{},
					"monitoring_period":        "60",
					"category":                 "HighAvailability",
					"db_instance_storage_type": "cloud_essd2",
					"connection_string_prefix": connectionStringPrefixSecond,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "PostgreSQL",
						"engine_version":           "12.0",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         acctest.CHECKSET,
						"instance_name":            "tf-testAccDBInstanceConfig",
						"monitoring_period":        "60",
						"zone_id":                  acctest.CHECKSET,
						"instance_charge_type":     "Postpaid",
						"connection_string":        acctest.CHECKSET,
						"port":                     acctest.CHECKSET,
						"security_group_id":        acctest.CHECKSET,
						"security_group_ids.#":     "0",
						"category":                 "HighAvailability",
						"db_instance_storage_type": "cloud_essd2",
						"connection_string_prefix": connectionStringPrefixSecond,
					}),
				),
			},
		},
	})
}

func resourceDBInstancePostgreSQLConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
  	engine               = "PostgreSQL"
  	engine_version       = "12.0"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
  	engine               = "PostgreSQL"
  	engine_version       = "12.0"
 	db_instance_storage_type = "cloud_essd"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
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
  zone_id = data.alicloud_db_zones.default.ids[length(data.alicloud_db_zones.default.ids)-1]
}

resource "alicloud_security_group" "default" {
	count = 2
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_kms_instances" "default" {
}

data "alicloud_kms_service" "default" {
  enable = "On"
}

resource "alicloud_kms_key" "default" {
  description = var.name
  pending_window_in_days  = 7
  status            = "Enabled"
  dkms_instance_id        = data.alicloud_kms_instances.default.ids.0
}

`, name)
}

func TestAccAliCloudRdsDBInstance_PostgreSQL_13_0_SSL(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	manualHATime := time.Now().AddDate(0, 0, 1).Format("2006-01-02T15:04:05Z")
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testaccdbinstanceconfig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstancePostgreSQLSSLConfigDependence)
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
					"engine":                   "PostgreSQL",
					"engine_version":           "13.0",
					"instance_type":            "pg.x2.medium.2c",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"db_instance_storage_type": "cloud_essd",
					"zone_id":                  "${data.alicloud_db_instance_classes.default.instance_classes[0].zone_ids[0].id}",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"db_time_zone":             "America/New_York",
					"connection_string_prefix": "${var.name}",
					"port":                     "5999",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "PostgreSQL",
						"engine_version":           "13.0",
						"instance_storage":         acctest.CHECKSET,
						"instance_type":            acctest.CHECKSET,
						"db_instance_storage_type": "cloud_essd",
						"private_ip_address":       acctest.CHECKSET,
						"db_time_zone":             "America/New_York",
						"deletion_protection":      "false",
						"port":                     "5999",
						"connection_string_prefix": acctest.CHECKSET,
						"instance_name":            acctest.CHECKSET,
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
						"ssl_action":       "Open",
						"force_encryption": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action":       "Close",
					"force_encryption": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action":       "Close",
						"force_encryption": "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "db_is_ignore_case"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_upgrade_minor_version": "Manual",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_upgrade_minor_version": "Manual",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tcp_connection_type": "SHORT",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tcp_connection_type": "SHORT",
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
					"instance_type": "pg.x4.medium.2c",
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
					"security_ips":                   []string{"10.168.1.12", "100.69.7.112"},
					"db_instance_ip_array_name":      "default",
					"security_ip_type":               "IPv4",
					"db_instance_ip_array_attribute": "",
					"whitelist_network_type":         "MIX",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeyValueInMaps(ips, "security ip", "security_ips", "10.168.1.12,100.69.7.112"),
					testAccCheck(map[string]string{
						"db_instance_ip_array_name":      "default",
						"security_ip_type":               "IPv4",
						"whitelist_network_type":         "MIX",
						"db_instance_ip_array_attribute": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port":                     "3333",
					"connection_string_prefix": "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port":                     "3333",
						"connection_string_prefix": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ha_config":      "Manual",
					"manual_ha_time": manualHATime,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ha_config":      "Manual",
						"manual_ha_time": manualHATime,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ha_config": "Auto",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ha_config":      "Auto",
						"manual_ha_time": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Open",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action":      "Open",
						"ca_type":         "aliyun",
						"acl":             "prefer",
						"replication_acl": "prefer",
						"server_cert":     acctest.CHECKSET,
						"server_key":      acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Close",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action":  "Close",
						"ca_type":     "",
						"server_cert": "",
						"server_key":  "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                      "PostgreSQL",
					"engine_version":              "13.0",
					"instance_type":               "pg.x8.medium.2c",
					"instance_storage":            "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min + data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].step}",
					"instance_charge_type":        "Postpaid",
					"instance_name":               "${var.name}",
					"vswitch_id":                  "${local.vswitch_id}",
					"security_group_ids":          []string{},
					"monitoring_period":           "60",
					"ssl_action":                  "Open",
					"ca_type":                     "aliyun",
					"client_ca_enabled":           "1",
					"client_ca_cert":              client_ca_cert,
					"client_crl_enabled":          "1",
					"client_cert_revocation_list": client_cert_revocation_list,
					"acl":                         "cert",
					"replication_acl":             "cert",
					"deletion_protection":         "false",
					"auto_upgrade_minor_version":  "Auto",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                      "PostgreSQL",
						"engine_version":              "13.0",
						"instance_type":               acctest.CHECKSET,
						"instance_storage":            acctest.CHECKSET,
						"instance_name":               acctest.CHECKSET,
						"monitoring_period":           "60",
						"zone_id":                     acctest.CHECKSET,
						"instance_charge_type":        "Postpaid",
						"connection_string":           acctest.CHECKSET,
						"port":                        acctest.CHECKSET,
						"security_group_id":           acctest.CHECKSET,
						"security_group_ids.#":        "0",
						"ssl_action":                  "Open",
						"ca_type":                     "aliyun",
						"client_ca_enabled":           "1",
						"client_ca_cert":              client_ca_cert2,
						"client_crl_enabled":          "1",
						"client_cert_revocation_list": client_cert_revocation_list2,
						"acl":                         "cert",
						"replication_acl":             "cert",
						"server_cert":                 acctest.CHECKSET,
						"server_key":                  acctest.CHECKSET,
						"deletion_protection":         "false",
						"auto_upgrade_minor_version":  "Auto",
					}),
				),
			},
			{
				// node_id targets a specific HA node and the server
				// certificate pair must be generated offline per the suite
				// notes above; removing the required instance_type stops the
				// plan before the placeholders reach the API.
				Config: testAccConfig(map[string]interface{}{
					"force":         "No",
					"node_id":       "8fi5v8m2s38",
					"server_cert":   "-----BEGIN CERTIFICATE-----tfacc-placeholder-----END CERTIFICATE-----",
					"server_key":    "-----BEGIN PRIVATE KEY-----tfacc-placeholder-----END PRIVATE KEY-----",
					"instance_type": acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				// Restore a destroy-valid config after the preceding ExpectError
				// step: re-add instance_type (Required) and drop the placeholder
				// force/node_id/server_cert/server_key it introduced, so the
				// post-test destroy does not fail with
				// "Missing required argument: instance_type".
				Config: testAccConfig(map[string]interface{}{
					"force":         acctest.REMOVEKEY,
					"node_id":       acctest.REMOVEKEY,
					"server_cert":   acctest.REMOVEKEY,
					"server_key":    acctest.REMOVEKEY,
					"instance_type": "pg.x8.medium.2c",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}
func resourceDBInstancePostgreSQLUpdateDBInstanceSSLConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default"{
  	engine               = "PostgreSQL"
  	engine_version       = "13.0"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
  	engine               = "PostgreSQL"
  	engine_version       = "13.0"
    category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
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
  zone_id = data.alicloud_db_zones.default.ids[length(data.alicloud_db_zones.default.ids)-1]
}
resource "alicloud_security_group" "default" {
	count = 2
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}
`, name)
}

func TestAccAliCloudRdsDBInstance_PostgreSQL_15_0_Babelfish(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}
	connectionStringPrefix := tfacctest.RandString(8) + "rm"
	connectionStringPrefixTwo := tfacctest.RandString(8) + "rm"
	manualHATime := time.Now().AddDate(0, 0, 1).Format("2006-01-02T15:04:05Z")
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBInstanceConfig"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstancePostgreSQLSSLConfigDependence)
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
					"engine":                   "PostgreSQL",
					"engine_version":           "15.0",
					"instance_type":            "pg.x4.large.4c",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"db_instance_storage_type": "cloud_essd",
					"zone_id":                  "${data.alicloud_db_instance_classes.default.instance_classes[0].zone_ids[0].id}",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"db_time_zone":             "America/New_York",
					"connection_string_prefix": connectionStringPrefix,
					"ssl_connection_string":    "",
					"port":                     "5999",
					"babelfish_config": []interface{}{
						map[string]interface{}{
							"babelfish_enabled":    "true",
							"migration_mode":       "single-db",
							"master_username":      "test01",
							"master_user_password": "test_123456",
						},
					},
					"deletion_protection":  "true",
					"released_keep_policy": "Lastest",
					"private_ip_address":   "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "PostgreSQL",
						"engine_version":           "15.0",
						"instance_storage":         acctest.CHECKSET,
						"instance_type":            acctest.CHECKSET,
						"db_instance_storage_type": "cloud_essd",
						"db_time_zone":             "America/New_York",
						"deletion_protection":      "true",
						"port":                     "5999",
						"connection_string_prefix": connectionStringPrefix,
						"babelfish_config.#":       "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tcp_connection_type": "SHORT",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tcp_connection_type": "SHORT",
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
					"security_ips":                   []string{"10.168.1.12", "100.69.7.112"},
					"db_instance_ip_array_name":      "default",
					"security_ip_type":               "IPv4",
					"db_instance_ip_array_attribute": "",
					"whitelist_network_type":         "MIX",
					"fresh_white_list_readins":       "",
					"modify_mode":                    "Cover",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeyValueInMaps(ips, "security ip", "security_ips", "10.168.1.12,100.69.7.112"),
					testAccCheck(map[string]string{
						"db_instance_ip_array_name":      "default",
						"security_ip_type":               "IPv4",
						"whitelist_network_type":         "MIX",
						"db_instance_ip_array_attribute": "",
						"fresh_white_list_readins":       "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port":                     "3333",
					"connection_string_prefix": connectionStringPrefixTwo,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port":                     "3333",
						"connection_string_prefix": connectionStringPrefixTwo,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ha_config":      "Manual",
					"manual_ha_time": manualHATime,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ha_config":      "Manual",
						"manual_ha_time": manualHATime,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ha_config": "Auto",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ha_config":      "Auto",
						"manual_ha_time": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Open",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action":      "Open",
						"ca_type":         "aliyun",
						"acl":             "prefer",
						"replication_acl": "prefer",
						"server_cert":     acctest.CHECKSET,
						"server_key":      acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Close",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action":  "Close",
						"ca_type":     "",
						"server_cert": "",
						"server_key":  "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                      "PostgreSQL",
					"engine_version":              "15.0",
					"instance_storage":            "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min + data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].step}",
					"instance_charge_type":        "Postpaid",
					"instance_name":               "${var.name}",
					"vswitch_id":                  "${local.vswitch_id}",
					"security_group_ids":          []string{},
					"monitoring_period":           "60",
					"ssl_action":                  "Open",
					"ca_type":                     "aliyun",
					"client_ca_enabled":           "1",
					"client_ca_cert":              client_ca_cert,
					"client_crl_enabled":          "1",
					"client_cert_revocation_list": client_cert_revocation_list,
					"acl":                         "cert",
					"replication_acl":             "cert",
					"deletion_protection":         "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                      "PostgreSQL",
						"engine_version":              "15.0",
						"instance_type":               acctest.CHECKSET,
						"instance_storage":            acctest.CHECKSET,
						"instance_name":               "tf-testAccDBInstanceConfig",
						"monitoring_period":           "60",
						"zone_id":                     acctest.CHECKSET,
						"instance_charge_type":        "Postpaid",
						"connection_string":           acctest.CHECKSET,
						"port":                        acctest.CHECKSET,
						"security_group_id":           acctest.CHECKSET,
						"security_group_ids.#":        "0",
						"ssl_action":                  "Open",
						"ca_type":                     "aliyun",
						"client_ca_enabled":           "1",
						"client_ca_cert":              client_ca_cert2,
						"client_crl_enabled":          "1",
						"client_cert_revocation_list": client_cert_revocation_list2,
						"acl":                         "cert",
						"replication_acl":             "cert",
						"server_cert":                 acctest.CHECKSET,
						"server_key":                  acctest.CHECKSET,
						"deletion_protection":         "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"released_keep_policy": "None",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"released_keep_policy": "None",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"target_minor_version": "rds_postgres_1500_20991231_babelfish",
				}),
				ExpectError: regexp.MustCompile("InvalidMinorVersion|InvalidMinorVerison|IncorrectMinorVersion"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"target_minor_version": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_minor_version":            acctest.CHECKSET,
						"target_minor_version_configured": "false",
						"current_minor_version":           acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"force_restart", "db_is_ignore_case", "fresh_white_list_readins", "released_keep_policy",
					"client_ca_enabled", "client_crl_enabled", "db_instance_ip_array_name", "encryption_key", "security_group_id", "modify_mode", "security_ip_type",
					"whitelist_network_type", "babelfish_config.2289427611.babelfish_enabled", "babelfish_config.2289427611.master_user_password", "babelfish_config.2289427611.master_username",
					"babelfish_config.2289427611.migration_mode"},
			},
		},
	})
}

const client_ca_cert = `-----BEGIN CERTIFICATE-----\nMIIC+TCCAeGgAwIBAgIJAKfv52qIKAi7MA0GCSqGSIb3DQEBCwUAMBMxETAPBgNV\nBAMMCHJvb3QtY2ExMB4XDTIxMDQyMzA3Mjk1M1oXDTMxMDQyMTA3Mjk1M1owEzER\nMA8GA1UEAwwIcm9vdC1jYTEwggEiMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIB\nAQCyCXrZgqdge6oSji+URDXN0pMWnq4D8doP8quz09shN9TU4iqtyX+Bw+uYOoNF\ndNL4W09p8ykca3RzZghXdbHvtSZy5oCe1rup0xaATAgejDZKBi32ogLXdlA5UMyi\nc0OqIQpOZ+OmeMEVEZP7wsbDy7jS2v59d5OI4tnH2V2SDoWlI/7F9QOq36ER0UqY\nnnjJGnOsTDVeSy4ZXHMT0pXvSSLHsMMhzSJa6t3CiOuAeAW43zIS9tag0yvJI1v7\nxKSJTLs9O5V/h+oD9xofQ4kb4kOdStB2KpDteNfJWJoJYdvRMO+g1u6c2ovlc7KR\nrJPX2ZMJh14q99gPt6Dd+beVAgMBAAGjUDBOMB0GA1UdDgQWBBTDGEb5Aj6SI7hM\nC+AJa3YTNLdDrTAfBgNVHSMEGDAWgBTDGEb5Aj6SI7hMC+AJa3YTNLdDrTAMBgNV\nHRMEBTADAQH/MA0GCSqGSIb3DQEBCwUAA4IBAQAXWXp6H4bAMZZN6b/rmuxvn4XP\n8p/7NN7BgPQSvQ24U5n8Lo2X8yXYZ4Si/NfWBitAqHceTk6rYTFhODG8CykiduHh\nowfhSjlMj9MGVw3j6I7crBuQ8clUGpy0mUNWJ9ObIdEMaVT+S1Jwk88Byf5FEBxO\nZLg+hg4NQh9qspFAtnhprU9LbcpVtQFY6uyCPs6OEOpPWF1Vtcu+ibQdIQV/e1SQ\n3NJ54R3MCfgEb9errFPv/rXscgahSMxW0sDvObAYdeIeiVeBp3wYKKFHeRNFPGT1\njzei5hlUJzGHf9DlgAH/KODvWUY5cvpuMtJY2yLyJv9xHjjyMnZZAOtHZxfR\n-----END CERTIFICATE-----`
const client_ca_cert2 = "-----BEGIN CERTIFICATE-----\nMIIC+TCCAeGgAwIBAgIJAKfv52qIKAi7MA0GCSqGSIb3DQEBCwUAMBMxETAPBgNV\nBAMMCHJvb3QtY2ExMB4XDTIxMDQyMzA3Mjk1M1oXDTMxMDQyMTA3Mjk1M1owEzER\nMA8GA1UEAwwIcm9vdC1jYTEwggEiMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIB\nAQCyCXrZgqdge6oSji+URDXN0pMWnq4D8doP8quz09shN9TU4iqtyX+Bw+uYOoNF\ndNL4W09p8ykca3RzZghXdbHvtSZy5oCe1rup0xaATAgejDZKBi32ogLXdlA5UMyi\nc0OqIQpOZ+OmeMEVEZP7wsbDy7jS2v59d5OI4tnH2V2SDoWlI/7F9QOq36ER0UqY\nnnjJGnOsTDVeSy4ZXHMT0pXvSSLHsMMhzSJa6t3CiOuAeAW43zIS9tag0yvJI1v7\nxKSJTLs9O5V/h+oD9xofQ4kb4kOdStB2KpDteNfJWJoJYdvRMO+g1u6c2ovlc7KR\nrJPX2ZMJh14q99gPt6Dd+beVAgMBAAGjUDBOMB0GA1UdDgQWBBTDGEb5Aj6SI7hM\nC+AJa3YTNLdDrTAfBgNVHSMEGDAWgBTDGEb5Aj6SI7hMC+AJa3YTNLdDrTAMBgNV\nHRMEBTADAQH/MA0GCSqGSIb3DQEBCwUAA4IBAQAXWXp6H4bAMZZN6b/rmuxvn4XP\n8p/7NN7BgPQSvQ24U5n8Lo2X8yXYZ4Si/NfWBitAqHceTk6rYTFhODG8CykiduHh\nowfhSjlMj9MGVw3j6I7crBuQ8clUGpy0mUNWJ9ObIdEMaVT+S1Jwk88Byf5FEBxO\nZLg+hg4NQh9qspFAtnhprU9LbcpVtQFY6uyCPs6OEOpPWF1Vtcu+ibQdIQV/e1SQ\n3NJ54R3MCfgEb9errFPv/rXscgahSMxW0sDvObAYdeIeiVeBp3wYKKFHeRNFPGT1\njzei5hlUJzGHf9DlgAH/KODvWUY5cvpuMtJY2yLyJv9xHjjyMnZZAOtHZxfR\n-----END CERTIFICATE-----"
const client_cert_revocation_list = `-----BEGIN X509 CRL-----\nMIIBpzCBkAIBATANBgkqhkiG9w0BAQsFADATMREwDwYDVQQDDAhyb290LWNhMRcN\nMjEwNDI5MDYwODMyWhcNMjEwNTI5MDYwODMyWjA4MBoCCQCG3wQwiFfYbRcNMjEw\nNDIzMTE0MTI4WjAaAgkAht8EMIhX2G8XDTIxMDQyOTA2MDc1N1qgDzANMAsGA1Ud\nFAQEAgIQATANBgkqhkiG9w0BAQsFAAOCAQEAq/M+t0zWLZzqw0T23rZsOhjd2/7+\nu1aHAW5jtjWU+lY4UxGqRsjUTJZnOiSq1w7CWhGxanyjtY/hmSeO6hGMuCmini8f\nNEq/jRvfeS7yJieFucnW4JFmz1HbqSr2S1uXRuHB1ziTRtGm3Epe0qynKm6O4L4q\nCIIqba1gye6H4BmEHaQIi4fplN7buWoeC5Ae9EdxRr3+59P4qJhHD4JGller8/QS\n3m1g75AHJO1dxvAEWy8DrrbP5SrqrsP8mmoNVIHXzCQPGEMnA1sG84365krwR+GC\noi1eBKozVqfnyLRA1C/ZY+dtt3I6zocA2Lt2+JX47VsbXApGgAPVIpKN6A==\n-----END X509 CRL-----`
const client_cert_revocation_list2 = "-----BEGIN X509 CRL-----\nMIIBpzCBkAIBATANBgkqhkiG9w0BAQsFADATMREwDwYDVQQDDAhyb290LWNhMRcN\nMjEwNDI5MDYwODMyWhcNMjEwNTI5MDYwODMyWjA4MBoCCQCG3wQwiFfYbRcNMjEw\nNDIzMTE0MTI4WjAaAgkAht8EMIhX2G8XDTIxMDQyOTA2MDc1N1qgDzANMAsGA1Ud\nFAQEAgIQATANBgkqhkiG9w0BAQsFAAOCAQEAq/M+t0zWLZzqw0T23rZsOhjd2/7+\nu1aHAW5jtjWU+lY4UxGqRsjUTJZnOiSq1w7CWhGxanyjtY/hmSeO6hGMuCmini8f\nNEq/jRvfeS7yJieFucnW4JFmz1HbqSr2S1uXRuHB1ziTRtGm3Epe0qynKm6O4L4q\nCIIqba1gye6H4BmEHaQIi4fplN7buWoeC5Ae9EdxRr3+59P4qJhHD4JGller8/QS\n3m1g75AHJO1dxvAEWy8DrrbP5SrqrsP8mmoNVIHXzCQPGEMnA1sG84365krwR+GC\noi1eBKozVqfnyLRA1C/ZY+dtt3I6zocA2Lt2+JX47VsbXApGgAPVIpKN6A==\n-----END X509 CRL-----"

func resourceDBInstancePostgreSQLSSLConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default"{
  	engine               = "PostgreSQL"
  	engine_version       = "15.0"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
  	engine               = "PostgreSQL"
  	engine_version       = "15.0"
    category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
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
  zone_id = data.alicloud_db_zones.default.ids[length(data.alicloud_db_zones.default.ids)-1]
}

resource "alicloud_security_group" "default" {
	count = 2
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}
`, name)
}
func TestAccAliCloudRdsDBInstance_MariaDB_10_3(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap4)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	connectionStringPrefix := tfacctest.RandString(8) + "rm"
	connectionStringPrefixSecond := tfacctest.RandString(8) + "rm"
	name := "tf-testAccDBInstanceConfig"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceMariaDBDependence)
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
					"engine":                   "MariaDB",
					"engine_version":           "10.3",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"db_instance_storage_type": "cloud_essd",
					"zone_id":                  "${data.alicloud_db_instance_classes.default.instance_classes[0].zone_ids[0].id}",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MariaDB",
						"engine_version":           "10.3",
						"instance_storage":         acctest.CHECKSET,
						"instance_type":            acctest.CHECKSET,
						"db_instance_storage_type": "cloud_essd",
						"monitoring_period":        "300",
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
					"port": "3306",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3306",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3333",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3333",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_string_prefix": connectionStringPrefix,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_string_prefix": connectionStringPrefix,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Open",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action": "Open",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "${data.alicloud_db_instance_classes.default.instance_classes[1].instance_class}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeyValueInMaps(ips, "security ip", "security_ips", "10.168.1.12,100.69.7.112"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MariaDB",
					"engine_version":           "10.3",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min + data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].step}",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"security_group_ids":       []string{},
					"connection_string_prefix": connectionStringPrefixSecond,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MariaDB",
						"engine_version":           "10.3",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         acctest.CHECKSET,
						"instance_name":            "tf-testAccDBInstanceConfig",
						"monitoring_period":        "300",
						"zone_id":                  acctest.CHECKSET,
						"instance_charge_type":     "Postpaid",
						"connection_string":        acctest.CHECKSET,
						"port":                     acctest.CHECKSET,
						"security_group_id":        acctest.CHECKSET,
						"security_group_ids.#":     "0",
						"connection_string_prefix": connectionStringPrefixSecond,
					}),
				),
			},
		},
	})
}

func resourceDBInstanceMariaDBDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
  	engine               = "MariaDB"
  	engine_version       = "10.3"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
	db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
  	engine               = "MariaDB"
  	engine_version       = "10.3"
    category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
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
  zone_id = data.alicloud_db_zones.default.ids[length(data.alicloud_db_zones.default.ids)-1]
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_kms_instances" "default" {
}

data "alicloud_kms_service" "default" {
  enable = "On"
}

resource "alicloud_kms_key" "default" {
  description            = var.name
  pending_window_in_days = 7
  status                 = "Enabled"
  dkms_instance_id       = data.alicloud_kms_instances.default.ids.0
}
`, name)
}

// Unknown current resource exists
func TestAccAliCloudRdsDBInstance_Mysql_8_0_MultiAZ(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBInstance_multiAZ"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceMysqlAZConfigDependence)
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
					"instance_type":            "rds.mysql.t1.small",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[1].storage_range[0].min}",
					"zone_id":                  "${data.alicloud_db_instance_classes.default.instance_classes[0].zone_ids[0].id}",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "local_ssd",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MySQL",
						"engine_version":           "8.0",
						"db_instance_storage_type": "local_ssd",
						"instance_storage":         acctest.CHECKSET,
						"zone_id":                  acctest.REGEXMATCH + ".*" + helper.MultiIzSymbol + ".*",
						"instance_name":            "tf-testAccDBInstance_multiAZ",
					}),
				),
			},
		},
	})

}

func TestAccAliCloudRdsDBInstance_Mysql_8_0_PrePaid(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap3)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBInstanceConfig_slave_zone"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceHighAvailabilityConfigDependence1)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "rds.mysql.s1.small",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[1].storage_range[0].min}",
					"instance_charge_type":     "Prepaid",
					"period":                   "1",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "local_ssd",
					"zone_id":                  "${local.zone_id}",
					//"zone_id_slave_a":          "${local.zone_id}",
					//"zone_id_slave_b":          "${local.zone_id}",
					"vswitch_id":         "${local.vswitch_id}",
					"monitoring_period":  "60",
					"security_group_ids": "${alicloud_security_group.default.*.id}",
					"encryption_key":     "${alicloud_kms_key.default.id}",
					"security_ips":       []string{"10.168.1.12", "100.69.7.112"},
					"db_time_zone":       "America/New_York",
					"resource_group_id":  "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeyValueInMaps(ips, "security ip", "security_ips", "10.168.1.12,100.69.7.112"),
					testAccCheck(map[string]string{
						"engine":                   "MySQL",
						"engine_version":           "8.0",
						"db_instance_storage_type": "local_ssd",
						"instance_storage":         acctest.CHECKSET,
						"db_time_zone":             "America/New_York",
						"resource_group_id":        acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "encryption_key", "db_is_ignore_case"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":        "true",
					"auto_renew_period": "1",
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
					"auto_renew": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":        "false",
						"auto_renew_period": "1", // not 0: Read skips Duration=0 when auto-renew disabled (IntBetween 1-12)
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "Postpaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "Postpaid",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudRdsDBInstance_Mysql_8_0_PrePaidForceDelete(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap3)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBInstanceConfigForceDelete"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceHighAvailabilityConfigDependence1)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "rds.mysql.s1.small",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[1].storage_range[0].min}",
					"instance_charge_type":     "Prepaid",
					"period":                   "1",
					"force_delete":             "true",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "local_ssd",
					"zone_id":                  "${local.zone_id}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"security_group_ids":       "${alicloud_security_group.default.*.id}",
					"security_ips":             []string{"10.168.1.12", "100.69.7.112"},
					"db_time_zone":             "America/New_York",
					"resource_group_id":        "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":               "MySQL",
						"engine_version":       "8.0",
						"instance_charge_type": "Prepaid",
						"force_delete":         "true",
						"instance_name":        "tf-testAccDBInstanceConfigForceDelete",
						"instance_storage":     acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "force_delete", "encryption_key", "db_is_ignore_case"},
			},
		},
	})
}

func TestAccAliCloudRdsDBInstance_Mysql_8_0_Cluster(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap6)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := "tf-testAccDBInstanceConfig_Cluster"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceHighAvailabilityConfigDependence2)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "mysql.x2.medium.xc",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[1].storage_range[0].min}",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "cloud_essd",
					"zone_id":                  "${local.zone_id}",
					"zone_id_slave_a":          "${local.zone_id}",
					"zone_id_slave_b":          "${local.zone_id}",
					"vswitch_id":               "${local.vswitch_id}",
					"security_ips":             []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MySQL",
						"engine_version":           "8.0",
						"db_instance_storage_type": "cloud_essd",
						"instance_storage":         acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "encryption_key", "db_is_ignore_case"},
			},
		},
	})
}
func TestAccAliCloudRdsDBInstance_MySQL_8_0_ServerlessBasic(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceServerlessMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	connectionStringPrefix := tfacctest.RandString(8) + "rm"
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testAccDBInstance_MysqlServerlessBasic_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceMysqlServerlessBasicConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.ServerlessSupportRegions)
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"zone_id":                  "${data.alicloud_db_zones.default.ids.1}",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "cloud_essd",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"instance_charge_type":     "Serverless",
					"category":                 "serverless_basic",
					"serverless_config": []interface{}{
						map[string]interface{}{
							"max_capacity": "8",
							"min_capacity": "0.5",
							"auto_pause":   false,
							"switch_force": false,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                           "MySQL",
						"engine_version":                   "8.0",
						"db_instance_storage_type":         "cloud_essd",
						"zone_id":                          acctest.CHECKSET,
						"instance_name":                    acctest.CHECKSET,
						"instance_charge_type":             acctest.CHECKSET,
						"category":                         acctest.CHECKSET,
						"serverless_config.#":              "1",
						"serverless_config.0.max_capacity": "8",
						"serverless_config.0.min_capacity": "0.5",
						"serverless_config.0.auto_pause":   "false",
						"serverless_config.0.switch_force": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"serverless_config": []interface{}{
						map[string]interface{}{
							"max_capacity": "7",
							"min_capacity": "1.5",
							"auto_pause":   true,
							"switch_force": true,
						},
					},
					"instance_type": "${data.alicloud_db_instance_classes.this.instance_classes[0].instance_class}",
					"category":      "serverless_standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"serverless_config.#":              "1",
						"serverless_config.0.max_capacity": "7",
						"serverless_config.0.min_capacity": "1.5",
						"serverless_config.0.auto_pause":   "true",
						"serverless_config.0.switch_force": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.ComposeTestCheckFunc(testAccCheckSecurityIpExists("alicloud_db_instance.default", ips)),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3306",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3306",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3333",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3333",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_string_prefix": connectionStringPrefix,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_string_prefix": connectionStringPrefix,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
		},
	})
}

func resourceDBInstanceMysqlServerlessBasicConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default"{
    engine = "MySQL"
    engine_version = "8.0"
    instance_charge_type = "Serverless"
    category = "serverless_basic"
    db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.ids.1
    engine = "MySQL"
    engine_version = "8.0"
    category = "serverless_basic"
    db_instance_storage_type = "cloud_essd"
    instance_charge_type = "Serverless"
    commodity_code = "rds_serverless_public_cn"
}

data "alicloud_db_instance_classes" "this" {
    zone_id = data.alicloud_db_zones.default.ids.1
    engine = "MySQL"
    engine_version = "8.0"
    category = "serverless_standard"
    db_instance_storage_type = "cloud_essd"
    instance_charge_type = "Serverless"
    commodity_code = "rds_serverless_public_cn"
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.ids.1
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

`, name)
}

func TestAccAliCloudRdsDBInstance_PostgreSQL_14_0_Serverless(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceServerlessMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	connectionStringPrefix := tfacctest.RandString(8) + "rm"
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testAccDBInstance_PostgreSQLServerlessBasic_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstancePostgreSQLServerlessBasicConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.ServerlessSupportRegions)
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "PostgreSQL",
					"engine_version":           "14.0",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"zone_id":                  "${data.alicloud_db_zones.default.ids.1}",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "cloud_essd",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"instance_charge_type":     "Serverless",
					"category":                 "serverless_basic",
					"deletion_protection":      "true",
					"serverless_config": []interface{}{
						map[string]interface{}{
							"max_capacity": "12",
							"min_capacity": "0.5",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                           acctest.CHECKSET,
						"engine_version":                   acctest.CHECKSET,
						"db_instance_storage_type":         acctest.CHECKSET,
						"zone_id":                          acctest.CHECKSET,
						"instance_name":                    acctest.CHECKSET,
						"instance_charge_type":             acctest.CHECKSET,
						"category":                         acctest.CHECKSET,
						"deletion_protection":              "true",
						"serverless_config.#":              "1",
						"serverless_config.0.max_capacity": "12",
						"serverless_config.0.min_capacity": "0.5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"serverless_config": []interface{}{
						map[string]interface{}{
							"max_capacity": "10",
							"min_capacity": "3.5",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"serverless_config.#":              "1",
						"serverless_config.0.max_capacity": "10",
						"serverless_config.0.min_capacity": "3.5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.ComposeTestCheckFunc(testAccCheckSecurityIpExists("alicloud_db_instance.default", ips)),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3306",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3306",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3333",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3333",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_string_prefix": connectionStringPrefix,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_string_prefix": connectionStringPrefix,
					}),
				),
			},
			// ssl_action is ignored for pg serverless
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Open",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Close",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action": "Close",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
		},
	})
}

func resourceDBInstancePostgreSQLServerlessBasicConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default"{
    engine = "PostgreSQL"
    engine_version = "14.0"
    instance_charge_type = "Serverless"
    category = "serverless_basic"
    db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.ids.1
    engine = "PostgreSQL"
    engine_version = "14.0"
    category = "serverless_basic"
    db_instance_storage_type = "cloud_essd"
    instance_charge_type = "Serverless"
    commodity_code = "rds_serverless_public_cn"
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.ids.1
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

`, name)
}

func TestAccAliCloudRdsDBInstanceMySQL_ServerlessStandard(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceServerlessMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testAccDBInstance_MysqlServerlessStandard_%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceMysqlServerlessStandardConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"zone_id":                  "${data.alicloud_db_zones.default.ids.0}",
					"zone_id_slave_a":          "${data.alicloud_db_zones.default.ids.1}",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "cloud_essd",
					"vswitch_id":               "${join(\",\", [data.alicloud_vswitches.vswitche1.ids.0, data.alicloud_vswitches.vswitche2.ids.0])}",
					"instance_charge_type":     "Serverless",
					"category":                 "serverless_standard",
					"serverless_config": []interface{}{
						map[string]interface{}{
							"max_capacity": "8",
							"min_capacity": "0.5",
							"auto_pause":   false,
							"switch_force": false,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                           "MySQL",
						"engine_version":                   "8.0",
						"db_instance_storage_type":         "cloud_essd",
						"zone_id":                          acctest.CHECKSET,
						"instance_name":                    acctest.CHECKSET,
						"instance_charge_type":             acctest.CHECKSET,
						"category":                         acctest.CHECKSET,
						"serverless_config.#":              "1",
						"serverless_config.0.max_capacity": "8",
						"serverless_config.0.min_capacity": "0.5",
						"serverless_config.0.auto_pause":   "false",
						"serverless_config.0.switch_force": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"serverless_config": []interface{}{
						map[string]interface{}{
							"max_capacity": "7",
							"min_capacity": "1.5",
							"auto_pause":   false,
							"switch_force": false,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"serverless_config.#":              "1",
						"serverless_config.0.max_capacity": "7",
						"serverless_config.0.min_capacity": "1.5",
						"serverless_config.0.auto_pause":   "false",
						"serverless_config.0.switch_force": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.ComposeTestCheckFunc(testAccCheckSecurityIpExists("alicloud_db_instance.default", ips)),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
		},
	})
}

func resourceDBInstanceMysqlServerlessStandardConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default"{
    engine = "MySQL"
    engine_version = "8.0"
    instance_charge_type = "Serverless"
    category = "serverless_standard"
    db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.ids.1
    engine = "MySQL"
    engine_version = "8.0"
    category = "serverless_standard"
    db_instance_storage_type = "cloud_essd"
    instance_charge_type = "Serverless"
    commodity_code = "rds_serverless_public_cn"
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "vswitche1" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.ids.0
}
data "alicloud_vswitches" "vswitche2" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.ids.1
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

`, name)
}

func TestAccAliCloudRdsDBInstance_SQLServer_2019_ServerlessHA(t *testing.T) {
	var instance map[string]interface{}
	var ips []map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceServerlessMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testAccDBInstance_MssqlServerlessHA_%d", rand)
	connectionStringPrefix := tfacctest.RandString(8) + "rm"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceMssqlServerlessHAConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.RDSInstanceClassesSupportRegions)
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "SQLServer",
					"engine_version":           "2019_std_sl",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"zone_id":                  "${data.alicloud_db_zones.default.ids.0}",
					"zone_id_slave_a":          "${data.alicloud_db_zones.default.ids.1}",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "cloud_essd",
					"vswitch_id":               "${join(\",\", [alicloud_vswitch.vswitche1.id, alicloud_vswitch.vswitche2.id])}",
					"instance_charge_type":     "Serverless",
					"category":                 "serverless_ha",
					"serverless_config": []interface{}{
						map[string]interface{}{
							"max_capacity": "8",
							"min_capacity": "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                           acctest.CHECKSET,
						"engine_version":                   acctest.CHECKSET,
						"db_instance_storage_type":         acctest.CHECKSET,
						"zone_id":                          acctest.CHECKSET,
						"instance_name":                    acctest.CHECKSET,
						"instance_charge_type":             acctest.CHECKSET,
						"category":                         acctest.CHECKSET,
						"serverless_config.#":              "1",
						"serverless_config.0.max_capacity": "8",
						"serverless_config.0.min_capacity": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"serverless_config": []interface{}{
						map[string]interface{}{
							"max_capacity": "6",
							"min_capacity": "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"serverless_config.#":              "1",
						"serverless_config.0.max_capacity": "6",
						"serverless_config.0.min_capacity": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.12", "100.69.7.112"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.ComposeTestCheckFunc(testAccCheckSecurityIpExists("alicloud_db_instance.default", ips)),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_group_ids": "${alicloud_security_group.default.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_group_id":    acctest.CHECKSET,
						"security_group_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3306",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3306",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3333",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3333",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_string_prefix": connectionStringPrefix,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_string_prefix": connectionStringPrefix,
					}),
				),
			},
			// ssl_action is ignored for SQLServer
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action":      "Open",
					"ssl_certificate": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.pfx",
					"ssl_password":    "123456",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_action": "Close",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_action": "Close",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_db_name":     "test01",
					"tde_password":    "cMr2O6BnU3XFMlHu86/DHbOlbGFgo5prUrGCbcARI/E=",
					"tde_private_key": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.pvk",
					"tde_certificate": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.cer",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_db_name":     "test01",
						"tde_password":    "cMr2O6BnU3XFMlHu86/DHbOlbGFgo5prUrGCbcARI/E=",
						"tde_private_key": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.pvk",
						"tde_certificate": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.cer",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_db_name":     "test02",
					"tde_password":    "cMr2O6BnU3XFMlHu86/DHbOlbGFgo5prUrGCbcARI/E=",
					"tde_private_key": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.pvk",
					"tde_certificate": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.cer",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_db_name":     "test02",
						"tde_password":    "cMr2O6BnU3XFMlHu86/DHbOlbGFgo5prUrGCbcARI/E=",
						"tde_private_key": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.pvk",
						"tde_certificate": "oss-cn-beijing.aliyuncs.com:sjcbeijing:rdsTest.cer",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
		},
	})
}

func dbInstanceTDEModeConverged(response map[string]interface{}, expectedMode string, managedCertificateRequest bool) (bool, error) {
	status, _ := response["TDEStatus"].(string)
	mode, hasMode := response["TDEMode"]
	if hasMode && mode != nil && mode != "Unknown" && mode != expectedMode {
		return false, fmt.Errorf("has TDEMode %v, expected %s", mode, expectedMode)
	}
	if status != "Enabled" {
		return false, nil
	}
	if hasMode && mode == expectedMode {
		return true, nil
	}
	return expectedMode == "Aliyun_Generate_Key" && managedCertificateRequest && (!hasMode || mode == nil), nil
}

func testAccCheckDBInstanceTDEMode(resourceId, expectedMode string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		instance, ok := state.RootModule().Resources[resourceId]
		if !ok || instance.Primary == nil {
			return fmt.Errorf("SQL Server instance %q is absent from state", resourceId)
		}
		service := rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
		deadline := time.Now().Add(2 * time.Minute)
		for {
			response, err := service.DescribeRdsTDEInfo(instance.Primary.ID)
			if err != nil {
				return err
			}
			managedCertificateRequest := instance.Primary.Attributes["tde_certificate"] == "" &&
				instance.Primary.Attributes["tde_private_key"] == "" &&
				instance.Primary.Attributes["tde_password"] == ""
			converged, err := dbInstanceTDEModeConverged(response, expectedMode, managedCertificateRequest)
			if err != nil {
				return fmt.Errorf("SQL Server instance %s %w", instance.Primary.ID, err)
			}
			if converged {
				return nil
			}
			if time.Now().After(deadline) {
				status, _ := response["TDEStatus"].(string)
				mode := response["TDEMode"]
				return fmt.Errorf("SQL Server instance %s TDE did not converge to Enabled with TDEMode %s; last TDEStatus was %s and TDEMode was %v", instance.Primary.ID, expectedMode, status, mode)
			}
			time.Sleep(2 * time.Second)
		}
	}
}

func TestUnitAliCloudDBInstanceTDEModeConverged(t *testing.T) {
	tests := []struct {
		name                      string
		response                  map[string]interface{}
		managedCertificateRequest bool
		want                      bool
		wantError                 string
	}{
		{
			name:     "expected mode enabled",
			response: map[string]interface{}{"TDEStatus": "Enabled", "TDEMode": "Aliyun_Generate_Key"},
			want:     true,
		},
		{
			name:     "missing mode without managed request waits",
			response: map[string]interface{}{"TDEStatus": "Enabled"},
		},
		{
			name:     "null mode without managed request waits",
			response: map[string]interface{}{"TDEStatus": "Enabled", "TDEMode": nil},
		},
		{
			name:                      "missing mode with managed request converges",
			response:                  map[string]interface{}{"TDEStatus": "Enabled"},
			managedCertificateRequest: true,
			want:                      true,
		},
		{
			name:                      "null mode with managed request converges",
			response:                  map[string]interface{}{"TDEStatus": "Enabled", "TDEMode": nil},
			managedCertificateRequest: true,
			want:                      true,
		},
		{
			name:                      "unknown mode with managed request waits",
			response:                  map[string]interface{}{"TDEStatus": "Enabled", "TDEMode": "Unknown"},
			managedCertificateRequest: true,
		},
		{
			name:                      "different mode with managed request fails",
			response:                  map[string]interface{}{"TDEStatus": "Enabled", "TDEMode": "Customer_Provided_Key"},
			managedCertificateRequest: true,
			wantError:                 "Customer_Provided_Key",
		},
		{
			name:                      "disabled instance with managed request waits",
			response:                  map[string]interface{}{"TDEStatus": "Disabled"},
			managedCertificateRequest: true,
		},
		{
			name:     "expected mode still disabled waits",
			response: map[string]interface{}{"TDEStatus": "Disabled", "TDEMode": "Aliyun_Generate_Key"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dbInstanceTDEModeConverged(tt.response, "Aliyun_Generate_Key", tt.managedCertificateRequest)
			assert.Equal(t, tt.want, got)
			if tt.wantError == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantError)
			}
		})
	}
}

func TestAccAliCloudRdsDBInstance_SQLServerTDECloudCertificate(t *testing.T) {
	testAccAliCloudRdsDBInstanceSQLServerTDECloudCertificate(t, "2019_std_ha", "HighAvailability")
}

func TestAccAliCloudRdsDBInstance_SQLServerTDECloudCertificate2019Enterprise(t *testing.T) {
	testAccAliCloudRdsDBInstanceSQLServerTDECloudCertificate(t, "2019_ent", "AlwaysOn")
}

func TestAccAliCloudRdsDBInstance_SQLServerTDECloudCertificate2022Standard(t *testing.T) {
	testAccAliCloudRdsDBInstanceSQLServerTDECloudCertificate(t, "2022_std_ha", "HighAvailability")
}

func TestAccAliCloudRdsDBInstance_SQLServerTDECloudCertificate2022Enterprise(t *testing.T) {
	testAccAliCloudRdsDBInstanceSQLServerTDECloudCertificate(t, "2022_ent", "AlwaysOn")
}

func TestAccAliCloudRdsDBInstance_SQLServerTDECloudCertificate2025Standard(t *testing.T) {
	testAccAliCloudRdsDBInstanceSQLServerTDECloudCertificate(t, "2025_std", "HighAvailability")
}

func TestAccAliCloudRdsDBInstance_SQLServerTDECloudCertificate2025Enterprise(t *testing.T) {
	testAccAliCloudRdsDBInstanceSQLServerTDECloudCertificate(t, "2025_ent", "AlwaysOn")
}

func testAccAliCloudRdsDBInstanceSQLServerTDECloudCertificate(t *testing.T, engineVersion, category string) {
	// Keep the provider request/response trace in the remote task log so the
	// acceptance evidence can show the exact TDE wire calls.
	t.Setenv("DEBUG", "terraform")
	var instance map[string]interface{}

	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{})
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testacc-tde-%d", rand)
	secondName := name + "2"
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string {
		return resourceDBInstanceMssqlServerTDEConfigDependence(name, engineVersion, category)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.RDSInstanceClassesSupportRegions)
		},

		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "SQLServer",
					"engine_version":           engineVersion,
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"db_instance_storage_type": "cloud_essd",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${local.vswitch_id}",
					"monitoring_period":        "60",
					"category":                 category,
					"time_zone":                "China Standard Time",
					"collation":                "Chinese_PRC_CI_AS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "SQLServer",
						"engine_version":           engineVersion,
						"instance_type":            acctest.CHECKSET,
						"db_instance_storage_type": "cloud_essd",
						"instance_charge_type":     "Postpaid",
						"category":                 category,
						"instance_name":            name,
						"time_zone":                "China Standard Time",
						"collation":                "Chinese_PRC_CI_AS",
					}),
					resource.TestCheckResourceAttr("alicloud_db_database.default", "data_base_name", name),
					resource.TestCheckResourceAttr("alicloud_db_database.second", "data_base_name", secondName),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_encryption_key": "key-not-supported-for-sql-server",
				}),
				Check: testAccCheck(map[string]string{
					"tde_encryption_key": "key-not-supported-for-sql-server",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				// Enable TDE with only a database name after the target database exists.
				Config: testAccConfig(map[string]interface{}{
					"tde_db_name":        "${var.name}",
					"tde_encryption_key": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":         "Enabled",
						"tde_db_name":        name,
						"tde_encryption_key": acctest.REMOVEKEY,
					}),
					testAccCheckDBInstanceTDEMode(resourceId, "Aliyun_Generate_Key"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_db_name": name + "," + secondName,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":  "Enabled",
						"tde_db_name": name + "," + secondName,
					}),
					testAccCheckDBInstanceTDEMode(resourceId, "Aliyun_Generate_Key"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_db_name": secondName,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":  "Enabled",
						"tde_db_name": secondName,
					}),
					testAccCheckDBInstanceTDEMode(resourceId, "Aliyun_Generate_Key"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_db_name": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":  "Disabled",
						"tde_db_name": "",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				// Enable TDE the Alibaba Cloud managed certificate way: tde_db_name only,
				// without tde_certificate, tde_private_key and tde_password.
				Config: testAccConfig(map[string]interface{}{
					"tde_db_name": "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":  "Enabled",
						"tde_db_name": name,
					}),
					testAccCheckDBInstanceTDEMode(resourceId, "Aliyun_Generate_Key"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":  "Enabled",
					"tde_db_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":  "Enabled",
						"tde_db_name": name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":  "Enabled",
						"tde_db_name": name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":  "Enabled",
					"tde_db_name": acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("tde_db_name must contain at least one database name when enabling SQL Server TDE"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":  "Disabled",
					"tde_db_name": name,
				}),
				ExpectError: regexp.MustCompile("tde_db_name must be removed when disabling SQL Server TDE"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":  acctest.REMOVEKEY,
					"tde_db_name": ", ,",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":  "Disabled",
						"tde_db_name": "",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":  "Disabled",
					"tde_db_name": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":  "Disabled",
						"tde_db_name": "",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"tde_encryption_key"},
			},
		},
	})
}

func resourceDBInstanceMssqlServerTDEConfigDependence(name, engineVersion, category string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default" {
	engine                   = "SQLServer"
	engine_version           = "%s"
	instance_charge_type     = "PostPaid"
	category                 = "%s"
	db_instance_storage_type = "cloud_essd"
}

locals {
	zone_id = coalesce(
		one([for zone in data.alicloud_db_zones.default.zones : zone.id if zone.id == "cn-hangzhou-b"]),
		sort(data.alicloud_db_zones.default.ids)[0],
	)
}

data "alicloud_db_instance_classes" "default" {
	zone_id                  = local.zone_id
	engine                   = "SQLServer"
	engine_version           = "%s"
	category                 = "%s"
	db_instance_storage_type = "cloud_essd"
	instance_charge_type     = "PostPaid"
}

resource "alicloud_vpc" "this" {
	vpc_name   = var.name
	cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "this" {
	vswitch_name = var.name
	vpc_id       = alicloud_vpc.this.id
	zone_id      = local.zone_id
	cidr_block   = "172.16.0.0/24"
}

locals {
	vswitch_id = alicloud_vswitch.this.id
}

resource "alicloud_db_database" "default" {
	instance_id    = alicloud_db_instance.default.id
	data_base_name = var.name
	character_set  = "Chinese_PRC_CI_AS"
}

resource "alicloud_db_database" "second" {
	instance_id    = alicloud_db_instance.default.id
	data_base_name = "${var.name}2"
	character_set  = "Chinese_PRC_CI_AS"
}
`, name, engineVersion, category, engineVersion, category)
}

func TestAccAliCloudRdsDBInstance_MysqlTDEKeyRole(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	suffix := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tftestaccmysqltde%d", suffix)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceMySQLTDEConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.RDSInstanceClassesSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"db_instance_storage_type": "cloud_essd",
					"vpc_id":                   "${alicloud_vpc.this.id}",
					"vswitch_id":               "${local.vswitch_id}",
					"category":                 "HighAvailability",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MySQL",
						"engine_version":           "8.0",
						"db_instance_storage_type": "cloud_essd",
						"instance_storage":         acctest.CHECKSET,
						"instance_name":            name,
						"category":                 "HighAvailability",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "force_restart", "db_is_ignore_case", "role_arn"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":         "Enabled",
					"role_arn":           "${data.alicloud_ram_roles.default.roles.0.arn}",
					"tde_encryption_key": "${alicloud_kms_key.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":         "Enabled",
						"role_arn":           acctest.CHECKSET,
						"tde_encryption_key": acctest.CHECKSET,
					}),
					testAccCheckMySQLTDEKey(resourceId, "alicloud_kms_key.default"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "force_restart", "db_is_ignore_case", "role_arn"},
			},
		},
	})
}

func resourceDBInstanceMySQLTDEConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default" {
	engine                   = "MySQL"
	engine_version           = "8.0"
	instance_charge_type     = "PostPaid"
	category                 = "HighAvailability"
	db_instance_storage_type = "cloud_essd"
}

locals {
	zone_id = coalesce(
		one([for id in data.alicloud_db_zones.default.ids : id if id == "cn-hangzhou-j"]),
		one([for id in data.alicloud_db_zones.default.ids : id if id == "cn-hangzhou-k"]),
		sort(data.alicloud_db_zones.default.ids)[0],
	)
}

data "alicloud_db_instance_classes" "default" {
	zone_id                  = local.zone_id
	engine                   = "MySQL"
	engine_version           = "8.0"
	db_instance_storage_type = "cloud_essd"
	instance_charge_type     = "PostPaid"
	category                 = "HighAvailability"
}

resource "alicloud_vpc" "this" {
	vpc_name   = var.name
	cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "this" {
	vswitch_name = var.name
	vpc_id       = alicloud_vpc.this.id
	zone_id      = local.zone_id
	cidr_block   = "172.16.0.0/24"
}

locals {
	vswitch_id = alicloud_vswitch.this.id
}

resource "alicloud_ram_policy" "default" {
	policy_name = var.name
	policy_document = <<EOF
	{
	  "Statement": [
		{
          "Action": [
              "kms:List*",
              "kms:DescribeKey",
              "kms:TagResource",
              "kms:UntagResource"
          ],
          "Resource": [
              "acs:kms:*:*:*"
          ],
          "Effect": "Allow"
		},
		{
          "Action": [
              "kms:Encrypt",
              "kms:Decrypt",
              "kms:GenerateDataKey"
          ],
          "Resource": [
              "acs:kms:*:*:*"
          ],
          "Effect": "Allow",
          "Condition": {
              "StringEqualsIgnoreCase": {
                  "kms:tag/acs:rds:instance-encryption": "true"
              }
          }
		}
	  ],
	  "Version": "1"
	}
  EOF
  description = "this is a policy test"
  force       = true
}

resource "alicloud_ram_role" "default" {
	name = var.name
	document = <<EOF
	{
	  "Statement": [
		{
		  "Action": "sts:AssumeRole",
		  "Effect": "Allow",
		  "Principal": {
			"Service": [
			  "rds.aliyuncs.com"
			]
		  }
		}
	  ],
	  "Version": "1"
	}
  EOF
  description = "this is a test"
  force       = true
}

resource "alicloud_ram_role_policy_attachment" "default" {
	policy_name = alicloud_ram_policy.default.policy_name
	role_name   = alicloud_ram_role.default.name
	policy_type = alicloud_ram_policy.default.type
}

data "alicloud_ram_roles" "default" {
	name_regex = alicloud_ram_role_policy_attachment.default.policy_name
}

data "alicloud_kms_instances" "default" {
}

resource "alicloud_kms_key" "default" {
	description            = var.name
	pending_window_in_days = 7
	status                 = "Enabled"
	dkms_instance_id       = data.alicloud_kms_instances.default.ids.0
}
`, name)
}

func testAccCheckMySQLTDEKey(instanceResource, keyResource string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		instance, ok := state.RootModule().Resources[instanceResource]
		if !ok || instance.Primary == nil {
			return fmt.Errorf("MySQL instance %q is absent from state", instanceResource)
		}
		key, ok := state.RootModule().Resources[keyResource]
		if !ok || key.Primary == nil || key.Primary.ID == "" {
			return fmt.Errorf("MySQL TDE key %q is absent from state", keyResource)
		}
		service := rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
		response, err := service.DescribeRdsTDEInfo(instance.Primary.ID)
		if err != nil {
			return err
		}
		if actual := response["EncryptionKey"]; actual != key.Primary.ID {
			return fmt.Errorf("MySQL instance %s TDE EncryptionKey is %v, expected %s", instance.Primary.ID, actual, key.Primary.ID)
		}
		return nil
	}
}

func testAccCheckDBInstanceTDEKey(instanceResource, keyResource string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		instance, ok := state.RootModule().Resources[instanceResource]
		if !ok || instance.Primary == nil {
			return fmt.Errorf("DB instance %q is absent from state", instanceResource)
		}
		key, ok := state.RootModule().Resources[keyResource]
		if !ok || key.Primary == nil || key.Primary.ID == "" {
			return fmt.Errorf("rotation key %q is absent from state", keyResource)
		}
		service := rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
		response, err := service.DescribeDBInstanceEncryptionKey(instance.Primary.ID)
		if err != nil {
			return err
		}
		items, ok := response["EncryptionKeyList"].([]interface{})
		if !ok {
			return fmt.Errorf("DescribeDBInstanceEncryptionKey returned no EncryptionKeyList for %s", instance.Primary.ID)
		}
		for _, item := range items {
			entry, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if entry["UsedBy"] == "TDE" && entry["EncryptionKey"] == key.Primary.ID {
				return nil
			}
		}
		return fmt.Errorf("DB instance %s has no TDE EncryptionKeyList entry for requested key %s", instance.Primary.ID, key.Primary.ID)
	}
}

func TestAccAliCloudRdsDBInstance_PostgreSQLTDEKey(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap7)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	suffix := tfacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tftestaccpgtde%d", suffix)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstancePostgreSQLTDEConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.RDSInstanceClassesSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "PostgreSQL",
					"engine_version":           "17.0",
					"instance_type":            "${data.alicloud_db_instance_classes.default.instance_classes[0].instance_class}",
					"instance_storage":         "${data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min}",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vpc_id":                   "${alicloud_vpc.this.id}",
					"vswitch_id":               "${local.vswitch_id}",
					"category":                 "HighAvailability",
					"db_instance_storage_type": "cloud_essd",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "PostgreSQL",
						"engine_version":           "17.0",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         acctest.CHECKSET,
						"instance_charge_type":     acctest.CHECKSET,
						"instance_name":            name,
						"category":                 "HighAvailability",
						"db_instance_storage_type": "cloud_essd",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "role_arn"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":         "Enabled",
					"tde_encryption_key": "${alicloud_kms_key.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":         "Enabled",
						"tde_encryption_key": acctest.CHECKSET,
					}),
					testAccCheckDBInstanceTDEKey(resourceId, "alicloud_kms_key.default"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "role_arn"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":         "Enabled",
					"tde_encryption_key": "${alicloud_kms_key.second.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":         "Enabled",
						"tde_encryption_key": acctest.CHECKSET,
					}),
					testAccCheckDBInstanceTDEKey(resourceId, "alicloud_kms_key.second"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "role_arn"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":         "Enabled",
					"tde_encryption_key": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":         "Enabled",
						"tde_encryption_key": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "tde_encryption_key", "alicloud_kms_key.second", "id"),
					testAccCheckDBInstanceTDEKey(resourceId, "alicloud_kms_key.second"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "role_arn"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":         "Enabled",
					"tde_encryption_key": "${alicloud_kms_key.second.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status":         "Enabled",
						"tde_encryption_key": acctest.CHECKSET,
					}),
					testAccCheckDBInstanceTDEKey(resourceId, "alicloud_kms_key.second"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "role_arn"},
			},
		},
	})
}

func resourceDBInstancePostgreSQLTDEConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default" {
	engine                   = "PostgreSQL"
	engine_version           = "17.0"
	instance_charge_type     = "PostPaid"
	category                 = "HighAvailability"
	db_instance_storage_type = "cloud_essd"
}

locals {
	zone_id = coalesce(
		one([for id in data.alicloud_db_zones.default.ids : id if id == "cn-hangzhou-j"]),
		one([for id in data.alicloud_db_zones.default.ids : id if id == "cn-hangzhou-k"]),
		sort(data.alicloud_db_zones.default.ids)[0],
	)
}

data "alicloud_db_instance_classes" "default" {
	zone_id                  = local.zone_id
	engine                   = "PostgreSQL"
	engine_version           = "17.0"
	db_instance_storage_type = "cloud_essd"
	instance_charge_type     = "PostPaid"
	category                 = "HighAvailability"
	db_instance_class        = "pg.x2m.medium.2c"
}

resource "alicloud_vpc" "this" {
	vpc_name   = var.name
	cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "this" {
	vswitch_name = var.name
	vpc_id       = alicloud_vpc.this.id
	zone_id      = local.zone_id
	cidr_block   = "172.16.0.0/24"
}

locals {
	vswitch_id = alicloud_vswitch.this.id
}

data "alicloud_kms_service" "default" {
  enable = "On"
}

resource "alicloud_kms_key" "default" {
	description            = var.name
	pending_window_in_days = 7
	status                 = "Enabled"
}

resource "alicloud_kms_key" "second" {
	description            = "${var.name}-second"
	pending_window_in_days = 7
	status                 = "Enabled"
}
`, name)
}

func resourceDBInstanceConfigDependenceDowngrade(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "MySQL"
	engine_version = "8.0"
	instance_charge_type = "PrePaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

`, name)
}
func TestAccAliCloudRdsDBInstanceMysql_Downgrade(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceConfigDependenceDowngrade)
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
					"instance_type":            "mysql.n4.medium.2c",
					"instance_storage":         "100",
					"instance_charge_type":     "Prepaid",
					"period":                   "1",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"monitoring_period":        "60",
					"db_instance_storage_type": "cloud_ssd",
					"target_minor_version":     "rds_20260620",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                          "MySQL",
						"engine_version":                  "8.0",
						"instance_type":                   acctest.CHECKSET,
						"instance_storage":                acctest.CHECKSET,
						"instance_charge_type":            acctest.CHECKSET,
						"instance_name":                   name,
						"auto_upgrade_minor_version":      "Auto",
						"db_instance_storage_type":        "cloud_ssd",
						"resource_group_id":               acctest.CHECKSET,
						"node_id":                         acctest.CHECKSET,
						"target_minor_version":            "rds_20260620",
						"target_minor_version_configured": "true",
						"current_minor_version":           acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "mysql.n2.medium.2c",
					"direction":     "Down",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": "mysql.n2.medium.2c",
					}),
				),
			},
			// UpgradeDBInstanceKernelVersion
			{
				Config: testAccConfig(map[string]interface{}{
					"upgrade_time":         "Immediate",
					"target_minor_version": "rds_20261130",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_minor_version":            "rds_20261130",
						"target_minor_version_configured": "true",
						"current_minor_version":           acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"target_minor_version": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_minor_version":            acctest.CHECKSET,
						"target_minor_version_configured": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "direction", "auto_renew", "auto_renew_period", "upgrade_time"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "Postpaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "Postpaid",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "direction", "auto_renew", "auto_renew_period", "upgrade_time"},
			},
		},
	})
}
func resourceDBInstanceConfigDependenceDBEncryptionKey(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "MySQL"
	engine_version = "8.0"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}
`, name)
}
func TestAccAliCloudRdsDBInstanceMysql_DBEncryptionKey(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceConfigDependenceDBEncryptionKey)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.ServerlessSupportRegions)
		},

		// module name

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "MySQL",
					"engine_version":           "8.0",
					"instance_type":            "mysql.x4.medium.2c",
					"instance_storage":         "30",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"db_instance_storage_type": "cloud_essd",
					"optimized_writes":         "optimized",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MySQL",
						"engine_version":           "8.0",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         acctest.CHECKSET,
						"instance_charge_type":     acctest.CHECKSET,
						"instance_name":            name,
						"db_instance_storage_type": "cloud_essd",
						"monitoring_period":        acctest.CHECKSET,
						"optimized_writes":         "optimized",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "direction", "auto_renew", "auto_renew_period"},
			},
		},
	})
}
func TestAccAliCloudRdsDBInstanceMysql_DBParamGroupId(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceConfigDependenceDBParamGroupId)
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
					"instance_type":            "mysql.n4.medium.2c",
					"instance_storage":         "100",
					"instance_charge_type":     "Prepaid",
					"period":                   "1",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"monitoring_period":        "60",
					"db_instance_storage_type": "cloud_ssd",
					"db_param_group_id":        "${local.db_param_group_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                     "MySQL",
						"engine_version":             "8.0",
						"instance_type":              acctest.CHECKSET,
						"instance_storage":           acctest.CHECKSET,
						"instance_charge_type":       acctest.CHECKSET,
						"instance_name":              name,
						"auto_upgrade_minor_version": "Auto",
						"db_instance_storage_type":   "cloud_ssd",
						"resource_group_id":          acctest.CHECKSET,
						"node_id":                    acctest.CHECKSET,
						"db_param_group_id":          acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type": "mysql.n2.medium.2c",
					"direction":     "Down",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": "mysql.n2.medium.2c",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "Postpaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "Postpaid",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "direction", "auto_renew", "auto_renew_period"},
			},
		},
	})
}
func resourceDBInstanceConfigDependenceDBParamGroupId(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "MySQL"
	engine_version = "8.0"
	instance_charge_type = "PrePaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_essd"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

resource "alicloud_rds_parameter_group" "default" {
  engine = "mysql"
  engine_version = "8.0"
  param_detail{
    param_name = "back_log"
    param_value = "4000"
  }
  param_detail{
    param_name = "wait_timeout"
    param_value = "86460"
  }
  parameter_group_desc = "terrarform_test"
  parameter_group_name = "terrarform_test"
}

locals {
  db_param_group_id = alicloud_rds_parameter_group.default.id
}

`, name)
}
func resourceDBInstanceMssqlServerlessHAConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default"{
    engine = "SQLServer"
    engine_version = "2019_std_sl"
    instance_charge_type = "Serverless"
    category = "serverless_ha"
    db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.ids.0
    engine = "SQLServer"
    engine_version = "2019_std_sl"
    category = "serverless_ha"
    db_instance_storage_type = "cloud_essd"
    instance_charge_type = "Serverless"
    commodity_code = "rds_serverless_public_cn"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}
resource "alicloud_vswitch" "vswitche1" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_db_zones.default.ids.0
  cidr_block   = "172.16.0.0/24"
}
resource "alicloud_vswitch" "vswitche2" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_db_zones.default.ids.1
  cidr_block   = "172.16.1.0/24"
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = alicloud_vpc.default.id
}

`, name)
}
func resourceDBInstanceHighAvailabilityConfigDependence1(name string) string {
	return fmt.Sprintf(`
variable "name" {
   default = "%s"
}
data "alicloud_db_zones" "default"{
   engine = "MySQL"
   engine_version = "8.0"
   instance_charge_type = "PrePaid"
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

resource "alicloud_security_group" "default" {
   security_group_name   = var.name
   vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_kms_instances" "default" {
}

data "alicloud_kms_service" "default" {
  enable = "On"
}

resource "alicloud_kms_key" "default" {
  description = var.name
  pending_window_in_days  = 7
  status               = "Enabled"
  dkms_instance_id        = data.alicloud_kms_instances.default.ids.0
}

`, name)
}

func resourceDBInstanceHighAvailabilityConfigDependence2(name string) string {
	return fmt.Sprintf(`
variable "name" {
   default = "%s"
}
data "alicloud_db_zones" "default"{
   engine = "MySQL"
   engine_version = "8.0"
   instance_charge_type = "PostPaid"
   category = "cluster"
   db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
   engine = "MySQL"
   engine_version = "8.0"
    category = "cluster"
   db_instance_storage_type = "cloud_essd"
   instance_charge_type = "PostPaid"
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

locals {
  vswitch_id = data.alicloud_vswitches.default.ids.0
  zone_id = data.alicloud_db_zones.default.ids.0
}

data "alicloud_resource_manager_resource_groups" "default" {
   status = "OK"
}

resource "alicloud_security_group" "default" {
   name   = var.name
   vpc_id = data.alicloud_vpcs.default.ids.0
}

`, name)
}
func resourceDBInstanceMysqlAZConfigDependence(name string) string {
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
	multi_zone           = true
}

data "alicloud_db_instance_classes" "default" {
    zone_id = data.alicloud_db_zones.default.zones.0.id
	engine = "MySQL"
	engine_version = "8.0"
    category = "HighAvailability"
 	db_instance_storage_type = "local_ssd"
	instance_charge_type = "PostPaid"
	multi_zone           = true
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.multi_zone_ids.0
}

resource "alicloud_vswitch" "this" {
 count = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
 vswitch_name = var.name
 vpc_id = data.alicloud_vpcs.default.ids.0
 zone_id = data.alicloud_db_zones.default.zones.0.multi_zone_ids.0
 cidr_block = cidrsubnet(data.alicloud_vpcs.default.vpcs.0.cidr_block, 8, 4)
}
locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids.0 : concat(alicloud_vswitch.this.*.id, [""])[0]
  zone_id = data.alicloud_db_zones.default.zones.0.multi_zone_ids.0
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_kms_instances" "default" {
}

data "alicloud_kms_service" "default" {
  enable = "On"
}

resource "alicloud_kms_key" "default" {
  description = var.name
  pending_window_in_days  = 7
  key_state               = "Enabled"
  dkms_instance_id        = data.alicloud_kms_instances.default.ids.0
}

`, name)
}
func resourceDBInstanceConfigDependenceDBGeneralEssd(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "MySQL"
	engine_version = "8.0"
	instance_charge_type = "PostPaid"
	category = "HighAvailability"
 	db_instance_storage_type = "cloud_auto"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

`, name)
}
func TestAccAliCloudRdsDBInstanceMysql_general_essd(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceConfigDependenceDBGeneralEssd)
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
					"instance_type":            "mysql.x4.medium.2c",
					"instance_storage":         "100",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"db_instance_storage_type": "general_essd",
					"bursting_enabled":         "true",
					"optimized_writes":         "optimized",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MySQL",
						"engine_version":           "8.0",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         acctest.CHECKSET,
						"instance_charge_type":     acctest.CHECKSET,
						"instance_name":            name,
						"db_instance_storage_type": "general_essd",
						"monitoring_period":        acctest.CHECKSET,
						"bursting_enabled":         acctest.CHECKSET,
						"optimized_writes":         "optimized",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cold_data_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cold_data_enabled": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cold_data_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cold_data_enabled": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"optimized_writes": "none",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"optimized_writes": "none",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"optimized_writes": "optimized",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"optimized_writes": "optimized",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bursting_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bursting_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bursting_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bursting_enabled": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "encryption_key", "direction", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

func TestAccAliCloudRdsDBInstanceMysql_general_essd_supplement(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceConfigDependenceDBGeneralEssd)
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
					"instance_type":            "mysql.x4.medium.2c",
					"instance_storage":         "100",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"db_instance_storage_type": "general_essd",
					"cold_data_enabled":        "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "MySQL",
						"engine_version":           "8.0",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         acctest.CHECKSET,
						"instance_charge_type":     acctest.CHECKSET,
						"instance_name":            name,
						"db_instance_storage_type": "general_essd",
						"monitoring_period":        acctest.CHECKSET,
						"cold_data_enabled":        acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "encryption_key", "direction", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

func TestAccAliCloudRdsDBInstancePostgreSQL(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap7)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceConfigGeneralEssdPgSql)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "PostgreSQL",
					"engine_version":           "17.0",
					"instance_type":            "pg.n4.2c.2m",
					"instance_storage":         "30",
					"instance_charge_type":     "Postpaid",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"db_instance_storage_type": "general_essd",
					"template_id_list":         []string{"${alicloud_rds_whitelist_template.default1.id}", "${alicloud_rds_whitelist_template.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "PostgreSQL",
						"engine_version":           "17.0",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         acctest.CHECKSET,
						"instance_charge_type":     acctest.CHECKSET,
						"instance_name":            name,
						"db_instance_storage_type": "general_essd",
						"template_id_list.#":       acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"pg_bouncer_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"pg_bouncer_enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"pg_bouncer_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"pg_bouncer_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tde_status":         "Enabled",
					"tde_encryption_key": "${alicloud_kms_key.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tde_status": "Enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version":    "18.0",
					"collect_stat_mode": "Before",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "18.0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "collect_stat_mode"},
			},
		},
	})
}

func TestAccAliCloudRdsDBInstance_PG_MajorVersionUpgrade_Prepaid(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap7)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstancePGMajorVersionUpgradePrepaidDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"engine":                   "PostgreSQL",
					"engine_version":           "17.0",
					"instance_type":            "pg.n4.2c.2m",
					"instance_storage":         "30",
					"instance_charge_type":     "Prepaid",
					"period":                   "1",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"db_instance_storage_type": "general_essd",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":               "PostgreSQL",
						"engine_version":       "17.0",
						"instance_charge_type": "Prepaid",
						"instance_name":        name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"engine_version":    "18.0",
					"collect_stat_mode": "Before",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine_version": "18.0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "Postpaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "Postpaid",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart", "period", "collect_stat_mode", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

func resourceDBInstancePGMajorVersionUpgradePrepaidDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_db_zones" "default" {
	engine         = "PostgreSQL"
	engine_version = "17.0"
}

data "alicloud_vpcs" "default" {
	name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
	vpc_id  = data.alicloud_vpcs.default.ids.0
	zone_id = data.alicloud_db_zones.default.zones.0.id
}
`, name)
}

func resourceDBInstanceConfigGeneralEssdPgSql(name string) string {
	templateName1 := fmt.Sprintf("tf-test%d", rand.Intn(1000))
	templateName2 := fmt.Sprintf("tf-test%d", rand.Intn(1000))
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "PostgreSQL"
	engine_version = "17.0"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

data "alicloud_kms_instances" "default" {
}

data "alicloud_kms_service" "default" {
  enable = "On"
}

resource "alicloud_kms_key" "default" {
  description = var.name
  pending_window_in_days  = 7
  status            = "Enabled"
  dkms_instance_id        = data.alicloud_kms_instances.default.ids.0
}

resource "alicloud_rds_whitelist_template" "default" {
  ip_white_list            = "127.0.0.1,127.0.0.2"
  template_name            = "%s"
}

resource "alicloud_rds_whitelist_template" "default1" {
  ip_white_list            = "127.0.0.1"
  template_name            = "%s"
}
`, name, templateName1, templateName2)
}

func TestAccAliCloudRdsDBInstanceSqlService_general_essd(t *testing.T) {
	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, instanceBasicMap8)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccDBInstanceConfig%d", rand.Intn(1000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceConfigGeneralEssdSqlService)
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
					"engine_version":           "2022_web",
					"instance_type":            "mssql.x2.medium.w1",
					"instance_storage":         "50",
					"instance_charge_type":     "Postpaid",
					"category":                 "Basic",
					"instance_name":            "${var.name}",
					"vswitch_id":               "${data.alicloud_vswitches.default.ids.0}",
					"db_instance_storage_type": "general_essd",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                   "SQLServer",
						"engine_version":           "2022_web",
						"instance_type":            acctest.CHECKSET,
						"instance_storage":         acctest.CHECKSET,
						"instance_charge_type":     acctest.CHECKSET,
						"instance_name":            name,
						"db_instance_storage_type": "general_essd",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"recovery_model": "simple",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"recovery_model": "simple",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list": []string{"${alicloud_rds_whitelist_template.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_id_list.#": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list": []string{"${alicloud_rds_whitelist_template.default1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_id_list.#": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_id_list.#": "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_restart"},
			},
		},
	})
}

func resourceDBInstanceConfigGeneralEssdSqlService(name string) string {
	templateName := fmt.Sprintf("tf-test%d", rand.Intn(1000))
	templateName1 := fmt.Sprintf("tf-test%d", rand.Intn(1000))
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
data "alicloud_db_zones" "default"{
	engine = "SQLServer"
	engine_version = "2022_web"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}
resource "alicloud_rds_whitelist_template" "default" {
  ip_white_list            = "127.0.0.1,127.0.0.2"
  template_name            = "%s"
}
resource "alicloud_rds_whitelist_template" "default1" {
  ip_white_list            = "127.0.0.2,127.0.0.3"
  template_name            = "%s"
}

`, name, templateName, templateName1)
}
func testAccCheckSecurityIpExists(n string, ips []map[string]interface{}) resource.TestCheckFunc {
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

func testAccCheckKeyValueInMaps(ps []map[string]interface{}, propName, key, value string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, policy := range ps {
			if policy[key].(string) != value {
				return fmt.Errorf("DB %s attribute '%s' expected %#v, got %#v", propName, key, value, policy[key])
			}
		}
		return nil
	}
}

var instanceBasicMap = map[string]string{
	"engine":               "MySQL",
	"engine_version":       "5.6",
	"instance_type":        acctest.CHECKSET,
	"db_instance_type":     "Primary",
	"instance_storage":     "5",
	"instance_name":        "tf-testAccDBInstanceConfig",
	"monitoring_period":    "60",
	"zone_id":              acctest.CHECKSET,
	"instance_charge_type": "Postpaid",
	"connection_string":    acctest.CHECKSET,
	"port":                 "3306",
	"status":               acctest.CHECKSET,
	"create_time":          acctest.CHECKSET,
	"ssl_action":           "Close",
}

var instanceBasicMap2 = map[string]string{
	"engine":               "MySQL",
	"engine_version":       "5.7",
	"instance_type":        acctest.CHECKSET,
	"instance_name":        "tf-testAccDBInstanceConfig_slave_zone",
	"monitoring_period":    "60",
	"zone_id":              acctest.CHECKSET,
	"instance_charge_type": "Postpaid",
	"connection_string":    acctest.CHECKSET,
	"port":                 acctest.CHECKSET,
	"ssl_action":           "Close",
}

var instanceBasicMap3 = map[string]string{
	"engine":            "MySQL",
	"engine_version":    "8.0",
	"instance_type":     acctest.CHECKSET,
	"instance_storage":  "5",
	"instance_name":     "tf-testAccDBInstanceConfig_slave_zone",
	"monitoring_period": "60",
	"zone_id":           acctest.CHECKSET,
	"connection_string": acctest.CHECKSET,
	"port":              acctest.CHECKSET,
	"ssl_action":        "Close",
}

var instanceBasicMap4 = map[string]string{
	"ssl_action": "Close",
}

var instanceBasicMap5 = map[string]string{
	"engine":            "MySQL",
	"engine_version":    "8.0",
	"instance_type":     acctest.CHECKSET,
	"instance_storage":  "5",
	"instance_name":     "tf-testAccDBInstanceSwitchDBInstanceHA",
	"zone_id":           acctest.CHECKSET,
	"connection_string": acctest.CHECKSET,
	"port":              acctest.CHECKSET,
	"ssl_action":        "Close",
}

var instanceBasicMap6 = map[string]string{
	"engine":            "MySQL",
	"engine_version":    "8.0",
	"instance_type":     acctest.CHECKSET,
	"instance_storage":  "20",
	"instance_name":     "tf-testAccDBInstanceConfig_Cluster",
	"zone_id":           acctest.CHECKSET,
	"connection_string": acctest.CHECKSET,
	"port":              acctest.CHECKSET,
	"ssl_action":        "Close",
}

var instanceServerlessMap = map[string]string{
	"ssl_action": "Close",
}

var instancePostgreSQLBasicMap = map[string]string{
	"engine":               "PostgreSQL",
	"engine_version":       "12.0",
	"instance_type":        acctest.CHECKSET,
	"db_instance_type":     "Primary",
	"instance_storage":     "5",
	"instance_name":        "tf-testAccDBInstanceConfig",
	"monitoring_period":    "60",
	"zone_id":              acctest.CHECKSET,
	"instance_charge_type": "Postpaid",
	"connection_string":    acctest.CHECKSET,
	"port":                 "5432",
	"status":               acctest.CHECKSET,
	"create_time":          acctest.CHECKSET,
	"ssl_action":           "Close",
}
var instanceBasicMap7 = map[string]string{
	"engine":               "PostgreSQL",
	"engine_version":       "17.0",
	"instance_type":        acctest.CHECKSET,
	"db_instance_type":     "Primary",
	"instance_storage":     "30",
	"instance_name":        "tf-testAccDBInstanceConfig",
	"zone_id":              acctest.CHECKSET,
	"instance_charge_type": "Postpaid",
	"connection_string":    acctest.CHECKSET,
	"status":               acctest.CHECKSET,
	"create_time":          acctest.CHECKSET,
	"ssl_action":           "Close",
}
var instanceBasicMap8 = map[string]string{
	"engine":               "SQLServer",
	"engine_version":       "2022_web",
	"instance_type":        acctest.CHECKSET,
	"instance_storage":     "50",
	"instance_name":        "tf-testAccDBInstanceConfig",
	"zone_id":              acctest.CHECKSET,
	"instance_charge_type": "Postpaid",
	"status":               acctest.CHECKSET,
	"create_time":          acctest.CHECKSET,
}
var instanceBasicMap9 = map[string]string{
	"engine":               "MySQL",
	"engine_version":       "8.0",
	"instance_type":        acctest.CHECKSET,
	"instance_name":        "tf-testAccDBInstanceConfig",
	"zone_id":              acctest.CHECKSET,
	"instance_charge_type": "Postpaid",
	"connection_string":    acctest.CHECKSET,
	"status":               acctest.CHECKSET,
	"create_time":          acctest.CHECKSET,
}

// TestUnitParseDBInstanceParamGroupId is a regression test for the provider
// panic reported when creating alicloud_db_instance.
//
// resourceAliCloudDBInstanceRead used to run, without a comma-ok guard:
//
//	dbParamGroupInfo := response["ParamGroupInfo"].(map[string]interface{})
//	...
//	d.Set("db_param_group_id", dbParamGroupInfo["ParamGroupId"].(string))
//
// A freshly created instance whose DescribeParameters response does not yet
// contain "ParamGroupInfo" therefore crashed the plugin with:
//
//	interface conversion: interface {} is nil, not map[string]interface {}
//
// The parsing is now isolated in parseDBInstanceParamGroupId, which must never
// panic and must report presence via its second return value. The first two
// cases below are the crash inputs (they panic against the old inline code).
func TestUnitParseDBInstanceParamGroupId(t *testing.T) {
	cases := []struct {
		name      string
		response  map[string]interface{}
		wantID    string
		wantFound bool
	}{
		{
			name:     "ParamGroupInfo absent (freshly created instance)",
			response: map[string]interface{}{},
		},
		{
			name:     "ParamGroupInfo present but nil",
			response: map[string]interface{}{"ParamGroupInfo": nil},
		},
		{
			name:     "ParamGroupInfo present but ParamGroupId missing",
			response: map[string]interface{}{"ParamGroupInfo": map[string]interface{}{}},
		},
		{
			name:     "ParamGroupId present but not a string",
			response: map[string]interface{}{"ParamGroupInfo": map[string]interface{}{"ParamGroupId": 123}},
		},
		{
			name:      "ParamGroupInfo and ParamGroupId both present",
			response:  map[string]interface{}{"ParamGroupInfo": map[string]interface{}{"ParamGroupId": "rpg-test123"}},
			wantID:    "rpg-test123",
			wantFound: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			id, ok := rds.ParseDBInstanceParamGroupId(c.response)
			if ok != c.wantFound {
				t.Fatalf("parseDBInstanceParamGroupId(%v) found = %v, want %v", c.response, ok, c.wantFound)
			}
			if id != c.wantID {
				t.Fatalf("parseDBInstanceParamGroupId(%v) id = %q, want %q", c.response, id, c.wantID)
			}
		})
	}
}

func testAccCheckDBInstanceIpArrays(resourceId string, expected map[string][]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		attrs := rs.Primary.Attributes
		actual := make(map[string][]string)
		const prefix = "db_instance_ip_arrays."
		for key, name := range attrs {
			if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, ".name") {
				continue
			}
			index := strings.TrimSuffix(strings.TrimPrefix(key, prefix), ".name")
			rawCount, ok := attrs[prefix+index+".security_ips.#"]
			if !ok {
				return fmt.Errorf("group %q has no security_ips count in state", name)
			}
			count, err := strconv.Atoi(rawCount)
			if err != nil {
				return fmt.Errorf("group %q has an invalid security_ips count: %s", name, err)
			}
			groupPrefix := prefix + index + ".security_ips."
			ips := make([]string, 0, count)
			for key, value := range attrs {
				if !strings.HasPrefix(key, groupPrefix) || strings.HasSuffix(key, ".#") {
					continue
				}
				ips = append(ips, value)
			}
			if len(ips) != count {
				return fmt.Errorf("group %q security_ips count mismatch: state reports %d, found %d elements", name, count, len(ips))
			}
			sort.Strings(ips)
			actual[name] = ips
		}
		if len(actual) != len(expected) {
			return fmt.Errorf("expected %d whitelist groups, got %d: %v", len(expected), len(actual), actual)
		}
		for name, want := range expected {
			got, ok := actual[name]
			if !ok {
				return fmt.Errorf("whitelist group %q not found in state: %v", name, actual)
			}
			wantIps := append([]string{}, want...)
			sort.Strings(wantIps)
			if !reflect.DeepEqual(got, wantIps) {
				return fmt.Errorf("group %q security_ips: expected %v, got %v", name, wantIps, got)
			}
		}
		return nil
	}
}

func testAccCheckDBInstanceIpArrayInCloud(resourceId, groupName, wantIps string, wantExist bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		service := rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
		ipArrays, err := service.DescribeDBSecurityIpsWithTimeout(rs.Primary.ID, 5*time.Minute)
		if err != nil {
			return err
		}
		for _, item := range ipArrays {
			ipArray, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if name, _ := ipArray["DBInstanceIPArrayName"].(string); name == groupName {
				if !wantExist {
					return fmt.Errorf("whitelist group %q still exists on the instance", groupName)
				}
				gotIps, _ := ipArray["SecurityIPList"].(string)
				got := strings.Split(gotIps, ",")
				sort.Strings(got)
				want := strings.Split(wantIps, ",")
				sort.Strings(want)
				if !reflect.DeepEqual(got, want) {
					return fmt.Errorf("group %q security ips on the instance: expected %v, got %v", groupName, want, got)
				}
				return nil
			}
		}
		if wantExist {
			return fmt.Errorf("whitelist group %q not found on the instance", groupName)
		}
		return nil
	}
}

func testAccCheckDBInstanceIpArrayAttribute(resourceId, groupName, wantAttribute string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		service := rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
		ipArrays, err := service.DescribeDBSecurityIpsWithTimeout(rs.Primary.ID, 5*time.Minute)
		if err != nil {
			return err
		}
		for _, item := range ipArrays {
			ipArray, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if name, _ := ipArray["DBInstanceIPArrayName"].(string); name == groupName {
				attribute, _ := ipArray["DBInstanceIPArrayAttribute"].(string)
				if attribute != wantAttribute {
					return fmt.Errorf("group %q attribute: expected %q, got %q", groupName, wantAttribute, attribute)
				}
				return nil
			}
		}
		return fmt.Errorf("whitelist group %q not found on the instance", groupName)
	}
}

func testAccCheckDBInstanceIpArrayExists(resourceId, groupName, wantIps string) resource.TestCheckFunc {
	return testAccCheckDBInstanceIpArrayInCloud(resourceId, groupName, wantIps, true)
}

func testAccCheckDBInstanceIpArrayDeleted(resourceId, groupName string) resource.TestCheckFunc {
	return testAccCheckDBInstanceIpArrayInCloud(resourceId, groupName, "", false)
}

type whitelistTemplateDestroyReader interface {
	DescribeWhitelistTemplate(name string) (map[string]interface{}, error)
}

var newWhitelistTemplateDestroyReader = func() whitelistTemplateDestroyReader {
	return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
}

func testAccCheckDBInstanceWhitelistTemplateDeleted(resourceId, templateName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("whitelist template resource %s has no authoritative ID", resourceId)
		}
		service := newWhitelistTemplateDestroyReader()
		template, err := service.DescribeWhitelistTemplate(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return fmt.Errorf("failed to check whitelist template %q by ID %q: %s", templateName, rs.Primary.ID, err)
		}
		if template == nil {
			return fmt.Errorf("whitelist template %q lookup by ID %q returned no object without NotFound", templateName, rs.Primary.ID)
		}
		return fmt.Errorf("whitelist template %q still exists with ID %q", templateName, rs.Primary.ID)
	}
}

func TestUnitAliCloudDBInstanceWhitelistTemplateDestroyByAuthoritativeID(t *testing.T) {
	for _, tc := range []struct {
		name        string
		status      int
		code        string
		existing    bool
		wantErr     bool
		wantMessage string
	}{
		{name: "not_found", status: http.StatusBadRequest, code: "WhitelistTemplateId.NotFound"},
		{name: "unrelated_error", status: http.StatusInternalServerError, code: "InternalError", wantErr: true, wantMessage: "failed to check"},
		{name: "still_exists", existing: true, wantErr: true, wantMessage: "still exists"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := rdsBackupDeleteTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				if r.Form.Get("Action") != "DescribeWhitelistTemplate" || r.Form.Get("TemplateId") != "630000001" {
					t.Errorf("unexpected template query: %v", r.Form)
				}
				w.Header().Set("Content-Type", "application/json")
				if tc.existing {
					if err := json.NewEncoder(w).Encode(map[string]interface{}{
						"Data": map[string]interface{}{"Template": map[string]interface{}{"TemplateId": 630000001, "TemplateName": "tmpl"}},
					}); err != nil {
						t.Error(err)
					}
					return
				}
				w.WriteHeader(tc.status)
				if err := json.NewEncoder(w).Encode(map[string]string{"Code": tc.code, "Message": "template lookup failed"}); err != nil {
					t.Error(err)
				}
			})
			oldFactory := newWhitelistTemplateDestroyReader
			newWhitelistTemplateDestroyReader = func() whitelistTemplateDestroyReader { return rds.NewRdsService(client) }
			t.Cleanup(func() { newWhitelistTemplateDestroyReader = oldFactory })

			state := terraform.NewState()
			state.RootModule().Resources["alicloud_rds_whitelist_template.default"] = &terraform.ResourceState{
				Primary: &terraform.InstanceState{ID: "630000001"},
			}
			err := testAccCheckDBInstanceWhitelistTemplateDeleted("alicloud_rds_whitelist_template.default", "tmpl")(state)
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), tc.wantMessage) {
					t.Fatalf("expected error containing %q, got %v", tc.wantMessage, err)
				}
			} else if err != nil {
				t.Fatalf("documented NotFound must prove cleanup: %v", err)
			}
		})
	}
}

// TestUnitConvertMySQLInstanceOptimizedWritesResponse is a regression test for
// the terraform refresh failures reported when exporting existing RDS instances:
//
//	expected optimized_writes to be one of [optimized none], got <nil>
//
// DescribeDBInstanceAttribute returns the OptimizedWritesInfo key with a nil value
// for non-MySQL / not-applicable instances, and the Read path ran
// ConvertMySQLInstanceOptimizedWritesResponse(fmt.Sprint(nil)) -> "<nil>". The
// converter only matched the literal "nil", so "<nil>" fell through to the default
// case which returned the raw source string, which was then written to state and
// rejected by the schema ValidateFunc StringInSlice([optimized none]) on refresh.
//
// The converter must now map every non-recognized value (nil, "<nil>", empty,
// unknown JSON shapes) to "" so the caller skips writing the field, while still
// translating the documented API payloads to optimized/none.
func TestUnitConvertMySQLInstanceOptimizedWritesResponse(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "optimized enabled", source: `{"optimized_writes":true,"init_optimized_writes":true}`, want: "optimized"},
		{name: "optimized disabled already initialized", source: `{"optimized_writes":false,"init_optimized_writes":true}`, want: "none"},
		{name: "optimized disabled not initialized", source: `{"optimized_writes":false,"init_optimized_writes":false}`, want: ""},
		{name: "literal nil", source: "nil", want: ""},
		{name: "fmt.Sprint(nil) produces <nil>", source: "<nil>", want: ""},
		{name: "empty string", source: "", want: ""},
		{name: "unrecognized payload", source: `{"unexpected":true}`, want: ""},
		{name: "arbitrary garbage", source: "optimized", want: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := rds.ConvertMySQLInstanceOptimizedWritesResponse(c.source); got != c.want {
				t.Fatalf("ConvertMySQLInstanceOptimizedWritesResponse(%q) = %q, want %q", c.source, got, c.want)
			}
		})
	}
}

func testAccDBInstanceIpArraysMysqlConfig() map[string]interface{} {
	return map[string]interface{}{
		"engine":                   "MySQL",
		"engine_version":           "8.0",
		"instance_type":            "${local.ip_array_classes[0].instance_class}",
		"instance_storage":         "${local.ip_array_classes[0].storage_range[0].min}",
		"instance_charge_type":     "Postpaid",
		"db_instance_storage_type": "cloud_essd",
		"category":                 "HighAvailability",
		"instance_name":            "${var.name}",
		"vswitch_id":               "${local.vswitch_id}",
		"security_ips":             []string{"10.0.0.1"},
	}
}

func TestAccAliCloudDBInstance_ipArrays(t *testing.T) {
	acctest.PreCheck(t)

	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc-dbinstance-iparrays-%d", rand.Intn(100000))
	var driftInstanceId string
	captureDriftInstanceId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		driftInstanceId = rs.Primary.ID
		return nil
	}
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceIpArraysConfigDependence("MySQL", "8.0", "HighAvailability", "cloud_essd"))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// State written without the new block: only the legacy single
				// group is configured, so db_instance_ip_arrays stays empty.
				// This models a configuration that predates the attribute; the
				// state itself is created by this provider version, not by an
				// older provider binary.
				Config: testAccConfig(testAccDBInstanceIpArraysMysqlConfig()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "0",
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(mergeStringInterfaceMap(testAccDBInstanceIpArraysMysqlConfig(), map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24"},
						},
						{
							"name":         "partner",
							"security_ips": []string{"172.16.0.0/24", "192.168.1.10"},
						},
					},
				})),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "2",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office":  {"10.10.10.0/24"},
						"partner": {"172.16.0.0/24", "192.168.1.10"},
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "office", "10.10.10.0/24"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "partner", "172.16.0.0/24,192.168.1.10"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"security_ips": []string{"10.10.10.0/24"},
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`db_instance_ip_arrays.*name`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "",
							"security_ips": []string{"10.10.10.0/24"},
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`db_instance_ip_arrays.*name`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
						{
							"name":         "partner",
							"security_ips": []string{"172.16.0.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "2",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office":  {"10.10.10.0/24", "10.10.12.0/24"},
						"partner": {"172.16.0.0/24"},
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// Re-plan after the new block was added: the configuration is
				// unchanged, so no residual diff may remain.
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			// Import does not adopt whitelist groups that the configuration does
			// not manage yet.
			importAfterConfigStep(resourceId),
			{
				// Removing a block deletes the group from the instance.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "partner"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "office", "10.10.10.0/24,10.10.12.0/24"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// Renaming a block deletes the old group and creates the new one.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officev2": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "office"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officev2", "10.10.10.0/24,10.10.12.0/24"),
					captureDriftInstanceId,
				),
			},
			importAfterConfigStep(resourceId),
			{
				// AC6: change the managed group through the API, outside
				// Terraform, before this plan so the drift has to be reported.
				PreConfig: func() {
					if driftInstanceId == "" {
						t.Fatal("the instance ID is not available for the out-of-band whitelist change")
					}
					service := rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
					if err := service.ModifyDBSecurityIpsGroup(driftInstanceId, "officev2", "10.99.0.0/24", 5*time.Minute); err != nil {
						t.Fatalf("out-of-band whitelist change failed: %s", err)
					}
				},
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// AC6: applying the declared configuration converges the cloud
				// back to the declared addresses.
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officev2": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officev2", "10.10.10.0/24,10.10.12.0/24"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// AC6: the second plan after convergence reports no changes.
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				PreConfig: func() {
					service := rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
					if err := service.ModifyDBSecurityIpsGroup(driftInstanceId, "externaldrift", "10.98.0.0/24", 5*time.Minute); err != nil {
						t.Fatalf("out-of-band unmanaged group creation failed: %s", err)
					}
				},
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officev2": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "externaldrift", "10.98.0.0/24"),
				),
			},
			{
				PreConfig: func() {
					service := rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
					confirmed, err := service.DeleteDBSecurityIpsGroup(driftInstanceId, "officev2", "10.10.10.0/24,10.10.12.0/24", 5*time.Minute)
					if err != nil {
						t.Fatalf("out-of-band managed group deletion failed: %s", err)
					}
					if !confirmed {
						t.Fatal("out-of-band managed group deletion was not confirmed")
					}
				},
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officev2": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officev2", "10.10.10.0/24,10.10.12.0/24"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "externaldrift", "10.98.0.0/24"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				// F4/cloud contract: ModifySecurityIps rejects a group name that
				// contains uppercase letters with InvalidGroupName.Malformed,
				// while the same write path created lowercase names in every
				// earlier step (observed on MySQL, ACC task 34689, request id
				// 01A1F78D-3AC6-5B02-ABAA-D6BC430F8C35). An exact-case echo of
				// a mixed-case name therefore cannot be asserted through a
				// successful create; this probe pins the documented rejection
				// code so a silent change of the service contract shows up
				// here. The write path processes groups in sorted order, so
				// "OfficeMixed" is attempted before "officev2" and the failed
				// step leaves the prior state untouched.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "OfficeMixed",
							"security_ips": []string{"10.10.13.0/24"},
						},
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`Code: InvalidGroupName\.Malformed`),
			},
			{
				// Restore the legal baseline after the rejected write, verify the
				// rejected group is absent, and retain the ownership record used by
				// the case-only rename guard below.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officev2": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officev2", "10.10.10.0/24,10.10.12.0/24"),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "OfficeMixed"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// F4: the plan after the group was created and imported stays
				// empty, which proves the stored name keeps the declared case
				// and the TypeSet hash is stable.
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				// F3: a case-only rename of a managed group is rejected at plan
				// time instead of being applied as a delete-and-recreate of the
				// same cloud group: the service compares group names
				// case-insensitively, and the re-create with the changed case
				// would additionally be rejected by the group-name validation
				// probed above.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "OFFICEV2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`cannot be renamed to`),
			},
			{
				// F3: restore the lowercase name so the rejected rename leaves
				// no change behind before the cloud-rejection steps below.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officev2": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// AC3: a rejected cloud write keeps the original error. The API
				// refuses the malformed address, so the update returns that error
				// and the managed group keeps its previous addresses. RDS MySQL
				// answers this input with the SDK error code
				// InvalidSecurityIps.MalFormed ("The specified parameter
				// \"SecurityIps\" is not valid.", observed in ACC task 34755,
				// request id 01A1F7E5-F3D1-55E2-BFE6-DB0B4684E8D4); the unit
				// suite pins the same code for the terminal malformed address,
				// so the assertion is pinned to that observed contract.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24", "not-an-address"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`Code: InvalidSecurityIps\.MalFormed`),
			},
			{
				// AC3: after the rejected write the managed, default and legacy
				// groups still carry their previous content, and the recorded
				// ownership matches the cloud.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officev2", "10.10.10.0/24,10.10.12.0/24"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "default", "10.0.0.1"),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officev2": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// The legacy single group and the default group stay outside
				// db_instance_ip_arrays and are not touched when managed groups
				// change.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "legacygrp", "10.0.0.9"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "default", "10.0.0.1"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officev2", "10.10.10.0/24,10.10.12.0/24"),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				// Removing the last managed group keeps the legacy and default
				// groups unchanged. The generated configuration is cumulative, so
				// the removed block must be dropped with REMOVEKEY.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"10.0.0.9"},
					"db_instance_ip_arrays":     acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "0",
					}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "officev2"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "legacygrp", "10.0.0.9"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "default", "10.0.0.1"),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				// A hidden group is created through the legacy attributes; direct
				// group management must not adopt or modify it.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name":      "hiddenlegacy",
					"db_instance_ip_array_attribute": "hidden",
					"security_ips":                   []string{"10.0.0.7"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "hiddenlegacy", "10.0.0.7"),
					testAccCheckDBInstanceIpArrayAttribute(resourceId, "hiddenlegacy", "hidden"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officev2", "10.10.10.0/24,10.10.12.0/24"),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				// The hidden system group is protected: declaring it in the block
				// is refused at plan time and the cloud group is left unchanged.
				// The legacy selector is moved away so the reserved-name check
				// does not mask the hidden-group check.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name":      "legacyprobe",
					"db_instance_ip_array_attribute": "",
					"security_ips":                   []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
						{
							"name":         "hiddenlegacy",
							"security_ips": []string{"10.0.0.7"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`nonempty attribute .*protected system or template group`),
			},
			{
				// Create a second legacy group that will later fall outside the
				// configuration, modelling a group that Terraform does not manage.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name":      "external",
					"db_instance_ip_array_attribute": "",
					"security_ips":                   []string{"10.0.0.6"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "hiddenlegacy", "10.0.0.7"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "external", "10.0.0.6"),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				// "external" was created through the legacy attributes and is not
				// in the ownership record, so declaring it in the block is
				// refused at plan time instead of silently taking it over. The
				// managed group "officev2" is part of the same configuration and
				// the legacy selector is moved to another name so the
				// reserved-name check does not mask the ownership check.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name":      "legacygrp",
					"db_instance_ip_array_attribute": "",
					"security_ips":                   []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
						{
							"name":         "external",
							"security_ips": []string{"10.0.0.8"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`not managed by this resource`),
			},
			{
				// Restore the previous configuration. The refused plan must not
				// change state: external keeps its original address, the hidden
				// group is untouched and officev2 is still recognised as managed.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name":      "external",
					"db_instance_ip_array_attribute": "",
					"security_ips":                   []string{"10.0.0.6"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officev2",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officev2", "10.10.10.0/24,10.10.12.0/24"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "external", "10.0.0.6"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "hiddenlegacy", "10.0.0.7"),
				),
			},
			// The successful recovery configuration itself must be importable
			// without adopting anything: the refusal and the recovery leave the
			// ownership record unchanged. The Import after the later removal
			// cannot stand in for this step.
			importAfterCustomSelectorStep(resourceId),
			{
				// The refusal and the recovery leave no residual diff.
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				// Switching the legacy group leaves "external" behind; direct group
				// deletion must not touch it or the hidden group.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name":      "legacygrp",
					"db_instance_ip_array_attribute": "",
					"security_ips":                   []string{"10.0.0.9"},
					"db_instance_ip_arrays":          acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "0",
					}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "officev2"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "external", "10.0.0.6"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "hiddenlegacy", "10.0.0.7"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "legacygrp", "10.0.0.9"),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				// The default group stays managed by security_ips.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name":      "legacygrp",
					"db_instance_ip_array_attribute": "",
					"security_ips":                   []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "default",
							"security_ips": []string{"10.10.10.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`db_instance_ip_arrays group "default" is reserved`),
			},
			{
				// The group selected by the legacy attributes is reserved too.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name":      "legacygrp",
					"db_instance_ip_array_attribute": "",
					"security_ips":                   []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "legacygrp",
							"security_ips": []string{"10.10.10.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`db_instance_ip_arrays group "legacygrp" is reserved`),
			},
			{
				// Duplicate names are rejected before any API call.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "dup",
							"security_ips": []string{"10.10.20.0/24"},
						},
						{
							"name":         "dup",
							"security_ips": []string{"10.10.21.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`contains duplicate group "dup"`),
			},
			{
				// A group without any security_ips entry is rejected at plan time.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "emptygrp",
							"security_ips": []string{},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`requires 1 item minimum|at least 1 item|requires at least one security_ips entry`),
			},
			{
				// Group names longer than 64 characters are rejected at plan time.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         strings.Repeat("a", 65),
							"security_ips": []string{"10.10.22.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`expected length of .*name to be in the range`),
			},
			{
				// Character-set probe: the public API rejects a group name with a
				// space. ModifySecurityIps documents no code for the group name
				// charset, so the assertion only accepts the SDK 400 rejection of
				// this write with a parameter-validation error code (the
				// Invalid*/Malformed/Format family of the official error table)
				// instead of any error text that happens to contain "invalid".
				// The exact code stays visible in the run log for deciding
				// whether a client-side charset rule is justified.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office group",
							"security_ips": []string{"10.10.23.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`SDKError:[\s\S]{0,120}StatusCode:\s*400[\s\S]{0,80}Code:\s*[A-Za-z.]*(Invalid|Malformed|Format)[A-Za-z.]*`),
			},
			{
				// End with a valid configuration so the post-test destroy can plan.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"10.0.0.9"},
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "finalgrp",
							"security_ips": []string{"10.10.30.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "finalgrp", "10.10.30.0/24"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "legacygrp", "10.0.0.9"),
					// The rejected character-set probe must not have created its group.
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "office group"),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				// A fresh import never claims the instance's existing groups: the
				// imported state has no ownership record. A plannable import that
				// declares the already existing group is therefore refused at plan
				// time instead of silently adopting it.
				ResourceName:    resourceId,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				ExpectError:     regexp.MustCompile(`not managed by this resource`),
			},
		},
	})
}

func resourceDBInstanceIpArraysTemplateDependence(templateName, engine, engineVersion, category, storageType string) func(name string) string {
	base := resourceDBInstanceIpArraysConfigDependence(engine, engineVersion, category, storageType)
	return func(name string) string {
		return base(name) + fmt.Sprintf(`
resource "alicloud_rds_whitelist_template" "default" {
  ip_white_list = "10.20.0.0/24"
  template_name = "%s"
}
`, templateName)
	}
}

func TestAccAliCloudDBInstance_ipArrayTemplateBoundary(t *testing.T) {
	acctest.PreCheck(t)

	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc-iparray-tpl-%d", rand.Intn(100000))
	templateName := fmt.Sprintf("tf-testAcc-iparray-tmpl-%d", rand.Intn(100000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceIpArraysTemplateDependence(templateName, "MySQL", "8.0", "HighAvailability", "cloud_essd"))
	directGroups := []map[string]interface{}{
		{"name": "office", "security_ips": []string{"10.10.10.0/24"}},
		{"name": "partner", "security_ips": []string{"172.16.0.0/24"}},
	}
	templateIDs := []string{"${alicloud_rds_whitelist_template.default.id}"}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			rac.CheckResourceDestroy(),
			testAccCheckDBInstanceWhitelistTemplateDeleted("alicloud_rds_whitelist_template.default", templateName),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(mergeStringInterfaceMap(testAccDBInstanceIpArraysMysqlConfig(), map[string]interface{}{
					"db_instance_ip_arrays": directGroups,
				})),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"db_instance_ip_arrays.#": "2", "template_id_list.#": "0"}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "office", "10.10.10.0/24"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "partner", "172.16.0.0/24"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list":      templateIDs,
					"db_instance_ip_arrays": directGroups,
				}),
				ExpectError: regexp.MustCompile(`conflicts with`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list":      []string{},
					"db_instance_ip_arrays": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"db_instance_ip_arrays.#": "0", "template_id_list.#": "0"}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "office"),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "partner"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list":      templateIDs,
					"db_instance_ip_arrays": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"db_instance_ip_arrays.#": "0", "template_id_list.#": "1"}),
					resource.TestCheckResourceAttr("alicloud_rds_whitelist_template.default", "template_name", templateName),
					resource.TestCheckResourceAttr("alicloud_rds_whitelist_template.default", "ip_white_list", "10.20.0.0/24"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list": acctest.REMOVEKEY,
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.30.0.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`external whitelist template is linked`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list":      templateIDs,
					"db_instance_ip_arrays": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"db_instance_ip_arrays.#": "0", "template_id_list.#": "1"}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "office"),
					resource.TestCheckResourceAttr("alicloud_rds_whitelist_template.default", "template_name", templateName),
					resource.TestCheckResourceAttr("alicloud_rds_whitelist_template.default", "ip_white_list", "10.20.0.0/24"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list": templateIDs,
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.30.0.0/24"},
						},
					},
				}),
				ExpectError: regexp.MustCompile(`conflicts with`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list":      templateIDs,
					"db_instance_ip_arrays": acctest.REMOVEKEY,
				}),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudDBInstance_ipArraysPostgreSQL(t *testing.T) {
	acctest.PreCheck(t)

	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc-pg-iparrays-%d", rand.Intn(100000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceIpArraysConfigDependence("PostgreSQL", "13.0", "Basic", "cloud_essd"))

	baseConfig := map[string]interface{}{
		"engine":                   "PostgreSQL",
		"engine_version":           "13.0",
		"instance_type":            "${local.ip_array_classes[0].instance_class}",
		"instance_storage":         "${local.ip_array_classes[0].storage_range[0].min}",
		"zone_id":                  "${local.zone_id}",
		"instance_charge_type":     "Postpaid",
		"instance_name":            "${var.name}",
		"vswitch_id":               "${local.vswitch_id}",
		"db_instance_storage_type": "cloud_essd",
		"category":                 "Basic",
		"security_ips":             []string{"10.0.0.1"},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(mergeStringInterfaceMap(baseConfig, map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24"},
						},
						{
							"name":         "partner",
							"security_ips": []string{"172.16.0.0/24"},
						},
					},
				})),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                  "PostgreSQL",
						"db_instance_ip_arrays.#": "2",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office":  {"10.10.10.0/24"},
						"partner": {"172.16.0.0/24"},
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
						{
							"name":         "partner",
							"security_ips": []string{"172.16.0.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "2",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office":  {"10.10.10.0/24", "10.10.12.0/24"},
						"partner": {"172.16.0.0/24"},
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// Removing a block deletes the group on PostgreSQL as well.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "partner"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// Renaming a block deletes the old group and creates the new one.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officepg",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officepg": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "office"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officepg", "10.10.10.0/24,10.10.12.0/24"),
				),
			},
			importAfterConfigStep(resourceId),
		},
	})
}

func TestAccAliCloudDBInstance_ipArraysSQLServer(t *testing.T) {
	acctest.PreCheck(t)

	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc-mssql-iparrays-%d", rand.Intn(100000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceIpArraysSQLServerConfigDependence())

	baseConfig := map[string]interface{}{
		"engine":                   "SQLServer",
		"engine_version":           "2012_std_ha",
		"instance_type":            "${local.ip_array_classes[0].instance_class}",
		"instance_storage":         "${local.ip_array_classes[0].storage_range[0].min}",
		"zone_id":                  "${local.zone_id}",
		"instance_charge_type":     "Postpaid",
		"instance_name":            "${var.name}",
		"vswitch_id":               "${local.vswitch_id}",
		"db_instance_storage_type": "cloud_essd",
		"category":                 "HighAvailability",
		"security_ips":             []string{"10.0.0.1"},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.RDSInstanceClassesSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(mergeStringInterfaceMap(baseConfig, map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24"},
						},
						{
							"name":         "partner",
							"security_ips": []string{"172.16.0.0/24"},
						},
					},
				})),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"engine":                  "SQLServer",
						"db_instance_ip_arrays.#": "2",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office":  {"10.10.10.0/24"},
						"partner": {"172.16.0.0/24"},
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
						{
							"name":         "partner",
							"security_ips": []string{"172.16.0.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "2",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office":  {"10.10.10.0/24", "10.10.12.0/24"},
						"partner": {"172.16.0.0/24"},
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// Removing a block deletes the group on SQL Server as well.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "office",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"office": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "partner"),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// Renaming a block deletes the old group and creates the new one.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_arrays": []map[string]interface{}{
						{
							"name":         "officesql",
							"security_ips": []string{"10.10.10.0/24", "10.10.12.0/24"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_ip_arrays.#": "1",
					}),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{
						"officesql": {"10.10.10.0/24", "10.10.12.0/24"},
					}),
					testAccCheckDBInstanceIpArrayDeleted(resourceId, "office"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "officesql", "10.10.10.0/24,10.10.12.0/24"),
				),
			},
			importAfterConfigStep(resourceId),
		},
	})
}

func TestAccAliCloudDBInstance_ipArraySingleGroup(t *testing.T) {
	acctest.PreCheck(t)

	var instance map[string]interface{}
	resourceId := "alicloud_db_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeDBInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc-dbinstance-iparray-single-%d", rand.Intn(100000))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceDBInstanceIpArraysConfigDependence("MySQL", "8.0", "HighAvailability", "cloud_essd"))

	singleGroupConfig := testAccDBInstanceIpArraysMysqlConfig()
	singleGroupConfig["security_ips"] = []string{"10.0.0.2", "10.0.0.3"}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(singleGroupConfig),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#":          "2",
						"db_instance_ip_arrays.#": "0",
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// Re-applying the same single-group configuration must produce an
				// empty plan even though the provider added the optional
				// db_instance_ip_arrays attribute.
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#":          "2",
						"db_instance_ip_arrays.#": "0",
					}),
				),
			},
			importAfterConfigStep(resourceId),
			{
				// AC2: moving the legacy attributes to a custom group writes the
				// addresses there and leaves the default group untouched.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"10.0.0.4", "10.0.0.5"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#":          "2",
						"db_instance_ip_arrays.#": "0",
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "legacygrp", "10.0.0.4,10.0.0.5"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "default", "10.0.0.2,10.0.0.3"),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				// AC2: an empty legacy list falls back to LOCAL_HOST_IP on the
				// selected custom group; the default group keeps its addresses and
				// state reads back the fallback.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#":          "1",
						"db_instance_ip_arrays.#": "0",
					}),
					testAccCheckDBInstanceIpArrayExists(resourceId, "legacygrp", "127.0.0.1"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "default", "10.0.0.2,10.0.0.3"),
					testAccCheckDBInstanceIpArrays(resourceId, map[string][]string{}),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				// The same explicit empty configuration is convergent after the
				// localhost read-back and must not rewrite the whitelist.
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			{
				// AC2: declaring the fallback address is stable, so the plan that
				// follows converges without another change.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_ip_array_name": "legacygrp",
					"security_ips":              []string{"127.0.0.1"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBInstanceIpArrayExists(resourceId, "legacygrp", "127.0.0.1"),
					testAccCheckDBInstanceIpArrayExists(resourceId, "default", "10.0.0.2,10.0.0.3"),
				),
			},
			importAfterCustomSelectorStep(resourceId),
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
			},
			importAfterCustomSelectorStep(resourceId),
		},
	})
}

// importAfterConfigStep verifies an import for a configuration that uses the
// default legacy selector. security_ips is read back from the default group and
// must match, so it is compared here.
func importAfterConfigStep(resourceId string) resource.TestStep {
	return resource.TestStep{
		ResourceName:            resourceId,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"db_is_ignore_case", "parameters", "encryption_key", "security_group_id", "storage_auto_scale", "storage_threshold", "storage_upper_bound", "db_instance_ip_arrays", "db_instance_ip_arrays_managed", "db_instance_ip_array_name", "db_instance_ip_array_attribute"},
		ImportStateCheck: func(states []*terraform.InstanceState) error {
			if len(states) != 1 {
				return fmt.Errorf("expected one imported state, got %d", len(states))
			}
			if got := states[0].Attributes["force_restart"]; got != "false" {
				return fmt.Errorf("import must preserve the local force_restart default, got %q", got)
			}
			if got := states[0].Attributes["security_group_ids.#"]; got != "0" {
				return fmt.Errorf("import must record an empty security group set, got security_group_ids.#=%q", got)
			}
			if got := states[0].Attributes["db_instance_ip_arrays.#"]; got != "" && got != "0" {
				return fmt.Errorf("import must not adopt whitelist groups, got db_instance_ip_arrays.#=%q", got)
			}
			if got := states[0].Attributes["db_instance_ip_arrays_managed.%"]; got != "" && got != "0" {
				return fmt.Errorf("import must not record whitelist group ownership, got db_instance_ip_arrays_managed.%%=%q", got)
			}
			return nil
		},
	}
}

// importAfterCustomSelectorStep verifies an import for a configuration whose
// legacy selector names a custom group. db_instance_ip_array_name is not
// importable, so Read resolves the legacy security_ips against the default
// group after import and the two values legitimately differ; both are excluded
// from the comparison. The whitelist block is still checked: import must not
// adopt any group.
func importAfterCustomSelectorStep(resourceId string) resource.TestStep {
	return resource.TestStep{
		ResourceName:            resourceId,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"db_is_ignore_case", "parameters", "encryption_key", "security_group_id", "storage_auto_scale", "storage_threshold", "storage_upper_bound", "db_instance_ip_arrays", "db_instance_ip_arrays_managed", "db_instance_ip_array_name", "db_instance_ip_array_attribute", "security_ips"},
		ImportStateCheck: func(states []*terraform.InstanceState) error {
			if len(states) != 1 {
				return fmt.Errorf("expected one imported state, got %d", len(states))
			}
			if got := states[0].Attributes["force_restart"]; got != "false" {
				return fmt.Errorf("import must preserve the local force_restart default, got %q", got)
			}
			if got := states[0].Attributes["security_group_ids.#"]; got != "0" {
				return fmt.Errorf("import must record an empty security group set, got security_group_ids.#=%q", got)
			}
			if got := states[0].Attributes["db_instance_ip_arrays.#"]; got != "" && got != "0" {
				return fmt.Errorf("import must not adopt whitelist groups, got db_instance_ip_arrays.#=%q", got)
			}
			if got := states[0].Attributes["db_instance_ip_arrays_managed.%"]; got != "" && got != "0" {
				return fmt.Errorf("import must not record whitelist group ownership, got db_instance_ip_arrays_managed.%%=%q", got)
			}
			return nil
		},
	}
}

func mergeStringInterfaceMap(base, override map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{}, len(base)+len(override))
	for k, v := range base {
		result[k] = v
	}
	for k, v := range override {
		result[k] = v
	}
	return result
}

type ipArrayWriteCall struct {
	name string
	ips  string
}

func rdsAccountTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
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
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("rds", endpoint)
	return client
}

func writeRdsParent(w http.ResponseWriter, status string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []map[string]interface{}{{"DBInstanceStatus": status, "DBInstanceId": "rm-test"}}}})
}

func writeRdsHTTP400Error(t *testing.T, w http.ResponseWriter, code, message string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	if err := json.NewEncoder(w).Encode(map[string]string{"Code": code, "Message": message}); err != nil {
		t.Error(err)
	}
}

func ipArrayCloudGroup(name, ips string) map[string]interface{} {
	return map[string]interface{}{
		"DBInstanceIPArrayName":      name,
		"SecurityIPList":             ips,
		"DBInstanceIPArrayAttribute": "",
	}
}

func dbInstanceProtocolManagedStateKey(name string) string {
	return "v1:" + base64.RawURLEncoding.EncodeToString([]byte(name))
}

func dbInstanceProtocolIPSet(raw string) map[string]bool {
	set := make(map[string]bool)
	for _, ip := range strings.Split(raw, ",") {
		if ip = strings.TrimSpace(ip); ip != "" {
			set[ip] = true
		}
	}
	return set
}

func dbInstanceIpArraySetValue(setType cty.Type, groups map[string][]string) cty.Value {
	elementType := setType.ElementType()
	attributeTypes := elementType.AttributeTypes()
	values := make([]cty.Value, 0, len(groups))
	for name, ips := range groups {
		ipValues := make([]cty.Value, 0, len(ips))
		for _, ip := range ips {
			ipValues = append(ipValues, cty.StringVal(ip))
		}
		attributes := make(map[string]cty.Value, len(attributeTypes))
		for attribute, attributeType := range attributeTypes {
			attributes[attribute] = cty.NullVal(attributeType)
		}
		attributes["name"] = cty.StringVal(name)
		attributes["security_ips"] = cty.SetVal(ipValues)
		values = append(values, cty.ObjectVal(attributes))
	}
	if len(values) == 0 {
		return cty.SetValEmpty(elementType)
	}
	return cty.SetVal(values)
}

func mustMsgpackValue(t *testing.T, value cty.Value, valueType cty.Type) []byte {
	t.Helper()
	raw, err := msgpack.Marshal(value, valueType)
	if err != nil {
		t.Fatalf("marshal cty value: %s", err)
	}
	return raw
}

func diagnosticsHaveError(diagnostics []*tfprotov5.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

func dbInstanceIpArraysStateValue(t *testing.T, attributeTypes map[string]cty.Type, arrays map[string][]string, managed map[string]string) cty.Value {
	t.Helper()
	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)
	// Keep the schema defaults stable so the update only touches the whitelist
	// groups and does not run the pay-type or deletion-protection branches.
	base["instance_charge_type"] = cty.StringVal("Postpaid")
	base["deletion_protection"] = cty.False
	base["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], arrays)
	if managed != nil {
		values := make(map[string]cty.Value, len(managed))
		for name, ips := range managed {
			values[dbInstanceProtocolManagedStateKey(name)] = cty.StringVal(ips)
		}
		base["db_instance_ip_arrays_managed"] = cty.MapVal(values)
	}
	return cty.ObjectVal(base)
}

func dbInstanceIpArraysRawManagedStateValue(t *testing.T, attributeTypes map[string]cty.Type, arrays map[string][]string, managed map[string]string) cty.Value {
	t.Helper()
	value := dbInstanceIpArraysStateValue(t, attributeTypes, arrays, nil)
	attributes := value.AsValueMap()
	raw := make(map[string]cty.Value, len(managed))
	for name, ips := range managed {
		raw[name] = cty.StringVal(ips)
	}
	attributes["db_instance_ip_arrays_managed"] = cty.MapVal(raw)
	return cty.ObjectVal(attributes)
}

func dbInstanceIpArraysProtocolConfig(t *testing.T, res *schema.Resource, config, declaredState cty.Value) cty.Value {
	t.Helper()
	configAttributes := config.AsValueMap()
	for name, attributeSchema := range res.Schema {
		if !attributeSchema.Optional || attributeSchema.Computed || name == "db_instance_ip_arrays" || !configAttributes[name].IsNull() {
			continue
		}
		declared := declaredState.GetAttr(name)
		if !declared.IsNull() {
			configAttributes[name] = declared
			continue
		}
		if attributeSchema.Default != nil {
			defaultValue, err := gocty.ToCtyValue(attributeSchema.Default, declaredState.Type().AttributeType(name))
			if err != nil {
				t.Fatalf("convert schema default for %s: %v", name, err)
			}
			configAttributes[name] = defaultValue
		}
	}
	return cty.ObjectVal(configAttributes)
}

func dbInstanceIpArraysProtocolProposed(res *schema.Resource, config, prior cty.Value) cty.Value {
	proposedAttributes := prior.AsValueMap()
	for name, attributeSchema := range res.Schema {
		configured := config.GetAttr(name)
		if !attributeSchema.Computed || (attributeSchema.Optional && !configured.IsNull()) {
			proposedAttributes[name] = configured
		}
	}
	return cty.ObjectVal(proposedAttributes)
}

func assertDBInstanceIpArraysProtocolConfig(t *testing.T, res *schema.Resource, config, prior, proposed cty.Value, refreshedPrior bool) {
	t.Helper()
	for name, attributeSchema := range res.Schema {
		configured := config.GetAttr(name)
		priorValue := prior.GetAttr(name)
		proposedValue := proposed.GetAttr(name)
		switch {
		case attributeSchema.Computed && !attributeSchema.Optional:
			assert.True(t, configured.IsNull(), "computed-only attribute %s must be null in Config", name)
			assert.True(t, proposedValue.RawEquals(priorValue), "computed-only attribute %s must preserve its refreshed proposed value", name)
		case attributeSchema.Computed && configured.IsNull():
			assert.True(t, proposedValue.RawEquals(priorValue), "omitted Optional+Computed attribute %s must preserve its refreshed proposed value", name)
		default:
			assert.True(t, proposedValue.RawEquals(configured), "configured attribute %s must have the same Config and ProposedNewState value", name)
		}
	}
	if refreshedPrior {
		for _, name := range []string{"db_instance_type", "status", "create_time", "templates"} {
			assert.False(t, prior.GetAttr(name).IsNull(), "the refreshed fixture must contain %s", name)
		}
	}
	assert.False(t, prior.GetAttr("instance_name").IsNull())
	assert.True(t, config.GetAttr("instance_name").RawEquals(prior.GetAttr("instance_name")), "ordinary configured attributes must retain their values")
}

// TestUnitAliCloudDBInstanceApplyFailureRollsBackNewGroup drives the real
// resource Update through the SDK gRPC ApplyResourceChange path against an
// in-process RDS endpoint. An existing managed group is changed and confirmed,
// then the second group write is accepted and its Running wait fails. The apply
// restores the existing group's old addresses and removes the new group. The
// failed state retains the planned set but the computed ownership map keeps its
// prior value. Cover leaves the new group visible, so rollback must pass its
// confirmed addresses to the Delete fallback. The retry then plans the same
// groups without a refusal, whereas an unowned group is refused.
func TestUnitAliCloudDBInstanceApplyFailureRollsBackNewGroup(t *testing.T) {
	rds.UseFastDBSecurityIpsAbsencePollingForTest(t)
	var officeIps atomic.Value
	officeIps.Store("10.10.10.0/24")
	var office2Ips atomic.Value
	office2Ips.Store("")
	var failWait int32
	var rolledBack int32
	var deleteAttempts []string
	var officeWrites []string

	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			items := []interface{}{ipArrayCloudGroup("office", officeIps.Load().(string))}
			if ips := office2Ips.Load().(string); ips != "" {
				items = append(items, ipArrayCloudGroup("office2", ips))
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": items},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeInstanceLinkedWhitelistTemplate":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			status := "Running"
			if atomic.LoadInt32(&failWait) == 1 {
				status = "Deleting"
			}
			writeRdsParent(w, status)
		case "ModifySecurityIps":
			name := r.Form.Get("DBInstanceIPArrayName")
			ips := r.Form.Get("SecurityIps")
			if name == "office2" {
				switch r.Form.Get("ModifyMode") {
				case "Cover":
					if ips == "" {
						// Cover is accepted but leaves the group visible, which requires
						// the Delete fallback to receive the confirmed addresses.
						atomic.StoreInt32(&failWait, 0)
					} else {
						office2Ips.Store(ips)
						atomic.StoreInt32(&failWait, 1)
					}
				case "Delete":
					deleteAttempts = append(deleteAttempts, r.Form.Get("ModifyMode")+":"+ips)
					if ips == "10.10.20.0/24" {
						office2Ips.Store("")
						atomic.AddInt32(&rolledBack, 1)
					}
				}
			} else {
				officeWrites = append(officeWrites, ips)
				officeIps.Store(ips)
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := Provider().ResourcesMap["alicloud_db_instance"]
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	prior := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	planned := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	config := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}}, nil)

	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, planned, valueType)},
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	t.Logf("apply diagnostics: %v", response.Diagnostics)
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "the Running wait error must surface as a diagnostic")
	assert.NotNil(t, response.NewState)
	newState, err := msgpack.Unmarshal(response.NewState.MsgPack, valueType)
	assert.NoError(t, err)

	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.False(t, managed.IsNull())
	assert.Equal(t, 1, managed.LengthInt(), "a failed apply must keep the prior ownership record")
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal(dbInstanceProtocolManagedStateKey("office"))).AsString())
	assert.Equal(t, "10.10.10.0/24", officeIps.Load().(string), "the failed state and cloud must both retain the prior addresses")
	assert.Equal(t, []string{"10.10.11.0/24", "10.10.10.0/24"}, officeWrites, "the confirmed change must be restored before the error is returned")
	assert.Equal(t, []string{"Delete:10.10.20.0/24"}, deleteAttempts, "rollback must invoke Delete with the confirmed addresses")
	assert.Equal(t, int32(1), atomic.LoadInt32(&rolledBack), "the group created by the failed apply must be rolled back")

	// The rollback leaves the cloud matched to the recorded state, so the retry
	// plans the same two groups again without being refused.
	retryConfig := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}}, nil)
	retryProposed := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	retryPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, retryProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, retryConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(retryPlan.Diagnostics), "the retry after the rollback must not be refused")
	retryValue, err := msgpack.Unmarshal(retryPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Equal(t, 2, retryValue.GetAttr("db_instance_ip_arrays").LengthInt())

	// Contrast: a group that exists without a recorded owner is still refused,
	// which is the regression this test guards. Model it by putting the group
	// back, as an apply that left an orphan or an outside change would.
	office2Ips.Store("10.10.20.0/24")
	unadvanced := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	configNext := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}, "office3": {"10.10.30.0/24"}}, nil)
	proposedUnadvanced := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}, "office2": {"10.10.20.0/24"}, "office3": {"10.10.30.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})
	refused, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, unadvanced, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposedUnadvanced, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configNext, valueType)},
	})
	assert.NoError(t, err)
	assert.True(t, diagnosticsHaveError(refused.Diagnostics), "an unrecorded existing group must be refused")
}
func TestUnitAliCloudDBInstanceTemplateConflictsSchema(t *testing.T) {
	res := Provider().ResourcesMap["alicloud_db_instance"]
	assert.Equal(t, []string{"template_id_list"}, res.Schema["db_instance_ip_arrays"].ConflictsWith)
	assert.Equal(t, []string{"db_instance_ip_arrays"}, res.Schema["template_id_list"].ConflictsWith)
}
func TestUnitAliCloudDBInstanceTemplateAdditionExpiredBudgetPrecedesWrites(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		t.Errorf("an exhausted update budget must precede every read and write: %s", r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	res := Provider().ResourcesMap["alicloud_db_instance"]
	res.Timeouts.Update = schema.DefaultTimeout(-time.Second)
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	withTemplate := func(value cty.Value) cty.Value {
		attributes := value.AsValueMap()
		attributes["template_id_list"] = cty.ListVal([]cty.Value{cty.NumberIntVal(1)})
		return cty.ObjectVal(attributes)
	}
	prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
	proposed := withTemplate(prior)
	config := withTemplate(dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil))

	plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	if diagnosticsHaveError(plan.Diagnostics) {
		t.Fatalf("plan failed before the apply regression: %v", plan.Diagnostics)
	}
	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_db_instance",
		PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState:   plan.PlannedState,
		PlannedPrivate: plan.PlannedPrivate,
		Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	if assert.True(t, diagnosticsHaveError(response.Diagnostics), "the exhausted budget must fail the real Apply") {
		assert.Contains(t, response.Diagnostics[0].Summary+response.Diagnostics[0].Detail, "budget is exhausted")
	}
	assert.Empty(t, actions, "only template_id_list changed; an exhausted budget must issue no template read, attach or other field write")
}

func TestUnitAliCloudDBInstanceTemplateSlowAttachSharesDeadlineWithWait(t *testing.T) {
	var attachCalls int32
	var detachCalls int32
	var refreshCalls int32
	var otherWrites int32
	refreshCancelled := make(chan struct{}, 1)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "AttachWhitelistTemplateToInstance":
			atomic.AddInt32(&attachCalls, 1)
			time.Sleep(600 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		case "DescribeDBInstanceAttribute":
			atomic.AddInt32(&refreshCalls, 1)
			select {
			case <-r.Context().Done():
				select {
				case refreshCancelled <- struct{}{}:
				default:
				}
			case <-time.After(5 * time.Second):
				t.Error("the instance refresh did not observe the original Update deadline")
				writeRdsParent(w, "Running")
			}
		case "DetachWhitelistTemplateToInstance":
			atomic.AddInt32(&detachCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
		default:
			atomic.AddInt32(&otherWrites, 1)
			t.Errorf("unexpected operation after the shared deadline: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := Provider().ResourcesMap["alicloud_db_instance"]
	res.Timeouts.Update = schema.DefaultTimeout(7 * time.Second)
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	withTemplate := func(value cty.Value) cty.Value {
		attributes := value.AsValueMap()
		attributes["template_id_list"] = cty.ListVal([]cty.Value{cty.NumberIntVal(1)})
		return cty.ObjectVal(attributes)
	}
	prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
	proposed := withTemplate(prior)
	config := withTemplate(dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil))
	plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(plan.Diagnostics), "the slow-attach Apply fixture must plan successfully")

	started := time.Now()
	response, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_db_instance",
		PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
		PlannedState:   plan.PlannedState,
		PlannedPrivate: plan.PlannedPrivate,
		Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "the non-Running refresh must fail at the original deadline")
	assert.Less(t, time.Since(started), 9*time.Second, "Attach and refresh must share one Update budget")
	assert.Equal(t, int32(1), atomic.LoadInt32(&attachCalls), "Attach must be attempted only once")
	assert.Equal(t, int32(1), atomic.LoadInt32(&refreshCalls), "the refresh must start with only the remaining budget and must not retry after expiry")
	assert.Equal(t, int32(0), atomic.LoadInt32(&detachCalls))
	assert.Equal(t, int32(0), atomic.LoadInt32(&otherWrites), "no later field write may start after the deadline")
	select {
	case <-refreshCancelled:
	case <-time.After(time.Second):
		t.Fatal("the in-flight instance refresh did not observe the shared deadline")
	}
}
func TestUnitAliCloudDBInstanceUnsupportedEnginePlanIsRejected(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	res := Provider().ResourcesMap["alicloud_db_instance"]
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	withEngine := func(value cty.Value, engine string) cty.Value {
		attributes := value.AsValueMap()
		attributes["engine"] = cty.StringVal(engine)
		return cty.ObjectVal(attributes)
	}

	for _, engine := range []string{"MariaDB", "PPAS"} {
		for _, removal := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/removal_%t", engine, removal), func(t *testing.T) {
				groups := map[string][]string{"office": {"10.10.10.0/24"}}
				var managed map[string]string
				if removal {
					groups = nil
					managed = map[string]string{"office": "10.10.10.0/24"}
				}
				prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
				if removal {
					prior = dbInstanceIpArraysStateValue(t, attributeTypes, map[string][]string{"office": {"10.10.10.0/24"}}, managed)
				}
				proposed := dbInstanceIpArraysStateValue(t, attributeTypes, groups, managed)
				config := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
				plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
					TypeName:         "alicloud_db_instance",
					PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, withEngine(prior, engine), valueType)},
					ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, withEngine(proposed, engine), valueType)},
					Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, withEngine(config, engine), valueType)},
				})
				assert.NoError(t, err)
				assert.True(t, diagnosticsHaveError(plan.Diagnostics), "an unsupported engine must fail during plan, including final removal")
			})
		}
	}
	assert.Empty(t, actions, "plan validation must reject unsupported engines before cloud reads")
}

// The group limit counts what the instance actually occupies: the undeletable
// default group always uses one of the 200 whitelist groups, and a legacy
// db_instance_ip_array_name distinct from it uses a second one. 199 block
// groups therefore fit only without a distinct legacy name, 198 still fit with
// one, and the refusal happens at plan time before any cloud read.
func TestUnitAliCloudDBInstanceIpArrayGroupLimitCountsReservedGroups(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "127.0.0.1")}}}); err != nil {
				t.Error(err)
			}
		case "DescribeInstanceLinkedWhitelistTemplate":
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	res := Provider().ResourcesMap["alicloud_db_instance"]
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	groups := func(count int) map[string][]string {
		result := make(map[string][]string, count)
		for i := 0; i < count; i++ {
			result[fmt.Sprintf("group%03d", i)] = []string{"10.0.0.1"}
		}
		return result
	}
	withLegacyName := func(value cty.Value, name string) cty.Value {
		attributes := value.AsValueMap()
		attributes["db_instance_ip_array_name"] = cty.StringVal(name)
		return cty.ObjectVal(attributes)
	}
	prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
	plan := func(config cty.Value) *tfprotov5.PlanResourceChangeResponse {
		response, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
		})
		assert.NoError(t, err)
		return response
	}

	// Only the default group is reserved, so the schema maximum of 199 blocks fits.
	response := plan(dbInstanceIpArraysStateValue(t, attributeTypes, groups(199), nil))
	assert.False(t, diagnosticsHaveError(response.Diagnostics), "199 groups must fit when only the default group is reserved: %v", response.Diagnostics)

	// A distinct legacy group name occupies a second group, so 198 blocks still fit.
	response = plan(withLegacyName(dbInstanceIpArraysStateValue(t, attributeTypes, groups(198), nil), "legacygrp"))
	assert.False(t, diagnosticsHaveError(response.Diagnostics), "198 groups must fit beside a distinct legacy group name: %v", response.Diagnostics)
	cloudReads := len(actions)

	// The same 199 blocks no longer fit beside a distinct legacy group name.
	response = plan(withLegacyName(dbInstanceIpArraysStateValue(t, attributeTypes, groups(199), nil), "legacygrp"))
	assert.True(t, diagnosticsHaveError(response.Diagnostics), "199 groups must not fit beside a distinct legacy group name")
	if assert.NotEmpty(t, response.Diagnostics) {
		assert.Contains(t, response.Diagnostics[0].Summary+response.Diagnostics[0].Detail, "supports at most 198 groups")
	}
	assert.Len(t, actions, cloudReads, "the group limit is a plan-time refusal and must not issue cloud reads")
}

// Group names that differ only in case name the same group, so the block set
// must refuse a case variant of a configured group, of the default group and of
// the legacy db_instance_ip_array_name, all at plan time.
func TestUnitAliCloudDBInstanceIpArrayNamesRejectCaseVariants(t *testing.T) {
	var actions []string
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		actions = append(actions, r.Form.Get("Action"))
		w.WriteHeader(http.StatusBadRequest)
	})
	res := Provider().ResourcesMap["alicloud_db_instance"]
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
	plan := func(groups map[string][]string, legacyName string) *tfprotov5.PlanResourceChangeResponse {
		config := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
		if legacyName != "" {
			attributes := config.AsValueMap()
			attributes["db_instance_ip_array_name"] = cty.StringVal(legacyName)
			config = cty.ObjectVal(attributes)
		}
		response, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
		})
		assert.NoError(t, err)
		return response
	}

	for _, tc := range []struct {
		name       string
		groups     map[string][]string
		legacyName string
		wantError  string
	}{
		{
			name:      "duplicate_case_variant",
			groups:    map[string][]string{"Alpha": {"10.0.0.1"}, "alpha": {"10.0.0.2"}},
			wantError: "compared case-insensitively",
		},
		{
			name:      "unicode_sigma_duplicate",
			groups:    map[string][]string{"Σ": {"10.0.0.1"}, "ς": {"10.0.0.2"}},
			wantError: "compared case-insensitively",
		},
		{
			name:      "unicode_long_s_duplicate",
			groups:    map[string][]string{"ſ": {"10.0.0.1"}, "S": {"10.0.0.2"}},
			wantError: "compared case-insensitively",
		},
		{
			name:      "default_case_variant_is_reserved",
			groups:    map[string][]string{"DEFAULT": {"10.0.0.1"}},
			wantError: `"DEFAULT" is reserved`,
		},
		{
			name:       "legacy_case_variant_is_reserved",
			groups:     map[string][]string{"LEGACYGRP": {"10.0.0.1"}},
			legacyName: "legacygrp",
			wantError:  `"LEGACYGRP" is reserved`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := plan(tc.groups, tc.legacyName)
			assert.True(t, diagnosticsHaveError(response.Diagnostics))
			if assert.NotEmpty(t, response.Diagnostics) {
				assert.Contains(t, response.Diagnostics[0].Summary+response.Diagnostics[0].Detail, tc.wantError)
			}
		})
	}
	assert.Empty(t, actions, "case-variant group names are a plan-time refusal and must not issue cloud reads")
}

func TestUnitAliCloudDBInstanceFinalRemovalPlanRejectsProtectedCloudState(t *testing.T) {
	for _, tc := range []struct {
		name        string
		attribute   string
		templates   []interface{}
		wantError   string
		wantActions []string
	}{
		{
			name:        "protected_attribute",
			attribute:   "hidden",
			wantError:   "nonempty attribute",
			wantActions: []string{"DescribeDBInstanceIPArrayList"},
		},
		{
			name:        "external_template",
			templates:   []interface{}{map[string]interface{}{"TemplateId": 1}},
			wantError:   "external whitelist template",
			wantActions: []string{"DescribeDBInstanceIPArrayList", "DescribeInstanceLinkedWhitelistTemplate"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions []string
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				action := r.Form.Get("Action")
				actions = append(actions, action)
				w.Header().Set("Content-Type", "application/json")
				switch action {
				case "DescribeDBInstanceIPArrayList":
					group := ipArrayCloudGroup("office", "10.10.10.0/24")
					group["DBInstanceIPArrayAttribute"] = tc.attribute
					if err := json.NewEncoder(w).Encode(map[string]interface{}{
						"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{ipArrayCloudGroup("default", "10.0.0.1"), group}},
					}); err != nil {
						t.Error(err)
					}
				case "DescribeInstanceLinkedWhitelistTemplate":
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{"Templates": tc.templates}}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected RDS action: %s", action)
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			res := Provider().ResourcesMap["alicloud_db_instance"]
			provider := &schema.Provider{
				Schema:       map[string]*schema.Schema{},
				ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
				ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
					return client, nil
				},
			}
			if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
				t.Fatalf("configure provider: %v", diags)
			}
			server := schema.NewGRPCProviderServer(provider)
			valueType := res.CoreConfigSchema().ImpliedType()
			attributeTypes := valueType.AttributeTypes()
			managed := map[string]string{"office": "10.10.10.0/24"}
			prior := dbInstanceIpArraysStateValue(t, attributeTypes, map[string][]string{"office": {"10.10.10.0/24"}}, managed)
			proposed := dbInstanceIpArraysStateValue(t, attributeTypes, nil, managed)
			config := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)

			plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_db_instance",
				PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
				ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
				Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			})
			assert.NoError(t, err)
			assert.True(t, diagnosticsHaveError(plan.Diagnostics))
			if assert.NotEmpty(t, plan.Diagnostics) {
				assert.Contains(t, plan.Diagnostics[0].Summary+plan.Diagnostics[0].Detail, tc.wantError)
			}
			assert.Equal(t, tc.wantActions, actions)
		})
	}
}

// An instance whose state was written before this attribute existed carries no
// block set and no ownership record. The upgrade path must still plan: a new
// group is accepted, while a group that already exists outside Terraform is
// refused instead of being adopted from the old state.
func TestUnitAliCloudDBInstanceOldStateWithoutIpArraysPlans(t *testing.T) {
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{
					"DBInstanceIPArray": []interface{}{
						ipArrayCloudGroup("default", "10.0.0.1"),
						ipArrayCloudGroup("external", "10.0.0.9"),
					},
				},
			}); err != nil {
				t.Error(err)
			}
		case "DescribeInstanceLinkedWhitelistTemplate":
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	res := Provider().ResourcesMap["alicloud_db_instance"]
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	// The old provider wrote neither db_instance_ip_arrays nor its ownership
	// record, so both attributes are absent from this prior state.
	prior := dbInstanceIpArraysOldStateValue(t, attributeTypes)

	plan := func(groups map[string][]string) *tfprotov5.PlanResourceChangeResponse {
		config := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
		proposed := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
		response, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
		})
		assert.NoError(t, err)
		return response
	}

	fresh := plan(map[string][]string{"office": {"10.10.10.0/24"}})
	assert.False(t, diagnosticsHaveError(fresh.Diagnostics), "a new group must be accepted from a state that predates the attribute")

	takeover := plan(map[string][]string{"external": {"10.0.0.9"}})
	assert.True(t, diagnosticsHaveError(takeover.Diagnostics), "an existing unmanaged group must not be adopted from an old state")
}

func TestUnitAliCloudDBInstanceIpArrayNameValidationStopsBeforeWrites(t *testing.T) {
	for _, tc := range []struct {
		name        string
		nameValue   cty.Value
		pathPattern string
		reason      string
	}{
		{name: "omitted name", nameValue: cty.NullVal(cty.String), pathPattern: `db_instance_ip_arrays(?:\.[0-9]+)?\.name`, reason: "non-empty"},
		{name: "empty name", nameValue: cty.StringVal(""), pathPattern: `db_instance_ip_arrays(?:\.[0-9]+)?\.name`, reason: "non-empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions []string
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				actions = append(actions, r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
			})
			res := Provider().ResourcesMap["alicloud_db_instance"]
			nameSchema := res.Schema["db_instance_ip_arrays"].Elem.(*schema.Resource).Schema["name"]
			assert.True(t, nameSchema.Optional)
			assert.False(t, nameSchema.Required)
			provider := &schema.Provider{
				Schema:       map[string]*schema.Schema{},
				ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
				ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
					return client, nil
				},
			}
			if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
				t.Fatalf("configure provider: %v", diags)
			}
			server := schema.NewGRPCProviderServer(provider)
			valueType := res.CoreConfigSchema().ImpliedType()
			attributeTypes := valueType.AttributeTypes()
			prior := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
			configAttributes := prior.AsValueMap()
			groupType := attributeTypes["db_instance_ip_arrays"].ElementType()
			groupAttributes := make(map[string]cty.Value)
			for name, attributeType := range groupType.AttributeTypes() {
				groupAttributes[name] = cty.NullVal(attributeType)
			}
			groupAttributes["name"] = tc.nameValue
			groupAttributes["security_ips"] = cty.SetVal([]cty.Value{cty.StringVal("10.10.10.0/24")})
			configAttributes["db_instance_ip_arrays"] = cty.SetVal([]cty.Value{cty.ObjectVal(groupAttributes)})
			config := cty.ObjectVal(configAttributes)

			plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_db_instance",
				PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
				ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
				Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			})
			if err != nil {
				t.Fatalf("plan failed at the protocol boundary: %v", err)
			}
			var detail strings.Builder
			for _, diagnostic := range plan.Diagnostics {
				if diagnostic != nil {
					detail.WriteString(diagnostic.Summary)
					detail.WriteString(diagnostic.Detail)
				}
			}
			assert.True(t, diagnosticsHaveError(plan.Diagnostics), "invalid group name must fail during plan: %s", detail.String())
			assert.Regexp(t, tc.pathPattern, detail.String())
			assert.Contains(t, detail.String(), tc.reason)
			assert.Empty(t, actions, "invalid group names must stop before every RDS API call")
		})
	}
}

func requireDBInstanceProtocolSuccess(t *testing.T, message string, diagnostics []*tfprotov5.Diagnostic) {
	t.Helper()
	if !diagnosticsHaveError(diagnostics) {
		return
	}
	for _, diagnostic := range diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Logf("%s: %s: %s", message, diagnostic.Summary, diagnostic.Detail)
		}
	}
	t.Fatal(message)
}

// The upgrade path must apply, record only the new group's ownership, preserve
// an existing unmanaged group, and produce a complete second plan with no diff
// or replacement. Apply and both plans use the real SDK gRPC protocol state.
func TestUnitAliCloudDBInstanceOldStateApplyThenPlanKeepsWhitelist(t *testing.T) {
	var officeIps atomic.Value
	officeIps.Store("")

	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "DescribeDBInstanceIPArrayList":
			items := []interface{}{
				ipArrayCloudGroup("default", "10.0.0.1"),
				ipArrayCloudGroup("external", "10.0.0.9"),
			}
			if ips := officeIps.Load().(string); ips != "" {
				items = append(items, ipArrayCloudGroup("office", ips))
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": items},
			}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			officeIps.Store(r.Form.Get("SecurityIps"))
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
			if !ok {
				t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(payload); err != nil {
				t.Error(err)
			}
		}
	})

	res := Provider().ResourcesMap["alicloud_db_instance"]
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	prior := dbInstanceIpArraysOldStateValue(t, attributeTypes)
	priorAttributes := prior.AsValueMap()
	priorAttributes["instance_name"] = cty.StringVal("tf-testAcc-dbinstance-upgrade")
	prior = cty.ObjectVal(priorAttributes)
	configurationRead, err := server.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
		TypeName:     "alicloud_db_instance",
		CurrentState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(configurationRead.Diagnostics))
	configurationState, err := msgpack.Unmarshal(configurationRead.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	config := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}}, nil)
	configAttributes := config.AsValueMap()
	configAttributes["instance_name"] = prior.GetAttr("instance_name")
	config = dbInstanceIpArraysProtocolConfig(t, res, cty.ObjectVal(configAttributes), configurationState)
	initialProposed := dbInstanceIpArraysProtocolProposed(res, config, configurationState)
	assertDBInstanceIpArraysProtocolConfig(t, res, config, configurationState, initialProposed, true)

	firstPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configurationState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, initialProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	requireDBInstanceProtocolSuccess(t, "a new group must be accepted from a state that predates the attribute", firstPlan.Diagnostics)

	apply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_db_instance",
		PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configurationState, valueType)},
		PlannedState: firstPlan.PlannedState,
		Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	requireDBInstanceProtocolSuccess(t, "the upgrade apply must succeed", apply.Diagnostics)
	if apply.NewState == nil {
		t.Fatal("the upgrade apply must return a new state")
	}
	newState, err := msgpack.Unmarshal(apply.NewState.MsgPack, valueType)
	assert.NoError(t, err)

	arrays := newState.GetAttr("db_instance_ip_arrays")
	assert.False(t, arrays.IsNull())
	assert.Equal(t, 1, arrays.LengthInt(), "the applied group must stay in state")
	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.False(t, managed.IsNull())
	assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal(dbInstanceProtocolManagedStateKey("office"))).AsString(), "the apply must record the group it wrote")
	assert.NotContains(t, managed.AsValueMap(), dbInstanceProtocolManagedStateKey("external"), "the apply must not adopt the existing unmanaged group")

	retention := newState.GetAttr("sql_collector_config_value")
	if !retention.IsNull() {
		value, _ := retention.AsBigFloat().Int64()
		assert.Contains(t, []int{30, 180, 365, 1095, 1825}, int(value), "the disabled collector retention must not be stored as an invalid value")
	}

	secondProposed := dbInstanceIpArraysProtocolProposed(res, config, newState)
	assertDBInstanceIpArraysProtocolConfig(t, res, config, newState, secondProposed, true)
	secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, secondProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(secondPlan.Diagnostics), "the plan after the upgrade must not be refused")
	planned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Empty(t, secondPlan.RequiresReplace, "the plan after the upgrade must not replace the instance")
	assert.True(t, planned.RawEquals(newState), "the complete planned state after the upgrade must have no residual diff")
	assert.NotContains(t, planned.GetAttr("db_instance_ip_arrays_managed").AsValueMap(), dbInstanceProtocolManagedStateKey("external"), "the second plan must not adopt the existing unmanaged group")
}

func TestUnitAliCloudDBInstanceRawOwnershipUpgradeFullProtocol(t *testing.T) {
	rds.UseFastDBSecurityIpsAbsencePollingForTest(t)
	// The public timeout still bounds the shortened Cover fallback window.
	var mu sync.Mutex
	cloud := map[string]string{"office": "10.10.10.0/24"}
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		switch action {
		case "DescribeDBInstanceIPArrayList":
			mu.Lock()
			items := []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}
			for name, ips := range cloud {
				items = append(items, ipArrayCloudGroup(name, ips))
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": items}}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			name := r.Form.Get("DBInstanceIPArrayName")
			ips := r.Form.Get("SecurityIps")
			mu.Lock()
			switch r.Form.Get("ModifyMode") {
			case "Cover":
				if ips != "" {
					cloud[name] = ips
				}
			case "Delete":
				delete(cloud, name)
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			payload, ok := dbInstanceReadStubPayload(action)
			if !ok {
				t.Errorf("unexpected RDS action: %s", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(payload); err != nil {
				t.Error(err)
			}
		}
	})

	res := Provider().ResourcesMap["alicloud_db_instance"]
	res.Timeouts.Update = schema.DefaultTimeout(20 * time.Second)
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	prior := dbInstanceIpArraysRawManagedStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}},
		map[string]string{"office": "10.10.10.0/24"})

	refreshed, err := server.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
		TypeName:     "alicloud_db_instance",
		CurrentState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(refreshed.Diagnostics))
	refreshedState, err := msgpack.Unmarshal(refreshed.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Equal(t, "10.10.10.0/24", refreshedState.GetAttr("db_instance_ip_arrays_managed").Index(cty.StringVal(dbInstanceProtocolManagedStateKey("office"))).AsString(), "refresh must preserve ownership while encoding its state key")

	stableAttributes := refreshedState.AsValueMap()
	for name, empty := range map[string]cty.Value{
		"security_group_ids": cty.SetValEmpty(attributeTypes["security_group_ids"].ElementType()),
		"parameters":         cty.SetValEmpty(attributeTypes["parameters"].ElementType()),
		"pg_hba_conf":        cty.SetValEmpty(attributeTypes["pg_hba_conf"].ElementType()),
		"babelfish_config":   cty.SetValEmpty(attributeTypes["babelfish_config"].ElementType()),
		"serverless_config":  cty.ListValEmpty(attributeTypes["serverless_config"].ElementType()),
		"force_restart":      cty.False,
	} {
		if stableAttributes[name].IsNull() {
			stableAttributes[name] = empty
		}
	}
	stableAttributes["db_instance_ip_arrays_managed"] = cty.MapVal(map[string]cty.Value{
		"office": cty.StringVal("10.10.10.0/24"),
	})
	stablePrior := cty.ObjectVal(stableAttributes)
	stableConfigAttributes := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.10.0/24"}}, nil).AsValueMap()
	stableConfigAttributes["instance_name"] = stablePrior.GetAttr("instance_name")
	stableConfig := dbInstanceIpArraysProtocolConfig(t, res, cty.ObjectVal(stableConfigAttributes), stablePrior)
	stableProposed := dbInstanceIpArraysProtocolProposed(res, stableConfig, stablePrior)
	assertDBInstanceIpArraysProtocolConfig(t, res, stableConfig, stablePrior, stableProposed, true)
	unchangedPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, stablePrior, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, stableProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, stableConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(unchangedPlan.Diagnostics), "raw ownership must keep an unchanged configuration plannable")
	unchanged, err := msgpack.Unmarshal(unchangedPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	residualAttributes := make([]string, 0)
	for name := range attributeTypes {
		if !unchanged.GetAttr(name).RawEquals(stablePrior.GetAttr(name)) {
			residualAttributes = append(residualAttributes, name)
		}
	}
	assert.True(t, unchanged.RawEquals(stablePrior), "an unchanged raw-key state must not produce a residual diff; differing attributes: %v", residualAttributes)

	planAndApply := func(priorState, config cty.Value) cty.Value {
		t.Helper()
		configAttributes := stableConfig.AsValueMap()
		configAttributes["db_instance_ip_arrays"] = config.GetAttr("db_instance_ip_arrays")
		currentConfig := cty.ObjectVal(configAttributes)
		stableProposed := dbInstanceIpArraysProtocolProposed(res, currentConfig, priorState)
		assertDBInstanceIpArraysProtocolConfig(t, res, currentConfig, priorState, stableProposed, true)
		plan, planErr := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, priorState, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, stableProposed, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, currentConfig, valueType)},
		})
		assert.NoError(t, planErr)
		assert.False(t, diagnosticsHaveError(plan.Diagnostics))
		applied, applyErr := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
			TypeName:       "alicloud_db_instance",
			PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, priorState, valueType)},
			PlannedState:   plan.PlannedState,
			PlannedPrivate: plan.PlannedPrivate,
			Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, currentConfig, valueType)},
		})
		assert.NoError(t, applyErr)
		assert.False(t, diagnosticsHaveError(applied.Diagnostics))
		state, stateErr := msgpack.Unmarshal(applied.NewState.MsgPack, valueType)
		assert.NoError(t, stateErr)
		return state
	}

	updateConfig := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"office": {"10.10.11.0/24"}}, nil)
	updated := planAndApply(stablePrior, updateConfig)
	assert.Equal(t, "10.10.11.0/24", updated.GetAttr("db_instance_ip_arrays_managed").Index(cty.StringVal(dbInstanceProtocolManagedStateKey("office"))).AsString(), "continued updates must retain raw-key ownership")

	renameConfig := dbInstanceIpArraysStateValue(t, attributeTypes,
		map[string][]string{"partner": {"10.10.12.0/24"}}, nil)
	renamed := planAndApply(updated, renameConfig)
	renameOwnership := renamed.GetAttr("db_instance_ip_arrays_managed").AsValueMap()
	assert.NotContains(t, renameOwnership, dbInstanceProtocolManagedStateKey("office"))
	assert.Equal(t, "10.10.12.0/24", renameOwnership[dbInstanceProtocolManagedStateKey("partner")].AsString())

	removalConfig := dbInstanceIpArraysStateValue(t, attributeTypes, nil, nil)
	removed := planAndApply(renamed, removalConfig)
	assert.Equal(t, 0, removed.GetAttr("db_instance_ip_arrays").LengthInt())
	mu.Lock()
	assert.Empty(t, cloud, "rename and final removal must continue to delete the groups owned by the raw-key predecessor state")
	mu.Unlock()
}

func TestUnitAliCloudDBInstanceSpecialCharacterOwnershipFullProtocol(t *testing.T) {
	rds.UseFastDBSecurityIpsAbsencePollingForTest(t)
	// Eight removals share this public budget; the final Cover window leaves time for Delete.
	names := []string{"office.prod", "office", "%", "#", "100%ready", "%25", "%23", "办公室"}
	groups := make(map[string][]string, len(names))
	for _, name := range names {
		groups[name] = []string{"10.10.10.0/24"}
	}

	var mu sync.Mutex
	cloud := make(map[string]string)
	deleteModes := make(map[string][]string)
	client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		action := r.Form.Get("Action")
		switch action {
		case "DescribeDBInstanceIPArrayList":
			mu.Lock()
			items := []interface{}{ipArrayCloudGroup("default", "10.0.0.1")}
			for name, ips := range cloud {
				items = append(items, ipArrayCloudGroup(name, ips))
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Items": map[string]interface{}{"DBInstanceIPArray": items},
			}); err != nil {
				t.Error(err)
			}
		case "ModifySecurityIps":
			name := r.Form.Get("DBInstanceIPArrayName")
			ips := r.Form.Get("SecurityIps")
			mode := r.Form.Get("ModifyMode")
			mu.Lock()
			switch {
			case mode == "Cover" && ips != "":
				cloud[name] = ips
			case mode == "Delete":
				delete(cloud, name)
				deleteModes[name] = append(deleteModes[name], mode)
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Error(err)
			}
		default:
			payload, ok := dbInstanceReadStubPayload(action)
			if !ok {
				t.Errorf("unexpected RDS action: %s", action)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(payload); err != nil {
				t.Error(err)
			}
		}
	})

	res := Provider().ResourcesMap["alicloud_db_instance"]
	res.Timeouts.Update = schema.DefaultTimeout(20 * time.Second)
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
		ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
		t.Fatalf("configure provider: %v", diags)
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()
	prior := dbInstanceIpArraysOldStateValue(t, attributeTypes)
	priorAttributes := prior.AsValueMap()
	priorAttributes["instance_name"] = cty.StringVal("tf-testAcc-dbinstance-upgrade")
	prior = cty.ObjectVal(priorAttributes)
	configurationRead, err := server.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
		TypeName:     "alicloud_db_instance",
		CurrentState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(configurationRead.Diagnostics))
	configurationState, err := msgpack.Unmarshal(configurationRead.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	config := dbInstanceIpArraysStateValue(t, attributeTypes, groups, nil)
	configAttributes := config.AsValueMap()
	configAttributes["instance_name"] = prior.GetAttr("instance_name")
	config = dbInstanceIpArraysProtocolConfig(t, res, cty.ObjectVal(configAttributes), configurationState)
	initialProposed := dbInstanceIpArraysProtocolProposed(res, config, configurationState)
	assertDBInstanceIpArraysProtocolConfig(t, res, config, configurationState, initialProposed, true)

	firstPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configurationState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, initialProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	requireDBInstanceProtocolSuccess(t, "special-character groups must plan", firstPlan.Diagnostics)
	apply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_db_instance",
		PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, configurationState, valueType)},
		PlannedState:   firstPlan.PlannedState,
		PlannedPrivate: firstPlan.PlannedPrivate,
		Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	requireDBInstanceProtocolSuccess(t, "special-character groups must apply", apply.Diagnostics)
	if apply.NewState == nil {
		t.Fatal("special-character apply must return a new state")
	}
	newState, err := msgpack.Unmarshal(apply.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	managed := newState.GetAttr("db_instance_ip_arrays_managed")
	assert.Equal(t, len(names), managed.LengthInt())
	for _, name := range names {
		assert.Equal(t, "10.10.10.0/24", managed.Index(cty.StringVal(dbInstanceProtocolManagedStateKey(name))).AsString())
	}

	secondProposed := dbInstanceIpArraysProtocolProposed(res, config, newState)
	assertDBInstanceIpArraysProtocolConfig(t, res, config, newState, secondProposed, true)
	secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, secondProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(secondPlan.Diagnostics))
	planned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.True(t, planned.RawEquals(newState), "encoded ownership keys must not cause a residual diff")

	removalConfigAttributes := config.AsValueMap()
	removalConfigAttributes["db_instance_ip_arrays"] = dbInstanceIpArraySetValue(attributeTypes["db_instance_ip_arrays"], nil)
	removalConfig := cty.ObjectVal(removalConfigAttributes)
	removalProposed := dbInstanceIpArraysProtocolProposed(res, removalConfig, newState)
	assertDBInstanceIpArraysProtocolConfig(t, res, removalConfig, newState, removalProposed, true)
	removalPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "alicloud_db_instance",
		PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, removalProposed, valueType)},
		Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, removalConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(removalPlan.Diagnostics), "all encoded ownership records must remain removable")
	removed, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "alicloud_db_instance",
		PriorState:     &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, newState, valueType)},
		PlannedState:   removalPlan.PlannedState,
		PlannedPrivate: removalPlan.PlannedPrivate,
		Config:         &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, removalConfig, valueType)},
	})
	assert.NoError(t, err)
	assert.False(t, diagnosticsHaveError(removed.Diagnostics), "every special-character group must be removed")
	removedState, err := msgpack.Unmarshal(removed.NewState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.Equal(t, 0, removedState.GetAttr("db_instance_ip_arrays").LengthInt())
	if ownership := removedState.GetAttr("db_instance_ip_arrays_managed"); !ownership.IsNull() {
		assert.Equal(t, 0, ownership.LengthInt())
	}
	mu.Lock()
	assert.Empty(t, cloud)
	for _, name := range names {
		assert.Contains(t, deleteModes[name], "Delete", "removal must retain the exact API group name for %q", name)
	}
	mu.Unlock()
}

// dbInstanceReadStubPayload answers the read-only RDS actions that
// resourceAliCloudDBInstanceRead performs for a running Postpaid MySQL instance
// with no optional feature enabled. The upgrade protocol test needs it because a
// successful apply reads the instance back before it returns state.
func dbInstanceReadStubPayload(action string) (map[string]interface{}, bool) {
	switch action {
	case "DescribeInstanceLinkedWhitelistTemplate":
		return map[string]interface{}{"Data": map[string]interface{}{"Templates": []interface{}{}}}, true
	case "DescribeDBInstanceIPArrayList":
		return map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
			map[string]interface{}{"DBInstanceIPArrayName": "default", "SecurityIPList": "10.0.0.1"},
		}}}, true
	case "DescribeDBInstanceTDE":
		return map[string]interface{}{"TDEStatus": "Disabled"}, true
	case "DescribeDBInstanceAttribute":
		return map[string]interface{}{"Items": map[string]interface{}{"DBInstanceAttribute": []interface{}{
			map[string]interface{}{
				"DBInstanceId":            "rm-test",
				"DBInstanceStatus":        "Running",
				"Engine":                  "MySQL",
				"EngineVersion":           "8.0",
				"DBInstanceClass":         "rds.mysql.s2.large",
				"DBInstanceStorage":       20,
				"DBInstanceStorageType":   "cloud_essd",
				"DBInstanceType":          "Primary",
				"SecurityIPMode":          "normal",
				"Port":                    "3306",
				"ZoneId":                  "cn-hangzhou-h",
				"CreationTime":            "2026-11-10T00:00:00Z",
				"PayType":                 "Postpaid",
				"VpcId":                   "vpc-test",
				"VSwitchId":               "vsw-test",
				"Category":                "HighAvailability",
				"DBInstanceDescription":   "tf-testAcc-dbinstance-upgrade",
				"MaintainTime":            "18:00Z-19:00Z",
				"AutoUpgradeMinorVersion": "Auto",
				"CurrentKernelVersion":    "20240101",
				"DeletionProtection":      false,
				"ResourceGroupId":         "rg-test",
				"SlaveZones":              map[string]interface{}{"SlaveZone": []interface{}{map[string]interface{}{"ZoneId": "cn-hangzhou-h"}}},
				"Extra":                   map[string]interface{}{"RecoveryModel": "Advanced"},
				"ServerlessConfig":        map[string]interface{}{},
			},
		}}}, true
	case "DescribeTags":
		return map[string]interface{}{"Items": map[string]interface{}{"TagInfos": []interface{}{}}}, true
	case "DescribeDBInstanceMonitor":
		return map[string]interface{}{"Period": "60"}, true
	case "DescribeSQLCollectorPolicy":
		return map[string]interface{}{"SQLCollectorStatus": "Disabled"}, true
	case "DescribeSQLCollectorRetention":
		return map[string]interface{}{"ConfigValue": "0"}, true
	case "DescribeDBInstanceNetInfo":
		return map[string]interface{}{"DBInstanceNetInfos": map[string]interface{}{"DBInstanceNetInfo": []interface{}{
			map[string]interface{}{"IPType": "Private", "IPAddress": "10.0.0.1"},
		}}}, true
	case "DescribeDBInstanceHAConfig":
		return map[string]interface{}{"HostInstanceInfos": map[string]interface{}{"NodeInfo": []interface{}{
			map[string]interface{}{"NodeType": "Master", "NodeId": "rm-test"},
		}}}, true
	case "DescribeParameters":
		return map[string]interface{}{
			"RunningParameters": map[string]interface{}{"DBInstanceParameter": []interface{}{}},
			"ConfigParameters":  map[string]interface{}{"DBInstanceParameter": []interface{}{}},
		}, true
	case "DescribeHASwitchConfig":
		return map[string]interface{}{"HAConfig": "Disable", "ManualHATime": ""}, true
	case "DescribeHADiagnoseConfig":
		return map[string]interface{}{"TcpConnectionType": "proxy"}, true
	case "DescribeSecurityGroupConfiguration":
		return map[string]interface{}{"Items": map[string]interface{}{"EcsSecurityGroupRelation": []interface{}{}}}, true
	case "DescribeDBInstanceSSL":
		return map[string]interface{}{}, true
	}
	return nil, false
}

// dbInstanceIpArraysOldStateValue builds the prior state an older provider
// version wrote: the whitelist block and its ownership record did not exist yet,
// so both attributes are absent instead of holding an empty value.
func dbInstanceIpArraysOldStateValue(t *testing.T, attributeTypes map[string]cty.Type) cty.Value {
	t.Helper()
	base := make(map[string]cty.Value, len(attributeTypes))
	for name, attributeType := range attributeTypes {
		base[name] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)
	base["instance_charge_type"] = cty.StringVal("Postpaid")
	base["deletion_protection"] = cty.False
	return cty.ObjectVal(base)
}

// dbInstanceLegacySecurityIpsStateValue builds a state for the legacy whitelist
// attributes. A nil ips slice leaves security_ips absent (the attribute is
// unset in the configuration); an empty non-nil slice is the explicitly empty
// list.
func dbInstanceLegacySecurityIpsStateValue(t *testing.T, attributeTypes map[string]cty.Type, ips []string, name string) cty.Value {
	t.Helper()
	base := make(map[string]cty.Value, len(attributeTypes))
	for attributeName, attributeType := range attributeTypes {
		base[attributeName] = cty.NullVal(attributeType)
	}
	base["id"] = cty.StringVal("rm-test")
	base["engine"] = cty.StringVal("MySQL")
	base["engine_version"] = cty.StringVal("8.0")
	base["instance_type"] = cty.StringVal("rds.mysql.s2.large")
	base["instance_storage"] = cty.NumberIntVal(20)
	base["instance_charge_type"] = cty.StringVal("Postpaid")
	base["deletion_protection"] = cty.False
	base["db_instance_ip_array_name"] = cty.StringVal(name)
	if ips != nil {
		if len(ips) == 0 {
			base["security_ips"] = cty.SetValEmpty(attributeTypes["security_ips"].ElementType())
		} else {
			values := make([]cty.Value, 0, len(ips))
			for _, ip := range ips {
				values = append(values, cty.StringVal(ip))
			}
			base["security_ips"] = cty.SetVal(values)
		}
	}
	return cty.ObjectVal(base)
}

// TestUnitAliCloudDBInstanceExplicitEmptySecurityIpsPlansComputedFallback drives
// the SDK gRPC plan entry for the legacy whitelist fallback. An explicitly empty
// security_ips list must be planned as computed: the provider writes
// LOCAL_HOST_IP and reads it back, and Terraform only keeps that read-back when
// the planned value is unknown. A known planned empty set makes Terraform drop
// the fallback and report security_ips.# as zero.
func TestUnitAliCloudDBInstanceExplicitEmptySecurityIpsPlansComputedFallback(t *testing.T) {
	res := Provider().ResourcesMap["alicloud_db_instance"]
	provider := &schema.Provider{
		Schema:       map[string]*schema.Schema{},
		ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
	}
	server := schema.NewGRPCProviderServer(provider)
	valueType := res.CoreConfigSchema().ImpliedType()
	attributeTypes := valueType.AttributeTypes()

	plan := func(prior, proposed, config cty.Value) *tfprotov5.PlanResourceChangeResponse {
		response, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
			TypeName:         "alicloud_db_instance",
			PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
			ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, proposed, valueType)},
			Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
		})
		assert.NoError(t, err)
		return response
	}

	prior := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, []string{"10.0.0.4", "10.0.0.5"}, "legacygrp")

	explicitEmpty := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, []string{}, "legacygrp")
	response := plan(prior, explicitEmpty, explicitEmpty)
	assert.False(t, diagnosticsHaveError(response.Diagnostics), "planning the explicit empty list must not fail: %v", response.Diagnostics)
	planned, err := msgpack.Unmarshal(response.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.False(t, planned.GetAttr("security_ips").IsKnown(),
		"the first explicit empty list must be planned as computed so the LOCAL_HOST_IP read-back is kept in state")

	localhostPrior := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, []string{rds.LOCAL_HOST_IP}, "legacygrp")
	response = plan(localhostPrior, explicitEmpty, explicitEmpty)
	assert.False(t, diagnosticsHaveError(response.Diagnostics), "planning explicit empty after the localhost read-back must not fail: %v", response.Diagnostics)
	planned, err = msgpack.Unmarshal(response.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.True(t, planned.GetAttr("security_ips").RawEquals(localhostPrior.GetAttr("security_ips")), "explicit empty must keep the localhost fallback known and unchanged in the next plan")

	absent := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, nil, "legacygrp")
	response = plan(prior, absent, absent)
	assert.False(t, diagnosticsHaveError(response.Diagnostics), "planning an unset security_ips must not fail: %v", response.Diagnostics)
	planned, err = msgpack.Unmarshal(response.PlannedState.MsgPack, valueType)
	assert.NoError(t, err)
	assert.True(t, planned.GetAttr("security_ips").IsKnown(),
		"an unset security_ips keeps the cloud value and must not be planned as the fallback")
}

func TestUnitAliCloudDBInstanceLegacySecurityIpsApplyRequests(t *testing.T) {
	for _, tc := range []struct {
		name           string
		configIps      []string
		instanceName   string
		firstErrorCode string
		wantRequest    bool
		wantRequests   int
		wantIps        string
		wantStateIps   []string
		wantError      string
	}{
		{name: "unset preserves cloud value", configIps: nil, wantStateIps: []string{"10.0.0.4", "10.0.0.5"}},
		{name: "explicit empty writes localhost", configIps: []string{}, wantRequest: true, wantIps: rds.LOCAL_HOST_IP, wantStateIps: []string{rds.LOCAL_HOST_IP}},
		{name: "nonempty writes declared addresses", configIps: []string{"10.0.0.8", "10.0.0.9"}, wantRequest: true, wantIps: "10.0.0.8,10.0.0.9", wantStateIps: []string{"10.0.0.8", "10.0.0.9"}},
		{name: "retry master state", configIps: []string{"10.0.0.8"}, firstErrorCode: "IncorrectMasterDBInstanceState", wantRequest: true, wantRequests: 2, wantIps: "10.0.0.8", wantStateIps: []string{"10.0.0.8"}},
		{name: "retry instance state", configIps: []string{"10.0.0.8"}, firstErrorCode: "IncorrectDBInstanceState", wantRequest: true, wantRequests: 2, wantIps: "10.0.0.8", wantStateIps: []string{"10.0.0.8"}},
		{name: "retry status format", configIps: []string{"10.0.0.8"}, firstErrorCode: "InvalideStatus.Format", wantRequest: true, wantRequests: 2, wantIps: "10.0.0.8", wantStateIps: []string{"10.0.0.8"}},
		{name: "terminal malformed address", configIps: []string{"not-an-address"}, firstErrorCode: "InvalidSecurityIps.MalFormed", wantRequest: true, wantRequests: 1, wantError: "InvalidSecurityIps.MalFormed"},
		{name: "unrelated update preserves whitelist", configIps: []string{"10.0.0.4", "10.0.0.5"}, instanceName: "tf-test-renamed", wantStateIps: []string{"10.0.0.4", "10.0.0.5"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var requests []ipArrayWriteCall
			var legacyIps atomic.Value
			legacyIps.Store("10.0.0.4,10.0.0.5")
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Form.Get("Action") {
				case "DescribeDBInstanceIPArrayList":
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{"Items": map[string]interface{}{"DBInstanceIPArray": []interface{}{
						ipArrayCloudGroup("default", "10.0.0.1"),
						ipArrayCloudGroup("legacygrp", legacyIps.Load().(string)),
					}}}); err != nil {
						t.Error(err)
					}
				case "ModifySecurityIps":
					mu.Lock()
					requests = append(requests, ipArrayWriteCall{name: r.Form.Get("DBInstanceIPArrayName"), ips: r.Form.Get("SecurityIps")})
					mu.Unlock()
					if tc.firstErrorCode != "" && len(requests) == 1 {
						writeRdsHTTP400Error(t, w, tc.firstErrorCode, "retryable state or terminal parameter fixture")
						return
					}
					legacyIps.Store(r.Form.Get("SecurityIps"))
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				case "ModifyDBInstanceDescription":
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
						t.Error(err)
					}
				default:
					payload, ok := dbInstanceReadStubPayload(r.Form.Get("Action"))
					if !ok {
						t.Errorf("unexpected RDS action: %s", r.Form.Get("Action"))
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(payload); err != nil {
						t.Error(err)
					}
				}
			})

			res := Provider().ResourcesMap["alicloud_db_instance"]
			provider := &schema.Provider{
				Schema:       map[string]*schema.Schema{},
				ResourcesMap: map[string]*schema.Resource{"alicloud_db_instance": res},
				ConfigureContextFunc: func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
					return client, nil
				},
			}
			if diags := provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diags.HasError() {
				t.Fatalf("configure provider: %v", diags)
			}
			server := schema.NewGRPCProviderServer(provider)
			valueType := res.CoreConfigSchema().ImpliedType()
			attributeTypes := valueType.AttributeTypes()
			prior := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, []string{"10.0.0.4", "10.0.0.5"}, "legacygrp")
			config := dbInstanceLegacySecurityIpsStateValue(t, attributeTypes, tc.configIps, "legacygrp")
			if tc.instanceName != "" {
				withName := func(value cty.Value, name string) cty.Value {
					attributes := value.AsValueMap()
					attributes["instance_name"] = cty.StringVal(name)
					return cty.ObjectVal(attributes)
				}
				prior = withName(prior, "tf-test-original")
				config = withName(config, tc.instanceName)
			}

			plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_db_instance",
				PriorState:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
				ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
				Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			})
			assert.NoError(t, err)
			if diagnosticsHaveError(plan.Diagnostics) {
				t.Fatalf("plan failed: %v", plan.Diagnostics)
			}
			apply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName:     "alicloud_db_instance",
				PriorState:   &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, prior, valueType)},
				PlannedState: plan.PlannedState,
				Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
			})
			assert.NoError(t, err)
			if tc.wantError != "" {
				assert.True(t, diagnosticsHaveError(apply.Diagnostics), "the terminal parameter error must reach the caller")
				if assert.NotEmpty(t, apply.Diagnostics) {
					assert.Contains(t, apply.Diagnostics[0].Summary+apply.Diagnostics[0].Detail, tc.wantError)
				}
				mu.Lock()
				assert.Len(t, requests, tc.wantRequests, "a terminal parameter error must not be retried")
				mu.Unlock()
				return
			}
			if diagnosticsHaveError(apply.Diagnostics) {
				t.Fatalf("apply failed: %v", apply.Diagnostics)
			}

			mu.Lock()
			actualRequests := append([]ipArrayWriteCall(nil), requests...)
			mu.Unlock()
			wantRequests := tc.wantRequests
			if wantRequests == 0 && tc.wantRequest {
				wantRequests = 1
			}
			if !tc.wantRequest {
				assert.Empty(t, actualRequests, "this path must not issue ModifySecurityIps")
			} else {
				if assert.Len(t, actualRequests, wantRequests) {
					assert.Equal(t, "legacygrp", actualRequests[0].name)
					assert.Equal(t, dbInstanceProtocolIPSet(tc.wantIps), dbInstanceProtocolIPSet(actualRequests[0].ips), "the serialized SecurityIps request value must contain exactly the declared fallback or addresses")
				}
			}
			newState, err := msgpack.Unmarshal(apply.NewState.MsgPack, valueType)
			assert.NoError(t, err)
			stateIps := newState.GetAttr("security_ips")
			assert.False(t, stateIps.IsNull())
			actualStateIps := make([]string, 0, stateIps.LengthInt())
			for _, value := range stateIps.AsValueSlice() {
				actualStateIps = append(actualStateIps, value.AsString())
			}
			assert.ElementsMatch(t, tc.wantStateIps, actualStateIps)

			if tc.configIps != nil && len(tc.configIps) == 0 {
				secondPlan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
					TypeName:         "alicloud_db_instance",
					PriorState:       apply.NewState,
					ProposedNewState: &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
					Config:           &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
				})
				assert.NoError(t, err)
				requireDBInstanceProtocolSuccess(t, "the second explicit-empty plan must succeed", secondPlan.Diagnostics)
				secondPlanned, err := msgpack.Unmarshal(secondPlan.PlannedState.MsgPack, valueType)
				assert.NoError(t, err)
				assert.True(t, secondPlanned.GetAttr("security_ips").RawEquals(newState.GetAttr("security_ips")), "the second explicit-empty plan must keep the localhost state without another whitelist diff")

				// Use the materialized no-change state so sparse unrelated computed fixture fields do not trigger their own updates.
				secondApply, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
					TypeName:     "alicloud_db_instance",
					PriorState:   apply.NewState,
					PlannedState: apply.NewState,
					Config:       &tfprotov5.DynamicValue{MsgPack: mustMsgpackValue(t, config, valueType)},
				})
				assert.NoError(t, err)
				requireDBInstanceProtocolSuccess(t, "the converged explicit-empty apply must succeed", secondApply.Diagnostics)
				mu.Lock()
				assert.Len(t, requests, 1, "the converged explicit-empty configuration must not issue another whitelist write")
				mu.Unlock()
			}
		})
	}
}
