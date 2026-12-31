package polardb_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type crossCloudMappingTriple struct {
	cloudProvider      string
	aliyunRegionId     string
	crossCloudRegionId string
}

// TestAccAliCloudPolarDBCrossCloudRegionMappingsDataSource covers the mapping
// data source against the live API: positive identities of the HuaweiCloud
// mappings, each optional filter and the omitted cloud_provider default, the
// no-match contract and the output_file content.
func TestAccAliCloudPolarDBCrossCloudRegionMappingsDataSource(t *testing.T) {
	resourceId := "data.alicloud_polardb_cross_cloud_region_mappings.default"
	outputFile := filepath.Join(t.TempDir(), "mappings.json")
	huaweiMappings := []crossCloudMappingTriple{
		{"HuaweiCloud", "cn-beijing", "cn-east-3"},
		{"HuaweiCloud", "cn-beijing", "cn-north-4"},
	}
	allMappings := []crossCloudMappingTriple{
		{"HuaweiCloud", "cn-beijing", "cn-east-3"},
		{"HuaweiCloud", "cn-beijing", "cn-north-4"},
		{"AzureCloud", "cn-beijing", "eastasia"},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			// basic: explicit cloud_provider filter returns the two HuaweiCloud
			// mappings with their Alibaba Cloud and cross-cloud region IDs.
			{
				Config: `
data "alicloud_polardb_cross_cloud_region_mappings" "default" {
  cloud_provider = "HuaweiCloud"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "mappings.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "2"),
					crossCloudCheckRegionMappings(resourceId, huaweiMappings, []string{"cn-east-3", "cn-north-4"}),
				),
			},
			// cross_cloud_region_id narrows the two HuaweiCloud mappings to one.
			{
				Config: `
data "alicloud_polardb_cross_cloud_region_mappings" "default" {
  cloud_provider        = "HuaweiCloud"
  cross_cloud_region_id = "cn-north-4"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "mappings.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ids.0", "cn-north-4"),
					resource.TestCheckResourceAttr(resourceId, "mappings.0.cloud_provider", "HuaweiCloud"),
					resource.TestCheckResourceAttr(resourceId, "mappings.0.aliyun_region_id", "cn-beijing"),
					resource.TestCheckResourceAttr(resourceId, "mappings.0.cross_cloud_region_id", "cn-north-4"),
				),
			},
			// cloud_provider is optional: omitting it returns mappings of all
			// cloud providers, so the result set differs from the HuaweiCloud
			// query above.
			{
				Config: `
data "alicloud_polardb_cross_cloud_region_mappings" "default" {
  aliyun_region_id = "cn-beijing"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "mappings.#", "3"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "3"),
					crossCloudCheckRegionMappings(resourceId, allMappings, []string{"cn-east-3", "cn-north-4", "eastasia"}),
				),
			},
			// filter by an Alibaba Cloud region ID that matches no mapping.
			{
				Config: `
data "alicloud_polardb_cross_cloud_region_mappings" "default" {
  cloud_provider   = "HuaweiCloud"
  aliyun_region_id = "cn-tf-acc-no-match"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "mappings.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				),
			},
			// filter by a cross-cloud region ID that matches no mapping.
			{
				Config: `
data "alicloud_polardb_cross_cloud_region_mappings" "default" {
  cloud_provider        = "HuaweiCloud"
  cross_cloud_region_id = "cn-tf-acc-no-match"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "mappings.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
				),
			},
			// combination of all filters plus output_file content.
			{
				Config: fmt.Sprintf(`
data "alicloud_polardb_cross_cloud_region_mappings" "default" {
  cloud_provider        = "HuaweiCloud"
  aliyun_region_id      = "cn-beijing"
  cross_cloud_region_id = "cn-east-3"
  output_file           = %q
}
`, outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "mappings.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "mappings.0.cloud_provider", "HuaweiCloud"),
					resource.TestCheckResourceAttr(resourceId, "mappings.0.aliyun_region_id", "cn-beijing"),
					resource.TestCheckResourceAttr(resourceId, "mappings.0.cross_cloud_region_id", "cn-east-3"),
					crossCloudCheckRegionMappings(resourceId,
						[]crossCloudMappingTriple{{"HuaweiCloud", "cn-beijing", "cn-east-3"}},
						[]string{"cn-east-3"},
					),
					crossCloudCheckOutputFileMappings(outputFile,
						[]crossCloudMappingTriple{{"HuaweiCloud", "cn-beijing", "cn-east-3"}},
					),
				),
			},
		},
	})
}

func crossCloudCheckRegionMappings(resourceId string, want []crossCloudMappingTriple, wantIds []string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		countValue, err := crossCloudStateAttr(state, resourceId, "mappings.#")
		if err != nil {
			return err
		}
		count, err := strconv.Atoi(countValue)
		if err != nil {
			return fmt.Errorf("%s mappings.# = %q, want an integer count: %v", resourceId, countValue, err)
		}
		if count != len(want) {
			return fmt.Errorf("%s mappings count = %d, want %d", resourceId, count, len(want))
		}
		got := make([]crossCloudMappingTriple, 0, count)
		for i := 0; i < count; i++ {
			prefix := fmt.Sprintf("mappings.%d.", i)
			provider, err := crossCloudStateAttr(state, resourceId, prefix+"cloud_provider")
			if err != nil {
				return err
			}
			aliyunRegionId, err := crossCloudStateAttr(state, resourceId, prefix+"aliyun_region_id")
			if err != nil {
				return err
			}
			crossCloudRegionId, err := crossCloudStateAttr(state, resourceId, prefix+"cross_cloud_region_id")
			if err != nil {
				return err
			}
			got = append(got, crossCloudMappingTriple{
				cloudProvider:      provider,
				aliyunRegionId:     aliyunRegionId,
				crossCloudRegionId: crossCloudRegionId,
			})
		}
		if err := crossCloudCompareMappingTriples(got, want); err != nil {
			return fmt.Errorf("%s mappings: %v", resourceId, err)
		}

		idsCountValue, err := crossCloudStateAttr(state, resourceId, "ids.#")
		if err != nil {
			return err
		}
		idsCount, err := strconv.Atoi(idsCountValue)
		if err != nil {
			return fmt.Errorf("%s ids.# = %q, want an integer count: %v", resourceId, idsCountValue, err)
		}
		if idsCount != len(wantIds) {
			return fmt.Errorf("%s ids count = %d, want %d", resourceId, idsCount, len(wantIds))
		}
		gotIds := make([]string, 0, idsCount)
		for i := 0; i < idsCount; i++ {
			id, err := crossCloudStateAttr(state, resourceId, fmt.Sprintf("ids.%d", i))
			if err != nil {
				return err
			}
			gotIds = append(gotIds, id)
		}
		if err := crossCloudCompareUnorderedStrings(gotIds, wantIds); err != nil {
			return fmt.Errorf("%s ids: %v", resourceId, err)
		}
		return nil
	}
}

func crossCloudCheckOutputFileMappings(path string, want []crossCloudMappingTriple) resource.TestCheckFunc {
	return func(*terraform.State) error {
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading output_file %s: %v", path, err)
		}
		var entries []struct {
			CloudProvider      string `json:"cloud_provider"`
			AliyunRegionId     string `json:"aliyun_region_id"`
			CrossCloudRegionId string `json:"cross_cloud_region_id"`
		}
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("decoding output_file %s: %v", path, err)
		}
		got := make([]crossCloudMappingTriple, 0, len(entries))
		for _, entry := range entries {
			got = append(got, crossCloudMappingTriple{
				cloudProvider:      entry.CloudProvider,
				aliyunRegionId:     entry.AliyunRegionId,
				crossCloudRegionId: entry.CrossCloudRegionId,
			})
		}
		if err := crossCloudCompareMappingTriples(got, want); err != nil {
			return fmt.Errorf("output_file %s: %v", path, err)
		}
		return nil
	}
}

func crossCloudCompareMappingTriples(got, want []crossCloudMappingTriple) error {
	if len(got) != len(want) {
		return fmt.Errorf("got %d entries %v, want %d entries %v", len(got), got, len(want), want)
	}
	used := make([]bool, len(got))
	for _, expected := range want {
		found := false
		for index, actual := range got {
			if !used[index] && actual == expected {
				used[index] = true
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("missing mapping %+v in %v", expected, got)
		}
	}
	return nil
}

func crossCloudCompareUnorderedStrings(got, want []string) error {
	if len(got) != len(want) {
		return fmt.Errorf("got %v, want %v", got, want)
	}
	used := make([]bool, len(got))
	for _, expected := range want {
		found := false
		for index, actual := range got {
			if !used[index] && actual == expected {
				used[index] = true
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("missing %q in %v", expected, got)
		}
	}
	return nil
}
