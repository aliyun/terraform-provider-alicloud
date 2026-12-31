package hbr_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	osssdk "github.com/aliyun/aliyun-oss-go-sdk/oss"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nas"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/resourcemanager"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func hbrPolicyBindingNullValues(objectType cty.Type) map[string]cty.Value {
	values := make(map[string]cty.Value, len(objectType.AttributeTypes()))
	for name, valueType := range objectType.AttributeTypes() {
		values[name] = cty.NullVal(valueType)
	}
	return values
}

func hbrPolicyBindingRawConfig(resource *sdkschema.Resource, advancedOptions cty.Value) cty.Value {
	objectType := resource.CoreConfigSchema().ImpliedType()
	values := hbrPolicyBindingNullValues(objectType)
	if advancedOptions != cty.NilVal {
		values["advanced_options"] = advancedOptions
	}
	return cty.ObjectVal(values)
}

// collection-order: bypass advanced_options.udm_detail.disk_id_list -- pre-existing attribute outside this change
// collection-order: bypass advanced_options.udm_detail.exclude_disk_id_list -- pre-existing attribute outside this change

// Test Hbr PolicyBinding. >>> Resource test cases, automatically generated.
// Case OSS Backup 6221
func TestAccAliCloudHbrPolicyBinding_basic6221(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHbrPolicyBindingMap6221)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacchbr%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHbrPolicyBindingBasicDependence7242)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6295)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6226)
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6295)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6226)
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6295)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6295Essd)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrpolicybinding%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudHbrPolicyBindingBasicDependence6226)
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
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
		return hbr.NewHbrServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeHbrPolicyBinding")
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccHbrCpfs%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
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

func TestUnitHbrPolicyBindingCrossAccountTypeSchema(t *testing.T) {
	resourceSchema := hbr.ResourcePolicyBinding().Schema["cross_account_type"]
	for _, value := range []string{"SELF_ACCOUNT", "CROSS_ACCOUNT", "CROSS_ACCOUNT_BY_RD"} {
		if _, errors := resourceSchema.ValidateFunc(value, "cross_account_type"); len(errors) > 0 {
			t.Fatalf("expected %q to be accepted: %v", value, errors)
		}
	}
	if _, errors := resourceSchema.ValidateFunc("UNKNOWN", "cross_account_type"); len(errors) == 0 {
		t.Fatal("an unknown cross-account type must be rejected")
	}
}

func TestUnitHbrPolicyBindingReadResourceDirectory(t *testing.T) {
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		if got := r.Form.Get("Action"); got != "DescribePolicyBindings" {
			t.Errorf("Action = %q, want DescribePolicyBindings", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"PolicyBindings": []map[string]interface{}{{
				"PolicyId":           "po-1",
				"DataSourceId":       "bmcpfs-1",
				"SourceType":         "CPFS",
				"CrossAccountType":   "CROSS_ACCOUNT_BY_RD",
				"CrossAccountUserId": 1234567890,
			}},
		})
	})
	data := sdkschema.TestResourceDataRaw(t, hbr.ResourcePolicyBinding().Schema, map[string]interface{}{})
	data.SetId("po-1:CPFS:bmcpfs-1")
	if err := hbr.ResourcePolicyBindingRead(data, client); err != nil {
		t.Fatalf("read resource-directory binding: %v", err)
	}
	if got := data.Get("cross_account_type"); got != "CROSS_ACCOUNT_BY_RD" {
		t.Fatalf("cross_account_type = %q, want CROSS_ACCOUNT_BY_RD", got)
	}
	if got := data.Get("cross_account_user_id"); got != 1234567890 {
		t.Fatalf("cross_account_user_id = %v, want 1234567890", got)
	}
}

func newHbrPolicyBindingTestProviderFactories() map[string]func() (tfprotov5.ProviderServer, error) {
	return map[string]func() (tfprotov5.ProviderServer, error){
		"alicloud": func() (tfprotov5.ProviderServer, error) {
			serverFactory, err := provider.ProtoV5ProviderServerFactory(context.Background(), sdkv2.Provider())
			if err != nil {
				return nil, err
			}
			return serverFactory(), nil
		},
	}
}

func newHbrPolicyBindingManagementClient(region string) (*client.AliyunClient, error) {
	accessKey := os.Getenv("ALICLOUD_ACCESS_KEY")
	secretKey := os.Getenv("ALICLOUD_SECRET_KEY")
	securityToken := os.Getenv("ALICLOUD_SECURITY_TOKEN")
	credentialConfig := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(accessKey).
		SetAccessKeySecret(secretKey)
	if securityToken != "" {
		credentialConfig.SetType("sts").SetSecurityToken(securityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, err
	}
	return client.NewClient(&config.Config{
		AccessKey: accessKey, SecretKey: secretKey, SecurityToken: securityToken, Credential: credential,
		Region: config.Region(region), RegionId: region, AccountType: "International", Protocol: "HTTPS",
		ClientReadTimeout: 30000, ClientConnectTimeout: 10000,
		Endpoints: new(sync.Map), SignVersion: new(sync.Map),
	})
}

func newHbrPolicyBindingMemberClient(memberID string, region string) (*client.AliyunClient, error) {
	credentialConfig := new(credentials.Config).
		SetType("ram_role_arn").
		SetAccessKeyId(os.Getenv("ALICLOUD_ACCESS_KEY")).
		SetAccessKeySecret(os.Getenv("ALICLOUD_SECRET_KEY")).
		SetRoleArn(fmt.Sprintf("acs:ram::%s:role/ResourceDirectoryAccountAccessRole", memberID)).
		SetRoleSessionName("tf-testacc-hbr-rd-checks").
		SetRoleSessionExpiration(3600)
	if securityToken := os.Getenv("ALICLOUD_SECURITY_TOKEN"); securityToken != "" {
		credentialConfig.SetSecurityToken(securityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, err
	}
	return client.NewClient(&config.Config{
		AccessKey: os.Getenv("ALICLOUD_ACCESS_KEY"), SecretKey: os.Getenv("ALICLOUD_SECRET_KEY"), SecurityToken: os.Getenv("ALICLOUD_SECURITY_TOKEN"), Credential: credential,
		Region: config.Region(region), RegionId: region, AccountType: "International", Protocol: "HTTPS",
		ClientReadTimeout: 30000, ClientConnectTimeout: 10000,
		Endpoints: new(sync.Map), SignVersion: new(sync.Map),
	})
}

func newHbrPolicyBindingMemberOssClient(memberID string, region string) (*osssdk.Client, error) {
	credentialConfig := new(credentials.Config).
		SetType("ram_role_arn").
		SetAccessKeyId(os.Getenv("ALICLOUD_ACCESS_KEY")).
		SetAccessKeySecret(os.Getenv("ALICLOUD_SECRET_KEY")).
		SetRoleArn(fmt.Sprintf("acs:ram::%s:role/ResourceDirectoryAccountAccessRole", memberID)).
		SetRoleSessionName("tf-testacc-hbr-oss-discovery").
		SetRoleSessionExpiration(3600)
	if securityToken := os.Getenv("ALICLOUD_SECURITY_TOKEN"); securityToken != "" {
		credentialConfig.SetSecurityToken(securityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, err
	}
	memberCredential, err := credential.GetCredential()
	if err != nil {
		return nil, err
	}
	return osssdk.New(fmt.Sprintf("https://oss-%s.aliyuncs.com", region), *memberCredential.AccessKeyId, *memberCredential.AccessKeySecret, osssdk.SecurityToken(*memberCredential.SecurityToken))
}

func hbrPolicyBindingOssErrorCode(err error) string {
	var serviceErr osssdk.ServiceError
	if errors.As(err, &serviceErr) {
		return serviceErr.Code
	}
	return ""
}

func hbrPolicyBindingOssCreateOutcome(err error) string {
	if err == nil {
		return "success"
	}
	var serviceErr osssdk.ServiceError
	if errors.As(err, &serviceErr) {
		if serviceErr.Code == "BucketAlreadyExists" {
			return "collision"
		}
		if serviceErr.StatusCode >= 400 && serviceErr.StatusCode < 500 && serviceErr.StatusCode != 408 && serviceErr.Code != "RequestTimeout" {
			return "rejected"
		}
	}
	return "uncertain"
}

func hbrPolicyBindingOssBucketExists(ossClient *osssdk.Client, bucketName string) (bool, error) {
	result, err := ossClient.ListBuckets(osssdk.Prefix(bucketName), osssdk.MaxKeys(100))
	if err != nil {
		return false, err
	}
	for _, bucket := range result.Buckets {
		if bucket.Name == bucketName {
			return true, nil
		}
	}
	return false, nil
}

func cleanupHbrPolicyBindingOssProbe(ossClient *osssdk.Client, bucketName string) (bool, error) {
	exists, err := hbrPolicyBindingOssBucketExists(ossClient, bucketName)
	if err != nil || !exists {
		return false, err
	}
	if err := ossClient.DeleteBucket(bucketName); err != nil {
		return true, err
	}
	return true, nil
}

func reconcileHbrPolicyBindingOssProbe(memberID string, region string, bucketName string) error {
	deadline := time.Now().Add(2 * time.Minute)
	for {
		ossClient, err := newHbrPolicyBindingMemberOssClient(memberID, region)
		var deleted bool
		if err == nil {
			deleted, err = cleanupHbrPolicyBindingOssProbe(ossClient, bucketName)
			if err == nil && deleted {
				return nil
			}
		}
		if !time.Now().Before(deadline) {
			if err == nil && !deleted {
				return nil
			}
			return err
		}
		timer := time.NewTimer(5 * time.Second)
		<-timer.C
	}
}

func TestUnitHbrPolicyBindingOssCreateOutcome(t *testing.T) {
	for _, testCase := range []struct {
		name string
		err  error
		want string
	}{
		{name: "success", want: "success"},
		{name: "user disabled", err: osssdk.ServiceError{Code: "UserDisable", StatusCode: 403}, want: "rejected"},
		{name: "access denied", err: osssdk.ServiceError{Code: "AccessDenied", StatusCode: 403}, want: "rejected"},
		{name: "existing name", err: osssdk.ServiceError{Code: "BucketAlreadyExists", StatusCode: 409}, want: "collision"},
		{name: "internal error", err: osssdk.ServiceError{Code: "InternalError", StatusCode: 500}, want: "uncertain"},
		{name: "request timeout status", err: osssdk.ServiceError{Code: "RequestTimeout", StatusCode: 408}, want: "uncertain"},
		{name: "request timeout code", err: osssdk.ServiceError{Code: "RequestTimeout", StatusCode: 400}, want: "uncertain"},
		{name: "transport error", err: errors.New("transport outcome unknown"), want: "uncertain"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if got := hbrPolicyBindingOssCreateOutcome(testCase.err); got != testCase.want {
				t.Fatalf("outcome = %q, want %q", got, testCase.want)
			}
		})
	}
}

func createHbrPolicyBindingNasDataSource(memberClient *client.AliyunClient, name string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	request := map[string]interface{}{
		"ClientToken":    helper.BuildClientToken("TestAccHbrPolicyBindingRD"),
		"Description":    name,
		"StorageType":    "Capacity",
		"FileSystemType": "standard",
		"ProtocolType":   "NFS",
		"DryRun":         "false",
	}
	deadline, _ := ctx.Deadline()
	response, err := memberClient.RpcPostWithContext(ctx, "NAS", "2017-06-26", "CreateFileSystem", nil, request)
	if err != nil {
		return "", err
	}
	fileSystemID := fmt.Sprint(response["FileSystemId"])
	if fileSystemID == "" || fileSystemID == "<nil>" {
		return "", fmt.Errorf("CreateFileSystem returned no test file system ID")
	}
	nasService := nas.NewNasServiceV2(memberClient)
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, time.Until(deadline), 5*time.Second, nasService.NasFileSystemStateRefreshFunc(fileSystemID, "Status", []string{}))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fileSystemID, err
	}
	return fileSystemID, nil
}

