package apig_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/PaesslerAG/jsonpath"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigConsumerAuthorizationRuleResourceId = "alicloud_apig_consumer_authorization_rule.default"

// The consumer dependency is created directly through the ROA API (POST
// /v1/consumers) and removed again once the test finished; the HCL config only
// references its ID. alicloud_apig_consumer is available on master since
// v2.7.0, but these tests keep the direct-API fixtures so their rule coverage
// stays independent of the consumer resource's own lifecycle and ACC cost.
func TestAccAliCloudApigConsumerAuthorizationRule_basic(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	acctest.PreCheck(t)

	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-auth-rule-%d", rand)
	consumerId := testAccApigConsumerAuthorizationRuleCreateConsumer(t, fmt.Sprintf("%sconsumer", name))
	t.Cleanup(func() {
		testAccApigConsumerAuthorizationRuleDeleteConsumer(t, consumerId)
	})
	// The consumer_id change in the last step replaces the rule, so a second
	// consumer must exist before the test runs; it is also created directly
	// through the ROA API and cleaned up together with the first one.
	consumerId2 := testAccApigConsumerAuthorizationRuleCreateConsumer(t, fmt.Sprintf("%sconsumer2", name))
	t.Cleanup(func() {
		testAccApigConsumerAuthorizationRuleDeleteConsumer(t, consumerId2)
	})

	// The composite id recorded by the create step. Every later step of the
	// flow asserts that the same rule survives: a ForceNew replacement mints a
	// new rule id, so an unchanged id is the in-place proof. A plan-time
	// replacement inside one step is applied before the "plan was not empty"
	// check of that step, so the id assertion is the actual detector.
	var ruleId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName: apigConsumerAuthorizationRuleResourceId,
		// The in-place update step bumps the server-side update_timestamp
		// a moment after the PUT returns, so the value read back during the
		// ID-only refresh may differ from the one stored by the step apply.
		IDRefreshIgnore:          []string{"update_timestamp"},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerAuthorizationRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerAuthorizationRuleConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerAuthorizationRuleResourceId, "id"),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "consumer_id", consumerId),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "principal_type", "Consumer"),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "resource_type", "HttpApiRoute"),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "expire_mode", "LongTerm"),
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "resource_id", "alicloud_apig_route.default", "route_id"),
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "parent_resource_id", "alicloud_apig_http_api.default", "id"),
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "environment_id", "alicloud_apig_gateway.default", "environments.0.environment_id"),
					resource.TestCheckResourceAttrSet(apigConsumerAuthorizationRuleResourceId, "expire_status"),
					resource.TestCheckResourceAttrSet(apigConsumerAuthorizationRuleResourceId, "create_timestamp"),
					resource.TestCheckResourceAttrSet(apigConsumerAuthorizationRuleResourceId, "update_timestamp"),
					testAccApigConsumerAuthorizationRuleCaptureId(&ruleId),
				),
			},
			{
				// The JSON import form carries the write-only context — the
				// parent_resource_id, the resources list, and environment_id
				// when the rule carries no environment info — from the state,
				// so the imported state matches the pre-import state without
				// any ImportStateVerifyIgnore even if the read response omits
				// that context.
				ResourceName:      apigConsumerAuthorizationRuleResourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccApigConsumerAuthorizationRuleImportIdJson,
				ImportStateVerify: true,
				Check: resource.ComposeTestCheckFunc(
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
			{
				// Re-applying the same configuration must keep the imported rule
				// in place: this is the Import→Plan no-replacement proof for the
				// ForceNew context restored by the JSON import. Before the fix,
				// the plain import left parent_resource_id empty and this step
				// replaced the rule with a different id.
				Config: testAccApigConsumerAuthorizationRuleConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "consumer_id", consumerId),
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
			{
				// UpdateAuthorizationRule accepts a new resources list; the other
				// rule attributes are updatable only through replacement. With the
				// import context intact this update now really runs in place.
				Config: testAccApigConsumerAuthorizationRuleResourcesConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "consumer_id", consumerId),
					// The attribute is a set: the read-back normalizes the
					// response order (271378030), so membership checks instead
					// of positional resources.0/1 assertions keep this step
					// order-insensitive.
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "resources.#", "2"),
					resource.TestCheckTypeSetElemAttr(apigConsumerAuthorizationRuleResourceId, "resources.*", "weather_query"),
					resource.TestCheckTypeSetElemAttr(apigConsumerAuthorizationRuleResourceId, "resources.*", "stock_price"),
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
			{
				// A second JSON import now also carries the resources list from
				// the state, so the import after an in-place update still
				// round-trips the full state. update_timestamp is excluded because
				// the server bumps it a moment after the PUT of the previous step
				// returned — the same tolerance as IDRefreshIgnore above.
				ResourceName:            apigConsumerAuthorizationRuleResourceId,
				ImportState:             true,
				ImportStateIdFunc:       testAccApigConsumerAuthorizationRuleImportIdJson,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"update_timestamp"},
				Check: resource.ComposeTestCheckFunc(
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
			{
				// Re-applying the configuration that carries the resources list
				// must keep the imported rule in place: the no-replacement proof
				// for the restored resources list.
				Config: testAccApigConsumerAuthorizationRuleResourcesConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "resources.#", "2"),
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
			{
				// Clearing the list is rejected by the API
				// (ErrInvalidParameterWithEmpty), so the update fails with an
				// explicit diagnostic instead of silently changing the rule.
				// Since F-02 the attribute is Optional+Computed, so omitting it
				// keeps the current list (UseStateForUnknown) and no longer
				// reaches the guard; the explicit empty list is the form that
				// still exercises the clearing rejection.
				Config: testAccApigConsumerAuthorizationRuleEmptyResourcesConfig(name, consumerId),
				// Matches the provider diagnostic wording: "UpdateAuthorizationRule
				// rejects an empty resources set (ErrInvalidParameterWithEmpty)".
				ExpectError: regexp.MustCompile("empty resources set"),
			},
			{
				// Switching the consumer requires a replacement; the second
				// consumer is also created without any HCL resource. This step
				// covers creating a rule that carries a resources list, and keeps
				// proving that the ForceNew behavior itself is intact: a real
				// configuration change must still replace the rule. The new rule
				// id is captured so the plain-import steps below can prove that
				// this rule survives in place.
				Config: testAccApigConsumerAuthorizationRuleResourcesConfig(name, consumerId2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "consumer_id", consumerId2),
					// Set membership, not positional indexes: see the in-place
					// update step above (271378030).
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "resources.#", "2"),
					resource.TestCheckTypeSetElemAttr(apigConsumerAuthorizationRuleResourceId, "resources.*", "weather_query"),
					resource.TestCheckTypeSetElemAttr(apigConsumerAuthorizationRuleResourceId, "resources.*", "stock_price"),
					testAccApigConsumerAuthorizationRuleCaptureId(&ruleId),
				),
			},
			{
				// The plain import form seeds only the composite id; the
				// post-import refresh must recover environment_id,
				// parent_resource_id and resources from the
				// QueryConsumerAuthorizationRules response, so the imported
				// state matches the pre-import state with none of them ignored
				// (update_timestamp keeps the asynchronous-bump tolerance of
				// the second JSON import above).
				ResourceName:            apigConsumerAuthorizationRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"update_timestamp"},
				Check: resource.ComposeTestCheckFunc(
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
			{
				// Re-applying the same configuration after the plain import
				// keeps the rule in place: the plain-form Import→Plan
				// no-replacement proof. Read recovers parent_resource_id and
				// resources from the response; before that fix the plain
				// import left them empty and this apply replaced the rule.
				Config: testAccApigConsumerAuthorizationRuleResourcesConfig(name, consumerId2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "consumer_id", consumerId2),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "resources.#", "2"),
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
		},
	})
}

