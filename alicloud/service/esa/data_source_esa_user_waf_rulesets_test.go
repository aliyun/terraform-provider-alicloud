package esa_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// TestAccAliCloudEsaUserWafRulesetsDataSource_basic creates two rulesets under
// one ESA instance — first enabled, second disabled — and reads them back
// through the data source with each applicable filter. The provider-side
// filters (ids, name_regex, status) and the server-side arguments (phase and
// the QueryArgs-packed query_name_like, query_order_by, query_desc) are each
// exercised with a real value; steps that return a subset assert the exact
// members, proving the filters do not leak the other candidate, and the
// no-match name_regex step asserts an empty result. Steps 1, 2 and 5 return
// exactly the first ruleset, step 3 returns none, the status step (step 4)
// returns exactly the second, and the phase step returns both of this test's
// http_custom rulesets. An output_file step verifies the exported JSON carries
// the matched ids.
//
// The ordering steps exercise the QueryArgs OrderBy/Desc parameters. The live
// service accepts them but currently returns the list in its default order
// regardless of Desc (verified directly against ListUserWafRulesets on
// 2026-12-03: Desc=true still returned ascending ids), so these steps assert
// the parameters are accepted and the scoped result still contains exactly the
// two rulesets, without asserting a direction the service does not apply. They
// scope the list with name_regex because the parent instance is an existing
// shared enterprise-plan site rather than an instance created by this test;
// the provider applies name_regex after the server returns the paginated list,
// so the two remaining entries are exactly the rulesets this test created.
func TestAccAliCloudEsaUserWafRulesetsDataSource_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	nameFirst := fmt.Sprintf("tf-testacc%sEsaUserWafRulesetA%d", acctest.DefaultRegionToTest, rand)
	nameSecond := fmt.Sprintf("tf-testacc%sEsaUserWafRulesetB%d", acctest.DefaultRegionToTest, rand)

	idsQuery := `
  ids         = [alicloud_esa_user_waf_ruleset.first.id]
`
	nameRegexQuery := fmt.Sprintf(`
  name_regex  = "^%s$"
`, nameFirst)
	noMatchRegexQuery := fmt.Sprintf(`
  name_regex  = "^tf-testacc-nonexistent%d$"
`, rand)
	// The status step is scoped to the same two candidate names (the parent
	// site instance is shared), so a disabled ruleset created by another test
	// on the same instance cannot inflate the expected single result.
	statusQuery := fmt.Sprintf(`
  name_regex  = "^(%s|%s)$"
  status      = "off"
`, nameFirst, nameSecond)
	nameLikeQuery := fmt.Sprintf(`
  query_name_like = "UserWafRulesetA%d"
`, rand)
	// phase is a server-side filter of ListUserWafRulesets; both rulesets are
	// http_custom, and name_regex keeps another test's ruleset on the shared
	// enterprise-plan instance out of the expected set.
	phaseQuery := fmt.Sprintf(`
  phase      = "http_custom"
  name_regex = "^(%s|%s)$"
`, nameFirst, nameSecond)
	// output_file covers the export path: the data source writes the matched
	// rules to the file and the check reads it back.
	outputFile := filepath.Join(os.TempDir(), fmt.Sprintf("tf-testacc-esa-user-waf-rulesets-%d.json", rand))
	outputFileQuery := fmt.Sprintf(`
  name_regex  = "^(%s|%s)$"
  output_file = "%s"
`, nameFirst, nameSecond, outputFile)
	// The ordering steps also scope the list to this test's two rulesets with
	// name_regex: the parent enterprise-plan site instance is shared, so an
	// unfiltered list could include rulesets created by another test.
	orderByDescQuery := fmt.Sprintf(`
  name_regex     = "^(%s|%s)$"
  query_order_by = "id"
  query_desc     = true
`, nameFirst, nameSecond)
	orderByQuery := fmt.Sprintf(`
  name_regex     = "^(%s|%s)$"
  query_order_by = "id"
`, nameFirst, nameSecond)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, idsQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.0.name", nameFirst),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.0.phase", "http_custom"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.0.status", "on"),
					resource.TestCheckResourceAttrPair("data.alicloud_esa_user_waf_rulesets.query", "sets.0.id", "alicloud_esa_user_waf_ruleset.first", "id"),
				),
			},
			{
				// provider-side exact regex: only the first ruleset matches,
				// proving the second candidate is filtered out.
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, nameRegexQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.0.name", nameFirst),
				),
			},
			{
				// provider-side regex with no candidate match: a legal
				// non-matching condition must return an empty result.
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, noMatchRegexQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "names.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.#", "0"),
				),
			},
			{
				// provider-side status filter: only the second (disabled)
				// ruleset matches.
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, statusQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.0.name", nameSecond),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.0.status", "off"),
				),
			},
			{
				// server-side NameLike: the substring is unique to the first
				// ruleset's name (the second ruleset's name differs by the
				// letter before the shared random suffix).
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, nameLikeQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.0.name", nameFirst),
				),
			},
			{
				// server-side phase filter: both rulesets are http_custom, so
				// the scoped result still contains exactly the two rulesets.
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, phaseQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "2"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "names.#", "2"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.#", "2"),
					userWafRulesetsMemberCheck("data.alicloud_esa_user_waf_rulesets.query",
						"alicloud_esa_user_waf_ruleset.first", "alicloud_esa_user_waf_ruleset.second"),
				),
			},
			{
				// output_file writes the matched rules to the configured file;
				// the check reads the file back and asserts both ids.
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, outputFileQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "2"),
					userWafRulesetsOutputFileCheck("data.alicloud_esa_user_waf_rulesets.query", outputFile),
				),
			},
			{
				// query_order_by=id with Desc=true reaches the service; the
				// service currently accepts the argument without reordering
				// the list (see the function comment), so assert membership.
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, orderByDescQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "2"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "names.#", "2"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.#", "2"),
					userWafRulesetsMemberCheck("data.alicloud_esa_user_waf_rulesets.query",
						"alicloud_esa_user_waf_ruleset.first", "alicloud_esa_user_waf_ruleset.second"),
				),
			},
			{
				// The same query without Desc packed (the DS only encodes Desc
				// when true); the accepted result is the same member set.
				Config: testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, orderByQuery),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "ids.#", "2"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "names.#", "2"),
					resource.TestCheckResourceAttr("data.alicloud_esa_user_waf_rulesets.query", "sets.#", "2"),
					userWafRulesetsMemberCheck("data.alicloud_esa_user_waf_rulesets.query",
						"alicloud_esa_user_waf_ruleset.first", "alicloud_esa_user_waf_ruleset.second"),
				),
			},
		},
	})
}

