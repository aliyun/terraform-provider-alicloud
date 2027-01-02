package rds_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/rds"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Rds CustomDeploymentSet. >>> Resource test cases, automatically generated.
// Case DeploymentSetTest_1115 8966
func TestAccAliCloudRdsCustomDeploymentSet_basic8966(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_custom_deployment_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRdsCustomDeploymentSetMap8966)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRdsCustomDeploymentSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srdscustomdeploymentset%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRdsCustomDeploymentSetBasicDependence8966)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"on_unable_to_redeploy_failed_instance": "CancelMembershipAndStart",
					"custom_deployment_set_name":            name,
					"description":                           "2024:11:19 1010:1111:0707",
					"group_count":                           "3",
					"strategy":                              "Availability",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"on_unable_to_redeploy_failed_instance": "CancelMembershipAndStart",
						"custom_deployment_set_name":            name,
						"description":                           acctest.CHECKSET,
						"group_count":                           "3",
						"strategy":                              "Availability",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"group_count", "on_unable_to_redeploy_failed_instance", "force"},
			},
		},
	})
}

var AlicloudRdsCustomDeploymentSetMap8966 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudRdsCustomDeploymentSetBasicDependence8966(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case DeploymentSetTest 8365
func TestAccAliCloudRdsCustomDeploymentSet_basic8365(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_custom_deployment_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRdsCustomDeploymentSetMap8365)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRdsCustomDeploymentSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srdscustomdeploymentset%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRdsCustomDeploymentSetBasicDependence8365)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"on_unable_to_redeploy_failed_instance": "CancelMembershipAndStart",
					"custom_deployment_set_name":            name,
					"description":                           "2024:11:19 1010:1111:0707",
					"group_count":                           "3",
					"strategy":                              "Availability",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"on_unable_to_redeploy_failed_instance": "CancelMembershipAndStart",
						"custom_deployment_set_name":            name,
						"description":                           acctest.CHECKSET,
						"group_count":                           "3",
						"strategy":                              "Availability",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"group_count", "on_unable_to_redeploy_failed_instance", "force"},
			},
		},
	})
}

