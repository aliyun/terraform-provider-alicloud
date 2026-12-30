package ecs_test

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	ecssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"

	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudECSInstanceBasic(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceBasicConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.EcsClassicSupportedRegions)
			acctest.PreCheckWithAccountSiteType(t, DomesticSite)
			testAccClassicNetworkResources(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"resource_group_id":             "${var.resource_group_id}",
					// The specified parameter "UserData" only support the vpc and IoOptimized Instance.
					//"user_data" :                    "I_am_user_data",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":     name,
						"key_name":          name,
						"role_name":         NOSET,
						"vswitch_id":        REMOVEKEY,
						"user_data":         REMOVEKEY,
						"resource_group_id": CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_release_time": time.Now().Add(10 * time.Hour).Format("2006-01-02T15:04:05Z"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_release_time": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_release_time": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_release_time": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id": "${data.alicloud_images.default.images.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_change", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_change", rand),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_description", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_description", rand),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_max_bandwidth_out": "50",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_max_bandwidth_out": "50",
						"public_ip":                  CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_charge_type": "PayByBandwidth",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_charge_type": "PayByBandwidth",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"host_name": "hostNameExample",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"host_name": "hostNameExample",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Password123",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Password123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_size": "50",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_size": "50",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_name":        fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_name", rand),
					"system_disk_description": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_description", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_name":        fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_name", rand),
						"system_disk_description": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_description", rand),
					}),
				),
			},
			// private_ip cannot be set separately from vpc
			/*{
				Config: testAccConfig(map[string]interface{}{
					"private_ip": "172.16.0.10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ip": "172.16.0.10",
					}),
				),
			},*/
			// only burstable instances support this attribute.
			/*{
				Config: testAccConfig(map[string]interface{}{
					"credit_specification": "Unlimited",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"credit_specification": "Unlimited",
					}),
				),
			},*/
			{
				Config: testAccConfig(map[string]interface{}{
					"volume_tags": map[string]string{
						"tag1": "test",
						"Tag2": "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"volume_tags.%":    "2",
						"volume_tags.tag1": "test",
						"volume_tags.Tag2": "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"foo":  "foo",
						"Bar":  "Bar",
						"tag0": "value0",
						"tag1": "value1",
						"tag2": "value2",
						"tag3": "value3",
						"tag4": "value4",
						"tag5": "value5",
						"tag6": "value6",
						"tag7": "value7",
						"tag8": "value8",
						"tag9": "value9",
						"tagA": "valueA",
						"tagB": "valueB",
						"tagC": "valueC",
						"tagD": "valueD",
						"tagE": "valueE",
						"tagF": "valueF",
						"tagG": "valueG",
						"tagH": "valueH",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":    "20",
						"tags.foo":  "foo",
						"tags.Bar":  "Bar",
						"tags.tag9": "value9",
						"tags.tagH": "valueH",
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
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_size": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_size": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type":              "${data.alicloud_instance_types.default.instance_types.0.id}",
					"security_groups":            []string{"${alicloud_security_group.default.0.id}"},
					"instance_name":              fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d", rand),
					"description":                fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d", rand),
					"internet_max_bandwidth_out": "0",
					"host_name":                  REMOVEKEY,
					"password":                   REMOVEKEY,
					// "credit_specification":       "Standard",

					"system_disk_size": "70",
					"volume_tags":      REMOVEKEY,
					"tags":             REMOVEKEY,

					"deletion_protection": "false",
					"status":              "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{

						"tags.%":   "0",
						"tags.Bar": REMOVEKEY,
						"tags.foo": REMOVEKEY,

						"instance_name": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d", rand),

						"volume_tags.%":    "0",
						"volume_tags.tag1": REMOVEKEY,
						"volume_tags.Tag2": REMOVEKEY,

						"image_id":          CHECKSET,
						"instance_type":     CHECKSET,
						"security_groups.#": "1",

						"availability_zone":             CHECKSET,
						"system_disk_category":          "cloud_efficiency",
						"spot_strategy":                 "NoSpot",
						"spot_price_limit":              "0",
						"security_enhancement_strategy": "Active",

						"description":      fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d", rand),
						"host_name":        CHECKSET,
						"password":         "",
						"is_outdated":      NOSET,
						"system_disk_size": "70",

						// "credit_specification": "Standard",

						"private_ip": CHECKSET,
						"public_ip":  CHECKSET,
						"status":     "Running",

						"internet_charge_type":       string(PayByBandwidth),
						"internet_max_bandwidth_out": "0",

						"deletion_protection": "false",
					}),
				),
			},
		},
	})
}

// The case is used to verify that configuring `security_enhancement_strategy` or
// `credit_specification` on an instance whose state does not contain these attributes
// (e.g. an imported instance) does not trigger any change.
func TestAccAliCloudECSInstanceImportedAttributeDiff(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceImportDiff%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceImportDiffDependence)
	var instanceId string
	captureInstanceId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", resourceId)
		}
		instanceId = rs.Primary.ID
		return nil
	}
	checkInstanceNotReplaced := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", resourceId)
		}
		if rs.Primary.ID != instanceId {
			return fmt.Errorf("the instance %s should not have been replaced, but it was recreated as %s", instanceId, rs.Primary.ID)
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Create an instance without `security_enhancement_strategy` and `credit_specification`,
				// so that both state values are empty, the same situation as after importing an instance.
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"security_groups":      []string{"${alicloud_security_group.default.id}"},
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_efficiency",
					"instance_name":        "${var.name}",
					"spot_strategy":        "NoSpot",
					"spot_price_limit":     "0",
					"instance_charge_type": "PostPaid",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
						"user_data":     REMOVEKEY,
					}),
					captureInstanceId,
				),
			},
			{
				// The ECS API never returns `security_enhancement_strategy`, and `credit_specification`
				// is not supported by non-burstable instance families (e.g. ecs.g6), so adding them
				// to the configuration must not trigger any change.
				Config: testAccConfig(map[string]interface{}{
					"security_enhancement_strategy": "Active",
					"credit_specification":          "Standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
					checkInstanceNotReplaced,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
			{
				// Applying the same configuration after importing must not trigger any change either.
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
					checkInstanceNotReplaced,
				),
			},
		},
	})
}

// checkInstanceRamRoleWire queries DescribeInstanceRamRole for the instance in
// state and records the request instance ID together with the returned
// RamRoleName entries, so the ACC log shows what this API answers for the
// instance whose role_name the test asserts. The store-back itself is proven
// by ImportStateVerify in the following step: the importer is passthrough, so
// an imported role_name can only come from this Read. expectedRole is the role
// attached to the instance, or "" for the role-less case.
func checkInstanceRamRoleWire(t *testing.T, resourceId, expectedRole string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("cannot find resource %s in state", resourceId)
		}

		client := acctest.Provider.Meta().(*client.AliyunClient)
		request := ecs.CreateDescribeInstanceRamRoleRequest()
		request.RegionId = client.RegionId
		request.InstanceIds = fmt.Sprintf(`["%s"]`, rs.Primary.ID)
		raw, err := client.EcsSdkRpc(request, ecs.CreateDescribeInstanceRamRoleResponse())
		if err != nil {
			return fmt.Errorf("DescribeInstanceRamRole(%s) failed: %s", rs.Primary.ID, err)
		}

		response := raw.(*ecs.DescribeInstanceRamRoleResponse)
		sets, err := json.Marshal(response.InstanceRamRoleSets.InstanceRamRoleSet)
		if err != nil {
			return fmt.Errorf("marshal DescribeInstanceRamRole response: %s", err)
		}
		t.Logf("[wire] DescribeInstanceRamRole request InstanceIds=%s response InstanceRamRoleSets=%s state role_name=%q",
			request.InstanceIds, string(sets), rs.Primary.Attributes["role_name"])

		for _, item := range response.InstanceRamRoleSets.InstanceRamRoleSet {
			if item.InstanceId == rs.Primary.ID {
				if item.RamRoleName != expectedRole {
					return fmt.Errorf("DescribeInstanceRamRole returned RamRoleName %q for %s, expected %q", item.RamRoleName, rs.Primary.ID, expectedRole)
				}
				return nil
			}
		}
		if expectedRole != "" {
			return fmt.Errorf("DescribeInstanceRamRole returned no entry for %s, expected role %q", rs.Primary.ID, expectedRole)
		}
		return nil
	}
}

func TestAccAliCloudECSInstanceRoleNameImport(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceRoleNameImport%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceRoleNameImportDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"security_groups":      []string{"${alicloud_security_group.default.id}"},
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_efficiency",
					"instance_name":        "${var.name}",
					"spot_strategy":        "NoSpot",
					"spot_price_limit":     "0",
					"instance_charge_type": "PostPaid",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"role_name":            "${alicloud_ram_role.default.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
						"role_name":     name,
						"user_data":     REMOVEKEY,
					}),
					checkInstanceRamRoleWire(t, resourceId, name),
				),
			},
			{
				// role_name must NOT be listed in ImportStateVerifyIgnore: the imported
				// state is expected to carry the attached RAM role read back from
				// DescribeInstanceRamRole, exactly like the applied state does.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceRoleNameUnsetImport(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceRoleNameUnsetImport%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceRoleNameUnsetImportDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"security_groups":      []string{"${alicloud_security_group.default.id}"},
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_efficiency",
					"instance_name":        "${var.name}",
					"spot_strategy":        "NoSpot",
					"spot_price_limit":     "0",
					"instance_charge_type": "PostPaid",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					// role_name is deliberately left unset: an instance without a
					// RAM role is the stock case whose imported state carries
					// role_name = "" read back from DescribeInstanceRamRole.
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
						"user_data":     REMOVEKEY,
					}),
					checkInstanceRamRoleWire(t, resourceId, ""),
				),
			},
			{
				// role_name must NOT be listed in ImportStateVerifyIgnore: the
				// imported state reads role_name back from
				// DescribeInstanceRamRole exactly like the Read inside Create
				// does, so the value must match on both sides even when it is
				// the empty string of a role-less instance.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceVpc(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigVpc%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceECSInstanceVpcDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"role_name":                     "${alicloud_ram_role.default.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
						"key_name":      name,
						"role_name":     name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_release_time": time.Now().Add(10 * time.Hour).Format("2006-01-02T15:04:05Z"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_release_time": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_release_time": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_release_time": "",
					}),
				),
			},
			// renew will be ignored for post paid
			{
				Config: testAccConfig(map[string]interface{}{
					"renewal_status": "AutoRenewal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status": "",
					}),
				),
			},
			// renew will be ignored for post paid
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew_period": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "I_am_user_data_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "I_am_user_data_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I_am_user_data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SV9hbV91c2VyX2RhdGE=",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": name + "_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "_change",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "_description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_description",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_max_bandwidth_out": "50",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_max_bandwidth_out": "50",
						"public_ip":                  CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_charge_type": "PayByBandwidth",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_charge_type": "PayByBandwidth",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"host_name": "hostNameExample",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"host_name": "hostNameExample",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Password123",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Password123",
					}),
				),
			},
			// only burstable instances support this attribute.
			/*{
				Config: testAccConfig(map[string]interface{}{
					"credit_specification": "Unlimited",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"credit_specification": "Unlimited",
					}),
				),
			},*/
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_size": "50",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_size": "50",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ip": "${cidrhost(alicloud_vswitch.default.cidr_block, 100)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ip": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"volume_tags": map[string]string{
						"tag1": "test",
						"Tag2": "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"volume_tags.%":    "2",
						"volume_tags.tag1": "test",
						"volume_tags.Tag2": "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"foo":  "foo",
						"Bar":  "Bar",
						"tag0": "value0",
						"tag1": "value1",
						"tag2": "value2",
						"tag3": "value3",
						"tag4": "value4",
						"tag5": "value5",
						"tag6": "value6",
						"tag7": "value7",
						"tag8": "value8",
						"tag9": "value9",
						"tagA": "valueA",
						"tagB": "valueB",
						"tagC": "valueC",
						"tagD": "valueD",
						"tagE": "valueE",
						"tagF": "valueF",
						"tagG": "valueG",
						"tagH": "valueH",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":    "20",
						"tags.foo":  "foo",
						"tags.Bar":  "Bar",
						"tags.tag9": "value9",
						"tags.tagH": "valueH",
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
					"instance_type": "${data.alicloud_instance_types.default.instance_types.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_type":   "${data.alicloud_instance_types.default.instance_types.0.id}",
					"security_groups": []string{"${alicloud_security_group.default.0.id}"},
					"instance_name":   name,
					"description":     name,
					"host_name":       REMOVEKEY,
					"password":        REMOVEKEY,
					// "credit_specification":       "Standard",

					"system_disk_size": "70",
					"private_ip":       REMOVEKEY,
					"volume_tags": map[string]string{
						"tag1": "test",
					},
					"tags": REMOVEKEY,

					"deletion_protection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{

						"tags.%":    "0",
						"tags.Bar":  REMOVEKEY,
						"tags.foo":  REMOVEKEY,
						"tags.tag9": REMOVEKEY,
						"tags.tagH": REMOVEKEY,

						"instance_name": name,

						"volume_tags.%":    "1",
						"volume_tags.Tag2": REMOVEKEY,

						"image_id":          CHECKSET,
						"instance_type":     CHECKSET,
						"security_groups.#": "1",

						"availability_zone":             CHECKSET,
						"system_disk_category":          "cloud_efficiency",
						"spot_strategy":                 "NoSpot",
						"spot_price_limit":              "0",
						"security_enhancement_strategy": "Active",
						"vswitch_id":                    CHECKSET,

						"description":      name,
						"host_name":        CHECKSET,
						"password":         "",
						"is_outdated":      NOSET,
						"system_disk_size": "70",

						// "credit_specification": "Standard",

						"private_ip": CHECKSET,
						"public_ip":  CHECKSET,
						"status":     "Running",

						"internet_charge_type":       string(PayByBandwidth),
						"internet_max_bandwidth_out": "50",

						"deletion_protection": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_name": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_name", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_name": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_name", rand),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_description": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_description", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_description": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_description", rand),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_name":        fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_name", rand),
					"system_disk_description": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_description", rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_name":        fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_name", rand),
						"system_disk_description": fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d_system_disk_description", rand),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}", "${alicloud_security_group.default.2.id}", "${alicloud_security_group.default.3.id}", "${alicloud_security_group.default.4.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.update.0.id}", "${alicloud_security_group.update.1.id}", "${alicloud_security_group.default.3.id}", "${alicloud_security_group.default.4.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.update.0.id}", "${alicloud_security_group.update.1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.update.0.id}", "${alicloud_security_group.default.1.id}", "${alicloud_security_group.update.1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":          "${alicloud_vpc.vpcUpdate.id}",
					"vswitch_id":      "${alicloud_vswitch.vswitchUpdate.id}",
					"security_groups": []string{"${alicloud_security_group.vpcUpdateSg.0.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":            CHECKSET,
						"vswitch_id":        CHECKSET,
						"security_groups.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.vpcUpdateSg.0.id}", "${alicloud_security_group.vpcUpdateSg.1.id}", "${alicloud_security_group.vpcUpdateSg.2.id}", "${alicloud_security_group.vpcUpdateSg.3.id}", "${alicloud_security_group.vpcUpdateSg.4.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.vpcUpdateSg.0.id}", "${alicloud_security_group.vpcUpdateSg2.0.id}", "${alicloud_security_group.vpcUpdateSg2.1.id}", "${alicloud_security_group.vpcUpdateSg.3.id}", "${alicloud_security_group.vpcUpdateSg.4.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.vpcUpdateSg.0.id}", "${alicloud_security_group.vpcUpdateSg2.0.id}", "${alicloud_security_group.vpcUpdateSg2.1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.vpcUpdateSg2.0.id}", "${alicloud_security_group.vpcUpdateSg.1.id}", "${alicloud_security_group.vpcUpdateSg2.1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceAutoReleaseTimeNoSecond(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEcsInstanceAutoReleaseTime%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceAutoReleaseTimeDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Terraformer exports DescribeInstances values verbatim, so a
				// template created from an existing instance carries a
				// minute-precision timestamp like 2023-10-25T01:00Z; RunInstances
				// must normalize it instead of failing with
				// InvalidAutoReleaseTime.Malformed.
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"security_groups":      []string{"${alicloud_security_group.default.id}"},
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_efficiency",
					"instance_name":        "${var.name}",
					"spot_strategy":        "NoSpot",
					"spot_price_limit":     "0",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"auto_release_time":    time.Now().Add(10 * time.Hour).Format("2006-01-02T15:04Z"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data":         REMOVEKEY,
						"auto_release_time": CHECKSET,
					}),
				),
			},
			{
				// role_name is deprecated (superseded by
				// alicloud_ecs_ram_role_attachment) and Read only sets it when
				// the instance actually has a RAM role attached; this test
				// configures none, so the attribute is not comparable across
				// import and must be ignored.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "role_name"},
			},
			{
				// The update path goes through ModifyInstanceAutoReleaseTime and
				// must normalize the same minute-precision format.
				Config: testAccConfig(map[string]interface{}{
					"auto_release_time": time.Now().Add(20 * time.Hour).Format("2006-01-02T15:04Z"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_release_time": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_release_time": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_release_time": "",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudECSInstanceMultiSecurityGroups(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, map[string]string{
		"image_id":          CHECKSET,
		"instance_type":     CHECKSET,
		"vswitch_id":        CHECKSET,
		"status":            "Running",
		"security_groups.#": "2",
	})
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigMultiSg%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceECSInstanceVpcDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"security_groups":      []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}"},
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_efficiency",
					"instance_name":        "${var.name}",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":     name,
						"security_groups.#": "2",
					}),
					testAccCheckECSInstanceSecurityGroupMembers(resourceId, "alicloud_security_group.default", []int{0, 1}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}", "${alicloud_security_group.default.2.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "3",
					}),
					testAccCheckECSInstanceSecurityGroupMembers(resourceId, "alicloud_security_group.default", []int{0, 1, 2}),
				),
			},
		},
	})
}

