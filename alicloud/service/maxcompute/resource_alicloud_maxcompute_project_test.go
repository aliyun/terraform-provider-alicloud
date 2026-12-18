package maxcompute_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/maxcompute"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Case 1
func TestAccAliCloudMaxComputeProject_basic1968(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_maxcompute_project.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudMaxComputeProjectMap1968)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMaxComputeProject")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	acctest.CheckoutSupportedRegions(t, true, config.MaxComputeProjectSupportRegions)
	name := fmt.Sprintf("tf_testaccmp%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudMaxComputeProjectBasicDependence1968)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"default_quota":    "默认后付费Quota",
					"project_name":     "${var.name}",
					"comment":          "${var.name}",
					"product_type":     "PayAsYouGo",
					"is_logical":       "false",
					"three_tier_model": "true",
					"ip_white_list": []map[string]interface{}{
						{
							"ip_list":     "1.1.1.1,2.2.2.2",
							"vpc_ip_list": "10.10.10.10,11.11.11.11",
						},
					},
					"properties": []map[string]interface{}{
						{
							"allow_full_scan":  "false",
							"enable_dr":        "true",
							"enable_decimal2":  "true",
							"retention_days":   "1",
							"sql_metering_max": "0",
							"timezone":         "Asia/Shanghai",
							"type_system":      "2",
							"encryption": []map[string]interface{}{
								{
									"enable":    "true",
									"algorithm": "AESCTR",
									"key":       "f58d854d-7bc0-4a6e-9205-160e10ffedec",
								},
							},
							"table_lifecycle": []map[string]interface{}{
								{
									"type":  "optional",
									"value": "37231",
								},
							},
						},
					},
					"security_properties": []map[string]interface{}{
						{
							"enable_download_privilege":            "false",
							"label_security":                       "true",
							"object_creator_has_access_permission": "true",
							"object_creator_has_grant_permission":  "true",
							"project_protection": []map[string]interface{}{
								{
									"protected": "false",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_quota":         acctest.CHECKSET,
						"project_name":          acctest.CHECKSET,
						"comment":               acctest.CHECKSET,
						"product_type":          acctest.CHECKSET,
						"three_tier_model":      "true",
						"ip_white_list.#":       "1",
						"properties.#":          "1",
						"security_properties.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment":      "${var.name}_u",
					"project_name": "${var.name}_u",
					"is_logical":   "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment":      acctest.CHECKSET,
						"project_name": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"is_logical": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"product_type", "is_logical"},
			},
		},
	})
}

func TestAccAliCloudMaxComputeProject_basic1968_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_maxcompute_project.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudMaxComputeProjectMap1968)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMaxComputeProject")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	acctest.CheckoutSupportedRegions(t, true, config.MaxComputeProjectSupportRegions)
	name := fmt.Sprintf("tf_testaccmp%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudMaxComputeProjectBasicDependence1968)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"default_quota": "默认后付费Quota",
					"project_name":  "${var.name}",
					"comment":       "${var.name}",
					"product_type":  "PayAsYouGo",
					"is_logical":    "false",
					"ip_white_list": []map[string]interface{}{
						{
							"ip_list":     "1.1.1.1,2.2.2.2",
							"vpc_ip_list": "10.10.10.10,11.11.11.11",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_quota":   acctest.CHECKSET,
						"project_name":    acctest.CHECKSET,
						"comment":         acctest.CHECKSET,
						"product_type":    acctest.CHECKSET,
						"ip_white_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"three_tier_model": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"three_tier_model": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"is_logical": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"product_type", "is_logical"},
			},
		},
	})
}

var AliCloudMaxComputeProjectMap1968 = map[string]string{}

