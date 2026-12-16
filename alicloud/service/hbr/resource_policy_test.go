package hbr_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass rules -- pre-existing attribute outside this change
// collection-order: bypass rules.data_source_filters -- pre-existing attribute outside this change
// collection-order: bypass rules.retention_rules -- pre-existing attribute outside this change
// collection-order: bypass rules.tag_filters -- pre-existing attribute outside this change

func TestAccAliCloudHbrPolicy_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "镇元Policy-创建",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "TRANSITION",
							"retention":             "120",
							"archive_days":          "30",
							"replication_region_id": "cn-shanghai",
							"keep_latest_snapshots": "1",
							"tag_filters": []map[string]interface{}{
								{
									"key":      "key1",
									"value":    "val1",
									"operator": "EQUAL",
								},
								{
									"key":      "key2",
									"value":    "val2",
									"operator": "NOT",
								},
							},
							"data_source_filters": []map[string]interface{}{
								{"source_type": "UDM_ECS"},
							},
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
							"tag_filters": []map[string]interface{}{
								{
									"key":      "key1",
									"value":    "val1",
									"operator": "EQUAL",
								},
							},
							"data_source_filters": []map[string]interface{}{
								{"source_type": "UDM_ECS"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description":            "镇元Policy-创建",
						"policy_name":                   name,
						"rules.#":                       "2",
						"rules.0.tag_filters.#":         "2",
						"rules.1.tag_filters.#":         "1",
						"rules.0.data_source_filters.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "镇元-修改",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "TRANSITION",
							"retention":             "240",
							"archive_days":          "85",
							"backup_type":           "COMPLETE",
							"replication_region_id": "cn-beijing",
							"keep_latest_snapshots": "1",
							"tag_filters": []map[string]interface{}{
								{
									"key":      "key1",
									"value":    "val1",
									"operator": "EQUAL",
								},
							},
							"data_source_filters": []map[string]interface{}{
								{"source_type": "OSS"},
							},
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P2D",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
							"keep_latest_snapshots": "1",
							"archive_days":          "85",
							"tag_filters": []map[string]interface{}{
								{
									"key":      "key2",
									"value":    "val2",
									"operator": "EQUAL",
								},
							},
							"data_source_filters": []map[string]interface{}{
								{"source_type": "OSS"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description":            "镇元-修改",
						"policy_name":                   name + "_update",
						"rules.#":                       "2",
						"rules.0.tag_filters.#":         "1",
						"rules.1.tag_filters.#":         "1",
						"rules.0.data_source_filters.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudHbrPolicyMap = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_hbr_vault" "defaulth4dKAG" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "ault-example-1767865533"
  vault_storage_class = "STANDARD"
}`, name)
}

// Test Hbr Policy. >>> Resource test cases, automatically generated.
// Case Policy测试用例 5320
func TestAccAliCloudHbrPolicy_basic5320(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMap5320)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependence5320)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "镇元Policy-创建",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "TRANSITION",
							"retention":             "120",
							"archive_days":          "30",
							"replication_region_id": "cn-shanghai",
							"keep_latest_snapshots": "1",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "镇元Policy-创建",
						"policy_name":        name,
						"rules.#":            "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "镇元-修改",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "TRANSITION",
							"retention":             "240",
							"archive_days":          "85",
							"backup_type":           "COMPLETE",
							"replication_region_id": "cn-beijing",
							"keep_latest_snapshots": "1",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P2D",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
							"keep_latest_snapshots": "1",
							"archive_days":          "85",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "镇元-修改",
						"policy_name":        name + "_update",
						"rules.#":            "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudHbrPolicyMap5320 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependence5320(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_hbr_vault" "defaulth4dKAG" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "ault-example-1767865540"
  vault_storage_class = "STANDARD"
}


`, name)
}

// Case Policy 6287
func TestAccAliCloudHbrPolicy_basic6287(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMap6287)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependence6287)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "120",
							"archive_days": "30",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "WEEKLY",
									"retention":               "240",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "0",
							"archive_days":          "0",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
						},
						{
							"rule_type":             "REPLICATION",
							"retention":             "175",
							"replication_region_id": "cn-qingdao",
							"archive_days":          "0",
						},
						{
							"rule_type":    "BACKUP",
							"backup_type":  "INCREMENTAL",
							"schedule":     "I|1631685600|P1M",
							"vault_id":     "${alicloud_hbr_vault.defaulth4dKAG.id}",
							"archive_days": "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "240",
							"archive_days": "85",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "WEEKLY",
									"retention":               "480",
								},
								{
									"advanced_retention_type": "MONTHLY",
									"retention":               "960",
								},
								{
									"advanced_retention_type": "YEARLY",
									"retention":               "1200",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P2D",
							"vault_id":              "${alicloud_hbr_vault.defaultL7kwwD.id}",
							"keep_latest_snapshots": "1",
							"archive_days":          "0",
						},
						{
							"rule_type":             "REPLICATION",
							"retention":             "120",
							"replication_region_id": "cn-zhangjiakou",
							"archive_days":          "50",
							"backup_type":           "COMPLETE",
						},
						{
							"rule_type":    "BACKUP",
							"backup_type":  "INCREMENTAL",
							"schedule":     "I|1631685600|PT1H",
							"vault_id":     "${alicloud_hbr_vault.defaultL7kwwD.id}",
							"archive_days": "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy update",
						"policy_name":        name + "_update",
						"rules.#":            "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_name": name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "TRANSITION",
							"retention":             "120",
							"archive_days":          "0",
							"replication_region_id": "cn-chengdu",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"archive_days":          "0",
							"vault_id":              "${alicloud_hbr_vault.defaultL7kwwD.id}",
							"replication_region_id": "cn-chengdu",
						},
						{
							"rule_type":             "REPLICATION",
							"retention":             "135",
							"replication_region_id": "cn-chengdu",
							"archive_days":          "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_name": name + "_update",
						"rules.#":     "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "145",
							"archive_days": "0",
						},
						{
							"rule_type":    "BACKUP",
							"backup_type":  "COMPLETE",
							"schedule":     "I|1631685600|P1D",
							"vault_id":     "${alicloud_hbr_vault.defaultL7kwwD.id}",
							"archive_days": "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rules.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudHbrPolicyMap6287 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependence6287(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_hbr_vault" "defaulth4dKAG" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "vault-example-1767865534"
  vault_storage_class = "STANDARD"
}

