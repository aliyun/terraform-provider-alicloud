package ess_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfcacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	scalingActivitiesDataSourceId               = "data.alicloud_ess_scaling_activities.group_a"
	scalingActivitiesSecondaryDataSource        = "data.alicloud_ess_scaling_activities.group_b"
	scalingActivitiesAllDataSourceId            = "data.alicloud_ess_scaling_activities.all"
	scalingActivitiesByIdsDataSourceId          = "data.alicloud_ess_scaling_activities.by_ids"
	scalingActivitiesByIdsReversedDataSourceId  = "data.alicloud_ess_scaling_activities.by_ids_reversed"
	scalingActivitiesByIdsUnmatchedDataSourceId = "data.alicloud_ess_scaling_activities.by_ids_unmatched"
	scalingActivitiesGroupAndIdsDataSourceId    = "data.alicloud_ess_scaling_activities.by_group_and_ids"
	scalingActivitiesGroupEmptyIdsDataSourceId  = "data.alicloud_ess_scaling_activities.by_group_empty_ids"
	scalingActivitiesByStatusDataSource         = "data.alicloud_ess_scaling_activities.by_status"
)

// testAccEssScalingActivitiesResources builds the shared dependency HCL of the
// scaling activities data source tests. Attaching ECS instances through
// alicloud_ess_attachment records one scaling activity per attach call, so the
// first group accumulates activities while the second group stays untouched.
func testAccEssScalingActivitiesResources(name string, instanceCount, attachmentCount int) string {
	attachedIds := make([]string, 0, attachmentCount)
	for index := 0; index < attachmentCount; index++ {
		attachedIds = append(attachedIds, fmt.Sprintf("alicloud_instance.default[%d].id", index))
	}
	attachment := ""
	if attachmentCount > 0 {
		attachment = fmt.Sprintf(`
resource "alicloud_ess_attachment" "default" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  instance_ids     = [%s]
  force            = true
  depends_on       = [alicloud_ess_scaling_configuration.default]
}
`, strings.Join(attachedIds, ", "))
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

data "alicloud_images" "default" {
  name_regex   = "^ubuntu"
  most_recent  = true
  owners       = "system"
  architecture = "x86_64"
}

data "alicloud_instance_types" "default" {
  availability_zone    = data.alicloud_zones.default.zones.0.id
  image_id             = data.alicloud_images.default.images.0.id
  instance_charge_type = "PostPaid"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_security_group_rule" "default" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "22/22"
  priority          = 1
  security_group_id = alicloud_security_group.default.id
  cidr_ip           = "172.16.0.0/24"
}

resource "alicloud_ess_scaling_group" "default" {
  min_size           = 0
  max_size           = 2
  scaling_group_name = var.name
  vswitch_ids        = [alicloud_vswitch.default.id]
}

resource "alicloud_ess_scaling_group" "second" {
  min_size           = 0
  max_size           = 1
  scaling_group_name = "%s-second"
  vswitch_ids        = [alicloud_vswitch.default.id]
}

resource "alicloud_ess_scaling_configuration" "default" {
  scaling_group_id  = alicloud_ess_scaling_group.default.id
  image_id          = data.alicloud_images.default.images.0.id
  instance_type     = data.alicloud_instance_types.default.instance_types.0.id
  security_group_id = alicloud_security_group.default.id
  force_delete      = true
  active            = true
  enable            = true
}

resource "alicloud_instance" "default" {
  count                      = %d
  image_id                   = data.alicloud_images.default.images.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  security_groups            = [alicloud_security_group.default.id]
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = "10"
  instance_charge_type       = "PostPaid"
  system_disk_category       = "cloud_efficiency"
  vswitch_id                 = alicloud_vswitch.default.id
  instance_name              = var.name
}
%s`, name, name, instanceCount, attachment)
}

func testAccEssScalingActivitiesEmptyConfig(name string) string {
	return testAccEssScalingActivitiesResources(name, 0, 0) + `
data "alicloud_ess_scaling_activities" "group_a" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
}

data "alicloud_ess_scaling_activities" "group_b" {
  scaling_group_id = alicloud_ess_scaling_group.second.id
}
`
}

func testAccEssScalingActivitiesFiltersConfig(name string) string {
	return testAccEssScalingActivitiesResources(name, 2, 2) + `
data "alicloud_ess_scaling_activities" "all" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  page_size        = 1
}