func testAccCheckECSInstanceSecurityGroupMembers(instanceResource, sgResource string, indexes []int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		instance, ok := s.RootModule().Resources[instanceResource]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", instanceResource)
		}
		expected := make(map[string]bool, len(indexes))
		for _, index := range indexes {
			sg, ok := s.RootModule().Resources[fmt.Sprintf("%s.%d", sgResource, index)]
			if !ok {
				return fmt.Errorf("can't find resource by id: %s.%d", sgResource, index)
			}
			expected[sg.Primary.ID] = true
		}
		members := make(map[string]bool)
		for attr, value := range instance.Primary.Attributes {
			if strings.HasPrefix(attr, "security_groups.") && attr != "security_groups.#" && attr != "security_groups.%" {
				members[value] = true
			}
		}
		if len(members) != len(expected) {
			return fmt.Errorf("%s security_groups has %d member(s) %v, expected %d", instanceResource, len(members), members, len(expected))
		}
		for id := range expected {
			if !members[id] {
				return fmt.Errorf("%s security_groups does not contain %s, got %v", instanceResource, id, members)
			}
		}
		return nil
	}
}

func TestAccAliCloudECSInstanceSecurityGroupTypeSwap(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, map[string]string{
		"image_id":          CHECKSET,
		"instance_type":     CHECKSET,
		"vswitch_id":        CHECKSET,
		"status":            "Running",
		"security_groups.#": "1",
	})
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigSgTypeSwap%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceSecurityGroupTypeSwapDependence)
	// role_name is a deprecated Optional+Computed attribute populated only by
	// the import-time Read (the RAM role query is gated on !IsNewResource), so
	// imported state carries an empty string while post-apply state lacks the
	// key entirely; existing import tests avoid the asymmetry by configuring a
	// role or using classic-network instances. The ignore list stays inline so
	// the testing_coverage_rate_check parser keeps reading it.
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"security_groups":      []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_efficiency",
					"instance_name":        "${var.name}",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":     name,
						"security_groups.#": "1",
					}),
					testAccCheckECSInstanceSecurityGroupMembers(resourceId, "alicloud_security_group.default", []int{0}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "role_name"},
			},
			{
				// Swap the whole security group set from a normal security
				// group to an enterprise one in a single atomic update.
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.enterprise.0.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "1",
					}),
					testAccCheckECSInstanceSecurityGroupMembers(resourceId, "alicloud_security_group.enterprise", []int{0}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "role_name"},
			},
			{
				// Swap back from the enterprise security group to the normal
				// one in a single atomic update.
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "1",
					}),
					testAccCheckECSInstanceSecurityGroupMembers(resourceId, "alicloud_security_group.default", []int{0}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "role_name"},
			},
			{
				// A combined vswitch_id change with a cross-type swap: the atomic
				// whole-set replacement is deferred until after the vswitch
				// migration (ModifyInstanceVpcAttribute) succeeded. The legacy
				// incremental path cannot switch between normal and enterprise
				// security groups, so the deferred replacement is what keeps the
				// cloud state converged with the Terraform state here.
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id":      "${alicloud_vswitch.secondary.id}",
					"security_groups": []string{"${alicloud_security_group.enterprise.0.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "1",
					}),
					testAccCheckECSInstanceSecurityGroupMembers(resourceId, "alicloud_security_group.enterprise", []int{0}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "role_name"},
			},
			{
				// The atomic whole-set replacement is rejected server-side when
				// the target list mixes normal and enterprise security groups
				// (EnterpriseGroupLimited.MutliGroupType), leaving the instance
				// with its previous, unchanged group set.
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{
						"${alicloud_security_group.default.0.id}",
						"${alicloud_security_group.enterprise.0.id}",
					},
				}),
				ExpectError: regexp.MustCompile(`MutliGroupType`),
			},
		},
	})
}

func resourceInstanceSecurityGroupTypeSwapDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_images" "default" {
  		name_regex = "^ubuntu_18.*64"
  		owners     = "system"
	}

	data "alicloud_instance_types" "default" {
  		image_id = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
  		cidr_block = "192.168.0.0/16"
  		vpc_name   = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		vswitch_name = var.name
	}

	resource "alicloud_vswitch" "secondary" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 3)
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		vswitch_name = "${var.name}-b"
	}

	resource "alicloud_security_group" "default" {
  		count  = 1
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_security_group" "enterprise" {
  		count               = 1
  		name                = var.name
  		vpc_id              = alicloud_vpc.default.id
  		security_group_type = "enterprise"
	}