// This resource schema defines no create_time attribute, so the case only
// asserts the status attribute.
var AlicloudRdsCustomDeploymentSetMap8365 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudRdsCustomDeploymentSetBasicDependence8365(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Test Rds CustomDeploymentSet. <<< Resource test cases, automatically generated.

// Case: manage RC instance membership of the custom deployment set via
// AddRCInstancesToDeploymentSet / RemoveRCInstancesFromDeploymentSet.
func TestAccAliCloudRdsCustomDeploymentSet_rcInstanceIds(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_rds_custom_deployment_set.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRdsCustomDeploymentSetMapRcInstanceIds)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return rds.NewRdsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRdsCustomDeploymentSet")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srdscustomdeploymentset%d", acctest.DefaultRegionToTest, rand)
	var memberId string
	var secondMemberId string
	var deploymentSetId string
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRdsCustomDeploymentSetRcInstanceIdsDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AlicloudRdsCustomDeploymentSetRcInstanceIdsDependence(name),
				Check: func(*terraform.State) error {
					deploymentSetId = createRdsCustomAvailabilityGroupFixture(t, acctest.Provider.Meta().(*client.AliyunClient), name)
					return nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"custom_deployment_set_name": name,
					"description":                name,
					"deployment_set_group_no":    "1",
					"force":                      "true",
					"rc_instance_ids":            []string{"${alicloud_rds_custom.member.id}"},
				}),
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					if deploymentSetId == "" {
						return "", fmt.Errorf("AvailabilityGroup fixture ID is empty")
					}
					return deploymentSetId, nil
				},
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					for _, state := range states {
						if state.ID != deploymentSetId {
							continue
						}
						if got := state.Attributes["strategy"]; got != "AvailabilityGroup" {
							return fmt.Errorf("imported strategy = %q, want AvailabilityGroup", got)
						}
						return nil
					}
					return fmt.Errorf("deployment set %s not found in imported states", deploymentSetId)
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"custom_deployment_set_name": name,
					"description":                name,
					"deployment_set_group_no":    "1",
					"force":                      "true",
					"rc_instance_ids":            []string{"${alicloud_rds_custom.member.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"custom_deployment_set_name": name,
						"description":                name,
						"strategy":                   "AvailabilityGroup",
						"deployment_set_group_no":    "1",
						"force":                      "true",
						"rc_instance_ids.#":          "1",
					}),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "rc_instance_ids.*", "alicloud_rds_custom.member", "id"),
					captureRdsCustomDeploymentSetMemberID("alicloud_rds_custom.member", &memberId),
					captureRdsCustomDeploymentSetMemberID("alicloud_rds_custom.member2", &secondMemberId),
					checkRdsCustomDeploymentSetRemoteMembers(resourceId, "alicloud_rds_custom.member", false),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "deployment_set_group_no"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"custom_deployment_set_name": name,
					"description":                name,
					"deployment_set_group_no":    "1",
					"force":                      "true",
					"rc_instance_ids":            []string{"${alicloud_rds_custom.member2.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"custom_deployment_set_name": name,
						"rc_instance_ids.#":          "1",
					}),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "rc_instance_ids.*", "alicloud_rds_custom.member2", "id"),
					checkRdsCustomDeploymentSetMemberIDUnchanged("alicloud_rds_custom.member", &memberId),
					checkRdsCustomDeploymentSetMemberIDUnchanged("alicloud_rds_custom.member2", &secondMemberId),
					checkRdsCustomDeploymentSetRemoteMembers(resourceId, "alicloud_rds_custom.member2", false),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "deployment_set_group_no"},
			},
			{
				// Remove the member from the set.
				Config: testAccConfig(map[string]interface{}{
					"custom_deployment_set_name": name,
					"description":                name,
					"rc_instance_ids":            []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"custom_deployment_set_name": name,
						"rc_instance_ids.#":          "0",
					}),
					checkRdsCustomDeploymentSetRemoteMembers(resourceId, "", true),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "deployment_set_group_no"},
			},
			{
				// Add the member back through the update path. Delayed member
				// readback may populate deployment_set_id; the fixture must keep
				// the original member rather than replacing it.
				Config: testAccConfig(map[string]interface{}{
					"custom_deployment_set_name": name,
					"description":                name,
					"rc_instance_ids":            []string{"${alicloud_rds_custom.member.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"custom_deployment_set_name": name,
						"rc_instance_ids.#":          "1",
					}),
					resource.TestCheckTypeSetElemAttrPair(resourceId, "rc_instance_ids.*", "alicloud_rds_custom.member", "id"),
					checkRdsCustomDeploymentSetMemberIDUnchanged("alicloud_rds_custom.member", &memberId),
					checkRdsCustomDeploymentSetRemoteMembers(resourceId, "alicloud_rds_custom.member", false),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "deployment_set_group_no"},
			},
			{
				// force and deployment_set_group_no are add-call arguments; a
				// standalone change can never take effect and must be rejected
				// before any API call instead of being silently ignored. The
				// step config accumulates, so flip force (true from step 1)
				// back to false while the membership stays unchanged.
				Config: testAccConfig(map[string]interface{}{
					"custom_deployment_set_name": name,
					"description":                name,
					"force":                      "false",
					"rc_instance_ids":            []string{"${alicloud_rds_custom.member.id}"},
				}),
				ExpectError: regexp.MustCompile("only take effect when the `rc_instance_ids` membership changes"),
			},
			{
				// Same rejection for a deployment_set_group_no-only change.
				// force is restated at true so the accumulated config differs
				// from state only in deployment_set_group_no.
				Config: testAccConfig(map[string]interface{}{
					"custom_deployment_set_name": name,
					"description":                name,
					"force":                      "true",
					"deployment_set_group_no":    "2",
					"rc_instance_ids":            []string{"${alicloud_rds_custom.member.id}"},
				}),
				ExpectError: regexp.MustCompile("only take effect when the `rc_instance_ids` membership changes"),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force", "deployment_set_group_no"},
			},
		},
	})
}

