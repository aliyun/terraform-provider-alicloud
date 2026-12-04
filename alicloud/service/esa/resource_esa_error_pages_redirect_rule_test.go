// Package esa. This file is generated automatically. Please do not modify it manually, thank you!
// Protocol 5: the resource serves plain List/Object attributes behind the
// provider's tf5muxserver, so the checks below use flat element objects
// instead of nested-attribute matchers.
package esa_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Test Esa ErrorPagesRedirectRule. >>> Resource test cases, automatically generated.
// Case resource_ErrorPagesRedirectRule_test 12504
//
// FV-02/T03: every successful create/update step is followed by its own
// ImportStateVerify step (every schema attribute is read back by
// GetErrorPagesRedirectRule, so no create-only contract exception
// applies).
// FV-03/T01: basic starts from the rule-based minimal config and then covers
// configured -> different value -> removed -> reconfigured for the plain
// Optional+Computed attributes. The trio is genuinely optional: a create
// that omits all three (only site_id + error_pages_redirect) creates a
// site-level global configuration — config_type reads back "global" and
// GetErrorPagesRedirectRule does not return Rule/RuleName/RuleEnable for
// it, so the trio settles to null in state. The round-1 probe that
// reported a 400 rejection for that payload does not reproduce with the
// key-omitting payload the provider sends; the real ACC lifecycle is what
// globalConfig12504 pins (create/refresh/import/update/empty-plan for the
// global shape), and the retained-after-removal side (the plan keeps known
// values, so update never carries a rule-less payload against a
// rule-based config) is pinned by basic12504's removed step.
func TestAccAliCloudEsaErrorPagesRedirectRule_basic12504(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccesa%d", r)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaErrorPagesRedirectRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudEsaErrorPagesRedirectRule_basic12504_minimalLegal(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "config_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "off"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.host eq \"video.example.com\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", name),
					// sequence is not sent on create (config null) and the service
					// auto-assigns it by creation order; this is the first rule of
					// the fresh site, so the assigned value is 1.
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccAliCloudEsaErrorPagesRedirectRule_basic12504_modified(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.request.uri eq \"/content?page=1234\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// FV-03/T02: configured -> removed. rule/rule_enable/rule_name are
				// Optional+Computed, so dropping them from the config keeps the
				// prior values (empty plan, no update RPC); the assertions pin
				// that retention semantics instead of expecting a server reset.
				// The resource stays rule-based here: the provider keeps
				// sending the retained plan values, so this is distinct from
				// globalConfig12504, which pins a config that never had the
				// trio in the first place.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_basic12504_removed(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.request.uri eq \"/content?page=1234\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// FV-03/T01: removed -> reconfigured, closing the loop back to the
				// minimal legal values through a real in-place update.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_basic12504_minimalLegal(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "off"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.host eq \"video.example.com\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", name),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// FV-03/T01: complete first step configures every applicable attribute,
// then exercises the update transitions, the error_pages_redirect
// N -> 1 -> N resize, an explicit-sequence update round-trip, the
// site_version retention under a real update, and the configured ->
// removed transition for the two Optional+Computed integers.
// sequence is in-place: UpdateErrorPagesRedirectRule carries Sequence and
// FV-05 wired the update gate, so a sequence-only change converges (the
// converging value change is covered by multiRuleSequence12504 below);
// a recreate could never converge because CreateErrorPagesRedirectRule
// ignores a requested Sequence and auto-assigns it by creation order.
// site_version is ForceNew (FV-06): the UpdateErrorPagesRedirectRule
// parameter table (7 parameters) has no SiteVersion, so a changed value
// can only converge through a recreate, matching the family
// alicloud_esa_cache_rule whose site_version is ForceNew. Sequence is
// the effective rank (1..N) among the site's rules, service-normalized:
// an in-range move is honored (probe: 3 -> 1 reflected), but requesting
// a rank the sole rule cannot hold is a silent no-op — ACC 33489 step 11
// configured sequence=2 on the only rule of the site, UpdateErrorPages-
// RedirectRule accepted it without error and GetErrorPagesRedirectRule
// still returned 1. This single-rule suite therefore pins the achievable
// contract (rank 1) and proves the retention semantics through the plan
// checks: removing a configured Optional+Computed value keeps the state
// value, planning Update/Noop rather than Replace.
func TestAccAliCloudEsaErrorPagesRedirectRule_complete12504(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccesa%d", r)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaErrorPagesRedirectRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudEsaErrorPagesRedirectRule_complete12504_full(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "off"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.host eq \"video.example.com\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", name),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "3"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.status_code", "400"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.target_url", "https://example.com/test"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.status_code", "503"),
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "config_id"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("config_type"), knownvalue.NotNull()),
				},
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccAliCloudEsaErrorPagesRedirectRule_complete12504_enabled(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.host eq \"video.example.com\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "3"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.status_code", "400"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.target_url", "https://example.com/test"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.status_code", "503"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccAliCloudEsaErrorPagesRedirectRule_complete12504_uriRule(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.request.uri eq \"/content?page=1234\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "3"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.status_code", "400"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.target_url", "https://example.com/test"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.status_code", "503"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccAliCloudEsaErrorPagesRedirectRule_complete12504_single(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.request.uri eq \"/content?page=1234\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/test"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "404"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// FV-03/T02: error_pages_redirect 1 -> N expansion back to a
				// three-element set with distinct values.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_complete12504_expanded(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.request.uri eq \"/content?page=1234\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "3"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.status_code", "400"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.target_url", "https://example.com/test"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.status_code", "503"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// FV-03/T02: sequence stays a service-normalized rank: the sole
				// rule of the site holds rank 1, and requesting a different
				// rank for it is a silent service no-op (ACC 33489 step 11:
				// Update with Sequence=2 returned no error, Get still read 1),
				// so a value-changing sequence step cannot converge on a
				// single-rule site (multiRuleSequence12504 covers the
				// converging value change on a two-rule site). This step pins
				// the achievable contract — an explicitly configured rank
				// consistent with the auto-assigned one, carried through a
				// real Update round-trip driven by the rule_name suffix
				// change (-mod -> -mod1); sequence itself contributes no
				// diff. The removal steps below prove the retention
				// semantics: dropping a configured Optional+Computed value
				// keeps the state value, planning Update/Noop rather than
				// Replace.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_complete12504_sequenceUpdated(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.default", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.request.uri eq \"/content?page=1234\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod1", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "3"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.status_code", "400"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.target_url", "https://example.com/test"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.status_code", "503"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// FV-03/T02 + FV-06: site_version is ForceNew — the
				// UpdateErrorPagesRedirectRule parameter table has no
				// SiteVersion, so a value change plans a recreate. A 0 -> 1
				// value change is untestable here: the test account has no
				// version-managed site and Create rejects SiteVersion=1 on
				// regular sites (probe: 400 VersionNotValid). Removal is not a
				// value change for an Optional+Computed attribute: the plan
				// keeps the state value, so while the rule_name change forces
				// a real update the retained site_version (0) is carried
				// through the update and read back without triggering the
				// replacement.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_complete12504_siteVersionRemoved(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.default", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.request.uri eq \"/content?page=1234\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod2", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "3"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.status_code", "400"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.target_url", "https://example.com/test"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.status_code", "503"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// FV-03/T02: configured -> removed for both Optional+Computed
				// integers. Null config values keep the state values, so the plan
				// is empty (no update, no replace) and the retained sequence (1)
				// and site_version (0) stay readable in state.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_complete12504_optionalIntsRemoved(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.default", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "on"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule", "(http.request.uri eq \"/content?page=1234\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", fmt.Sprintf("%s-mod2", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "3"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.1.status_code", "400"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.target_url", "https://example.com/test"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.2.status_code", "503"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// FV-05: a sequence-only value change on a multi-rule site converges
// through UpdateErrorPagesRedirectRule. The update gate previously fired
// only on error_pages_redirect/rule_enable/rule_name/rule changes, so a
// config whose only diff was sequence planned an update that never called
// the API; the post-apply Get then disagreed with the plan and the apply
// failed deterministically with "Provider produced inconsistent result
// after apply". A single-rule site cannot exercise the path (an
// out-of-rank value is a silent service no-op, see complete12504), so
// this suite provisions two rules on one site: depends_on pins the
// creation order, and the service assigns sequence by creation order
// (gap#12), making the ranks deterministic (first=1, second=2). The
// second rule then moves to rank 1 with sequence as its ONLY config diff
// — an in-range move the service honors (probe: 3 -> 1 reflected). The
// displaced rule's own rank is decided by the service re-normalization
// and is deliberately not pinned after the move.
func TestAccAliCloudEsaErrorPagesRedirectRule_multiRuleSequence12504(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccesa%d", r)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaErrorPagesRedirectRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudEsaErrorPagesRedirectRule_multiRuleSequence12504_pair(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.first", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule_enable", "off"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule", "(http.host eq \"video.example.com\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule_name", fmt.Sprintf("%s-a", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "error_pages_redirect.0.status_code", "500"),
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.second", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule_enable", "off"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule", "(http.host eq \"video.example.com\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule_name", fmt.Sprintf("%s-b", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "sequence", "2"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.0.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.0.status_code", "404"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.first",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.second",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// FV-05: sequence (2 -> 1) is the only diff on the second
				// rule; the first rule's config is byte-identical, so the
				// plan must stay a no-op for it and an update for the second.
				// Without the gate wiring this apply fails with "Provider
				// produced inconsistent result after apply" (planned
				// sequence 1, GetErrorPagesRedirectRule still reading 2).
				Config: testAccAliCloudEsaErrorPagesRedirectRule_multiRuleSequence12504_sequenceMoved(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.first", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.second", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					// The convergence proof: the moved rule reads back the
					// requested rank from the update's post-apply Get.
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule_name", fmt.Sprintf("%s-b", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule_enable", "off"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.0.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.0.status_code", "404"),
					// The first rule is untouched by the apply; its sequence
					// is re-ranked service-side by the move and is not
					// asserted here (see the import step below).
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule_name", fmt.Sprintf("%s-a", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule_enable", "off"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.second",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// The move displaces the first rule to a rank decided by the
				// service re-normalization, so sequence is the one attribute
				// that cannot be pinned for it; every other attribute is
				// import-verified.
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.first",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"sequence"},
			},
		},
	})
}

