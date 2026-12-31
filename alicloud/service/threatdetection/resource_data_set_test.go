package threatdetection_test

import (
	"context"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	threatDetectionDataSetTypeName = "alicloud_threat_detection_data_set"
	threatDetectionDataSetProduct  = "cloud-siem"
	threatDetectionDataSetVersion  = "2024-12-12"
	threatDetectionDataSetLang     = "zh"
)

func TestAccAliCloudThreatDetectionDataSet_basic0(t *testing.T) {
	// Minimal legal configuration: the dataset is created empty from the field
	// list, the primary key defaults to the first field, and the description is
	// added and changed in place. Removing the optional description and the
	// explicit key keeps the service values because UpdateDataSet cannot clear
	// them. The last step replaces the dataset when the field list changes.
	resourceId := "alicloud_threat_detection_data_set.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondataset%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)
	t.Setenv("DEBUG", "terraform")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataSetBasic(name, "", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_name", name),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "ip"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.0", "ip"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.1", "type"),
					resource.TestCheckResourceAttr(resourceId, "data_set_type", "custom"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
					testAccCheckThreatDetectionDataSetAttrBlank(resourceId, "data_set_description"),
					testAccCheckThreatDetectionDataSetAttrBlank(resourceId, "data_set_file_name"),
					testAccCheckThreatDetectionDataSetAttrBlank(resourceId, "data_set_status"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccAliCloudThreatDetectionDataSetBasic(name, "created by terraform", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_description", "created by terraform"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "ip"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccAliCloudThreatDetectionDataSetBasic(name, "updated by terraform", "ip"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_description", "updated by terraform"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "ip"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Neither the explicit key nor the description is configured now.
				// The service keeps both values, and the resource must not plan a
				// replacement or an update for them.
				Config: testAccAliCloudThreatDetectionDataSetBasic(name, "", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_description", "updated by terraform"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "ip"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccAliCloudThreatDetectionDataSetBasic(name, "", "", "description"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.#", "3"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.2", "description"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// With no explicit key the first configured field is the key, so an
				// order-only change replaces the dataset and moves the key to "type".
				Config: testAccAliCloudThreatDetectionDataSetFields(name, "", "", "type", "ip", "description"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "type"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.0", "type"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.1", "ip"),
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

func TestAccAliCloudThreatDetectionDataSet_complete0(t *testing.T) {
	// Complete configuration: every configurable argument, including the explicit
	// primary key and all operation timeouts. The description is then updated in
	// place, and a later step changes only the timeouts.
	resourceId := "alicloud_threat_detection_data_set.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetc%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)
	t.Setenv("DEBUG", "terraform")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataSetComplete(name, "complete description", "10m"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_name", name),
					resource.TestCheckResourceAttr(resourceId, "data_set_description", "complete description"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "type"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.#", "3"),
					resource.TestCheckResourceAttr(resourceId, "data_set_type", "custom"),
					resource.TestCheckResourceAttrSet(resourceId, "timeouts.create"),
					resource.TestCheckResourceAttrSet(resourceId, "timeouts.update"),
					resource.TestCheckResourceAttrSet(resourceId, "timeouts.delete"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccAliCloudThreatDetectionDataSetComplete(name, "complete description updated", "10m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_description", "complete description updated"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccAliCloudThreatDetectionDataSetComplete(name, "complete description updated", "15m"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttrSet(resourceId, "timeouts.update"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// The explicit key stays "type" while an order-only change replaces
				// the dataset because the ordered field list is ForceNew.
				Config: testAccAliCloudThreatDetectionDataSetFields(name, "complete description updated", "type", "description", "type", "ip"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "type"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.0", "description"),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.1", "type"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Omitting the non-first explicit key preserves the imported value and
				// must not replace the dataset when the configuration is unchanged.
				Config: testAccAliCloudThreatDetectionDataSetFields(name, "complete description updated", "", "description", "type", "ip"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "type"),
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

func TestAccAliCloudThreatDetectionDataSet_noDescription(t *testing.T) {
	// A description that is never configured must not plan an update on every
	// refresh: the API keeps an absent description absent.
	resourceId := "alicloud_threat_detection_data_set.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetn%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataSetNoDescription(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "ip"),
					resource.TestCheckResourceAttr(resourceId, "data_set_type", "custom"),
					testAccCheckThreatDetectionDataSetAttrBlank(resourceId, "data_set_description"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccAliCloudThreatDetectionDataSetNoDescription(name),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudThreatDetectionDataSet_firstCreateUnknownField(t *testing.T) {
	// A first create may reference an attribute that is unknown at plan time and
	// resolved during apply. With an omitted key, the key is derived from the
	// resolved first field rather than failing with a framework conversion error.
	resourceId := "alicloud_threat_detection_data_set.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetf%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataSetFirstCreateUnknownField(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_names.#", "2"),
					resource.TestCheckResourceAttrPair(resourceId, "data_set_field_key_name", "alicloud_threat_detection_data_set.source", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Resolved values may fail in Framework validation or the Create guard; both reject before the RPC.
				Config:      testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, "duplicate"),
				ExpectError: regexp.MustCompile(`Duplicate List Value|duplicate field "custom"`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, "emptyElement"),
				ExpectError: regexp.MustCompile(`string length must be at least 1|data_set_field_names\[0\] must not be empty`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, "oversize"),
				ExpectError: regexp.MustCompile(`most 10 elements, got: 11|between 1 and 10 fields, got 11`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, "emptyKey"),
				ExpectError: regexp.MustCompile(`string length must be at least 1|data_set_field_key_name must not be empty`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, "emptyName"),
				ExpectError: regexp.MustCompile(`UTF-8 character count must be between 1 and 100|data_set_name must contain between 1 and 100 UTF-8 characters`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, "overlongName"),
				ExpectError: regexp.MustCompile(`UTF-8 character count must be between 1 and 100|data_set_name must contain between 1 and 100 UTF-8 characters`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, "emptyDescription"),
				ExpectError: regexp.MustCompile(`1000, got: 0|data_set_description must contain between 1 and 1000 UTF-8 characters`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, "overlongDescription"),
				ExpectError: regexp.MustCompile(`1000, got: 1001|data_set_description must contain between 1 and 1000 UTF-8 characters`),
			},
			{
				Config: testAccAliCloudThreatDetectionDataSetFirstCreateUnknownField(name),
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

func TestAccAliCloudThreatDetectionDataSet_replacementUnknown(t *testing.T) {
	// Unknown replacement names, fields and keys must be rejected before the
	// default destroy-before-create path can remove the existing dataset.
	resourceId := "alicloud_threat_detection_data_set.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetu%d", acctest.DefaultRegionToTest, rand)
	originalId := ""
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataSetFields(name, "", "", "ip", "type"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					testAccCheckThreatDetectionDataSetStableId(resourceId, &originalId),
					resource.TestCheckResourceAttr(resourceId, "data_set_field_key_name", "ip"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetUnknownReplacement(name),
				ExpectError: regexp.MustCompile(`(?s)replacement fields must be known`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetUnknownKey(name),
				ExpectError: regexp.MustCompile(`(?s)replacement primary key must be known`),
			},
			{
				Config:      testAccAliCloudThreatDetectionDataSetUnknownName(name),
				ExpectError: regexp.MustCompile(`(?s)replacement name must be known`),
			},
			{
				Config: testAccAliCloudThreatDetectionDataSetFields(name, "", "", "ip", "type"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetExists(resourceId),
					testAccCheckThreatDetectionDataSetStableId(resourceId, &originalId),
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

func TestAccAliCloudThreatDetectionDataSet_validation(t *testing.T) {
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetv%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// The primary key must be one of the configured fields. The plan is
				// rejected before any dataset is created or replaced.
				Config:      testAccAliCloudThreatDetectionDataSetValidation(name, "region"),
				ExpectError: regexp.MustCompile(`(?s)primary key is not a dataset field`),
			},
			{
				// Empty field names are rejected by the element validator.
				Config:      testAccAliCloudThreatDetectionDataSetEmptyField(name),
				ExpectError: regexp.MustCompile(`(?s)at least 1`),
			},
			{
				// The API cannot clear a description, so an explicit empty string is
				// rejected instead of producing a non-converging update.
				Config:      testAccAliCloudThreatDetectionDataSetEmptyDescription(name),
				ExpectError: regexp.MustCompile(`(?s)UTF-8 character count must be between`),
			},
		},
	})
}

func testAccAliCloudThreatDetectionDataSetBasic(name, description, keyName string, extraFields ...string) string {
	descriptionLine := ""
	if description != "" {
		descriptionLine = fmt.Sprintf("\n  data_set_description = %q", description)
	}
	keyLine := ""
	if keyName != "" {
		keyLine = fmt.Sprintf("\n  data_set_field_key_name = %q", keyName)
	}
	fields := `"ip", "type"`
	for _, field := range extraFields {
		fields += fmt.Sprintf(", %q", field)
	}
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "default" {
  data_set_name       = %q
  data_set_field_names = [%s]%s%s
}
`, name, fields, keyLine, descriptionLine)
}

func testAccAliCloudThreatDetectionDataSetValidation(name, keyName string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "default" {
  data_set_name           = %q
  data_set_field_key_name = %q
  data_set_field_names    = ["ip", "type"]
}
`, name, keyName)
}

func testAccAliCloudThreatDetectionDataSetEmptyField(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "default" {
  data_set_name           = %q
  data_set_field_key_name = "ip"
  data_set_field_names    = ["", "ip"]
}
`, name)
}

func testAccAliCloudThreatDetectionDataSetNoDescription(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "default" {
  data_set_name        = %q
  data_set_field_names = ["ip", "type"]
}
`, name)
}

func testAccAliCloudThreatDetectionDataSetEmptyDescription(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "default" {
  data_set_name        = %q
  data_set_description = ""
  data_set_field_names = ["ip", "type"]
}
`, name)
}

func testAccAliCloudThreatDetectionDataSetFields(name, description, keyName string, fields ...string) string {
	descriptionLine := ""
	if description != "" {
		descriptionLine = fmt.Sprintf("\n  data_set_description = %q", description)
	}
	keyLine := ""
	if keyName != "" {
		keyLine = fmt.Sprintf("\n  data_set_field_key_name = %q", keyName)
	}
	quoted := make([]string, 0, len(fields))
	for _, field := range fields {
		quoted = append(quoted, fmt.Sprintf("%q", field))
	}
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "default" {
  data_set_name        = %q
  data_set_field_names = [%s]%s%s
}
`, name, strings.Join(quoted, ", "), keyLine, descriptionLine)
}

func testAccAliCloudThreatDetectionDataSetUnknownReplacement(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "source" {
  data_set_name        = "%s-source"
  data_set_field_names = ["ip", "type"]
}

resource "alicloud_threat_detection_data_set" "default" {
  data_set_name           = %q
  data_set_field_key_name = "ip"
  data_set_field_names    = [alicloud_threat_detection_data_set.source.id, "type"]
}
`, name, name)
}

func testAccAliCloudThreatDetectionDataSetUnknownKey(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "source" {
  data_set_name        = "%s-source"
  data_set_field_names = ["ip", "type"]
}

resource "alicloud_threat_detection_data_set" "default" {
  data_set_name           = %q
  data_set_field_key_name = alicloud_threat_detection_data_set.source.id
  data_set_field_names    = ["ip", "type"]
}
`, name, name)
}

func testAccAliCloudThreatDetectionDataSetUnknownName(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "source" {
  data_set_name        = "%s-source"
  data_set_field_names = ["ip", "type"]
}

resource "alicloud_threat_detection_data_set" "default" {
  data_set_name           = coalesce(alicloud_threat_detection_data_set.source.data_set_file_name, "")
  data_set_field_key_name = "ip"
  data_set_field_names    = ["ip", "type"]
}
`, name)
}

func testAccAliCloudThreatDetectionDataSetFirstCreateUnknownField(name string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "source" {
  data_set_name        = "%s-source"
  data_set_field_names = ["ip", "type"]
}

resource "alicloud_threat_detection_data_set" "default" {
  data_set_name        = %q
  data_set_field_names = [alicloud_threat_detection_data_set.source.id, "type"]
}
`, name, name)
}

func testAccAliCloudThreatDetectionDataSetInvalidResolvedValues(name, scenario string) string {
	producer := "alicloud_threat_detection_data_set.source_" + scenario
	emptyValue := fmt.Sprintf(`(%s.data_set_file_name == null ? "" : %s.data_set_file_name)`, producer, producer)
	fields := `["ip", "type"]`
	switch scenario {
	case "duplicate":
		fields = fmt.Sprintf(`[%s.data_set_type, "custom"]`, producer)
	case "emptyElement":
		fields = fmt.Sprintf(`[%s, "type"]`, emptyValue)
	case "oversize":
		fields = fmt.Sprintf(`concat([%s.data_set_type], ["f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10"])`, producer)
	}
	key := `"type"`
	if scenario == "duplicate" || scenario == "oversize" {
		key = `"custom"`
	} else if scenario == "emptyKey" {
		key = emptyValue
	}
	nameExpression := fmt.Sprintf("%q", name+"-invalid")
	if scenario == "emptyName" {
		nameExpression = emptyValue
	} else if scenario == "overlongName" {
		nameExpression = fmt.Sprintf(`coalesce(%s.data_set_file_name, %q)`, producer, strings.Repeat("n", 101))
	}
	descriptionLine := ""
	if scenario == "emptyDescription" {
		descriptionLine = fmt.Sprintf("\n  data_set_description = %s", emptyValue)
	} else if scenario == "overlongDescription" {
		descriptionLine = fmt.Sprintf("\n  data_set_description = coalesce(%s.data_set_file_name, %q)", producer, strings.Repeat("d", 1001))
	}

	var producers strings.Builder
	for _, current := range []string{"duplicate", "emptyElement", "oversize", "emptyKey", "emptyName", "overlongName", "emptyDescription", "overlongDescription"} {
		fmt.Fprintf(&producers, `
resource "alicloud_threat_detection_data_set" "source_%s" {
  data_set_name        = "%s-%s-source"
  data_set_field_names = ["ip", "type"]
}
`, current, name, current)
		if current == scenario {
			break
		}
	}
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "source" {
  data_set_name        = "%s-source"
  data_set_field_names = ["ip", "type"]
}
%s

resource "alicloud_threat_detection_data_set" "default" {
  data_set_name        = %q
  data_set_field_names = [alicloud_threat_detection_data_set.source.id, "type"]
}

resource "alicloud_threat_detection_data_set" "invalid" {
  data_set_name           = %s
  data_set_field_key_name = %s
  data_set_field_names    = %s%s
}
`, name, producers.String(), name, nameExpression, key, fields, descriptionLine)
}

func testAccAliCloudThreatDetectionDataSetComplete(name, description, timeout string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set" "default" {
  data_set_name         = %q
  data_set_description  = %q
  data_set_field_key_name = "type"
  data_set_field_names  = ["ip", "type", "description"]

  timeouts {
    create = %q
    update = %q
    delete = %q
  }
}
`, name, description, timeout, timeout, timeout)
}

func testAccCheckThreatDetectionDataSetStableId(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary.ID == "" {
			return fmt.Errorf("dataset %s has no ID", resourceId)
		}
		if *id == "" {
			*id = rs.Primary.ID
			return nil
		}
		if rs.Primary.ID != *id {
			return fmt.Errorf("dataset ID changed from %s to %s after rejected replacement", *id, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckThreatDetectionDataSetExists(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no dataset ID is set")
		}
		client, err := testAccThreatDetectionDataSetClient()
		if err != nil {
			return err
		}
		found, err := testAccThreatDetectionDataSetLookup(client, rs.Primary.ID)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("dataset %s does not exist", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckThreatDetectionDataSetDestroy(s *terraform.State) error {
	client, err := testAccThreatDetectionDataSetClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != threatDetectionDataSetTypeName {
			continue
		}
		found, err := testAccThreatDetectionDataSetLookup(client, rs.Primary.ID)
		if err != nil {
			return err
		}
		if found {
			return fmt.Errorf("dataset %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testAccCheckThreatDetectionDataSetAttrBlank accepts an absent or empty
// computed value, which is how the service reports data_set_file_name and
// data_set_status for an empty custom dataset.
func testAccCheckThreatDetectionDataSetAttrBlank(resourceId, key string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if value, exists := rs.Primary.Attributes[key]; exists && value != "" {
			return fmt.Errorf("%s.%s is %q, expected it to be absent or empty", resourceId, key, value)
		}
		return nil
	}
}

func testAccThreatDetectionDataSetClient() (*tfclient.AliyunClient, error) {
	accessKey := os.Getenv("ALICLOUD_ACCESS_KEY")
	if accessKey == "" {
		return nil, fmt.Errorf("empty ALICLOUD_ACCESS_KEY")
	}
	secretKey := os.Getenv("ALICLOUD_SECRET_KEY")
	if secretKey == "" {
		return nil, fmt.Errorf("empty ALICLOUD_SECRET_KEY")
	}
	securityToken := os.Getenv("ALICLOUD_SECURITY_TOKEN")
	region := acctest.DefaultRegionToTest
	conf := config.Config{
		Region:               config.Region(region),
		RegionId:             region,
		AccessKey:            accessKey,
		SecretKey:            secretKey,
		Protocol:             "HTTPS",
		Endpoints:            &threatdetectionTestEndpoints,
		SignVersion:          &threatdetectionTestSignVersion,
		ClientReadTimeout:    30000,
		ClientConnectTimeout: 10000,
	}
	if securityToken != "" {
		conf.SecurityToken = securityToken
	}
	credentialConfig := new(credentials.Config).SetType("access_key").SetAccessKeyId(accessKey).SetAccessKeySecret(secretKey)
	if strings.TrimSpace(securityToken) != "" {
		credentialConfig.SetType("sts").SetSecurityToken(securityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, fmt.Errorf("building the threat detection test credential: %w", err)
	}
	conf.Credential = credential
	client, err := tfclient.NewClient(&conf)
	if err != nil {
		return nil, fmt.Errorf("building the threat detection test client: %w", err)
	}
	return client, nil
}

func testAccThreatDetectionDataSetLookup(client *tfclient.AliyunClient, dataSetId string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	response, err := client.RpcPostWithContext(ctx, threatDetectionDataSetProduct, threatDetectionDataSetVersion, "ListDataSets", nil, map[string]interface{}{
		"Lang":       threatDetectionDataSetLang,
		"RegionId":   testAccThreatDetectionDataSetResourceRegion(client),
		"DataSetId":  dataSetId,
		"PageNumber": 1,
		"PageSize":   100,
	})
	if err != nil {
		if errs.NotFoundError(err) {
			return false, nil
		}
		return false, err
	}
	return testAccThreatDetectionDataSetLookupResponse(response, dataSetId)
}

func testAccThreatDetectionDataSetLookupResponse(response map[string]interface{}, dataSetId string) (bool, error) {
	totalCount, hasTotalCount, err := testAccThreatDetectionDataSetStrictInt32(response["TotalCount"], "TotalCount")
	if err != nil {
		return false, err
	}
	rawSets, ok := response["DataSets"]
	if !ok || rawSets == nil {
		if hasTotalCount && totalCount > 0 {
			return false, fmt.Errorf("ListDataSets returned TotalCount %d without a DataSets page", totalCount)
		}
		return false, nil
	}
	dataSets, ok := rawSets.([]interface{})
	if !ok {
		return false, fmt.Errorf("ListDataSets returned DataSets of type %T, not a list", rawSets)
	}
	if hasTotalCount && totalCount > 0 && len(dataSets) == 0 {
		return false, fmt.Errorf("ListDataSets returned an empty DataSets page with TotalCount %d", totalCount)
	}
	if hasTotalCount && totalCount != int64(len(dataSets)) {
		return false, fmt.Errorf("ListDataSets returned %d rows with TotalCount %d; the single page is incomplete or contradictory", len(dataSets), totalCount)
	}
	for index, raw := range dataSets {
		item, ok := raw.(map[string]interface{})
		if !ok {
			return false, fmt.Errorf("ListDataSets returned %T at DataSets[%d], not an object", raw, index)
		}
		id, valid := item["DataSetId"].(string)
		if !valid || id == "" {
			return false, fmt.Errorf("ListDataSets returned no usable DataSetId at DataSets[%d]", index)
		}
		if id == dataSetId {
			status, present, err := testAccThreatDetectionDataSetStrictInt32(item["DataSetStatus"], "DataSetStatus")
			if err != nil {
				return false, err
			}
			if present && status == 0 {
				return false, nil
			}
			return true, nil
		}
	}
	if !hasTotalCount && len(dataSets) > 0 {
		return false, fmt.Errorf("ListDataSets returned %d nonmatching rows without TotalCount; page completeness is unknown", len(dataSets))
	}
	return false, nil
}

func testAccThreatDetectionDataSetStrictInt32(raw interface{}, field string) (int64, bool, error) {
	if raw == nil {
		return 0, false, nil
	}
	switch v := raw.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Trunc(v) != v || v < 0 || v > float64(1<<31-1) {
			return 0, false, fmt.Errorf("ListDataSets returned %s %v, not a non-negative int32", field, v)
		}
		return int64(v), true, nil
	case int:
		if v < 0 || int64(v) > int64(1<<31-1) {
			return 0, false, fmt.Errorf("ListDataSets returned %s %d, not a non-negative int32", field, v)
		}
		return int64(v), true, nil
	case int64:
		if v < 0 || v > int64(1<<31-1) {
			return 0, false, fmt.Errorf("ListDataSets returned %s %d, not a non-negative int32", field, v)
		}
		return v, true, nil
	default:
		return 0, false, fmt.Errorf("ListDataSets returned %s of type %T, not a number", field, raw)
	}
}

func TestUnitThreatDetectionDataSetLookupRejectsMalformedTotalCount(t *testing.T) {
	for _, raw := range []interface{}{float64(0.5), "bad", float64(1 << 31)} {
		found, err := testAccThreatDetectionDataSetLookupResponse(map[string]interface{}{
			"DataSets":   []interface{}{},
			"TotalCount": raw,
		}, "dataset-missing")
		if err == nil || found {
			t.Fatalf("malformed TotalCount %v must not certify deletion: found=%v err=%v", raw, found, err)
		}
	}
	for _, response := range []map[string]interface{}{
		{"DataSets": []interface{}{}},
		{"DataSets": []interface{}{}, "TotalCount": float64(0)},
		{"TotalCount": float64(0)},
		{"DataSets": nil},
		{"DataSets": nil, "TotalCount": float64(0)},
	} {
		found, err := testAccThreatDetectionDataSetLookupResponse(response, "dataset-missing")
		if err != nil || found {
			t.Fatalf("valid empty response must remain NotFound: found=%v err=%v", found, err)
		}
	}
}

func TestUnitThreatDetectionDataSetLookupRejectsFalseAbsence(t *testing.T) {
	fullPage := make([]interface{}, 100)
	for index := range fullPage {
		fullPage[index] = map[string]interface{}{"DataSetId": fmt.Sprintf("dataset-other-%d", index)}
	}
	for _, test := range []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "positive total without DataSets", response: map[string]interface{}{"TotalCount": float64(1)}},
		{name: "positive total with null DataSets", response: map[string]interface{}{"TotalCount": float64(1), "DataSets": nil}},
		{name: "positive total with empty DataSets", response: map[string]interface{}{"TotalCount": float64(1), "DataSets": []interface{}{}}},
		{name: "missing DataSetId", response: map[string]interface{}{"TotalCount": float64(1), "DataSets": []interface{}{map[string]interface{}{"DataSetName": "still-present"}}}},
		{name: "empty DataSetId", response: map[string]interface{}{"TotalCount": float64(1), "DataSets": []interface{}{map[string]interface{}{"DataSetId": ""}}}},
		{name: "non-string DataSetId", response: map[string]interface{}{"TotalCount": float64(1), "DataSets": []interface{}{map[string]interface{}{"DataSetId": float64(1)}}}},
		{name: "incomplete non-empty page", response: map[string]interface{}{"TotalCount": float64(2), "DataSets": []interface{}{map[string]interface{}{"DataSetId": "dataset-other"}}}},
		{name: "full page with another page outstanding", response: map[string]interface{}{"TotalCount": float64(101), "DataSets": fullPage}},
		{name: "non-empty page without total", response: map[string]interface{}{"DataSets": []interface{}{map[string]interface{}{"DataSetId": "dataset-other"}}}},
		{name: "more rows than total", response: map[string]interface{}{"TotalCount": float64(1), "DataSets": []interface{}{map[string]interface{}{"DataSetId": "dataset-other-1"}, map[string]interface{}{"DataSetId": "dataset-other-2"}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			found, err := testAccThreatDetectionDataSetLookupResponse(test.response, "dataset-missing")
			if err == nil || found {
				t.Fatalf("response must not certify deletion: found=%v err=%v", found, err)
			}
		})
	}
	found, err := testAccThreatDetectionDataSetLookupResponse(map[string]interface{}{
		"TotalCount": float64(1),
		"DataSets":   []interface{}{map[string]interface{}{"DataSetId": "dataset-other"}},
	}, "dataset-missing")
	if err != nil || found {
		t.Fatalf("complete nonmatching page must remain NotFound: found=%v err=%v", found, err)
	}
}

func TestUnitThreatDetectionDataSetLookupRejectsMalformedStatus(t *testing.T) {
	response := map[string]interface{}{
		"TotalCount": float64(1),
		"DataSets": []interface{}{map[string]interface{}{
			"DataSetId":     "dataset-1",
			"DataSetStatus": float64(0.5),
		}},
	}
	found, err := testAccThreatDetectionDataSetLookupResponse(response, "dataset-1")
	if err == nil || found {
		t.Fatalf("fractional DataSetStatus must not certify deletion: found=%v err=%v", found, err)
	}

	for _, status := range []float64{0, 1} {
		response["DataSets"].([]interface{})[0].(map[string]interface{})["DataSetStatus"] = status
		found, err := testAccThreatDetectionDataSetLookupResponse(response, "dataset-1")
		if err != nil {
			t.Fatalf("valid DataSetStatus %v returned error: %v", status, err)
		}
		if found != (status == 1) {
			t.Fatalf("DataSetStatus %v: found=%v", status, found)
		}
	}
}

func testAccThreatDetectionDataSetResourceRegion(client *tfclient.AliyunClient) string {
	if client.RegionId == "cn-hongkong" || !strings.HasPrefix(client.RegionId, "cn-") {
		return "ap-southeast-1"
	}
	return "cn-hangzhou"
}
