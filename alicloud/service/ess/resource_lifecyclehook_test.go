package ess_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/ess"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	essservice "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ess"
	tfcacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAlicloudEssLifecycleHookBasic(t *testing.T) {
	rand := tfcacctest.RandIntRange(1000, 999999)
	var v ess.LifecycleHook
	resourceId := "alicloud_ess_lifecycle_hook.default"
	basicMap := map[string]string{
		"name":                  fmt.Sprintf("tf-testAccEssLifecycleHook-%d", rand),
		"lifecycle_transition":  "SCALE_OUT",
		"heartbeat_timeout":     "600",
		"notification_metadata": "helloworld",
		"default_result":        "CONTINUE",
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssLifecycleHookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEssLifecycleHook(EcsInstanceCommonTestCase, rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEssLifecycleHookUpdateLifecycleTransition(EcsInstanceCommonTestCase, rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_transition": "SCALE_IN",
					}),
				),
			},
			{
				Config: testAccEssLifecycleHookUpdateHeartbeatTimeout(EcsInstanceCommonTestCase, rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"heartbeat_timeout": "400",
					}),
				),
			},
			{
				Config: testAccEssLifecycleHookUpdateNotificationMetadata(EcsInstanceCommonTestCase, rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notification_metadata": "helloterraform",
					}),
				),
			},
			{
				Config: testAccEssLifecycleHookUpdateDefaultResultForRollback(EcsInstanceCommonTestCase, rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_result": "ROLLBACK",
					}),
				),
			},
			{
				Config: testAccEssLifecycleHookUpdateDefaultResult(EcsInstanceCommonTestCase, rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"default_result": "ABANDON",
					}),
				),
			},
			{
				Config: testAccEssLifecycleHookUpdateNotificationArn(EcsInstanceCommonTestCase, rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notification_arn": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccEssLifecycleHook(EcsInstanceCommonTestCase, rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(basicMap),
				),
			},
		},
	})
}

func testAccCheckEssLifecycleHookDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	essService := essservice.NewEssService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ess_lifecycle_hook" {
			continue
		}
		if _, err := essService.DescribeEssLifecycleHook(rs.Primary.ID); err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
		return fmt.Errorf("lifecycle hook %s still exists.", rs.Primary.ID)
	}
	return nil
}

