package esa_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudEsaUserWafRuleset_basic exercises the user/account-level WAF
// ruleset lifecycle: create with the required identity + phase + name +
// expression, update the mutable description/status fields, verify the
// remove the nested rules/shared blocks, and re-plan the same configuration to
// prove refresh convergence. It reuses the SDKv2 Describe test harness via the
// DescribeEsaUserWafRuleset method on EsaServiceV2, mirroring the site-level
// alicloud_esa_waf_ruleset test. Global WAF is an enterprise-plan capability,
// so a self-created basic plan instance cannot host the ruleset
// (CreateUserWafRuleset returns 403 Phase.NotSupport there). The parent ESA
// instance is therefore resolved from an existing enterprise-plan site through
// data.alicloud_esa_sites with plan_subscribe_type = "enterpriseplan", the same
// dependency pattern the other ESA site-level tests use.
//
// The rules and shared attributes are nested blocks: rules repeats one block
// per WafRuleConfig entry and shared carries at most one WafBatchRuleShared
// block. The provider encodes them to the JSON payload inside the resource, so
// the configuration is written with native block syntax and the state keeps the
// configured structure (write-through) instead of the API's normalized echo.
// Step 3 adds rules (with expression/action/name) and shared (with target and
// action, fields the batch object owns); step 4 re-plans the same configuration
// and asserts the same values so a refresh that keeps the applied blocks
// converges instead of drifting.
//
// Every successful apply is followed by an import step. The import step of
// terraform-plugin-testing runs terraform import in a fresh temporary working
// directory that is discarded after the step, so the main test state is
// untouched between config steps — the steps chain purely through applies, and
// the import after every step is a plain verification. ImportStateVerify
// re-imports the resource (import runs Read) and compares every attribute
// against the previous step's state except description/rules/shared: all three
// are null in an imported state because the configuration does not manage them
// before import (rules/shared are write-through; description is adopted only
// for a managed prior), so they are the precise prefix list and every other
// API-backed attribute stays verified.
// Steps 5 and 6 pin explicit position values (1, then 2) and assert the
// read-back equals each written value: position is update-only in the API, so
// the explicit non-default write is the acceptance that the write takes
// effect, distinct from the server-assigned value the earlier steps assert
// with CHECKSET. The removal step
// therefore removes description, rules, shared and position from the
// configuration: a removed description, rules and shared are cleared remotely
// (the Update call sends the explicit empty values "", "[]" and "{}" because
// the prior state still carries them), while a removed position is not sent
// (the API has no empty form value for it) and the remote ordering position is
// kept, read back from the API and asserted with CHECKSET. The cleared
// blocks are asserted with a zero element count; the nested element keys from
// the earlier steps are dropped from the cumulative check map with REMOVEKEY so
// they are not asserted against the now-empty blocks.
func TestAccAliCloudEsaUserWafRuleset_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_user_waf_ruleset.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudEsaUserWafRulesetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaUserWafRuleset")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sEsaUserWafRuleset%d", acctest.DefaultRegionToTest, rand)

	rulesBlock := []map[string]interface{}{
		{
			"name":       "tf-testacc-rule",
			"expression": "ip.src == 10.0.0.1",
			"action":     "deny",
		},
	}
	sharedBlock := []map[string]interface{}{
		{
			"target": "web",
			"action": "deny",
		},
	}
	rulesCheck := map[string]string{
		"rules.#":            "1",
		"rules.0.name":       "tf-testacc-rule",
		"rules.0.expression": "ip.src == 10.0.0.1",
		"rules.0.action":     "deny",
		"shared.target":      "web",
		"shared.action":      "deny",
	}

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudEsaUserWafRulesetBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					// The instance_id resolves through the precursor ruleset, so
					// Terraform creates the precursor first: the phase then holds
					// the precursor plus this ruleset, which bounds the explicit
					// position values below (see the precursor block in the
					// dependence template).
					"instance_id": "${alicloud_esa_user_waf_ruleset.precursor.instance_id}",
					"phase":       "http_custom",
					"name":        name,
					// expression carries an inner string literal, so the quotes are
					// HCL-escaped (\"...\"), matching the ESA expression examples in
					// the load_balancer and header-modification tests.
					"expression":  `http.request.method eq \"GET\"`,
					"description": "tf-testacc-description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"phase":       "http_custom",
						"name":        name,
						"description": "tf-testacc-description",
					}),
				),
			},
			userWafRulesetImportStep(resourceId),
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "tf-testacc-description-updated",
					"status":      "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf-testacc-description-updated",
						"phase":       "http_custom",
						"name":        name,
						"position":    acctest.CHECKSET,
					}),
				),
			},
			userWafRulesetImportStep(resourceId),
			{
				// rules and shared are added as nested blocks; the write-through
				// state keeps the configured structure, so the checks assert the
				// configured nested attributes instead of the API's re-encoded,
				// server-augmented echo (which fills in rule ids/statuses).
				Config: testAccConfig(map[string]interface{}{
					"rules":  rulesBlock,
					"shared": sharedBlock,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(rulesCheck),
				),
			},
			userWafRulesetImportStep(resourceId),
			{
				// The same configuration is planned again: the apply refreshes
				// first, and the refreshed state keeps the applied blocks
				// (write-through), so the plan converges instead of re-encoding
				// the remote echo into a permanent diff. The import step above
				// ran in its own temporary working directory and did not touch
				// the main test state, so the prior state still comes from the
				// step 3 write.
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "tf-testacc-description-updated",
						"rules.#":     "1",
					}),
				),
			},
			userWafRulesetImportStep(resourceId),
			{
				// position is update-only in the API: an explicit non-default
				// value is written through UpdateUserWafRuleset and the check
				// asserts the read-back equals the written value, proving the
				// write takes effect. The earlier steps only asserted the
				// server-assigned value (CHECKSET); these steps pin explicit
				// values. Unlike the server-assigned ordering — which drifts when
				// parallel cases create rulesets on the shared instance — the
				// written value is stored by the service for this ruleset and
				// asserted immediately after the write.
				Config: testAccConfig(map[string]interface{}{
					"position": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"position": "1",
					}),
				),
			},
			userWafRulesetImportStep(resourceId),
			{
				// A second explicit value rewrites the position again: the
				// read-back must follow the configuration, proving the attribute
				// tracks the written value rather than one lucky default.
				Config: testAccConfig(map[string]interface{}{
					"position": 2,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"position": "2",
					}),
				),
			},
			userWafRulesetImportStep(resourceId),
			{
				// description, rules, shared and position are removed from the
				// configuration while the prior state still carries the applied
				// values: the Update call sends the explicit empty values — ""
				// for description, "[]" for rules and "{}" for shared —
				// clearing the remote fields. A removed position is not sent
				// (the API has no empty form value for it): the remote ordering
				// position is kept and the Computed attribute is only asserted
				// as read back from the API. REMOVEKEY is required because the
				// harness config map is cumulative across steps; the nested
				// element keys are removed from the check map and the empty
				// blocks are asserted by a zero element count.
				Config: testAccConfig(map[string]interface{}{
					"description": acctest.REMOVEKEY,
					"rules":       acctest.REMOVEKEY,
					"shared":      acctest.REMOVEKEY,
					"position":    acctest.REMOVEKEY,
					"status":      "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":        acctest.NOSET,
						"phase":              "http_custom",
						"name":               name,
						"position":           acctest.CHECKSET,
						"rules.#":            "0",
						"rules.0.name":       acctest.REMOVEKEY,
						"rules.0.expression": acctest.REMOVEKEY,
						"rules.0.action":     acctest.REMOVEKEY,
						// NOSET asserts the shared block is gone from the state. The
						// remote clearing itself is not observable: neither the Get
						// nor the List response returns the Shared field (Get was
						// seen to omit it), so only the accepted empty payload of
						// the Update call can be trusted; the API read-back
						// limitation is documented in the resource doc.
						"shared.target": acctest.NOSET,
						"shared.action": acctest.NOSET,
					}),
				),
			},
			userWafRulesetImportStep(resourceId),
		},
	})
}