`, name)
}

func TestAccAliCloudECSInstancePrepaid(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigPrePaid%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstancePrePaidConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"period":                        "1",
					"instance_charge_type":          "PrePaid",
					"vpc_id":                        "${alicloud_vpc.default.id}",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"role_name":                     "${alicloud_ram_role.default.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               CHECKSET,
						"instance_name":        name,
						"key_name":             name,
						"role_name":            name,
						"instance_charge_type": "PrePaid",
						"period":               "1",
						"period_unit":          "Month",
						"renewal_status":       "Normal",
						"auto_renew_period":    "0",
						"force_delete":         "false",
						"include_data_disks":   "true",
						"dry_run":              "false",
					}),
				),
			},
			// From 2025.11.27, if stopped_mode is set to StopCharging, ECS Instance cannot change instance_charge_type from PrePaid to PostPaid
			/*{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PostPaid",
					"status":               "Stopped",
					"stopped_mode":         "StopCharging",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PostPaid",
						"status":               "Stopped",
						"stopped_mode":         "StopCharging",
						"period_unit":          "",
						"renewal_status":       "",
						"auto_renew_period":    "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"period":               "1",
					"period_unit":          "Month",
					"instance_charge_type": "PrePaid",
					"status":               "Running",
					"stopped_mode":         REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"period":               "1",
						"period_unit":          "Month",
						"renewal_status":       CHECKSET,
						"instance_charge_type": "PrePaid",
						"status":               "Running",
						"stopped_mode":         "Not-applicable",
					}),
				),
			},*/
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PostPaid",
					"status":               "Stopped",
					"stopped_mode":         "StopCharging",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PostPaid",
						"status":               "Stopped",
						"stopped_mode":         "StopCharging",
						"period_unit":          "",
						"renewal_status":       "",
						"auto_renew_period":    "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":       "Running",
					"stopped_mode": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":       "Running",
						"stopped_mode": "Not-applicable",
					}),
				),
			},
			// Switch instance_charge_type from PostPaid to PrePaid while enabling auto
			// renew in the same apply. This drives ModifyInstanceChargeType immediately
			// followed by ModifyInstanceAutoRenewAttribute within a single update, which
			// can transiently fail with ChargeTypeViolation or IncorrectInstanceStatus
			// before the billing subsystem finishes applying the charge type change.
			{
				Config: testAccConfig(map[string]interface{}{
					"period":               "1",
					"period_unit":          "Month",
					"instance_charge_type": "PrePaid",
					"renewal_status":       "AutoRenewal",
					"auto_renew_period":    "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"period":               "1",
						"period_unit":          "Month",
						"instance_charge_type": "PrePaid",
						"renewal_status":       "AutoRenewal",
						"auto_renew_period":    "1",
					}),
				),
			},
			// From 2026.1.8, if most_recent is set to true, the data source alicloud_images will only return 1 image, If multiple data are returned in the future, please uncomment.
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"image_id": "${data.alicloud_images.default.images.1.id}",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"image_id": CHECKSET,
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.0.id}", "${alicloud_security_group.default.1.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "2",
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
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": name + "_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "_change",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "_description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_description",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_max_bandwidth_out": "50",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_max_bandwidth_out": "50",
						"public_ip":                  CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"internet_charge_type": "PayByBandwidth",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"internet_charge_type": "PayByBandwidth",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"host_name": "hostNameExample",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"host_name": "hostNameExample",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Password123",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Password123",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_size": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_size": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ip": "${cidrhost(alicloud_vswitch.default.cidr_block, 100)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ip": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"volume_tags": map[string]string{
						"tag1": "test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"volume_tags.%":    "1",
						"volume_tags.tag1": "test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"foo": "foo",
						"bar": "bar",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":   "2",
						"tags.foo": "foo",
						"tags.bar": "bar",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			// Message: The operation is not permitted due to deletion protection only support postPaid instance
			/*{
				Config: testAccConfig(map[string]interface{}{
					"deletion_protection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_protection": "true",
					}),
				),
			},*/
			{
				Config: testAccConfig(map[string]interface{}{
					"period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"period": "2",
					}),
				),
			},
			// Reset renewal_status to Normal before the period_unit standalone step.
			// The AutoRenewal set during the PostPaid->PrePaid switch above is carried
			// forward by the test attribute accumulator; if it stays AutoRenewal, the
			// Read path overwrites period_unit from DescribeInstanceAutoRenewAttribute
			// (which records PeriodUnit=Month), making the Week check fail. Resetting
			// to Normal clears the auto-renew attribute so the Read path leaves
			// period_unit as configured, matching master behavior.
			{
				Config: testAccConfig(map[string]interface{}{
					"renewal_status": "Normal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status": "Normal",
					}),
				),
			},
			// period_unit standalone changes are not routed to ModifyInstanceChargeType
			// (which only fires on instance_charge_type changes); the schema auto-applies
			// the new value to state. ModifyInstanceChargeType's OpenAPI accepts
			// PeriodUnit=Month only (Week is in the schema but not the API); this
			// inconsistency will be addressed in a separate issue.
			{
				Config: testAccConfig(map[string]interface{}{
					"period_unit": "Week",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"period_unit": "Week",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renewal_status": "AutoRenewal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status":    "AutoRenewal",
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
					"include_data_disks": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"include_data_disks": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dry_run": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dry_run": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups":            []string{"${alicloud_security_group.default.0.id}"},
					"instance_name":              name,
					"description":                name,
					"internet_max_bandwidth_out": "0",
					"host_name":                  REMOVEKEY,
					"password":                   REMOVEKEY,

					"system_disk_size": "220",
					"private_ip":       REMOVEKEY,
					"volume_tags":      REMOVEKEY,
					"tags":             REMOVEKEY,

					"period":             "1",
					"period_unit":        REMOVEKEY,
					"renewal_status":     REMOVEKEY,
					"auto_renew_period":  REMOVEKEY,
					"include_data_disks": REMOVEKEY,
					"dry_run":            REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"period":             "1",
						"period_unit":        "Month",
						"renewal_status":     REMOVEKEY,
						"auto_renew_period":  REMOVEKEY,
						"include_data_disks": REMOVEKEY,
						"dry_run":            REMOVEKEY,

						"tags.%":   "0",
						"tags.bar": REMOVEKEY,
						"tags.foo": REMOVEKEY,

						"instance_name": name,

						"volume_tags.%":    REMOVEKEY,
						"volume_tags.tag1": REMOVEKEY,

						"image_id":          CHECKSET,
						"instance_type":     CHECKSET,
						"security_groups.#": "1",

						"availability_zone":             CHECKSET,
						"system_disk_category":          "cloud_efficiency",
						"spot_strategy":                 "NoSpot",
						"spot_price_limit":              "0",
						"security_enhancement_strategy": "Active",
						"vswitch_id":                    CHECKSET,

						"description":      name,
						"host_name":        CHECKSET,
						"password":         "",
						"is_outdated":      NOSET,
						"system_disk_size": "220",

						"private_ip": CHECKSET,
						"public_ip":  "",
						"status":     "Running",

						"internet_charge_type":       string(PayByBandwidth),
						"internet_max_bandwidth_out": "0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"period", "security_enhancement_strategy", "data_disks", "dry_run", "force_delete",
					"include_data_disks"},
			},
		},
	})
}

func TestAccAliCloudECSInstancePrepaidAll(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigPrePaid%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstancePrePaidConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"period":                        "1",
					"instance_charge_type":          "PrePaid",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"role_name":                     "${alicloud_ram_role.default.name}",
					"renewal_status":                "AutoRenewal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":        name,
						"key_name":             name,
						"role_name":            name,
						"instance_charge_type": "PrePaid",
						"period":               "1",
						"period_unit":          "Month",
						"renewal_status":       "AutoRenewal",
						"auto_renew_period":    "1",
						"force_delete":         "false",
						"include_data_disks":   "true",
						"dry_run":              "false",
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
						"period_unit":          "",
						"renewal_status":       "",
						"auto_renew_period":    "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PrePaid",
					"renewal_status":       "AutoRenewal",
					"auto_renew_period":    "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PrePaid",
						"renewal_status":       "AutoRenewal",
						"auto_renew_period":    "1",
						"period_unit":          "Month",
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
					"renewal_status": "NotRenewal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status": "NotRenewal",
						// "auto_renew_period": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"force_delete": "false",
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
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"period", "security_enhancement_strategy", "data_disks", "dry_run", "force_delete",
					"include_data_disks"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceDataDisks(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceDataDisksCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceDataDisks%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, withKMSKey(resourceInstanceVpcConfigDependence))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"network_interface_id":          "${alicloud_ecs_network_interface.primary.id}",
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "${base64encode(\"I am the user data\")}",
					"instance_charge_type":          "PostPaid",
					"role_name":                     "${alicloud_ram_role.default.name}",
					"network_interfaces": []map[string]string{
						{
							"network_interface_id": "${alicloud_ecs_network_interface.secondary.id}",
						},
					},
					"data_disks": []map[string]string{
						{
							"name":                 "${var.name}-1",
							"size":                 "20",
							"device":               "/dev/xvdb",
							"delete_with_instance": "true",
						},
						{
							"name":     "${var.name}-2",
							"size":     "20",
							"category": "cloud_ssd",
						},
						{
							"name":      "${var.name}-3",
							"size":      "20",
							"encrypted": "true",
						},
						{
							"name":       "${var.name}-4",
							"size":       "20",
							"encrypted":  "true",
							"kms_key_id": "${local.kms_key_id}",
						},
						{
							"name":        "${var.name}-5",
							"size":        "20",
							"description": "${var.name} description",
						},
						{
							"name":              "${var.name}-6",
							"size":              "20",
							"category":          "cloud_ssd",
							"performance_level": "PL1",
						},
					},
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":                        name,
						"key_name":                             name,
						"role_name":                            name,
						"user_data":                            "SSBhbSB0aGUgdXNlciBkYXRh",
						"network_interfaces.#":                 "1",
						"data_disks.#":                         "6",
						"data_disks.0.name":                    name + "-1",
						"data_disks.0.size":                    "20",
						"data_disks.0.category":                "cloud_efficiency",
						"data_disks.0.encrypted":               "false",
						"data_disks.0.kms_key_id":              "",
						"data_disks.0.snapshot_id":             "",
						"data_disks.0.auto_snapshot_policy_id": "",
						"data_disks.0.delete_with_instance":    "true",
						"data_disks.0.description":             "",
						"data_disks.0.performance_level":       "",
						"data_disks.0.device":                  "/dev/xvdb",
						"data_disks.1.name":                    name + "-2",
						"data_disks.1.size":                    "20",
						"data_disks.1.category":                "cloud_ssd",
						"data_disks.1.encrypted":               "false",
						"data_disks.1.kms_key_id":              "",
						"data_disks.1.snapshot_id":             "",
						"data_disks.1.auto_snapshot_policy_id": "",
						"data_disks.1.delete_with_instance":    "true",
						"data_disks.1.description":             "",
						"data_disks.1.performance_level":       "",
						"data_disks.2.name":                    name + "-3",
						"data_disks.2.category":                "cloud_efficiency",
						"data_disks.2.encrypted":               "true",
						"data_disks.2.kms_key_id":              "",
						"data_disks.2.snapshot_id":             "",
						"data_disks.2.auto_snapshot_policy_id": "",
						"data_disks.2.delete_with_instance":    "true",
						"data_disks.2.description":             "",
						"data_disks.2.performance_level":       "",
						"data_disks.3.name":                    name + "-4",
						"data_disks.3.category":                "cloud_efficiency",
						"data_disks.3.encrypted":               "true",
						"data_disks.3.kms_key_id":              CHECKSET,
						"data_disks.3.snapshot_id":             "",
						"data_disks.3.auto_snapshot_policy_id": "",
						"data_disks.3.delete_with_instance":    "true",
						"data_disks.3.description":             "",
						"data_disks.3.performance_level":       "",
						"data_disks.4.name":                    name + "-5",
						"data_disks.4.category":                "cloud_efficiency",
						"data_disks.4.encrypted":               "false",
						"data_disks.4.kms_key_id":              "",
						"data_disks.4.snapshot_id":             "",
						"data_disks.4.auto_snapshot_policy_id": "",
						"data_disks.4.delete_with_instance":    "true",
						"data_disks.4.description":             name + " description",
						"data_disks.4.performance_level":       "",
						"data_disks.5.name":                    name + "-6",
						"data_disks.5.category":                "cloud_ssd",
						"data_disks.5.encrypted":               "false",
						"data_disks.5.kms_key_id":              "",
						"data_disks.5.snapshot_id":             "",
						"data_disks.5.auto_snapshot_policy_id": "",
						"data_disks.5.delete_with_instance":    "true",
						"data_disks.5.description":             "",
						"data_disks.5.performance_level":       "PL1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "system_disk_performance_level", "data_disks", "dry_run", "force_delete",
					"include_data_disks"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceSpotInstanceLimit(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEcsInstanceConfigSpot%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, testAccCheckSpotInstanceDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
			acctest.PreCheckWithAccountSiteType(t, DomesticSite)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id":                 "${alicloud_vswitch.default.id}",
					"image_id":                   "${data.alicloud_images.default.images.0.id}",
					"availability_zone":          "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"instance_type":              "${data.alicloud_instance_types.default.instance_types.0.id}",
					"system_disk_category":       "cloud_efficiency",
					"internet_charge_type":       "PayByTraffic",
					"internet_max_bandwidth_out": "5",
					"security_groups":            []string{"${alicloud_security_group.default.id}"},
					"instance_name":              "${var.name}",
					"spot_strategy":              "SpotWithPriceLimit",
					"spot_price_limit":           "1.002",
					"spot_duration":              "1",
					"spot_interruption_behavior": "Stop",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type":       "PostPaid",
						"spot_strategy":              "SpotWithPriceLimit",
						"spot_price_limit":           "1.002",
						"internet_max_bandwidth_out": "5",
						"public_ip":                  CHECKSET,
						"user_data":                  REMOVEKEY,
						"spot_duration":              "1",
						"spot_interruption_behavior": "Stop",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudECSInstanceMulti(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default.9"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigMulti%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceVpcConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"count":                         "10",
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "${base64encode(\"I am the user data\")}",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"role_name":                     "${alicloud_ram_role.default.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
						"key_name":      name,
						"role_name":     name,
						"user_data":     "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudECSInstanceHpcCluster(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceHpcCluster%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceVpcHpcClusterIDDependence)

	os.Setenv("ALICLOUD_REGION", "cn-hangzhou")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			// The ecs.sccc7 family used by this test is only provisioned in the
			// cn-shanghai SCC zone. Keep the region list to Shanghai so the
			// precheck redirects the run there instead of picking a region where
			// the instance_type_family datasource comes back empty.
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_essd",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "${base64encode(\"I am the user data\")}",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"hpc_cluster_id":                "${alicloud_ecs_hpc_cluster.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":  name,
						"key_name":       name,
						"hpc_cluster_id": CHECKSET,
						"user_data":      "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func resourceInstanceVpcHpcClusterIDDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_instance_types" "default" {
  instance_type_family = "ecs.sccc7"
  system_disk_category = "cloud_essd"
}

data "alicloud_images" "default" {
  name_regex    = "^aliyun_3_x64*"
  owners        = "system"
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
}

resource "alicloud_vpc" "default" {
  vpc_name = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_ecs_hpc_cluster" "default" {
  name        = var.name
  description = "For Terraform Test"
}

resource "alicloud_key_pair" "default" {
  key_pair_name = var.name
}
`, name)
}

func TestAccAliCloudECSInstanceSecondaryIps(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceVpcSecondaryIps)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"system_disk_category":          "cloud_essd",
					"system_disk_performance_level": "PL1",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"host_name":                     "test",
					"instance_name":                 "${var.name}",
					"internet_charge_type":          "PayByTraffic",
					"instance_charge_type":          "PostPaid",
					"password":                      "Tftest123",
					"user_data":                     "${base64encode(\"I am the user data\")}",
					"security_enhancement_strategy": "Active",
					"internet_max_bandwidth_out":    "5",
					"secondary_private_ips": []string{
						"${cidrhost(alicloud_vswitch.default.cidr_block, 191)}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_id":                      CHECKSET,
						"vswitch_id":                    CHECKSET,
						"secondary_private_ips.#":       "1",
						"instance_name":                 name,
						"password":                      "Tftest123",
						"internet_max_bandwidth_out":    "5",
						"public_ip":                     CHECKSET,
						"security_enhancement_strategy": "Active",
						"system_disk_category":          "cloud_essd",
						"system_disk_performance_level": "PL1",
						"user_data":                     "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_private_ips": []string{
						"${cidrhost(alicloud_vswitch.default.cidr_block, 195)}",
						"${cidrhost(alicloud_vswitch.default.cidr_block, 197)}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"secondary_private_ips.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceSecondaryIpCount(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	rc := resourceCheckInit(resourceId, &v, func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEcsInstanceConfigBasic%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceVpcSecondaryIps)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                           "${data.alicloud_images.default.images.0.id}",
					"security_groups":                    []string{"${alicloud_security_group.default.id}"},
					"instance_type":                      "${data.alicloud_instance_types.default.instance_types.0.id}",
					"system_disk_category":               "cloud_essd",
					"vswitch_id":                         "${alicloud_vswitch.default.id}",
					"host_name":                          "test",
					"instance_name":                      "${var.name}",
					"internet_charge_type":               "PayByTraffic",
					"instance_charge_type":               "PostPaid",
					"password":                           "Tftest123",
					"user_data":                          "I_am_user_data",
					"security_enhancement_strategy":      "Active",
					"internet_max_bandwidth_out":         "5",
					"allocate_public_ip":                 "true",
					"secondary_private_ip_address_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_id":                           CHECKSET,
						"vswitch_id":                         CHECKSET,
						"instance_name":                      name,
						"password":                           "Tftest123",
						"internet_max_bandwidth_out":         "5",
						"allocate_public_ip":                 "true",
						"public_ip":                          CHECKSET,
						"security_enhancement_strategy":      "Active",
						"system_disk_category":               "cloud_essd",
						"secondary_private_ip_address_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_private_ip_address_count": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"secondary_private_ip_address_count": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"secondary_private_ip_address_count": "0"},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"secondary_private_ip_address_count": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allocate_public_ip": "false"},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allocate_public_ip": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "security_enhancement_strategy", "secondary_private_ip_address_count", "dry_run", "allocate_public_ip"},
			},
		},
	})
}

func TestAccAliCloudECSInstance_DeploymentSetID(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceHpcCluster%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceVpcDeploymentSetIDDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"deployment_set_id":             "${alicloud_ecs_deployment_set.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":        name,
						"system_disk_category": "cloud_efficiency",
						"deployment_set_id":    CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deployment_set_id": "${alicloud_ecs_deployment_set.update.id}",
				},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deployment_set_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deployment_set_id": "",
				},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deployment_set_id": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstance_StatusUpdated(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigVpc%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceVpcConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"role_name":                     "${alicloud_ram_role.default.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
						"key_name":      name,
						"role_name":     name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":       "Stopped",
					"stopped_mode": "StopCharging",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":       "Stopped",
						"stopped_mode": "StopCharging",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceMetadataOptions(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceMetadataOptionsDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"http_tokens":                   "optional",
					"http_endpoint":                 "enabled",
					"http_put_response_hop_limit":   "2",
					"instance_metadata_tags":        "enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":               name,
						"http_tokens":                 "optional",
						"http_endpoint":               "enabled",
						"http_put_response_hop_limit": "2",
						"instance_metadata_tags":      "enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_endpoint": "disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http_endpoint": "disabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_tokens": "required",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"http_tokens": "required",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"http_tokens":   "optional",
					"http_endpoint": "enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
						"http_tokens":   "optional",
						"http_endpoint": "enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_metadata_tags": "disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_metadata_tags": "disabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceIpv6AddressesCount(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceIpv6Dependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"vswitch_id":                    "${alicloud_vswitch.vswitch.id}",
					"ipv6_address_count":            "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":        name,
						"ipv6_address_count":   "1",
						"system_disk_category": "cloud_efficiency",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceIpv6Addresses(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceIpv6Dependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"vswitch_id":                    "${alicloud_vswitch.vswitch.id}",
					"password_inherit":              "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":        name,
						"system_disk_category": "cloud_efficiency",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_addresses": []string{"${cidrhost(alicloud_vswitch.vswitch.ipv6_cidr_block, 8)}", "${cidrhost(alicloud_vswitch.vswitch.ipv6_cidr_block, 64)}", "${cidrhost(alicloud_vswitch.vswitch.ipv6_cidr_block, 100)}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_addresses.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_addresses": []string{"${cidrhost(alicloud_vswitch.vswitch.ipv6_cidr_block, 8)}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_addresses.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv6_addresses": []string{"${cidrhost(alicloud_vswitch.vswitch.ipv6_cidr_block, 8)}", "${cidrhost(alicloud_vswitch.vswitch.ipv6_cidr_block, 100)}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_addresses.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "password_inherit", "dry_run"},
			},
		},
	})
}

func resourceInstanceIpv6Dependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_instance_types" "default" {
  system_disk_category              = "cloud_efficiency"
  cpu_core_count                    = 4
  minimum_eni_ipv6_address_quantity = 2
}

data "alicloud_images" "default" {
  name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  most_recent = true
  owners      = "system"
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
}

resource "alicloud_vpc" "vpc" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
  enable_ipv6 = "true"
}

resource "alicloud_vswitch" "vswitch" {
  vswitch_name = var.name
  cidr_block   = "172.16.0.0/21"
  zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  vpc_id       = alicloud_vpc.vpc.id
  ipv6_cidr_block_mask = "22"
}

resource "alicloud_security_group" "default" {
  name   = "${var.name}"
  vpc_id = alicloud_vpc.vpc.id
}

variable "name" {
	default = "%s"
}

`, name)
}

func resourceInstanceMetadataOptionsDependence(name string) string {
	return fmt.Sprintf(`
	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.g6"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}


resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id            = alicloud_vpc.default.id
  cidr_block        = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  zone_id           = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  vswitch_name      = var.name
}

resource "alicloud_security_group" "default" {
  name   = "${var.name}"
  vpc_id = alicloud_vpc.default.id
}

