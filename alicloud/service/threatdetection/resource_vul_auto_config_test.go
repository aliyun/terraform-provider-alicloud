package threatdetection_test

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const vulAutoConfigTestResourceID = "alicloud_threat_detection_vul_auto_config.default"

func testAccVulAutoConfigStartTime(offset time.Duration) string {
	return strconv.FormatInt(time.Now().Add(offset).Truncate(time.Second).UnixMilli(), 10)
}

func testAccVulAutoConfigUnalignedStartTime() string {
	ms := time.Now().Add(24 * time.Hour).UnixMilli()
	if ms%1000 == 0 {
		ms += 7
	}
	return strconv.FormatInt(ms, 10)
}

func testAccVulAutoConfigMinimalConfig(startTime, necessity string, enable int) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vul_auto_config" "default" {
  type          = "cron"
  start_time    = %s
  all_uuid      = 1
  need_snapshot = 0
  enable        = %d
  necessity     = %q
}
`, startTime, enable, necessity)
}

func testAccVulAutoConfigRuleBlock(ruleType string, names ...string) string {
	var rules strings.Builder
	for _, name := range names {
		fmt.Fprintf(&rules, `
    {
      type = %q
      name = %q
    },`, ruleType, name)
	}
	return fmt.Sprintf(`
  rules = [%s
  ]
`, rules.String())
}

func testAccVulAutoConfigRulesOnlyConfig(vulType, startTime, rulesBlock string, enable int) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vul_auto_config" "default" {
  type          = %q
  start_time    = %s
  all_uuid      = 1
  need_snapshot = 0
  enable        = %d%s
}
`, vulType, startTime, enable, rulesBlock)
}

func testAccVulAutoConfigInvalidRulesConfig(startTime string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vul_auto_config" "default" {
  type          = "cron"
  start_time    = %s
  all_uuid      = 1
  need_snapshot = 0
  enable        = 1
  necessity     = "asap"
  rules = [
    {
      type = "cve"
      name = ""
    }
  ]
}
`, startTime)
}

func testAccVulAutoConfigCompleteConfig(startTime, periodUnit, necessity, snapshotName, rulesBlock, lang string, targetStartTime, snapshotTime, targetEndTime, needSnapshot, enable int) string {
	return testAccVulAutoConfigCompleteConfigTyped("cron", 1, startTime, periodUnit, necessity, snapshotName, rulesBlock, lang, targetStartTime, snapshotTime, targetEndTime, needSnapshot, enable)
}

func testAccVulAutoConfigCompleteConfigTyped(vulType string, allUuid int, startTime, periodUnit, necessity, snapshotName, rulesBlock, lang string, targetStartTime, snapshotTime, targetEndTime, needSnapshot, enable int) string {
	var optional strings.Builder
	if periodUnit != "" {
		fmt.Fprintf(&optional, "  period_unit       = %q\n", periodUnit)
	}
	if necessity != "" {
		fmt.Fprintf(&optional, "  necessity         = %q\n", necessity)
	}
	if snapshotName != "" {
		fmt.Fprintf(&optional, "  snapshot_name     = %q\n", snapshotName)
	}
	if lang != "" {
		fmt.Fprintf(&optional, "  lang              = %q\n", lang)
	}
	var timing strings.Builder
	if targetStartTime >= 0 {
		fmt.Fprintf(&timing, "  target_start_time = %d\n", targetStartTime)
	}
	if snapshotTime >= 0 {
		fmt.Fprintf(&timing, "  snapshot_time     = %d\n", snapshotTime)
	}
	if targetEndTime >= 0 {
		fmt.Fprintf(&timing, "  target_end_time   = %d\n", targetEndTime)
	}
	return fmt.Sprintf(`
