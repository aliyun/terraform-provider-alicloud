package threatdetection_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudThreatDetectionDataSetsDataSource(t *testing.T) {
	dataSourceId := "data.alicloud_threat_detection_data_sets.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectiondatasets%d", acctest.DefaultRegionToTest, rand)
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	acctest.PreCheck(t)
	// A custom dataset gives the id/status filters a deterministic target with a
	// known primary key and field list.
	customDataSetId := testAccCreateThreatDetectionDataSet(t, name+"-ds")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// The preset dataset is created by the product in every enabled
				// Threat Detection account; the exact name filter keeps the query
				// deterministic.
				Config: testAccAliCloudThreatDetectionDataSetsDataSourceByName(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "sets.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "total_count", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "sets.0.data_set_name", "global_ip_whitelist"),
					resource.TestCheckResourceAttr(dataSourceId, "sets.0.data_set_type", "preset"),
					resource.TestCheckResourceAttr(dataSourceId, "sets.0.data_set_field_key_name", "ip"),
					resource.TestCheckResourceAttrSet(dataSourceId, "sets.0.id"),
					resource.TestCheckResourceAttrSet(dataSourceId, "sets.0.data_set_field_names"),
				),
			},
			{
				// A legal but unmatched name returns an empty result.
				Config: testAccAliCloudThreatDetectionDataSetsDataSourceByNameMissing(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "sets.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "total_count", "0"),
				),
			},
			{
				// The type filter returns the preset dataset and excludes the custom
				// dataset even when its ID is explicit; the ids filter then selects
				// exactly one of the returned IDs.
				Config: testAccAliCloudThreatDetectionDataSetsDataSourceByTypeAndIds(customDataSetId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_type", "sets.0.data_set_type", "preset"),
					resource.TestCheckResourceAttrSet("data.alicloud_threat_detection_data_sets.by_type", "sets.0.id"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_type_mismatch", "sets.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_type_mismatch", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_ids", "sets.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_ids", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_threat_detection_data_sets.by_ids", "sets.0.id",
						"data.alicloud_threat_detection_data_sets.by_type", "sets.0.id"),
				),
			},
			{
				// The id filter is exercised with the custom dataset created for
				// this test.
				Config: testAccAliCloudThreatDetectionDataSetsDataSourceById(customDataSetId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_id", "sets.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_id", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_id", "sets.0.id", customDataSetId),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_id", "sets.0.data_set_name", name+"-ds"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_id", "sets.0.data_set_type", "custom"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_id", "sets.0.data_set_field_key_name", "tf_key"),
					resource.TestCheckResourceAttrSet("data.alicloud_threat_detection_data_sets.by_id", "sets.0.data_set_field_names"),
				),
			},
			{
				// The enabled custom dataset does not match the deleted status, so
				// the status filter must exclude it: an ignored filter would return
				// the dataset through the id filter and fail this step.
				Config: testAccAliCloudThreatDetectionDataSetsDataSourceByStatus(customDataSetId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_status", "sets.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_data_sets.by_status", "ids.#", "0"),
				),
			},
		},
	})
}

func testAccAliCloudThreatDetectionDataSetsDataSourceByName() string {
	return `
data "alicloud_threat_detection_data_sets" "default" {
  data_set_name = "global_ip_whitelist"
}
`
}

func testAccAliCloudThreatDetectionDataSetsDataSourceByNameMissing() string {
	return `
data "alicloud_threat_detection_data_sets" "default" {
  data_set_name = "tf-acc-no-such-dataset"
}
`
}

func testAccAliCloudThreatDetectionDataSetsDataSourceByTypeAndIds(dataSetId string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_data_sets" "by_type" {
  data_set_type = "preset"
}

data "alicloud_threat_detection_data_sets" "by_type_mismatch" {
  data_set_id   = "%s"
  data_set_type = "preset"
}

data "alicloud_threat_detection_data_sets" "by_ids" {
  ids = [data.alicloud_threat_detection_data_sets.by_type.sets.0.id]
}
`, dataSetId)
}

func testAccAliCloudThreatDetectionDataSetsDataSourceById(dataSetId string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_data_sets" "by_id" {
  data_set_id = "%s"
}
`, dataSetId)
}

func testAccAliCloudThreatDetectionDataSetsDataSourceByStatus(dataSetId string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_data_sets" "by_status" {
  data_set_id     = "%s"
  data_set_status = 0
}
`, dataSetId)
}