var AlicloudRdsCustomDeploymentSetMapRcInstanceIds = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudRdsCustomDeploymentSetRcInstanceIdsDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

variable "instance_type" {
	default = "mysql.x2.large.9cm"
}

// RDS Custom instance availability varies by zone; pin a zone that currently
// supports the fixture instance type instead of the first zone the data source
// returns.
variable "zone_id" {
	default = "cn-beijing-i"
}

// Reuse the pre-existing network of the shared ACC account, like the other
// alicloud_rds_custom acceptance tests do. Do not create a vswitch or a
// security group here: releasing an RDS Custom instance leaves its network
// interface attached to the vswitch and the instance registered in the
// security group far longer than those resources' delete timeouts, so a
// self-created fixture network fails post-test cleanup even though the
// member instance itself is released within about a minute. Pick a vswitch
// whose VPC also has a security group, because not every VPC of the shared
// account has one.
data "alicloud_security_groups" "default" {}

data "alicloud_vswitches" "default" {
	status  = "Available"
	zone_id = var.zone_id
}

locals {
	security_group_vpcs = toset(data.alicloud_security_groups.default.groups[*].vpc_id)
	vswitch             = [for v in data.alicloud_vswitches.default.vswitches : v if contains(local.security_group_vpcs, v.vpc_id)][0]
	security_group      = [for g in data.alicloud_security_groups.default.groups : g.id if g.vpc_id == local.vswitch.vpc_id][0]
}

resource "alicloud_rds_custom" "member" {
	instance_charge_type = "PostPaid"
	amount               = 1
	zone_id              = var.zone_id
	vswitch_id           = local.vswitch.id
	auto_pay             = true
	security_group_ids   = [local.security_group]
	system_disk {
		category = "cloud_essd"
		size     = 40
	}
	data_disk {
		category          = "cloud_essd"
		performance_level = "PL0"
		size              = 40
	}
	create_mode   = "0"
	instance_type = var.instance_type
	spot_strategy = "NoSpot"
	period_unit   = "Month"
	password      = "@MY7yxqc9YXQC"
	// Destroy order removes the member from the deployment set first;
	// release the running instance forcibly afterwards, like the other
	// alicloud_rds_custom acceptance tests do.
	force = true
	timeouts {
		create = "20m"
		delete = "60m"
	}
	lifecycle {
		ignore_changes = [deployment_set_id]
	}
}