func discoverHbrPolicyBindingDataSource(t *testing.T, region string, bindingID *string) (string, string, string) {
	t.Helper()
	managementClient, err := newHbrPolicyBindingManagementClient(region)
	if err != nil {
		t.Fatalf("initialize resource-directory management client: %v", err)
	}
	accountsData := sdkschema.TestResourceDataRaw(t, resourcemanager.DataSourceAccounts().Schema, map[string]interface{}{})
	if err := resourcemanager.DataSourceAccountsRead(accountsData, managementClient); err != nil {
		t.Fatalf("list resource-directory members: %v", err)
	}
	healthyStatuses := map[string]bool{"CreateSuccess": true, "InviteSuccess": true, "PromoteSuccess": true}
	var members []string
	accounts, _ := accountsData.Get("accounts").([]interface{})
	for _, raw := range accounts {
		item := raw.(map[string]interface{})
		status, _ := item["status"].(string)
		deletionStatus, _ := item["deletion_status"].(string)
		if healthyStatuses[status] && deletionStatus == "" {
			members = append(members, fmt.Sprint(item["account_id"]))
		}
	}
	sort.Strings(members)
	if len(members) == 0 {
		t.Fatal("no healthy, non-deleting resource-directory member was found")
	}
	var nasMembers []string
	hbrService := hbr.NewHbrServiceV2(managementClient)
	for _, memberID := range members {
		if _, err := hbrService.DescribeHbrCrossAccount(memberID + ":"); err == nil {
			t.Logf("skip resource-directory member with a pre-existing cross-account relationship: %s", memberID)
			continue
		} else if !errs.NotFoundError(err) {
			t.Logf("skip resource-directory member whose cross-account relationship cannot be verified; error type: %T", err)
			continue
		}
		ossClient, err := newHbrPolicyBindingMemberOssClient(memberID, region)
		if err != nil {
			t.Logf("skip resource-directory member whose role cannot be assumed; error type: %T", err)
			continue
		}
		nasMembers = append(nasMembers, memberID)
		probeName := fmt.Sprintf("tf-testacc-hbr-rd-probe-%09d", tfacctest.RandIntRange(0, 999999999))
		exists, err := hbrPolicyBindingOssBucketExists(ossClient, probeName)
		if err != nil {
			t.Logf("skip resource-directory member whose OSS service cannot be listed; error type: %T", err)
			continue
		}
		if exists {
			t.Logf("skip pre-existing OSS probe name without modifying it: %s", probeName)
			continue
		}
		createErr := ossClient.CreateBucket(probeName)
		createErrorCode := hbrPolicyBindingOssErrorCode(createErr)
		createOutcome := hbrPolicyBindingOssCreateOutcome(createErr)
		if createOutcome == "rejected" || createOutcome == "collision" {
			t.Logf("skip resource-directory member after definite OSS create outcome %q; code: %s", createOutcome, createErrorCode)
			continue
		}
		if createOutcome == "success" {
			t.Cleanup(func() {
				if bindingID != nil && *bindingID != "" {
					if err := testAccHbrPolicyBindingAbsent(managementClient, bindingID)(nil); err != nil {
						t.Errorf("verify binding absence before OSS cleanup: %v", err)
						return
					}
				}
				if err := reconcileHbrPolicyBindingOssProbe(memberID, region, probeName); err != nil {
					t.Errorf("delete test OSS bucket %q: error type %T", probeName, err)
				}
			})
			t.Logf("selected healthy resource-directory member with verified OSS write capability: %s", memberID)
			return memberID, "OSS", probeName
		}
		probeCleaned := false
		t.Cleanup(func() {
			if probeCleaned {
				return
			}
			if err := reconcileHbrPolicyBindingOssProbe(memberID, region, probeName); err != nil {
				t.Errorf("reconcile uncertain OSS probe bucket %q: error type %T", probeName, err)
			}
		})
		deleted, err := cleanupHbrPolicyBindingOssProbe(ossClient, probeName)
		if err != nil {
			t.Logf("uncertain OSS probe reconciliation will be retried with refreshed credentials: error type: %T", err)
		} else {
			probeCleaned = deleted
		}
		t.Logf("resource-directory member OSS create outcome remains uncertain; error type: %T; code: %s", createErr, createErrorCode)
	}
	for _, memberID := range nasMembers {
		memberClient, err := newHbrPolicyBindingMemberClient(memberID, region)
		if err != nil {
			t.Logf("skip NAS fallback member whose role cannot be assumed; error type: %T", err)
			continue
		}
		name := fmt.Sprintf("tf-testacchbrpolicybindingrd%d", tfacctest.RandIntRange(10000, 99999))
		fileSystemID, err := createHbrPolicyBindingNasDataSource(memberClient, name)
		if fileSystemID != "" && err != nil {
			t.Cleanup(func() {
				if cleanupErr := deleteHbrPolicyBindingNasFileSystem(memberClient, fileSystemID); cleanupErr != nil {
					t.Errorf("delete partially created NAS file system %q: error type %T", fileSystemID, cleanupErr)
				}
			})
		}
		if err == nil {
			t.Cleanup(func() {
				if cleanupErr := cleanupHbrPolicyBindingNasSafe(managementClient, memberClient, memberID, fileSystemID, bindingID); cleanupErr != nil {
					t.Errorf("clean selected NAS file system %q: error type %T", fileSystemID, cleanupErr)
				}
			})
			t.Logf("selected healthy resource-directory member with standard NAS capability: %s", memberID)
			return memberID, "NAS", fileSystemID
		}
		if fileSystemID == "" && !errs.IsExpectedErrors(err, []string{"User.Disabled", "User.InDebt"}) {
			t.Fatalf("NAS create returned no ID with an unresolved outcome; stop without trying another member; potential test-owned residual requires platform reconciliation: error type %T", err)
		}
		t.Logf("skip resource-directory member after definite NAS rejection; error type: %T", err)
	}
	t.Fatal("no healthy, non-deleting resource-directory member could create the OSS or standard NAS test data source")
	return "", "", ""
}

