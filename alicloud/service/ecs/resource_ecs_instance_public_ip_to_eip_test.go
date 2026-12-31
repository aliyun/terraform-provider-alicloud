package ecs_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The resource has a single user-settable attribute, so the basic case is also
// the complete one: the remaining attributes are computed and each is asserted.
func TestAccAliCloudECSInstancePublicIpToEip_basic0(t *testing.T) {
	resourceId := "alicloud_ecs_instance_public_ip_to_eip.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	name := fmt.Sprintf("tf-testacc%secsinstancepubliciptoeip%d", region, rand)
	// The addresses of the converted EIP, captured after the conversion and
	// asserted unchanged after the tainted re-creation.
	convertedIpAddress := ""
	convertedAllocationId := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// ConvertNatPublicIpToEip has no reverse API: deleting the resource only
		// removes the state record and the instance keeps its EIP address, so the
		// sweep itself has no absence to assert. The converted EIP address is
		// released by the CheckDestroy below, which runs after the destroy sweep
		// has released the instance (releasing an instance unbinds but does not
		// release its EIP address).
		CheckDestroy: testAccAliCloudECSInstancePublicIpToEipReleaseEips(&convertedAllocationId),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudECSInstancePublicIpToEipBasic0(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id", "alicloud_instance.default", "id"),
					// The conversion keeps the IP address: the EIP address of the
					// conversion is the classic public IP address the instance was
					// created with.
					resource.TestCheckResourceAttrPair(resourceId, "ip_address", "alicloud_instance.default", "public_ip"),
					resource.TestCheckResourceAttrSet(resourceId, "allocation_id"),
					testAccAliCloudECSInstancePublicIpToEipCaptureAddresses(&convertedIpAddress, &convertedAllocationId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Recreating the resource after a conversion exercises both action
				// semantics: the delete removes only the state record (the instance
				// keeps its EIP address) and the create finds the EIP address and
				// skips the conversion as already done. The IP address and the
				// allocation ID must be the same as before the re-creation; the
				// public_ip of alicloud_instance cannot be paired against here
				// because the refresh of the instance reads the classic public IP
				// address, which the conversion has already removed.
				ResourceName: resourceId,
				Taint:        []string{resourceId},
				Config:       testAccAliCloudECSInstancePublicIpToEipBasic0(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id", "alicloud_instance.default", "id"),
					testAccAliCloudECSInstancePublicIpToEipSameAddresses(&convertedIpAddress, &convertedAllocationId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Changing the create timeout is the one in-place update of this
				// resource: instance_id triggers replacement and every other attribute
				// is computed. The step exercises the read-back of Update, which must
				// return a non-empty state with the addresses of the live instance: an
				// update that removed the state instead of reporting an error would fail
				// the apply with Missing Resource State After Update.
				Config: testAccAliCloudECSInstancePublicIpToEipBasic0Timeouts(name, "15m"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id", "alicloud_instance.default", "id"),
					testAccAliCloudECSInstancePublicIpToEipSameAddresses(&convertedIpAddress, &convertedAllocationId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// ConvertNatPublicIpToEip converts a single instance, so the batch path is one
// resource instance per ECS instance. User configurations can declare the
// instances with for_each as the documentation shows; this test declares two
// named resources instead, because the test framework cannot address for_each
// instances in state checks.
func TestAccAliCloudECSInstancePublicIpToEip_batch0(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	name := fmt.Sprintf("tf-testacc%secsinstancepubliciptoeip%d", region, rand)
	// The allocation IDs of the converted EIP addresses, captured during the step
	// for the release of the CheckDestroy sweep.
	firstAllocationId := ""
	secondAllocationId := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// The converted EIP addresses are released by the CheckDestroy below,
		// which runs after the destroy sweep has released the instances.
		CheckDestroy: testAccAliCloudECSInstancePublicIpToEipReleaseEips(&firstAllocationId, &secondAllocationId),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudECSInstancePublicIpToEipBatch0(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("alicloud_ecs_instance_public_ip_to_eip.first", "id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrPair("alicloud_ecs_instance_public_ip_to_eip.first", "instance_id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrSet("alicloud_ecs_instance_public_ip_to_eip.first", "ip_address"),
					resource.TestCheckResourceAttrSet("alicloud_ecs_instance_public_ip_to_eip.first", "allocation_id"),
					testAccAliCloudECSInstancePublicIpToEipCaptureAllocationId("alicloud_ecs_instance_public_ip_to_eip.first", &firstAllocationId),
					resource.TestCheckResourceAttrPair("alicloud_ecs_instance_public_ip_to_eip.second", "id", "alicloud_instance.second", "id"),
					resource.TestCheckResourceAttrPair("alicloud_ecs_instance_public_ip_to_eip.second", "instance_id", "alicloud_instance.second", "id"),
					resource.TestCheckResourceAttrSet("alicloud_ecs_instance_public_ip_to_eip.second", "ip_address"),
					resource.TestCheckResourceAttrSet("alicloud_ecs_instance_public_ip_to_eip.second", "allocation_id"),
					testAccAliCloudECSInstancePublicIpToEipCaptureAllocationId("alicloud_ecs_instance_public_ip_to_eip.second", &secondAllocationId),
				),
			},
			{
				ResourceName:            "alicloud_ecs_instance_public_ip_to_eip.first",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				ResourceName:            "alicloud_ecs_instance_public_ip_to_eip.second",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// TestAccAliCloudECSInstancePublicIpToEip_handoff0 walks the import runbook the
// documentation requires: after the conversion, the EIP address is taken over by
// an alicloud_eip_address resource (terraform import with the allocation ID),
// the conversion resource is then removed from the configuration (its destroy is
// state-only and must not release the EIP address) and the EIP address stays
// allocated and managed while the instance is destroyed. The final sweep releases
// the EIP address through alicloud_eip_address, so no address leaks.
func TestAccAliCloudECSInstancePublicIpToEip_handoff0(t *testing.T) {
	resourceId := "alicloud_ecs_instance_public_ip_to_eip.default"
	eipId := "alicloud_eip_address.converted"
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	name := fmt.Sprintf("tf-testacc%secsinstancepubliciptoeip%d", region, rand)
	// The allocation ID of the converted EIP address, captured during the import
	// step and asserted afterwards: the same EIP address must survive the destroy
	// of the conversion resource.
	convertedAllocationId := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// The EIP address is released by the sweep through alicloud_eip_address
		// when the handover completed; when a step failed before the handover, the
		// sweep holds no alicloud_eip_address resource, so the CheckDestroy below
		// releases the converted EIP address instead. An already released
		// allocation answers NotFound, which the release helper treats as done.
		CheckDestroy: testAccAliCloudECSInstancePublicIpToEipReleaseEips(&convertedAllocationId),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudECSInstancePublicIpToEipBasic0(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "instance_id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "ip_address", "alicloud_instance.default", "public_ip"),
					resource.TestCheckResourceAttrSet(resourceId, "allocation_id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// The handover: an empty alicloud_eip_address block is declared and
				// the converted EIP address is imported with its allocation ID, so
				// alicloud_eip_address owns the address from here on. The import is
				// persisted into the test state: unlike a plain import verification
				// step, the imported resource must survive into the next steps, and
				// ImportStateVerify cannot be used because the state before this step
				// holds no alicloud_eip_address resource to compare against.
				ResourceName:       eipId,
				ImportState:        true,
				ImportStatePersist: true,
				Config:             testAccAliCloudECSInstancePublicIpToEipHandoff0(name),
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceId]
					if !ok {
						return "", fmt.Errorf("resource %s not found in the state", resourceId)
					}
					allocationId := rs.Primary.Attributes["allocation_id"]
					if allocationId == "" {
						return "", fmt.Errorf("resource %s has no allocation_id in the state", resourceId)
					}
					convertedAllocationId = allocationId
					return allocationId, nil
				},
				ImportStateCheck: func(is []*terraform.InstanceState) error {
					for _, instance := range is {
						if instance.Ephemeral.Type != "alicloud_eip_address" {
							continue
						}
						if instance.ID != convertedAllocationId {
							return fmt.Errorf("imported alicloud_eip_address has id %s, expected the allocation ID %s of the converted EIP address", instance.ID, convertedAllocationId)
						}
						if instance.Attributes["ip_address"] == "" {
							return fmt.Errorf("imported alicloud_eip_address %s reports no ip_address", instance.ID)
						}
						return nil
					}
					return fmt.Errorf("no alicloud_eip_address resource in the imported state")
				},
			},
			{
				// The conversion resource is removed from the configuration: its
				// destroy removes only the state record and must leave the EIP
				// address allocated. The imported alicloud_eip_address resource
				// refreshes against the still allocated EIP address.
				Config: testAccAliCloudECSInstancePublicIpToEipHandoff1(name),
				Check: resource.ComposeTestCheckFunc(
					testAccAliCloudECSInstancePublicIpToEipAssertEip(&convertedAllocationId),
				),
			},
			{
				// The stack is removed from the configuration while the EIP address
				// stays managed: releasing the instance unbinds but does not release
				// the EIP address, and the final sweep then releases the EIP address
				// through alicloud_eip_address.
				Config: testAccAliCloudECSInstancePublicIpToEipHandoff2(),
				Check: resource.ComposeTestCheckFunc(
					testAccAliCloudECSInstancePublicIpToEipAssertEip(&convertedAllocationId),
				),
			},
		},
	})
}

// testAccAliCloudECSInstancePublicIpToEipCaptureAddresses records the addresses
// of the converted EIP for the later steps. The later steps cannot take the
// values as arguments of TestCheckResourceAttr, because the test steps are
// built before the conversion runs and the argument would be captured as empty.
func testAccAliCloudECSInstancePublicIpToEipCaptureAddresses(ipAddress, allocationId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_ecs_instance_public_ip_to_eip.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_ecs_instance_public_ip_to_eip.default not found in the state")
		}
		*ipAddress = rs.Primary.Attributes["ip_address"]
		*allocationId = rs.Primary.Attributes["allocation_id"]
		if *ipAddress == "" || *allocationId == "" {
			return fmt.Errorf("resource alicloud_ecs_instance_public_ip_to_eip.default has no ip_address or allocation_id in the state")
		}
		return nil
	}
}

// testAccAliCloudECSInstancePublicIpToEipCaptureAllocationId records the
// allocation ID of the converted EIP of one resource of the batch case, for the
// release of the CheckDestroy sweep.
func testAccAliCloudECSInstancePublicIpToEipCaptureAllocationId(resourceName string, allocationId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in the state", resourceName)
		}
		*allocationId = rs.Primary.Attributes["allocation_id"]
		if *allocationId == "" {
			return fmt.Errorf("resource %s has no allocation_id in the state", resourceName)
		}
		return nil
	}
}

// testAccAliCloudECSInstancePublicIpToEipSameAddresses asserts that the
// re-created resource reports the same addresses: the state-only destroy keeps
// the EIP allocated and the re-creation skips the already done conversion.
func testAccAliCloudECSInstancePublicIpToEipSameAddresses(ipAddress, allocationId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_ecs_instance_public_ip_to_eip.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_ecs_instance_public_ip_to_eip.default not found in the state")
		}
		if got := rs.Primary.Attributes["ip_address"]; got != *ipAddress {
			return fmt.Errorf("ip_address changed from %q to %q after the state-only destroy and the re-creation: the converted EIP was not kept", *ipAddress, got)
		}
		if got := rs.Primary.Attributes["allocation_id"]; got != *allocationId {
			return fmt.Errorf("allocation_id changed from %q to %q after the state-only destroy and the re-creation: the converted EIP was not kept", *allocationId, got)
		}
		return nil
	}
}