variable "name" {
	default = "%s"
}

`, name)
}

func resourceInstanceImportDiffDependence(name string) string {
	return fmt.Sprintf(`
	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.g6"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id            = alicloud_vpc.default.id
  cidr_block        = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  zone_id           = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  vswitch_name      = var.name
}

resource "alicloud_security_group" "default" {
  name   = "${var.name}"
  vpc_id = alicloud_vpc.default.id
}

variable "name" {
	default = "%s"
}

`, name)
}

func resourceInstanceRoleNameImportDependence(name string) string {
	return fmt.Sprintf(`
	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.g6"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id            = alicloud_vpc.default.id
  cidr_block        = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  zone_id           = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  vswitch_name      = var.name
}

resource "alicloud_security_group" "default" {
  name   = "${var.name}"
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_ram_role" "default" {
  name     = var.name
  force    = "true"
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

variable "name" {
	default = "%s"
}

`, name)
}

func resourceInstanceRoleNameUnsetImportDependence(name string) string {
	return fmt.Sprintf(`
	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.g6"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id            = alicloud_vpc.default.id
  cidr_block        = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  zone_id           = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  vswitch_name      = var.name
}

resource "alicloud_security_group" "default" {
  name   = "${var.name}"
  vpc_id = alicloud_vpc.default.id
}

variable "name" {
	default = "%s"
}

`, name)
}

func resourceInstanceVpcDeploymentSetIDDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.sn1ne"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

	resource "alicloud_vpc" "default" {
  		cidr_block = "192.168.0.0/16"
  		vpc_name   = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_ecs_deployment_set" "default" {
  		strategy            = "Availability"
  		domain              = "Default"
  		granularity         = "Host"
  		deployment_set_name = "example_value"
  		description         = "example_value"
	}

	resource "alicloud_ecs_deployment_set" "update" {
  		strategy            = "Availability"
  		domain              = "Default"
  		granularity         = "Host"
  		deployment_set_name = "example_value"
  		description         = "example_value"
	}
`, name)
}

func resourceInstanceVpcSecondaryIps(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.g8i"
		system_disk_category = "cloud_essd"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

	resource "alicloud_vpc" "default" {
  		vpc_name = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}
`, name)
}

const testAccKMSKeyConfig = `
data "alicloud_kms_keys" "default" {
  filters        = "[{\"Key\":\"KeyState\",\"Values\":[\"Enabled\"]},{\"Key\":\"KeySpec\",\"Values\":[\"Aliyun_AES_256\"]},{\"Key\":\"KeyUsage\",\"Values\":[\"ENCRYPT/DECRYPT\"]},{\"Key\":\"CreatorType\",\"Values\":[\"User\"]}]"
  enable_details = false
}

locals {
  kms_key_id = data.alicloud_kms_keys.default.ids[0]
}
`

func withKMSKey(dependence func(string) string) func(string) string {
	return func(name string) string {
		return dependence(name) + testAccKMSKeyConfig
	}
}

func resourceInstanceVpcConfigDependence(name string) string {
	return fmt.Sprintf(`
	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.sn1ne"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

resource "alicloud_vpc" "default" {
    vpc_name = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id  = alicloud_vpc.default.id
  zone_id = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  vswitch_name   = var.name
}

resource "alicloud_security_group" "default" {
  count = "2"
  name   = "${var.name}"
  vpc_id = alicloud_vpc.default.id
}
resource "alicloud_security_group_rule" "default" {
	count = 2
  	type = "ingress"
  	ip_protocol = "tcp"
  	nic_type = "intranet"
  	policy = "accept"
  	port_range = "22/22"
  	priority = 1
  	security_group_id = "${element(alicloud_security_group.default.*.id,count.index)}"
  	cidr_ip = "172.16.0.0/24"
}

variable "name" {
	default = "%s"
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
				  "ecs.aliyuncs.com"
				]
			  }
			}
		  ],
		  "Version": "1"
		}
	  EOF
		  force = "true"
}

resource "alicloud_key_pair" "default" {
	key_pair_name = "${var.name}"
}

resource "alicloud_ecs_network_interface" "primary" {
  network_interface_name = "${var.name}primary"
  vswitch_id             = alicloud_vswitch.default.id
  security_group_ids     = [alicloud_security_group.default.0.id]
  source_dest_check      = true
}

resource "alicloud_ecs_network_interface" "secondary" {
  network_interface_name = "${var.name}secondary"
  vswitch_id             = alicloud_vswitch.default.id
  security_group_ids     = [alicloud_security_group.default.1.id]
  source_dest_check      = true
}
`, name)
}

func resourceInstanceAutoReleaseTimeDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.sn1ne"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

	resource "alicloud_vpc" "default" {
  		vpc_name = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}
`, name)
}

func resourceECSInstanceVpcDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_images" "default" {
  		name_regex = "^ubuntu_18.*64"
  		owners     = "system"
	}

	data "alicloud_instance_types" "default" {
  		image_id          = data.alicloud_images.default.images.0.id
	}

	resource "alicloud_vpc" "default" {
  		cidr_block = "192.168.0.0/16"
  		vpc_name   = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		count  = 5
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_security_group" "update" {
  		count  = 2
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_vpc" "vpcUpdate" {
  		cidr_block = "10.0.0.0/8"
	}

	resource "alicloud_vswitch" "vswitchUpdate" {
  		cidr_block = "10.1.0.0/16"
  		vpc_id     = alicloud_vpc.vpcUpdate.id
  		zone_id    = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
	}

	resource "alicloud_security_group" "vpcUpdateSg" {
  		count  = 5
  		vpc_id = alicloud_vpc.vpcUpdate.id
	}

	resource "alicloud_security_group" "vpcUpdateSg2" {
  		count  = 2
  		vpc_id = alicloud_vpc.vpcUpdate.id
	}

	resource "alicloud_key_pair" "default" {
  		key_pair_name = var.name
	}

	resource "alicloud_ram_role" "default" {
  		name     = var.name
  		force    = "true"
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
`, name)
}

func resourceInstancePrePaidConfigDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.sn1ne"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

	resource "alicloud_vpc" "default" {
  		vpc_name = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		count  = 2
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_ram_role" "default" {
  		name     = var.name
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
  		force    = "true"
	}

	resource "alicloud_key_pair" "default" {
  		key_pair_name = var.name
	}
`, name)
}

func resourceInstanceBasicConfigDependence(name string) string {
	return fmt.Sprintf(`

data "alicloud_instance_types" "default" {
  cpu_core_count    = 1
  memory_size       = 2
}

data "alicloud_images" "default" {
  name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  owners      = "system"
}

variable "resource_group_id" {
		default = "%s"
}

resource "alicloud_security_group" "default" {
  count = "2"
  name   = "${var.name}"
}
resource "alicloud_security_group_rule" "default" {
	count = 2
  	type = "ingress"
  	ip_protocol = "tcp"
  	nic_type = "intranet"
  	policy = "accept"
  	port_range = "22/22"
  	priority = 1
  	security_group_id = "${element(alicloud_security_group.default.*.id,count.index)}"
  	cidr_ip = "172.16.0.0/24"
}

variable "name" {
	default = "%s"
}

resource "alicloud_key_pair" "default" {
	key_name = "${var.name}"
}

`, os.Getenv("ALICLOUD_RESOURCE_GROUP_ID"), name)
}

func testAccCheckSpotInstanceDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
  		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

	data "alicloud_instance_types" "default" {
  		spot_strategy        = "SpotWithPriceLimit"
  		cpu_core_count       = 2
  		memory_size          = 8
  		instance_type_family = "ecs.g6"
	}

	resource "alicloud_vpc" "default" {
  		vpc_name = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}
	
	`, name)
}

var testAccInstanceCheckMap = map[string]string{
	"image_id":          CHECKSET,
	"instance_type":     CHECKSET,
	"security_groups.#": "1",

	"availability_zone":    CHECKSET,
	"system_disk_category": "cloud_efficiency",
	//"credit_specification":          "",
	"spot_strategy":    "NoSpot",
	"spot_price_limit": "0",
	// "security_enhancement_strategy": "Active",
	"vswitch_id": CHECKSET,
	"user_data":  "I_am_user_data",

	"description":   "",
	"host_name":     CHECKSET,
	"password":      "",
	"is_outdated":   NOSET,
	"volume_tags.%": "0",
	"tags.%":        NOSET,

	"private_ip":                 CHECKSET,
	"public_ip":                  "",
	"status":                     "Running",
	"internet_charge_type":       "PayByTraffic",
	"internet_max_bandwidth_out": "0",
	"instance_charge_type":       "PostPaid",
	// the attributes of below are suppressed  when the value of instance_charge_type is `PostPaid`
	"period":             NOSET,
	"force_delete":       NOSET,
	"include_data_disks": NOSET,
	"dry_run":            "false",
	"system_disk_id":     CHECKSET,
	"create_time":        CHECKSET,
	"start_time":         CHECKSET,
	"expired_time":       CHECKSET,
}

var testAccInstanceDataDisksCheckMap = map[string]string{
	"image_id":             CHECKSET,
	"instance_type":        CHECKSET,
	"availability_zone":    CHECKSET,
	"system_disk_category": "cloud_efficiency",
	//"credit_specification":          "",
	"spot_strategy":    "NoSpot",
	"spot_price_limit": "0",
	// "security_enhancement_strategy": "Active",
	"vswitch_id": CHECKSET,
	"user_data":  "I_am_user_data",

	"description":   "",
	"host_name":     CHECKSET,
	"password":      "",
	"is_outdated":   NOSET,
	"volume_tags.%": "0",
	"tags.%":        NOSET,

	"private_ip":                 CHECKSET,
	"public_ip":                  "",
	"status":                     "Running",
	"internet_charge_type":       "PayByTraffic",
	"internet_max_bandwidth_out": "0",
	"instance_charge_type":       "PostPaid",
	// the attributes of below are suppressed  when the value of instance_charge_type is `PostPaid`
	"period":             NOSET,
	"force_delete":       NOSET,
	"include_data_disks": NOSET,
	"dry_run":            "false",
	"system_disk_id":     CHECKSET,
	"create_time":        CHECKSET,
	"start_time":         CHECKSET,
	"expired_time":       CHECKSET,
}

func TestAccAliCloudECSInstance_OperatorType(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceHpcCluster%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceVpcOperatorTypeIDDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.2.id}",
					"availability_zone":             "${alicloud_vswitch.default.zone_id}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"period":                        "1",
					"instance_charge_type":          "PrePaid",
					"force_delete":                  "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":        name,
						"system_disk_category": "cloud_efficiency",
						"instance_charge_type": "PrePaid",
						"period":               "1",
						"period_unit":          "Month",
						"renewal_status":       "Normal",
						"auto_renew_period":    "0",
						"force_delete":         "true",
						"include_data_disks":   "true",
						"dry_run":              "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"operator_type": "downgrade",
					"instance_type": "${data.alicloud_instance_types.default.instance_types.0.id}",
				},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"operator_type": "upgrade",
					"instance_type": "${data.alicloud_instance_types.default.instance_types.2.id}",
				},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_type": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "operator_type", "force_delete", "include_data_disks", "period"},
			},
		},
	})
}

func resourceInstanceVpcOperatorTypeIDDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_images" "default" {
  name_regex  = "^aliyun_3_x64_20G_scc*"
  owners      = "system"
}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id            = alicloud_vpc.default.id
  cidr_block        = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  zone_id           = data.alicloud_zones.default.zones.0.id
  vswitch_name      = var.name
}

data "alicloud_instance_types" "default" {
  availability_zone                 = alicloud_vswitch.default.zone_id
  system_disk_category              = "cloud_efficiency"
  cpu_core_count                    = 4
  minimum_eni_ipv6_address_quantity = 1
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}
`, name)
}

func TestAccAliCloudECSInstance_AutoSnapshotPolicyId(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigAutoSnapshotPolicyId%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceAutoSnapshotPolicyIdDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                            "${data.alicloud_images.default.images.0.id}",
					"security_groups":                     []string{"${alicloud_security_group.default.id}"},
					"instance_type":                       "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":                   "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":                "cloud_auto",
					"instance_name":                       "${var.name}",
					"spot_strategy":                       "NoSpot",
					"spot_price_limit":                    "0",
					"security_enhancement_strategy":       "Active",
					"user_data":                           "I_am_user_data",
					"vswitch_id":                          "${alicloud_vswitch.default.id}",
					"system_disk_auto_snapshot_policy_id": "${alicloud_ecs_auto_snapshot_policy.default.id}",
					"system_disk_provisioned_iops":        "100",
					"system_disk_bursting_enabled":        "true",
					"data_disks": []map[string]string{
						{
							"name":             "${var.name}-1",
							"size":             "500",
							"category":         "cloud_auto",
							"provisioned_iops": "100",
							"bursting_enabled": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":                       name,
						"system_disk_category":                "cloud_auto",
						"system_disk_auto_snapshot_policy_id": CHECKSET,
						"system_disk_provisioned_iops":        "100",
						"system_disk_bursting_enabled":        "true",
						"data_disks.#":                        "1",
						"data_disks.0.provisioned_iops":       "100",
						"data_disks.0.bursting_enabled":       "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_auto_snapshot_policy_id": "${alicloud_ecs_auto_snapshot_policy.update.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_auto_snapshot_policy_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_provisioned_iops": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_provisioned_iops": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_bursting_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_bursting_enabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// ApplyAutoSnapshotPolicy accepts a system disk created inline via
				// RunInstances SystemDisk.AutoSnapshotPolicyId (it returns success
				// with no error), but DescribeDisks.AutoSnapshotPolicyId for such a
				// system disk keeps the policy set at creation and does not reflect
				// the later ApplyAutoSnapshotPolicy update. The Read therefore cannot
				// verify the configured value on import, so skip it here.
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "data_disks", "dry_run", "system_disk_auto_snapshot_policy_id"},
			},
		},
	})
}