func captureHbrPolicyBindingID(resourceID string, bindingID *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		resourceState, ok := state.RootModule().Resources[resourceID]
		if !ok || resourceState.Primary.ID == "" {
			return fmt.Errorf("policy binding is missing from the capture state")
		}
		*bindingID = resourceState.Primary.ID
		return nil
	}
}

func testAccHbrPolicyBindingAbsent(managementClient *client.AliyunClient, bindingID *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		if bindingID == nil || *bindingID == "" {
			return fmt.Errorf("policy binding ID was not captured")
		}
		_, err := hbr.NewHbrServiceV2(managementClient).DescribeHbrPolicyBinding(*bindingID)
		if err == nil {
			return fmt.Errorf("policy binding still exists after removal")
		}
		if !errs.NotFoundError(err) {
			return fmt.Errorf("read removed policy binding: %w", err)
		}
		return nil
	}
}

func deleteHbrPolicyBindingNasFileSystem(memberClient *client.AliyunClient, fileSystemID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	nasService := nas.NewNasServiceV2(memberClient)
	_, err := memberClient.RpcPostWithContext(ctx, "NAS", "2017-06-26", "DeleteFileSystem", nil, map[string]interface{}{"FileSystemId": fileSystemID})
	if err != nil && !errs.NotFoundError(err) && !errs.IsExpectedErrors(err, []string{"InvalidFileSystem.NotFound"}) {
		return err
	}
	deadline, _ := ctx.Deadline()
	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), 5*time.Second, func() (interface{}, string, error) {
		object, err := nasService.DescribeNasFileSystem(fileSystemID)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", err
		}
		return object, "Deleting", nil
	})
	_, err = stateConf.WaitForStateContext(ctx)
	return err
}

func cleanupHbrPolicyBindingNas(managementClient *client.AliyunClient, memberClient *client.AliyunClient, memberAccountID string, fileSystemID string) error {
	nasService := nas.NewNasServiceV2(memberClient)
	object, err := nasService.DescribeNasFileSystem(fileSystemID)
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return err
	}
	createTime := hbr.ConvertNasFileSystemStringToUnix(fmt.Sprint(object["CreateTime"]))
	if createTime <= 0 {
		return fmt.Errorf("invalid NAS CreateTime %q", object["CreateTime"])
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	request := map[string]interface{}{
		"FileSystemId":       fileSystemID,
		"CreateTime":         fmt.Sprint(createTime),
		"CrossAccountType":   "CROSS_ACCOUNT_BY_RD",
		"CrossAccountUserId": memberAccountID,
	}
	response, err := managementClient.RpcPostWithContext(ctx, "hbr", "2017-09-08", "DetachNasFileSystem", nil, request)
	if err != nil {
		return fmt.Errorf("detach test NAS file system: %w", err)
	}
	if fmt.Sprint(response["Success"]) == "false" {
		return fmt.Errorf("DetachNasFileSystem failed for the test NAS file system")
	}
	deadline, _ := ctx.Deadline()
	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), 5*time.Second, func() (interface{}, string, error) {
		object, err := nasService.DescribeNasFileSystem(fileSystemID)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", err
		}
		mountTargets, _ := object["MountTargets"].(map[string]interface{})
		targets, _ := mountTargets["MountTarget"].([]interface{})
		if len(targets) == 0 {
			return nil, "", nil
		}
		return object, "Removing", nil
	})
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("wait for test NAS mount-point removal: %w", err)
	}
	return deleteHbrPolicyBindingNasFileSystem(memberClient, fileSystemID)
}

func cleanupHbrPolicyBindingNasSafe(managementClient *client.AliyunClient, memberClient *client.AliyunClient, memberAccountID string, fileSystemID string, bindingID *string) error {
	if bindingID != nil && *bindingID != "" {
		if err := testAccHbrPolicyBindingAbsent(managementClient, bindingID)(nil); err != nil {
			return err
		}
		return cleanupHbrPolicyBindingNas(managementClient, memberClient, memberAccountID, fileSystemID)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	response, err := managementClient.RpcPostWithContextUseNumber(ctx, "hbr", "2017-09-08", "ListProtectedResources", nil, map[string]interface{}{
		"SourceType": "NAS", "ResourceId": fileSystemID, "MaxResults": 100,
	})
	if err != nil {
		return err
	}
	resources, _ := response["ProtectedResources"].([]interface{})
	if len(resources) != 0 {
		return fmt.Errorf("NAS file system has a protection relationship but no binding ID was captured; refuse unsafe detach/delete")
	}
	return deleteHbrPolicyBindingNasFileSystem(memberClient, fileSystemID)
}

func testAccHbrPolicyBindingCleanupNas(managementClient *client.AliyunClient, memberClient *client.AliyunClient, memberAccountID string, fileSystemID string, cleaned *bool) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		if err := cleanupHbrPolicyBindingNas(managementClient, memberClient, memberAccountID, fileSystemID); err != nil {
			return err
		}
		*cleaned = true
		return nil
	}
}

func testAccHbrPolicyBindingRDDestroy(managementClient *client.AliyunClient, memberAccountID string, sourceType string, dataSourceID string, bindingID *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		if err := testAccHbrPolicyBindingAbsent(managementClient, bindingID)(state); err != nil {
			return err
		}
		hbrService := hbr.NewHbrServiceV2(managementClient)
		for name, describe := range map[string]func(string) (map[string]interface{}, error){
			"alicloud_hbr_policy.default": hbrService.DescribeHbrPolicy,
			"alicloud_hbr_vault.default":  hbrService.DescribeHbrVault,
		} {
			resourceState, ok := state.RootModule().Resources[name]
			if !ok || resourceState.Primary.ID == "" {
				return fmt.Errorf("%s is missing from the destroy state", name)
			}
			if _, err := describe(resourceState.Primary.ID); err == nil {
				return fmt.Errorf("%s still exists after destroy", name)
			} else if !errs.NotFoundError(err) {
				return fmt.Errorf("read %s after destroy: %w", name, err)
			}
		}
		if _, err := hbrService.DescribeHbrCrossAccount(memberAccountID + ":"); err == nil {
			return fmt.Errorf("test cross-account relationship still exists after destroy")
		} else if !errs.NotFoundError(err) {
			return fmt.Errorf("read test cross-account relationship after destroy: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		deadline, _ := ctx.Deadline()
		stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), 5*time.Second, func() (interface{}, string, error) {
			request := map[string]interface{}{
				"SourceType": sourceType,
				"ResourceId": dataSourceID,
				"MaxResults": 100,
			}
			response, err := managementClient.RpcPostWithContextUseNumber(ctx, "hbr", "2017-09-08", "ListProtectedResources", nil, request)
			if err != nil {
				return nil, "", err
			}
			resources, _ := response["ProtectedResources"].([]interface{})
			if len(resources) == 0 {
				return nil, "", nil
			}
			return response, "Protected", nil
		})
		if _, err := stateConf.WaitForStateContext(ctx); err != nil {
			return fmt.Errorf("wait for test protected-resource removal: %w", err)
		}
		return nil
	}
}

