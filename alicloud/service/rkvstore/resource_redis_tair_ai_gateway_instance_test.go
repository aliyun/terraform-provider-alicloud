package rkvstore_test

import (
	"context"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rkvstore"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_redis_tair_ai_gateway_instance", &resource.Sweeper{
		Name: "alicloud_redis_tair_ai_gateway_instance",
		F:    testSweepRedisTairAIGatewayInstance,
	})
}

// testSweepRedisTairAIGatewayInstance deletes every Tair AI gateway instance whose instance name
// matches the test naming prefixes. The list operation declares no pagination, so the full result
// of one call is collected before deleting.
func testSweepRedisTairAIGatewayInstance(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("getting Alicloud client: %s", err)
	}
	client, ok := rawClient.(*connectivity.AliyunClient)
	if !ok {
		return fmt.Errorf("getting Alicloud client: got %T, want *connectivity.AliyunClient", rawClient)
	}
	redisService := rkvstore.NewRedisServiceV2(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	instances, err := redisService.DescribeTairAIGatewayInstances(ctx, nil)
	if err != nil {
		return fmt.Errorf("listing Redis Tair AI gateway instances: %s", err)
	}
	for _, instance := range instances {
		name, _ := instance["InstanceName"].(string)
		if !testSweepRedisTairAIGatewayMatch(name) {
			log.Printf("[INFO] Skipping Redis Tair AI gateway instance: %s", name)
			continue
		}
		instanceId, _ := instance["InstanceId"].(string)
		if instanceId == "" {
			return fmt.Errorf("listing Redis Tair AI gateway instances: %q has no string InstanceId", name)
		}
		request := map[string]interface{}{
			"InstanceId": instanceId,
			"RegionId":   client.RegionId,
		}
		if _, err := redisService.DeleteTairAIGatewayInstance(ctx, request); err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
				log.Printf("[INFO] Redis Tair AI gateway instance already removed: %s", instanceId)
				continue
			}
			return fmt.Errorf("deleting Redis Tair AI gateway instance %s: %s", instanceId, err)
		}
		if waitErr := redisService.TairAIGatewayInstanceWaitForDeleted(ctx, instanceId, 10*time.Minute); waitErr != nil {
			return fmt.Errorf("waiting for Redis Tair AI gateway instance %s to disappear: %s", instanceId, waitErr)
		}
		log.Printf("[INFO] Delete Redis Tair AI gateway instance success: %s(%s)", name, instanceId)
	}
	return nil
}

// testSweepRedisTairAIGatewayMatch covers the ACC test instance names and the documentation
// example name.
func testSweepRedisTairAIGatewayMatch(name string) bool {
	prefixes := []string{"tf-testacc", "tf-testAcc", "tf_testacc", "terraform-example"}
	lower := strings.ToLower(name)
	for _, prefix := range prefixes {
		if strings.HasPrefix(lower, strings.ToLower(prefix)) {
			return true
		}
	}
	return false
}