// F-01: creating with a configured sequence that differs from the
// service-assigned rank must converge in the same apply. CreateErrorPages-
// RedirectRule ignores a requested Sequence (gap#12) and assigns the rank
// by creation order, so the second rule below is created holding rank 2
// while its config requests sequence 1; the create path reconciles the
// divergence with an immediate UpdateErrorPagesRedirectRule (Update honors
// in-range values, FV-05) and re-reads, so the apply finishes with
// state.sequence == plan.sequence == 1. Before the reconcile the same
// config failed deterministically with "Provider produced inconsistent
// result after apply" (plan 1 vs Get-returned 2), tainted the resource and
// the unchanged config kept proposing a recreate. The follow-up step
// re-applies the byte-identical config and pins a no-op plan for both
// rules — the same-config convergence F-01 requires, with no recreate and
// no perpetual drift. The first rule is displaced by the move and
// re-ranked service-side, so its sequence is the one attribute not pinned
// (the same convention as multiRuleSequence12504).
func TestAccAliCloudEsaErrorPagesRedirectRule_createSequenceMismatch12504(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccesa%d", r)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaErrorPagesRedirectRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudEsaErrorPagesRedirectRule_createSequenceMismatch12504_pair(name),
				Check: resource.ComposeTestCheckFunc(
					// The F-01 convergence proof: the second rule reads back
					// the requested rank from the create path's
					// post-reconcile Get, not the creation-assigned 2.
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "sequence", "1"),
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.second", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule_enable", "off"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule", "(http.host eq \"video.example.com\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule_name", fmt.Sprintf("%s-b", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "site_version", "0"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.0.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "error_pages_redirect.0.status_code", "404"),
					// The first rule is untouched by this apply; its
					// sequence is re-ranked service-side by the move and
					// is deliberately not pinned (see the import step
					// below and multiRuleSequence12504).
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.first", "site_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule_enable", "off"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule", "(http.host eq \"video.example.com\")"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule_name", fmt.Sprintf("%s-a", name)),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.second",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// The move displaces the first rule to a rank decided by the
				// service re-normalization, so sequence is the one attribute
				// that cannot be pinned for it; every other attribute is
				// import-verified.
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.first",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"sequence"},
			},
			{
				// F-01: the byte-identical config must plan a no-op for both
				// rules — no recreate proposal, no perpetual drift. The
				// refresh reads the remote truth (the converged rank 1 for
				// the second rule, the re-normalized rank for the first) and
				// neither resource shows a config diff.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_createSequenceMismatch12504_pair(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.first", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.second", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.second", "rule_name", fmt.Sprintf("%s-b", name)),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.first", "rule_name", fmt.Sprintf("%s-a", name)),
				),
			},
		},
	})
}