// TestAccAliCloudApigConsumerAuthorizationRule_complete exercises the
// parent_resource_id field through a route-scoped authorization rule: the
// route is the authorized resource and the HTTP API it belongs to is the
// parent. Unlike the basic configuration — which is byte-identical apart
// from the import flow — the complete configuration also carries a timeouts
// block, so this test is the only AccTest that proves the create request
// forwards it and the state round-trips it (271065976: the two
// configurations must not stay duplicates of each other). The rule no
// longer sets expire_timestamp: the deployed service does not honor a
// client-sent timestamp for LongTerm rules and stamps its own far-future
// one instead (ACC 106321 observed now+100y = 4953776361555), so an
// explicit value only made the apply fail with an inconsistent-result
// error on the read-back.
func TestAccAliCloudApigConsumerAuthorizationRule_complete(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	acctest.PreCheck(t)

	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-auth-rule-complete-%d", rand)
	consumerId := testAccApigConsumerAuthorizationRuleCreateConsumer(t, fmt.Sprintf("%sconsumer", name))
	t.Cleanup(func() {
		testAccApigConsumerAuthorizationRuleDeleteConsumer(t, consumerId)
	})

	// The composite id recorded by the create step; the later steps prove the
	// route-scoped rule survives the import in place.
	var ruleId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerAuthorizationRuleResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerAuthorizationRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerAuthorizationRuleCompleteConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerAuthorizationRuleResourceId, "id"),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "consumer_id", consumerId),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "resource_type", "HttpApiRoute"),
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "resource_id", "alicloud_apig_route.default", "route_id"),
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "parent_resource_id", "alicloud_apig_http_api.default", "id"),
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "environment_id", "alicloud_apig_gateway.default", "environments.0.environment_id"),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "expire_mode", "LongTerm"),
					// The server-assigned far-future timestamp of a LongTerm
					// rule is stamped by the service, not the configuration:
					// assert only that a value is present (the exact now+100y
					// figure drifts with the wall clock).
					resource.TestCheckResourceAttrSet(apigConsumerAuthorizationRuleResourceId, "expire_timestamp"),
					// The timeouts block is part of the configuration, so the
					// applied state carries the overridden create timeout.
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "timeouts.create", "10m"),
					testAccApigConsumerAuthorizationRuleCaptureId(&ruleId),
				),
			},
			{
				// The JSON import form restores parent_resource_id and
				// environment_id for the route-scoped rule, so the imported
				// state round-trips the pre-import state in full. The timeouts
				// block is configuration-only state that an import never
				// seeds, so it is the one field exempt from the comparison.
				ResourceName:            apigConsumerAuthorizationRuleResourceId,
				ImportState:             true,
				ImportStateIdFunc:       testAccApigConsumerAuthorizationRuleImportIdJson,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
				Check: resource.ComposeTestCheckFunc(
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
			{
				// Re-applying the same configuration must keep the imported
				// route-scoped rule in place: the Import→Plan no-replacement
				// proof for the complete configuration.
				Config: testAccApigConsumerAuthorizationRuleCompleteConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "parent_resource_id", "alicloud_apig_http_api.default", "id"),
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
		},
	})
}

