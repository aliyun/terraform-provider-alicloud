package ecs_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudEcsAutoSnapshotPolicyAttachment_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_auto_snapshot_policy_attachment.default"
	ra := resourceAttrInit(resourceId, AliCloudEcsAutoSnapshotPolicyAttachmentMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsAutoSnapshotPolicyAttachment")
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccAliCloudEcsAutoSnapshotPolicyAttachment%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudEcsAutoSnapshotPolicyAttachmentBasicDependence0)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_snapshot_policy_id": "${alicloud_ecs_auto_snapshot_policy.default.id}",
					"disk_id":                 "${alicloud_ecs_disk.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_snapshot_policy_id": CHECKSET,
						"disk_id":                 CHECKSET,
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

var AliCloudEcsAutoSnapshotPolicyAttachmentMap0 = map[string]string{
	"region_id": CHECKSET,
}

func AliCloudEcsAutoSnapshotPolicyAttachmentBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_zones" "default" {
  		available_resource_creation = "VSwitch"
	}

	resource "alicloud_ecs_auto_snapshot_policy" "default" {
  		name            = "var.name"
  		repeat_weekdays = ["1", "2", "3"]
  		retention_days  = 1
  		time_points     = ["1", "2", "3"]
	}

	resource "alicloud_ecs_disk" "default" {
  		zone_id = data.alicloud_zones.default.zones.0.id
  		size    = "500"
	}
`, name)
}

func TestAccAliCloudECSAutoSnapshotPolicyAttachment_multiPolicyDelete(t *testing.T) {
	resourceId := "alicloud_ecs_auto_snapshot_policy_attachment.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccAliCloudEcsAutoSnapshotPolicyAttachment%d", rand)
	var policy1ID, policy2ID, diskID string
	var prepareErr, cleanupErr error
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// The DescribeDisks-based Read can only return one of the applied
		// policies, so keep this Delete regression independent of refresh
		// drift in the multi-policy state.
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{
			Plan: resource.PlanOptions{NoRefresh: true},
		},
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudEcsAutoSnapshotPolicyAttachmentMultiPolicyConfig(name, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "auto_snapshot_policy_id"),
					resource.TestCheckResourceAttrSet(resourceId, "disk_id"),
					func(s *terraform.State) error {
						var err error
						if policy1ID, err = testAccAutoSnapshotPolicyAttachmentStateID(s, "alicloud_ecs_auto_snapshot_policy.p1"); err != nil {
							return err
						}
						if policy2ID, err = testAccAutoSnapshotPolicyAttachmentStateID(s, "alicloud_ecs_auto_snapshot_policy.p2"); err != nil {
							return err
						}
						if diskID, err = testAccAutoSnapshotPolicyAttachmentStateID(s, "alicloud_ecs_disk.default"); err != nil {
							return err
						}
						associations, err := testAccAutoSnapshotPolicyAssociations(policy1ID)
						if err != nil {
							return err
						}
						if !associations[diskID] {
							return fmt.Errorf("expected policy %s to be associated with disk %s, got %v", policy1ID, diskID, associations)
						}
						return nil
					},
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
					prepareErr = testAccPrepareAutoSnapshotPolicyMultiPolicyDisk(policy1ID, policy2ID, diskID)
				},
				Config: testAccAliCloudEcsAutoSnapshotPolicyAttachmentMultiPolicyConfig(name, false),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						if prepareErr != nil {
							return prepareErr
						}
						first, err := testAccAutoSnapshotPolicyAssociations(policy1ID)
						if err != nil {
							return err
						}
						if first[diskID] {
							return fmt.Errorf("policy %s is still associated with disk %s after deleting the attachment", policy1ID, diskID)
						}
						second, err := testAccAutoSnapshotPolicyAssociations(policy2ID)
						if err != nil {
							return err
						}
						if !second[diskID] {
							return fmt.Errorf("policy %s lost its association with disk %s while policy %s was cancelled", policy2ID, diskID, policy1ID)
						}
						return nil
					},
				),
			},
			{
				PreConfig: func() {
					cleanupErr = testAccCleanupAutoSnapshotPolicyMultiPolicyDisk(policy2ID, diskID)
				},
				Config: testAccAliCloudEcsAutoSnapshotPolicyAttachmentMultiPolicyConfig(name, false),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return cleanupErr
					},
				),
			},
		},
	})
}

func testAccAliCloudEcsAutoSnapshotPolicyAttachmentMultiPolicyConfig(name string, withAttachment bool) string {
	attachment := ""
	if withAttachment {
		attachment = `