func testAccEsaUserWafRulesetsDataSourceConfig(nameFirst, nameSecond, extraQuery string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

resource "alicloud_esa_user_waf_ruleset" "first" {
  instance_id = data.alicloud_esa_sites.default.sites.0.instance_id
  phase       = "http_custom"
  name        = "%s"
  expression  = "http.request.method eq \"GET\""
}

resource "alicloud_esa_user_waf_ruleset" "second" {
  instance_id = data.alicloud_esa_sites.default.sites.0.instance_id
  phase       = "http_custom"
  name        = "%s"
  expression  = "http.request.method eq \"GET\""
  status      = "off"
}

data "alicloud_esa_user_waf_rulesets" "query" {
  instance_id = data.alicloud_esa_sites.default.sites.0.instance_id%s
}
`, nameFirst, nameFirst, nameSecond, extraQuery)
}

// userWafRulesetsMemberCheck asserts the data source returned exactly the two
// rulesets this test created, independent of order. The live service accepts
// the QueryArgs OrderBy/Desc values but currently returns the default order
// regardless of Desc (verified against ListUserWafRulesets on 2026-12-03), so
// the ordering steps lock the member set instead of a direction the service
// does not apply.
func userWafRulesetsMemberCheck(dataSourceId, firstResourceId, secondResourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ds, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("data source %s not found in state", dataSourceId)
		}
		if ds.Primary == nil {
			return fmt.Errorf("data source %s has no primary state", dataSourceId)
		}
		attrs := ds.Primary.Attributes
		count, err := strconv.Atoi(attrs["ids.#"])
		if err != nil {
			return fmt.Errorf("%s: ids.# %q is not a number: %s", dataSourceId, attrs["ids.#"], err)
		}
		if count != 2 {
			return fmt.Errorf("%s: expected 2 ids, got %d", dataSourceId, count)
		}
		got := make(map[string]bool, count)
		for i := 0; i < count; i++ {
			got[attrs[fmt.Sprintf("ids.%d", i)]] = true
		}
		for _, resourceId := range []string{firstResourceId, secondResourceId} {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok || rs.Primary == nil {
				return fmt.Errorf("resource %s not found in state", resourceId)
			}
			id := rs.Primary.Attributes["id"]
			if !got[id] {
				return fmt.Errorf("%s: missing ruleset %q in %v", dataSourceId, id, attrs["ids.#"])
			}
		}
		return nil
	}
}

// userWafRulesetsOutputFileCheck reads the data source output_file and asserts
// it contains every id the data source matched (the file is written by the
// provider during the read).
func userWafRulesetsOutputFileCheck(dataSourceId, path string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading output_file %s: %s", path, err)
		}
		ds, ok := s.RootModule().Resources[dataSourceId]
		if !ok || ds.Primary == nil {
			return fmt.Errorf("data source %s not found in state", dataSourceId)
		}
		count, err := strconv.Atoi(ds.Primary.Attributes["ids.#"])
		if err != nil {
			return fmt.Errorf("%s: ids.# %q is not a number: %s", dataSourceId, ds.Primary.Attributes["ids.#"], err)
		}
		for i := 0; i < count; i++ {
			id := ds.Primary.Attributes[fmt.Sprintf("ids.%d", i)]
			if id != "" && !strings.Contains(string(raw), id) {
				return fmt.Errorf("output_file %s does not contain ruleset id %q", path, id)
			}
		}
		return nil
	}
}
