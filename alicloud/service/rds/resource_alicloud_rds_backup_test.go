package rds_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rds"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudRdsBackup_MySQL(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_backup.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRdsBackupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRdsBackup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srdsbackup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRdsBackupBasicDependenceMySQL)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckAlicloudRdsBackupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_id":    "${alicloud_db_instance.default.id}",
					"backup_method":     "Snapshot",
					"remove_from_state": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_id": acctest.CHECKSET,
						"backup_method":  "Snapshot",
						"backup_id":      acctest.CHECKSET,
						"backup_job_id":  acctest.CHECKSET,
						"store_status":   acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"remove_from_state", "db_name", "backup_strategy", "backup_job_id"},
			},
		},
	})
}

var AlicloudRdsBackupMap0 = map[string]string{}

func AlicloudRdsBackupBasicDependenceMySQL(name string) string {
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

data "alicloud_vpcs" "named" {
	name_regex = "^default-NODELETING$"
}

# The ACC runner account does not carry the renamed "default-NODELETING" VPC
# the other RDS tests rely on, and its VPC creation quota is saturated by the
# concurrent suites, so the region default VPC serves as the fallback:
# whichever of the two lists is non-empty wins.
data "alicloud_vpcs" "default" {
	is_default = true
}

# The vswitch lookup is zone-wide on purpose: the shared VPC carries vswitches
# only in some of the engine's zones, so a zone-filtered lookup comes back
# empty and the conditional creation below kicks in - but a vswitch created by
# this run then appears in the next plan's lookup, which flips the count back
# to 0 and leaves a non-empty destroy plan, so the test never converges on that
# path (observed as "the non-refresh plan was not empty"). Reusing an existing
# vswitch from any engine zone avoids the creation branch entirely and its
# zone drives the instance placement; creation only remains as the fallback
# for a VPC without a usable vswitch.
data "alicloud_vswitches" "default" {
	vpc_id = local.vpc_id
}

resource "alicloud_vswitch" "vswitch" {
  count        = length(local.usable_vswitches) > 0 ? 0 : 1
  vpc_id       = local.vpc_id
  cidr_block   = cidrsubnet(local.vpc_cidr, 8, 8)
  zone_id      = local.zone_id
  vswitch_name = var.name
}

locals {
  vpc_ids          = concat(data.alicloud_vpcs.named.ids, data.alicloud_vpcs.default.ids)
  vpc_cidrs        = concat(data.alicloud_vpcs.named.vpcs.*.cidr_block, data.alicloud_vpcs.default.vpcs.*.cidr_block)
  vpc_id           = local.vpc_ids[0]
  vpc_cidr         = local.vpc_cidrs[0]
  db_zone_ids      = data.alicloud_db_zones.default.ids
  usable_vswitches = [for v in data.alicloud_vswitches.default.vswitches : v if contains(local.db_zone_ids, v.zone_id)]
  zone_id          = length(local.usable_vswitches) > 0 ? local.usable_vswitches[0].zone_id : local.db_zone_ids[0]
  vswitch_id       = length(local.usable_vswitches) > 0 ? local.usable_vswitches[0].id : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}

resource "alicloud_db_instance" "default" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  db_instance_storage_type = "cloud_essd"
  instance_type            = "mysql.x2.large.2c"
  instance_storage         = 20
  vswitch_id               = local.vswitch_id
  instance_name            = var.name
}