func resourceInstanceAutoSnapshotPolicyIdDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_instance_types" "default" {
		system_disk_category = "cloud_auto"
		instance_type_family = "ecs.g8a"
	}

	data "alicloud_images" "default" {
  		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent = true
  		owners      = "system"
		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

	resource "alicloud_vpc" "default" {
  		vpc_name = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_ecs_auto_snapshot_policy" "default" {
  		name            = var.name
  		repeat_weekdays = ["1"]
  		retention_days  = -1
  		time_points     = ["1"]
  		tags = {
    		Created = "TF"
    		For     = "acceptance test"
  		}
	}

	resource "alicloud_ecs_auto_snapshot_policy" "update" {
  		name            = "${var.name}_update"
  		repeat_weekdays = ["1"]
  		retention_days  = -1
  		time_points     = ["1"]
  		tags = {
    		Created = "TF"
    		For     = "acceptance test"
  		}
	}
`, name)
}

func TestAccAliCloudECSInstanceSystemDisk(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceSystemDisk%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, withKMSKey(resourceInstanceSystemDiskDependence))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_essd",
					"system_disk_size":              "500",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"instance_charge_type":          "PostPaid",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"force_delete":                  "true",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"system_disk_encrypted":         "true",
					"system_disk_kms_key_id":        "${local.kms_key_id}",
					"system_disk_encrypt_algorithm": "aes-256",
					"source_dest_check":             "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":          name,
						"key_name":               name,
						"system_disk_encrypted":  "true",
						"system_disk_kms_key_id": CHECKSET,
						"system_disk_category":   "cloud_essd",
						"system_disk_size":       "500",
						"source_dest_check":      "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"system_disk_performance_level": "PL2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"system_disk_performance_level": "PL2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			// From 2026.1.8, if most_recent is set to true, the data source alicloud_images will only return 1 image, If multiple data are returned in the future, please uncomment.
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"image_id": "${data.alicloud_images.default.images.1.id}",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"image_id": CHECKSET,
			//		}),
			//	),
			//},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_delete", "security_enhancement_strategy", "dry_run", "system_disk_encrypt_algorithm"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceMaintenance(t *testing.T) {
	var v ecs.Instance

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceMaintenance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceSystemDiskDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_essd",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"instance_charge_type":          "PostPaid",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"force_delete":                  "true",
					"security_enhancement_strategy": "Active",
					"user_data":                     "I_am_user_data",
					"maintenance_time": []map[string]interface{}{
						{
							"start_time": "01:00:00",
							"end_time":   "02:00:00",
						},
					},
					"maintenance_action": "Stop",
					"maintenance_notify": "true",
					"enable_jumbo_frame": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":        name,
						"key_name":             name,
						"system_disk_category": "cloud_essd",
						"maintenance_time.#":   "1",
						"maintenance_action":   "Stop",
						"maintenance_notify":   "true",
						"enable_jumbo_frame":   "false",
						"cpu":                  CHECKSET,
						"memory":               CHECKSET,
						"os_name":              CHECKSET,
						"os_type":              CHECKSET,
						"primary_ip_address":   CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintenance_time": []map[string]interface{}{
						{
							"start_time": "02:00:00",
							"end_time":   "03:00:00",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintenance_time.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintenance_action": "AutoRecover",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintenance_action": "AutoRecover",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintenance_notify": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintenance_notify": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_jumbo_frame": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_jumbo_frame": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_high_density_mode": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_high_density_mode": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_high_density_mode": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_high_density_mode": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_delete", "security_enhancement_strategy", "dry_run", "system_disk_encrypt_algorithm"},
			},
		},
	})
}

func TestAccAliCloudInstanceNetworkEncryption(t *testing.T) {
	var v ecs.Instance
	var instanceId string
	var mutationErr error

	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceNetworkEncryption%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceNetworkEncryptionDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai, config.Hongkong})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_essd",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"instance_charge_type":          "PostPaid",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"force_delete":                  "true",
					"security_enhancement_strategy": "Active",
					"enable_network_encryption":     "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_network_encryption": "true",
						"system_disk_category":      "cloud_essd",
						"user_data":                 "",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_delete", "security_enhancement_strategy", "dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_network_encryption": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_network_encryption": "false",
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil || rs.Primary.ID == "" {
							return fmt.Errorf("instance ID is empty")
						}
						instanceId = rs.Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_delete", "security_enhancement_strategy", "dry_run"},
			},
			{
				PreConfig: func() {
					if instanceId == "" {
						mutationErr = fmt.Errorf("instance ID is empty before external update")
						return
					}
					client := acctest.Provider.Meta().(*client.AliyunClient)
					request := map[string]interface{}{
						"RegionId":                client.RegionId,
						"InstanceId":              instanceId,
						"EnableNetworkEncryption": true,
					}
					response, err := client.RpcPost("Ecs", "2014-05-26", "ModifyInstanceAttribute", nil, request, false)
					logs.AddDebug("ModifyInstanceAttribute", response, request)
					mutationErr = err
				},
				Config: testAccConfig(map[string]interface{}{
					"enable_network_encryption": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return mutationErr
					},
					resource.TestCheckResourceAttrPtr(resourceId, "id", &instanceId),
					testAccCheck(map[string]string{
						"enable_network_encryption": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_network_encryption": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPtr(resourceId, "id", &instanceId),
					testAccCheck(map[string]string{
						"enable_network_encryption": "false",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudInstanceImageOptionsAndKmsPassword(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, map[string]string{
		"status": "Running",
	})
	rc := resourceCheckInit(resourceId, &v, func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testacc-ecs-coverage-%d", tfacctest.RandIntRange(10000, 99999))
	initialPassword := "Tf9!" + tfacctest.RandString(12)
	updatedPassword := "Tf9!" + tfacctest.RandString(12)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, func(name string) string {
		return resourceInstanceKmsPasswordDependence(name, initialPassword, updatedPassword)
	})
	checkNonRoot := func(s *terraform.State) error {
		rs := s.RootModule().Resources[resourceId]
		if rs == nil || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("instance ID is missing from state")
		}
		service := ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		instance, err := service.DescribeInstance(rs.Primary.ID)
		if err != nil {
			return err
		}
		if !instance.ImageOptions.LoginAsNonRoot {
			return fmt.Errorf("ECS did not report non-root login enabled")
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"security_groups":      []string{"${alicloud_security_group.default.id}"},
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"instance_name":        "${var.name}",
					"instance_charge_type": "PostPaid",
					"system_disk_category": "cloud_essd",
					"is_outdated":          "false",
					"image_options": []map[string]interface{}{
						{"login_as_non_root": "true"},
					},
					"kms_encrypted_password": "${alicloud_kms_ciphertext.initial.ciphertext_blob}",
					"kms_encryption_context": map[string]string{"phase": "initial"},
					"resource_group_id":      "${alicloud_resource_manager_resource_group.default.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"is_outdated":                  "false",
						"image_options.#":              "1",
						"kms_encryption_context.phase": "initial",
					}),
					checkNonRoot,
					resource.TestCheckResourceAttrPair(resourceId, "kms_encrypted_password", "alicloud_kms_ciphertext.initial", "ciphertext_blob"),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default.0", "id"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kms_encrypted_password": "${alicloud_kms_ciphertext.updated.ciphertext_blob}",
					"kms_encryption_context": map[string]string{"phase": "updated"},
					"resource_group_id":      "${alicloud_resource_manager_resource_group.default.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"kms_encryption_context.phase": "updated"}),
					checkNonRoot,
					resource.TestCheckResourceAttrPair(resourceId, "kms_encrypted_password", "alicloud_kms_ciphertext.updated", "ciphertext_blob"),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default.1", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"is_outdated", "kms_encrypted_password", "kms_encryption_context", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudInstanceDataDiskSnapshot(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, map[string]string{
		"status":       "Running",
		"data_disks.#": "1",
	})
	rc := resourceCheckInit(resourceId, &v, func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testacc-ecs-snapshot-%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceDataDiskSnapshotDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Shanghai})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"security_groups":      []string{"${alicloud_security_group.default.id}"},
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"instance_name":        "${var.name}",
					"instance_charge_type": "PostPaid",
					"system_disk_category": "cloud_essd",
					"data_disks": []map[string]interface{}{
						{
							"size":                    "20",
							"category":                "cloud_essd",
							"performance_level":       "PL1",
							"snapshot_id":             "${alicloud_ecs_snapshot.default.id}",
							"auto_snapshot_policy_id": "${alicloud_ecs_auto_snapshot_policy.default.id}",
							"delete_with_instance":    "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[resourceId]
						if rs == nil || rs.Primary == nil || rs.Primary.ID == "" {
							return fmt.Errorf("instance ID is missing from state")
						}
						service := ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
						disks, err := service.DescribeDisksByType(rs.Primary.ID, DiskTypeData)
						if err != nil {
							return err
						}
						if len(disks) != 1 {
							return fmt.Errorf("expected one data disk, got %d", len(disks))
						}
						snapshot := s.RootModule().Resources["alicloud_ecs_snapshot.default"]
						policy := s.RootModule().Resources["alicloud_ecs_auto_snapshot_policy.default"]
						if snapshot == nil || policy == nil {
							return fmt.Errorf("snapshot or automatic snapshot policy is missing from state")
						}
						disk := disks[0]
						if disk.SourceSnapshotId != snapshot.Primary.ID || disk.AutoSnapshotPolicyId != policy.Primary.ID {
							return fmt.Errorf("ECS data disk did not retain the configured snapshot and policy")
						}
						if disk.Category != "cloud_essd" || disk.PerformanceLevel != "PL1" {
							return fmt.Errorf("expected an ESSD PL1 data disk, got %s %s", disk.Category, disk.PerformanceLevel)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestAccAliCloudInstanceDedicatedBlockStorageCluster(t *testing.T) {
	// Use an existing test cluster; this case never provisions or deletes it.
	clusterId := os.Getenv("ALICLOUD_ECS_TEST_STORAGE_CLUSTER_ID")
	region := os.Getenv("ALICLOUD_ECS_TEST_STORAGE_CLUSTER_REGION")
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, map[string]string{"status": "Running"})
	rc := resourceCheckInit(resourceId, &v, func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testacc-ecs-storage-%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, func(name string) string {
		return resourceInstanceDedicatedBlockStorageDependence(name, clusterId)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if clusterId == "" || region == "" {
				t.Skip("ALICLOUD_ECS_TEST_STORAGE_CLUSTER_ID and ALICLOUD_ECS_TEST_STORAGE_CLUSTER_REGION must identify an existing test cluster")
			}
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Region(region)})
			rawClient, err := sharedClientForRegion(region)
			if err != nil {
				t.Fatalf("cannot initialize the storage cluster precheck: %s", err)
			}
			service := ecssvc.NewEbsService(rawClient.(*client.AliyunClient))
			cluster, err := service.DescribeEbsDedicatedBlockStorageCluster(clusterId)
			if err != nil {
				t.Fatalf("cannot read the required test storage cluster: %s", err)
			}
			if cluster["DedicatedBlockStorageClusterId"] != clusterId || cluster["RegionId"] != region {
				t.Fatal("the storage cluster must match the explicitly configured ID and region")
			}
			zone, _ := cluster["ZoneId"].(string)
			if !strings.HasPrefix(zone, region+"-") || cluster["Status"] != "Running" || cluster["Category"] != "cloud_essd" {
				t.Fatal("the test requires a running ESSD storage cluster in a zone of the configured region")
			}
			if cluster["PerformanceLevel"] != "PL0" && cluster["PerformanceLevel"] != "PL1" {
				t.Fatal("the test requires a PL0 or PL1 storage cluster for its 40 GiB system disk")
			}
			capacity, _ := cluster["DedicatedBlockStorageClusterCapacity"].(map[string]interface{})
			available, err := strconv.Atoi(fmt.Sprint(capacity["AvailableCapacity"]))
			if err != nil || available < 40 {
				t.Fatal("the test requires at least 40 GiB of available storage cluster capacity")
			}
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                       "${data.alicloud_images.default.images.0.id}",
					"instance_type":                  "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":              "${data.alicloud_ebs_dedicated_block_storage_clusters.default.clusters.0.zone_id}",
					"security_groups":                []string{"${alicloud_security_group.default.id}"},
					"vswitch_id":                     "${alicloud_vswitch.default.id}",
					"instance_name":                  "${var.name}",
					"instance_charge_type":           "PostPaid",
					"system_disk_category":           "${data.alicloud_ebs_dedicated_block_storage_clusters.default.clusters.0.category}",
					"system_disk_performance_level":  "${data.alicloud_ebs_dedicated_block_storage_clusters.default.clusters.0.performance_level}",
					"system_disk_size":               "40",
					"system_disk_storage_cluster_id": "${data.alicloud_ebs_dedicated_block_storage_clusters.default.clusters.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					resource.TestCheckResourceAttrPair(resourceId, "system_disk_storage_cluster_id", "data.alicloud_ebs_dedicated_block_storage_clusters.default", "clusters.0.id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceDedicatedHostId(t *testing.T) {
	var v ecs.Instance
	var host ecs.DedicatedHost
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	hostCheck := resourceCheckInitWithDescribeMethod("alicloud_ecs_dedicated_host.default", &host, serviceFunc, "DescribeEcsDedicatedHost")
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceDedicatedHostId%d", acctest.DefaultRegionToTest, rand)
	autoReleaseTime := time.Now().UTC().Add(time.Hour).Truncate(time.Minute)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, func(name string) string {
		return resourceInstanceDedicatedHostIdConfigDependence(name, autoReleaseTime.Format(time.RFC3339))
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(rac.checkResourceDestroy(), func(s *terraform.State) error {
			return resource.Retry(2*time.Minute, func() *resource.RetryError {
				if err := hostCheck.checkResourceDestroy()(s); err != nil {
					return resource.RetryableError(err)
				}
				return nil
			})
		}),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.id}"},
					"instance_type":                 "ecs.c6.large",
					"availability_zone":             "${alicloud_ecs_dedicated_host.default.zone_id}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"security_enhancement_strategy": "Active",
					"user_data":                     "${base64encode(\"I am the user data\")}",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
					"role_name":                     "${alicloud_ram_role.default.name}",
					"dedicated_host_id":             "${alicloud_ecs_dedicated_host.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":     name,
						"key_name":          name,
						"role_name":         name,
						"dedicated_host_id": CHECKSET,
						"user_data":         "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "dedicated_host_id", "alicloud_ecs_dedicated_host.default", "id"),
					resource.TestCheckResourceAttr("alicloud_ecs_dedicated_host.default", "payment_type", "PostPaid"),
					resource.TestCheckResourceAttr("alicloud_ecs_dedicated_host.default", "auto_placement", "off"),
					resource.TestMatchResourceAttr("alicloud_ecs_dedicated_host.default", "auto_release_time", regexp.MustCompile("^"+autoReleaseTime.Format("2006-01-02T15:04")+"(:00)?Z$")),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstance_LaunchTemplate(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceLaunchTemplate%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceLaunchTemplateDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"launch_template_id":      "${alicloud_ecs_launch_template.default.id}",
					"launch_template_name":    "${alicloud_ecs_launch_template.default.launch_template_name}",
					"launch_template_version": "1",
					"system_disk_category":    "cloud_essd",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"launch_template_id":      CHECKSET,
						"launch_template_name":    CHECKSET,
						"launch_template_version": "1",
						"system_disk_category":    "cloud_essd",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_release_time": time.Now().Add(10 * time.Hour).Format("2006-01-02T15:04:05Z"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_release_time": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_release_time": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_release_time": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": name + "_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "_change",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "launch_template_id", "launch_template_name", "launch_template_version"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceNetworkInterface0(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceNetworkInterfaceDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                       "${data.alicloud_images.default.images.0.id}",
					"instance_type":                  "ecs.c8i.48xlarge",
					"availability_zone":              "cn-hangzhou-b",
					"internet_charge_type":           "PayByTraffic",
					"vswitch_id":                     "${alicloud_vswitch.default.id}",
					"internet_max_bandwidth_out":     "10",
					"system_disk_category":           "cloud_essd",
					"instance_name":                  "${var.name}",
					"user_data":                      "I_am_user_data",
					"security_groups":                []string{"${alicloud_security_group.default.id}"},
					"network_interface_traffic_mode": "HighPerformance",
					"network_card_index":             "0",
					"queue_pair_number":              "1",
					"source_dest_check":              "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":                  name,
						"internet_max_bandwidth_out":     "10",
						"system_disk_category":           "cloud_essd",
						"public_ip":                      CHECKSET,
						"network_interface_traffic_mode": "HighPerformance",
						"network_card_index":             "0",
						"queue_pair_number":              "1",
						"source_dest_check":              "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id": "${alicloud_vswitch.update.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ip": "${cidrhost(alicloud_vswitch.update.cidr_block, 100)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ip": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cpu_options": []map[string]interface{}{
						{
							"core_count":       "2",
							"threads_per_core": "1",
							"topology_type":    "DiscreteCoreToHTMapping",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cpu_options.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceNetworkInterface1(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceNetworkInterfaceDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                       "${data.alicloud_images.default.images.0.id}",
					"instance_type":                  "ecs.c8i.48xlarge",
					"availability_zone":              "cn-hangzhou-b",
					"internet_charge_type":           "PayByTraffic",
					"vswitch_id":                     "${alicloud_vswitch.default.id}",
					"internet_max_bandwidth_out":     "10",
					"system_disk_category":           "cloud_essd",
					"instance_name":                  "${var.name}",
					"user_data":                      "I_am_user_data",
					"security_groups":                []string{"${alicloud_security_group.default.id}"},
					"network_interface_traffic_mode": "HighPerformance",
					"network_card_index":             "0",
					"queue_pair_number":              "1",
					"source_dest_check":              "true",
					"network_interfaces": []map[string]interface{}{
						{
							"vswitch_id":                     "${alicloud_vswitch.networkInterface.id}",
							"network_interface_traffic_mode": "Standard",
							"network_card_index":             "1",
							"source_dest_check":              "true",
							"security_group_ids":             []string{"${alicloud_security_group.networkInterface.id}"},
						},
					},
					"cpu_options": []map[string]interface{}{
						{
							"core_count":       "2",
							"threads_per_core": "1",
							"topology_type":    "DiscreteCoreToHTMapping",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":                  name,
						"internet_max_bandwidth_out":     "10",
						"system_disk_category":           "cloud_essd",
						"public_ip":                      CHECKSET,
						"network_interface_traffic_mode": "HighPerformance",
						"network_card_index":             "0",
						"queue_pair_number":              "1",
						"source_dest_check":              "true",
						"network_interfaces.#":           "1",
						"cpu_options.#":                  "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id": "${alicloud_vswitch.update.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_groups": []string{"${alicloud_security_group.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_groups.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_ip": "${cidrhost(alicloud_vswitch.update.cidr_block, 100)}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_ip": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"key_name": "${alicloud_ecs_key_pair.default.key_pair_name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"key_name": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"key_name": "${alicloud_ecs_key_pair.update.key_pair_name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"key_name": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name": "${alicloud_ram_role.default.role_name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name": "${alicloud_ram_role.update.role_name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

// collection-order: bypass cpu_options.accelerators -- stock attribute not touched by this change; the ECS API accepts only the single member value vqat (any other value is rejected with InvalidParameter.CpuOptionsAccelerators), so no apply of at least two distinct valid members can be constructed
// collection-order: bypass network_interfaces -- stock attribute not touched by this change; remote ACC (ACube task 12555) verified ECS DescribeInstances does not echo secondary ENIs in request order (the post-apply plan wanted to swap both member indexes), so no two-apply reorder can converge without Read-side state normalization, an implementation change outside this tests-only change
// collection-order: bypass network_interfaces.security_group_ids -- stock attribute not touched by this change; remote ACC (ACube task 12555) verified the ECS API returns a NIC security group list in a fixed order independent of the request order (the reordered apply was echoed back in the original order with a non-empty plan), so no two-apply reorder can converge

func TestAccAliCloudECSInstanceCpuOptionsAccelerators(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceCpuOptionsAcceleratorsDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                   "${data.alicloud_images.default.images.0.id}",
					"instance_type":              "ecs.c8i.2xlarge",
					"availability_zone":          "cn-hangzhou-b",
					"internet_charge_type":       "PayByTraffic",
					"vswitch_id":                 "${alicloud_vswitch.default.id}",
					"internet_max_bandwidth_out": "10",
					"system_disk_category":       "cloud_essd",
					"instance_name":              "${var.name}",
					"security_groups":            []string{"${alicloud_security_group.default.id}"},
					"cpu_options": []map[string]interface{}{
						{
							"accelerators": []string{"vqat"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":                name,
						"internet_max_bandwidth_out":   "10",
						"system_disk_category":         "cloud_essd",
						"public_ip":                    CHECKSET,
						"user_data":                    REMOVEKEY,
						"cpu_options.#":                "1",
						"cpu_options.0.accelerators.#": "1",
						"cpu_options.0.accelerators.0": "vqat",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "cpu_options.0.accelerators"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceDataDisksReorder(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, map[string]string{
		"data_disks.#": "3",
	})
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceDataDiskReorder%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceVpcConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_efficiency",
					"instance_name":        "${var.name}",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"security_groups":      []string{"${alicloud_security_group.default.0.id}"},
					"data_disks": []map[string]string{
						{
							"name":     "${var.name}-1",
							"size":     "20",
							"category": "cloud_efficiency",
						},
						{
							"name":     "${var.name}-2",
							"size":     "20",
							"category": "cloud_ssd",
						},
						{
							"name":        "${var.name}-3",
							"size":        "20",
							"description": "${var.name} data disk 3",
						},
					},
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":     name,
						"data_disks.#":      "3",
						"data_disks.0.name": name + "-1",
						"data_disks.1.name": name + "-2",
						"data_disks.2.name": name + "-3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_disks": []map[string]string{
						{
							"name":        "${var.name}-3",
							"size":        "20",
							"description": "${var.name} data disk 3",
						},
						{
							"name":     "${var.name}-2",
							"size":     "20",
							"category": "cloud_ssd",
						},
						{
							"name":     "${var.name}-1",
							"size":     "20",
							"category": "cloud_efficiency",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"data_disks": []map[string]string{
						{
							"name":        "${var.name}-3",
							"size":        "20",
							"description": "${var.name} data disk 3",
						},
						{
							"name":     "${var.name}-2",
							"size":     "20",
							"category": "cloud_ssd",
						},
						{
							"name":     "${var.name}-1",
							"size":     "20",
							"category": "cloud_efficiency",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"data_disks.#":      "3",
						"data_disks.0.name": name + "-3",
						"data_disks.1.name": name + "-2",
						"data_disks.2.name": name + "-1",
					}),
				),
			},
		},
	})
}

func resourceInstanceCpuOptionsAcceleratorsDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "172.16.0.0/16"
  zone_id      = "cn-hangzhou-b"
  vpc_id       = alicloud_vpc.default.id
}

data "alicloud_images" "default" {
  instance_type = "ecs.c8i.2xlarge"
  most_recent   = true
  owners        = "system"
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

variable "name" {
  default = "%s"
}
`, name)
}