func TestAccAliCloudHbrPolicyBinding_resourceDirectory(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set before resource-directory data source discovery")
	}
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
	acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
	acctest.PreCheck(t)
	bindingID := ""
	memberAccountID, sourceType, dataSourceID := discoverHbrPolicyBindingDataSource(t, "cn-beijing", &bindingID)
	managementClient, err := newHbrPolicyBindingManagementClient("cn-beijing")
	if err != nil {
		t.Fatalf("initialize independent resource-directory management client: %v", err)
	}
	memberClient, err := newHbrPolicyBindingMemberClient(memberAccountID, "cn-beijing")
	if err != nil {
		t.Fatalf("initialize independent resource-directory member client: error type %T", err)
	}
	memberDataSourceCleaned := false
	expectedSource := "prefix-example/"
	if sourceType == "NAS" {
		expectedSource = "/"
	}
	var v map[string]interface{}
	resourceId := "alicloud_hbr_policy_binding.default"
	effectId := "data.alicloud_hbr_protected_resources.effect"
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrServiceV2(managementClient)
	}, "DescribeHbrPolicyBinding")
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacchbrpolicybindingrd%d", rand)
	steps := []resource.TestStep{
		{
			Config: testAccHbrPolicyBindingResourceDirectoryConfig(name, false, "cn-beijing", memberAccountID, sourceType, dataSourceID, true),
			Check: resource.ComposeTestCheckFunc(
				rc.CheckResourceExists(),
				captureHbrPolicyBindingID(resourceId, &bindingID),
				resource.TestCheckResourceAttr(resourceId, "source_type", sourceType),
				resource.TestCheckResourceAttr(resourceId, "source", expectedSource),
				resource.TestCheckResourceAttr(resourceId, "cross_account_type", "CROSS_ACCOUNT_BY_RD"),
				resource.TestCheckResourceAttrPair(resourceId, "cross_account_user_id", "terraform_data.member_account", "output"),
				resource.TestCheckResourceAttr(resourceId, "data_source_id", dataSourceID),
				resource.TestCheckResourceAttr(resourceId, "disabled", "false"),
				resource.TestCheckResourceAttr(effectId, "resources.#", "1"),
				resource.TestCheckResourceAttr(effectId, "resources.0.resource_owner_id", memberAccountID),
				resource.TestCheckResourceAttrSet(effectId, "resources.0.protected_resource_id"),
				resource.TestCheckResourceAttrSet(effectId, "resources.0.backup_plan_count"),
			),
		},
		{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
		{
			Config: testAccHbrPolicyBindingResourceDirectoryConfig(name, true, "cn-beijing", memberAccountID, sourceType, dataSourceID, true),
			Check: resource.ComposeTestCheckFunc(
				rc.CheckResourceExists(),
				resource.TestCheckResourceAttr(resourceId, "disabled", "true"),
				resource.TestCheckResourceAttr(effectId, "resources.#", "1"),
				resource.TestCheckResourceAttr(effectId, "resources.0.resource_owner_id", memberAccountID),
			),
		},
		{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
		},
	}
	if sourceType == "NAS" {
		steps = append(steps, resource.TestStep{
			Config: testAccHbrPolicyBindingResourceDirectoryConfig(name, true, "cn-beijing", memberAccountID, sourceType, dataSourceID, false),
			Check: resource.ComposeTestCheckFunc(
				testAccHbrPolicyBindingAbsent(managementClient, &bindingID),
				testAccHbrPolicyBindingCleanupNas(managementClient, memberClient, memberAccountID, dataSourceID, &memberDataSourceCleaned),
			),
		})
	}
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: newHbrPolicyBindingTestProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			rc.CheckResourceDestroy(),
			testAccHbrPolicyBindingRDDestroy(managementClient, memberAccountID, sourceType, dataSourceID, &bindingID),
		),
		Steps: steps,
	})
}

func testAccHbrPolicyBindingResourceDirectoryConfig(name string, disabled bool, region string, memberAccountID string, sourceType string, dataSourceID string, includeBinding bool) string {
	sourceConfig := `source = "prefix-example/"`
	if sourceType == "NAS" {
		sourceConfig = `source = "/"`
	}
	bindingConfig := ""
	if includeBinding {
		bindingConfig = fmt.Sprintf(`resource "alicloud_hbr_policy_binding" "default" {
  source_type                = %q
  policy_id                  = alicloud_hbr_policy.default.id
  data_source_id             = var.member_data_source_id
  %s
  cross_account_type         = "CROSS_ACCOUNT_BY_RD"
  cross_account_user_id      = alicloud_hbr_cross_account.resource_directory.cross_account_user_id
  policy_binding_description = %q
  disabled                   = %t
}

data "alicloud_hbr_protected_resources" "effect" {
  source_type = %q
  resource_id = var.member_data_source_id
  depends_on  = [alicloud_hbr_policy_binding.default]
}`, sourceType, sourceConfig, fmt.Sprintf("resource-directory %s binding", sourceType), disabled, sourceType)
	}
	return fmt.Sprintf(`
variable "name" {
  default = %q
}

variable "selected_member_account_id" {
  type    = string
  default = %q
}

variable "member_data_source_id" {
  type    = string
  default = %q
}

provider "alicloud" {
  region = %q
}

data "alicloud_resource_manager_accounts" "default" {}

locals {
  healthy_members = [
    for item in data.alicloud_resource_manager_accounts.default.accounts : item
    if contains(["CreateSuccess", "InviteSuccess", "PromoteSuccess"], item.status) &&
    try(item.deletion_status, "") == "" &&
    item.id == var.selected_member_account_id
  ]
  member_account_id = try(local.healthy_members[0].id, "")
}

resource "terraform_data" "member_account" {
  input = local.member_account_id
  lifecycle {
    precondition {
      condition     = length(local.healthy_members) > 0
      error_message = "A healthy resource-directory member account that is not pending deletion is required."
    }
  }
}

resource "alicloud_hbr_cross_account" "resource_directory" {
  cross_account_type    = "CROSS_ACCOUNT_BY_RD"
  cross_account_user_id = terraform_data.member_account.output
}

resource "alicloud_hbr_vault" "default" {
  vault_type = "STANDARD"
  vault_name = var.name
}

resource "alicloud_hbr_policy" "default" {
  policy_name = var.name
  rules {
    rule_type    = "BACKUP"
    backup_type  = "COMPLETE"
    schedule     = "I|0|P1D"
    retention    = "7"
    vault_id     = alicloud_hbr_vault.default.id
    archive_days = "0"
  }
}

%s
`, name, memberAccountID, dataSourceID, region, bindingConfig)
}

func TestUnitHbrPolicyBindingResourceDirectoryFirstBindingConfig(t *testing.T) {
	config := testAccHbrPolicyBindingResourceDirectoryConfig("policy-binding-rd-test", false, "cn-beijing", "1234567890", "OSS", "bucket-1", true)
	for _, unwanted := range []string{"CPFS", "bmcpfs", "alicloud_hbr_protected_resource_snapshots", "has_snapshot", "TF_VAR_member_account_id", "TF_VAR_member_file_system_id", "var.member_account_id", "var.member_file_system_id", "alias = \"member\"", "assume_role"} {
		if strings.Contains(config, unwanted) {
			t.Fatalf("first-binding config must not depend on %q", unwanted)
		}
	}
	for _, expected := range []string{`source_type                = "OSS"`, `source = "prefix-example/"`, `cross_account_type         = "CROSS_ACCOUNT_BY_RD"`, `data_source_id             = var.member_data_source_id`, `cross_account_user_id      = alicloud_hbr_cross_account.resource_directory.cross_account_user_id`, `data "alicloud_hbr_protected_resources" "effect"`} {
		if !strings.Contains(config, expected) {
			t.Fatalf("first-binding config does not contain %q", expected)
		}
	}

	nasConfig := testAccHbrPolicyBindingResourceDirectoryConfig("policy-binding-rd-test", false, "cn-beijing", "1234567890", "NAS", "nas-1", true)
	for _, expected := range []string{`source_type                = "NAS"`, `source = "/"`, `data_source_id             = var.member_data_source_id`} {
		if !strings.Contains(nasConfig, expected) {
			t.Fatalf("NAS fallback config does not contain %q", expected)
		}
	}

	detachConfig := testAccHbrPolicyBindingResourceDirectoryConfig("policy-binding-rd-test", true, "cn-beijing", "1234567890", "NAS", "nas-1", false)
	for _, unwanted := range []string{"alicloud_hbr_policy_binding", "alicloud_hbr_protected_resources"} {
		if strings.Contains(detachConfig, unwanted) {
			t.Fatalf("NAS detach config must not contain %q", unwanted)
		}
	}
	if !strings.Contains(detachConfig, `resource "alicloud_hbr_cross_account" "resource_directory"`) {
		t.Fatal("NAS detach config must retain the cross-account relationship until its mount point is detached")
	}
}

func TestAccAliCloudHbrPolicyBinding_missingIdentityFields(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      `resource "alicloud_hbr_policy_binding" "default" {}`,
				ExpectError: regexp.MustCompile(`invalid policy_id`),
			},
			{
				Config: `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id   = "p-0000000000000000"
  source_type = "OSS"
}`,
				ExpectError: regexp.MustCompile(`invalid data_source_id`),
			},
			{
				Config: `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = "p-0000000000000000"
  data_source_id = "tf-acc-bucket"
}`,
				ExpectError: regexp.MustCompile(`invalid source_type`),
			},
			{
				Config: `
resource "alicloud_hbr_policy_binding" "default" {
  source_type    = "OSS"
  data_source_id = "tf-acc-bucket"
}`,
				ExpectError: regexp.MustCompile(`invalid policy_id`),
			},
			{
				Config: `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = ""
  source_type    = "OSS"
  data_source_id = "tf-acc-bucket"
}`,
				ExpectError: regexp.MustCompile(`(expected length of policy_id to be at least|invalid policy_id)`),
			},
			{
				Config: `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = "p-0000000000000000"
  source_type    = "OSS"
  data_source_id = ""
}`,
				ExpectError: regexp.MustCompile(`(expected length of data_source_id to be at least|invalid data_source_id)`),
			},
			{
				Config: `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = "p-0000000000000000"
  source_type    = ""
  data_source_id = "tf-acc-bucket"
}`,
				ExpectError: regexp.MustCompile(`(expected source_type to be one of|invalid source_type)`),
			},
			{
				Config: `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = "p-0000000000000000"
  source_type    = "OSS"
  data_source_id = "tf-acc:bucket"
}`,
				ExpectError: regexp.MustCompile(`(expected value of data_source_id to not contain any of|invalid data_source_id)`),
			},
			{
				Config: `
resource "alicloud_hbr_policy_binding" "default" {
  policy_id      = "p-0000:000000000000"
  source_type    = "OSS"
  data_source_id = "tf-acc-bucket"
}`,
				ExpectError: regexp.MustCompile(`(expected value of policy_id to not contain any of|invalid policy_id)`),
			},
		},
	})
}