resource "alicloud_hbr_vault" "defaultL7kwwD" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "vault-example-1767865535"
  vault_storage_class = "STANDARD"
}


`, name)
}

// Case Policy 6963
func TestAccAliCloudHbrPolicy_basic6963(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMap6963)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependence6963)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "120",
							"archive_days": "30",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "WEEKLY",
									"retention":               "240",
								},
								{
									"advanced_retention_type": "DAILY",
									"retention":               "170",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "0",
							"archive_days":          "0",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "2",
							"archive_days": "85",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "DAILY",
									"retention":               "920",
								},
								{
									"advanced_retention_type": "MONTHLY",
									"retention":               "1000",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|PT1H",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
							"keep_latest_snapshots": "1",
							"archive_days":          "0",
							"retention":             "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy update",
						"policy_name":        name + "_update",
						"rules.#":            "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudHbrPolicyMap6963 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependence6963(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_hbr_vault" "defaulth4dKAG" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "vault-example-1767865541"
  vault_storage_class = "STANDARD"
}


`, name)
}

// Case PolicyV1.2.0 7188
func TestAccAliCloudHbrPolicy_basic7188(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMap7188)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependence7188)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "镇元Policy-创建",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "TRANSITION",
							"retention":             "120",
							"archive_days":          "30",
							"replication_region_id": "cn-shanghai",
							"keep_latest_snapshots": "1",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "镇元Policy-创建",
						"policy_name":        name,
						"rules.#":            "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "镇元-修改",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "TRANSITION",
							"retention":             "240",
							"archive_days":          "85",
							"backup_type":           "COMPLETE",
							"replication_region_id": "cn-beijing",
							"keep_latest_snapshots": "1",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P2D",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
							"keep_latest_snapshots": "1",
							"archive_days":          "85",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "镇元-修改",
						"policy_name":        name + "_update",
						"rules.#":            "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudHbrPolicyMap7188 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependence7188(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_hbr_vault" "defaulth4dKAG" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "ault-example-1767865536"
  vault_storage_class = "STANDARD"
}