// updateSequenceUnreachable12504 pins the update half of the sequence
// contract. UpdateErrorPagesRedirectRule reports success even for a rank the
// rule cannot hold (probe ACC 33489 step 11, and the formal review's
// real-cloud reproduction: single-rule site, sequence 1→2, HTTP 200, the
// follow-up Get still returned 1). Writing that Get result straight back
// diverged from the plan, so Core failed the apply with the generic
// "Provider produced inconsistent result after apply" and every re-apply of
// the same config failed the same way (formal review F-01 on head
// 2977aec8e). The Update tail now persists the truthful remote state first
// and fails with the explicit, actionable error the sequence description
// promises; this suite asserts the error, the post-failure recovery, and
// that the state never claims the unreachable rank.
func TestAccAliCloudEsaErrorPagesRedirectRule_updateSequenceUnreachable12504(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccesa%d", r)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaErrorPagesRedirectRuleDestroy,
		Steps: []resource.TestStep{
			{
				// A single rule on a fresh site: the configured rank 1 equals
				// the creation-assigned rank, so the create-path reconcile is
				// a no-op and the state carries sequence 1.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_updateSequenceUnreachable12504_sequence(name, 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_name", name),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "rule_enable", "off"),
				),
			},
			{
				// sequence 1→2 on the only rule of the site: the service
				// reports success but keeps the rank, so the apply must fail
				// with the explicit not-achievable error (not the generic
				// inconsistent-result crash); the state keeps the truthful
				// remote rank 1.
				Config:      testAccAliCloudEsaErrorPagesRedirectRule_updateSequenceUnreachable12504_sequence(name, 2),
				ExpectError: regexp.MustCompile("sequence 2 is not achievable"),
			},
			{
				// The failure must not leave a perpetual drift: applying a
				// reachable config right after the explicit error plans a
				// no-op (state rank 1 == config 1) — the re-apply failure
				// loop the review reproduced on the unfixed code is gone.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_updateSequenceUnreachable12504_sequence(name, 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.default", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "sequence", "1"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// TestAccAliCloudEsaErrorPagesRedirectRule_globalConfig12504 pins the real
// lifecycle of the rule-less "global configuration" the API docs describe:
// a create carrying only site_id + error_pages_redirect (no
// rule/rule_name/rule_enable) creates a site-level global configuration,
// and GetErrorPagesRedirectRule does not return the trio for it, so the
// final state carries no unknown values and the three attributes settle to
// null with config_type "global" (MR review 262907867 round 2: the
// round-1 probe conclusion that this payload is rejected could not be
// reproduced — the real ACC create succeeds — so the regression pins the
// supported behavior end to end: create with the real Get field shape,
// import of the global configuration, a same-config empty plan, and a
// global-shaped update that only changes error_pages_redirect). The
// rule-based side and the trio retention semantics are pinned by
// basic12504.
func TestAccAliCloudEsaErrorPagesRedirectRule_globalConfig12504(t *testing.T) {
	r := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccesa%d", r)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaErrorPagesRedirectRuleDestroy,
		Steps: []resource.TestStep{
			{
				// The global-config create shape: only site_id and
				// error_pages_redirect. The plan's trio is unknown, the
				// create request omits the three keys entirely, and the
				// service creates a site-level global configuration. The
				// real Get field shape is pinned directly: config_type
				// "global" and the trio null (the known-only backfill keeps
				// them out of the final state instead of copying the
				// plan's unknown values).
				Config: testAccAliCloudEsaErrorPagesRedirectRule_globalConfig12504_global(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("config_type"), knownvalue.StringExact("global")),
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("rule"), knownvalue.Null()),
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("rule_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("rule_enable"), knownvalue.Null()),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "site_id"),
					resource.TestCheckResourceAttrSet("alicloud_esa_error_pages_redirect_rule.default", "config_id"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo/bar"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "500"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Empty-plan regression: re-applying the same global config
				// plans a no-op — the null trio and the Get response shape
				// produce no perpetual diff.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_globalConfig12504_global(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("alicloud_esa_error_pages_redirect_rule.default", plancheck.ResourceActionNoop),
					},
				},
			},
			{
				// Global-shaped update: only error_pages_redirect changes;
				// the trio stays omitted from the config, so the update
				// request keeps the global payload shape and the resource
				// stays a site-level global configuration.
				Config: testAccAliCloudEsaErrorPagesRedirectRule_globalConfig12504_globalUpdated(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("config_type"), knownvalue.StringExact("global")),
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("rule"), knownvalue.Null()),
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("rule_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("alicloud_esa_error_pages_redirect_rule.default", tfjsonpath.New("rule_enable"), knownvalue.Null()),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.#", "1"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.target_url", "https://example.com/foo"),
					resource.TestCheckResourceAttr("alicloud_esa_error_pages_redirect_rule.default", "error_pages_redirect.0.status_code", "404"),
				),
			},
			{
				ResourceName:            "alicloud_esa_error_pages_redirect_rule.default",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// testAccCheckEsaErrorPagesRedirectRuleDestroy asserts that every ESA Error
// Pages Redirect Rule created during the test is gone after destruction. It is
// what makes a no-op Delete (one that returns nil without issuing the RPC)
// fail the suite: the resource would still exist and be reported here.
func testAccCheckEsaErrorPagesRedirectRuleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_esa_error_pages_redirect_rule" {
			continue
		}
		object, err := esa.DescribeErrorPagesRedirectRule(context.Background(), client, rs.Primary.ID, 1*time.Minute)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("checking alicloud_esa_error_pages_redirect_rule %s destroy: %s", rs.Primary.ID, err)
		}
		if object != nil {
			return fmt.Errorf("alicloud_esa_error_pages_redirect_rule %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%[1]s"
}

resource "alicloud_esa_rate_plan_instance" "resource_RatePlanInstance_test_ErrorPagesRedirectRule" {
  type         = "NS"
  auto_renew   = false
  period       = "1"
  payment_type = "Subscription"
  coverage     = "overseas"
  auto_pay     = true
  plan_name    = "high"
}

resource "alicloud_esa_site" "resource_Site_test_ErrorPagesRedirectRule" {
  site_name   = "${var.name}.cn"
  instance_id = alicloud_esa_rate_plan_instance.resource_RatePlanInstance_test_ErrorPagesRedirectRule.id
  coverage    = "overseas"
  access_type = "NS"
  flatten_mode = "flatten_at_root"
}


`, name)
}

// removed drops the rule trio from the config entirely; the framework
// keeps the retained state values in the plan, so the update request
// keeps carrying the retained trio values and the config stays
// rule-based.
func testAccAliCloudEsaErrorPagesRedirectRule_basic12504_removed(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// globalConfig is the rule-less create shape: only the Required attributes,
// no rule/rule_name/rule_enable. The service creates a site-level global
// configuration for this payload (config_type "global"; the trio is not
// returned by GetErrorPagesRedirectRule for it and settles to null);
// globalConfig12504 pins that lifecycle.
func testAccAliCloudEsaErrorPagesRedirectRule_globalConfig12504_global(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// globalUpdated keeps the rule-less shape and changes only the
// error_pages_redirect entry, so the update request carries the global
// payload (trio keys omitted) and the resource stays a site-level global
// configuration.
func testAccAliCloudEsaErrorPagesRedirectRule_globalConfig12504_globalUpdated(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo"
            status_code = "404"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// minimalLegal is the rule-based create shape: the Required attributes
// plus the rule trio (rule_enable + rule + rule_name); the rule-less
// (global) counterpart is globalConfig12504_global.
func testAccAliCloudEsaErrorPagesRedirectRule_basic12504_minimalLegal(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        rule_name = "${var.name}"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

func testAccAliCloudEsaErrorPagesRedirectRule_basic12504_modified(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "on"

        rule = "(http.request.uri eq \"/content?page=1234\")"

        rule_name = "${var.name}-mod"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

func testAccAliCloudEsaErrorPagesRedirectRule_complete12504_full(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        sequence = 1

        site_version = 0

        rule_name = "${var.name}"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
        {
            target_url = "https://example.com/foo"
            status_code = "400"
        },
        {
            target_url = "https://example.com/test"
            status_code = "503"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

func testAccAliCloudEsaErrorPagesRedirectRule_complete12504_enabled(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "on"

        rule = "(http.host eq \"video.example.com\")"

        sequence = 1

        site_version = 0

        rule_name = "${var.name}-mod"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
        {
            target_url = "https://example.com/foo"
            status_code = "400"
        },
        {
            target_url = "https://example.com/test"
            status_code = "503"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

func testAccAliCloudEsaErrorPagesRedirectRule_complete12504_uriRule(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "on"

        rule = "(http.request.uri eq \"/content?page=1234\")"

        sequence = 1

        site_version = 0

        rule_name = "${var.name}-mod"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
        {
            target_url = "https://example.com/foo"
            status_code = "400"
        },
        {
            target_url = "https://example.com/test"
            status_code = "503"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

func testAccAliCloudEsaErrorPagesRedirectRule_complete12504_single(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "on"

        rule = "(http.request.uri eq \"/content?page=1234\")"

        sequence = 1

        site_version = 0

        rule_name = "${var.name}-mod"

        error_pages_redirect = [
        {
            target_url = "https://example.com/test"
            status_code = "404"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

func testAccAliCloudEsaErrorPagesRedirectRule_complete12504_expanded(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "on"

        rule = "(http.request.uri eq \"/content?page=1234\")"

        sequence = 1

        site_version = 0

        rule_name = "${var.name}-mod"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
        {
            target_url = "https://example.com/foo"
            status_code = "400"
        },
        {
            target_url = "https://example.com/test"
            status_code = "503"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// sequenceUpdated pins the achievable sequence contract (rank 1, equal to
// the auto-assigned one) and rides a real update driven by the rule_name
// suffix change; a value the sole rule cannot hold is a service no-op, so
// sequence itself contributes no diff here (the converging value change
// is covered by multiRuleSequence12504).
func testAccAliCloudEsaErrorPagesRedirectRule_complete12504_sequenceUpdated(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "on"

        rule = "(http.request.uri eq \"/content?page=1234\")"

        sequence = 1

        site_version = 0

        rule_name = "${var.name}-mod1"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
        {
            target_url = "https://example.com/foo"
            status_code = "400"
        },
        {
            target_url = "https://example.com/test"
            status_code = "503"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// siteVersionRemoved omits site_version from the config; the rule_name
// change keeps this step a real update so the retained site_version (0) is
// proven to survive an actual UpdateErrorPagesRedirectRule round-trip.
func testAccAliCloudEsaErrorPagesRedirectRule_complete12504_siteVersionRemoved(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "on"

        rule = "(http.request.uri eq \"/content?page=1234\")"

        sequence = 1

        rule_name = "${var.name}-mod2"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
        {
            target_url = "https://example.com/foo"
            status_code = "400"
        },
        {
            target_url = "https://example.com/test"
            status_code = "503"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// optionalIntsRemoved omits both sequence and site_version; every other
// attribute matches the previous step, so the plan is empty and both
// integers must be retained from state.
func testAccAliCloudEsaErrorPagesRedirectRule_complete12504_optionalIntsRemoved(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "on"

        rule = "(http.request.uri eq \"/content?page=1234\")"

        rule_name = "${var.name}-mod2"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
        {
            target_url = "https://example.com/foo"
            status_code = "400"
        },
        {
            target_url = "https://example.com/test"
            status_code = "503"
        },
    ]

}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// pair provisions two rules on one site. depends_on pins the creation
// order — the input the service uses to auto-assign sequence (gap#12) —
// so first reliably holds rank 1 and second rank 2 after create.
func testAccAliCloudEsaErrorPagesRedirectRule_multiRuleSequence12504_pair(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "first" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        rule_name = "${var.name}-a"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
    ]
}

resource "alicloud_esa_error_pages_redirect_rule" "second" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        rule_name = "${var.name}-b"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo"
            status_code = "404"
        },
    ]

        depends_on = [alicloud_esa_error_pages_redirect_rule.first]
}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// sequenceMoved changes exactly one value on the second rule: sequence
// 2 (auto-assigned) -> 1. Rank 1 is in range on a two-rule site, so the
// service honors the move (probe: in-range 3 -> 1 reflected); this is
// the FV-05 convergence path the update gate must drive.
func testAccAliCloudEsaErrorPagesRedirectRule_multiRuleSequence12504_sequenceMoved(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "first" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        rule_name = "${var.name}-a"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
    ]
}

resource "alicloud_esa_error_pages_redirect_rule" "second" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        rule_name = "${var.name}-b"

        sequence = 1

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo"
            status_code = "404"
        },
    ]

        depends_on = [alicloud_esa_error_pages_redirect_rule.first]
}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// pairForCreateMismatch provisions two rules on one site; depends_on pins
// the creation order so the service assigns first rank 1 and second rank 2
// (gap#12). The second rule requests sequence 1 at create — a value that
// differs from the assigned rank 2, exactly the F-01 divergence the create
// path must reconcile. Rank 1 is in range on a two-rule site, so the
// service honors the create path's follow-up update and the apply
// converges with the requested rank.
func testAccAliCloudEsaErrorPagesRedirectRule_createSequenceMismatch12504_pair(name string) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "first" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        rule_name = "${var.name}-a"

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
    ]
}

resource "alicloud_esa_error_pages_redirect_rule" "second" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        rule_name = "${var.name}-b"

        sequence = 1

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo"
            status_code = "404"
        },
    ]

        depends_on = [alicloud_esa_error_pages_redirect_rule.first]
}
`, name, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// updateSequenceUnreachable12504_sequence is the single-rule config with an
// explicit sequence; rank 1 is always achievable for the sole rule, rank 2
// is not (the service normalizes sequence to 1..N over the site's rules).
func testAccAliCloudEsaErrorPagesRedirectRule_updateSequenceUnreachable12504_sequence(name string, sequence int) string {
	return fmt.Sprintf(`
%[2]s

resource "alicloud_esa_error_pages_redirect_rule" "default" {
        site_id = "${alicloud_esa_site.resource_Site_test_ErrorPagesRedirectRule.id}"

        rule_enable = "off"

        rule = "(http.host eq \"video.example.com\")"

        rule_name = "${var.name}"

        sequence = %[1]d

        error_pages_redirect = [
        {
            target_url = "https://example.com/foo/bar"
            status_code = "500"
        },
    ]
}
`, sequence, testAccAliCloudEsaErrorPagesRedirectRule_basic12504_base(name))
}

// Test Esa ErrorPagesRedirectRule. <<< Resource test cases, automatically generated.
