package hbr_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// collection-order: bypass advanced_options.udm_detail.disk_id_list -- pre-existing attribute outside this change
// collection-order: bypass advanced_options.udm_detail.exclude_disk_id_list -- pre-existing attribute outside this change

// Test Hbr PolicyBinding. >>> Resource test cases, automatically generated.
// Case OSS Backup 6221
func TestAccAliCloudHbrPolicyBinding_basic6221(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyBindingMap6221)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBindingBasicDependence6221)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "OSS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_oss_bucket.defaultKtt2XY.id}",
					"policy_binding_description": "policy binding example",
					"source":                     "prefix-example-create/",
					"advanced_options": []map[string]interface{}{
						{
							"oss_detail": []map[string]interface{}{
								{
									"ignore_archive_object":    "false",
									"inventory_cleanup_policy": "NO_CLEANUP",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "OSS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example",
						"source":                     "prefix-example-create/",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled":                   "true",
					"policy_binding_description": "policy binding example (update)",
					"source":                     "prefix-example-update/",
					"advanced_options": []map[string]interface{}{
						{
							"oss_detail": []map[string]interface{}{
								{
									"ignore_archive_object":    "false",
									"inventory_id":             "mock1",
									"inventory_cleanup_policy": "NO_CLEANUP",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled":                   "true",
						"policy_binding_description": "policy binding example (update)",
						"source":                     "prefix-example-update/",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"advanced_options": []map[string]interface{}{
						{
							"oss_detail": []map[string]interface{}{
								{
									"ignore_archive_object":    "true",
									"inventory_id":             "mock2",
									"inventory_cleanup_policy": "DELETE_CURRENT",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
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

var AlicloudHbrPolicyBindingMap6221 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBindingBasicDependence6221(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_hbr_vault" "defaultyk84Hc" {
  vault_type = "STANDARD"
  vault_name = var.name
}

resource "alicloud_hbr_policy" "defaultoqWvHQ" {
  policy_name = var.name
  rules {
    rule_type    = "BACKUP"
    backup_type  = "COMPLETE"
    schedule     = "I|0|P1D"
    retention    = "7"
    vault_id     = alicloud_hbr_vault.defaultyk84Hc.id
    archive_days = "0"
  }
}

resource "alicloud_oss_bucket" "defaultKtt2XY" {
  storage_class = "Standard"
}`, name)
}

// Case ECS File Backup 7242
func TestAccAliCloudHbrPolicyBinding_basic7242(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyBindingMap7242)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBindingBasicDependence7242)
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
					"source_type":                "ECS_FILE",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "i-******************",
					"policy_binding_description": "policy binding example",
					"exclude":                    "[\\\"*.pdf\\\",\\\"*.docx\\\"]",
					"include":                    "[\\\"*.sh\\\",\\\"*.xml\\\"]",
					"source":                     "/root",
					"speed_limit":                "0:24:1024",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "ECS_FILE",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             "i-******************",
						"policy_binding_description": "policy binding example",
						"exclude":                    acctest.CHECKSET,
						"include":                    acctest.CHECKSET,
						"source":                     "/root",
						"speed_limit":                "0:24:1024",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled":                   "true",
					"policy_binding_description": "policy binding example (update)",
					"exclude":                    "[\\\"*.pdf\\\"]",
					"include":                    "[\\\"*.sh\\\"]",
					"source":                     "/opt",
					"speed_limit":                "0:24:2048",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled":                   "true",
						"policy_binding_description": "policy binding example (update)",
						"exclude":                    acctest.CHECKSET,
						"include":                    acctest.CHECKSET,
						"source":                     "/opt",
						"speed_limit":                "0:24:2048",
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

var AlicloudHbrPolicyBindingMap7242 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AlicloudHbrPolicyBindingBasicDependence7242(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_hbr_vault" "defaultQNFISO" {
  vault_type = "STANDARD"
  vault_name = var.name
}

resource "alicloud_hbr_policy" "defaultoqWvHQ" {
  policy_name = var.name
  rules {
    rule_type    = "BACKUP"
    backup_type  = "COMPLETE"
    schedule     = "I|1631685600|P1D"
    retention    = "7"
    archive_days = "0"
    vault_id     = alicloud_hbr_vault.defaultQNFISO.id
  }
  policy_description = "policy example"
}`, name)
}

// Test Hbr PolicyBinding. <<< Resource test cases, automatically generated.

func TestAccAliCloudHbrPolicyBinding_basic6295(t *testing.T) {
	t.Skip("Cloud Back account will mount the resource to NAS file system.")
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6295)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6295)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":    "UDM_ECS",
					"policy_id":      "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id": "${alicloud_instance.defaultrdRDjb.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type": "UDM_ECS",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_binding_description": "policy binding example",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_binding_description": "policy binding example",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_binding_description": "policy binding example (update)",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_binding_description": "policy binding example (update)",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "UDM_ECS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_instance.defaultrdRDjb.id}",
					"policy_binding_description": "policy binding example",
					"advanced_options": []map[string]interface{}{
						{
							"udm_detail": []map[string]interface{}{
								{
									"disk_id_list": []string{
										"d-****************zxcv"},
									"destination_kms_key_id": "snxs-******-******-llam",
									"exclude_disk_id_list": []string{
										"d-****************mopl", "d-****************aqlp"},
									"app_consistent":     true,
									"snapshot_group":     true,
									"ram_role_name":      "AliyunECSBackupRole",
									"pre_script_path":    "/opt/prescript.sh",
									"post_script_path":   "/opt/postscript.sh",
									"enable_fs_freeze":   true,
									"timeout_in_seconds": 60,
									"enable_writers":     true,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "UDM_ECS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example",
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

var AliCloudHbrPolicyBindingMap6295 = map[string]string{
	"source_type":    acctest.CHECKSET,
	"create_time":    acctest.CHECKSET,
	"data_source_id": acctest.CHECKSET,
	"policy_id":      acctest.CHECKSET,
}

func AliCloudHbrPolicyBindingBasicDependence6295(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_instance_types" "default" {
  image_id                          = data.alicloud_images.default.images.0.id
  system_disk_category              = "cloud_efficiency"
  cpu_core_count                    = 4
  minimum_eni_ipv6_address_quantity = 2
}

data "alicloud_images" "default" {
  name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  most_recent = true
  owners      = "system"
}

resource "alicloud_vpc" "default" {
  vpc_name    = var.name
  enable_ipv6 = "true"
  cidr_block  = "172.16.0.0/12"
}

resource "alicloud_vswitch" "vsw" {
  vpc_id               = alicloud_vpc.default.id
  cidr_block           = "172.16.0.0/21"
  availability_zone    = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  name                 = var.name
  ipv6_cidr_block_mask = "22"
}

resource "alicloud_security_group" "group" {
  security_group_name        = var.name
  description = "foo"
  vpc_id      = alicloud_vpc.default.id
}

resource "alicloud_instance" "defaultrdRDjb" {
  availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  ipv6_address_count         = 1
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  system_disk_category       = "cloud_efficiency"
  image_id                   = data.alicloud_images.default.images.0.id
  instance_name              = var.name
  vswitch_id                 = alicloud_vswitch.vsw.id
  internet_max_bandwidth_out = 10
  security_groups            = alicloud_security_group.group.*.id
}

resource "alicloud_hbr_policy" "defaultoqWvHQ" {
  policy_name = var.name
  rules {
    rule_type    = "BACKUP"
    backup_type  = "COMPLETE"
    schedule     = "I|1631685600|P1D"
    retention    = "7"
    archive_days = "0"
  }
}`, name)
}

// Case Alibaba Nas Backup 6226
func TestAccAliCloudHbrPolicyBinding_basic6226(t *testing.T) {
	t.Skip("After the policy created, Cloud Backup mounts the VPC to the NAS file system, resulting in unexpected behavior.")
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6226)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6226)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":    "NAS",
					"policy_id":      "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id": "${alicloud_nas_file_system.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type": "NAS",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_binding_description": "policy binding example",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_binding_description": "policy binding example",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source": "/",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source": "/",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_binding_description": "policy binding example (update)",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_binding_description": "policy binding example (update)",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source": "/backup",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source": "/backup",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "NAS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_nas_file_system.default.id}",
					"policy_binding_description": "policy binding example",
					"source":                     "/",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "NAS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example",
						"source":                     "/",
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

var AliCloudHbrPolicyBindingMap6226 = map[string]string{
	"source_type":    acctest.CHECKSET,
	"create_time":    acctest.CHECKSET,
	"data_source_id": acctest.CHECKSET,
	"policy_id":      acctest.CHECKSET,
}

func AliCloudHbrPolicyBindingBasicDependence6226(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_hbr_vault" "defaultTDOTE0" {
  vault_type = "STANDARD"
  vault_name = var.name
}

resource "alicloud_hbr_policy" "defaultoqWvHQ" {
  policy_name = var.name
  rules {
    rule_type             = "BACKUP"
    backup_type           = "COMPLETE"
    schedule              = "I|1631685600|P1D"
    retention             = "7"
    archive_days          = "0"
    keep_latest_snapshots = 1
    vault_id              = alicloud_hbr_vault.defaultTDOTE0.id
  }
}

data "alicloud_nas_zones" "default" {
  file_system_type = "standard"
}

resource "alicloud_nas_file_system" "default" {
  protocol_type    = "NFS"
  storage_type     = "Capacity"
  description      = var.name
  encrypt_type     = 1
  file_system_type = "standard"
  recycle_bin {
    status        = "Enable"
    reserved_days = "10"
  }
  nfs_acl {
    enabled = true
  }
  zone_id = data.alicloud_nas_zones.default.zones.0.zone_id
}`, name)
}

// Case ECS File Backup 6219
func TestAccAliCloudHbrPolicyBinding_basic6219(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6219)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6219)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":    "ECS_FILE",
					"policy_id":      "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id": "i-******************",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type": "ECS_FILE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_binding_description": "policy binding example",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_binding_description": "policy binding example",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"exclude": "[\\\"*.pdf\\\",\\\"*.docx\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"exclude": "[\"*.pdf\",\"*.docx\"]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"include": "[\\\"*.sh\\\",\\\"*.xml\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"include": "[\"*.sh\",\"*.xml\"]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source": "/root",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source": "/root",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"speed_limit": "0:24:1024",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"speed_limit": "0:24:1024",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_binding_description": "policy binding example (update)",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_binding_description": "policy binding example (update)",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"exclude": "[\\\"*.pdf\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"exclude": "[\"*.pdf\"]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"include": "[\\\"*.sh\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"include": "[\"*.sh\"]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source": "/opt",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source": "/opt",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"speed_limit": "0:24:2048",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"speed_limit": "0:24:2048",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "ECS_FILE",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "i-******************",
					"policy_binding_description": "policy binding example",
					"exclude":                    "[\\\"*.pdf\\\",\\\"*.docx\\\"]",
					"include":                    "[\\\"*.sh\\\",\\\"*.xml\\\"]",
					"source":                     "/root",
					"speed_limit":                "0:24:1024",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "ECS_FILE",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             "i-******************",
						"policy_binding_description": "policy binding example",
						"exclude":                    "[\"*.pdf\",\"*.docx\"]",
						"include":                    "[\"*.sh\",\"*.xml\"]",
						"source":                     "/root",
						"speed_limit":                "0:24:1024",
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

var AliCloudHbrPolicyBindingMap6219 = map[string]string{
	"source_type":    acctest.CHECKSET,
	"create_time":    acctest.CHECKSET,
	"data_source_id": acctest.CHECKSET,
	"policy_id":      acctest.CHECKSET,
}

func AliCloudHbrPolicyBindingBasicDependence6219(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_hbr_vault" "defaultQNFISO" {
  vault_type = "STANDARD"
  vault_name = var.name
}

resource "alicloud_hbr_policy" "defaultoqWvHQ" {
  policy_name = var.name
  rules {
    rule_type    = "BACKUP"
    backup_type  = "COMPLETE"
    schedule     = "I|1631685600|P1D"
    retention    = "7"
    archive_days = "0"
    vault_id     = alicloud_hbr_vault.defaultQNFISO.id
  }
  policy_description = "policy example"
}`, name)
}

// Case File Backup 6220
func TestAccAliCloudHbrPolicyBinding_basic6220(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6220)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6220)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":    "File",
					"policy_id":      "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id": "c-******************",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type": "File",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_binding_description": "policy binding example",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_binding_description": "policy binding example",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"exclude": "[\\\"*.pdf\\\",\\\"*.docx\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"exclude": "[\"*.pdf\",\"*.docx\"]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"include": "[\\\"*.sh\\\",\\\"*.xml\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"include": "[\"*.sh\",\"*.xml\"]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source": "/root",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source": "/root",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"speed_limit": "0:24:1024",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"speed_limit": "0:24:1024",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_binding_description": "policy binding example (update)",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_binding_description": "policy binding example (update)",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"exclude": "[\\\"*.pdf\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"exclude": "[\"*.pdf\"]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"include": "[\\\"*.sh\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"include": "[\"*.sh\"]",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source": "/opt",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source": "/opt",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"speed_limit": "0:24:2048",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"speed_limit": "0:24:2048",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "File",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "c-******************",
					"policy_binding_description": "policy binding example",
					"exclude":                    "[\\\"*.pdf\\\",\\\"*.docx\\\"]",
					"include":                    "[\\\"*.sh\\\",\\\"*.xml\\\"]",
					"source":                     "/root",
					"speed_limit":                "0:24:1024",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "File",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             "c-******************",
						"policy_binding_description": "policy binding example",
						"exclude":                    "[\"*.pdf\",\"*.docx\"]",
						"include":                    "[\"*.sh\",\"*.xml\"]",
						"source":                     "/root",
						"speed_limit":                "0:24:1024",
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

var AliCloudHbrPolicyBindingMap6220 = map[string]string{
	"source_type":    acctest.CHECKSET,
	"create_time":    acctest.CHECKSET,
	"data_source_id": acctest.CHECKSET,
	"policy_id":      acctest.CHECKSET,
}

func AliCloudHbrPolicyBindingBasicDependence6220(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_hbr_vault" "defaultNcs9DB" {
  vault_type = "STANDARD"
  vault_name = var.name
}

resource "alicloud_hbr_policy" "defaultoqWvHQ" {
  policy_name = var.name
  rules {
    rule_type    = "BACKUP"
    backup_type  = "COMPLETE"
    schedule     = "I|1631685600|P1D"
    retention    = "7"
    archive_days = "0"
    vault_id     = alicloud_hbr_vault.defaultNcs9DB.id
  }
  policy_description = "policy example"
}`, name)
}

// Case ECS Instance Backup 6295  twin
func TestAccAliCloudHbrPolicyBinding_basic6295_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6295)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6295)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "UDM_ECS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_instance.defaultrdRDjb.id}",
					"policy_binding_description": "policy binding example (update)",
					"advanced_options": []map[string]interface{}{
						{
							"udm_detail": []map[string]interface{}{
								{
									"disk_id_list": []string{
										"d-****************lpsa", "d-****************09", "d-****************qpla"},
									"destination_kms_key_id": "sdak-******-******-qozp",
									"exclude_disk_id_list": []string{
										"d-****************qqaa", "d-****************qqxv", "d-****************qblz"},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "UDM_ECS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example (update)",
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

// Case Alibaba Nas Backup 6226  twin
func TestAccAliCloudHbrPolicyBinding_basic6226_twin(t *testing.T) {
	t.Skip("After the policy created, Cloud Backup mounts the VPC to the NAS file system, resulting in unexpected behavior.")
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6226)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6226)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "NAS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_nas_file_system.default.id}",
					"policy_binding_description": "policy binding example (update)",
					"source":                     "/backup",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "NAS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example (update)",
						"source":                     "/backup",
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

// Case ECS File Backup 6219  twin
func TestAccAliCloudHbrPolicyBinding_basic6219_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6219)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6219)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "ECS_FILE",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "i-******************",
					"policy_binding_description": "policy binding example (update)",
					"exclude":                    "[\\\"*.pdf\\\"]",
					"include":                    "[\\\"*.sh\\\"]",
					"source":                     "/opt",
					"speed_limit":                "0:24:2048",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "ECS_FILE",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             "i-******************",
						"policy_binding_description": "policy binding example (update)",
						"exclude":                    "[\"*.pdf\"]",
						"include":                    "[\"*.sh\"]",
						"source":                     "/opt",
						"speed_limit":                "0:24:2048",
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

// Case File Backup 6220  twin
func TestAccAliCloudHbrPolicyBinding_basic6220_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6220)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6220)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "File",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "c-******************",
					"policy_binding_description": "policy binding example (update)",
					"exclude":                    "[\\\"*.pdf\\\"]",
					"include":                    "[\\\"*.sh\\\"]",
					"source":                     "/opt",
					"speed_limit":                "0:24:2048",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "File",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             "c-******************",
						"policy_binding_description": "policy binding example (update)",
						"exclude":                    "[\"*.pdf\"]",
						"include":                    "[\"*.sh\"]",
						"source":                     "/opt",
						"speed_limit":                "0:24:2048",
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

// Case ECS Instance Backup 6295   raw
func TestAccAliCloudHbrPolicyBinding_basic6295_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6295)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6295)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "UDM_ECS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_instance.defaultrdRDjb.id}",
					"policy_binding_description": "policy binding example",
					"advanced_options": []map[string]interface{}{
						{
							"udm_detail": []map[string]interface{}{
								{
									"disk_id_list": []string{
										"d-****************zxcv"},
									"destination_kms_key_id": "snxs-******-******-llam",
									"exclude_disk_id_list": []string{
										"d-****************mopl", "d-****************aqlp"},
									"app_consistent":     true,
									"snapshot_group":     true,
									"ram_role_name":      "AliyunECSBackupRole",
									"pre_script_path":    "/opt/prescript.sh",
									"post_script_path":   "/opt/postscript.sh",
									"enable_fs_freeze":   true,
									"timeout_in_seconds": 60,
									"enable_writers":     true,
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "UDM_ECS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example",
					}),
					// app_consistent/snapshot_group read back true: the provider's
					// create-then-update re-apply re-issues UpdatePolicyBinding with the
					// configured AdvancedOptions, which persists these booleans as configured
					// regardless of the instance disk category (cloud_efficiency here).
					resource.TestCheckResourceAttr(resourceId, "advanced_options.0.udm_detail.0.snapshot_group", "true"),
					resource.TestCheckResourceAttr(resourceId, "advanced_options.0.udm_detail.0.app_consistent", "true"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled":                   "true",
					"policy_binding_description": "policy binding example (update)",
					"advanced_options": []map[string]interface{}{
						{
							"udm_detail": []map[string]interface{}{
								{
									"disk_id_list": []string{
										"d-****************lpsa", "d-****************09", "d-****************qpla"},
									"destination_kms_key_id": "sdak-******-******-qozp",
									"exclude_disk_id_list": []string{
										"d-****************qqaa", "d-****************qqxv", "d-****************qblz"},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled":                   "true",
						"policy_binding_description": "policy binding example (update)",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "false",
					//"advanced_options": []map[string]interface{}{
					//	{
					//		"udm_detail": []map[string]interface{}{
					//			{
					//				"disk_id_list":         []string{},
					//				"exclude_disk_id_list": []string{},
					//			},
					//		},
					//	},
					//},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "false",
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

// Case Alibaba HBR PolicyBinding UDM_ECS with ESSD disks: verifies that when every
// disk attached to the instance is ESSD (satisfying the snapshot consistency-group
// runtime constraint), app_consistent and snapshot_group configured as true are
// persisted and read back as true after create.
func TestAccAliCloudHbrPolicyBinding_udmEssd(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6295)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6295Essd)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.TestSalveRegions)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "UDM_ECS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_instance.defaultrdRDjb.id}",
					"policy_binding_description": "policy binding example",
					"advanced_options": []map[string]interface{}{
						{
							"udm_detail": []map[string]interface{}{
								{
									"app_consistent":   true,
									"snapshot_group":   true,
									"ram_role_name":    "AliyunECSBackupRole",
									"pre_script_path":  "/opt/prescript.sh",
									"post_script_path": "/opt/postscript.sh",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "UDM_ECS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example",
					}),
					resource.TestCheckResourceAttr(resourceId, "advanced_options.0.udm_detail.0.app_consistent", "true"),
					resource.TestCheckResourceAttr(resourceId, "advanced_options.0.udm_detail.0.snapshot_group", "true"),
					resource.TestCheckResourceAttr(resourceId, "advanced_options.0.udm_detail.0.ram_role_name", "AliyunECSBackupRole"),
					resource.TestCheckResourceAttr(resourceId, "advanced_options.0.udm_detail.0.pre_script_path", "/opt/prescript.sh"),
					resource.TestCheckResourceAttr(resourceId, "advanced_options.0.udm_detail.0.post_script_path", "/opt/postscript.sh"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"advanced_options.0.udm_detail.0.disk_id_list",
					"advanced_options.0.udm_detail.0.exclude_disk_id_list",
					"advanced_options.0.udm_detail.0.destination_kms_key_id",
				},
			},
		},
	})
}

func AliCloudHbrPolicyBindingBasicDependence6295Essd(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_essd"
  available_resource_creation = "Instance"
}

data "alicloud_instance_types" "default" {
  availability_zone    = data.alicloud_zones.default.zones.0.id
  instance_type_family = "ecs.c7"
  cpu_core_count       = 2
  memory_size          = 4
  system_disk_category = "cloud_essd"
}

data "alicloud_images" "default" {
  name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  most_recent = true
  owners      = "system"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "vsw" {
  vpc_id            = alicloud_vpc.default.id
  cidr_block        = "172.16.0.0/21"
  availability_zone = data.alicloud_zones.default.zones.0.id
  name              = var.name
}

resource "alicloud_security_group" "group" {
  name        = var.name
  description = "foo"
  vpc_id      = alicloud_vpc.default.id
}

resource "alicloud_instance" "defaultrdRDjb" {
  availability_zone           = data.alicloud_zones.default.zones.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  system_disk_category        = "cloud_essd"
  image_id                    = data.alicloud_images.default.images.0.id
  instance_name               = var.name
  vswitch_id                  = alicloud_vswitch.vsw.id
  internet_max_bandwidth_out = 10
  security_groups            = alicloud_security_group.group.*.id
  data_disks {
    name                  = "${var.name}-essd"
    size                  = 20
    category              = "cloud_essd"
    delete_with_instance  = true
  }
}

resource "alicloud_hbr_policy" "defaultoqWvHQ" {
  policy_name = var.name
  rules {
    rule_type    = "BACKUP"
    backup_type  = "COMPLETE"
    schedule     = "I|1631685600|P1D"
    retention    = "7"
    archive_days = "0"
  }
}

`, name)
}

// Case Alibaba Nas Backup 6226   raw
func TestAccAliCloudHbrPolicyBinding_basic6226_raw(t *testing.T) {
	t.Skip("After the policy created, Cloud Backup mounts the VPC to the NAS file system, resulting in unexpected behavior.")
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6226)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6226)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "NAS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_nas_file_system.default.id}",
					"policy_binding_description": "policy binding example",
					"source":                     "/",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "NAS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example",
						"source":                     "/",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled":                   "true",
					"policy_binding_description": "policy binding example (update)",
					"source":                     "/backup",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled":                   "true",
						"policy_binding_description": "policy binding example (update)",
						"source":                     "/backup",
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

// Case ECS File Backup 6219   raw
func TestAccAliCloudHbrPolicyBinding_basic6219_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6219)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6219)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "ECS_FILE",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "i-******************",
					"policy_binding_description": "policy binding example",
					"exclude":                    "[\\\"*.pdf\\\",\\\"*.docx\\\"]",
					"include":                    "[\\\"*.sh\\\",\\\"*.xml\\\"]",
					"source":                     "/root",
					"speed_limit":                "0:24:1024",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "ECS_FILE",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             "i-******************",
						"policy_binding_description": "policy binding example",
						"exclude":                    "[\"*.pdf\",\"*.docx\"]",
						"include":                    "[\"*.sh\",\"*.xml\"]",
						"source":                     "/root",
						"speed_limit":                "0:24:1024",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled":                   "true",
					"policy_binding_description": "policy binding example (update)",
					"exclude":                    "[\\\"*.pdf\\\"]",
					"include":                    "[\\\"*.sh\\\"]",
					"source":                     "/opt",
					"speed_limit":                "0:24:2048",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled":                   "true",
						"policy_binding_description": "policy binding example (update)",
						"exclude":                    "[\"*.pdf\"]",
						"include":                    "[\"*.sh\"]",
						"source":                     "/opt",
						"speed_limit":                "0:24:2048",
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

// Case File Backup 6220   raw
func TestAccAliCloudHbrPolicyBinding_basic6220_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap6220)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6220)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_type":                "File",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "c-******************",
					"policy_binding_description": "policy binding example",
					"exclude":                    "[\\\"*.pdf\\\",\\\"*.docx\\\"]",
					"include":                    "[\\\"*.sh\\\",\\\"*.xml\\\"]",
					"source":                     "/root",
					"speed_limit":                "0:24:1024",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "File",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             "c-******************",
						"policy_binding_description": "policy binding example",
						"exclude":                    "[\"*.pdf\",\"*.docx\"]",
						"include":                    "[\"*.sh\",\"*.xml\"]",
						"source":                     "/root",
						"speed_limit":                "0:24:1024",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled":                   "true",
					"policy_binding_description": "policy binding example (update)",
					"exclude":                    "[\\\"*.pdf\\\"]",
					"include":                    "[\\\"*.sh\\\"]",
					"source":                     "/opt",
					"speed_limit":                "0:24:2048",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled":                   "true",
						"policy_binding_description": "policy binding example (update)",
						"exclude":                    "[\"*.pdf\"]",
						"include":                    "[\"*.sh\"]",
						"source":                     "/opt",
						"speed_limit":                "0:24:2048",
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

// Case OSS Backup跨账号 7232
func TestAccAliCloudHbrPolicyBinding_basic7232(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default.19"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudHbrPolicyBindingMap7232)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicyossbind%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence7232)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"count":                      "20",
					"source_type":                "OSS",
					"disabled":                   "false",
					"policy_id":                  "${alicloud_hbr_policy.defaultoqWvHQ.id}",
					"data_source_id":             "${alicloud_oss_bucket.defaultKtt2XY[count.index].bucket}",
					"policy_binding_description": "policy binding example",
					"source":                     "prefix-example-create/",
					"cross_account_user_id":      "1",
					"cross_account_role_name":    "mock",
					"cross_account_type":         "CROSS_ACCOUNT",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":                "OSS",
						"disabled":                   "false",
						"policy_id":                  acctest.CHECKSET,
						"data_source_id":             acctest.CHECKSET,
						"policy_binding_description": "policy binding example",
						"source":                     "prefix-example-create/",
						"cross_account_user_id":      "1",
						"cross_account_role_name":    "mock",
						"cross_account_type":         "CROSS_ACCOUNT",
					}),
				),
			},
		},
	})
}

var AliCloudHbrPolicyBindingMap7232 = map[string]string{
	"create_time":    acctest.CHECKSET,
	"source_type":    acctest.CHECKSET,
	"policy_id":      acctest.CHECKSET,
	"data_source_id": acctest.CHECKSET,
}

func AliCloudHbrPolicyBindingBasicDependence7232(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_hbr_vault" "defaultyk84Hc" {
  vault_type = "STANDARD"
  vault_name = var.name
}

resource "alicloud_hbr_policy" "defaultoqWvHQ" {
  policy_description = "created by zhenyuan"
  policy_name        = format("%%s1", var.name)
  rules {
    rule_type             = "BACKUP"
    backup_type           = "COMPLETE"
    schedule              = "I|1631685600|P1D"
    retention             = "7"
    vault_id              = alicloud_hbr_vault.defaultyk84Hc.id
    keep_latest_snapshots = "1"
    archive_days          = "0"
  }
}

resource "alicloud_oss_bucket" "defaultKtt2XY" {
  count         = 20
  storage_class = "Standard"
  bucket        = format("%%s2%%s", var.name, count.index)
}`, name)
}

// TestAccAliCloudHbrPolicyBinding_cpfs covers CPFS agentless backup with a
// pre-provisioned bmcpfs fixture. The borrowed file system is not destroyed.
func TestAccAliCloudHbrPolicyBinding_cpfs(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccHbrCpfs%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testAccHbrPolicyBindingCpfsConfigMissingSource(name),
				ExpectError: regexp.MustCompile("source must be set and non-empty when source_type is CPFS"),
			},
			{
				Config:      testAccHbrPolicyBindingCpfsConfigDeferredSourceType(name),
				ExpectError: regexp.MustCompile("source must be set and non-empty when source_type is CPFS"),
			},
			{
				Config: testAccHbrPolicyBindingCpfsConfigDeferredSource(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceId, "source_type", "CPFS"),
					resource.TestCheckResourceAttrPair(resourceId, "policy_id", "alicloud_hbr_policy.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "data_source_id", "data.alicloud_nas_file_systems.cpfs", "systems.0.id"),
					resource.TestCheckResourceAttr(resourceId, "source", "[\"/\"]"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:      testAccHbrPolicyBindingCpfsConfigMissingSource(name),
				ExpectError: regexp.MustCompile("source must be set and non-empty when source_type is CPFS"),
			},
			{
				Config: testAccHbrPolicyBindingCpfsConfigUpdate(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceId, "source_type", "CPFS"),
					resource.TestCheckResourceAttr(resourceId, "source", "[\"/a\",\"/b\"]"),
					resource.TestCheckResourceAttr(resourceId, "include", "[\"*.txt\"]"),
					resource.TestCheckResourceAttr(resourceId, "exclude", "[\"*.log\"]"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "true"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccHbrPolicyBindingCpfsConfigUpdateFilters(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceId, "source", "[\"/a\",\"/b\"]"),
					resource.TestCheckResourceAttr(resourceId, "include", "[\"*.md\",\"*.txt\"]"),
					resource.TestCheckResourceAttr(resourceId, "exclude", "[\"*.tmp\"]"),
					resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccHbrPolicyBindingCpfsConfigClearFilters(name),
				Check: resource.ComposeTestCheckFunc(
					rc.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceId, "source", "[\"/a\",\"/b\"]"),
					resource.TestCheckResourceAttr(resourceId, "include", ""),
					resource.TestCheckResourceAttr(resourceId, "exclude", ""),
					resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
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

const hbrCpfsSharedFixtureDescription = "shared-hbr-cpfs-lifecycle"

func testAccHbrPolicyBindingCpfsDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_nas_file_systems" "cpfs" {
  description_regex = "^%s$"
}

resource "alicloud_hbr_vault" "default" {
  vault_type = "STANDARD"
  vault_name = var.name
}

resource "alicloud_hbr_policy" "default" {
  policy_name        = format("%%s1", var.name)
  policy_description = "policy for CPFS agentless backup"
  rules {
    rule_type             = "BACKUP"
    backup_type           = "COMPLETE"
    schedule              = "I|1631685600|P1D"
    retention             = "7"
    vault_id              = alicloud_hbr_vault.default.id
    keep_latest_snapshots = "1"
    archive_days          = "0"
  }
}
`, name, hbrCpfsSharedFixtureDescription)
}

func TestUnitHbrPolicyBindingCpfsSharedFixtureNotSweepable(t *testing.T) {
	for _, prefix := range []string{"tf-testAcc", "tf_testAcc"} {
		if strings.HasPrefix(strings.ToLower(hbrCpfsSharedFixtureDescription), strings.ToLower(prefix)) {
			t.Errorf("shared fixture description %q matches NAS sweeper prefix %q", hbrCpfsSharedFixtureDescription, prefix)
		}
	}
	config := testAccHbrPolicyBindingCpfsDependence("policy-binding-test")
	expected := fmt.Sprintf(`description_regex = "^%s$"`, hbrCpfsSharedFixtureDescription)
	if !strings.Contains(config, expected) {
		t.Fatalf("CPFS dependence does not contain %q", expected)
	}
}

func testAccHbrPolicyBindingCpfsConfigDeferredSourceType(name string) string {
	return testAccHbrPolicyBindingCpfsDependence(name) + `
resource "terraform_data" "source_type" {
  input = "CPFS"
}

resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = alicloud_hbr_policy.default.id
  source_type    = terraform_data.source_type.output
  data_source_id = data.alicloud_nas_file_systems.cpfs.systems.0.id
}
`
}

func testAccHbrPolicyBindingCpfsConfigDeferredSource(name string) string {
	return testAccHbrPolicyBindingCpfsDependence(name) + `
resource "terraform_data" "source" {
  input = "[\"/\"]"
}

resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = alicloud_hbr_policy.default.id
  source_type    = "CPFS"
  data_source_id = data.alicloud_nas_file_systems.cpfs.systems.0.id
  source         = terraform_data.source.output
}
`
}

func testAccHbrPolicyBindingCpfsConfigMissingSource(name string) string {
	return testAccHbrPolicyBindingCpfsDependence(name) + `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = alicloud_hbr_policy.default.id
  source_type    = "CPFS"
  data_source_id = data.alicloud_nas_file_systems.cpfs.systems.0.id
}
`
}

func testAccHbrPolicyBindingCpfsConfigUpdate(name string) string {
	return testAccHbrPolicyBindingCpfsDependence(name) + `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = alicloud_hbr_policy.default.id
  source_type    = "CPFS"
  data_source_id = data.alicloud_nas_file_systems.cpfs.systems.0.id
  source         = "[\"/a\",\"/b\"]"
  include        = "[\"*.txt\"]"
  exclude        = "[\"*.log\"]"
  disabled       = "true"
}
`
}

func testAccHbrPolicyBindingCpfsConfigUpdateFilters(name string) string {
	return testAccHbrPolicyBindingCpfsDependence(name) + `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = alicloud_hbr_policy.default.id
  source_type    = "CPFS"
  data_source_id = data.alicloud_nas_file_systems.cpfs.systems.0.id
  source         = "[\"/a\",\"/b\"]"
  include        = "[\"*.md\",\"*.txt\"]"
  exclude        = "[\"*.tmp\"]"
  disabled       = "false"
}
`
}

func testAccHbrPolicyBindingCpfsConfigClearFilters(name string) string {
	return testAccHbrPolicyBindingCpfsDependence(name) + `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = alicloud_hbr_policy.default.id
  source_type    = "CPFS"
  data_source_id = data.alicloud_nas_file_systems.cpfs.systems.0.id
  source         = "[\"/a\",\"/b\"]"
  disabled       = "false"
}
`
}