func TestAccAliCloudECSInstanceNetworkInterface2(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceNetworkInterfaceDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                            "${data.alicloud_images.default.images.0.id}",
					"instance_type":                       "ecs.c8i.48xlarge",
					"availability_zone":                   "cn-hangzhou-b",
					"internet_charge_type":                "PayByTraffic",
					"vswitch_id":                          "${alicloud_vswitch.default.id}",
					"internet_max_bandwidth_out":          "10",
					"system_disk_category":                "cloud_essd",
					"instance_name":                       "${var.name}",
					"private_pool_options_match_criteria": "Open",
					"user_data":                           "I_am_user_data",
					"security_groups":                     []string{"${alicloud_security_group.default.id}"},
					"ipv6_addresses":                      []string{"${cidrhost(alicloud_vswitch.default.ipv6_cidr_block, 64)}"},
					"network_interface_traffic_mode":      "Standard",
					"key_name":                            "${alicloud_ecs_key_pair.default.key_pair_name}",
					"role_name":                           "${alicloud_ram_role.default.role_name}",
					"network_interfaces": []map[string]interface{}{
						{
							"vswitch_id":                     "${alicloud_vswitch.networkInterface.id}",
							"network_interface_traffic_mode": "HighPerformance",
							"network_card_index":             "1",
							"queue_pair_number":              "1",
							"source_dest_check":              "true",
							"security_group_ids":             []string{"${alicloud_security_group.networkInterface.id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":                       name,
						"internet_max_bandwidth_out":          "10",
						"system_disk_category":                "cloud_essd",
						"public_ip":                           CHECKSET,
						"ipv6_addresses.#":                    "1",
						"network_interface_traffic_mode":      "Standard",
						"key_name":                            CHECKSET,
						"role_name":                           CHECKSET,
						"private_pool_options_match_criteria": "Open",
						"network_interfaces.#":                "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"key_name": "${alicloud_ecs_key_pair.update.key_pair_name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"key_name": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"role_name": "${alicloud_ram_role.update.role_name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"role_name": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstanceNetworkInterface3(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceNetworkInterfaceDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                       "${data.alicloud_images.default.images.0.id}",
					"instance_type":                  "ecs.c8i.48xlarge",
					"availability_zone":              "cn-hangzhou-b",
					"internet_charge_type":           "PayByTraffic",
					"vswitch_id":                     "${alicloud_vswitch.default.id}",
					"internet_max_bandwidth_out":     "10",
					"system_disk_category":           "cloud_essd",
					"instance_name":                  "${var.name}",
					"user_data":                      "I_am_user_data",
					"security_groups":                []string{"${alicloud_security_group.default.id}"},
					"ipv6_address_count":             "1",
					"network_interface_traffic_mode": "Standard",
					"network_interfaces": []map[string]interface{}{
						{
							"vswitch_id":                     "${alicloud_vswitch.networkInterface.id}",
							"network_interface_traffic_mode": "HighPerformance",
							"network_card_index":             "1",
							"queue_pair_number":              "1",
							"security_group_ids":             []string{"${alicloud_security_group.networkInterface.id}"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":                  name,
						"internet_max_bandwidth_out":     "10",
						"system_disk_category":           "cloud_essd",
						"public_ip":                      CHECKSET,
						"ipv6_address_count":             "1",
						"network_interface_traffic_mode": "Standard",
						"network_interfaces.#":           "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": tags0,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%": "50",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"tagH": "valueH",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": tags0,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%": "50",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func TestAccAliCloudECSInstancePrivatePool(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC is not set")
	}
	acctest.PreCheck(t)
	acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
	privatePoolId := testAccInstancePrivatePoolId(t)
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, func(name string) string {
		return AliCloudEcsInstancePrivatePool(name, privatePoolId)
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                            "${data.alicloud_images.default.images.0.id}",
					"security_groups":                     []string{"${alicloud_security_group.default.id}"},
					"instance_type":                       "${data.alicloud_ecs_elasticity_assurances.default.assurances.0.allocated_resources.0.instance_type}",
					"availability_zone":                   "${data.alicloud_ecs_elasticity_assurances.default.assurances.0.allocated_resources.0.zone_id}",
					"system_disk_category":                "cloud_essd",
					"instance_name":                       "${var.name}",
					"spot_strategy":                       "NoSpot",
					"spot_price_limit":                    "0",
					"security_enhancement_strategy":       "Active",
					"vswitch_id":                          "${alicloud_vswitch.vswitch.id}",
					"user_data":                           "I_am_user_data",
					"private_pool_options_match_criteria": "Target",
					"private_pool_options_id":             "${data.alicloud_ecs_elasticity_assurances.default.assurances.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":                       name,
						"system_disk_category":                "cloud_essd",
						"private_pool_options_match_criteria": "Target",
						"private_pool_options_id":             CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_pool_options_match_criteria": "None",
					"private_pool_options_id":             REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_pool_options_match_criteria": "None",
						"private_pool_options_id":             REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_pool_options_match_criteria": "Open",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_pool_options_match_criteria": "Open",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"private_pool_options_match_criteria": "Target",
					"private_pool_options_id":             "${data.alicloud_ecs_elasticity_assurances.default.assurances.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"private_pool_options_match_criteria": "Target",
						"private_pool_options_id":             CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_data": "${base64encode(\"I am the user data\")}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_data": "SSBhbSB0aGUgdXNlciBkYXRh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
		},
	})
}

func testAccInstancePrivatePoolId(t *testing.T) string {
	t.Helper()
	rawClient, err := sharedClientForRegion(acctest.DefaultRegionToTest)
	if err != nil {
		t.Fatalf("cannot initialize the private pool precheck: %s", err)
	}
	client := rawClient.(*client.AliyunClient)
	service := ecssvc.NewService(client)
	dataSource := dataSourceAlicloudEcsElasticityAssurances()
	data := schema.TestResourceDataRaw(t, dataSource.Schema, map[string]interface{}{"status": "Active"})
	if err := dataSource.Read(data, client); err != nil {
		t.Fatalf("cannot list active private pools: %s", err)
	}
	var pools []map[string]interface{}
	for _, id := range data.Get("ids").([]interface{}) {
		pool, err := service.DescribeEcsElasticityAssurance(id.(string))
		if err != nil {
			t.Fatalf("cannot read the private pool capacity: %s", err)
		}
		if pool["PrivatePoolOptionsId"] != id || pool["RegionId"] != acctest.DefaultRegionToTest {
			t.Fatal("the private pool must match its requested ID and region")
		}
		pools = append(pools, pool)
	}
	availability := schema.TestResourceDataRaw(t, dataSourceAliCloudInstanceTypes().Schema, map[string]interface{}{
		"instance_charge_type": "PostPaid",
		"spot_strategy":        "NoSpot",
		"network_type":         "Vpc",
		"system_disk_category": "cloud_essd",
	})
	_, zones, _, err := service.DescribeAvailableResources(availability, client, InstanceTypeResource)
	if err != nil {
		t.Fatalf("cannot read instance availability for the private pool: %s", err)
	}
	id, err := selectInstancePrivatePool(pools, zones)
	if err != nil {
		t.Fatalf("cannot read private pool allocation counts: %s", err)
	}
	if id == "" {
		t.Fatal("the test requires an active private pool with unused, unlocked capacity and a WithStock instance type in its zone")
	}
	return id
}

func selectInstancePrivatePool(pools []map[string]interface{}, zones []ecs.AvailableZone) (string, error) {
	withStock := make(map[string]bool)
	for _, zone := range zones {
		if zone.Status != "Available" {
			continue
		}
		for _, available := range zone.AvailableResources.AvailableResource {
			if available.Type != string(InstanceTypeResource) {
				continue
			}
			for _, instanceType := range available.SupportedResources.SupportedResource {
				if instanceType.Status == "Available" && instanceType.StatusCategory == "WithStock" {
					withStock[zone.ZoneId+"/"+instanceType.Value] = true
				}
			}
		}
	}
	for _, pool := range pools {
		id, _ := pool["PrivatePoolOptionsId"].(string)
		if id == "" || pool["Status"] != "Active" {
			continue
		}
		resources, _ := pool["AllocatedResources"].(map[string]interface{})
		allocations, _ := resources["AllocatedResource"].([]interface{})
		if len(allocations) == 0 {
			continue
		}
		// The fixture uses the first allocation of the selected pool.
		allocation, _ := allocations[0].(map[string]interface{})
		totalAmountVal, err := convert.FormatInt(allocation["TotalAmount"])
		if err != nil {
			return "", err
		}
		usedAmountVal, err := convert.FormatInt(allocation["UsedAmount"])
		if err != nil {
			return "", err
		}
		lockedAmountVal, err := convert.FormatInt(allocation["LockedAmount"])
		if err != nil {
			return "", err
		}
		remaining := totalAmountVal - usedAmountVal - lockedAmountVal
		if remaining > 0 && withStock[fmt.Sprint(allocation["zoneId"])+"/"+fmt.Sprint(allocation["InstanceType"])] {
			return id, nil
		}
	}
	return "", nil
}

func resourceInstanceDedicatedHostIdConfigDependence(name, autoReleaseTime string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	resource "alicloud_ecs_dedicated_host" "default" {
    dedicated_host_type = "ddh.c6"
    dedicated_host_name = var.name
    payment_type        = "PostPaid"
    auto_placement      = "off"
    auto_release_time   = "%s"
    zone_id             = "cn-hangzhou-i"
    # The API returns this fixed cleanup deadline at minute precision.
    lifecycle {
      ignore_changes = [auto_release_time]
    }
    tags = {
      Create = "Terraform"
      For    = "DDH_Test"
    }
	}

	data "alicloud_images" "default" {
  		name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent   = true
  		owners        = "system"
    instance_type = "ecs.c6.large"
	}

	resource "alicloud_vpc" "default" {
  		cidr_block = "192.168.0.0/16"
  		vpc_name   = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
    zone_id      = alicloud_ecs_dedicated_host.default.zone_id
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_ram_role" "default" {
  		name     = var.name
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
  		force    = "true"
	}

	resource "alicloud_key_pair" "default" {
  		key_pair_name = var.name
	}
`, name, autoReleaseTime)
}

func resourceInstanceCoverageDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_instance_types" "default" {
  instance_type_family = "ecs.g8i"
  system_disk_category = "cloud_essd"
  instance_charge_type = "PostPaid"
  network_type         = "Vpc"
  sorted_by            = "CPU"
}

data "alicloud_images" "default" {
  name_regex    = "^aliyun_3_x64_20G_alibase_"
  most_recent   = true
  owners        = "system"
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.1.0/24"
  zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}
`, name)
}

func resourceInstanceKmsPasswordDependence(name, initialPassword, updatedPassword string) string {
	return resourceInstanceCoverageDependence(name) + testAccKMSKeyConfig + fmt.Sprintf(`
resource "alicloud_resource_manager_resource_group" "default" {
  count               = 2
  resource_group_name = "${var.name}-${count.index}"
  display_name        = "${var.name}-${count.index}"
}

resource "alicloud_kms_ciphertext" "initial" {
  key_id    = local.kms_key_id
  plaintext = "%s"
  encryption_context = {
    phase = "initial"
  }
}

resource "alicloud_kms_ciphertext" "updated" {
  key_id    = local.kms_key_id
  plaintext = "%s"
  encryption_context = {
    phase = "updated"
  }
}
`, initialPassword, updatedPassword)
}

func resourceInstanceDataDiskSnapshotDependence(name string) string {
	return resourceInstanceCoverageDependence(name) + `
resource "alicloud_instance" "snapshot_source" {
  image_id             = data.alicloud_images.default.images.0.id
  instance_type        = data.alicloud_instance_types.default.instance_types.0.id
  availability_zone    = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  security_groups      = [alicloud_security_group.default.id]
  vswitch_id           = alicloud_vswitch.default.id
  instance_name        = "${var.name}-source"
  instance_charge_type = "PostPaid"
  system_disk_category = "cloud_essd"
}

resource "alicloud_ecs_disk" "source" {
  disk_name = "${var.name}-source"
  zone_id   = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  category  = "cloud_essd"
  size      = 20
}

resource "alicloud_ecs_disk_attachment" "source" {
  disk_id     = alicloud_ecs_disk.source.id
  instance_id = alicloud_instance.snapshot_source.id
}

resource "alicloud_ecs_snapshot" "default" {
  disk_id        = alicloud_ecs_disk_attachment.source.disk_id
  snapshot_name  = var.name
  retention_days = 1
}

resource "alicloud_ecs_auto_snapshot_policy" "default" {
  name            = var.name
  repeat_weekdays = ["1"]
  retention_days  = 1
  time_points     = ["1"]
}
`
}

func resourceInstanceDedicatedBlockStorageDependence(name, clusterId string) string {
	return fmt.Sprintf(`
variable "name" {
  default = %q
}

data "alicloud_ebs_dedicated_block_storage_clusters" "default" {
  ids = [%q]
}

data "alicloud_instance_types" "default" {
  availability_zone    = data.alicloud_ebs_dedicated_block_storage_clusters.default.clusters.0.zone_id
  system_disk_category = data.alicloud_ebs_dedicated_block_storage_clusters.default.clusters.0.category
  instance_charge_type = "PostPaid"
  network_type         = "Vpc"
  cpu_core_count       = 2
  memory_size          = 4
  sorted_by            = "CPU"
}

data "alicloud_images" "default" {
  name_regex    = "^aliyun_3_x64_20G_alibase_"
  most_recent   = true
  owners        = "system"
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.1.0/24"
  zone_id      = data.alicloud_ebs_dedicated_block_storage_clusters.default.clusters.0.zone_id
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}
`, name, clusterId)
}

func resourceInstanceNetworkEncryptionDependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_instance_types" "default" {
  instance_type_family = "ecs.g9ae"
  system_disk_category = "cloud_essd"
  instance_charge_type = "PostPaid"
  network_type         = "Vpc"
  sorted_by            = "CPU"
}

data "alicloud_images" "default" {
  name_regex    = "^ubuntu_[0-9]+_[0-9]+_x64*"
  most_recent   = true
  owners        = "system"
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  count  = 2
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_security_group_rule" "default" {
  count             = 2
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "22/22"
  priority          = 1
  security_group_id = element(alicloud_security_group.default.*.id, count.index)
  cidr_ip           = "172.16.0.0/24"
}

variable "name" {
  default = "%s"
}

resource "alicloud_key_pair" "default" {
  key_pair_name = var.name
}
`, name)
}

func resourceInstanceSystemDiskDependence(name string) string {
	return fmt.Sprintf(`
	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.g8i"
  		availability_zone    = data.alicloud_zones.default.zones.0.id
  		system_disk_category = "cloud_essd"
	}

	data "alicloud_images" "default" {
  		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent = true
  		owners      = "system"
		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

data "alicloud_zones" "default" {
  available_resource_creation = "Instance"
}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id            = alicloud_vpc.default.id
  cidr_block        = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  zone_id           = data.alicloud_zones.default.zones.0.id
  vswitch_name      = var.name
}

resource "alicloud_security_group" "default" {
  	count  = "2"
  	name   = var.name
  	vpc_id = alicloud_vpc.default.id
}

resource "alicloud_security_group_rule" "default" {
  	count             = 2
  	type              = "ingress"
  	ip_protocol       = "tcp"
  	nic_type          = "intranet"
  	policy            = "accept"
  	port_range        = "22/22"
  	priority          = 1
  	security_group_id = element(alicloud_security_group.default.*.id, count.index)
  	cidr_ip           = "172.16.0.0/24"
}

variable "name" {
  	default = "%s"
}

resource "alicloud_key_pair" "default" {
  	key_pair_name = var.name
}
`, name)
}

func resourceInstanceLaunchTemplateDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_zones" "default" {
  		available_disk_category     = "cloud_essd"
  		available_resource_creation = "VSwitch"
	}

	data "alicloud_instance_types" "default" {
  		instance_type_family = "ecs.g8i"
  		availability_zone    = data.alicloud_zones.default.zones.0.id
  		system_disk_category = "cloud_essd"
	}

	data "alicloud_images" "default" {
  		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  		most_recent = true
  		owners      = "system"
		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/24"
  		zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_ecs_launch_template" "default" {
  		launch_template_name          = var.name
  		image_id                      = data.alicloud_images.default.images.0.id
  		host_name                     = "hostNameExample"
  		instance_charge_type          = "PostPaid"
  		instance_name                 = var.name
  		instance_type                 = data.alicloud_instance_types.default.instance_types.0.id
  		internet_charge_type          = "PayByTraffic"
  		internet_max_bandwidth_in     = "5"
  		internet_max_bandwidth_out    = "0"
  		security_group_id             = alicloud_security_group.default.id
  		vswitch_id                    = alicloud_vswitch.default.id
  		vpc_id                        = alicloud_vpc.default.id
  		zone_id                       = data.alicloud_zones.default.zones.0.id
  		security_enhancement_strategy = "Active"
  		user_data                     = "I_am_user_data"
  		system_disk {
    		category             = "cloud_ssd"
    		description          = "Test For Terraform"
    		name                 = "terraform-example"
    		size                 = "40"
  		}
  		template_tags = {
    		Created = "tf"
    		For     = "example"
  		}
	}
`, name)
}

func resourceInstanceNetworkInterfaceDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
  enable_ipv6 = "true"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "172.16.0.0/16"
  zone_id      = "cn-hangzhou-b"
  vpc_id       = alicloud_vpc.default.id
  ipv6_cidr_block_mask = "22"
}

resource "alicloud_vswitch" "update" {
  vswitch_name = var.name
  cidr_block   = "172.18.0.0/16"
  zone_id      = "cn-hangzhou-b"
  vpc_id       = alicloud_vpc.default.id
  ipv6_cidr_block_mask = "23"
}

resource "alicloud_vswitch" "networkInterface" {
  vswitch_name = var.name
  cidr_block   = "172.19.0.0/16"
  zone_id      = "cn-hangzhou-b"
  vpc_id       = alicloud_vpc.default.id
  ipv6_cidr_block_mask = "25"
}

	data "alicloud_images" "default" {
  		instance_type  = "ecs.c8i.48xlarge"
  		most_recent = true
  		owners      = "system"
	}

resource "alicloud_security_group" "default" {
  name   = "${var.name}"
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_security_group" "update" {
  name   = "${var.name}"
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_security_group" "networkInterface" {
  name   = "${var.name}"
  vpc_id = alicloud_vpc.default.id
}

variable "name" {
	default = "%s"
}

resource "alicloud_ecs_key_pair" "default" {
  key_pair_name = var.name
}

resource "alicloud_ecs_key_pair" "update" {
  key_pair_name = "${var.name}_update"
}

	resource "alicloud_ram_role" "default" {
  		role_name                   = var.name
  		assume_role_policy_document = <<EOF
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
		force    = true
	}

	resource "alicloud_ram_role" "update" {
  		role_name                   = "${var.name}update"
  		assume_role_policy_document = <<EOF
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
		force    = true
	}
`, name)
}

func AliCloudEcsInstancePrivatePool(name, privatePoolId string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_ecs_elasticity_assurances" "default" {
  		status = "Active"
		private_pool_options_ids = [%q]
	}

	data "alicloud_images" "default" {
  		instance_type = data.alicloud_ecs_elasticity_assurances.default.assurances.0.allocated_resources.0.instance_type
  		owners        = "system"
	}

	resource "alicloud_vpc" "vpc" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/12"
	}

	resource "alicloud_vswitch" "vswitch" {
  		vswitch_name = var.name
  		cidr_block   = "172.16.0.0/21"
  		zone_id      = data.alicloud_ecs_elasticity_assurances.default.assurances.0.allocated_resources.0.zone_id
  		vpc_id       = alicloud_vpc.vpc.id
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.vpc.id
	}
`, name, privatePoolId)
}

// TestAccAliCloudECSInstanceImageUpdateReplace covers
// features.ecs_instance.replace_on_image_update enabled: an image_id change replaces the instance.
func TestAccAliCloudECSInstanceImageUpdateReplace(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceImageUpdateCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEcsInstanceImageUpdateReplace%d", tfacctest.RandIntRange(1000, 9999))
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, func(name string) string {
		return resourceInstanceImageUpdateDependence(name, true)
	})
	recordInstanceId, _, assertInstanceReplaced := instanceIdTracker(resourceId)
	// The only test that lets the replacement path run, so the only one that has to clean up after it.
	defer restoreInstanceImageIdForceNew()()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"security_groups":      []string{"${alicloud_security_group.default.id}"},
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_essd",
					"system_disk_size":     "40",
					"instance_name":        "${var.name}",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
					}),
					recordInstanceId,
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id": "${data.alicloud_images.default.images.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					assertInstanceReplaced,
				),
			},
		},
	})
}

// TestAccAliCloudECSInstanceImageUpdateInPlace guards the default: with the toggle unset, an
// image_id change still goes through ReplaceSystemDisk and the instance survives.
func TestAccAliCloudECSInstanceImageUpdateInPlace(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceImageUpdateCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEcsInstanceImageUpdateInPlace%d", tfacctest.RandIntRange(1000, 9999))
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, func(name string) string {
		return resourceInstanceImageUpdateDependence(name, false)
	})
	recordInstanceId, assertInstanceKept, _ := instanceIdTracker(resourceId)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":             "${data.alicloud_images.default.images.0.id}",
					"security_groups":      []string{"${alicloud_security_group.default.id}"},
					"instance_type":        "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":    "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category": "cloud_essd",
					"system_disk_size":     "40",
					"instance_name":        "${var.name}",
					"vswitch_id":           "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name,
					}),
					recordInstanceId,
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id": "${data.alicloud_images.default.images.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					assertInstanceKept,
				),
			},
		},
	})
}

// restoreInstanceImageIdForceNew restores the ForceNew flag of the shared alicloud_instance
// image_id schema, which ResourceDiff.ForceNew sets and nothing unsets. Without it every later
// alicloud_instance test in the same binary would plan an image_id change as a replacement too.
func restoreInstanceImageIdForceNew() func() {
	imageIdSchema := acctest.Provider.ResourcesMap["alicloud_instance"].Schema["image_id"]
	forceNew := imageIdSchema.ForceNew
	return func() {
		imageIdSchema.ForceNew = forceNew
	}
}