// userWafRulesetImportStep returns the import step for the user WAF ruleset
// resource. The step runs terraform import in a temporary working directory
// (discarded after the step — the main test state is untouched) and
// ImportStateVerify compares the freshly imported state with the previous
// step's state. rules and shared are contract-verified not to read back after
// import (an imported resource shows them as null until the configuration
// writes them); description has the same imported-state basis: Read adopts it
// only when the configuration already manages it, so an imported resource shows
// description as null too (unit-tested in
// TestUnitUserWafRulesetDescriptionState), which is why it is in the ignore
// list — every other attribute stays verified. position is also ignored:
// it is Optional+Computed and assigned by the service, and the other acceptance
// cases running against the shared enterprise-plan instance can change the
// ordering between the apply and the import, so the imported value is not a
// stable expectation; the apply steps assert it as read back, and the explicit
// position steps assert the written value directly.
func userWafRulesetImportStep(resourceId string) resource.TestStep {
	return resource.TestStep{
		ResourceName:            resourceId,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"description", "rules", "shared", "position"},
	}
}

// TestAccAliCloudEsaUserWafRuleset_complete configures every attribute of the
// resource in the first step — instance_id, phase, name, expression,
// description, status, position, rules and shared (status off covers the
// Create-with-explicit-status path; an explicit position covers the
// Create-then-applyPosition path) — and updates every mutable field in the
// second step, with an import step after each apply. The position values are
// bounded by the phase's ruleset count (a value past the end of the list is
// rejected with Ruleset.Position.Value.OverQuota), so the test provisions its
// own second ruleset on the same instance and phase (the precursor in the
// dependence template, created before the resource under test through the
// instance_id reference): the phase then always holds two rulesets, keeping
// the 1 and 2 values valid without borrowing rulesets from the shared
// account or relying on parallel cases. shared carries target and action (WafBatchRuleShared
// fields) and rules carries expression/action/name (WafRuleConfig fields).
func TestAccAliCloudEsaUserWafRuleset_complete(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_user_waf_ruleset.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudEsaUserWafRulesetMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaUserWafRuleset")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sEsaUserWafRulesetC%d", acctest.DefaultRegionToTest, rand)
	nameUpdated := name + "-updated"

	// The rule expressions use the documented exact-match syntax
	// (`ip.src == <ip>`): CreateUserWafRuleset answers an unsupported rule
	// expression with a generic 400 InternalException.
	completeRules := []map[string]interface{}{
		{
			"name":       "tf-testacc-complete-rule",
			"expression": "ip.src == 10.0.0.1",
			"action":     "deny",
		},
	}
	completeRulesUpdated := []map[string]interface{}{
		{
			"name":       "tf-testacc-complete-rule-updated",
			"expression": "ip.src == 10.0.0.1",
			"action":     "deny",
		},
	}
	completeShared := []map[string]interface{}{
		{
			"target": "app",
			"action": "deny",
		},
	}
	completeSharedUpdated := []map[string]interface{}{
		{
			"target": "web",
			"action": "deny",
		},
	}

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudEsaUserWafRulesetBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					// The instance_id resolves through the precursor ruleset,
					// which pins the creation order: the precursor is created
					// before this ruleset, so the phase holds two rulesets and
					// the explicit position values below stay in range.
					"instance_id": "${alicloud_esa_user_waf_ruleset.precursor.instance_id}",
					"phase":       "http_custom",
					"name":        name,
					"expression":  `http.request.method eq \"GET\"`,
					"description": "tf-testacc-complete-description",
					"status":      "off",
					// An explicit position in the Create step exercises the
					// Create-then-applyPosition path; the read-back must equal
					// the requested value. The value is bounded by the number
					// of rulesets in the phase (a value past the end of the
					// list fails with Ruleset.Position.Value.OverQuota), and
					// the phase is guaranteed to hold the precursor plus this
					// ruleset, keeping both step values valid.
					"position": 1,
					"rules":    completeRules,
					"shared":   completeShared,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"phase":              "http_custom",
						"name":               name,
						"description":        "tf-testacc-complete-description",
						"status":             "off",
						"position":           "1",
						"rules.#":            "1",
						"rules.0.name":       "tf-testacc-complete-rule",
						"rules.0.expression": "ip.src == 10.0.0.1",
						"rules.0.action":     "deny",
						"shared.target":      "app",
						"shared.action":      "deny",
					}),
				),
			},
			userWafRulesetImportStep(resourceId),
			{
				// Every mutable field takes a new value: name, expression,
				// description, status, position, rules and shared are all sent
				// by the Update call; the rewritten position must read back as
				// the new value (still bounded by the phase's ruleset count,
				// see the Create step).
				Config: testAccConfig(map[string]interface{}{
					"name":        nameUpdated,
					"expression":  `http.request.method eq \"POST\"`,
					"description": "tf-testacc-complete-description-updated",
					"status":      "on",
					"position":    2,
					"rules":       completeRulesUpdated,
					"shared":      completeSharedUpdated,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":               nameUpdated,
						"description":        "tf-testacc-complete-description-updated",
						"status":             "on",
						"position":           "2",
						"rules.#":            "1",
						"rules.0.name":       "tf-testacc-complete-rule-updated",
						"rules.0.expression": "ip.src == 10.0.0.1",
						"rules.0.action":     "deny",
						"shared.target":      "web",
						"shared.action":      "deny",
					}),
				),
			},
			userWafRulesetImportStep(resourceId),
		},
	})
}

var AliCloudEsaUserWafRulesetMap = map[string]string{
	"id":          acctest.CHECKSET,
	"ruleset_id":  acctest.CHECKSET,
	"instance_id": acctest.CHECKSET,
}

func AliCloudEsaUserWafRulesetBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

# The position assertions below are bounded by the phase's ruleset count
# (a value past the end of the list fails with Ruleset.Position.Value.OverQuota),
# so the phase must hold a second ruleset besides the one under test. This
# precursor is a second, isolated ruleset on the same instance and phase,
# created by the test itself instead of borrowing whatever the shared
# account happens to hold: the main resource references it (its
# instance_id resolves through the precursor), so the precursor is always
# created before the main resource and destroyed after it, and the final
# CheckResourceDestroy — which walks every state entry of the resource type —
# verifies both rulesets are independently gone.
resource "alicloud_esa_user_waf_ruleset" "precursor" {
  instance_id = data.alicloud_esa_sites.default.sites.0.instance_id
  phase       = "http_custom"
  name        = "%s-precursor"
  expression  = "http.request.method eq \"GET\""
}
`, name, name)
}