data "alicloud_ess_scaling_activities" "by_ids" {
  ids = [data.alicloud_ess_scaling_activities.all.ids[0]]
}

data "alicloud_ess_scaling_activities" "by_ids_reversed" {
  ids = [
    data.alicloud_ess_scaling_activities.all.ids[1],
    data.alicloud_ess_scaling_activities.all.ids[0],
    data.alicloud_ess_scaling_activities.all.ids[0],
  ]
}

data "alicloud_ess_scaling_activities" "by_ids_unmatched" {
  ids = ["asa-bp1nonexistent0000"]
}

data "alicloud_ess_scaling_activities" "by_group_and_ids" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  ids              = [data.alicloud_ess_scaling_activities.all.ids[0]]
}

data "alicloud_ess_scaling_activities" "by_group_empty_ids" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  ids              = []
}

data "alicloud_ess_scaling_activities" "by_status" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  status           = data.alicloud_ess_scaling_activities.all.activities[0].status
}

data "alicloud_ess_scaling_activities" "group_b" {
  scaling_group_id = alicloud_ess_scaling_group.second.id
}
`
}

func TestAccAliCloudEssScalingActivities_basic(t *testing.T) {
	rand := tfcacctest.RandIntRange(10000, 999999)
	name := fmt.Sprintf("tf-testacc-ess-scaling-activities-%d", rand)
	scalingGroupId := "alicloud_ess_scaling_group.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// A scaling group without any scaling activity returns an empty
				// result for both groups.
				Config: testAccEssScalingActivitiesEmptyConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(scalingActivitiesDataSourceId, "page_size", "50"),
					resource.TestCheckResourceAttrSet(scalingActivitiesDataSourceId, "id"),
					checkScalingActivitiesCount(scalingActivitiesDataSourceId, 0, 0, 0),
					checkScalingActivitiesCount(scalingActivitiesSecondaryDataSource, 0, 0, 0),
				),
			},
			{
				// Attaching the first ECS instance records a scaling activity
				// on the first group only.
				Config: testAccEssScalingActivitiesResources(name, 1, 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ess_attachment.default", "instance_ids.#", "1"),
				),
			},
			{
				// Attaching the second ECS instance records another scaling
				// activity, so the following read spans several pages with
				// page_size = 1.
				Config: testAccEssScalingActivitiesResources(name, 2, 2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ess_attachment.default", "instance_ids.#", "2"),
				),
			},
			{
				Config: testAccEssScalingActivitiesFiltersConfig(name),
				Check: resource.ComposeTestCheckFunc(
					checkScalingActivitiesConsistent(scalingActivitiesAllDataSourceId, scalingGroupId, 2),
					resource.TestCheckResourceAttr(scalingActivitiesSecondaryDataSource, "activities.#", "0"),
					resource.TestCheckResourceAttr(scalingActivitiesSecondaryDataSource, "ids.#", "0"),
					resource.TestCheckResourceAttr(scalingActivitiesSecondaryDataSource, "total_count", "0"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsDataSourceId, "activities.#", "1"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsDataSourceId, "total_count", "1"),
					resource.TestCheckResourceAttrPair(scalingActivitiesByIdsDataSourceId, "ids.0", scalingActivitiesAllDataSourceId, "ids.0"),
					resource.TestCheckResourceAttrPair(scalingActivitiesByIdsDataSourceId, "activities.0.scaling_activity_id", scalingActivitiesAllDataSourceId, "ids.0"),
					// A configured ids list is kept exactly as given: order,
					// duplicates and unmatched entries stay in state.
					resource.TestCheckResourceAttr(scalingActivitiesByIdsReversedDataSourceId, "ids.#", "3"),
					resource.TestCheckResourceAttrPair(scalingActivitiesByIdsReversedDataSourceId, "ids.0", scalingActivitiesAllDataSourceId, "ids.1"),
					resource.TestCheckResourceAttrPair(scalingActivitiesByIdsReversedDataSourceId, "ids.1", scalingActivitiesAllDataSourceId, "ids.0"),
					resource.TestCheckResourceAttrPair(scalingActivitiesByIdsReversedDataSourceId, "ids.2", scalingActivitiesAllDataSourceId, "ids.0"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsReversedDataSourceId, "activities.#", "2"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsReversedDataSourceId, "total_count", "2"),
					resource.TestCheckResourceAttrPair(scalingActivitiesByIdsReversedDataSourceId, "activities.0.scaling_activity_id", scalingActivitiesAllDataSourceId, "ids.0"),
					resource.TestCheckResourceAttrPair(scalingActivitiesByIdsReversedDataSourceId, "activities.1.scaling_activity_id", scalingActivitiesAllDataSourceId, "ids.1"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsUnmatchedDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsUnmatchedDataSourceId, "ids.0", "asa-bp1nonexistent0000"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsUnmatchedDataSourceId, "activities.#", "0"),
					resource.TestCheckResourceAttr(scalingActivitiesByIdsUnmatchedDataSourceId, "total_count", "0"),
					resource.TestCheckResourceAttr(scalingActivitiesGroupAndIdsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(scalingActivitiesGroupAndIdsDataSourceId, "activities.#", "1"),
					resource.TestCheckResourceAttrPair(scalingActivitiesGroupAndIdsDataSourceId, "activities.0.scaling_activity_id", scalingActivitiesAllDataSourceId, "ids.0"),
					resource.TestCheckResourceAttrPair(scalingActivitiesGroupAndIdsDataSourceId, "activities.0.scaling_group_id", scalingActivitiesAllDataSourceId, "activities.0.scaling_group_id"),
					// An explicit empty ids list is no ID filter: combined with
					// scaling_group_id it returns every activity of the group.
					resource.TestCheckResourceAttr(scalingActivitiesGroupEmptyIdsDataSourceId, "ids.#", "0"),
					checkScalingActivitiesEmptyIdsFilter(scalingActivitiesGroupEmptyIdsDataSourceId, scalingActivitiesAllDataSourceId),
					checkScalingActivitiesConsistent(scalingActivitiesByStatusDataSource, scalingGroupId, 1),
					checkScalingActivitiesStatusMatches(scalingActivitiesByStatusDataSource, scalingActivitiesAllDataSourceId),
					checkScalingActivitiesContainsId(scalingActivitiesByStatusDataSource, scalingActivitiesAllDataSourceId, "activities.0.scaling_activity_id"),
				),
			},
		},
	})
}

func TestAccAliCloudEssScalingActivities_missing_filter(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_ess_scaling_activities" "default" {}
`,
				ExpectError: regexp.MustCompile(`At least one of these attributes must be configured`),
			},
		},
	})
}

