package ecs_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudECSImagePipeline_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_image_pipeline.default"
	ra := resourceAttrInit(resourceId, AlicloudECSImagePipelineMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsImagePipeline")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsimagepipeline%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSImagePipelineBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"base_image_type": "IMAGE",
					"base_image":      "${data.alicloud_images.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"base_image_type": "IMAGE",
						"base_image":      CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"build_content"},
			},
		},
	})
}
func TestAccAliCloudECSImagePipeline_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_image_pipeline.default"
	ra := resourceAttrInit(resourceId, AlicloudECSImagePipelineMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsImagePipeline")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsimagepipeline%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSImagePipelineBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"base_image_type":            "IMAGE",
					"name":                       "${var.name}",
					"description":                "${var.name}",
					"system_disk_size":           "40",
					"vswitch_id":                 "${alicloud_vswitch.default.id}",
					"image_name":                 "${var.name}",
					"delete_instance_on_failure": "true",
					"internet_max_bandwidth_out": "20",
					"to_region_id":               []string{"cn-qingdao", "cn-zhangjiakou"},
					"add_account":                []string{"${data.alicloud_account.default.id}"},
					"instance_type":              "${data.alicloud_instance_types.default.ids.0}",
					"base_image":                 "${data.alicloud_images.default.ids.0}",
					"build_content":              "RUN yum update -y",
					"resource_group_id":          "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"tags":                       map[string]interface{}{"Created": "TF", "Foo": "Bar"},
					"test_content":               "RUN echo test",
					"image_family":               "${var.name}",
					"repair_mode":                "Customized",
					"nvme_support":               "auto",
					"repair_item":                []string{"fstab", "grub"},
					"advanced_options": []map[string]interface{}{
						{
							"retain_cloud_assistant": "false",
							"image_name_suffix":      "disable",
						},
					},
					"image_options": []map[string]interface{}{
						{
							"image_name":   "${var.name}",
							"image_family": "${var.name}",
							"description":  "${var.name}",
							"image_features": []map[string]interface{}{
								{
									"nvme_support": "auto",
								},
							},
							"image_tags": []map[string]interface{}{
								{
									"key":   "Created",
									"value": "TF",
								},
								{
									"key":   "Foo",
									"value": "Bar",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"base_image_type":            "IMAGE",
						"description":                name,
						"system_disk_size":           "40",
						"vswitch_id":                 CHECKSET,
						"image_name":                 name,
						"delete_instance_on_failure": "true",
						"internet_max_bandwidth_out": "20",
						"to_region_id.#":             "2",
						"add_account.#":              "1",
						"instance_type":              CHECKSET,
						"base_image":                 CHECKSET,
						"resource_group_id":          CHECKSET,
						"tags.%":                     "2",
						"tags.Created":               "TF",
						"tags.Foo":                   "Bar",
						"test_content":               "RUN echo test",
						"image_family":               name,
						"repair_mode":                "Customized",
						"nvme_support":               "auto",
						"repair_item.#":              "2",
						"advanced_options.#":         "1",
						"advanced_options.0.retain_cloud_assistant":     "false",
						"advanced_options.0.image_name_suffix":          "disable",
						"image_options.#":                               "1",
						"image_options.0.image_name":                    name,
						"image_options.0.image_family":                  name,
						"image_options.0.image_features.#":              "1",
						"image_options.0.image_features.0.nvme_support": "auto",
						"image_options.0.image_tags.#":                  "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"build_content"},
			},
		},
	})
}

func TestAccAliCloudECSImagePipeline_securityOptions(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_image_pipeline.default"
	ra := resourceAttrInit(resourceId, AlicloudECSImagePipelineMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsImagePipeline")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsimagepipeline%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSImagePipelineBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"base_image_type": "IMAGE",
					"base_image":      "${data.alicloud_images.default.ids.0}",
					"name":            "${var.name}",
					"vswitch_id":      "${alicloud_vswitch.default.id}",
					"image_security_options": []map[string]interface{}{
						{
							"security_scan_mode": "agentless",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"base_image_type":          "IMAGE",
						"base_image":               CHECKSET,
						"image_security_options.#": "1",
						"image_security_options.0.security_scan_mode": "agentless",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"build_content"},
			},
		},
	})
}