// testAccAliCloudECSInstancePublicIpToEipAssertEip asserts that the EIP address
// taken over by alicloud_eip_address is still the address converted at the
// beginning of the test and still reports an IP address: neither the state-only
// destroy of the conversion resource nor the release of the instance may
// release or replace it.
func testAccAliCloudECSInstancePublicIpToEipAssertEip(allocationId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_eip_address.converted"]
		if !ok {
			return fmt.Errorf("resource alicloud_eip_address.converted not found in the state")
		}
		if rs.Primary.ID != *allocationId {
			return fmt.Errorf("alicloud_eip_address.converted has id %q, expected the converted EIP %q: the EIP address was released and re-created", rs.Primary.ID, *allocationId)
		}
		if rs.Primary.Attributes["ip_address"] == "" {
			return fmt.Errorf("alicloud_eip_address.converted %s reports no ip_address", rs.Primary.ID)
		}
		return nil
	}
}

// testAccAliCloudECSInstancePublicIpToEipReleaseEips releases the EIP addresses
// converted by the steps of a test. The resource never releases the converted
// EIP addresses (its destroy removes only the state record) and the destroy
// sweep of the instances only unbinds them, so without this CheckDestroy every
// run of the tests would leak a billed EIP address per converted instance.
// Runs after the destroy sweep has released the instances; an allocation that
// was already released (the handoff case releases the EIP address through
// alicloud_eip_address) answers NotFound, which is treated as done.
func testAccAliCloudECSInstancePublicIpToEipReleaseEips(allocationIds ...*string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*client.AliyunClient)
		for _, allocationId := range allocationIds {
			if *allocationId == "" {
				continue
			}
			err := retry.RetryContext(context.Background(), 5*time.Minute, func() *retry.RetryError {
				_, err := client.RpcPost("Vpc", "2016-04-28", "ReleaseEipAddress", nil, map[string]interface{}{
					"AllocationId": *allocationId,
					"RegionId":     client.RegionId,
				}, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"InvalidAllocationId.NotFound", "Forbidden.AllocationIdNotFound"}) {
						return nil
					}
					if errs.IsExpectedErrors(err, []string{"OperationConflict", "LastTokenProcessing", "IncorrectStatus", "SystemBusy", "ServiceUnavailable", "IncorrectEipStatus", "TaskConflict", "TaskConflict.AssociateGlobalAccelerationInstance"}) || helper.NeedRetry(err) {
						return retry.RetryableError(fmt.Errorf("releasing the converted EIP address %s: %w", *allocationId, err))
					}
					return retry.NonRetryableError(fmt.Errorf("releasing the converted EIP address %s: %w", *allocationId, err))
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	}
}