resource "alicloud_db_database" "default" {
  instance_id = alicloud_db_instance.default.id
  name        = "tftestdatabase"
}
`, name)
}

func TestAccAliCloudRdsBackup_PostgreSQL(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_backup.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRdsBackupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRdsBackup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srdsbackup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRdsBackupBasicDependencePostgreSQL0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The inherited cn-hangzhou pin is dropped: that region carries no
			// VPC usable by this fixture on the ACC runner account (the vpcs
			// lookups come back empty there), while the default region works
			// for every other engine variant of this test file.
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckAlicloudRdsBackupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_id":    "${alicloud_db_instance.default.id}",
					"backup_method":     "Snapshot",
					"remove_from_state": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_id": acctest.CHECKSET,
						"backup_method":  "Snapshot",
						"backup_id":      acctest.CHECKSET,
						"backup_job_id":  acctest.CHECKSET,
						"store_status":   acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"remove_from_state", "db_name", "backup_strategy", "backup_job_id"},
			},
		},
	})
}

func AlicloudRdsBackupBasicDependencePostgreSQL0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_db_zones" "default" {
  engine                   = "PostgreSQL"
  engine_version           = "14.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
  zone_id                  = local.zone_id
  engine                   = "PostgreSQL"
  engine_version           = "14.0"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}

data "alicloud_vpcs" "named" {
	name_regex = "^default-NODELETING$"
}

# The ACC runner account does not carry the renamed "default-NODELETING" VPC
# the other RDS tests rely on, and its VPC creation quota is saturated by the
# concurrent suites, so the region default VPC serves as the fallback:
# whichever of the two lists is non-empty wins.
data "alicloud_vpcs" "default" {
	is_default = true
}

# The vswitch lookup is zone-wide on purpose: the shared VPC carries vswitches
# only in some of the engine's zones, so a zone-filtered lookup comes back
# empty and the conditional creation below kicks in - but a vswitch created by
# this run then appears in the next plan's lookup, which flips the count back
# to 0 and leaves a non-empty destroy plan, so the test never converges on that
# path. Reusing an existing vswitch from any engine zone avoids the creation
# branch entirely and its zone drives the instance placement and class lookup;
# creation only remains as the fallback for a VPC without a usable vswitch.
# The fallback subnet index differs from the MySQL fixture's so their
# concurrent fallback creations do not collide.
data "alicloud_vswitches" "default" {
	vpc_id = local.vpc_id
}

resource "alicloud_vswitch" "vswitch" {
  count        = length(local.usable_vswitches) > 0 ? 0 : 1
  vpc_id       = local.vpc_id
  cidr_block   = cidrsubnet(local.vpc_cidr, 8, 9)
  zone_id      = local.zone_id
  vswitch_name = var.name
}

locals {
  vpc_ids          = concat(data.alicloud_vpcs.named.ids, data.alicloud_vpcs.default.ids)
  vpc_cidrs        = concat(data.alicloud_vpcs.named.vpcs.*.cidr_block, data.alicloud_vpcs.default.vpcs.*.cidr_block)
  vpc_id           = local.vpc_ids[0]
  vpc_cidr         = local.vpc_cidrs[0]
  db_zone_ids      = data.alicloud_db_zones.default.ids
  usable_vswitches = [for v in data.alicloud_vswitches.default.vswitches : v if contains(local.db_zone_ids, v.zone_id)]
  zone_id          = length(local.usable_vswitches) > 0 ? local.usable_vswitches[0].zone_id : local.db_zone_ids[0]
  vswitch_id       = length(local.usable_vswitches) > 0 ? local.usable_vswitches[0].id : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}

resource "alicloud_db_instance" "default" {
  engine                   = "PostgreSQL"
  engine_version           = "14.0"
  db_instance_storage_type = "cloud_essd"
  instance_type            = data.alicloud_db_instance_classes.default.instance_classes[0].instance_class
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes[0].storage_range[0].min
  vswitch_id               = local.vswitch_id
  instance_name            = var.name
}
`, name)
}

func TestAccAliCloudRdsBackup_SQLServer(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_backup.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRdsBackupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRdsBackup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srdsbackup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRdsBackupBasicDependenceSQLServer0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckAlicloudRdsBackupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_id":    "${alicloud_db_instance.default.id}",
					"backup_method":     "Physical",
					"remove_from_state": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_id": acctest.CHECKSET,
						"backup_method":  "Physical",
						"backup_id":      acctest.CHECKSET,
						"backup_job_id":  acctest.CHECKSET,
						"store_status":   acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"remove_from_state", "db_name", "backup_strategy", "backup_job_id"},
			},
		},
	})
}