func testAccEssLifecycleHook(common string, rand int) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}
	
	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}
	
	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		name = "${var.name}"
		lifecycle_transition = "SCALE_OUT"
		notification_metadata = "helloworld"
	}
	`, common, rand)
}
func testAccEssLifecycleHookUpdateLifecycleTransition(common string, rand int) string {
	return fmt.Sprintf(`
	%s
	
	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}
	
	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}
	
	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		name = "${var.name}"
		lifecycle_transition = "SCALE_IN"
		notification_metadata = "helloworld"
	}
	`, common, rand)
}
func testAccEssLifecycleHookUpdateHeartbeatTimeout(common string, rand int) string {
	return fmt.Sprintf(`
	%s
	
	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}
	
	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}
	
	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		name = "${var.name}"
		lifecycle_transition = "SCALE_IN"
		heartbeat_timeout = 400
		notification_metadata = "helloworld"
	}
	`, common, rand)
}
func testAccEssLifecycleHookUpdateNotificationMetadata(common string, rand int) string {
	return fmt.Sprintf(`
	%s
	
	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}
	
	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}
	
	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		name = "${var.name}"
		lifecycle_transition = "SCALE_IN"
		heartbeat_timeout = 400
		notification_metadata = "helloterraform"
	}
	`, common, rand)
}
func testAccEssLifecycleHookUpdateDefaultResult(common string, rand int) string {
	return fmt.Sprintf(`
	%s
	
	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}
	
	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}
	
	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		name = "${var.name}"
		lifecycle_transition = "SCALE_IN"
		heartbeat_timeout = 400
		notification_metadata = "helloterraform"
		default_result = "ABANDON"
	}
	`, common, rand)
}

func testAccEssLifecycleHookUpdateDefaultResultForRollback(common string, rand int) string {
	return fmt.Sprintf(`
	%s
	
	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}
	
	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}
	
	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		name = "${var.name}"
		lifecycle_transition = "SCALE_IN"
		heartbeat_timeout = 400
		notification_metadata = "helloterraform"
		default_result = "ROLLBACK"
	}
	`, common, rand)
}

func testAccEssLifecycleHookUpdateNotificationArn(common string, rand int) string {
	return fmt.Sprintf(`
	%s
	
	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}
	
	data "alicloud_regions" "default" {
		current = true
	}

	data "alicloud_account" "default" {
	}

	resource "alicloud_mns_queue" "default"{
		name="${var.name}"
	}

	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}
	
	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		name = "${var.name}"
		lifecycle_transition = "SCALE_IN"
		heartbeat_timeout = 400
		notification_metadata = "helloterraform"
		default_result = "ABANDON"
		notification_arn = "acs:mns:${data.alicloud_regions.default.regions.0.id}:${data.alicloud_account.default.id}:queue/${alicloud_mns_queue.default.name}"
	}
	`, common, rand)
}

func TestAccAliCloudEssLifecycleHook_StatusAndName(t *testing.T) {
	rand := tfcacctest.RandIntRange(1000, 999999)
	var v ess.LifecycleHook
	resourceId := "alicloud_ess_lifecycle_hook.default"
	hookName := fmt.Sprintf("tf-testAccEssLifecycleHook-%d-hook", rand)
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"lifecycle_hook_name": hookName,
		"status":              "InActive",
	})
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssLifecycleHookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEssLifecycleHookWithStatusAndName(EcsInstanceCommonTestCase, rand, "InActive"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEssLifecycleHookWithStatusAndName(EcsInstanceCommonTestCase, rand, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "InActive",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEssLifecycleHookWithStatusAndName(EcsInstanceCommonTestCase, rand, "Active"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Active",
					}),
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

func testAccEssLifecycleHookWithStatusAndName(common string, rand int, status string) string {
	statusLine := ""
	if status != "" {
		statusLine = fmt.Sprintf("status = %q", status)
	}
	return fmt.Sprintf(`
	%s

	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}

	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}

	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}

	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		lifecycle_hook_name = "${var.name}-hook"
		lifecycle_transition = "SCALE_OUT"
		%s
	}
	`, common, rand, statusLine)
}

func TestAccAliCloudEssLifecycleHook_NameConflict(t *testing.T) {
	rand := tfcacctest.RandIntRange(1000, 999999)
	var v ess.LifecycleHook
	resourceId := "alicloud_ess_lifecycle_hook.default"
	name := fmt.Sprintf("tf-testAccEssLifecycleHook-%d", rand)
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"name":                name,
		"lifecycle_hook_name": name,
	})
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	var hookId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssLifecycleHookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEssLifecycleHookWithBothNames(EcsInstanceCommonTestCase, rand, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					func(s *terraform.State) error {
						hookId = s.RootModule().Resources[resourceId].Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:      testAccEssLifecycleHookWithBothNames(EcsInstanceCommonTestCase, rand, false),
				ExpectError: regexp.MustCompile("must be the same value"),
			},
			{
				Config: testAccEssLifecycleHookWithBothNames(EcsInstanceCommonTestCase, rand, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					func(s *terraform.State) error {
						got := s.RootModule().Resources[resourceId].Primary.ID
						if got != hookId {
							return fmt.Errorf("lifecycle hook %s was replaced after the conflicting configuration was rejected: expected %s, got %s", resourceId, hookId, got)
						}
						return nil
					},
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

func testAccEssLifecycleHookWithBothNames(common string, rand int, same bool) string {
	lifecycleHookName := "${var.name}"
	if !same {
		lifecycleHookName = "${var.name}-hook"
	}
	return fmt.Sprintf(`
	%s

	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}

	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}

	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}

	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		name = "${var.name}"
		lifecycle_hook_name = %q
		lifecycle_transition = "SCALE_OUT"
	}
	`, common, rand, lifecycleHookName)
}

func TestAccAliCloudEssLifecycleHook_EmptyName(t *testing.T) {
	rand := tfcacctest.RandIntRange(1000, 999999)
	var v ess.LifecycleHook
	resourceId := "alicloud_ess_lifecycle_hook.default"
	name := fmt.Sprintf("tf-testAccEssLifecycleHook-%d", rand)
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"name": name,
	})
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	emptyAliasError := regexp.MustCompile(`expected length of lifecycle_hook_name to be in the range \(2 - 64\)`)
	var hookId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssLifecycleHookDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEssLifecycleHookNameValidation(EcsInstanceCommonTestCase, rand, `name = "${var.name}"`, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					func(s *terraform.State) error {
						hookId = s.RootModule().Resources[resourceId].Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:      testAccEssLifecycleHookNameValidation(EcsInstanceCommonTestCase, rand, "", `lifecycle_hook_name = ""`),
				ExpectError: emptyAliasError,
			},
			{
				Config:      testAccEssLifecycleHookNameValidation(EcsInstanceCommonTestCase, rand, `name = ""`, `lifecycle_hook_name = ""`),
				ExpectError: emptyAliasError,
			},
			{
				Config:      testAccEssLifecycleHookNameValidation(EcsInstanceCommonTestCase, rand, `name = "${var.name}"`, `lifecycle_hook_name = ""`),
				ExpectError: emptyAliasError,
			},
			{
				Config: testAccEssLifecycleHookNameValidation(EcsInstanceCommonTestCase, rand, `name = "${var.name}"`, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					func(s *terraform.State) error {
						got := s.RootModule().Resources[resourceId].Primary.ID
						if got != hookId {
							return fmt.Errorf("lifecycle hook %s was replaced after the empty lifecycle_hook_name configurations were rejected: expected %s, got %s", resourceId, hookId, got)
						}
						return nil
					},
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

func testAccEssLifecycleHookNameValidation(common string, rand int, nameLine, aliasLine string) string {
	return fmt.Sprintf(`
	%s

	variable "name" {
		default = "tf-testAccEssLifecycleHook-%d"
	}

	resource "alicloud_vswitch" "default2" {
		  vpc_id = "${alicloud_vpc.default.id}"
		  cidr_block = "172.16.1.0/24"
		  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
		  vswitch_name = "${var.name}"
	}

	resource "alicloud_ess_scaling_group" "default" {
		min_size = 1
		max_size = 1
		scaling_group_name = "${var.name}"
		removal_policies = ["OldestInstance", "NewestInstance"]
		vswitch_ids = ["${alicloud_vswitch.default.id}","${alicloud_vswitch.default2.id}"]
	}

	resource "alicloud_ess_lifecycle_hook" "default"{
		scaling_group_id = "${alicloud_ess_scaling_group.default.id}"
		%s
		%s
		lifecycle_transition = "SCALE_OUT"
	}
	`, common, rand, nameLine, aliasLine)
}
