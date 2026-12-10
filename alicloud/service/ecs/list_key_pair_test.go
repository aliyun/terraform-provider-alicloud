package ecs_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccAliCloudEcsKeyPair_listBasic(t *testing.T) {
	prefix := tfacctest.RandomWithPrefix("tf-list-kp")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudEcsKeyPairListBasicDependence(prefix),
			},
			{
				Query:  true,
				Config: testAccAliCloudEcsKeyPairListBasic(prefix),
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("alicloud_ecs_key_pair.test", 2),
					querycheck.ExpectIdentity("alicloud_ecs_key_pair.test", map[string]knownvalue.Check{
						"key_pair_name": knownvalue.StringExact(prefix + "-a"),
					}),
					querycheck.ExpectIdentity("alicloud_ecs_key_pair.test", map[string]knownvalue.Check{
						"key_pair_name": knownvalue.StringExact(prefix + "-b"),
					}),
				},
			},
		},
	})
}

func testAccAliCloudEcsKeyPairListBasicDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_ecs_key_pair" "first" {
  key_pair_name = "%s-a"
}

resource "alicloud_ecs_key_pair" "second" {
  key_pair_name = "%s-b"
}
`, name, name)
}

func testAccAliCloudEcsKeyPairListBasic(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {}

list "alicloud_ecs_key_pair" "test" {
  provider = alicloud

  config {
    name_regex = "^%s-"
  }
}
`, name)
}