func TestUnitHbrPolicyBindingIdentitySchemaAndTimeouts(t *testing.T) {
	resourceInternal := hbr.ResourcePolicyBinding()
	resourceSchema := resourceInternal.Schema
	for _, name := range []string{"policy_id", "source_type", "data_source_id"} {
		field := resourceSchema[name]
		if field == nil || field.Required || !field.Optional || !field.Computed || !field.ForceNew {
			t.Fatalf("%s must stay Optional+Computed+ForceNew so existing configurations are not broken by a schema change", name)
		}
	}
	for _, name := range []string{"policy_id", "data_source_id"} {
		for _, bad := range []string{"", ":", "po-1:OSS", "  "} {
			if _, errs := resourceSchema[name].ValidateFunc(bad, name); len(errs) == 0 {
				t.Fatalf("%s value %q was accepted", name, bad)
			}
		}
		for _, good := range []string{"po-1", "bmcpfs-1"} {
			if _, errs := resourceSchema[name].ValidateFunc(good, name); len(errs) != 0 {
				t.Fatalf("%s value %q was rejected: %v", name, good, errs)
			}
		}
	}
	if resourceInternal.Timeouts == nil || resourceInternal.Timeouts.Read == nil {
		t.Fatal("the resource must declare a read timeout")
	}
	if got := *resourceInternal.Timeouts.Read; got != 5*time.Minute {
		t.Fatalf("read timeout = %s, want 5m", got)
	}
}

func TestUnitHbrPolicyBindingRejectsMalformedIdentityAndId(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		t.Errorf("unexpected HBR API call %q for malformed input", r.Form.Get("Action"))
	})
	for _, malformed := range []string{"", "po-1", "po-1:OSS", "po-1:OSS:bucket:extra", "<nil>::", "po-1::bucket", ":OSS:bucket"} {
		data := sdkschema.TestResourceDataRaw(t, hbr.ResourcePolicyBinding().Schema, map[string]interface{}{
			"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1",
		})
		data.SetId(malformed)
		if err := hbr.ResourcePolicyBindingDelete(data, client); err == nil || !strings.Contains(err.Error(), "invalid resource id") {
			t.Fatalf("delete id %q error = %v, want an invalid resource id error", malformed, err)
		}
		if err := hbr.ResourcePolicyBindingRead(data, client); err == nil || !strings.Contains(err.Error(), "invalid resource id") {
			t.Fatalf("read id %q error = %v, want an invalid resource id error", malformed, err)
		}
		if err := hbr.ResourcePolicyBindingUpdate(data, client); err == nil || !strings.Contains(err.Error(), "invalid resource id") {
			t.Fatalf("update id %q error = %v, want an invalid resource id error", malformed, err)
		}
	}
	for _, fields := range []map[string]interface{}{
		{"policy_id": "po:1", "source_type": "OSS", "data_source_id": "bucket-1"},
		{"policy_id": "", "source_type": "OSS", "data_source_id": "bucket-1"},
		{"policy_id": "po-1", "source_type": "INVALID", "data_source_id": "bucket-1"},
		{"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bu:cket"},
		{"policy_id": "po-1", "source_type": "OSS", "data_source_id": "  "},
	} {
		data := sdkschema.TestResourceDataRaw(t, hbr.ResourcePolicyBinding().Schema, fields)
		if err := hbr.ResourcePolicyBindingCreate(data, client); err == nil {
			t.Fatalf("create accepted invalid identity fields %v", fields)
		}
	}
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Fatalf("malformed inputs issued %d HBR API calls, want 0", got)
	}
}

func TestUnitHbrPolicyBindingCreateAdoptsAlreadyBoundDataSource(t *testing.T) {
	var createCalls, describeCalls int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "CreatePolicyBindings":
			atomic.AddInt32(&createCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":    "PolicyAlreadyBoundWithThisDataSource",
				"Message": "This datasource has already been bound with the policy, please use another one.",
			})
		case "DescribePolicyBindings":
			atomic.AddInt32(&describeCalls, 1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"PolicyBindings": []map[string]interface{}{{
					"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1",
					"PolicyBindingId": "pd-1", "Disabled": false, "CreatedTime": 1798504937,
				}},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	data := sdkschema.TestResourceDataRaw(t, hbr.ResourcePolicyBinding().Schema, map[string]interface{}{
		"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1",
	})
	if err := hbr.ResourcePolicyBindingCreate(data, client); err != nil {
		t.Fatalf("create with an already-bound data source: %v", err)
	}
	if got := data.Id(); got != "po-1:OSS:bucket-1" {
		t.Fatalf("adopted id = %q, want po-1:OSS:bucket-1", got)
	}
	if got := data.Get("policy_id"); got != "po-1" {
		t.Fatalf("adopted policy_id = %v, want po-1", got)
	}
	if got := data.Get("data_source_id"); got != "bucket-1" {
		t.Fatalf("adopted data_source_id = %v, want bucket-1", got)
	}
	if got := data.Get("create_time"); got != "1798504937" {
		t.Fatalf("adopted create_time = %v, want numeric CreatedTime decoded as 1798504937", got)
	}
	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Fatalf("create attempts = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 2 {
		t.Fatalf("describe calls = %d, want one adoption probe plus one read", got)
	}
}

func TestUnitHbrPolicyBindingCreateAdoptionConvergesPlan(t *testing.T) {
	var createCalls, updateCalls, describeCalls int32
	binding := map[string]interface{}{
		"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1",
		"PolicyBindingId": "pd-1", "Disabled": true, "Include": "remote-include", "Exclude": "remote-exclude",
		"Source": "old-prefix/", "SpeedLimit": "1", "PolicyBindingDescription": "remote-old",
		"AdvancedOptions": map[string]interface{}{"OssDetail": map[string]interface{}{"IgnoreArchiveObject": true}},
		"CreatedTime":     1798504937,
	}
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "CreatePolicyBindings":
			atomic.AddInt32(&createCalls, 1)
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Code": "PolicyAlreadyBoundWithThisDataSource", "Message": "already bound",
			})
		case "DescribePolicyBindings":
			atomic.AddInt32(&describeCalls, 1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{binding}})
		case "UpdatePolicyBinding":
			atomic.AddInt32(&updateCalls, 1)
			expected := map[string]string{
				"Disabled": "false", "Include": "", "Exclude": "",
				"Source": "", "SpeedLimit": "", "PolicyBindingDescription": "",
			}
			for key, want := range expected {
				values, ok := r.Form[key]
				if !ok || len(values) != 1 || values[0] != want {
					t.Errorf("UpdatePolicyBinding %s = %v, want present %q", key, values, want)
				}
			}
			var advancedOptions map[string]interface{}
			if err := json.Unmarshal([]byte(r.Form.Get("AdvancedOptions")), &advancedOptions); err != nil {
				t.Errorf("decode AdvancedOptions: %v", err)
			}
			ossDetail, _ := advancedOptions["OssDetail"].(map[string]interface{})
			if got := ossDetail["IgnoreArchiveObject"]; got != false {
				t.Errorf("AdvancedOptions OssDetail IgnoreArchiveObject = %v, want false", got)
			}
			binding["Disabled"] = false
			binding["Include"] = ""
			binding["Exclude"] = ""
			binding["Source"] = ""
			binding["SpeedLimit"] = ""
			binding["PolicyBindingDescription"] = ""
			binding["AdvancedOptions"] = advancedOptions
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	fields := map[string]interface{}{
		"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1",
		"disabled": false, "include": "", "exclude": "",
		"source": "", "speed_limit": "", "policy_binding_description": "",
		"advanced_options": []interface{}{map[string]interface{}{
			"oss_detail": []interface{}{map[string]interface{}{"ignore_archive_object": false}},
		}},
	}
	resourceInternal := hbr.ResourcePolicyBinding()
	diff, err := resourceInternal.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(fields), nil)
	if err != nil {
		t.Fatalf("diff adoption configuration: %v", err)
	}
	rawType := resourceInternal.CoreConfigSchema().ImpliedType()
	advancedType := rawType.AttributeType("advanced_options")
	advancedValues := hbrPolicyBindingNullValues(advancedType.ElementType())
	ossType := advancedType.ElementType().AttributeType("oss_detail")
	ossValues := hbrPolicyBindingNullValues(ossType.ElementType())
	ossValues["ignore_archive_object"] = cty.False
	advancedValues["oss_detail"] = cty.ListVal([]cty.Value{cty.ObjectVal(ossValues)})
	diff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, cty.ListVal([]cty.Value{cty.ObjectVal(advancedValues)}))
	state, diags := resourceInternal.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("adopt and converge existing binding: %v", diags)
	}
	if got := state.Attributes["disabled"]; got != "false" {
		t.Fatalf("disabled = %q, want planned false", got)
	}
	if got := state.Attributes["policy_binding_description"]; got != "" {
		t.Fatalf("policy_binding_description = %q, want planned empty value", got)
	}
	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Fatalf("create attempts = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&updateCalls); got != 1 {
		t.Fatalf("update calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 2 {
		t.Fatalf("describe calls = %d, want adoption probe and final create read", got)
	}
}