resource "alicloud_threat_detection_vul_auto_config" "default" {
  type              = %q
  start_time        = %s
  all_uuid          = %d
  need_snapshot     = %d
  enable            = %d
%s%s%s}
`, vulType, startTime, allUuid, needSnapshot, enable, timing.String(), optional.String(), rulesBlock)
}

func vulAutoConfigTestDescribe(id string) (map[string]interface{}, error) {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	response, err := client.RpcPostWithContext(context.Background(), "Sas", "2018-12-03", "DescribeAutoFixConfig", nil, map[string]interface{}{
		"ConfigId": id,
	})
	if err != nil {
		return nil, err
	}
	data, ok := response["Data"].(map[string]interface{})
	if !ok || data == nil {
		return nil, nil
	}
	if got, _ := data["ConfigId"].(string); got == "" {
		return nil, nil
	}
	return data, nil
}

func testAccCheckVulAutoConfigExists(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no VulAutoConfig ID is set")
		}
		object, err := vulAutoConfigTestDescribe(rs.Primary.ID)
		if err != nil {
			return err
		}
		if object == nil {
			return fmt.Errorf("VulAutoConfig %s does not exist", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckVulAutoConfigDestroy(s *terraform.State) error {
	// Destroy only removes the resource from the Terraform state because the
	// service has no delete operation, so the configuration must remain.
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_vul_auto_config" {
			continue
		}
		object, err := vulAutoConfigTestDescribe(rs.Primary.ID)
		if err != nil {
			return err
		}
		if object == nil {
			return fmt.Errorf("VulAutoConfig %s disappeared after destroy; destroy must only remove the Terraform state", rs.Primary.ID)
		}
	}
	return nil
}

// basic0 creates the minimal configuration with necessity, toggles enable
// through UpdateAutoFixConfigStatus and verifies import.
func TestAccAliCloudThreatDetectionVulAutoConfig_basic0(t *testing.T) {
	resourceId := vulAutoConfigTestResourceID
	startTime := testAccVulAutoConfigStartTime(24 * time.Hour)
	var configID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckVulAutoConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccVulAutoConfigMinimalConfig(startTime, "asap", 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "type", "cron"),
					resource.TestCheckResourceAttr(resourceId, "start_time", startTime),
					resource.TestCheckResourceAttr(resourceId, "all_uuid", "1"),
					resource.TestCheckResourceAttr(resourceId, "need_snapshot", "0"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
					resource.TestCheckResourceAttr(resourceId, "necessity", "asap"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
					func(s *terraform.State) error {
						configID = s.RootModule().Resources[resourceId].Primary.ID
						t.Logf("VulAutoConfig basic0 created id: %s", configID)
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
				// Only enable changes, so the provider calls
				// UpdateAutoFixConfigStatus and keeps the same configuration ID.
				Config: testAccVulAutoConfigMinimalConfig(startTime, "asap", 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "enable", "0"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[resourceId].Primary.ID; got != configID {
							return fmt.Errorf("VulAutoConfig ID changed from %s to %s after the enable-only update", configID, got)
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
			{
				Config:      testAccVulAutoConfigInvalidRulesConfig(startTime),
				ExpectError: regexp.MustCompile(`Invalid rules`),
			},
			{
				Config:      testAccVulAutoConfigMinimalConfig(testAccVulAutoConfigUnalignedStartTime(), "asap", 0),
				ExpectError: regexp.MustCompile(`Invalid start_time`),
			},
			{
				Config: testAccVulAutoConfigMinimalConfig(startTime, "asap", 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "enable", "0"),
				),
			},
		},
	})
}

// rulesOnly0 creates two ordered rules, updates their order, verifies import
// and an empty follow-up plan, then checks that omitted rules retain both values.
func TestAccAliCloudThreatDetectionVulAutoConfig_rulesOnly0(t *testing.T) {
	resourceId := vulAutoConfigTestResourceID
	startTime := testAccVulAutoConfigStartTime(24 * time.Hour)
	updatedStartTime := testAccVulAutoConfigStartTime(48 * time.Hour)
	rules := testAccVulAutoConfigRuleBlock("cve", "CVE-2021-44228", "CVE-2021-4034")
	reversedRules := testAccVulAutoConfigRuleBlock("cve", "CVE-2021-4034", "CVE-2021-44228")
	var configID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckVulAutoConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccVulAutoConfigRulesOnlyConfig("once", startTime, rules, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "type", "once"),
					resource.TestCheckResourceAttr(resourceId, "start_time", startTime),
					resource.TestCheckResourceAttr(resourceId, "all_uuid", "1"),
					resource.TestCheckResourceAttr(resourceId, "need_snapshot", "0"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-44228"),
					resource.TestCheckResourceAttr(resourceId, "rules.1.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.1.name", "CVE-2021-4034"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
					func(s *terraform.State) error {
						configID = s.RootModule().Resources[resourceId].Primary.ID
						t.Logf("VulAutoConfig rulesOnly0 created id: %s", configID)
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
				Config: testAccVulAutoConfigRulesOnlyConfig("once", startTime, rules, 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "enable", "0"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[resourceId].Primary.ID; got != configID {
							return fmt.Errorf("VulAutoConfig ID changed from %s to %s after the enable-only update", configID, got)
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
			{
				Config: testAccVulAutoConfigRulesOnlyConfig("once", startTime, reversedRules, 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-4034"),
					resource.TestCheckResourceAttr(resourceId, "rules.1.name", "CVE-2021-44228"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[resourceId].Primary.ID; got != configID {
							return fmt.Errorf("VulAutoConfig ID changed from %s to %s after reordering rules", configID, got)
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
			{
				Config:   testAccVulAutoConfigRulesOnlyConfig("once", startTime, reversedRules, 0),
				PlanOnly: true,
			},
			{
				Config: testAccVulAutoConfigRulesOnlyConfig("once", updatedStartTime, "", 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "start_time", updatedStartTime),
					resource.TestCheckResourceAttr(resourceId, "enable", "0"),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-4034"),
					resource.TestCheckResourceAttr(resourceId, "rules.1.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.1.name", "CVE-2021-44228"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[resourceId].Primary.ID; got != configID {
							return fmt.Errorf("VulAutoConfig ID changed from %s to %s after the non-selection update", configID, got)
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
			{
				Config: testAccVulAutoConfigRulesOnlyConfig("cron", updatedStartTime, "", 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "type", "cron"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
					resource.TestCheckResourceAttr(resourceId, "start_time", updatedStartTime),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-4034"),
					resource.TestCheckResourceAttr(resourceId, "rules.1.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.1.name", "CVE-2021-44228"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[resourceId].Primary.ID; got != configID {
							return fmt.Errorf("VulAutoConfig ID changed from %s to %s after the type update", configID, got)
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
			{
				Config: testAccVulAutoConfigRulesOnlyConfig("cron", updatedStartTime, "", 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "enable", "0"),
					resource.TestCheckResourceAttr(resourceId, "type", "cron"),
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

// complete0 configures every configurable attribute, updates all fields
// (including all_uuid and need_snapshot) through AddOrUpdateAutoFixConfig, verifies that
// omitted optional arguments keep their last applied values and are resent by a
// subsequent upsert, and finishes with an enable-only
// UpdateAutoFixConfigStatus disable.
func TestAccAliCloudThreatDetectionVulAutoConfig_complete0(t *testing.T) {
	resourceId := vulAutoConfigTestResourceID
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-vulautoconfig-%d", rand)
	startTime := testAccVulAutoConfigStartTime(24 * time.Hour)
	updatedStartTime := testAccVulAutoConfigStartTime(48 * time.Hour)
	rulesA := testAccVulAutoConfigRuleBlock("cve", "CVE-2021-44228")
	rulesB := testAccVulAutoConfigRuleBlock("cve", "CVE-2021-4034")
	var configID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckVulAutoConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccVulAutoConfigCompleteConfig(startTime, "week", "asap,later,nntf", name+"-a", rulesA, "zh", 1, 1, 23, 1, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "type", "cron"),
					resource.TestCheckResourceAttr(resourceId, "start_time", startTime),
					resource.TestCheckResourceAttr(resourceId, "period_unit", "week"),
					resource.TestCheckResourceAttr(resourceId, "necessity", "asap,later,nntf"),
					resource.TestCheckResourceAttr(resourceId, "target_start_time", "1"),
					resource.TestCheckResourceAttr(resourceId, "all_uuid", "1"),
					resource.TestCheckResourceAttr(resourceId, "need_snapshot", "1"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_name", name+"-a"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_time", "1"),
					resource.TestCheckResourceAttr(resourceId, "target_end_time", "23"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-44228"),
					resource.TestCheckResourceAttr(resourceId, "lang", "zh"),
					func(s *terraform.State) error {
						configID = s.RootModule().Resources[resourceId].Primary.ID
						t.Logf("VulAutoConfig complete0 created id: %s", configID)
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: testAccVulAutoConfigCompleteConfig(updatedStartTime, "day", "later", name+"-b", rulesB, "en", 2, 2, 22, 0, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "start_time", updatedStartTime),
					resource.TestCheckResourceAttr(resourceId, "period_unit", "day"),
					resource.TestCheckResourceAttr(resourceId, "necessity", "later"),
					resource.TestCheckResourceAttr(resourceId, "target_start_time", "2"),
					resource.TestCheckResourceAttr(resourceId, "need_snapshot", "0"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_name", name+"-b"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_time", "2"),
					resource.TestCheckResourceAttr(resourceId, "target_end_time", "22"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-4034"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[resourceId].Primary.ID; got != configID {
							return fmt.Errorf("VulAutoConfig ID changed from %s to %s after the update", configID, got)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Omitting necessity and snapshot_name keeps the prior state values
				// through UseStateForUnknown, so the last applied values remain.
				Config: testAccVulAutoConfigCompleteConfig(updatedStartTime, "day", "", "", rulesB, "en", 2, 2, 22, 0, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "necessity", "later"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_name", name+"-b"),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-4034"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Re-setting necessity and snapshot_name after they were omitted
				// updates them together with the execution window fields.
				Config: testAccVulAutoConfigCompleteConfig(updatedStartTime, "week", "asap,nntf", name+"-c", rulesB, "en", 3, 3, 21, 0, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "period_unit", "week"),
					resource.TestCheckResourceAttr(resourceId, "necessity", "asap,nntf"),
					resource.TestCheckResourceAttr(resourceId, "target_start_time", "3"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_name", name+"-c"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_time", "3"),
					resource.TestCheckResourceAttr(resourceId, "target_end_time", "21"),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-4034"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Omitting every Optional+Computed field keeps the prior state
				// values through UseStateForUnknown, leaving the configuration
				// unchanged; rules is still configured.
				Config: testAccVulAutoConfigCompleteConfig(updatedStartTime, "", "", "", rulesB, "en", -1, -1, -1, 0, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "period_unit", "week"),
					resource.TestCheckResourceAttr(resourceId, "necessity", "asap,nntf"),
					resource.TestCheckResourceAttr(resourceId, "target_start_time", "3"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_name", name+"-c"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_time", "3"),
					resource.TestCheckResourceAttr(resourceId, "target_end_time", "21"),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-4034"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Optional timing/selection fields stay omitted while rules stays
				// configured; changing all_uuid and need_snapshot forces a real
				// AddOrUpdateAutoFixConfig upsert that must still carry the retained
				// rules and optional values.
				Config: testAccVulAutoConfigCompleteConfigTyped("cron", 0, updatedStartTime, "", "", "", rulesB, "en", -1, -1, -1, 1, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "type", "cron"),
					resource.TestCheckResourceAttr(resourceId, "all_uuid", "0"),
					resource.TestCheckResourceAttr(resourceId, "need_snapshot", "1"),
					resource.TestCheckResourceAttr(resourceId, "enable", "1"),
					resource.TestCheckResourceAttr(resourceId, "period_unit", "week"),
					resource.TestCheckResourceAttr(resourceId, "necessity", "asap,nntf"),
					resource.TestCheckResourceAttr(resourceId, "target_start_time", "3"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_name", name+"-c"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_time", "3"),
					resource.TestCheckResourceAttr(resourceId, "target_end_time", "21"),
					resource.TestCheckResourceAttr(resourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.type", "cve"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.name", "CVE-2021-4034"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[resourceId].Primary.ID; got != configID {
							return fmt.Errorf("VulAutoConfig ID changed from %s to %s after the typed upsert", configID, got)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Only enable changes here, so the final disable calls
				// UpdateAutoFixConfigStatus; rules and omitted optional values are
				// carried from the prior state.
				Config: testAccVulAutoConfigCompleteConfigTyped("cron", 0, updatedStartTime, "", "", "", "", "", -1, -1, -1, 1, 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVulAutoConfigExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "enable", "0"),
					resource.TestCheckResourceAttr(resourceId, "type", "cron"),
					resource.TestCheckResourceAttr(resourceId, "all_uuid", "0"),
					resource.TestCheckResourceAttr(resourceId, "need_snapshot", "1"),
					resource.TestCheckResourceAttr(resourceId, "period_unit", "week"),
					resource.TestCheckResourceAttr(resourceId, "necessity", "asap,nntf"),
					resource.TestCheckResourceAttr(resourceId, "target_start_time", "3"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_name", name+"-c"),
					resource.TestCheckResourceAttr(resourceId, "snapshot_time", "3"),
					resource.TestCheckResourceAttr(resourceId, "target_end_time", "21"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[resourceId].Primary.ID; got != configID {
							return fmt.Errorf("VulAutoConfig ID changed from %s to %s after the disable update", configID, got)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}
