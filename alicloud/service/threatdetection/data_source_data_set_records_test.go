package threatdetection_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudThreatDetectionDataSetRecordsDataSource(t *testing.T) {
	dataSourceId := "data.alicloud_threat_detection_data_set_records.all"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasetrecords%d", acctest.DefaultRegionToTest, rand)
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
				// The dataset is created empty for this test, so the unfiltered
				// query sees exactly the two records created by the same config.
				Config: testAccAliCloudThreatDetectionDataSetRecordsDataSourceConfig(name, dataSetId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "records.#", "2"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "2"),
					resource.TestCheckResourceAttr(dataSourceId, "total_count", "2"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.exact", "records.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.exact", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.exact", "records.0.data_set_record_id", "record-a"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.exact", "records.0.data_set_id", dataSetId),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.exact", "records.0.data_set_name", name+"-ds"),
					resource.TestCheckResourceAttrSet("data.alicloud_threat_detection_data_set_records.exact", "records.0.data_set_record_values"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.missing", "records.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.missing", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.by_ids", "records.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.by_ids", "total_count", "2"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_set_records.by_ids", "records.0.data_set_record_id", "record-a-suffix"),
				),
			},
		},
	})
}

func testAccAliCloudThreatDetectionDataSetRecordsDataSourceConfig(name, dataSetId string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_data_set_record" "default" {
  count = 2

  data_set_id = "%s"
  data_set_record_values = jsonencode({
    tf_key   = count.index == 0 ? "record-a" : "record-a-suffix"
    tf_value = "value"
  })
}

data "alicloud_threat_detection_data_set_records" "all" {
  data_set_id = "%s"

  depends_on = [alicloud_threat_detection_data_set_record.default]
}

data "alicloud_threat_detection_data_set_records" "exact" {
  data_set_id        = "%s"
  data_set_record_id = "record-a"

  depends_on = [alicloud_threat_detection_data_set_record.default]
}

data "alicloud_threat_detection_data_set_records" "missing" {
  data_set_id        = "%s"
  data_set_record_id = "record-missing"

  depends_on = [alicloud_threat_detection_data_set_record.default]
}

data "alicloud_threat_detection_data_set_records" "by_ids" {
  data_set_id = "%s"
  ids         = ["record-a-suffix"]

  depends_on = [alicloud_threat_detection_data_set_record.default]
}
`, name, dataSetId, dataSetId, dataSetId, dataSetId, dataSetId)
}