resource "alicloud_rds_custom" "member2" {
	instance_charge_type = "PostPaid"
	amount               = 1
	zone_id              = var.zone_id
	vswitch_id           = local.vswitch.id
	auto_pay             = true
	security_group_ids   = [local.security_group]
	system_disk {
		category = "cloud_essd"
		size     = 40
	}
	data_disk {
		category          = "cloud_essd"
		performance_level = "PL0"
		size              = 40
	}
	create_mode   = "0"
	instance_type = var.instance_type
	spot_strategy = "NoSpot"
	period_unit   = "Month"
	password      = "@MY7yxqc9YXQC"
	force = true
	timeouts {
		create = "20m"
		delete = "60m"
	}
	lifecycle {
		ignore_changes = [deployment_set_id]
	}
}
`, name)
}

func captureRdsCustomDeploymentSetMemberID(resourceId string, memberId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		member, ok := s.RootModule().Resources[resourceId]
		if !ok || member.Primary == nil || member.Primary.ID == "" {
			return fmt.Errorf("resource %s has no member ID", resourceId)
		}
		*memberId = member.Primary.ID
		return nil
	}
}

func checkRdsCustomDeploymentSetMemberIDUnchanged(resourceId string, memberId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		member, ok := s.RootModule().Resources[resourceId]
		if !ok || member.Primary == nil || member.Primary.ID == "" {
			return fmt.Errorf("resource %s has no member ID", resourceId)
		}
		if *memberId == "" {
			return fmt.Errorf("resource %s has no captured member ID", resourceId)
		}
		if member.Primary.ID != *memberId {
			return fmt.Errorf("resource %s member ID changed from %s to %s", resourceId, *memberId, member.Primary.ID)
		}
		return nil
	}
}

func checkRdsCustomDeploymentSetRemoteMembers(resourceId, memberResourceId string, wantEmpty bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		expected := []string{}
		if !wantEmpty {
			if memberResourceId == "" {
				return fmt.Errorf("member resource id is required")
			}
			member, ok := s.RootModule().Resources[memberResourceId]
			if !ok || member.Primary == nil {
				return fmt.Errorf("resource %s not found in state", memberResourceId)
			}
			expected = append(expected, member.Primary.ID)
		}
		service := rds.NewRdsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		deadline := time.Now().Add(3 * time.Minute)
		var lastDeploymentSetId string
		var lastMembers []string
		var lastErr error
		for {
			object, err := service.DescribeRdsCustomDeploymentSet(rs.Primary.ID)
			if err != nil {
				lastErr = err
			} else {
				lastErr = nil
				lastDeploymentSetId, _ = object["DeploymentSetId"].(string)
				lastMembers, lastErr = rdsCustomDeploymentSetRemoteMembers(object)
				if lastErr == nil && lastDeploymentSetId == rs.Primary.ID && sameRdsCustomDeploymentSetMembers(lastMembers, expected) {
					return nil
				}
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("deployment set %s remote membership did not converge: DeploymentSetId=%q members=%v, want members=%v (last error: %v)", rs.Primary.ID, lastDeploymentSetId, lastMembers, expected, lastErr)
			}
			time.Sleep(5 * time.Second)
		}
	}
}

func rdsCustomDeploymentSetRemoteMembers(object map[string]interface{}) ([]string, error) {
	rawContainer, exists := object["InstanceIds"]
	if !exists {
		return []string{}, nil
	}
	instanceIds, ok := rawContainer.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("InstanceIds is not an object")
	}
	rawMembers, exists := instanceIds["InstanceId"]
	if !exists {
		return []string{}, nil
	}
	raw, ok := rawMembers.([]interface{})
	if !ok {
		return nil, fmt.Errorf("InstanceIds.InstanceId is not an array")
	}
	members := make([]string, 0, len(raw))
	for _, item := range raw {
		member, ok := item.(string)
		if !ok || member == "" {
			return nil, fmt.Errorf("invalid member entry %v", item)
		}
		members = append(members, member)
	}
	return members, nil
}

func sameRdsCustomDeploymentSetMembers(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	gotSorted := append([]string(nil), got...)
	wantSorted := append([]string(nil), want...)
	sort.Strings(gotSorted)
	sort.Strings(wantSorted)
	for i := range gotSorted {
		if gotSorted[i] != wantSorted[i] {
			return false
		}
	}
	return true
}

func createRdsCustomAvailabilityGroupFixture(t *testing.T, client *client.AliyunClient, name string) string {
	t.Helper()
	response, err := client.RpcPost("Rds", "2014-08-15", "CreateRCDeploymentSet", nil, map[string]interface{}{
		"RegionId":                         client.RegionId,
		"ClientToken":                      helper.BuildClientToken("CreateRCDeploymentSet"),
		"DeploymentSetName":                name,
		"Description":                      name,
		"Strategy":                         "AvailabilityGroup",
		"GroupCount":                       3,
		"OnUnableToRedeployFailedInstance": "CancelMembershipAndStart",
	}, true)
	if err != nil {
		t.Fatalf("create AvailabilityGroup deployment set fixture: %v", err)
	}
	if err := validateRdsCustomFixtureDeleteResponse(response); err != nil {
		t.Fatalf("create AvailabilityGroup deployment set fixture: %v", err)
	}
	id, ok := response["DeploymentSetId"].(string)
	if !ok || id == "" {
		t.Fatalf("AvailabilityGroup fixture returned invalid identity: %v", response)
	}
	t.Cleanup(func() {
		deleteRdsCustomAvailabilityGroupFixture(t, client, id)
	})
	return id
}

func deleteRdsCustomAvailabilityGroupFixture(t *testing.T, client *client.AliyunClient, id string) {
	t.Helper()
	service := rds.NewRdsServiceV2(client)
	object, err := service.DescribeRdsCustomDeploymentSet(id)
	if err != nil {
		if !errs.NotFoundError(err) {
			t.Errorf("read AvailabilityGroup fixture during cleanup: %v", err)
		}
		return
	}
	members, err := rdsCustomDeploymentSetRemoteMembers(object)
	if err != nil {
		t.Errorf("read AvailabilityGroup fixture members during cleanup: %v", err)
		return
	}
	for _, member := range members {
		removeDeadline := time.Now().Add(2 * time.Minute)
		for {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			response, statusCode, err := client.RpcPostWithContextStatus(ctx, "Rds", "2014-08-15", "RemoveRCInstancesFromDeploymentSet", nil, map[string]interface{}{
				"RegionId":        client.RegionId,
				"DeploymentSetId": id,
				"RCInstanceIds":   member,
			})
			cancel()
			if err == nil {
				if err := validateRdsCustomFixtureRemoveResponse(response, member, statusCode); err != nil {
					t.Errorf("remove member %s from AvailabilityGroup fixture: %v", member, err)
				}
				break
			}
			if rdsCustomFixtureErrorCode(err) == "InvalidDBInstanceName.NotFound" || rdsCustomFixtureDeploymentSetAbsentError(err) {
				break
			}
			if !rdsCustomFixtureTaskBusyError(err) || time.Now().After(removeDeadline) {
				t.Errorf("remove member %s from AvailabilityGroup fixture: %v", member, err)
				break
			}
			time.Sleep(2 * time.Second)
		}
	}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		response, err := client.RpcPost("Rds", "2014-08-15", "DeleteRCDeploymentSet", nil, map[string]interface{}{
			"RegionId":        client.RegionId,
			"DeploymentSetId": id,
		}, true)
		if err == nil {
			if err := validateRdsCustomFixtureDeleteResponse(response); err != nil {
				t.Errorf("delete AvailabilityGroup fixture: %v", err)
				return
			}
			if err := verifyRdsCustomAvailabilityGroupFixtureAbsent(service, id, deadline); err != nil {
				t.Errorf("verify AvailabilityGroup fixture absence: %v", err)
			}
			return
		}
		if rdsCustomFixtureDeploymentSetAbsentError(err) {
			if err := verifyRdsCustomAvailabilityGroupFixtureAbsent(service, id, deadline); err != nil {
				t.Errorf("verify AvailabilityGroup fixture absence: %v", err)
			}
			return
		} else if code := rdsCustomFixtureErrorCode(err); code != "DependencyViolation.NotEmpty" && !rdsCustomFixtureTaskBusyError(err) {
			t.Errorf("delete AvailabilityGroup fixture: %v", err)
			return
		}
		if time.Now().After(deadline) {
			t.Errorf("delete AvailabilityGroup fixture %s did not converge: %v", id, err)
			return
		}
		time.Sleep(5 * time.Second)
	}
}

func verifyRdsCustomAvailabilityGroupFixtureAbsent(service *rds.RdsServiceV2, id string, deadline time.Time) error {
	for {
		_, err := service.DescribeRdsCustomDeploymentSet(id)
		if errs.NotFoundError(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("AvailabilityGroup fixture %s remains after Delete", id)
		}
		time.Sleep(5 * time.Second)
	}
}

func rdsCustomFixtureErrorCode(err error) string {
	for err != nil {
		switch typed := err.(type) {
		case *tea.SDKError:
			return tea.StringValue(typed.Code)
		case *errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return ""
		}
	}
	return ""
}

func rdsCustomFixtureTaskBusyError(err error) bool {
	for err != nil {
		switch typed := err.(type) {
		case *tea.SDKError:
			return tea.IntValue(typed.StatusCode) == http.StatusForbidden && tea.StringValue(typed.Code) == "OperationDenied.IncorrectTaskStatus"
		case *errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return false
		}
	}
	return false
}

func rdsCustomFixtureDeploymentSetAbsentError(err error) bool {
	code := rdsCustomFixtureErrorCode(err)
	return code == "InvalidDeploymentSetId.NotFound" || code == "DeploymentSet.NotFound"
}

func validateRdsCustomFixtureDeleteResponse(response map[string]interface{}) error {
	for _, key := range []string{"Code", "code"} {
		if code, ok := response[key]; ok {
			normalized := strings.ToLower(fmt.Sprint(code))
			if normalized != "success" && normalized != "ok" && normalized != "200" && normalized != "0" {
				return fmt.Errorf("DeleteRCDeploymentSet returned business error code %v", code)
			}
		}
	}
	for _, key := range []string{"Success", "success"} {
		if success, ok := response[key]; ok && fmt.Sprint(success) != "true" {
			return fmt.Errorf("DeleteRCDeploymentSet returned an unsuccessful response")
		}
	}
	return nil
}

func validateRdsCustomFixtureRemoveResponse(response map[string]interface{}, member string, statusCode int) error {
	if err := validateRdsCustomFixtureDeleteResponse(response); err != nil {
		return err
	}
	rawResults, exists := response["Results"]
	if !exists || rawResults == nil {
		if statusCode == http.StatusCreated {
			return nil
		}
		return fmt.Errorf("RemoveRCInstancesFromDeploymentSet returned unverifiable Results for %s", member)
	}
	results, ok := rawResults.([]interface{})
	if !ok {
		return fmt.Errorf("RemoveRCInstancesFromDeploymentSet returned invalid Results for %s", member)
	}
	if len(results) == 0 && statusCode == http.StatusCreated {
		return nil
	}
	if len(results) != 1 {
		return fmt.Errorf("RemoveRCInstancesFromDeploymentSet returned unverifiable Results for %s", member)
	}
	result, ok := results[0].(map[string]interface{})
	if !ok || result["RCInstanceId"] != member || !strings.EqualFold(fmt.Sprint(result["Status"]), "Success") {
		return fmt.Errorf("RemoveRCInstancesFromDeploymentSet did not confirm member %s", member)
	}
	return nil
}

func TestUnitRdsCustomDeploymentSetAvailabilityGroupCleanup(t *testing.T) {
	t.Run("task-busy cleanup responses are retried within budget", func(t *testing.T) {
		describeCalls := 0
		removeCalls := 0
		deleteCalls := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "DescribeRCDeploymentSets":
				describeCalls++
				if describeCalls == 1 {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{map[string]interface{}{"DeploymentSetId": "ds-test", "InstanceIds": map[string]interface{}{"InstanceId": []interface{}{"rc-member"}}}}}})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{}}})
			case "RemoveRCInstancesFromDeploymentSet":
				removeCalls++
				if removeCalls == 1 {
					w.WriteHeader(http.StatusForbidden)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "OperationDenied.IncorrectTaskStatus", "Message": "task busy"})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Results": []interface{}{map[string]interface{}{"RCInstanceId": "rc-member", "Status": "Success"}}})
			case "DeleteRCDeploymentSet":
				deleteCalls++
				if deleteCalls == 1 {
					w.WriteHeader(http.StatusForbidden)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "OperationDenied.IncorrectTaskStatus", "Message": "task busy"})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "delete-request"})
			default:
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		deleteRdsCustomAvailabilityGroupFixture(t, client, "ds-test")
		if removeCalls != 2 || deleteCalls != 2 || describeCalls < 2 {
			t.Fatalf("cleanup calls: describe=%d remove=%d delete=%d, want task-busy retries", describeCalls, removeCalls, deleteCalls)
		}
	})
	t.Run("business error is rejected", func(t *testing.T) {
		for _, response := range []map[string]interface{}{
			{"Code": "InternalError", "Message": ""},
			{"Success": false, "Message": ""},
		} {
			if err := validateRdsCustomFixtureDeleteResponse(response); err == nil {
				t.Fatalf("expected business error rejection for %v", response)
			}
		}
	})
	t.Run("success requires final exact absence", func(t *testing.T) {
		describeCalls := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "DescribeRCDeploymentSets":
				describeCalls++
				if describeCalls == 1 {
					body := map[string]interface{}{
						"DeploymentSets": map[string]interface{}{
							"DeploymentSet": []interface{}{
								map[string]interface{}{
									"DeploymentSetId": "ds-test",
									"InstanceIds":     map[string]interface{}{"InstanceId": []interface{}{}},
								},
							},
						},
					}
					_ = json.NewEncoder(w).Encode(body)
					return
				}
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "DeploymentSet.NotFound", "Message": "absent"})
			case "DeleteRCDeploymentSet":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "delete-request"})
			default:
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		deleteRdsCustomAvailabilityGroupFixture(t, client, "ds-test")
		if describeCalls < 2 {
			t.Fatalf("expected final absence readback, got %d Describe calls", describeCalls)
		}
	})
	t.Run("omitted member keys still delete the empty fixture", func(t *testing.T) {
		for _, entry := range []map[string]interface{}{
			{"DeploymentSetId": "ds-test"},
			{"DeploymentSetId": "ds-test", "InstanceIds": map[string]interface{}{}},
		} {
			describeCalls := 0
			deleteCalls := 0
			client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "DescribeRCDeploymentSets":
					describeCalls++
					if describeCalls == 1 {
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{entry}}})
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{}}})
				case "DeleteRCDeploymentSet":
					deleteCalls++
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "delete-request"})
				default:
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			deleteRdsCustomAvailabilityGroupFixture(t, client, "ds-test")
			if deleteCalls != 1 {
				t.Fatalf("empty fixture delete calls = %d, want 1", deleteCalls)
			}
		}
	})
	t.Run("201 empty removal still deletes the fixture", func(t *testing.T) {
		describeCalls := 0
		removeCalls := 0
		deleteCalls := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "DescribeRCDeploymentSets":
				describeCalls++
				if describeCalls == 1 {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{map[string]interface{}{"DeploymentSetId": "ds-test", "InstanceIds": map[string]interface{}{"InstanceId": []interface{}{"rc-member"}}}}}})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{}}})
			case "RemoveRCInstancesFromDeploymentSet":
				removeCalls++
				w.WriteHeader(http.StatusCreated)
			case "DeleteRCDeploymentSet":
				deleteCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "delete-request"})
			default:
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		deleteRdsCustomAvailabilityGroupFixture(t, client, "ds-test")
		if removeCalls != 1 || deleteCalls != 1 {
			t.Fatalf("cleanup calls: remove=%d delete=%d, want 1 each", removeCalls, deleteCalls)
		}
	})
	t.Run("deployment set absence still proves final cleanup", func(t *testing.T) {
		describeCalls := 0
		removeCalls := 0
		deleteCalls := 0
		client := rdsAccountTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "DescribeRCDeploymentSets":
				describeCalls++
				if describeCalls == 1 {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{map[string]interface{}{"DeploymentSetId": "ds-test", "InstanceIds": map[string]interface{}{"InstanceId": []interface{}{"rc-member"}}}}}})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"DeploymentSets": map[string]interface{}{"DeploymentSet": []interface{}{}}})
			case "RemoveRCInstancesFromDeploymentSet":
				removeCalls++
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidDeploymentSetId.NotFound", "Message": "absent"})
			case "DeleteRCDeploymentSet":
				deleteCalls++
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidDeploymentSetId.NotFound", "Message": "absent"})
			default:
				w.WriteHeader(http.StatusBadRequest)
			}
		})
		deleteRdsCustomAvailabilityGroupFixture(t, client, "ds-test")
		if removeCalls != 1 || deleteCalls != 1 || describeCalls < 2 {
			t.Fatalf("cleanup calls: describe=%d remove=%d delete=%d, want final absence proof", describeCalls, removeCalls, deleteCalls)
		}
	})
	t.Run("error text is not exact absence", func(t *testing.T) {
		if code := rdsCustomFixtureErrorCode(fmt.Errorf("wrapped DeploymentSet.NotFound text")); code != "" {
			t.Fatalf("unexpected absence code %q", code)
		}
		if code := rdsCustomFixtureErrorCode(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("DeploymentSet.NotFound")}); code != "Forbidden" {
			t.Fatalf("unexpected code %q", code)
		}
	})
}