func TestAccAliCloudRdsBackup_SQLServer1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_backup.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRdsBackupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRdsBackup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srdsbackup%d", acctest.DefaultRegionToTest, rand)
	// ModifyBackupSetExpireTime rejects values more than 730 days later than the
	// backup's current expire time (DBS.ParamIsInValid), and the expire time only
	// moves forward, so the steps use relative time points instead of fixed
	// far-future dates: creation + 7-day retention is roughly now+7d, and both
	// values stay well inside the now+737d ceiling.
	expectExpireTimeFirst := time.Now().UTC().Add(100 * 24 * time.Hour).Format("2006-01-02T15:04Z07:00")
	expectExpireTimeSecond := time.Now().UTC().Add(300 * 24 * time.Hour).Format("2006-01-02T15:04Z07:00")
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRdsBackupBasicDependenceSQLServer1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckAlicloudRdsBackupDestroy,
		Steps: []resource.TestStep{
			{
				// Plan-time format validation: ModifyBackupSetExpireTime
				// truncates seconds, so a non-zero-seconds value never
				// converges; it is rejected before any API call and no
				// fixture is created for this step.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_id":          "${alicloud_db_instance.default.id}",
					"backup_strategy":         "db",
					"backup_method":           "Physical",
					"backup_type":             "FullBackup",
					"backup_retention_period": "7",
					"db_name":                 "${alicloud_db_database.default.name}",
					"expect_expire_time":      "2030-01-01T00:00:30Z",
					"remove_from_state":       "true",
				}),
				ExpectError: regexp.MustCompile(`non-zero seconds`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_id":          "${alicloud_db_instance.default.id}",
					"backup_strategy":         "db",
					"backup_method":           "Physical",
					"backup_type":             "FullBackup",
					"backup_retention_period": "7",
					"db_name":                 "${alicloud_db_database.default.name}",
					"expect_expire_time":      expectExpireTimeFirst,
					"remove_from_state":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_id":     acctest.CHECKSET,
						"backup_method":      "Physical",
						"backup_type":        "FullBackup",
						"backup_id":          acctest.CHECKSET,
						"backup_job_id":      acctest.CHECKSET,
						"store_status":       acctest.CHECKSET,
						"expect_expire_time": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_instance_id":          "${alicloud_db_instance.default.id}",
					"backup_strategy":         "db",
					"backup_method":           "Physical",
					"backup_type":             "FullBackup",
					"backup_retention_period": "7",
					"db_name":                 "${alicloud_db_database.default.name}",
					"expect_expire_time":      expectExpireTimeSecond,
					"remove_from_state":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_id":     acctest.CHECKSET,
						"backup_method":      "Physical",
						"backup_type":        "FullBackup",
						"backup_id":          acctest.CHECKSET,
						"backup_job_id":      acctest.CHECKSET,
						"store_status":       acctest.CHECKSET,
						"expect_expire_time": acctest.CHECKSET,
					}),
				),
			},
			{
				// Removing the attribute from the configuration is a no-op: expect_expire_time
				// is Optional+Computed and the API has no "clear" semantics, so the state value
				// is preserved and the plan must converge.
				Config: testAccConfig(map[string]interface{}{
					"db_instance_id":          "${alicloud_db_instance.default.id}",
					"backup_strategy":         "db",
					"backup_method":           "Physical",
					"backup_type":             "FullBackup",
					"backup_retention_period": "7",
					"db_name":                 "${alicloud_db_database.default.name}",
					"remove_from_state":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_instance_id":     acctest.CHECKSET,
						"backup_method":      "Physical",
						"backup_type":        "FullBackup",
						"backup_id":          acctest.CHECKSET,
						"backup_job_id":      acctest.CHECKSET,
						"store_status":       acctest.CHECKSET,
						"expect_expire_time": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"remove_from_state", "db_name", "backup_strategy", "backup_retention_period", "backup_job_id"},
			},
		},
	})
}

func AlicloudRdsBackupBasicDependenceSQLServer0(name string) string {
	return alicloudRdsBackupBasicDependenceSQLServer(name, 12)
}

func AlicloudRdsBackupBasicDependenceSQLServer1(name string) string {
	return alicloudRdsBackupBasicDependenceSQLServer(name, 13)
}

// The instance is placed in an existing VPC instead of a per-run one: the ACC
// runner account's per-region VPC quota is saturated by the concurrent
// suites, so creating an own VPC fails the whole plan with QuotaExceeded.Vpc.
// The shared "default-NODELETING" VPC the other RDS tests of this package use
// is looked up first; when the account does not carry it, the region default
// VPC is the fallback, so the lookup works on either account. A vswitch is
// created in the target zone only when the chosen VPC has none there; the
// subnet index differs between the two SQLServer test functions so their
// concurrent fallback creations do not collide.
func alicloudRdsBackupBasicDependenceSQLServer(name string, subnetIndex int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%[1]s"
}

data "alicloud_db_zones" "default" {
  engine                   = "SQLServer"
  engine_version           = "2019_ent"
  instance_charge_type     = "PostPaid"
  category                 = "AlwaysOn"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_vpcs" "named" {
  name_regex = "^default-NODELETING$"
}

# The ACC runner account does not carry the renamed "default-NODELETING" VPC
# the other RDS tests rely on, and its VPC creation quota is saturated by the
# concurrent suites, so the region default VPC serves as the fallback:
# whichever of the two lists is non-empty wins.
data "alicloud_vpcs" "default" {
  is_default = true
}