func TestUnitHbrPolicyBindingCreateAdoptionFailureRetainsId(t *testing.T) {
	for _, createCode := range []string{"PolicyAlreadyBoundWithThisDataSource", "InternalError"} {
		t.Run(createCode, func(t *testing.T) {
			var updateCalls int32
			client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				switch r.Form.Get("Action") {
				case "CreatePolicyBindings":
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": createCode})
				case "DescribePolicyBindings":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{{
						"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1", "Disabled": true,
					}}})
				case "UpdatePolicyBinding":
					atomic.AddInt32(&updateCalls, 1)
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidParameter", "Message": "injected adoption update failure"})
				}
			})
			fields := map[string]interface{}{"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1", "disabled": false}
			resourceInternal := hbr.ResourcePolicyBinding()
			diff, err := resourceInternal.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(fields), nil)
			if err != nil {
				t.Fatalf("diff adoption configuration: %v", err)
			}
			diff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, cty.NilVal)
			state, diags := resourceInternal.Apply(context.Background(), nil, diff, client)
			if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "InvalidParameter") {
				t.Fatalf("adoption update diagnostics = %v, want InvalidParameter", diags)
			}
			if state == nil || state.ID != "po-1:OSS:bucket-1" {
				t.Fatalf("state after adoption update failure = %#v, want retained ID", state)
			}
			if got := atomic.LoadInt32(&updateCalls); got != 1 {
				t.Fatalf("update calls = %d, want 1", got)
			}
		})
	}
}

func TestUnitHbrPolicyBindingCreateRecoverySeparatesReadBudget(t *testing.T) {
	var requests []string
	var describeCalls int32
	binding := map[string]interface{}{"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1", "Disabled": true}
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		action := r.Form.Get("Action")
		requests = append(requests, action)
		switch action {
		case "CreatePolicyBindings":
			<-r.Context().Done()
		case "DescribePolicyBindings":
			if err := r.Context().Err(); err != nil {
				t.Errorf("recovery read context: %v", err)
			}
			if atomic.AddInt32(&describeCalls, 1) == 2 {
				time.Sleep(100 * time.Millisecond)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{binding}})
		case "UpdatePolicyBinding":
			if err := r.Context().Err(); err != nil {
				t.Errorf("recovery update context: %v", err)
			}
			if got := r.Form.Get("Disabled"); got != "false" {
				t.Errorf("Disabled = %q, want false", got)
			}
			binding["Disabled"] = false
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		}
	})
	fields := map[string]interface{}{
		"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1", "disabled": false,
		"timeouts": map[string]interface{}{"create": "50ms", "read": "2s"},
	}
	resourceInternal := hbr.ResourcePolicyBinding()
	diff, err := resourceInternal.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(fields), nil)
	if err != nil {
		t.Fatalf("diff recovery configuration: %v", err)
	}
	diff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, cty.NilVal)
	state, diags := resourceInternal.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("create recovery chain: %v", diags)
	}
	if state == nil || state.ID != "po-1:OSS:bucket-1" {
		t.Fatalf("recovery state = %#v, want adopted ID", state)
	}
	want := []string{"CreatePolicyBindings", "DescribePolicyBindings", "UpdatePolicyBinding", "DescribePolicyBindings"}
	if strings.Join(requests, ",") != strings.Join(want, ",") {
		t.Fatalf("recovery requests = %v, want %v", requests, want)
	}
}

func TestUnitHbrPolicyBindingCreateAdoptionAdvancedOptionsRemoval(t *testing.T) {
	for _, tc := range []struct {
		name              string
		configured        []interface{}
		rawMode           string
		wantUpdates       int32
		wantAdvancedItems string
	}{
		{name: "omitted preserves remote", wantUpdates: 0, wantAdvancedItems: "1"},
		{name: "explicit empty list clears", configured: []interface{}{}, rawMode: "empty-list", wantUpdates: 1, wantAdvancedItems: "0"},
		{name: "explicit empty block clears", configured: []interface{}{map[string]interface{}{}}, rawMode: "empty-block", wantUpdates: 1, wantAdvancedItems: "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var updateCalls int32
			binding := map[string]interface{}{
				"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1",
				"Disabled": false, "Include": "", "Exclude": "", "Source": "", "SpeedLimit": "", "PolicyBindingDescription": "",
				"AdvancedOptions": map[string]interface{}{"OssDetail": map[string]interface{}{"IgnoreArchiveObject": true}},
			}
			client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				switch r.Form.Get("Action") {
				case "CreatePolicyBindings":
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "PolicyAlreadyBoundWithThisDataSource"})
				case "DescribePolicyBindings":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{binding}})
				case "UpdatePolicyBinding":
					atomic.AddInt32(&updateCalls, 1)
					values, ok := r.Form["AdvancedOptions"]
					if !ok || len(values) != 1 || values[0] != "{}" {
						t.Errorf("AdvancedOptions = %v, want present empty object", values)
					}
					binding["AdvancedOptions"] = map[string]interface{}{}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{})
				}
			})
			fields := map[string]interface{}{"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1"}
			if tc.configured != nil {
				fields["advanced_options"] = tc.configured
			}
			resourceInternal := hbr.ResourcePolicyBinding()
			diff, err := resourceInternal.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(fields), nil)
			if err != nil {
				t.Fatalf("diff adoption configuration: %v", err)
			}
			rawType := resourceInternal.CoreConfigSchema().ImpliedType()
			advancedType := rawType.AttributeType("advanced_options")
			rawAdvanced := cty.NilVal
			switch tc.rawMode {
			case "empty-list":
				rawAdvanced = cty.ListValEmpty(advancedType.ElementType())
			case "empty-block":
				rawAdvanced = cty.ListVal([]cty.Value{cty.ObjectVal(hbrPolicyBindingNullValues(advancedType.ElementType()))})
			}
			diff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, rawAdvanced)
			state, diags := resourceInternal.Apply(context.Background(), nil, diff, client)
			if diags.HasError() {
				t.Fatalf("adopt with advanced options configuration: %v", diags)
			}
			if got := atomic.LoadInt32(&updateCalls); got != tc.wantUpdates {
				t.Fatalf("update calls = %d, want %d", got, tc.wantUpdates)
			}
			if got := state.Attributes["advanced_options.#"]; got != tc.wantAdvancedItems {
				t.Fatalf("advanced_options.# = %q, want %s", got, tc.wantAdvancedItems)
			}
		})
	}
}

func TestUnitHbrPolicyBindingCreateAdoptionRejectsIdentityMismatch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		configured  map[string]interface{}
		remoteField string
		remoteValue interface{}
		wantField   string
	}{
		{name: "role", configured: map[string]interface{}{"cross_account_role_name": "planned-role"}, remoteField: "CrossAccountRoleName", remoteValue: "remote-role", wantField: "cross_account_role_name"},
		{name: "type", configured: map[string]interface{}{"cross_account_type": "CROSS_ACCOUNT_BY_RD"}, remoteField: "CrossAccountType", remoteValue: "CROSS_ACCOUNT", wantField: "cross_account_type"},
		{name: "member", configured: map[string]interface{}{"cross_account_user_id": 123}, remoteField: "CrossAccountUserId", remoteValue: 456, wantField: "cross_account_user_id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var updateCalls int32
			binding := map[string]interface{}{
				"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1",
				"CrossAccountType": "CROSS_ACCOUNT_BY_RD", "CrossAccountUserId": 123,
			}
			binding[tc.remoteField] = tc.remoteValue
			client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				switch r.Form.Get("Action") {
				case "CreatePolicyBindings":
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "PolicyAlreadyBoundWithThisDataSource"})
				case "DescribePolicyBindings":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{binding}})
				case "UpdatePolicyBinding":
					atomic.AddInt32(&updateCalls, 1)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{})
				}
			})
			fields := map[string]interface{}{"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1"}
			for key, value := range tc.configured {
				fields[key] = value
			}
			data := sdkschema.TestResourceDataRaw(t, hbr.ResourcePolicyBinding().Schema, fields)
			err := hbr.ResourcePolicyBindingCreate(data, client)
			if err == nil || !strings.Contains(err.Error(), tc.wantField) {
				t.Fatalf("adoption error = %v, want %s mismatch", err, tc.wantField)
			}
			if got := data.Id(); got != "" {
				t.Fatalf("mismatched adoption set resource id %q", got)
			}
			if got := atomic.LoadInt32(&updateCalls); got != 0 {
				t.Fatalf("identity mismatch issued %d update calls, want 0", got)
			}
		})
	}
}