// TestAccAliCloudApigConsumerAuthorizationRule_omitted proves the F-02 fix:
// parent_resource_id and resources are Optional+Computed with
// UseStateForUnknown, so a configuration that legitimately omits them is
// served by the server's own derivation. Before the fix the read-back wrote
// the derived values into state while the plan kept null, so apply failed
// with "Provider produced inconsistent result after apply", the rule went
// tainted, and every retry destroyed and recreated it.
func TestAccAliCloudApigConsumerAuthorizationRule_omitted(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
	acctest.PreCheck(t)

	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-auth-rule-omit-%d", rand)
	consumerId := testAccApigConsumerAuthorizationRuleCreateConsumer(t, fmt.Sprintf("%sconsumer", name))
	t.Cleanup(func() {
		testAccApigConsumerAuthorizationRuleDeleteConsumer(t, consumerId)
	})

	// The composite id recorded by the create step: the second apply of the
	// same omitted configuration must keep it. A tainted destroy-recreate
	// loop (the pre-fix behavior) would mint a new id on every apply.
	var ruleId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName: apigConsumerAuthorizationRuleResourceId,
		IDRefreshIgnore: []string{
			"update_timestamp",
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerAuthorizationRuleDestroy,
		Steps: []resource.TestStep{
			{
				// The configuration omits both parent_resource_id and
				// resources. The server derives the parent HTTP API from the
				// authorized route (F-02 evidence, RequestId
				// 01A23CC2-FFE5-5441-BAFC-23BC5060F6A0) and echoes the derived
				// rule context back, so the created state carries the derived
				// parent instead of failing the apply.
				Config: testAccApigConsumerAuthorizationRuleOmittedConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerAuthorizationRuleResourceId, "id"),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "consumer_id", consumerId),
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "resource_type", "HttpApiRoute"),
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "resource_id", "alicloud_apig_route.default", "route_id"),
					resource.TestCheckResourceAttrPair(apigConsumerAuthorizationRuleResourceId, "parent_resource_id", "alicloud_apig_http_api.default", "id"),
					testAccApigConsumerAuthorizationRuleCaptureId(&ruleId),
				),
			},
			{
				// Re-applying the same omitted configuration converges: no
				// inconsistent-result error, no clearing-resources guard trip,
				// no ForceNew replacement — the rule id recorded above
				// survives the second apply.
				Config: testAccApigConsumerAuthorizationRuleOmittedConfig(name, consumerId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerAuthorizationRuleResourceId, "consumer_id", consumerId),
					testAccApigConsumerAuthorizationRuleAssertIdUnchanged(&ruleId),
				),
			},
		},
	})
}