// TestAccAliCloudRedisTairAIGatewayInstance_basic covers the minimal deployment: a gateway bound to
// a shared VPC and vSwitch with an explicit name, then a tags change that forces a replacement.
// Every successful step is followed by an import.
func TestAccAliCloudRedisTairAIGatewayInstance_basic(t *testing.T) {
	resourceId := "alicloud_redis_tair_ai_gateway_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%d-TairAIGateway", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRedisTairAIGatewayInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRedisTairAIGatewayInstanceConfig(name, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "gateway_name", name),
					resource.TestCheckResourceAttr(resourceId, "gateway_type", "aigw.std.2"),
					resource.TestCheckResourceAttr(resourceId, "charge_type", "PostPaid"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "instance_id"),
					resource.TestCheckResourceAttrSet(resourceId, "zone_id"),
					resource.TestCheckResourceAttrSet(resourceId, "vpc_id"),
					resource.TestCheckResourceAttrSet(resourceId, "v_switch_id"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
					resource.TestCheckResourceAttr(resourceId, "status", "Normal"),
					resource.TestCheckResourceAttrSet(resourceId, "instance_name"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "connection_string"),
					resource.TestCheckResourceAttrSet(resourceId, "api_key"),
					resource.TestCheckResourceAttrSet(resourceId, "charge_type"),
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				// gateway_type is write-only: the describe response never reports it, so an
				// imported state cannot carry it back.
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"gateway_type"},
			},
			{
				// tags can only change by replacement: the Tair AI gateway model exposes no
				// in-place tag update operation.
				Config: testAccRedisTairAIGatewayInstanceConfig(name, `
  tags = {
    Created = "TF"
    For     = "Test"
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "tags.Created", "TF"),
					resource.TestCheckResourceAttr(resourceId, "tags.For", "Test"),
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				// gateway_type is write-only: the describe response never reports it, so an
				// imported state cannot carry it back.
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"gateway_type"},
			},
		},
	})
}

// TestAccAliCloudRedisTairAIGatewayInstance_complete covers the rest of the deployment surface: an
// explicit charge type, a resource group, the configurable timeouts block and an explicit dry_run,
// which keeps the write-only boolean in state after apply (the API response never reports it).
func TestAccAliCloudRedisTairAIGatewayInstance_complete(t *testing.T) {
	resourceId := "alicloud_redis_tair_ai_gateway_instance.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%d-TairAIGateway", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRedisTairAIGatewayInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRedisTairAIGatewayInstanceConfig(name, `
  dry_run = false
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.groups.0.id

  timeouts {
    create = "20m"
    delete = "20m"
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "gateway_name", name),
					resource.TestCheckResourceAttr(resourceId, "charge_type", "PostPaid"),
					resource.TestCheckResourceAttr(resourceId, "dry_run", "false"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_group_id"),
					// The timeouts block keeps the configured durations verbatim in state.
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "20m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.delete", "20m"),
					resource.TestCheckResourceAttrSet(resourceId, "connection_string"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// dry_run and gateway_type are write-only: the describe response never reports
				// them, so an imported state cannot carry them back.
				ImportStateVerifyIgnore: []string{"timeouts", "dry_run", "gateway_type"},
			},
		},
	})
}

// testAccCheckRedisTairAIGatewayInstanceDestroy accepts only the provider not-found that
// DescribeTairAIGatewayInstance constructs itself.
func testAccCheckRedisTairAIGatewayInstanceDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	redisService := rkvstore.NewRedisServiceV2(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_redis_tair_ai_gateway_instance" {
			continue
		}
		_, err := redisService.DescribeTairAIGatewayInstance(context.Background(), rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("Redis Tair AI gateway instance %s still exists", rs.Primary.ID)
		}
		if errs.IsProviderNotFound(err) {
			continue
		}
		return fmt.Errorf("describing Redis Tair AI gateway instance %s failed: %s", rs.Primary.ID, err)
	}
	return nil
}

// testAccRedisTairAIGatewayInstanceConfig renders a gateway instance in a VPC and vSwitch created
// by the test itself (the privatezone inbound endpoint pattern), so the config does not depend on
// any shared account fixture. The zone is pinned to a public-preview zone of the semantic cache
// gateway (the create is rejected with COMMODITY.INVALID_COMPONENT outside these zones), so the
// first zone returned by alicloud_kvstore_zones cannot be used. The vSwitch delete timeout is
// raised because the VPC-side release of a deleted gateway can outlast the vSwitch default retry
// window. The base config pins charge_type to PostPaid: with the billing method unset the server
// rejects the create with "Period is mandatory for this action". gateway_type is pinned to the
// metadata example specification because the server rejects the create with a MissingParameter
// error when it is not sent.
// extraAttributes is inserted verbatim into the resource block.
func testAccRedisTairAIGatewayInstanceConfig(name string, extraAttributes string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = local.zone_id
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)

  timeouts {
    delete = "40m"
  }
}

locals {
  vpc_id     = alicloud_vpc.default.id
  vswitch_id = alicloud_vswitch.default.id
  zone_id    = "cn-beijing-i"
}

data "alicloud_resource_manager_resource_groups" "default" {
}

resource "alicloud_redis_tair_ai_gateway_instance" "default" {
  gateway_name = var.name
  gateway_type = "aigw.std.2"
  charge_type  = "PostPaid"
  zone_id      = local.zone_id
  vpc_id       = local.vpc_id
  v_switch_id  = local.vswitch_id
%s
}
`, name, extraAttributes)
}