func TestUnitHbrPolicyBindingCreateUncertainOutcome(t *testing.T) {
	run := func(t *testing.T, bindingExists bool) (error, int32, int32) {
		var createCalls, describeCalls int32
		client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request: %v", err)
			}
			switch r.Form.Get("Action") {
			case "CreatePolicyBindings":
				atomic.AddInt32(&createCalls, 1)
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Code":    "InternalError",
					"Message": "injected create failure with unknown outcome",
				})
			case "DescribePolicyBindings":
				atomic.AddInt32(&describeCalls, 1)
				bindings := []map[string]interface{}{}
				if bindingExists {
					bindings = append(bindings, map[string]interface{}{
						"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1",
						"CreatedTime": 1798504937,
					})
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": bindings})
			default:
				t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			}
		})
		data := sdkschema.TestResourceDataRaw(t, hbr.ResourcePolicyBinding().Schema, map[string]interface{}{
			"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1",
		})
		err := hbr.ResourcePolicyBindingCreate(data, client)
		return err, atomic.LoadInt32(&createCalls), atomic.LoadInt32(&describeCalls)
	}

	err, creates, _ := run(t, true)
	if err != nil {
		t.Fatalf("create with landed 5xx must adopt the binding: %v", err)
	}
	if creates != 1 {
		t.Fatalf("create attempts with landed 5xx = %d, want 1", creates)
	}

	err, creates, _ = run(t, false)
	if err == nil || !strings.Contains(err.Error(), "InternalError") {
		t.Fatalf("create with unlanded 5xx error = %v, want the original failure", err)
	}
	if creates != 1 {
		t.Fatalf("create attempts with unlanded 5xx = %d, want 1 without blind retry", creates)
	}
}

func TestUnitHbrPolicyBindingReadPaginatesToExactIdentity(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{name: "target on later page"},
		{name: "missing after final page", missing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int32
			client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				if got := r.Form.Get("Action"); got != "DescribePolicyBindings" {
					t.Errorf("Action = %q, want DescribePolicyBindings", got)
				}
				page := atomic.AddInt32(&calls, 1)
				switch page {
				case 1:
					if got := r.Form.Get("NextToken"); got != "" {
						t.Errorf("first-page NextToken = %q, want empty", got)
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"PolicyBindings": []map[string]interface{}{{
							"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "other-a",
						}},
						"NextToken": "page-2",
					})
				case 2:
					if got := r.Form.Get("NextToken"); got != "page-2" {
						t.Errorf("second-page NextToken = %q, want page-2", got)
					}
					dataSourceId := "bucket-1"
					if tc.missing {
						dataSourceId = "other-b"
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"PolicyBindings": []map[string]interface{}{{
							"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": dataSourceId,
						}},
					})
				default:
					t.Errorf("unexpected page request %d", page)
				}
			})
			svc := hbr.NewHbrServiceV2(client)
			object, err := svc.DescribeHbrPolicyBindingWithContext(context.Background(), "po-1:OSS:bucket-1", 5*time.Second)
			if tc.missing {
				if !errs.NotFoundError(err) {
					t.Fatalf("exhausted pagination error = %v, want NotFound", err)
				}
			} else {
				if err != nil {
					t.Fatalf("later-page target read: %v", err)
				}
				if got := fmt.Sprint(object["PolicyId"]); got != "po-1" {
					t.Fatalf("PolicyId = %q, want po-1", got)
				}
				if got := fmt.Sprint(object["SourceType"]); got != "OSS" {
					t.Fatalf("SourceType = %q, want OSS", got)
				}
				if got := fmt.Sprint(object["DataSourceId"]); got != "bucket-1" {
					t.Fatalf("DataSourceId = %q, want bucket-1", got)
				}
			}
			if got := atomic.LoadInt32(&calls); got != 2 {
				t.Fatalf("page requests = %d, want 2", got)
			}
		})
	}
}

func TestUnitHbrPolicyBindingReadSharesBudgetAcrossPages(t *testing.T) {
	var requests, pageTwoRequests atomic.Int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		if got := r.Form.Get("Action"); got != "DescribePolicyBindings" {
			t.Errorf("Action = %q, want DescribePolicyBindings", got)
		}
		requests.Add(1)
		if r.Form.Get("NextToken") == "" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"PolicyBindings": []map[string]interface{}{{
					"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "other-bucket",
				}},
				"NextToken": "page-2",
			})
			return
		}
		pageTwoRequests.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":    "Throttling.User",
			"Message": "Request was denied due to user flow control.",
		})
	})
	svc := hbr.NewHbrServiceV2(client)
	start := time.Now()
	_, err := svc.DescribeHbrPolicyBindingWithContext(context.Background(), "po-1:OSS:bucket-1", 800*time.Millisecond)
	if err == nil {
		t.Fatal("a throttled second page must fail once the shared read budget is exhausted")
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Fatalf("read took %s; the retry budget must be shared across pages instead of restarting per page", elapsed)
	}
	if got := pageTwoRequests.Load(); got < 1 {
		t.Fatalf("second page was not requested; total requests = %d", requests.Load())
	}
}

func TestUnitHbrPolicyBindingReadHonorsContextCancellation(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		t.Errorf("a canceled context must not issue %q", r.Form.Get("Action"))
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := hbr.NewHbrServiceV2(client)
	start := time.Now()
	if _, err := svc.DescribeHbrPolicyBindingWithContext(ctx, "po-1:OSS:bucket-1", time.Minute); err == nil {
		t.Fatal("a canceled read context must fail")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("canceled read took %s", elapsed)
	}
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Fatalf("canceled read issued %d requests, want 0", got)
	}
}

func TestUnitHbrPolicyBindingCreateUnreadableResponse(t *testing.T) {
	for _, bindingExists := range []bool{true, false} {
		var createCalls, describeCalls int32
		client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request: %v", err)
			}
			switch r.Form.Get("Action") {
			case "CreatePolicyBindings":
				atomic.AddInt32(&createCalls, 1)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("not-json"))
			case "DescribePolicyBindings":
				atomic.AddInt32(&describeCalls, 1)
				bindings := []map[string]interface{}{}
				if bindingExists {
					bindings = append(bindings, map[string]interface{}{
						"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1",
						"CreatedTime": 1798504937,
					})
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": bindings})
			default:
				t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			}
		})
		data := sdkschema.TestResourceDataRaw(t, hbr.ResourcePolicyBinding().Schema, map[string]interface{}{
			"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1",
		})
		err := hbr.ResourcePolicyBindingCreate(data, client)
		wantDescribe := int32(1)
		if bindingExists {
			wantDescribe = 2
			if err != nil {
				t.Fatalf("undecodable create response that landed must adopt the binding: %v", err)
			}
			if got := data.Id(); got != "po-1:OSS:bucket-1" {
				t.Fatalf("adopted id = %q, want po-1:OSS:bucket-1", got)
			}
		} else if err == nil {
			t.Fatal("undecodable create response that did not land must fail")
		}
		if got := atomic.LoadInt32(&createCalls); got != 1 {
			t.Fatalf("create attempts = %d, want 1", got)
		}
		if got := atomic.LoadInt32(&describeCalls); got != wantDescribe {
			t.Fatalf("describe calls = %d, want %d", got, wantDescribe)
		}
	}
}

func TestUnitHbrPolicyBindingCreateSkipsProbeWhenRequestNotSent(t *testing.T) {
	var requests int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		t.Errorf("an expired create budget must not issue %q", r.Form.Get("Action"))
	})
	res := hbr.ResourcePolicyBinding()
	res.Timeouts.Create = sdkschema.DefaultTimeout(time.Nanosecond)
	res.Timeouts.Read = sdkschema.DefaultTimeout(2 * time.Second)
	data := res.Data(nil)
	for key, value := range map[string]interface{}{"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1"} {
		if err := data.Set(key, value); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}
	if err := hbr.ResourcePolicyBindingCreate(data, client); err == nil {
		t.Fatal("create with an already-expired budget must fail")
	}
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Fatalf("create with an already-expired budget issued %d requests, want 0", got)
	}
}

func TestUnitHbrPolicyBindingCreatePostWriteReadUsesReadTimeout(t *testing.T) {
	var describeCalls int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "CreatePolicyBindings":
			select {
			case <-time.After(180 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		case "DescribePolicyBindings":
			atomic.AddInt32(&describeCalls, 1)
			select {
			case <-time.After(150 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{{
				"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1", "Disabled": false,
			}}})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	fields := map[string]interface{}{
		"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1",
		"timeouts": map[string]interface{}{"create": "250ms", "read": "5s"},
	}
	resourceInternal := hbr.ResourcePolicyBinding()
	diff, err := resourceInternal.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(fields), nil)
	if err != nil {
		t.Fatalf("diff create configuration: %v", err)
	}
	diff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, cty.NilVal)
	state, diags := resourceInternal.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("post-create read must use the independent read timeout: %v", diags)
	}
	if state == nil || state.ID != "po-1:OSS:bucket-1" {
		t.Fatalf("create state = %#v, want an untainted managed ID", state)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 1 {
		t.Fatalf("describe calls = %d, want 1", got)
	}
}