// TestAccAliCloudEssScalingActivities_empty_ids_without_group verifies that an
// explicit empty ids list is not accepted as the only filter: the native
// AtLeastOneOf validator sees a configured list, so the data source must reject
// the configuration itself before any cloud request is sent.
func TestAccAliCloudEssScalingActivities_empty_ids_without_group(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
data "alicloud_ess_scaling_activities" "default" {
  ids = []
}
`,
				ExpectError: regexp.MustCompile("an empty `ids` list\\s+cannot be used without `scaling_group_id`"),
			},
		},
	})
}

// checkScalingActivitiesCount verifies the activity count, the aligned ids list
// and total_count of a data source state entry.
func checkScalingActivitiesCount(name string, minActivities, wantIds, wantTotal int) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		attributes, err := scalingActivitiesAttributes(state, name)
		if err != nil {
			return err
		}
		activities, err := scalingActivitiesIntAttribute(attributes, "activities.#")
		if err != nil {
			return err
		}
		if activities < minActivities {
			return fmt.Errorf("%s returned %d scaling activities, want at least %d", name, activities, minActivities)
		}
		ids, err := scalingActivitiesIntAttribute(attributes, "ids.#")
		if err != nil {
			return err
		}
		if ids != activities {
			return fmt.Errorf("%s returned %d ids while activities.# is %d", name, ids, activities)
		}
		total, err := scalingActivitiesIntAttribute(attributes, "total_count")
		if err != nil {
			return err
		}
		if total != activities {
			return fmt.Errorf("%s total_count is %d while activities.# is %d", name, total, activities)
		}
		if wantIds >= 0 && ids != wantIds {
			return fmt.Errorf("%s returned %d ids, want %d", name, ids, wantIds)
		}
		if wantTotal >= 0 && total != wantTotal {
			return fmt.Errorf("%s total_count is %d, want %d", name, total, wantTotal)
		}
		return nil
	}
}

// checkScalingActivitiesEmptyIdsFilter verifies that a data source configured
// with an explicit empty ids list keeps the empty list in state while returning
// the same activities as the unfiltered query of the same scaling group.
func checkScalingActivitiesEmptyIdsFilter(name, allName string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		attributes, err := scalingActivitiesAttributes(state, name)
		if err != nil {
			return err
		}
		allAttributes, err := scalingActivitiesAttributes(state, allName)
		if err != nil {
			return err
		}
		ids, err := scalingActivitiesIntAttribute(attributes, "ids.#")
		if err != nil {
			return err
		}
		if ids != 0 {
			return fmt.Errorf("%s returned %d ids, want the configured empty list", name, ids)
		}
		activities, err := scalingActivitiesIntAttribute(attributes, "activities.#")
		if err != nil {
			return err
		}
		wantActivities, err := scalingActivitiesIntAttribute(allAttributes, "activities.#")
		if err != nil {
			return err
		}
		if activities != wantActivities {
			return fmt.Errorf("%s returned %d activities, want %d from %s", name, activities, wantActivities, allName)
		}
		total, err := scalingActivitiesIntAttribute(attributes, "total_count")
		if err != nil {
			return err
		}
		if total != activities {
			return fmt.Errorf("%s total_count is %d while activities.# is %d", name, total, activities)
		}
		return nil
	}
}

// checkScalingActivitiesConsistent verifies that the returned activities belong
// to the expected scaling group, that ids and activities describe the same
// records, and that the status and numeric members decode to their API types.
func checkScalingActivitiesConsistent(name, scalingGroupResource string, minActivities int) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		group, ok := state.RootModule().Resources[scalingGroupResource]
		if !ok || group.Primary == nil || group.Primary.ID == "" {
			return fmt.Errorf("%s is missing from the state", scalingGroupResource)
		}
		attributes, err := scalingActivitiesAttributes(state, name)
		if err != nil {
			return err
		}
		activities, err := scalingActivitiesIntAttribute(attributes, "activities.#")
		if err != nil {
			return err
		}
		if activities < minActivities {
			return fmt.Errorf("%s returned %d scaling activities, want at least %d", name, activities, minActivities)
		}
		previousId := ""
		for index := 0; index < activities; index++ {
			prefix := fmt.Sprintf("activities.%d.", index)
			activityId := attributes[prefix+"scaling_activity_id"]
			if activityId == "" {
				return fmt.Errorf("%s%s%s is empty", name, prefix, "scaling_activity_id")
			}
			if activityId <= previousId {
				return fmt.Errorf("%s scaling activities are not sorted by scaling_activity_id: %q after %q", name, activityId, previousId)
			}
			previousId = activityId
			if idsValue := attributes[fmt.Sprintf("ids.%d", index)]; idsValue != activityId {
				return fmt.Errorf("%s ids.%d is %q but activities.%d.scaling_activity_id is %q", name, index, idsValue, index, activityId)
			}
			if groupId := attributes[prefix+"scaling_group_id"]; groupId != group.Primary.ID {
				return fmt.Errorf("%s scaling activity %q belongs to scaling group %q, want %q", name, activityId, groupId, group.Primary.ID)
			}
			status := attributes[prefix+"status"]
			if !scalingActivityStatusValid(status) {
				return fmt.Errorf("%s scaling activity %q returned unexpected status %q", name, activityId, status)
			}
			if startTime := attributes[prefix+"start_time"]; startTime == "" {
				return fmt.Errorf("%s scaling activity %q returned an empty start_time", name, activityId)
			}
			if status == "Successful" {
				if endTime := attributes[prefix+"end_time"]; endTime == "" {
					return fmt.Errorf("%s scaling activity %q is Successful but returned an empty end_time", name, activityId)
				}
			}
			if triggerSourceType := attributes[prefix+"trigger_source_type"]; !scalingActivityTriggerSourceTypeValid(triggerSourceType) {
				return fmt.Errorf("%s scaling activity %q returned unexpected trigger_source_type %q", name, activityId, triggerSourceType)
			}
			for _, key := range []string{"progress", "scaling_instance_number", "created_capacity", "destroyed_capacity", "started_capacity", "stopped_capacity"} {
				if _, err := strconv.Atoi(attributes[prefix+key]); err != nil {
					return fmt.Errorf("%s%s%s is not an integer: %v", name, prefix, key, err)
				}
			}
		}
		return nil
	}
}

// checkScalingActivitiesStatusMatches verifies that every activity returned by
// a status filtered read carries the status reported by the unfiltered read.
func checkScalingActivitiesStatusMatches(filteredName, allName string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		filtered, err := scalingActivitiesAttributes(state, filteredName)
		if err != nil {
			return err
		}
		all, err := scalingActivitiesAttributes(state, allName)
		if err != nil {
			return err
		}
		wantStatus := all["activities.0.status"]
		if wantStatus == "" {
			return fmt.Errorf("%s activities.0.status is empty", allName)
		}
		activities, err := scalingActivitiesIntAttribute(filtered, "activities.#")
		if err != nil {
			return err
		}
		if activities < 1 {
			return fmt.Errorf("%s returned no scaling activities for status %q", filteredName, wantStatus)
		}
		for index := 0; index < activities; index++ {
			if status := filtered[fmt.Sprintf("activities.%d.status", index)]; status != wantStatus {
				return fmt.Errorf("%s activities.%d.status is %q, want %q", filteredName, index, status, wantStatus)
			}
		}
		return nil
	}
}

// checkScalingActivitiesContainsId verifies that the ids of a data source
// contain the value of one attribute of another data source.
func checkScalingActivitiesContainsId(target, source, sourceAttr string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		targetAttributes, err := scalingActivitiesAttributes(state, target)
		if err != nil {
			return err
		}
		sourceAttributes, err := scalingActivitiesAttributes(state, source)
		if err != nil {
			return err
		}
		want := sourceAttributes[sourceAttr]
		if want == "" {
			return fmt.Errorf("%s.%s is empty", source, sourceAttr)
		}
		count, err := scalingActivitiesIntAttribute(targetAttributes, "ids.#")
		if err != nil {
			return err
		}
		for index := 0; index < count; index++ {
			if targetAttributes[fmt.Sprintf("ids.%d", index)] == want {
				return nil
			}
		}
		return fmt.Errorf("%s.ids does not contain %s.%s=%q", target, source, sourceAttr, want)
	}
}

func scalingActivitiesAttributes(state *terraform.State, name string) (map[string]string, error) {
	instance, ok := state.RootModule().Resources[name]
	if !ok || instance.Primary == nil {
		return nil, fmt.Errorf("%s is missing from the state", name)
	}
	return instance.Primary.Attributes, nil
}

func scalingActivitiesIntAttribute(attributes map[string]string, key string) (int, error) {
	value, ok := attributes[key]
	if !ok {
		return 0, fmt.Errorf("%s is missing from the state", key)
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s is not an integer: %w", key, err)
	}
	return parsed, nil
}

func scalingActivityStatusValid(status string) bool {
	for _, allowed := range []string{"Successful", "Warning", "Failed", "InProgress", "Rejected"} {
		if strings.EqualFold(status, allowed) {
			return true
		}
	}
	return false
}

func scalingActivityTriggerSourceTypeValid(triggerSourceType string) bool {
	for _, allowed := range []string{"Cms", "Api", "Ess"} {
		if strings.EqualFold(triggerSourceType, allowed) {
			return true
		}
	}
	return false
}