func AliCloudMaxComputeProjectBasicDependence1968(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}
`, name)
}

var AliCloudMaxComputeProjectMap7168 = map[string]string{
	"status":       acctest.CHECKSET,
	"owner":        acctest.CHECKSET,
	"project_name": acctest.CHECKSET,
	"create_time":  acctest.CHECKSET,
	"type":         acctest.CHECKSET,
}

func AliCloudMaxComputeProjectBasicDependence7168(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case Terraform发布#57547636 7168  raw
func TestAccAliCloudMaxComputeProject_basic7168_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_maxcompute_project.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudMaxComputeProjectMap7168)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return maxcompute.NewMaxComputeServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeMaxComputeProject")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccmp%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudMaxComputeProjectBasicDependence7168)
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
					"default_quota": "默认后付费Quota",
					"project_name":  name,
					"comment":       "terraform测试项目",
					"properties": []map[string]interface{}{
						{
							"type_system":      "2",
							"sql_metering_max": "10240",
							"encryption": []map[string]interface{}{
								{
									"enable":    "true",
									"algorithm": "AESCTR",
									"key":       "f58d854d-7bc0-4a6e-9205-160e10ffedec",
								},
							},
						},
					},
					"status": "AVAILABLE",
					"ip_white_list": []map[string]interface{}{
						{
							"ip_list":     "10.0.0.0/8",
							"vpc_ip_list": "10.0.0.0/8",
						},
					},
					"security_properties": []map[string]interface{}{
						{
							"using_acl":                            "true",
							"using_policy":                         "true",
							"object_creator_has_access_permission": "true",
							"object_creator_has_grant_permission":  "true",
							"label_security":                       "true",
							"enable_download_privilege":            "true",
							"project_protection": []map[string]interface{}{
								{
									"protected":        "true",
									"exception_policy": "{\\\"Version\\\":\\\"1\\\",\\\"Statement\\\":[{\\\"Action\\\":[\\\"odps:*\\\"],\\\"Resource\\\":[\\\"acs:odps:*:projects/ludong/tables/*\\\"],\\\"Effect\\\":\\\"Allow\\\",\\\"Principal\\\":[\\\"ALIYUN$ludong@aliyun.com\\\"]}]}",
								},
							},
						},
					},
					"tags": map[string]string{
						"Created": "TF-CI",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_quota": "默认后付费Quota",
						"project_name":  name,
						"comment":       "terraform测试项目",
						"status":        "AVAILABLE",
						"tags.%":        "2",
						"tags.Created":  "TF-CI",
						"tags.For":      "Test",
					}),
				),
			},
			{
				// service denies SetProperty once the project is READONLY/FROZEN, so
				// meta changes are applied while AVAILABLE and the status flips alone
				Config: testAccConfig(map[string]interface{}{
					"ip_white_list": []map[string]interface{}{
						{
							"ip_list":     "0.0.0.0/0",
							"vpc_ip_list": "0.0.0.0/0",
						},
					},
					"security_properties": []map[string]interface{}{
						{
							"using_acl":                            "true",
							"using_policy":                         "true",
							"object_creator_has_access_permission": "true",
							"object_creator_has_grant_permission":  "true",
							"label_security":                       "true",
							"enable_download_privilege":            "true",
							"project_protection": []map[string]interface{}{
								{
									"protected":        "true",
									"exception_policy": "{\\\"Version\\\":\\\"1\\\",\\\"Statement\\\":[{\\\"Action\\\":[\\\"odps:*\\\"],\\\"Resource\\\":[\\\"acs:odps:*:projects/ludong/tables/*\\\"],\\\"Effect\\\":\\\"Allow\\\",\\\"Principal\\\":[\\\"ALIYUN$ludong@aliyun.com\\\",\\\"ALIYUN$liuhao@aliyun.com\\\"]}]}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "AVAILABLE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "READONLY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "READONLY",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "FROZEN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						// the service stores user-initiated freeze as FROZEN_BY_USER while the
						// schema only accepts FROZEN as input, so the post-apply plan is not empty
						"status": "FROZEN_BY_USER",
					}),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "AVAILABLE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "AVAILABLE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_properties": []map[string]interface{}{
						{
							"project_protection": []map[string]interface{}{
								{
									"protected": "false",
								},
							},
						},
					},
					"properties": []map[string]interface{}{
						{
							"enable_decimal2":  "false",
							"type_system":      "1",
							"sql_metering_max": "1024",
							"retention_days":   "2",
							"allow_full_scan":  "false",
							"enable_dr":        "true",
							"timezone":         "Asia/Shanghai",
							"table_lifecycle": []map[string]interface{}{
								{
									"type":  "optional",
									"value": "37231",
								},
							},
							"encryption": []map[string]interface{}{
								{
									"enable":    "true",
									"algorithm": "AESCTR",
									"key":       "f58d854d-7bc0-4a6e-9205-160e10ffedec",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":       "AVAILABLE",
						"properties.#": "1",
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"product_type"},
			},
		},
	})
}