func TestAccAliCloudECSImagePipeline_importImageOptions(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_image_pipeline.default"
	ra := resourceAttrInit(resourceId, AlicloudECSImagePipelineMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsImagePipeline")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsimagepipeline%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSImagePipelineOssDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"base_image_type": "OSS",
					"name":            "${var.name}",
					"repair_mode":     "Standard",
					"vswitch_id":      "${alicloud_vswitch.default.id}",
					"import_image_options": []map[string]interface{}{
						{
							"architecture": "x86_64",
							"boot_mode":    "BIOS",
							"description":  "${var.name}",
							"disk_device_mappings": []map[string]interface{}{
								{
									"disk_image_size": "40",
									"format":          "RAW",
									"oss_bucket":      "${alicloud_oss_bucket.default.id}",
									"oss_object":      "${alicloud_oss_bucket_object.default1.id}",
								},
								{
									"disk_image_size": "50",
									"format":          "RAW",
									"oss_bucket":      "${alicloud_oss_bucket.default.id}",
									"oss_object":      "${alicloud_oss_bucket_object.default2.id}",
								},
							},
							"features": []map[string]interface{}{
								{
									"imds_support": "v2",
									"nvme_support": "supported",
								},
							},
							"image_name": "${var.name}",
							"import_image_tags": []map[string]interface{}{
								{
									"key":   "Created",
									"value": "TF",
								},
							},
							"license_type":          "Auto",
							"os_type":               "linux",
							"platform":              "Aliyun",
							"retain_imported_image": "false",
							"retention_strategy":    "RetainNever",
							"role_name":             "${alicloud_ram_role_policy_attachment.default.role_name}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"base_image_type":                                               "OSS",
						"import_image_options.#":                                        "1",
						"import_image_options.0.architecture":                           "x86_64",
						"import_image_options.0.boot_mode":                              "BIOS",
						"import_image_options.0.os_type":                                "linux",
						"import_image_options.0.platform":                               "Aliyun",
						"import_image_options.0.license_type":                           "Auto",
						"import_image_options.0.retention_strategy":                     "RetainNever",
						"import_image_options.0.role_name":                              name,
						"import_image_options.0.features.#":                             "1",
						"import_image_options.0.features.0.imds_support":                "v2",
						"import_image_options.0.features.0.nvme_support":                "supported",
						"import_image_options.0.disk_device_mappings.#":                 "2",
						"import_image_options.0.import_image_tags.#":                    "1",
						"import_image_options.0.disk_device_mappings.0.disk_image_size": "40",
						"import_image_options.0.disk_device_mappings.1.disk_image_size": "50",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"import_image_options": []map[string]interface{}{
						{
							"architecture": "x86_64",
							"boot_mode":    "BIOS",
							"description":  "${var.name}",
							"disk_device_mappings": []map[string]interface{}{
								{
									"disk_image_size": "50",
									"format":          "RAW",
									"oss_bucket":      "${alicloud_oss_bucket.default.id}",
									"oss_object":      "${alicloud_oss_bucket_object.default2.id}",
								},
								{
									"disk_image_size": "40",
									"format":          "RAW",
									"oss_bucket":      "${alicloud_oss_bucket.default.id}",
									"oss_object":      "${alicloud_oss_bucket_object.default1.id}",
								},
							},
							"features": []map[string]interface{}{
								{
									"imds_support": "v2",
									"nvme_support": "supported",
								},
							},
							"image_name": "${var.name}",
							"import_image_tags": []map[string]interface{}{
								{
									"key":   "Created",
									"value": "TF",
								},
							},
							"license_type":          "Auto",
							"os_type":               "linux",
							"platform":              "Aliyun",
							"retain_imported_image": "false",
							"retention_strategy":    "RetainNever",
							"role_name":             "${alicloud_ram_role_policy_attachment.default.role_name}",
						},
					},
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"build_content"},
			},
		},
	})
}

var AlicloudECSImagePipelineMap0 = map[string]string{}

func AlicloudECSImagePipelineBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_resource_manager_resource_groups" "default" {
  name_regex = "default"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}
resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "172.16.0.0/21"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_zones.default.zones.0.id
}
data "alicloud_images" "default" {
  name_regex = "^ubuntu_[0-9]+_[0-9]+_x64*"
  most_recent = true
  owners      = "system"
}
data "alicloud_instance_types" "default" {
  image_id = data.alicloud_images.default.ids.0
}
data "alicloud_account" "default" {}
`, name)
}

func AlicloudECSImagePipelineOssDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}
resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "172.16.0.0/21"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_zones.default.zones.0.id
}
resource "alicloud_oss_bucket" "default" {
  bucket        = "${var.name}-import"
  force_destroy = true
}
resource "alicloud_oss_bucket_object" "default1" {
  bucket  = alicloud_oss_bucket.default.id
  key     = "system.raw"
  content = "imagepipeline-system-disk"
}
resource "alicloud_oss_bucket_object" "default2" {
  bucket  = alicloud_oss_bucket.default.id
  key     = "data.raw"
  content = "imagepipeline-data-disk"
}
resource "alicloud_ram_role" "default" {
  name     = var.name
  force    = true
  document = <<EOF
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ecs.aliyuncs.com"
        ]
      }
    }
  ],
  "Version": "1"
}
  EOF
}
resource "alicloud_ram_policy" "default" {
  policy_name     = "${var.name}-oss-read"
  description     = var.name
  force           = true
  policy_document = <<EOF
{
  "Version": "1",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "oss:GetObject",
        "oss:GetBucketLocation",
        "oss:GetBucketInfo"
      ],
      "Resource": [
        "acs:oss:*:*:${var.name}-import",
        "acs:oss:*:*:${var.name}-import/*"
      ]
    }
  ]
}
  EOF
}
resource "alicloud_ram_role_policy_attachment" "default" {
  role_name   = alicloud_ram_role.default.name
  policy_name = alicloud_ram_policy.default.policy_name
  policy_type = "Custom"
}
`, name)
}