resource "alicloud_ecs_auto_snapshot_policy_attachment" "default" {
  auto_snapshot_policy_id = alicloud_ecs_auto_snapshot_policy.p1.id
  disk_id                 = alicloud_ecs_disk.default.id
}
`
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_ecs_auto_snapshot_policy" "p1" {
  auto_snapshot_policy_name = "${var.name}-p1"
  repeat_weekdays           = ["1", "2", "3"]
  retention_days            = 1
  time_points               = ["1", "2", "3"]
}

resource "alicloud_ecs_auto_snapshot_policy" "p2" {
  auto_snapshot_policy_name = "${var.name}-p2"
  repeat_weekdays           = ["1", "2", "3"]
  retention_days            = 1
  time_points               = ["1", "2", "3"]
}

resource "alicloud_ecs_disk" "default" {
  zone_id = data.alicloud_zones.default.zones.0.id
  size    = "500"
}
%s`, name, attachment)
}

func testAccAutoSnapshotPolicyAttachmentClient() *client.AliyunClient {
	return acctest.Provider.Meta().(*client.AliyunClient)
}

func testAccAutoSnapshotPolicyAttachmentStateID(s *terraform.State, address string) (string, error) {
	rs, ok := s.RootModule().Resources[address]
	if !ok || rs.Primary == nil || rs.Primary.ID == "" {
		return "", fmt.Errorf("resource %s not found in state", address)
	}
	return rs.Primary.ID, nil
}

func testAccPrepareAutoSnapshotPolicyMultiPolicyDisk(policy1ID, policy2ID, diskID string) error {
	if err := testAccApplyAutoSnapshotPolicy(policy2ID, diskID); err != nil {
		return fmt.Errorf("applying the second auto snapshot policy failed: %w", err)
	}
	first, err := testAccAutoSnapshotPolicyAssociations(policy1ID)
	if err != nil {
		return fmt.Errorf("describing the first auto snapshot policy associations failed: %w", err)
	}
	second, err := testAccAutoSnapshotPolicyAssociations(policy2ID)
	if err != nil {
		return fmt.Errorf("describing the second auto snapshot policy associations failed: %w", err)
	}
	if !first[diskID] || !second[diskID] {
		return fmt.Errorf("expected disk %s to carry policies %s and %s before delete, got %v and %v", diskID, policy1ID, policy2ID, first, second)
	}
	return nil
}

func testAccCleanupAutoSnapshotPolicyMultiPolicyDisk(policy2ID, diskID string) error {
	if err := testAccCancelAutoSnapshotPolicy(policy2ID, diskID); err != nil {
		return fmt.Errorf("cancelling the remaining auto snapshot policy failed: %w", err)
	}
	remaining, err := testAccAutoSnapshotPolicyAssociations(policy2ID)
	if err != nil {
		return fmt.Errorf("describing the remaining auto snapshot policy associations failed: %w", err)
	}
	if remaining[diskID] {
		return fmt.Errorf("policy %s is still associated with disk %s after cleanup", policy2ID, diskID)
	}
	return nil
}

func testAccApplyAutoSnapshotPolicy(policyID, diskID string) error {
	cli := testAccAutoSnapshotPolicyAttachmentClient()
	request := map[string]interface{}{
		"autoSnapshotPolicyId": policyID,
		"diskIds":              convert.ConvertListToJsonString([]interface{}{diskID}),
		"regionId":             cli.RegionId,
	}
	_, err := cli.RpcPost("Ecs", "2014-05-26", "ApplyAutoSnapshotPolicy", map[string]interface{}{}, request, false)
	return err
}

func testAccCancelAutoSnapshotPolicy(policyID, diskID string) error {
	cli := testAccAutoSnapshotPolicyAttachmentClient()
	request := map[string]interface{}{
		"autoSnapshotPolicyId": policyID,
		"diskIds":              convert.ConvertListToJsonString([]interface{}{diskID}),
		"regionId":             cli.RegionId,
	}
	_, err := cli.RpcPost("Ecs", "2014-05-26", "CancelAutoSnapshotPolicy", map[string]interface{}{}, request, false)
	return err
}

func testAccAutoSnapshotPolicyAssociations(policyID string) (map[string]bool, error) {
	cli := testAccAutoSnapshotPolicyAttachmentClient()
	request := map[string]interface{}{
		"RegionId":             cli.RegionId,
		"AutoSnapshotPolicyId": policyID,
		"MaxResults":           100,
	}
	response, err := cli.RpcPost("Ecs", "2014-05-26", "DescribeAutoSnapshotPolicyAssociations", map[string]interface{}{}, request, false)
	if err != nil {
		return nil, err
	}
	associations := make(map[string]bool)
	container, ok := response["AutoSnapshotPolicyAssociations"].(map[string]interface{})
	if !ok {
		return associations, nil
	}
	items, ok := container["AutoSnapshotPolicyAssociation"].([]interface{})
	if !ok {
		return associations, nil
	}
	for _, item := range items {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		associations[fmt.Sprint(entry["DiskId"])] = true
	}
	return associations, nil
}