func TestUnitHbrPolicyBindingCreateUdmReapplyAfterIndependentRead(t *testing.T) {
	var updateCalls, describeCalls int32
	binding := map[string]interface{}{
		"PolicyId": "po-1", "SourceType": "UDM_ECS", "DataSourceId": "instance-1", "Disabled": false,
		"AdvancedOptions": map[string]interface{}{"UdmDetail": map[string]interface{}{"SnapshotGroup": false}},
	}
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "CreatePolicyBindings":
			select {
			case <-time.After(180 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		case "DescribePolicyBindings":
			atomic.AddInt32(&describeCalls, 1)
			if r.Context().Err() != nil {
				t.Errorf("read context: %v", r.Context().Err())
			}
			if atomic.LoadInt32(&describeCalls) == 1 {
				select {
				case <-time.After(150 * time.Millisecond):
				case <-r.Context().Done():
					return
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{binding}})
		case "UpdatePolicyBinding":
			atomic.AddInt32(&updateCalls, 1)
			if r.Context().Err() != nil {
				t.Errorf("reapply context: %v", r.Context().Err())
			}
			var advancedOptions map[string]interface{}
			if err := json.Unmarshal([]byte(r.Form.Get("AdvancedOptions")), &advancedOptions); err != nil {
				t.Errorf("decode AdvancedOptions: %v", err)
			}
			udmDetail, _ := advancedOptions["UdmDetail"].(map[string]interface{})
			if got := udmDetail["SnapshotGroup"]; got != true {
				t.Errorf("AdvancedOptions UdmDetail SnapshotGroup = %v, want true", got)
			}
			binding["AdvancedOptions"] = advancedOptions
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	fields := map[string]interface{}{
		"policy_id": "po-1", "source_type": "UDM_ECS", "data_source_id": "instance-1",
		"advanced_options": []interface{}{map[string]interface{}{
			"udm_detail": []interface{}{map[string]interface{}{"snapshot_group": true}},
		}},
		"timeouts": map[string]interface{}{"create": "250ms", "update": "2s", "read": "5s"},
	}
	resourceInternal := hbr.ResourcePolicyBinding()
	diff, err := resourceInternal.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(fields), nil)
	if err != nil {
		t.Fatalf("diff UDM create configuration: %v", err)
	}
	diff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, cty.NilVal)
	state, diags := resourceInternal.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("UDM reapply must use a live update budget after the independent read: %v", diags)
	}
	if state == nil || state.ID != "po-1:UDM_ECS:instance-1" {
		t.Fatalf("UDM create state = %#v, want an untainted managed ID", state)
	}
	if got := state.Attributes["advanced_options.0.udm_detail.0.snapshot_group"]; got != "true" {
		t.Fatalf("snapshot_group = %q, want true after reapply and final read", got)
	}
	if got := atomic.LoadInt32(&updateCalls); got != 1 {
		t.Fatalf("reapply update calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 2 {
		t.Fatalf("describe calls = %d, want initial read and final read", got)
	}
}

func TestUnitHbrPolicyBindingUpdatePostWriteReadUsesReadTimeout(t *testing.T) {
	var createCalls, updateCalls, describeCalls int32
	binding := map[string]interface{}{
		"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1", "Disabled": false,
	}
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "CreatePolicyBindings":
			atomic.AddInt32(&createCalls, 1)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		case "UpdatePolicyBinding":
			atomic.AddInt32(&updateCalls, 1)
			select {
			case <-time.After(180 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
			binding["Disabled"] = true
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		case "DescribePolicyBindings":
			if atomic.AddInt32(&describeCalls, 1) == 2 {
				select {
				case <-time.After(150 * time.Millisecond):
				case <-r.Context().Done():
					return
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{binding}})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	resourceInternal := hbr.ResourcePolicyBinding()
	createFields := map[string]interface{}{
		"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1", "disabled": false,
		"timeouts": map[string]interface{}{"create": "2s", "read": "5s"},
	}
	createDiff, err := resourceInternal.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(createFields), nil)
	if err != nil {
		t.Fatalf("diff initial create configuration: %v", err)
	}
	createDiff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, cty.NilVal)
	prior, diags := resourceInternal.Apply(context.Background(), nil, createDiff, client)
	if diags.HasError() {
		t.Fatalf("create initial state for update regression: %v", diags)
	}
	fields := map[string]interface{}{
		"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1", "disabled": true,
		"timeouts": map[string]interface{}{"update": "250ms", "read": "5s"},
	}
	diff, err := resourceInternal.Diff(context.Background(), prior, sdkterraform.NewResourceConfigRaw(fields), nil)
	if err != nil {
		t.Fatalf("diff update configuration: %v", err)
	}
	if diff.RequiresNew() {
		t.Fatalf("disabled-only update unexpectedly requires replacement: %#v", diff)
	}
	diff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, cty.NilVal)
	state, diags := resourceInternal.Apply(context.Background(), prior, diff, client)
	if diags.HasError() {
		t.Fatalf("post-update read must use the independent read timeout: %v", diags)
	}
	if state == nil || state.ID != "po-1:OSS:bucket-1" || state.Attributes["disabled"] != "true" {
		t.Fatalf("update state = %#v, want retained ID and disabled=true", state)
	}
	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Fatalf("initial create calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&updateCalls); got != 1 {
		t.Fatalf("update calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 2 {
		t.Fatalf("describe calls = %d, want initial create read and post-update read", got)
	}
}

func TestUnitHbrPolicyBindingCreateRetriesTransientNotFound(t *testing.T) {
	var describeCalls int32
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "CreatePolicyBindings":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{})
		case "DescribePolicyBindings":
			if atomic.AddInt32(&describeCalls, 1) == 1 {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{{
				"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1", "Disabled": false,
			}}})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	fields := map[string]interface{}{
		"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1",
		"timeouts": map[string]interface{}{"create": "2s", "read": "10s"},
	}
	resourceInternal := hbr.ResourcePolicyBinding()
	diff, err := resourceInternal.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(fields), nil)
	if err != nil {
		t.Fatalf("diff create configuration: %v", err)
	}
	diff.RawConfig = hbrPolicyBindingRawConfig(resourceInternal, cty.NilVal)
	state, diags := resourceInternal.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("transient post-create NotFound must be retried without a tainted resource: %v", diags)
	}
	if state == nil || state.ID != "po-1:OSS:bucket-1" {
		t.Fatalf("create state = %#v, want an untainted managed ID", state)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 2 {
		t.Fatalf("describe calls = %d, want one NotFound and one successful read", got)
	}
}

func TestUnitHbrPolicyBindingCreateProbeGetsMinimumRecoveryBudget(t *testing.T) {
	var describeCalls int32
	binding := map[string]interface{}{
		"PolicyId": "po-1", "SourceType": "OSS", "DataSourceId": "bucket-1", "Disabled": false,
	}
	client := newHbrListTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		switch r.Form.Get("Action") {
		case "CreatePolicyBindings":
			select {
			case <-time.After(1200 * time.Millisecond):
			case <-r.Context().Done():
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":    "InternalError",
				"Message": "injected late create failure with unknown outcome",
			})
		case "DescribePolicyBindings":
			if atomic.AddInt32(&describeCalls, 1) == 1 {
				time.Sleep(900 * time.Millisecond)
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Code":    "Throttling.User",
					"Message": "Request was denied due to user flow control.",
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"PolicyBindings": []map[string]interface{}{binding}})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})
	res := hbr.ResourcePolicyBinding()
	res.Timeouts.Create = sdkschema.DefaultTimeout(2 * time.Second)
	res.Timeouts.Read = sdkschema.DefaultTimeout(2 * time.Second)
	data := res.Data(nil)
	for key, value := range map[string]interface{}{"policy_id": "po-1", "source_type": "OSS", "data_source_id": "bucket-1"} {
		if err := data.Set(key, value); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}
	start := time.Now()
	err := hbr.ResourcePolicyBindingCreate(data, client)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("create probe must recover after the remaining create budget expires: %v", err)
	}
	if elapsed > 15*time.Second {
		t.Fatalf("create plus probe took %s, want the throttled probe to retry on its minimum recovery budget", elapsed)
	}
	if got := data.Id(); got != "po-1:OSS:bucket-1" {
		t.Fatalf("recovered id = %q, want po-1:OSS:bucket-1", got)
	}
	if got := atomic.LoadInt32(&describeCalls); got != 3 {
		t.Fatalf("describe calls = %d, want throttled probe, successful probe and final read", got)
	}
}
