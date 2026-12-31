package epg_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAliCloudEpgEgressProxyRuleGroupsDataSource_basic0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-rgds-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyRuleGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyRuleGroupsDataSource(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("egress_proxy_rule_group_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("status"), knownvalue.StringExact("Available")),
				},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyRuleGroupsDataSource_noMatch0(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_epg_egress_proxy_rule_groups" "default" {
  name_regex = "^tf-testacc-epg-rg-no-match-never-created$"
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(egressProxyRuleGroupsDataSourceId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyRuleGroupsDataSource_filter0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-rgdsf-%d", tfacctest.RandIntRange(10000, 99999))
	const (
		byNameId        = "data.alicloud_epg_egress_proxy_rule_groups.by_name"
		byNameMissingId = "data.alicloud_epg_egress_proxy_rule_groups.by_name_missing"
		byStatusId      = "data.alicloud_epg_egress_proxy_rule_groups.by_status"
		byStatusEmptyId = "data.alicloud_epg_egress_proxy_rule_groups.by_status_empty"
		byIdsId         = "data.alicloud_epg_egress_proxy_rule_groups.by_ids"
		missingId       = "data.alicloud_epg_egress_proxy_rule_groups.missing"
		batchIdsId      = "data.alicloud_epg_egress_proxy_rule_groups.batch_ids"
	)
	var byIdsValue string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyRuleGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyRuleGroupsDataSourceFilters(name, false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byNameId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byNameId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(byNameId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("egress_proxy_rule_group_name"), knownvalue.StringExact(name+"-a")),
					statecheck.ExpectKnownValue(byNameMissingId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(byNameMissingId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(byStatusId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(byStatusId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(byStatusEmptyId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(byStatusEmptyId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(byIdsId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(byIdsId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(missingId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(missingId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(batchIdsId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(batchIdsId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(batchIdsId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("egress_proxy_rule_group_name"), knownvalue.StringExact(name+"-a")),
					statecheck.ExpectKnownValue(byNameId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("create_time"), knownvalue.StringRegexp(epgCreateTimeRegexp)),
					statecheck.ExpectKnownValue(byNameId, tfjsonpath.New("rule_groups").AtSliceIndex(0).AtMapKey("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Env": knownvalue.StringExact("test"),
					})),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(byIdsId, "id", func(value string) error {
						if value == "" {
							return fmt.Errorf("data source id is empty")
						}
						byIdsValue = value
						return nil
					}),
					testAccEpgEgressProxyRuleGroupsFilterIdentity(),
				),
			},
			{
				Config: testAccEpgEgressProxyRuleGroupsDataSourceFilters(name, true),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(byIdsId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(byIdsId, tfjsonpath.New("rule_groups"), knownvalue.ListSizeExact(2)),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(byIdsId, "id", func(value string) error {
						if value != byIdsValue {
							return fmt.Errorf("data source id changed when ids order changed: %s became %s", byIdsValue, value)
						}
						return nil
					}),
					testAccEpgEgressProxyRuleGroupsFilterIdentity(),
				),
			},
		},
	})
}

func testAccEpgEgressProxyRuleGroupsDataSourceFilters(name string, reverse bool) string {
	idsOrder := "alicloud_epg_egress_proxy_rule_group.a.id, alicloud_epg_egress_proxy_rule_group.b.id"
	if reverse {
		idsOrder = "alicloud_epg_egress_proxy_rule_group.b.id, alicloud_epg_egress_proxy_rule_group.a.id"
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_rule_group" "a" {
  egress_proxy_rule_group_name = "${var.name}-a"
  tags = {
    Env = "test"
  }
}

resource "alicloud_epg_egress_proxy_rule_group" "b" {
  egress_proxy_rule_group_name = "${var.name}-b"
  tags = {
    Env = "test"
  }
}

data "alicloud_epg_egress_proxy_rule_groups" "by_name" {
  name = "${var.name}-a"
  depends_on = [
    alicloud_epg_egress_proxy_rule_group.a,
    alicloud_epg_egress_proxy_rule_group.b,
  ]
}

data "alicloud_epg_egress_proxy_rule_groups" "by_name_missing" {
  name = "${var.name}-missing"
  depends_on = [
    alicloud_epg_egress_proxy_rule_group.a,
    alicloud_epg_egress_proxy_rule_group.b,
  ]
}

data "alicloud_epg_egress_proxy_rule_groups" "by_status" {
  status     = "Available"
  name_regex = "^%s-"
  depends_on = [
    alicloud_epg_egress_proxy_rule_group.a,
    alicloud_epg_egress_proxy_rule_group.b,
  ]
}

data "alicloud_epg_egress_proxy_rule_groups" "by_status_empty" {
  status     = "Provisioning"
  name_regex = "^%s-"
  depends_on = [
    alicloud_epg_egress_proxy_rule_group.a,
    alicloud_epg_egress_proxy_rule_group.b,
  ]
}

data "alicloud_epg_egress_proxy_rule_groups" "by_ids" {
  ids = [%s]
  depends_on = [
    alicloud_epg_egress_proxy_rule_group.a,
    alicloud_epg_egress_proxy_rule_group.b,
  ]
}

data "alicloud_epg_egress_proxy_rule_groups" "missing" {
  ids = ["eprg-00000000000000000001"]
}

data "alicloud_epg_egress_proxy_rule_groups" "batch_ids" {
  ids = concat([alicloud_epg_egress_proxy_rule_group.a.id], [for i in range(20) : format("eprg-%%016x", i)])
  depends_on = [
    alicloud_epg_egress_proxy_rule_group.a,
    alicloud_epg_egress_proxy_rule_group.b,
  ]
}
`, name, name, name, idsOrder)
}

func testAccEpgEgressProxyRuleGroupsFilterIdentity() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		module := s.RootModule()
		resourceA := module.Resources["alicloud_epg_egress_proxy_rule_group.a"]
		resourceB := module.Resources["alicloud_epg_egress_proxy_rule_group.b"]
		if resourceA == nil || resourceB == nil {
			return fmt.Errorf("expected both filter rule group resources in state")
		}
		expected := map[string]*terraform.ResourceState{
			resourceA.Primary.ID: resourceA,
			resourceB.Primary.ID: resourceB,
		}
		for _, dataSource := range []string{
			"data.alicloud_epg_egress_proxy_rule_groups.by_ids",
			"data.alicloud_epg_egress_proxy_rule_groups.by_status",
		} {
			state := module.Resources[dataSource]
			if state == nil {
				return fmt.Errorf("data source %s not found in state", dataSource)
			}
			if got := state.Primary.Attributes["ids.#"]; got != "2" {
				return fmt.Errorf("%s ids.# = %q, want 2", dataSource, got)
			}
			if got := state.Primary.Attributes["rule_groups.#"]; got != "2" {
				return fmt.Errorf("%s rule_groups.# = %q, want 2", dataSource, got)
			}
			seen := map[string]bool{}
			for i := 0; i < 2; i++ {
				prefix := fmt.Sprintf("rule_groups.%d.", i)
				id := state.Primary.Attributes[prefix+"id"]
				owner := expected[id]
				if owner == nil {
					return fmt.Errorf("%s rule_groups.%d.id = %q, want one of the created rule groups", dataSource, i, id)
				}
				if seen[id] {
					return fmt.Errorf("%s returned duplicate rule group %q", dataSource, id)
				}
				seen[id] = true
				if got := state.Primary.Attributes[prefix+"egress_proxy_rule_group_id"]; got != id {
					return fmt.Errorf("%s rule_groups.%d.egress_proxy_rule_group_id = %q, want %q", dataSource, i, got, id)
				}
				if got := state.Primary.Attributes[prefix+"create_time"]; got == "" || !epgCreateTimeRegexp.MatchString(got) || got != owner.Primary.Attributes["create_time"] {
					return fmt.Errorf("%s rule_groups.%d.create_time = %q, want the created value %q", dataSource, i, got, owner.Primary.Attributes["create_time"])
				}
				if got := state.Primary.Attributes[prefix+"resource_group_id"]; got == "" || got != owner.Primary.Attributes["resource_group_id"] {
					return fmt.Errorf("%s rule_groups.%d.resource_group_id = %q, want the created value %q", dataSource, i, got, owner.Primary.Attributes["resource_group_id"])
				}
				if got := state.Primary.Attributes[prefix+"tags.Env"]; got != "test" {
					return fmt.Errorf("%s rule_groups.%d.tags.Env = %q, want test", dataSource, i, got)
				}
			}
			for i := 0; i < 2; i++ {
				id := state.Primary.Attributes[fmt.Sprintf("ids.%d", i)]
				if expected[id] == nil {
					return fmt.Errorf("%s ids.%d = %q, want one of the created rule groups", dataSource, i, id)
				}
			}
		}
		byName := module.Resources["data.alicloud_epg_egress_proxy_rule_groups.by_name"]
		if byName == nil {
			return fmt.Errorf("data source by_name not found in state")
		}
		if got := byName.Primary.Attributes["rule_groups.0.id"]; got != resourceA.Primary.ID {
			return fmt.Errorf("by_name rule_groups.0.id = %q, want %q", got, resourceA.Primary.ID)
		}
		if got := byName.Primary.Attributes["rule_groups.0.create_time"]; got != resourceA.Primary.Attributes["create_time"] {
			return fmt.Errorf("by_name rule_groups.0.create_time = %q, want the created value %q", got, resourceA.Primary.Attributes["create_time"])
		}
		if got := byName.Primary.Attributes["rule_groups.0.tags.Env"]; got != "test" {
			return fmt.Errorf("by_name rule_groups.0.tags.Env = %q, want test", got)
		}
		return nil
	}
}

func testAccEpgEgressProxyRuleGroupsDataSource(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
}

data "alicloud_epg_egress_proxy_rule_groups" "default" {
  name_regex = "^%s$"
  depends_on = [alicloud_epg_egress_proxy_rule_group.default]
}
`, name, name)
}
