package eci_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAliCloudEciDataCachesDataSource_basic(t *testing.T) {
	suffix := tfacctest.RandIntRange(10000, 99999)
	nameA := fmt.Sprintf("tf-testacc-eci-dcsa-%d", suffix)
	nameB := fmt.Sprintf("tf-testacc-eci-dcsb-%d", suffix)
	bucket := fmt.Sprintf("tfaccdsbucket%d", suffix)
	pathA := fmt.Sprintf("/eci/datacache/a/%d", suffix)
	pathB := fmt.Sprintf("/eci/datacache/b/%d", suffix)

	const (
		byIdsId                     = "data.alicloud_eci_data_cache.by_ids"
		byOneId                     = "data.alicloud_eci_data_cache.by_one"
		byRegexId                   = "data.alicloud_eci_data_cache.by_regex"
		byBucketPathId              = "data.alicloud_eci_data_cache.by_bucket_path"
		byBucketUpperId             = "data.alicloud_eci_data_cache.by_bucket_upper"
		byPathUpperId               = "data.alicloud_eci_data_cache.by_path_upper"
		byPathTrailingSlashId       = "data.alicloud_eci_data_cache.by_path_trailing_slash"
		byPathWithoutLeadingSlashId = "data.alicloud_eci_data_cache.by_path_without_leading_slash"
		missingId                   = "data.alicloud_eci_data_cache.missing"
		noMatchId                   = "data.alicloud_eci_data_cache.no_match"
		emptyIdsId                  = "data.alicloud_eci_data_cache.empty_ids"
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEciDataCacheDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEciDataCachesDataSourceFilters(nameA, nameB, bucket, pathA, pathB),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byIdsId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(byIdsId, tfjsonpath.New("caches"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(byOneId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byOneId, tfjsonpath.New("caches"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byOneId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(nameA)),
					statecheck.ExpectKnownValue(byOneId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("bucket"), knownvalue.StringExact(bucket)),
					statecheck.ExpectKnownValue(byOneId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("path"), knownvalue.StringExact(pathA)),
					statecheck.ExpectKnownValue(byOneId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(byOneId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("data_source").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("URL")),
					statecheck.ExpectKnownValue(byOneId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
					})),
					statecheck.ExpectKnownValue(byRegexId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byRegexId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(nameA)),
					statecheck.ExpectKnownValue(byBucketPathId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byBucketPathId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(nameA)),
					statecheck.ExpectKnownValue(byBucketUpperId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byBucketUpperId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(nameA)),
					statecheck.ExpectKnownValue(byPathUpperId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byPathUpperId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact(nameA)),
					statecheck.ExpectKnownValue(byPathTrailingSlashId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(byPathTrailingSlashId, tfjsonpath.New("caches"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(byPathWithoutLeadingSlashId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(byPathWithoutLeadingSlashId, tfjsonpath.New("caches"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(missingId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(missingId, tfjsonpath.New("caches"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(noMatchId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(noMatchId, tfjsonpath.New("caches"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(emptyIdsId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(emptyIdsId, tfjsonpath.New("caches"), knownvalue.ListSizeExact(0)),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(byOneId, "ids.0", "alicloud_eci_data_cache.a", "id"),
					resource.TestCheckResourceAttrPair(byOneId, "caches.0.id", "alicloud_eci_data_cache.a", "id"),
					resource.TestCheckResourceAttrPair(byOneId, "caches.0.size", "alicloud_eci_data_cache.a", "size"),
				),
			},
			{
				Config: `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_eci_data_cache" "invalid" {
  ids = [null]
}
`,
				ExpectError: regexp.MustCompile(`ids\[0\] must be a known, non-null string`),
			},
			{
				Config: `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_eci_data_cache" "invalid_empty" {
  ids = [""]
}
`,
				ExpectError: regexp.MustCompile(`ids\[0\] must be a non-empty string`),
			},
			{
				Config: `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_eci_data_cache" "invalid_empty_bucket" {
  bucket = ""
}
`,
				ExpectError: regexp.MustCompile(`bucket must be a non-empty string when configured`),
			},
			{
				Config: `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_eci_data_cache" "invalid_empty_path" {
  path = ""
}
`,
				ExpectError: regexp.MustCompile(`path must be a non-empty string when configured`),
			},
		},
	})
}

func testAccEciDataCachesDataSourceFilters(nameA, nameB, bucket, pathA, pathB string) string {
	return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "a" {
  address_name = "${var.name}-a"
}

resource "alicloud_eip_address" "b" {
  address_name = "${var.name}-b"
}

resource "alicloud_eci_data_cache" "a" {
  name              = "%s"
  bucket            = "%s"
  path              = "%s"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.a.id
  data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }]
  tags = {
    Created = "TF"
  }
}

resource "alicloud_eci_data_cache" "b" {
  name              = "%s"
  bucket            = "%s"
  path              = "%s"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.b.id
  data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }]
  tags = {
    Created = "TF"
  }
}

data "alicloud_eci_data_cache" "by_ids" {
  ids = [alicloud_eci_data_cache.a.id, alicloud_eci_data_cache.b.id]
}

data "alicloud_eci_data_cache" "by_one" {
  ids = [alicloud_eci_data_cache.a.id]
}

data "alicloud_eci_data_cache" "by_regex" {
  name_regex = "^%s$"
  depends_on = [alicloud_eci_data_cache.a, alicloud_eci_data_cache.b]
}

data "alicloud_eci_data_cache" "by_bucket_path" {
  bucket     = "%s"
  path       = "%s"
  depends_on = [alicloud_eci_data_cache.a, alicloud_eci_data_cache.b]
}

data "alicloud_eci_data_cache" "by_bucket_upper" {
  bucket     = "%s"
  path       = "%s"
  depends_on = [alicloud_eci_data_cache.a, alicloud_eci_data_cache.b]
}

data "alicloud_eci_data_cache" "by_path_upper" {
  path       = "%s"
  depends_on = [alicloud_eci_data_cache.a, alicloud_eci_data_cache.b]
}

data "alicloud_eci_data_cache" "by_path_trailing_slash" {
  path       = "%s"
  depends_on = [alicloud_eci_data_cache.a, alicloud_eci_data_cache.b]
}

data "alicloud_eci_data_cache" "by_path_without_leading_slash" {
  path       = "%s"
  depends_on = [alicloud_eci_data_cache.a, alicloud_eci_data_cache.b]
}

data "alicloud_eci_data_cache" "missing" {
  ids = ["edc-00000000000000000000"]
}

data "alicloud_eci_data_cache" "no_match" {
  name_regex = "^tf-testacc-eci-dc-no-match-never-created$"
  depends_on = [alicloud_eci_data_cache.a, alicloud_eci_data_cache.b]
}

data "alicloud_eci_data_cache" "empty_ids" {
  ids        = []
  depends_on = [alicloud_eci_data_cache.a, alicloud_eci_data_cache.b]
}
`, EcsInstanceCommonTestCase, nameA, nameA, bucket, pathA, nameB, bucket, pathB, nameA, bucket, pathA, strings.ToUpper(bucket), pathA, strings.ToUpper(pathA), pathA+"/", strings.TrimPrefix(pathA, "/"))
}