data "alicloud_vswitches" "default" {
  vpc_id  = local.vpc_id
  zone_id = data.alicloud_db_zones.default.ids[0]
}

resource "alicloud_vswitch" "default" {
  count        = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vswitch_name = var.name
  vpc_id       = local.vpc_id
  zone_id      = data.alicloud_db_zones.default.ids[0]
  cidr_block   = cidrsubnet(local.vpc_cidr, 8, %[2]d)
}

locals {
  vpc_ids    = concat(data.alicloud_vpcs.named.ids, data.alicloud_vpcs.default.ids)
  vpc_cidrs  = concat(data.alicloud_vpcs.named.vpcs.*.cidr_block, data.alicloud_vpcs.default.vpcs.*.cidr_block)
  vpc_id     = local.vpc_ids[0]
  vpc_cidr   = local.vpc_cidrs[0]
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.default.*.id, [""])[0]
}

resource "alicloud_db_instance" "default" {
  engine                   = "SQLServer"
  engine_version           = "2019_ent"
  db_instance_storage_type = "cloud_essd"
  instance_type            = "mssql.x4.medium.e2"
  instance_storage         = 20
  vswitch_id               = local.vswitch_id
  instance_name            = var.name
  category                 = "AlwaysOn"
}

resource "alicloud_db_database" "default" {
  instance_id   = alicloud_db_instance.default.id
  name          = "tftestdatabase"
  character_set = "Chinese_PRC_CI_AS"
}
`, name, subnetIndex)
}

func TestUnitAlicloudRdsBackup(t *testing.T) {
	p := Provider().ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	dCreateCompletion, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, nil)
	dCreateCompletion.MarkNewResource()
	for key, value := range map[string]interface{}{
		"db_instance_id":    "db_instance_id",
		"db_name":           "db_name",
		"backup_strategy":   "instance",
		"backup_method":     "Snapshot",
		"backup_type":       "FullBackup",
		"remove_from_state": true,
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"Items": map[string]interface{}{
			"Backup": []interface{}{
				map[string]interface{}{
					"BackupMethod": "Snapshot",
					"BackupType":   "FullBackup",
					"DBInstanceId": "DBInstanceId",
					"BackupId":     "MockBackupId",
					"StoreStatus":  "store_status",
				},
			},
			"BackupJob": []interface{}{
				map[string]interface{}{
					"BackupStatus": "Finished",
					"BackupJobId":  "MockBackupJobId",
					"BackupId":     "MockBackupId",
				},
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       String(errorCode),
				Data:       String(errorCode),
				Message:    String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"errs.NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_rds_backup", "MockBackupId"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       String(errorCode),
				Data:       String(errorCode),
				Message:    String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["BackupJobId"] = "MockBackupJobId"
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewRdsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       String("loadEndpoint error"),
				Data:       String("loadEndpoint error"),
				Message:    String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := rds.ResourceAliCloudRdsBackupCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("CreateExpectExpireTimeWithoutRetentionRejected", func(t *testing.T) {
		// The retention-period precondition is checked locally before
		// CreateBackup is issued: a backup set without a retention period is
		// not eligible for an extended expire time, and creating it anyway
		// would leave an orphan backup set behind. No DoRequest mock is
		// needed because no request may be sent at all.
		dCreatePrecondition, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, nil)
		dCreatePrecondition.MarkNewResource()
		for key, value := range map[string]interface{}{
			"db_instance_id":    "db_instance_id",
			"db_name":           "db_name",
			"backup_strategy":   "db",
			"backup_method":     "Physical",
			"backup_type":       "FullBackup",
			"remove_from_state": true,
		} {
			err := dCreatePrecondition.Set(key, value)
			assert.Nil(t, err)
		}
		err := dCreatePrecondition.Set("expect_expire_time", "2031-06-01T00:00Z")
		assert.Nil(t, err)
		err = rds.ResourceAliCloudRdsBackupCreate(dCreatePrecondition, rawClient)
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "backup_retention_period")
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint("DBInstanceId", ":", "MockBackupId"))
	// Update
	t.Run("UpdateNormal", func(t *testing.T) {
		patcheDescribeBackups := gomonkey.ApplyMethod(reflect.TypeOf(&rds.RdsServiceV2{}), "DescribeRdsBackup", func(*rds.RdsServiceV2, string) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupUpdate(d, rawClient)
		patcheDescribeBackups.Reset()
		assert.Nil(t, err)
	})
	t.Run("UpdateExpectExpireTimeAbnormal", func(t *testing.T) {
		diff := sdktf.NewInstanceDiff()
		diff.Attributes["expect_expire_time"] = &sdktf.ResourceAttrDiff{Old: "", New: "2030-01-01T00:00Z"}
		dUpdate, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, diff)
		dUpdate.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupUpdate(dUpdate, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateExpectExpireTimeNormal", func(t *testing.T) {
		diff := sdktf.NewInstanceDiff()
		diff.Attributes["expect_expire_time"] = &sdktf.ResourceAttrDiff{Old: "", New: "2030-01-01T00:00Z"}
		dUpdate, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, diff)
		dUpdate.SetId(d.Id())
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupUpdate(dUpdate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})
	t.Run("UpdateExpectExpireTimeRemoveRejected", func(t *testing.T) {
		// Removing the attribute is rejected locally: the API has no "clear" semantics,
		// so an empty value must never be sent to the required ExpectExpireTime parameter.
		diff := sdktf.NewInstanceDiff()
		diff.Attributes["expect_expire_time"] = &sdktf.ResourceAttrDiff{Old: "2030-01-01T00:00Z", New: ""}
		dUpdate, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, diff)
		dUpdate.SetId(d.Id())
		// No DoRequest mock is needed: the request must not be issued at all.
		err := rds.ResourceAliCloudRdsBackupUpdate(dUpdate, rawClient)
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "cannot be removed")
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewRdsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       String("loadEndpoint error"),
				Data:       String("loadEndpoint error"),
				Message:    String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := rds.ResourceAliCloudRdsBackupDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})

		err := rds.ResourceAliCloudRdsBackupDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteStoreStatusAbnormal", func(t *testing.T) {
		diff := sdktf.NewInstanceDiff()
		resourceData, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, diff)
		err = resourceData.Set("store_status", "Disabled")
		err = resourceData.Set("remove_from_state", false)
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupDelete(resourceData, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadDescribeBackupsNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["errs.NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeBackupsAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := rds.ResourceAliCloudRdsBackupRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})

	// DescribeBackups omits ExpectExpireTime for some applicable backup sets
	// (ACube F-03: observed omitted on cn-hangzhou, returned on cn-beijing);
	// when the response omits the field the state value must be kept, so a
	// configured expect_expire_time does not produce a permanent in-place
	// diff that re-calls ModifyBackupSetExpireTime on every apply.
	t.Run("ReadExpectExpireTimeKeptWhenResponseOmitsField", func(t *testing.T) {
		dRead, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, nil)
		dRead.SetId(d.Id())
		dRead.Set("expect_expire_time", "2030-01-01T00:00Z")
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&rds.RdsServiceV2{}), "DescribeRdsBackup", func(*rds.RdsServiceV2, string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"BackupMethod": "Snapshot",
				"BackupType":   "FullBackup",
				"DBInstanceId": "DBInstanceId",
				"BackupId":     "MockBackupId",
				"StoreStatus":  "store_status",
			}, nil
		})
		err := rds.ResourceAliCloudRdsBackupRead(dRead, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "2030-01-01T00:00Z", dRead.Get("expect_expire_time"))
	})

	t.Run("ReadExpectExpireTimeRefreshedWhenReturned", func(t *testing.T) {
		dRead, _ := schema.InternalMap(p["alicloud_rds_backup"].Schema).Data(nil, nil)
		dRead.SetId(d.Id())
		dRead.Set("expect_expire_time", "2030-01-01T00:00Z")
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&rds.RdsServiceV2{}), "DescribeRdsBackup", func(*rds.RdsServiceV2, string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"BackupMethod":     "Snapshot",
				"BackupType":       "FullBackup",
				"DBInstanceId":     "DBInstanceId",
				"BackupId":         "MockBackupId",
				"StoreStatus":      "store_status",
				"ExpectExpireTime": "2030-01-01T00:00:00Z",
			}, nil
		})
		err := rds.ResourceAliCloudRdsBackupRead(dRead, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "2030-01-01T00:00:00Z", dRead.Get("expect_expire_time"))
	})
}

func testAccCheckAlicloudRdsBackupDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_rds_backup" {
			continue
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		rdsServiceV2 := rds.NewRdsServiceV2(client)
		_, err := rdsServiceV2.DescribeRdsBackup(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
		return fmt.Errorf("RDS backup %s still exists", rs.Primary.ID)
	}
	return nil
}

func rdsBackupDeleteTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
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
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("rds", endpoint)
	return client
}

// The cross-attribute precondition between expect_expire_time and
// backup_retention_period is declared in the schema via RequiredWith, so
// Terraform rejects the invalid combination at plan time on every path
// (create, update and import-driven apply), not only in the Create code
// path. The Create-path guard is kept as defense in depth and covered by
// TestUnitAlicloudRdsBackup/CreateExpectExpireTimeWithoutRetentionRejected.
func TestUnitAlicloudRdsBackupExpectExpireTimeRequiredWith(t *testing.T) {
	r := Provider().ResourcesMap["alicloud_rds_backup"]

	diags := r.Validate(sdktf.NewResourceConfigRaw(map[string]interface{}{
		"db_instance_id":     "db_instance_id",
		"expect_expire_time": "2031-06-01T00:00Z",
	}))
	assert.True(t, diags.HasError(), "expect_expire_time without backup_retention_period must fail schema validation: %v", diags)
	validationText := ""
	for _, d := range diags {
		validationText += d.Summary + " " + d.Detail + " "
	}
	assert.Contains(t, validationText, "backup_retention_period")

	diags = r.Validate(sdktf.NewResourceConfigRaw(map[string]interface{}{
		"db_instance_id":          "db_instance_id",
		"expect_expire_time":      "2031-06-01T00:00Z",
		"backup_retention_period": 7,
	}))
	assert.False(t, diags.HasError(), "expect_expire_time with backup_retention_period must pass schema validation: %v", diags)

	diags = r.Validate(sdktf.NewResourceConfigRaw(map[string]interface{}{
		"db_instance_id": "db_instance_id",
	}))
	assert.False(t, diags.HasError(), "backup_retention_period alone must stay optional: %v", diags)
}

// The resource ID is the composite "DBInstanceId:BackupId" but DeleteBackup only
// accepts the bare backup set ID, so these cases fail if Delete regresses to
// sending d.Id() as BackupId or calls the API without a deletable backup.
func TestUnitAlicloudRdsBackupDeleteCompositeId(t *testing.T) {
	for _, tc := range []struct {
		name            string
		id              string
		storeStatus     string
		removeFromState bool
		wantErr         bool
		wantCalls       int
	}{
		{name: "enabled_composite_id", id: "rm-dbtestinstance:2091052", storeStatus: "Enabled", wantCalls: 1},
		{name: "disabled_remove_from_state", id: "rm-dbtestinstance:2091052", storeStatus: "Disabled", removeFromState: true, wantCalls: 0},
		{name: "disabled_keep_in_state", id: "rm-dbtestinstance:2091052", storeStatus: "Disabled", removeFromState: false, wantErr: true, wantCalls: 0},
		{name: "invalid_id", id: "2091052", storeStatus: "Enabled", wantErr: true, wantCalls: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var (
				mutex          sync.Mutex
				calls          int
				lastAction     string
				lastDBInstance string
				lastBackupId   string
			)
			client := rdsBackupDeleteTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				mutex.Lock()
				calls++
				lastAction = r.Form.Get("Action")
				lastDBInstance = r.Form.Get("DBInstanceId")
				lastBackupId = r.Form.Get("BackupId")
				mutex.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"RequestId":"test-request-id","BackupId":"2091052"}`))
			})

			d, _ := schema.InternalMap(Provider().ResourcesMap["alicloud_rds_backup"].Schema).Data(nil, nil)
			assert.Nil(t, d.Set("db_instance_id", "rm-dbtestinstance"))
			assert.Nil(t, d.Set("store_status", tc.storeStatus))
			assert.Nil(t, d.Set("remove_from_state", tc.removeFromState))
			d.SetId(tc.id)

			err := rds.ResourceAliCloudRdsBackupDelete(d, client)
			if tc.wantErr {
				assert.NotNil(t, err)
			} else {
				assert.Nil(t, err)
			}

			mutex.Lock()
			defer mutex.Unlock()
			assert.Equal(t, tc.wantCalls, calls)
			if tc.wantCalls > 0 {
				assert.Equal(t, "DeleteBackup", lastAction)
				assert.Equal(t, "rm-dbtestinstance", lastDBInstance)
				assert.Equal(t, "2091052", lastBackupId, "DeleteBackup must receive the bare backup set ID, not the composite resource ID")
			}
		})
	}
}