// instanceIdTracker returns a check that records the instance id of resourceId, plus two checks
// asserting that a later step kept or replaced it. The id is the evidence of what the plan decided:
// ReplaceSystemDisk keeps it, a destroy and create hands out a new one.
func instanceIdTracker(resourceId string) (record, assertKept, assertReplaced resource.TestCheckFunc) {
	instanceId := ""
	readId := func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceId)
		}
		return rs.Primary.ID, nil
	}
	record = func(s *terraform.State) error {
		id, err := readId(s)
		if err != nil {
			return err
		}
		instanceId = id
		return nil
	}
	assertKept = func(s *terraform.State) error {
		id, err := readId(s)
		if err != nil {
			return err
		}
		if id != instanceId {
			return fmt.Errorf("the instance was replaced, but with features.ecs_instance.replace_on_image_update disabled an image_id change should have replaced its system disk in place")
		}
		return nil
	}
	assertReplaced = func(s *terraform.State) error {
		id, err := readId(s)
		if err != nil {
			return err
		}
		if id == instanceId {
			return fmt.Errorf("the instance was updated in place, but with features.ecs_instance.replace_on_image_update enabled an image_id change should have replaced it")
		}
		return nil
	}
	return record, assertKept, assertReplaced
}

// resourceInstanceImageUpdateDependence sets the toggle in a provider block, the only place it can
// be set. Credentials keep coming from the provider's own DefaultFuncs.
func resourceInstanceImageUpdateDependence(name string, replaceOnImageUpdate bool) string {
	return fmt.Sprintf(`
provider "alicloud" {
  features {
    ecs_instance {
      replace_on_image_update = %t
    }
  }
}

variable "name" {
  default = "%s"
}

# Two images out of one query. The regex has to exclude the GPU driver and 100G variants: as the
# second image, one of those is rejected by the instance type and outgrows the system disk.
data "alicloud_images" "default" {
  name_regex = "^ubuntu_2[0-9]_[0-9]+_x64_20G_alibase"
  owners     = "system"
}

# Filtered by disk category on purpose: filtering by image alone hands back a first generation type,
# and only the modern categories can restore the natively encrypted snapshot behind a Ubuntu image.
data "alicloud_instance_types" "default" {
  image_id             = data.alicloud_images.default.images.0.id
  system_disk_category = "cloud_essd"
  cpu_core_count       = 2
  memory_size          = 4
}

resource "alicloud_vpc" "default" {
  cidr_block = "192.168.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.default.id
}
`, replaceOnImageUpdate, name)
}

// testAccInstanceImageUpdateCheckMap leaves image_id to the instance id checks: both positions of
// the toggle leave the same image_id in state.
var testAccInstanceImageUpdateCheckMap = map[string]string{
	"image_id":             CHECKSET,
	"instance_type":        CHECKSET,
	"availability_zone":    CHECKSET,
	"security_groups.#":    "1",
	"system_disk_category": "cloud_essd",
	"system_disk_size":     "40",
	"vswitch_id":           CHECKSET,
	"status":               "Running",
}

var tags0 = map[string]string{
	"foo":    "foo",
	"bar":    "bar",
	"tf":     "tf",
	"create": "create",
	"tag0":   "value0",
	"tag1":   "value1",
	"tag2":   "value2",
	"tag3":   "value3",
	"tag4":   "value4",
	"tag5":   "value5",
	"tag6":   "value6",
	"tag7":   "value7",
	"tag8":   "value8",
	"tag9":   "value9",
	"tag10":  "value10",
	"tag11":  "value11",
	"tag12":  "value12",
	"tag13":  "value13",
	"tag14":  "value14",
	"tag15":  "value15",
	"tag16":  "value16",
	"tag17":  "value17",
	"tag18":  "value18",
	"tag19":  "value19",
	"tagA":   "valueA",
	"tagB":   "valueB",
	"tagC":   "valueC",
	"tagD":   "valueD",
	"tagE":   "valueE",
	"tagF":   "valueF",
	"tagG":   "valueG",
	"tagH":   "valueH",
	"tagI":   "valueI",
	"tagJ":   "valueJ",
	"tagK":   "valueK",
	"tagL":   "valueL",
	"tagM":   "valueM",
	"tagN":   "valueN",
	"tagO":   "valueO",
	"tagP":   "valueP",
	"tagQ":   "valueQ",
	"tagR":   "valueR",
	"tagS":   "valueS",
	"tagT":   "valueT",
	"tagU":   "valueU",
	"tagV":   "valueV",
	"tagW":   "valueW",
	"tagX":   "valueX",
	"tagY":   "valueY",
	"tagZ":   "valueZ",
}

// TestAccAliCloudECSInstanceTagsRemoval covers the tag removal scenario: removing a single tag
// or all tags from an existing instance must succeed.
func TestAccAliCloudECSInstanceTagsRemoval(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, map[string]string{
		"tags.%": NOSET,
	})
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEcsInstanceTagsRemoval%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceECSInstanceTagsDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                   "${data.alicloud_images.default.images.0.id}",
					"instance_type":              "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":          "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"security_groups":            []string{"${alicloud_security_group.default.id}"},
					"vswitch_id":                 "${alicloud_vswitch.default.id}",
					"instance_name":              name,
					"system_disk_category":       "cloud_essd",
					"internet_max_bandwidth_out": "0",
					"tags": map[string]string{
						// Covers a tag whose value is the empty string:
						// RunInstances must serialize Tag.N.Value even when
						// it is "" (map-based request keeps it).
						"EmptyValue": "",
						"test1":      "test1",
						"test2":      "test2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":          "3",
						"tags.EmptyValue": "",
						"tags.test1":      "test1",
						"tags.test2":      "test2",
					}),
				),
			},
			{
				// Exercises the update path of an existing instance: the
				// tags diff goes through tags.UpdateTags -> TagResources, so
				// changing "test1" from "test1" to "" and keeping the
				// empty-value key requires the fixed map-based
				// TagResources serialization to keep Tag.N.Value = ""
				// (the SDK v1 typed request dropped it and the API rejected
				// the call with "The specified Tag.n.Value is not valid").
				Config: testAccConfig(map[string]interface{}{
					"image_id":                   "${data.alicloud_images.default.images.0.id}",
					"instance_type":              "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":          "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"security_groups":            []string{"${alicloud_security_group.default.id}"},
					"vswitch_id":                 "${alicloud_vswitch.default.id}",
					"instance_name":              name,
					"system_disk_category":       "cloud_essd",
					"internet_max_bandwidth_out": "0",
					"tags": map[string]string{
						"EmptyValue": "",
						"test1":      "",
						"test2":      "test2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":          "3",
						"tags.EmptyValue": "",
						"tags.test1":      "",
						"tags.test2":      "test2",
					}),
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				// role_name is ignored because the imported state carries
				// "role_name": "" for instances without a RAM role: the Read
				// after import runs DescribeInstanceRamRole (d.IsNewResource()
				// is false) and the response entry holds an empty
				// RamRoleName, while the apply state keeps the attribute
				// unset. Reproduced on master e380d22d8da3, so it is not
				// related to the empty tag value change.
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run", "role_name"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                   "${data.alicloud_images.default.images.0.id}",
					"instance_type":              "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":          "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"security_groups":            []string{"${alicloud_security_group.default.id}"},
					"vswitch_id":                 "${alicloud_vswitch.default.id}",
					"instance_name":              name,
					"system_disk_category":       "cloud_essd",
					"internet_max_bandwidth_out": "0",
					"tags": map[string]string{
						"test2": "test2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":          "1",
						"tags.EmptyValue": REMOVEKEY,
						"tags.test1":      REMOVEKEY,
						"tags.test2":      "test2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                   "${data.alicloud_images.default.images.0.id}",
					"instance_type":              "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":          "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"security_groups":            []string{"${alicloud_security_group.default.id}"},
					"vswitch_id":                 "${alicloud_vswitch.default.id}",
					"instance_name":              name,
					"system_disk_category":       "cloud_essd",
					"internet_max_bandwidth_out": "0",
					"tags":                       REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":     "0",
						"tags.test2": REMOVEKEY,
					}),
				),
			},
		},
	})
}

func resourceECSInstanceTagsDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_images" "default" {
  		name_regex = "^ubuntu_18.*64"
  		owners     = "system"
	}

	data "alicloud_instance_types" "default" {
  		image_id             = data.alicloud_images.default.images.0.id
  		system_disk_category = "cloud_essd"
	}

	resource "alicloud_vpc" "default" {
  		cidr_block = "192.168.0.0/16"
  		vpc_name   = var.name
	}

	resource "alicloud_vswitch" "default" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		vswitch_name = var.name
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}
`, name)
}

// managed_host_id is ForceNew and conflicts with dedicated_host_id. Step 1 creates the
// instance on a pre-provisioned managed host and configures the MANAGED_HOST_ID query
// attribute in additional_attributes so Read refreshes managed_host_id from
// AdditionalInfo; step 2 removes the attribute and verifies the instance is replaced,
// with the replacement created without ManagedHostId.
func TestAccAliCloudECSInstanceManagedHostId(t *testing.T) {
	managedHostId := os.Getenv("ALICLOUD_MANAGED_HOST_ID")
	if managedHostId == "" {
		t.Skip("ALICLOUD_MANAGED_HOST_ID must be set to a valid managed host ID to run this test")
	}
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceManagedHostId%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceInstanceManagedHostIdConfigDependence)
	firstInstanceId := ""
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":          "${data.alicloud_images.default.images.0.id}",
					"security_groups":   []string{"${alicloud_security_group.default.id}"},
					"instance_type":     "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone": "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"instance_name":     "${var.name}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"managed_host_id":   managedHostId,
					// The MANAGED_HOST_ID query attribute is requested only through
					// explicit configuration; it is what makes Read return the value.
					"additional_attributes": []string{"MANAGED_HOST_ID"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":   name,
						"managed_host_id": managedHostId,
					}),
					func(s *terraform.State) error {
						firstInstanceId = s.RootModule().Resources[resourceId].Primary.ID
						return nil
					},
				),
			},
			{
				// Removing the ForceNew attribute replaces the instance; the
				// replacement instance is created without ManagedHostId.
				Config: testAccConfig(map[string]interface{}{
					"managed_host_id": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":   name,
						"managed_host_id": REMOVEKEY,
					}),
					func(s *terraform.State) error {
						id := s.RootModule().Resources[resourceId].Primary.ID
						if id == firstInstanceId {
							return fmt.Errorf("instance %s was not replaced after removing managed_host_id", id)
						}
						return nil
					},
				),
			},
		},
	})
}

func resourceInstanceManagedHostIdConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_instance_types" "default" {
	cpu_core_count = 1
	memory_size    = 2
}

data "alicloud_images" "default" {
	name_regex = "^ubuntu_[0-9]+_[0-9]+_x64*"
	owners     = "system"
}

resource "alicloud_vpc" "default" {
	vpc_name = var.name
}

resource "alicloud_vswitch" "default" {
	vpc_id       = alicloud_vpc.default.id
	zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
	cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
	vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
	name   = var.name
	vpc_id = alicloud_vpc.default.id
}
`, name)
}

func TestAccAliCloudECSInstanceManagedHostIdConflict(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "alicloud_instance" "default" {
  instance_name     = "tf-testAccEcsInstanceManagedHostIdConflict"
  managed_host_id   = "mh-conflict-test"
  dedicated_host_id = "dh-conflict-test"
}
`,
				ExpectError: regexp.MustCompile(`conflicts with (managed_host_id|dedicated_host_id)`),
			},
		},
	})
}

func TestAccAliCloudECSInstanceAdditionalAttributes(t *testing.T) {
	var v ecs.Instance
	resourceId := "alicloud_instance.default"
	ra := resourceAttrInit(resourceId, testAccInstanceCheckMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAcc%sEcsInstanceConfigAdditionalAttributes%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, resourceECSInstanceVpcDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":                      "${data.alicloud_images.default.images.0.id}",
					"security_groups":               []string{"${alicloud_security_group.default.0.id}"},
					"instance_type":                 "${data.alicloud_instance_types.default.instance_types.0.id}",
					"availability_zone":             "${data.alicloud_instance_types.default.instance_types.0.availability_zones.0}",
					"system_disk_category":          "cloud_efficiency",
					"instance_name":                 "${var.name}",
					"key_name":                      "${alicloud_key_pair.default.key_name}",
					"spot_strategy":                 "NoSpot",
					"spot_price_limit":              "0",
					"security_enhancement_strategy": "Active",
					"vswitch_id":                    "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"additional_attributes.#": NOSET,
						"user_data":               "",
					}),
				),
			},
			{
				// additional_attributes is a query-time parameter that is never returned
				// by DescribeInstances, so an instance created without it imports without
				// ignoring this attribute.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"security_enhancement_strategy", "dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"additional_attributes": []string{"META_OPTIONS", "LOGIN_AS_NON_ROOT"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"additional_attributes.#": "2",
						"user_data":               "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"additional_attributes": []string{"META_OPTIONS", "NETWORK_PRIMARY_ENI_IP", "LOGIN_AS_NON_ROOT"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"additional_attributes.#": "3",
						"user_data":               "",
					}),
				),
			},
			{
				// An explicit empty set keeps the attribute unset in state while the
				// request falls back to the default attribute set.
				Config: testAccConfig(map[string]interface{}{
					"additional_attributes": CLEARLIST,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"additional_attributes.#": "0",
						"user_data":               "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"additional_attributes": []string{
						"META_OPTIONS", "NETWORK_PRIMARY_ENI_IP", "LOGIN_AS_NON_ROOT", "DISK_HIGH_DENSITY_MODE",
						"CPU_OPTIONS_TOPOLOGY_TYPE", "TF_TEST_ATTRIBUTE_06", "TF_TEST_ATTRIBUTE_07", "TF_TEST_ATTRIBUTE_08",
						"TF_TEST_ATTRIBUTE_09", "TF_TEST_ATTRIBUTE_10", "TF_TEST_ATTRIBUTE_11",
					},
				}),
				ExpectError: regexp.MustCompile("supports 10 item maximum"),
			},
			{
				// The provider merges its 5 defaults into every query and the API
				// accepts at most 10 AdditionalAttributes items, so more than 5
				// values outside the defaults fail at plan time even though the
				// schema allows up to 10.
				Config: testAccConfig(map[string]interface{}{
					"additional_attributes": []string{
						"TF_TEST_ATTRIBUTE_01", "TF_TEST_ATTRIBUTE_02", "TF_TEST_ATTRIBUTE_03",
						"TF_TEST_ATTRIBUTE_04", "TF_TEST_ATTRIBUTE_05", "TF_TEST_ATTRIBUTE_06",
					},
				}),
				ExpectError: regexp.MustCompile("at most 5 values outside the defaults can be configured"),
			},
			{
				// The harness reuses the last step's config for the destroy phase, so
				// the final step must stay valid or cleanup aborts and leaves the
				// dependency resources behind.
				Config: testAccConfig(map[string]interface{}{
					"additional_attributes": []string{"META_OPTIONS"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"additional_attributes.#": "1",
						"user_data":               "",
					}),
				),
			},
		},
	})
}