`, name)
}

// Case PolicyV1.2.0 7189
func TestAccAliCloudHbrPolicy_basic7189(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMap7189)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependence7189)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "120",
							"archive_days": "30",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "WEEKLY",
									"retention":               "240",
								},
								{
									"advanced_retention_type": "DAILY",
									"retention":               "170",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "0",
							"archive_days":          "0",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "2",
							"archive_days": "85",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "DAILY",
									"retention":               "920",
								},
								{
									"advanced_retention_type": "MONTHLY",
									"retention":               "1000",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|PT1H",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
							"keep_latest_snapshots": "1",
							"archive_days":          "0",
							"retention":             "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy update",
						"policy_name":        name + "_update",
						"rules.#":            "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudHbrPolicyMap7189 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependence7189(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_hbr_vault" "defaulth4dKAG" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "vault-example-1767865536"
  vault_storage_class = "STANDARD"
}


`, name)
}

// Case ECS整机备份策略 10119
func TestAccAliCloudHbrPolicy_basic10119(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMap10119)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependence10119)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "120",
							"archive_days": "30",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "WEEKLY",
									"retention":               "240",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "0",
							"archive_days":          "0",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "2",
						"policy_type":        "UDM_ECS_ONLY",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudHbrPolicyMap10119 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependence10119(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case 通用备份策略 7187
func TestAccAliCloudHbrPolicy_basic7187(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMap7187)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependence7187)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "120",
							"archive_days": "30",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "WEEKLY",
									"retention":               "240",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "0",
							"archive_days":          "0",
							"vault_id":              "${alicloud_hbr_vault.defaulth4dKAG.id}",
						},
						{
							"rule_type":             "REPLICATION",
							"retention":             "175",
							"replication_region_id": "cn-qingdao",
							"archive_days":          "0",
						},
						{
							"rule_type":    "BACKUP",
							"backup_type":  "INCREMENTAL",
							"schedule":     "I|1631685600|P1M",
							"vault_id":     "${alicloud_hbr_vault.defaulth4dKAG.id}",
							"archive_days": "0",
						},
					},
					"policy_type": "STANDARD",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "4",
						"policy_type":        "STANDARD",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "240",
							"archive_days": "85",
							"retention_rules": []map[string]interface{}{
								{
									"advanced_retention_type": "WEEKLY",
									"retention":               "480",
								},
								{
									"advanced_retention_type": "MONTHLY",
									"retention":               "960",
								},
								{
									"advanced_retention_type": "YEARLY",
									"retention":               "1200",
								},
							},
							"backup_type": "COMPLETE",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P2D",
							"vault_id":              "${alicloud_hbr_vault.defaultL7kwwD.id}",
							"keep_latest_snapshots": "1",
							"archive_days":          "0",
						},
						{
							"rule_type":             "REPLICATION",
							"retention":             "120",
							"replication_region_id": "cn-zhangjiakou",
							"archive_days":          "50",
							"backup_type":           "COMPLETE",
						},
						{
							"rule_type":    "BACKUP",
							"backup_type":  "INCREMENTAL",
							"schedule":     "I|1631685600|PT1H",
							"vault_id":     "${alicloud_hbr_vault.defaultL7kwwD.id}",
							"archive_days": "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy update",
						"policy_name":        name + "_update",
						"rules.#":            "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_name": name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "TRANSITION",
							"retention":             "120",
							"archive_days":          "0",
							"replication_region_id": "cn-chengdu",
						},
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"archive_days":          "0",
							"vault_id":              "${alicloud_hbr_vault.defaultL7kwwD.id}",
							"replication_region_id": "cn-chengdu",
						},
						{
							"rule_type":             "REPLICATION",
							"retention":             "135",
							"replication_region_id": "cn-chengdu",
							"archive_days":          "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_name": name + "_update",
						"rules.#":     "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rules": []map[string]interface{}{
						{
							"rule_type":    "TRANSITION",
							"retention":    "145",
							"archive_days": "0",
						},
						{
							"rule_type":    "BACKUP",
							"backup_type":  "COMPLETE",
							"schedule":     "I|1631685600|P1D",
							"vault_id":     "${alicloud_hbr_vault.defaultL7kwwD.id}",
							"archive_days": "0",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rules.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudHbrPolicyMap7187 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependence7187(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_hbr_vault" "defaulth4dKAG" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "vault-example-1767865538"
  vault_storage_class = "STANDARD"
}

resource "alicloud_hbr_vault" "defaultL7kwwD" {
  vault_type          = "STANDARD"
  encrypt_type        = "HBR_PRIVATE"
  vault_name          = "vault-example-1767865539"
  vault_storage_class = "STANDARD"
}


`, name)
}

// Test Hbr Policy. <<< Resource test cases, automatically generated.

// Case immutable backup lock for UDM_ECS_ONLY policy
func TestAccAliCloudHbrPolicy_immutable(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMapImmutable)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependenceImmutable)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "false",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "1",
						"policy_type":        "UDM_ECS_ONLY",
						"rules.0.immutable":  "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy update",
						"policy_name":        name + "_update",
						"rules.#":            "1",
						"policy_type":        "UDM_ECS_ONLY",
						"rules.0.immutable":  "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "false",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				ExpectError: regexp.MustCompile("setting immutable = false"),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       false,
				ImportStateVerifyIgnore: []string{},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected 1 imported state, got %d", len(states))
					}
					attributes := states[0].Attributes
					if attributes["rules.#"] != "1" {
						return fmt.Errorf("expected 1 rule after the rejected update, got %q", attributes["rules.#"])
					}
					if attributes["rules.0.immutable"] != "true" {
						return fmt.Errorf("expected the backup lock to stay enabled after the rejected update, got immutable=%q", attributes["rules.0.immutable"])
					}
					return nil
				},
			},
		},
	})
}

var AlicloudHbrPolicyMapImmutable = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependenceImmutable(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case SECURITY rule type for immutable backup (UDM_ECS_ONLY)
func TestAccAliCloudHbrPolicy_security(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMapSecurity)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependenceSecurity)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
						{
							"rule_type":             "SECURITY",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "2",
						"policy_type":        "UDM_ECS_ONLY",
						"rules.1.rule_type":  "SECURITY",
						"rules.1.immutable":  "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
						{
							"rule_type":             "SECURITY",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy update",
						"policy_name":        name + "_update",
						"rules.#":            "2",
						"policy_type":        "UDM_ECS_ONLY",
						"rules.1.rule_type":  "SECURITY",
						"rules.1.immutable":  "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
						{
							"rule_type":             "SECURITY",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "false",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				ExpectError: regexp.MustCompile("setting immutable = false"),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       false,
				ImportStateVerifyIgnore: []string{},
				ImportStateCheck:        testAccHbrPolicyImportCheckRulesWithLock(2),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				ExpectError: regexp.MustCompile("removing a locked rule"),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       false,
				ImportStateVerifyIgnore: []string{},
				ImportStateCheck:        testAccHbrPolicyImportCheckRulesWithLock(2),
			},
		},
	})
}

var AlicloudHbrPolicyMapSecurity = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBasicDependenceSecurity(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

func testAccHbrPolicyCaptureId(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources["alicloud_hbr_policy.default"]
		if !ok {
			return fmt.Errorf("alicloud_hbr_policy.default is missing from state")
		}
		if resourceState.Primary == nil || resourceState.Primary.ID == "" {
			return fmt.Errorf("alicloud_hbr_policy.default has no id")
		}
		*id = resourceState.Primary.ID
		return nil
	}
}

func testAccHbrPolicyImportCheckRulesWithLock(expectedRuleCount int) func([]*terraform.InstanceState) error {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected 1 imported state, got %d", len(states))
		}
		attributes := states[0].Attributes
		count, err := strconv.Atoi(attributes["rules.#"])
		if err != nil || count != expectedRuleCount {
			return fmt.Errorf("expected %d imported rules, got %q", expectedRuleCount, attributes["rules.#"])
		}
		for i := 0; i < count; i++ {
			if attributes[fmt.Sprintf("rules.%d.rule_type", i)] == "SECURITY" {
				if attributes[fmt.Sprintf("rules.%d.immutable", i)] != "true" {
					return fmt.Errorf("the imported SECURITY rule must keep immutable = true")
				}
				return nil
			}
		}
		return fmt.Errorf("the imported state does not contain a SECURITY rule")
	}
}

// testAccHbrPolicyAddSecurityRule enables the backup lock out of band, the same
// way the console does, so that later applies can be checked to preserve it.
func testAccHbrPolicyAddSecurityRule(t *testing.T, policyId string) {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	objectRaw, err := hbr.NewHbrServiceV2(client).DescribeHbrPolicy(policyId)
	if err != nil {
		t.Fatalf("describing hbr policy %s before enabling the backup lock: %v", policyId, err)
	}
	rules := make([]map[string]interface{}, 0)
	if rawRules, ok := objectRaw["Rules"]; ok && rawRules != nil {
		encoded, err := json.Marshal(rawRules)
		if err != nil {
			t.Fatalf("encoding hbr policy rules: %v", err)
		}
		if err := json.Unmarshal(encoded, &rules); err != nil {
			t.Fatalf("decoding hbr policy rules: %v", err)
		}
	}
	rules = append(rules, map[string]interface{}{
		"RuleType":            "SECURITY",
		"Immutable":           true,
		"Schedule":            "I|1631685600|P1D",
		"BackupType":          "COMPLETE",
		"KeepLatestSnapshots": 1,
		"ArchiveDays":         30,
		"Retention":           1,
	})
	encodedRules, err := json.Marshal(rules)
	if err != nil {
		t.Fatalf("encoding hbr policy update rules: %v", err)
	}
	request := map[string]interface{}{
		"PolicyId": policyId,
		"Rules":    string(encodedRules),
	}
	response, err := client.RpcPost("hbr", "2017-09-08", "UpdatePolicyV2", map[string]interface{}{}, request, false)
	if err != nil {
		t.Fatalf("enabling the backup lock out of band on policy %s: %v", policyId, err)
	}
	if success, ok := response["Success"].(bool); ok && !success {
		t.Fatalf("enabling the backup lock out of band on policy %s failed: %v", policyId, response)
	}
}

// testAccHbrPolicyEnableBackupLock enables the backup lock on an existing rule
// out of band, the same way the console does, so that later refreshes and
// applies can be checked to keep the managed rule in state and to never
// disable the lock silently. The rule is selected by rule type and schedule,
// which the out-of-band-lock test policies keep unique per rule, so the
// locked remote rule deterministically corresponds to one configured rule.
// It returns only once the describe reports the lock, because the API applies
// the update asynchronously.
func testAccHbrPolicyEnableBackupLock(t *testing.T, policyId, ruleType, schedule string) {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	objectRaw, err := hbr.NewHbrServiceV2(client).DescribeHbrPolicy(policyId)
	if err != nil {
		t.Fatalf("describing hbr policy %s before enabling the backup lock: %v", policyId, err)
	}
	rules := make([]map[string]interface{}, 0)
	if rawRules, ok := objectRaw["Rules"]; ok && rawRules != nil {
		encoded, err := json.Marshal(rawRules)
		if err != nil {
			t.Fatalf("encoding hbr policy rules: %v", err)
		}
		if err := json.Unmarshal(encoded, &rules); err != nil {
			t.Fatalf("decoding hbr policy rules: %v", err)
		}
	}
	locked := 0
	for _, rule := range rules {
		if fmt.Sprint(rule["RuleType"]) != ruleType || fmt.Sprint(rule["Schedule"]) != schedule {
			continue
		}
		rule["Immutable"] = true
		locked++
	}
	if locked != 1 {
		t.Fatalf("hbr policy %s has %d %s rules with schedule %s, expected exactly 1 to lock", policyId, locked, ruleType, schedule)
	}
	encodedRules, err := json.Marshal(rules)
	if err != nil {
		t.Fatalf("encoding hbr policy update rules: %v", err)
	}
	request := map[string]interface{}{
		"PolicyId": policyId,
		"Rules":    string(encodedRules),
	}
	response, err := client.RpcPost("hbr", "2017-09-08", "UpdatePolicyV2", map[string]interface{}{}, request, false)
	if err != nil {
		t.Fatalf("enabling the backup lock out of band on policy %s %s rule %s: %v", policyId, ruleType, schedule, err)
	}
	if success, ok := response["Success"].(bool); ok && !success {
		t.Fatalf("enabling the backup lock out of band on policy %s %s rule %s failed: %v", policyId, ruleType, schedule, response)
	}
	// UpdatePolicyV2 applies the backup lock asynchronously: for a few
	// seconds the describe still reports the rule unlocked, and a
	// follow-up out-of-band update re-sending the rule list would then try
	// to disable the lock again and be rejected by the API, so wait for the
	// lock to be visible before returning.
	for i := 0; i < 15; i++ {
		time.Sleep(2 * time.Second)
		objectRaw, err = hbr.NewHbrServiceV2(client).DescribeHbrPolicy(policyId)
		if err != nil {
			t.Fatalf("describing hbr policy %s while waiting for the backup lock: %v", policyId, err)
		}
		visible := 0
		if rawRules, ok := objectRaw["Rules"]; ok && rawRules != nil {
			encoded, err := json.Marshal(rawRules)
			if err != nil {
				t.Fatalf("encoding hbr policy rules: %v", err)
			}
			pollRules := make([]map[string]interface{}, 0)
			if err := json.Unmarshal(encoded, &pollRules); err != nil {
				t.Fatalf("decoding hbr policy rules: %v", err)
			}
			for _, rule := range pollRules {
				if fmt.Sprint(rule["RuleType"]) == ruleType && fmt.Sprint(rule["Schedule"]) == schedule && rule["Immutable"] == true {
					visible++
				}
			}
		}
		if visible == 1 {
			return
		}
	}
	t.Fatalf("backup lock on hbr policy %s %s rule %s is still not visible", policyId, ruleType, schedule)
}

// testAccHbrPolicyCheckRemoteRuleLocks checks that the remote policy holds
// wantTotal rules of ruleType and that exactly wantLocked of them have the
// backup lock enabled, so several same-type rules can be asserted without
// depending on the set index order.
func testAccHbrPolicyCheckRemoteRuleLocks(ruleType string, wantTotal, wantLocked int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources["alicloud_hbr_policy.default"]
		if !ok {
			return fmt.Errorf("alicloud_hbr_policy.default is missing from state")
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		objectRaw, err := hbr.NewHbrServiceV2(client).DescribeHbrPolicy(resourceState.Primary.ID)
		if err != nil {
			return fmt.Errorf("describing hbr policy %s: %v", resourceState.Primary.ID, err)
		}
		rules := make([]map[string]interface{}, 0)
		if rawRules, ok := objectRaw["Rules"]; ok && rawRules != nil {
			encoded, err := json.Marshal(rawRules)
			if err != nil {
				return fmt.Errorf("encoding hbr policy rules: %v", err)
			}
			if err := json.Unmarshal(encoded, &rules); err != nil {
				return fmt.Errorf("decoding hbr policy rules: %v", err)
			}
		}
		total, locked := 0, 0
		for _, rule := range rules {
			if fmt.Sprint(rule["RuleType"]) != ruleType {
				continue
			}
			total++
			if immutable, _ := rule["Immutable"].(bool); immutable {
				locked++
			}
		}
		if total != wantTotal || locked != wantLocked {
			return fmt.Errorf("remote %s rules: got %d total with %d locked, want %d total with %d locked", ruleType, total, locked, wantTotal, wantLocked)
		}
		return nil
	}
}

func testAccHbrPolicyCheckRemoteRules(expected map[string]bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources["alicloud_hbr_policy.default"]
		if !ok {
			return fmt.Errorf("alicloud_hbr_policy.default is missing from state")
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		objectRaw, err := hbr.NewHbrServiceV2(client).DescribeHbrPolicy(resourceState.Primary.ID)
		if err != nil {
			return fmt.Errorf("describing hbr policy %s: %v", resourceState.Primary.ID, err)
		}
		rules := make([]map[string]interface{}, 0)
		if rawRules, ok := objectRaw["Rules"]; ok && rawRules != nil {
			encoded, err := json.Marshal(rawRules)
			if err != nil {
				return fmt.Errorf("encoding hbr policy rules: %v", err)
			}
			if err := json.Unmarshal(encoded, &rules); err != nil {
				return fmt.Errorf("decoding hbr policy rules: %v", err)
			}
		}
		if len(rules) != len(expected) {
			return fmt.Errorf("expected %d remote rules, got %d", len(expected), len(rules))
		}
		for _, rule := range rules {
			ruleType := fmt.Sprint(rule["RuleType"])
			wantImmutable, ok := expected[ruleType]
			if !ok {
				return fmt.Errorf("unexpected remote rule type %q", ruleType)
			}
			immutable, _ := rule["Immutable"].(bool)
			if immutable != wantImmutable {
				return fmt.Errorf("remote rule %q has immutable=%t, want %t", ruleType, immutable, wantImmutable)
			}
		}
		return nil
	}
}

// Case: a backup lock enabled outside Terraform (console or API) survives later applies
func TestAccAliCloudHbrPolicy_backupLock(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMapImmutable)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependenceImmutable)
	var policyId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "1",
						"policy_type":        "UDM_ECS_ONLY",
						"rules.0.immutable":  "true",
					}),
					testAccHbrPolicyCaptureId(&policyId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				PreConfig: func() {
					testAccHbrPolicyAddSecurityRule(t, policyId)
				},
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "0",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description":            "policy update",
						"policy_name":                   name + "_update",
						"rules.#":                       "1",
						"policy_type":                   "UDM_ECS_ONLY",
						"rules.0.keep_latest_snapshots": "0",
						"rules.0.immutable":             "true",
					}),
					testAccHbrPolicyCheckRemoteRules(map[string]bool{
						"BACKUP":   true,
						"SECURITY": true,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
				ImportStateCheck:  testAccHbrPolicyImportCheckRulesWithLock(2),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "0",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy update",
					"policy_name":        name + "_update",
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "0",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "false",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				ExpectError: regexp.MustCompile("setting immutable = false"),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: false,
				ImportStateCheck:  testAccHbrPolicyImportCheckRulesWithLock(2),
			},
		},
	})
}

// Case: the backup lock is enabled outside Terraform on the rule that the
// configuration manages without the lock, the same way the console does, and
// an extra locked SECURITY rule appears out of band. Refresh must keep the
// managed rule in state with the lock visible as drift instead of dropping
// it, an apply that keeps immutable = false must fail loudly instead of
// silently disabling the lock, and declaring immutable = true converges while
// the out-of-band locked rules stay locked.
func TestAccAliCloudHbrPolicy_outOfBandLock(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyMapImmutable)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBasicDependenceImmutable)
	var policyId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "false",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_description": "policy creation",
						"policy_name":        name,
						"rules.#":            "1",
						"policy_type":        "UDM_ECS_ONLY",
						"rules.0.immutable":  "false",
					}),
					testAccHbrPolicyCaptureId(&policyId),
				),
			},
			{
				// The console enables the backup lock on the managed rule and
				// adds a locked SECURITY rule out of band. The refreshed state
				// must keep the managed rule with immutable = true so the
				// drift stays visible in the plan; dropping the rule from
				// state would let the next apply manage the lock away.
				PreConfig: func() {
					testAccHbrPolicyEnableBackupLock(t, policyId, "BACKUP", "I|1631685600|P1D")
					testAccHbrPolicyAddSecurityRule(t, policyId)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_name":       name,
						"rules.#":           "1",
						"rules.0.immutable": "true",
					}),
				),
			},
			{
				// Keeping immutable = false must fail loudly: the provider
				// never disables an enabled backup lock silently.
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "1",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "false",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				ExpectError: regexp.MustCompile("setting immutable = false"),
			},
			{
				// Declaring immutable = true converges: the apply keeps the
				// lock on the managed rule and forwards the out-of-band locked
				// SECURITY rule, so both rules stay locked remotely.
				Config: testAccConfig(map[string]interface{}{
					"policy_description": "policy creation",
					"policy_name":        name,
					"rules": []map[string]interface{}{
						{
							"rule_type":             "BACKUP",
							"backup_type":           "COMPLETE",
							"schedule":              "I|1631685600|P1D",
							"keep_latest_snapshots": "2",
							"archive_days":          "30",
							"retention":             "1",
							"immutable":             "true",
						},
					},
					"policy_type": "UDM_ECS_ONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_name":                   name,
						"rules.#":                       "1",
						"policy_type":                   "UDM_ECS_ONLY",
						"rules.0.immutable":             "true",
						"rules.0.keep_latest_snapshots": "2",
					}),
					testAccHbrPolicyCheckRemoteRuleLocks("BACKUP", 1, 1),
					testAccHbrPolicyCheckRemoteRuleLocks("SECURITY", 1, 1),
				),
			},
		},
	})
}