func testAccAliCloudECSInstancePublicIpToEipBasic0(name string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_ecs_instance_public_ip_to_eip" "default" {
	instance_id = alicloud_instance.default.id
}
`, testAccAliCloudECSInstancePublicIpToEipDependence0(name))
}

// testAccAliCloudECSInstancePublicIpToEipBasic0Timeouts is the basic case with a
// timeouts block: changing the create timeout is the one in-place update of this
// resource and exercises the read-back of Update.
func testAccAliCloudECSInstancePublicIpToEipBasic0Timeouts(name, create string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_ecs_instance_public_ip_to_eip" "default" {
	instance_id = alicloud_instance.default.id

	timeouts {
		create = "%[2]s"
	}
}
`, testAccAliCloudECSInstancePublicIpToEipDependence0(name), create)
}

func testAccAliCloudECSInstancePublicIpToEipBatch0(name string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_instance" "second" {
	image_id                   = data.alicloud_images.default.images.0.id
	instance_type              = data.alicloud_instance_types.default.instance_types.0.id
	security_groups            = alicloud_security_group.default.*.id
	availability_zone          = data.alicloud_zones.default.zones.0.id
	instance_charge_type       = "PostPaid"
	system_disk_category       = "cloud_essd"
	vswitch_id                 = alicloud_vswitch.default.id
	instance_name              = var.name
	internet_charge_type       = "PayByTraffic"
	internet_max_bandwidth_out = "5"
	spot_strategy              = "NoSpot"
	lifecycle {
		ignore_changes = [internet_charge_type, internet_max_bandwidth_out]
	}
}