func testAccCheckApigConsumerAuthorizationRuleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_consumer_authorization_rule" {
			continue
		}

		scope := strings.HasPrefix(rs.Primary.ID, "group:")
		parts := strings.SplitN(strings.TrimPrefix(rs.Primary.ID, "group:"), ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("invalid ConsumerAuthorizationRule id %q", rs.Primary.ID)
		}
		// The rule-scoped family (GET /v1/authorization-rules with a consumerId
		// query parameter) replaced the deprecated consumer-scoped GET, whose
		// gateway answers 404 for every rule; the replacement rule is gone when
		// the consumer's pages no longer contain its id. The server caps a
		// single page at 50 rules, so a larger pageSize would silently read as
		// a short page and stop the scan early (271065976).
		action := "/v1/authorization-rules"
		pageSize := "50"
		for pageNumber := 1; ; pageNumber++ {
			pageNumberValue := strconv.Itoa(pageNumber)
			query := map[string]*string{
				"consumerId": &parts[0],
				"pageNumber": &pageNumberValue,
				"pageSize":   &pageSize,
			}
			if scope {
				delete(query, "consumerId")
				query["consumerGroupId"] = &parts[0]
				kind := "ConsumerGroup"
				query["principalType"] = &kind
			}
			response, err := client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)
			if err != nil {
				return fmt.Errorf("CheckDestroy (QueryConsumerAuthorizationRules %s): %s", rs.Primary.ID, err)
			}
			raw, pathErr := jsonpath.Get("$.data.items[*]", response)
			if pathErr != nil || raw == nil {
				break
			}
			items, ok := raw.([]interface{})
			if !ok {
				break
			}
			found := false
			for _, item := range items {
				object, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				if fmt.Sprint(object["consumerAuthorizationRuleId"]) == parts[1] {
					found = true
					break
				}
			}
			if found {
				return fmt.Errorf("consumer authorization rule %s still exists", rs.Primary.ID)
			}
			if len(items) < 50 {
				break
			}
		}
	}
	return nil
}

// testAccApigConsumerAuthorizationRuleCaptureId records the composite id of
// the rule after a step so later steps can assert that the same rule
// survived. Every ForceNew replacement mints a new rule id, so an unchanged
// id is the in-place proof for the import steps of the flow.
func testAccApigConsumerAuthorizationRuleCaptureId(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigConsumerAuthorizationRuleResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigConsumerAuthorizationRuleResourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty id", apigConsumerAuthorizationRuleResourceId)
		}
		*id = rs.Primary.ID
		return nil
	}
}

// testAccApigConsumerAuthorizationRuleAssertIdUnchanged fails when the rule id
// differs from the one captured by testAccApigConsumerAuthorizationRuleCaptureId:
// a different id means the step replaced the rule instead of updating it.
func testAccApigConsumerAuthorizationRuleAssertIdUnchanged(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigConsumerAuthorizationRuleResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigConsumerAuthorizationRuleResourceId)
		}
		if rs.Primary.ID != *id {
			return fmt.Errorf("the authorization rule was replaced: expected id %s, got %s", *id, rs.Primary.ID)
		}
		return nil
	}
}

