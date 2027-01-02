package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	threatDetectionDataSetRecordTypeName = "alicloud_threat_detection_data_set_record"
	threatDetectionDataSetRecordProduct  = "cloud-siem"
	threatDetectionDataSetRecordVersion  = "2024-12-12"
	threatDetectionDataSetRecordLang     = "zh"
)

func TestAccAliCloudThreatDetectionDataSetRecord_basic0(t *testing.T) {
	// The two record data arguments are ForceNew; this case covers the minimal
	// configuration, default lang, replacement and import paths.
	resourceId := "alicloud_threat_detection_data_set_record.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetrecord%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)
	dataSetId := testAccCreateThreatDetectionDataSet(t, name+"-ds")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetRecordDestroy,
		Steps: []resource.TestStep{
			{
				// Minimal legal configuration: both required arguments.
				Config: testAccAliCloudThreatDetectionDataSetRecordBasic(name, dataSetId, "record-a", "value-a"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_id", dataSetId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-a"),
					resource.TestCheckResourceAttr(resourceId, "lang", "zh"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "data_set_record_values"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Changing the values changes the primary key, so the record is
				// replaced: a new record exists and the old ID no longer matches.
				Config: testAccAliCloudThreatDetectionDataSetRecordReplace(name, dataSetId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-b"),
					resource.TestCheckResourceAttr(resourceId, "lang", "zh"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.old", "records.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.old", "ids.#", "0"),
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

func TestAccAliCloudThreatDetectionDataSetRecord_importSemanticEquivalent(t *testing.T) {
	resourceId := "alicloud_threat_detection_data_set_record.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetrecordis%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)
	dataSetId := testAccCreateThreatDetectionDataSet(t, name+"-ds")
	client, err := testAccThreatDetectionDataSetRecordClient()
	if err != nil {
		t.Fatalf("building the record fixture client: %s", err)
	}
	_, err = client.RpcPostWithContext(context.Background(), threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "CreateDataSetRecord", nil, map[string]interface{}{
		"Lang":                threatDetectionDataSetRecordLang,
		"DataSetId":           dataSetId,
		"DataSetRecordValues": `{"tf_key":"record-a","tf_value":"value-a"}`,
		"ClientToken":         name + "-import",
	})
	if err != nil {
		t.Fatalf("creating the unmanaged record fixture: %s", err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetRecordDestroy,
		Steps: []resource.TestStep{
			{
				Config:             testAccAliCloudThreatDetectionDataSetRecordBasic(name, dataSetId, "record-a", "value-a"),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateId:      dataSetId + ":record-a",
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 || states[0] == nil || states[0].ID != dataSetId+":record-a" {
						return fmt.Errorf("expected one imported record %s:record-a, got %#v", dataSetId, states)
					}
					if got := states[0].Attributes["lang"]; got != "zh" {
						return fmt.Errorf("imported record lang = %q, want zh", got)
					}
					return nil
				},
			},
			{
				Config:             testAccAliCloudThreatDetectionDataSetRecordSemanticEquivalent(dataSetId),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccAliCloudThreatDetectionDataSetRecord_complete0(t *testing.T) {
	// Covers the user-configurable operation timeouts on top of both required
	// arguments, then replaces the record once more.
	resourceId := "alicloud_threat_detection_data_set_record.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetrecordc%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)
	dataSetId := testAccCreateThreatDetectionDataSet(t, name+"-ds")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetRecordDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataSetRecordComplete(dataSetId, "record-c", "value-c", "en"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-c"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en"),
					resource.TestCheckResourceAttrSet(resourceId, "timeouts.create"),
					resource.TestCheckResourceAttrSet(resourceId, "timeouts.delete"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccAliCloudThreatDetectionDataSetRecordCreateTimeout(dataSetId, "record-c", "value-c", "15m", "en"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-c"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "15m"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Removing the optional lang argument keeps the previously configured
				// value (en) while the timeouts change still reaches Update.
				Config: testAccAliCloudThreatDetectionDataSetRecordComplete(dataSetId, "record-c", "value-c", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-c"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "10m"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Changing only lang updates the record in place and sends the new
				// language on the next ListDataSetRecords request.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccAliCloudThreatDetectionDataSetRecordComplete(dataSetId, "record-c", "value-c", "zh"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-c"),
					resource.TestCheckResourceAttr(resourceId, "lang", "zh"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: testAccAliCloudThreatDetectionDataSetRecordComplete(dataSetId, "record-d", "value-d", "en"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-d"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en"),
					testAccCheckThreatDetectionDataSetRecordAbsent(dataSetId, "record-c"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// Recovery ownership is covered by deterministic owner unit tests; a short
				// network timeout cannot reliably distinguish the recovery path in AccTest.
				Config: testAccAliCloudThreatDetectionDataSetRecordCreateTimeout(dataSetId, "record-e", "value-e", "10m", "en"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-e"),
					resource.TestCheckResourceAttr(resourceId, "lang", "en"),
					testAccCheckThreatDetectionDataSetRecordTainted(resourceId, false),
					testAccCheckThreatDetectionDataSetRecordAbsent(dataSetId, "record-d"),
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

func TestAccAliCloudThreatDetectionDataSetRecord_deletedDataset(t *testing.T) {
	// Deletes the parent dataset outside Terraform, then verifies that the
	// resource refresh drops the record from state and that the delete/list calls
	// on the missing dataset are classified as not found instead of a hard error.
	resourceId := "alicloud_threat_detection_data_set_record.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetrecordd%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)
	dataSetId := testAccCreateThreatDetectionDataSet(t, name+"-ds")
	recordKey := "record-deleted-dataset"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetRecordDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataSetRecordBasic(name, dataSetId, recordKey, "value"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", recordKey),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				PreConfig: func() {
					testAccDeleteThreatDetectionDataSetOutOfBand(t, dataSetId, recordKey)
				},
				Config:             testAccAliCloudThreatDetectionDataSetRecordBasic(name, dataSetId, recordKey, "value"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccAliCloudThreatDetectionDataSetRecord_internationalRegion(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	t.Setenv("ALICLOUD_REGION", os.Getenv("ALICLOUD_REGION"))
	originalDefaultRegion := acctest.DefaultRegionToTest
	t.Cleanup(func() { acctest.DefaultRegionToTest = originalDefaultRegion })
	acctest.PreCheckWithRegions(t, true, []clientconfig.Region{"cn-hongkong"})

	resourceId := "alicloud_threat_detection_data_set_record.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetrecordi%d", acctest.DefaultRegionToTest, rand)
	dataSetId := testAccCreateThreatDetectionDataSet(t, name+"-ds")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []clientconfig.Region{"cn-hongkong"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionDataSetRecordDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionDataSetRecordBasic(name, dataSetId, "record-international", "value"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionDataSetRecordExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "data_set_record_id", "record-international"),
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

// testAccDeleteThreatDetectionDataSetOutOfBand removes the record and its
// parent dataset behind Terraform and records how List/Delete classify the
// missing dataset. The test accepts either DataSet.Not.Exist or an empty
// listing/delete success, and logs the observed behavior.
func testAccDeleteThreatDetectionDataSetOutOfBand(t *testing.T, dataSetId, recordId string) {
	client, err := testAccThreatDetectionDataSetRecordClient()
	if err != nil {
		t.Fatalf("deleting the dataset out of band: %s", err)
	}
	region := testAccThreatDetectionDataSetDataCenterRegion(client)
	ctx := context.Background()

	recordIds, _ := json.Marshal([]string{recordId})
	if _, err := client.RpcPostWithContext(ctx, threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "DeleteDataSetRecord", nil, map[string]interface{}{
		"Lang":             threatDetectionDataSetRecordLang,
		"RegionId":         region,
		"DataSetId":        dataSetId,
		"DataSetRecordIds": string(recordIds),
	}); err != nil {
		t.Fatalf("deleting record %s out of band: %s", recordId, err)
	}
	if _, err := client.RpcPostWithContext(ctx, threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "DeleteDataSet", nil, map[string]interface{}{
		"Lang":      threatDetectionDataSetRecordLang,
		"RegionId":  region,
		"DataSetId": dataSetId,
	}); err != nil {
		t.Fatalf("deleting dataset %s out of band: %s", dataSetId, err)
	}
	if err := testAccWaitThreatDetectionDataSet(client, dataSetId, region, false); err != nil {
		t.Fatalf("waiting for dataset %s to disappear: %s", dataSetId, err)
	}

	if _, delErr := client.RpcPostWithContext(ctx, threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "DeleteDataSetRecord", nil, map[string]interface{}{
		"Lang":             threatDetectionDataSetRecordLang,
		"RegionId":         region,
		"DataSetId":        dataSetId,
		"DataSetRecordIds": string(recordIds),
	}); delErr != nil && !strings.Contains(delErr.Error(), "DataSet.Not.Exist") && !strings.Contains(delErr.Error(), "no permission") {
		t.Errorf("DeleteDataSetRecord on the deleted dataset returned %v; expected DataSet.Not.Exist, a no-permission masking error, or success", delErr)
	} else {
		t.Logf("DeleteDataSetRecord on the deleted dataset: %v", delErr)
	}

	listResp, listErr := client.RpcPostWithContext(ctx, threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "ListDataSetRecords", nil, map[string]interface{}{
		"Lang":            threatDetectionDataSetRecordLang,
		"RegionId":        region,
		"DataSetId":       dataSetId,
		"DataSetRecordId": recordId,
		"PageNumber":      1,
		"PageSize":        100,
	})
	if listErr != nil && !strings.Contains(listErr.Error(), "DataSet.Not.Exist") {
		t.Errorf("ListDataSetRecords on the deleted dataset returned %v; expected DataSet.Not.Exist or an empty listing", listErr)
	} else {
		items, _ := listResp["DataSetRecords"].([]interface{})
		t.Logf("ListDataSetRecords on the deleted dataset: err=%v items=%d", listErr, len(items))
		if listErr == nil && len(items) != 0 {
			t.Errorf("ListDataSetRecords on the deleted dataset returned %d records; expected none", len(items))
		}
	}
}

func testAccAliCloudThreatDetectionDataSetRecordBasic(name, dataSetId, recordId, value string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_data_set_record" "default" {
  data_set_id = "%s"
  data_set_record_values = jsonencode({
    tf_key   = "%s"
    tf_value = "%s"
  })
}
`, name, dataSetId, recordId, value)
}

func testAccAliCloudThreatDetectionDataSetRecordSemanticEquivalent(dataSetId string) string {
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set_record" "default" {
  data_set_id = "%s"

  data_set_record_values = <<-JSON
    {
      "tf_value": "value-a",
      "tf_key": "record-a"
    }
  JSON
}
`, dataSetId)
}

func testAccAliCloudThreatDetectionDataSetRecordReplace(name, dataSetId string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_data_set_record" "default" {
  data_set_id = "%s"
  data_set_record_values = jsonencode({
    tf_key   = "record-b"
    tf_value = "value-b"
  })
}

data "alicloud_threat_detection_data_set_records" "old" {
  data_set_id        = "%s"
  data_set_record_id = "record-a"

  depends_on = [alicloud_threat_detection_data_set_record.default]
}
`, name, dataSetId, dataSetId)
}

func testAccAliCloudThreatDetectionDataSetRecordComplete(dataSetId, recordId, value, lang string) string {
	langLine := ""
	if lang != "" {
		langLine = fmt.Sprintf("  lang = %q\n", lang)
	}
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set_record" "default" {
  data_set_id = "%s"

  data_set_record_values = jsonencode({
    tf_key   = "%s"
    tf_value = "%s"
  })

%s
  timeouts {
    create = "10m"
    delete = "10m"
  }
}
`, dataSetId, recordId, value, langLine)
}

func testAccAliCloudThreatDetectionDataSetRecordCreateTimeout(dataSetId, recordId, value, createTimeout, lang string) string {
	langLine := ""
	if lang != "" {
		langLine = fmt.Sprintf("  lang = %q\n", lang)
	}
	return fmt.Sprintf(`
resource "alicloud_threat_detection_data_set_record" "default" {
  data_set_id = "%s"

  data_set_record_values = jsonencode({
    tf_key   = "%s"
    tf_value = "%s"
  })

%s
  timeouts {
    create = "%s"
    delete = "10m"
  }
}
`, dataSetId, recordId, value, langLine, createTimeout)
}

func testAccCheckThreatDetectionDataSetRecordTainted(resourceId string, want bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.Tainted != want {
			return fmt.Errorf("resource %s tainted = %v, want %v", resourceId, rs.Primary.Tainted, want)
		}
		return nil
	}
}

func testAccCheckThreatDetectionDataSetRecordExists(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no dataset record ID is set")
		}
		client, err := testAccThreatDetectionDataSetRecordClient()
		if err != nil {
			return err
		}
		dataSetId, recordId, err := testAccThreatDetectionDataSetRecordIdParts(rs.Primary.ID)
		if err != nil {
			return err
		}
		found, err := testAccThreatDetectionDataSetRecordLookup(client, dataSetId, recordId)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("dataset record %s does not exist", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckThreatDetectionDataSetRecordAbsent(dataSetId, recordId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := testAccThreatDetectionDataSetRecordClient()
		if err != nil {
			return err
		}
		found, err := testAccThreatDetectionDataSetRecordLookup(client, dataSetId, recordId)
		if err != nil {
			return err
		}
		if found {
			return fmt.Errorf("replaced dataset record %s:%s still exists", dataSetId, recordId)
		}
		return nil
	}
}

func testAccCheckThreatDetectionDataSetRecordDestroy(s *terraform.State) error {
	client, err := testAccThreatDetectionDataSetRecordClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != threatDetectionDataSetRecordTypeName {
			continue
		}
		dataSetId, recordId, err := testAccThreatDetectionDataSetRecordIdParts(rs.Primary.ID)
		if err != nil {
			return err
		}
		found, err := testAccThreatDetectionDataSetRecordLookup(client, dataSetId, recordId)
		if err != nil {
			return err
		}
		if found {
			return fmt.Errorf("dataset record %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccThreatDetectionDataSetRecordClient() (*tfclient.AliyunClient, error) {
	client, err := threatdetectionTestClientForRegion(acctest.DefaultRegionToTest)
	if err != nil {
		return nil, fmt.Errorf("building the threat detection test client: %w", err)
	}
	return client.(*tfclient.AliyunClient), nil
}

func testAccThreatDetectionDataSetRecordIdParts(id string) (string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("expected <data_set_id>:<data_set_record_id>, got %q", id)
	}
	return parts[0], parts[1], nil
}

func testAccThreatDetectionDataSetRecordLookup(client *tfclient.AliyunClient, dataSetId, recordId string) (bool, error) {
	response, err := client.RpcPostWithContext(context.Background(), threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "ListDataSetRecords", nil, map[string]interface{}{
		"Lang":            threatDetectionDataSetRecordLang,
		"RegionId":        testAccThreatDetectionDataSetDataCenterRegion(client),
		"DataSetId":       dataSetId,
		"DataSetRecordId": recordId,
		"PageNumber":      1,
		"PageSize":        100,
	})
	if err != nil {
		// A dataset deleted outside Terraform removes its records too.
		if strings.Contains(err.Error(), "DataSet.Not.Exist") {
			return false, nil
		}
		return false, err
	}
	records, _ := response["DataSetRecords"].([]interface{})
	for _, raw := range records {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		itemDataSetId, _ := item["DataSetId"].(string)
		itemRecordId, _ := item["DataSetRecordId"].(string)
		if itemDataSetId == dataSetId && itemRecordId == recordId {
			return true, nil
		}
	}
	return false, nil
}

// testAccCreateThreatDetectionDataSet provisions an empty custom dataset for the
// test. Dataset records require an existing dataset and the provider has no
// dataset resource, so the fixture is created directly through the product API
// and deleted by t.Cleanup; the dataset lives outside Terraform state, so a
// cleanup failure is reported instead of being swallowed.
func testAccCreateThreatDetectionDataSet(t *testing.T, name string) string {
	client, err := testAccThreatDetectionDataSetRecordClient()
	if err != nil {
		t.Fatalf("creating the dataset fixture: %s", err)
	}
	region := testAccThreatDetectionDataSetDataCenterRegion(client)
	response, err := client.RpcPostWithContext(context.Background(), threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "CreateDataSet", nil, map[string]interface{}{
		"Lang":                threatDetectionDataSetRecordLang,
		"RegionId":            region,
		"DataSetName":         name,
		"DataSetFieldKeyName": "tf_key",
		"DataSetFieldNames":   `["tf_key","tf_value"]`,
		"DataSetType":         "custom",
	})
	if err != nil {
		t.Fatalf("creating dataset fixture %q: %s", name, err)
	}
	statistic, _ := response["DataSetRecordStatistic"].(map[string]interface{})
	dataSetId, _ := statistic["DataSetId"].(string)
	if dataSetId == "" {
		t.Fatalf("creating dataset fixture %q: the response contains no DataSetId, response: %v", name, response)
	}
	t.Cleanup(func() {
		testAccDeleteThreatDetectionDataSet(t, client, dataSetId, region)
	})
	if err := testAccWaitThreatDetectionDataSet(client, dataSetId, region, true); err != nil {
		t.Fatalf("waiting for dataset fixture %s: %s", dataSetId, err)
	}
	return dataSetId
}

func testAccDeleteThreatDetectionDataSet(t *testing.T, client *tfclient.AliyunClient, dataSetId, region string) {
	if _, err := client.RpcPostWithContext(context.Background(), threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "DeleteDataSet", nil, map[string]interface{}{
		"Lang":      threatDetectionDataSetRecordLang,
		"RegionId":  region,
		"DataSetId": dataSetId,
	}); err != nil {
		if strings.Contains(err.Error(), "DataSet.Not.Exist") {
			return
		}
		// Deleting a dataset that is already gone is masked as a no-permission
		// error; confirm the dataset is invisible before reporting a leak.
		if visible, verifyErr := testAccThreatDetectionDataSetVisible(client, dataSetId, region); verifyErr == nil && !visible {
			return
		}
		t.Errorf("deleting dataset fixture %s: %s", dataSetId, err)
		return
	}
	if err := testAccWaitThreatDetectionDataSet(client, dataSetId, region, false); err != nil {
		t.Errorf("waiting for dataset fixture %s to disappear: %s", dataSetId, err)
	}
}

func testAccWaitThreatDetectionDataSet(client *tfclient.AliyunClient, dataSetId, region string, want bool) error {
	deadline := time.Now().Add(5 * time.Minute)
	for {
		visible, err := testAccThreatDetectionDataSetVisible(client, dataSetId, region)
		if err != nil {
			return err
		}
		if visible == want {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("dataset %s visibility did not become %v within 5 minutes", dataSetId, want)
		}
		time.Sleep(5 * time.Second)
	}
}

func testAccThreatDetectionDataSetVisible(client *tfclient.AliyunClient, dataSetId, region string) (bool, error) {
	for page := 1; page <= 20; page++ {
		response, err := client.RpcPostWithContext(context.Background(), threatDetectionDataSetRecordProduct, threatDetectionDataSetRecordVersion, "ListDataSets", nil, map[string]interface{}{
			"Lang":       threatDetectionDataSetRecordLang,
			"RegionId":   region,
			"DataSetId":  dataSetId,
			"PageNumber": page,
			"PageSize":   100,
		})
		if err != nil {
			return false, err
		}
		dataSets, _ := response["DataSets"].([]interface{})
		for _, raw := range dataSets {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if id, _ := item["DataSetId"].(string); id == dataSetId {
				return true, nil
			}
		}
		if len(dataSets) < 100 {
			return false, nil
		}
	}
	return false, fmt.Errorf("dataset %s was not found within 20 pages", dataSetId)
}

func testAccThreatDetectionDataSetDataCenterRegion(client *tfclient.AliyunClient) string {
	if client.RegionId == "cn-hongkong" || !strings.HasPrefix(client.RegionId, "cn-") {
		return "ap-southeast-1"
	}
	return "cn-hangzhou"
}