resource "alicloud_ecs_instance_public_ip_to_eip" "first" {
	instance_id = alicloud_instance.default.id
}

resource "alicloud_ecs_instance_public_ip_to_eip" "second" {
	instance_id = alicloud_instance.second.id
}
`, testAccAliCloudECSInstancePublicIpToEipDependence0(name))
}

// testAccAliCloudECSInstancePublicIpToEipHandoff0 is the state right after the
// conversion, with the empty alicloud_eip_address resource declared for the
// imported EIP address: every attribute of alicloud_eip_address is optional and
// computed, so the imported address drifts against nothing.
func testAccAliCloudECSInstancePublicIpToEipHandoff0(name string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_eip_address" "converted" {}
`, testAccAliCloudECSInstancePublicIpToEipBasic0(name))
}

// testAccAliCloudECSInstancePublicIpToEipHandoff1 removes the conversion resource
// from the configuration after the handover; the EIP address stays managed by
// alicloud_eip_address.
func testAccAliCloudECSInstancePublicIpToEipHandoff1(name string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_eip_address" "converted" {}
`, testAccAliCloudECSInstancePublicIpToEipDependence0(name))
}

func testAccAliCloudECSInstancePublicIpToEipHandoff2() string {
	return `
resource "alicloud_eip_address" "converted" {}
`
}

// testAccAliCloudECSInstancePublicIpToEipDependence0 creates a VPC-connected
// PostPaid instance with a classic public IP address: ConvertNatPublicIpToEip
// only converts such instances.
func testAccAliCloudECSInstancePublicIpToEipDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_zones" "default" {
	available_instance_type     = data.alicloud_instance_types.default.instance_types.0.id
	available_resource_creation = "Instance"
}

data "alicloud_images" "default" {
	most_recent  = true
	owners       = "system"
	architecture = "x86_64"
	os_type      = "linux"
}

data "alicloud_instance_types" "default" {
	instance_type_family = "ecs.g7"
	sorted_by            = "CPU"
	image_id             = data.alicloud_images.default.images.0.id
	system_disk_category = "cloud_essd"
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
	security_group_name = var.name
	vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
	image_id                   = data.alicloud_images.default.images.0.id
	instance_type              = data.alicloud_instance_types.default.instance_types.0.id
	security_groups            = alicloud_security_group.default.*.id
	availability_zone          = data.alicloud_zones.default.zones.0.id
	instance_charge_type       = "PostPaid"
	system_disk_category       = "cloud_essd"
	vswitch_id                 = alicloud_vswitch.default.id
	instance_name              = var.name
	internet_charge_type       = "PayByTraffic"
	internet_max_bandwidth_out = "5"
	spot_strategy              = "NoSpot"
	# The conversion clears the public bandwidth and the charge type of the
	# instance, so the declared values are only the initial allocation.
	lifecycle {
		ignore_changes = [internet_charge_type, internet_max_bandwidth_out]
	}
}
`, name)
}
