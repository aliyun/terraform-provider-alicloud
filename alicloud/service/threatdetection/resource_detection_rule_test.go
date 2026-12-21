package threatdetection_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionDetectionRule_basic(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_detection_rule.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckDetectionRuleDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccDetectionRuleBasicMinimum(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_template_id", "base64_encoded_cmdline"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_template_version", "v1.0.0"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_status", "disabled"),
					resource.TestCheckResourceAttr(resourceId, "detection_expression_type", "sql"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_threshold_count"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_threshold_group"),
					resource.TestCheckNoResourceAttr(resourceId, "detection_rule_description"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_type_mapping"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_level_mapping"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_att_ck_mapping"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleBasicEnabled(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_template_id", "base64_encoded_cmdline"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_template_version", "v1.0.0"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_status", "enabled"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_period", "5m"),
					resource.TestCheckResourceAttrSet(resourceId, "alert_threshold_count"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleBasicEnabledStatusOmittedUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_name", name+"更新"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_status", "enabled"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_description", "启用状态省略时的更新"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_period", "10m"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleBasicEnabledUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_name", name+"update"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_status", "enabled"),
					resource.TestCheckNoResourceAttr(resourceId, "detection_rule_description"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_period", "10m"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleBasicTesting(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_status", "testing"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_description", "testing before omitted status"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleBasicTestingStatusOmittedUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_status", "testing"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_description", "testing update with omitted status"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_period", "15m"),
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

func TestAccAliCloudThreatDetectionDetectionRule_complete(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_threat_detection_detection_rule.default"
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckDetectionRuleDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccDetectionRuleComplete(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_description", "tf-testacc detection rule"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_type", "custom"),
					resource.TestCheckResourceAttr(resourceId, "detection_expression_type", "sql"),
					resource.TestCheckResourceAttr(resourceId, "alert_type", "WebShell"),
					resource.TestCheckResourceAttr(resourceId, "alert_level", "4"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_period", "5m"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_count", "10"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_group", "[\"alert_type\",\"ip\"]"),
					resource.TestCheckResourceAttr(resourceId, "alert_type_mapping", "tf-testacc-type"),
					resource.TestCheckResourceAttr(resourceId, "alert_level_mapping", "4"),
					resource.TestCheckResourceAttr(resourceId, "alert_att_ck_mapping", "tf-testacc-attck"),
					resource.TestCheckResourceAttr(resourceId, "schedule_max_retries", "3"),
					resource.TestCheckResourceAttr(resourceId, "schedule_max_timeout", "60"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleCompleteUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckNoResourceAttr(resourceId, "detection_rule_description"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_status", "disabled"),
					resource.TestCheckResourceAttr(resourceId, "detection_expression_type", "playbook"),
					resource.TestCheckResourceAttr(resourceId, "alert_type", "Other"),
					resource.TestCheckResourceAttr(resourceId, "alert_level", "3"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_period", "10m"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_count", "20"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_group", "[\"alert_type\"]"),
					resource.TestCheckResourceAttr(resourceId, "alert_type_mapping", "tf-testacc-type-v2"),
					resource.TestCheckResourceAttr(resourceId, "alert_level_mapping", "3"),
					resource.TestCheckResourceAttr(resourceId, "alert_att_ck_mapping", "tf-testacc-attck-v2"),
					resource.TestCheckResourceAttr(resourceId, "schedule_max_retries", "5"),
					resource.TestCheckResourceAttr(resourceId, "schedule_max_timeout", "120"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleCompleteOptionalRemoved(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckNoResourceAttr(resourceId, "detection_rule_description"),
					resource.TestCheckResourceAttr(resourceId, "detection_expression_type", "sql"),
					resource.TestCheckResourceAttr(resourceId, "alert_type", "Other"),
					resource.TestCheckResourceAttr(resourceId, "alert_level", "3"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_type_mapping"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_level_mapping"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_att_ck_mapping"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_period", "10m"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleCompleteComputedDefaults(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckNoResourceAttr(resourceId, "detection_rule_description"),
					resource.TestCheckResourceAttr(resourceId, "detection_expression_type", "sql"),
					resource.TestCheckResourceAttr(resourceId, "alert_type", "Other"),
					resource.TestCheckResourceAttr(resourceId, "alert_level", "3"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_type_mapping"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_level_mapping"),
					resource.TestCheckNoResourceAttr(resourceId, "alert_att_ck_mapping"),
					resource.TestCheckResourceAttrSet(resourceId, "detection_rule_status"),
					resource.TestCheckResourceAttrSet(resourceId, "detection_expression_type"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_count", "20"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_group", "[\"alert_type\"]"),
					resource.TestCheckResourceAttr(resourceId, "schedule_max_retries", "5"),
					resource.TestCheckResourceAttr(resourceId, "schedule_max_timeout", "120"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDetectionRuleComplete(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "detection_rule_status", "disabled"),
					resource.TestCheckResourceAttr(resourceId, "detection_expression_type", "sql"),
					resource.TestCheckResourceAttr(resourceId, "alert_type", "WebShell"),
					resource.TestCheckResourceAttr(resourceId, "alert_level", "4"),
					resource.TestCheckResourceAttr(resourceId, "alert_type_mapping", "tf-testacc-type"),
					resource.TestCheckResourceAttr(resourceId, "alert_level_mapping", "4"),
					resource.TestCheckResourceAttr(resourceId, "alert_att_ck_mapping", "tf-testacc-attck"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_count", "10"),
					resource.TestCheckResourceAttr(resourceId, "alert_threshold_group", "[\"alert_type\",\"ip\"]"),
					resource.TestCheckResourceAttr(resourceId, "schedule_max_retries", "3"),
					resource.TestCheckResourceAttr(resourceId, "schedule_max_timeout", "60"),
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

func testAccCheckDetectionRuleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := threatdetection.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_detection_rule" {
			continue
		}
		rule, err := service.DetectDetectionRule(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		if rule != nil {
			return fmt.Errorf("the detection rule %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccDetectionRuleBasic(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name              = %q
  detection_rule_template_id       = "apt_shell_execution"
  detection_rule_template_version  = "v1.0.0"
  detection_rule_status            = "disabled"
  alert_type                       = "WebShell"
  alert_level                      = "4"
  alert_threshold_period           = "5m"
  alert_threshold_count            = 10
  alert_threshold_group            = "[\"alert_type\",\"ip\"]"
}
`, name)
}

func testAccDetectionRuleBasicMinimum(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name             = %q
  detection_rule_template_id      = "base64_encoded_cmdline"
  detection_rule_template_version = "v1.0.0"
  alert_threshold_period          = "5m"
}
`, name)
}

// Enabled lifecycle coverage requires a template whose EntityMappings provide NormalizationSchemaId.
func testAccDetectionRuleBasicEnabled(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name              = %q
  detection_rule_template_id       = "base64_encoded_cmdline"
  detection_rule_template_version  = "v1.0.0"
  detection_rule_status            = "enabled"
  alert_type                       = "WebShell"
  alert_level                      = "4"
  alert_threshold_period           = "5m"
  alert_threshold_count            = 10
  alert_threshold_group            = "[\"alert_type\",\"ip\"]"
}
`, name)
}

func testAccDetectionRuleBasicEnabledStatusOmittedUpdated(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name              = "%s更新"
  detection_rule_description       = "启用状态省略时的更新"
  detection_rule_template_id       = "base64_encoded_cmdline"
  detection_rule_template_version  = "v1.0.0"
  alert_type                       = "WebShell"
  alert_level                      = "4"
  alert_threshold_period           = "10m"
  alert_threshold_count            = 10
  alert_threshold_group            = "[\"alert_type\",\"ip\"]"
}
`, name)
}

func testAccDetectionRuleBasicEnabledUpdated(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name              = "%supdate"
  detection_rule_template_id       = "base64_encoded_cmdline"
  detection_rule_template_version  = "v1.0.0"
  detection_rule_status            = "enabled"
  alert_type                       = "WebShell"
  alert_level                      = "4"
  alert_threshold_period           = "10m"
  alert_threshold_count            = 10
  alert_threshold_group            = "[\"alert_type\",\"ip\"]"
}
`, name)
}

func testAccDetectionRuleBasicTesting(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name              = "%supdate"
  detection_rule_description       = "testing before omitted status"
  detection_rule_template_id       = "base64_encoded_cmdline"
  detection_rule_template_version  = "v1.0.0"
  detection_rule_status            = "testing"
  alert_type                       = "WebShell"
  alert_level                      = "4"
  alert_threshold_period           = "10m"
  alert_threshold_count            = 10
  alert_threshold_group            = "[\"alert_type\",\"ip\"]"
}
`, name)
}

func testAccDetectionRuleBasicTestingStatusOmittedUpdated(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name              = "%supdate"
  detection_rule_description       = "testing update with omitted status"
  detection_rule_template_id       = "base64_encoded_cmdline"
  detection_rule_template_version  = "v1.0.0"
  alert_type                       = "WebShell"
  alert_level                      = "4"
  alert_threshold_period           = "15m"
  alert_threshold_count            = 10
  alert_threshold_group            = "[\"alert_type\",\"ip\"]"
}
`, name)
}

func testAccDetectionRuleComplete(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name              = %q
  detection_rule_description       = "tf-testacc detection rule"
  detection_rule_template_id       = "apt_shell_execution"
  detection_rule_template_version  = "v1.0.0"
  detection_rule_status            = "disabled"
  detection_rule_type              = "custom"
  detection_expression_type        = "sql"
  alert_type                       = "WebShell"
  alert_level                      = "4"
  alert_threshold_period           = "5m"
  alert_threshold_count            = 10
  alert_threshold_group            = "[\"alert_type\",\"ip\"]"
  alert_type_mapping               = "tf-testacc-type"
  alert_level_mapping              = "4"
  alert_att_ck_mapping             = "tf-testacc-attck"
  schedule_max_retries             = 3
  schedule_max_timeout             = 60
}
`, name)
}

func testAccDetectionRuleCompleteUpdated(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name             = %q
  detection_rule_template_id      = "apt_shell_execution"
  detection_rule_template_version = "v1.0.0"
  detection_rule_status           = "disabled"
  detection_expression_type       = "playbook"
  alert_type                      = "Other"
  alert_level                     = "3"
  alert_threshold_period          = "10m"
  alert_threshold_count           = 20
  alert_threshold_group           = "[\"alert_type\"]"
  alert_type_mapping              = "tf-testacc-type-v2"
  alert_level_mapping             = "3"
  alert_att_ck_mapping            = "tf-testacc-attck-v2"
  schedule_max_retries            = 5
  schedule_max_timeout            = 120
}
`, name)
}

func testAccDetectionRuleCompleteOptionalRemoved(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name             = %q
  detection_rule_template_id      = "apt_shell_execution"
  detection_rule_template_version = "v1.0.0"
  detection_rule_status           = "disabled"
  detection_expression_type       = "sql"
  alert_threshold_period          = "10m"
  alert_threshold_count           = 20
  alert_threshold_group           = "[\"alert_type\"]"
  schedule_max_retries            = 5
  schedule_max_timeout            = 120
}
`, name)
}

func testAccDetectionRuleCompleteComputedDefaults(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name             = %q
  detection_rule_template_id      = "apt_shell_execution"
  detection_rule_template_version = "v1.0.0"
  alert_threshold_period          = "10m"
}
`, name)
}