// testAccApigConsumerAuthorizationRuleImportIdJson builds the JSON import form
// from the pre-import state: the composite id supplies consumer_id and
// rule_id, and the write-only context (environment_id, parent_resource_id,
// resources) is carried over from the state attributes, so the import
// restores exactly what the configuration had set even when the read response
// omits that context.
func testAccApigConsumerAuthorizationRuleImportIdJson(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources[apigConsumerAuthorizationRuleResourceId]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", apigConsumerAuthorizationRuleResourceId)
	}
	parts := strings.SplitN(rs.Primary.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("invalid ConsumerAuthorizationRule id %q, expected format <consumerId>:<ruleId>", rs.Primary.ID)
	}
	attributes := rs.Primary.Attributes
	importInfo := map[string]interface{}{
		"consumer_id": parts[0],
		"rule_id":     parts[1],
	}
	if value, ok := attributes["environment_id"]; ok && value != "" {
		importInfo["environment_id"] = value
	}
	if value, ok := attributes["parent_resource_id"]; ok && value != "" {
		importInfo["parent_resource_id"] = value
	}
	if count, err := strconv.Atoi(attributes["resources.#"]); err == nil && count > 0 {
		resources := make([]string, 0, count)
		for index := 0; index < count; index++ {
			key := fmt.Sprintf("resources.%d", index)
			value, ok := attributes[key]
			if !ok {
				return "", fmt.Errorf("state attribute %s of %s is missing", key, apigConsumerAuthorizationRuleResourceId)
			}
			resources = append(resources, value)
		}
		importInfo["resources"] = resources
	}
	encoded, err := json.Marshal(importInfo)
	if err != nil {
		return "", fmt.Errorf("marshalling the JSON import form of %s: %s", apigConsumerAuthorizationRuleResourceId, err)
	}
	return string(encoded), nil
}

// testAccApigConsumerAuthorizationRuleClient builds a stand-alone client for
// the prerequisite consumer lifecycle; the shared test provider is only
// configured once terraform-plugin-testing runs the first step.
func testAccApigConsumerAuthorizationRuleClient(t *testing.T) *client.AliyunClient {
	rawClient, err := sweep.SharedClientForRegion(acctest.DefaultRegionToTest)
	if err != nil {
		t.Fatalf("getting shared test client for region %s: %s", acctest.DefaultRegionToTest, err)
	}
	client, ok := rawClient.(*client.AliyunClient)
	if !ok {
		t.Fatalf("shared test client has unexpected type %T", rawClient)
	}
	return client
}

func testAccApigConsumerAuthorizationRuleCreateConsumer(t *testing.T, name string) string {
	client := testAccApigConsumerAuthorizationRuleClient(t)

	action := "/v1/consumers"
	// CreateConsumer rejects a request without any identity config
	// ("Parameter identityConfig should not be empty"); the prerequisite
	// consumer carries one system-generated AK/SK config.
	body := map[string]interface{}{
		"name":        name,
		"description": "consumer for the terraform consumer authorization rule test",
		"gatewayType": "API",
		"akSkIdentityConfigs": []interface{}{
			map[string]interface{}{"type": "AkSk", "generateMode": "System"},
		},
	}
	response, err := client.RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, true)
	if err != nil {
		t.Fatalf("creating APIG consumer (POST %s): %s", action, err)
	}
	rawConsumerId, err := jsonpath.Get("$.data.consumerId", response)
	if err != nil {
		t.Fatalf("reading $.data.consumerId from CreateConsumer response: %s", err)
	}
	consumerId := fmt.Sprint(rawConsumerId)
	if consumerId == "" || consumerId == "<nil>" {
		t.Fatalf("CreateConsumer returned an empty consumerId: %v", response)
	}
	return consumerId
}

func testAccApigConsumerAuthorizationRuleDeleteConsumer(t *testing.T, consumerId string) {
	client := testAccApigConsumerAuthorizationRuleClient(t)

	action := fmt.Sprintf("/v1/consumers/%s", consumerId)
	_, err := client.RoaDelete("APIG", "2024-03-27", action, map[string]*string{}, nil, nil, true)
	if err != nil {
		if errs.NotFoundError(err) {
			return
		}
		t.Logf("[WARNING] deleting APIG consumer %s failed: %s", consumerId, err)
	}
}

func testAccApigConsumerAuthorizationRuleDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

# Restrict to the resident default-NODELETING vswitches: concurrent CI jobs
# leave tf-* vswitches behind in the shared VPC, which reorders ids.0 between
# test steps and forces an unintended gateway replacement (CI run 106791263).
# sort() pins the selection for a deterministic plan.
data "alicloud_vswitches" "default" {
  vpc_id     = data.alicloud_vpcs.default.ids.0
  name_regex = "^default-NODELETING"
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = sort(data.alicloud_vswitches.default.ids)[0]
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}


resource "alicloud_apig_http_api" "default" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "http api for the consumer authorization rule test"
  base_path     = "/${var.name}"
}

# Every rule scenario authorizes this route: the deployed APIG service rejects
# resourceType=HttpApi with InvalidParameter.WithValue even though the API enum
# lists it (ACC 43577, request ids 01A23380-AB1B-5D93-B489-03B5B8B45026 and
# 01A23382-B15C-5594-8C1A-06E082E76DBC), so only the HttpApiRoute shape is
# creatable in the cloud today.
resource "alicloud_apig_route" "default" {
  http_api_id = alicloud_apig_http_api.default.id
  route_name  = "${var.name}route"

  environment_info {
    environment_id = alicloud_apig_gateway.default.environments.0.environment_id
  }

  backend {
    scene = "Mock"
  }

  match {
    path {
      type  = "Prefix"
      value = "/test-path"
    }
    methods         = ["GET"]
    ignore_uri_case = "false"
  }
}
`, name)
}

func testAccApigConsumerAuthorizationRuleConfig(name, consumerId string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = "%s"
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_route.default.route_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"
}
`, testAccApigConsumerAuthorizationRuleDependence(name), consumerId)
}

func testAccApigConsumerAuthorizationRuleResourcesConfig(name, consumerId string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = "%s"
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_route.default.route_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"

  resources = ["weather_query", "stock_price"]
}
`, testAccApigConsumerAuthorizationRuleDependence(name), consumerId)
}

// testAccApigConsumerAuthorizationRuleEmptyResourcesConfig sets the resources
// list to an explicit empty list: unlike omitting the attribute — which, since
// F-02, keeps the server-assigned list — the explicit empty form reaches the
// update guard and proves that clearing the list is rejected with an explicit
// diagnostic.
func testAccApigConsumerAuthorizationRuleEmptyResourcesConfig(name, consumerId string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = "%s"
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_route.default.route_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"

  resources = []
}
`, testAccApigConsumerAuthorizationRuleDependence(name), consumerId)
}

// testAccApigConsumerAuthorizationRuleOmittedConfig authorizes the shared
// route without parent_resource_id and without resources: both attributes are
// Optional+Computed, so the deployed service derives them from the route
// (F-02) and the provider absorbs the echoed values instead of failing the
// apply or planning a replacement.
func testAccApigConsumerAuthorizationRuleOmittedConfig(name, consumerId string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id    = "%s"
  resource_type  = "HttpApiRoute"
  resource_id    = alicloud_apig_route.default.route_id
  environment_id = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode    = "LongTerm"
}
`, testAccApigConsumerAuthorizationRuleDependence(name), consumerId)
}

// testAccApigConsumerAuthorizationRuleCompleteConfig authorizes the shared
// route with the full timeout surface: the authorized resource is a route
// inside an HTTP API, so the resource-level parent_resource_id is the HTTP
// API, and — unlike the basic configuration — the rule also sets a timeouts
// block that overrides the create timeout. expire_timestamp stays unset
// because the deployed service ignores a client-sent value for LongTerm
// rules and stamps its own far-future timestamp (ACC 106321). The route
// comes from the shared dependence block and must exist in the gateway
// environment before the rule can authorize it.
func testAccApigConsumerAuthorizationRuleCompleteConfig(name, consumerId string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = "%s"
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_route.default.route_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"

  timeouts {
    create = "10m"
  }
}
`, testAccApigConsumerAuthorizationRuleDependence(name), consumerId)
}
