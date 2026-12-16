package ecs_test

import (
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	ecssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"

	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tferrs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudECSSecurityGroupRuleBasic(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rac := resourceAttrCheckInit(
		resourceCheckInit(resourceId, &v, serviceFunc),
		resourceAttrInit(resourceId, testAccCheckSecurityGroupRuleBasicMap))
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupRuleBasic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "abc",
					}),
				),
			},
			{
				Config: hclSecurityGroupRuleCidrIp(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_security_group_id": REMOVEKEY,
						"cidr_ip":                  "0.0.0.0/0",
						"description":              "abcd",
					}),
				),
			},
			{
				Config: hclSecurityGroupRuleDescription(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "description",
					}),
				),
			},
			{
				Config: hclSecurityGroupRuleAll(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "abcd",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

func TestAccAliCloudECSSecurityGroupRuleEgress(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, map[string]string{
		"type":        "egress",
		"policy":      "accept",
		"description": "SHDRP-7513",
		"port_range":  "443/443",
		"priority":    "1",
		"cidr_ip":     "182.254.11.243/32",
	})
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupEgressRule(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "SHDRP-7513",
					}),
				),
			},
			{
				Config: hclSecurityGroupEgressRuleDescription(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "SHDRP-7512",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

// TestAccAliCloudECSSecurityGroupRuleDeleteDriftedRule reproduces the reported
// destroy failure scenario: the rule is still in effect but its priority was
// modified out of band, so RevokeSecurityGroup answers with a rule-not-exist
// error. The destroy must keep failing instead of silently succeeding while
// the rule remains active, and must destroy normally once the drift is
// restored. Every plan skips the refresh on purpose: the destroy has to revoke
// with the stale state tuple, so the revoke itself fails and the Delete guard
// decides under exactly the classification under test (the default-refresh
// destroy, which refreshes the tuple before revoking, is covered separately
// by TestAccAliCloudECSSecurityGroupRuleReadDriftedRule).
func TestAccAliCloudECSSecurityGroupRuleDeleteDriftedRule(t *testing.T) {
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	var securityGroupId, cloudRuleId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{
			Plan: resource.PlanOptions{NoRefresh: true},
		},
		CheckDestroy: testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupRuleDeleteDrifted(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "type", "ingress"),
					resource.TestCheckResourceAttr(resourceId, "ip_protocol", "tcp"),
					resource.TestCheckResourceAttr(resourceId, "port_range", "80/80"),
					resource.TestCheckResourceAttr(resourceId, "cidr_ip", "0.0.0.0/0"),
					resource.TestCheckResourceAttr(resourceId, "policy", "accept"),
					resource.TestCheckResourceAttr(resourceId, "priority", "1"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						securityGroupId = rs.Primary.Attributes["security_group_id"]
						cloudRuleId = rs.Primary.Attributes["security_group_rule_id"]
						if securityGroupId == "" || cloudRuleId == "" {
							return fmt.Errorf("state has no security_group_id / security_group_rule_id for %s", resourceId)
						}
						return nil
					},
				),
			},
			{
				// Drift the priority out of band: the rule stays in effect while
				// the state tuple no longer matches it, so the revoke answers
				// with the rule-not-exist code.
				PreConfig: func() {
					testAccModifySecurityGroupRulePriority(t, securityGroupId, cloudRuleId, "2")
				},
				Config:      hclSecurityGroupRuleDeleteDrifted(name),
				Destroy:     true,
				ExpectError: regexp.MustCompile(`InvalidSecurityGroupRule\.RuleNotExist`),
			},
			{
				// Restore the priority so the rule matches the state tuple again:
				// the destroy must now revoke the rule and the security group
				// normally, leaving nothing behind.
				PreConfig: func() {
					testAccModifySecurityGroupRulePriority(t, securityGroupId, cloudRuleId, "1")
				},
				Config:  hclSecurityGroupRuleDeleteDrifted(name),
				Destroy: true,
			},
		},
	})

}

// TestAccAliCloudECSSecurityGroupRuleReadDriftedRule pins the Read fix on the
// default refresh path: the full-tuple lookup misses a rule
// whose priority drifted out of band, so the ordinary refresh must not drop
// the rule from state — a later default-refresh destroy would then report
// success without ever reaching Delete, leaving the still-effective rule
// behind and the new Delete guard unreachable. The refresh-only step asserts
// the resource survives the refresh with the cloud tuple and a rebuilt ID,
// and the final destroy step (default refresh, no NoRefresh) then revokes the
// drifted rule: Delete parses the refreshed priority out of the rebuilt ID, so
// the revoke matches the rule actually in effect and the cloud ends up clean.
// The rule id itself is compared against the cloud at check time, not against
// the id captured before the drift: ModifySecurityGroupRule re-materializes
// the entry, so the SecurityGroupRuleId legitimately changes across the drift.
// The rebuilt ID is likewise derived from the cloud rule the state points at:
// the re-materialized entry has been observed to come back on policy drop
// even when the modify pins accept, so the assertion checks the tuple the
// cloud reports instead of assuming the policy the modify requested.
func TestAccAliCloudECSSecurityGroupRuleReadDriftedRule(t *testing.T) {
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	var securityGroupId, cloudRuleId, driftedId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleCidrIpDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupRuleDeleteDrifted(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "priority", "1"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						securityGroupId = rs.Primary.Attributes["security_group_id"]
						cloudRuleId = rs.Primary.Attributes["security_group_rule_id"]
						if securityGroupId == "" || cloudRuleId == "" {
							return fmt.Errorf("state has no security_group_id / security_group_rule_id for %s", resourceId)
						}
						return nil
					},
				),
			},
			{
				// Drift the priority out of band and only refresh the state:
				// the resource must survive the refresh with the cloud tuple
				// and a rebuilt ID instead of being dropped from state, and
				// the follow-up plan must surface the drift as an update.
				PreConfig: func() {
					testAccModifySecurityGroupRulePriority(t, securityGroupId, cloudRuleId, "2")
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "priority", "2"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil {
							return fmt.Errorf("resource %s was dropped from state by the refresh: a default-refresh destroy would report success without ever revoking the still-effective rule", resourceId)
						}
						// The refreshed state must carry the rule id actually in
						// effect: an out-of-band ModifySecurityGroupRule
						// re-materializes the entry with a new
						// SecurityGroupRuleId, so the id after the drift is
						// legitimately different from the one step 1 captured
						// and is compared against the cloud as it is now. The
						// re-materialized entry is also observed to come back
						// on policy drop even when the modify pins accept, so
						// the expected ID is derived from the cloud rule the
						// state points at instead of assuming the policy the
						// modify asked for.
						stateRuleId := rs.Primary.Attributes["security_group_rule_id"]
						if stateRuleId == "" {
							return fmt.Errorf("refreshed state carries no security_group_rule_id for %s", resourceId)
						}
						inEffect := testAccSecurityGroupRulesByIdentity(t, securityGroupId)
						var cloudRule *ecs.Permission
						for i := range inEffect {
							if inEffect[i].SecurityGroupRuleId == stateRuleId {
								cloudRule = &inEffect[i]
								break
							}
						}
						if cloudRule == nil {
							ids := make([]string, 0, len(inEffect))
							for _, ru := range inEffect {
								ids = append(ids, ru.SecurityGroupRuleId+" (priority "+ru.Priority+")")
							}
							return fmt.Errorf("refreshed state carries security_group_rule_id %s, but the rules in effect for the identity are %v", stateRuleId, ids)
						}
						if cloudRule.Priority != "2" {
							return fmt.Errorf("expected the cloud rule %s to report the drifted priority 2, got %s", stateRuleId, cloudRule.Priority)
						}
						driftedId = securityGroupId + ":ingress:tcp:80/80:intranet:0.0.0.0/0:" + strings.ToLower(cloudRule.Policy) + ":" + cloudRule.Priority
						if rs.Primary.ID != driftedId {
							return fmt.Errorf("expected the refresh to rebuild the ID on the cloud tuple %s, got %s", driftedId, rs.Primary.ID)
						}
						return nil
					},
				),
			},
			{
				// Destroy with the default refresh (no NoRefresh): the refresh
				// keeps the drifted rule in state with the cloud tuple, so
				// Delete revokes the rule actually in effect. The check runs
				// against the pre-destroy state snapshot, which must still
				// carry the refreshed rule, and then confirms on the cloud
				// that the revoke really removed it. Both the state assertion
				// and the revoked wait use the ID derived from the cloud rule
				// in step 2, so the wait polls the full tuple actually in
				// effect instead of a hardcoded one that would return
				// not-found immediately even with the rule still present.
				Config:  hclSecurityGroupRuleDeleteDrifted(name),
				Destroy: true,
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources[resourceId]
					if !ok || rs.Primary == nil {
						return fmt.Errorf("resource %s was dropped from state before the destroy: the destroy would silently pass over the still-effective rule", resourceId)
					}
					if rs.Primary.ID != driftedId {
						return fmt.Errorf("expected the pre-destroy state to carry the refreshed ID %s, got %s", driftedId, rs.Primary.ID)
					}
					return testAccWaitSecurityGroupRuleRevoked(t, driftedId)
				},
			},
		},
	})

}

// testAccWaitSecurityGroupRuleRevoked polls until the rule is no longer
// readable from the cloud, so the destroy-step check tolerates the rule list
// API's eventual consistency right after the revoke.
func testAccWaitSecurityGroupRuleRevoked(t *testing.T, ruleId string) error {
	t.Helper()
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	ecsService := ecssvc.NewService(client)
	return retry.Retry(2*time.Minute, func() *retry.RetryError {
		_, err := ecsService.DescribeSecurityGroupRule(ruleId)
		if err == nil {
			return retry.RetryableError(fmt.Errorf("security group rule %s is still readable after the destroy", ruleId))
		}
		if tferrs.NotFoundError(err) {
			return nil
		}
		return retry.NonRetryableError(err)
	})
}

// testAccModifySecurityGroupRulePriority drifts or restores the cloud priority
// of one rule out of band, exactly like a console or CLI change done outside
// Terraform, and waits until the new priority is visible so the following step
// observes a real drift. The modify request still
// sends the policy per the documented contract, but the cloud has been observed
// to re-materialize the entry on policy drop regardless — even when the request
// pins accept — so callers asserting on the durable post-drift tuple must read
// it back from the cloud instead of assuming accept. The wait matches the
// identity tuple instead of the rule id because ModifySecurityGroupRule
// re-materializes the entry under a fresh rule id.
func testAccModifySecurityGroupRulePriority(t *testing.T, securityGroupId, securityGroupRuleId, priority string) {
	t.Helper()
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		request := ecs.CreateModifySecurityGroupRuleRequest()
		request.SecurityGroupId = securityGroupId
		request.SecurityGroupRuleId = securityGroupRuleId
		// Send the policy per the documented contract. Empirically the
		// modify patches the entry in place honoring it, then re-materializes
		// the entry under a fresh SecurityGroupRuleId on policy drop — even
		// when the request pins accept — so the durable post-drift tuple must
		// be read back from the cloud instead of assumed (see the
		// ReadDriftedRule checks). NicType is deliberately not sent: the API
		// does not support modifying it by rule id.
		request.Policy = "accept"
		request.Priority = priority
		_, err := client.WithEcsClient(func(ecsClient *ecs.Client) (interface{}, error) {
			return ecsClient.ModifySecurityGroupRule(request)
		})
		if err != nil {
			if helper.NeedRetry(err) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("modifying the priority of security group rule %s to %s failed: %v", securityGroupRuleId, priority, err)
	}

	// Wait on the identity tuple rather than the rule id: the modify
	// re-materializes the entry with a fresh SecurityGroupRuleId shortly
	// after patching it in place, so a wait keyed on the id captured before
	// the drift would race the swap. The identity match mirrors
	// testAccSecurityGroupRulesByIdentity and the production
	// DescribeSecurityGroupRuleByIdentity.
	err = retry.Retry(2*time.Minute, func() *retry.RetryError {
		request := ecs.CreateDescribeSecurityGroupAttributeRequest()
		request.RegionId = client.RegionId
		request.SecurityGroupId = securityGroupId
		request.Direction = "ingress"
		request.NicType = "intranet"
		request.MaxResults = requests.NewInteger(1000)
		raw, err := client.WithEcsClient(func(ecsClient *ecs.Client) (interface{}, error) {
			return ecsClient.DescribeSecurityGroupAttribute(request)
		})
		if err != nil {
			return retry.NonRetryableError(err)
		}
		response, ok := raw.(*ecs.DescribeSecurityGroupAttributeResponse)
		if !ok || response == nil {
			return retry.NonRetryableError(fmt.Errorf("DescribeSecurityGroupAttribute returned no response for security group %s", securityGroupId))
		}
		for _, ru := range response.Permissions.Permission {
			if testAccDriftedSecurityGroupRuleIdentity(ru) && ru.Priority == priority {
				return nil
			}
		}
		return retry.RetryableError(fmt.Errorf("no rule for the drift identity in security group %s reports priority %s yet", securityGroupId, priority))
	})
	if err != nil {
		t.Fatalf("the new priority %s of security group rule %s never became visible: %v", priority, securityGroupRuleId, err)
	}
}

// testAccDriftedSecurityGroupRuleIdentity reports whether the cloud permission
// carries this suite's drift identity — TCP 80/80 from 0.0.0.0/0 — the same
// tuple Service.DescribeSecurityGroupRuleByIdentity matches in production,
// deliberately ignoring the mutable policy and priority. Callers scope the
// DescribeSecurityGroupAttribute request to ingress intranet rules first.
func testAccDriftedSecurityGroupRuleIdentity(ru ecs.Permission) bool {
	return strings.EqualFold(ru.IpProtocol, "tcp") && ru.PortRange == "80/80" && ru.SourceCidrIp == "0.0.0.0/0"
}

// testAccSecurityGroupRulesByIdentity returns the rules currently in effect
// for this test's identity tuple — ingress TCP 80/80 intranet from
// 0.0.0.0/0 — ignoring the mutable policy and priority, the same match
// Service.DescribeSecurityGroupRuleByIdentity performs. The drift-step check
// compares the refreshed state against this cloud truth instead of against
// the rule id captured before the drift: ModifySecurityGroupRule
// re-materializes the entry, so its SecurityGroupRuleId changes across the
// out-of-band modification.
func testAccSecurityGroupRulesByIdentity(t *testing.T, securityGroupId string) []ecs.Permission {
	t.Helper()
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	request := ecs.CreateDescribeSecurityGroupAttributeRequest()
	request.RegionId = client.RegionId
	request.SecurityGroupId = securityGroupId
	request.Direction = "ingress"
	request.NicType = "intranet"
	request.MaxResults = requests.NewInteger(1000)
	raw, err := client.WithEcsClient(func(ecsClient *ecs.Client) (interface{}, error) {
		return ecsClient.DescribeSecurityGroupAttribute(request)
	})
	if err != nil {
		t.Fatalf("describing security group %s failed: %v", securityGroupId, err)
	}
	response, ok := raw.(*ecs.DescribeSecurityGroupAttributeResponse)
	if !ok || response == nil {
		t.Fatalf("DescribeSecurityGroupAttribute returned no response for security group %s", securityGroupId)
	}
	matched := make([]ecs.Permission, 0)
	for _, ru := range response.Permissions.Permission {
		if testAccDriftedSecurityGroupRuleIdentity(ru) {
			matched = append(matched, ru)
		}
	}
	return matched
}

func hclSecurityGroupRuleDeleteDrifted(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRDrift%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "80/80"
  priority          = 1
  security_group_id = alicloud_security_group.test.id
  cidr_ip           = "0.0.0.0/0"
}
`, name)
}

func TestAccAliCloudECSSecurityGroupRuleMulti(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test.2"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, testAccCheckSecurityGroupRuleBasicMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupRuleMulti(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cidr_ip":                  "45.20.250.240/32",
						"source_security_group_id": REMOVEKEY,
					}),
				),
			},
		},
	})

}

func TestAccAliCloudECSSecurityGroupRuleBatch(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test.0"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, testAccCheckSecurityGroupRuleBasicMap)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupRuleBatch(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cidr_ip":                  "192.168.0.0/24",
						"source_security_group_id": REMOVEKEY,
					}),
				),
			},
		},
	})

}

func TestAccAliCloudECSSecurityGroupRulePrefixList(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, testAccCheckSecurityGroupRulePrefixList)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupRulePrefix(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":    "abc",
						"prefix_list_id": CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

func TestAccAliCloudECSSecurityGroupRuleEgressIpv6(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, map[string]string{
		"type":         "egress",
		"policy":       "accept",
		"description":  "SHDRP-7513",
		"port_range":   "443/443",
		"priority":     "1",
		"ipv6_cidr_ip": "2408:4004:cc:400::/56",
	})
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupEgressRuleIpv6(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "SHDRP-7513",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

func TestAccAliCloudECSSecurityGroupRuleIngressIpv6(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, testAccCheckSecurityGroupIngressRuleIpv6Map)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupIngressRuleIpv6(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_cidr_ip": "2408:4004:cc:400::/56",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

func TestAccAliCloudECSSecurityGroupRuleEgressOtherIpv6(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, map[string]string{
		"type":         "egress",
		"policy":       "accept",
		"description":  "SHDRP-7513",
		"port_range":   "443/443",
		"priority":     "1",
		"ipv6_cidr_ip": "2001:0db8:3c4d:0015:0000:0000:1a2f:1a2b/0",
	})
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupEgressRuleOtherIpv6(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_cidr_ip": "2001:db8:3c4d:15::1a2f:1a2b/0",
						"description":  "SHDRP-7513",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

func TestAccAliCloudECSSecurityGroupRuleIngressOtherIpv6(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, testAccCheckSecurityGroupIngressRuleIpv6Map)
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupIngressRuleOtherIpv6(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv6_cidr_ip": "2001:db8:3c4d:15::1a2f:1a2b/0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

func TestAccAliCloudECSSecurityGroupRuleEgressICMPv6(t *testing.T) {
	var v ecs.Permission
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	ra := resourceAttrInit(resourceId, map[string]string{
		"type":         "ingress",
		"policy":       "accept",
		"description":  "SHDRP-7513",
		"port_range":   "-1/-1",
		"priority":     "1",
		"ipv6_cidr_ip": "::/0",
	})
	serviceFunc := func() interface{} {
		return ecssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := resourceCheckInit(resourceId, &v, serviceFunc)
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupEgressRuleICMPv6(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "SHDRP-7513",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

// TestAccAliCloudECSSecurityGroupRuleSourceGroupOwnerIDCrossAccount verifies a real
// cross-account security group rule: Terraform manages the account 1 network and
// rule while an SDK-created account 2 peer supplies the literal security group ID.
// Both account IDs are verified with STS before any resource is created.
func TestAccAliCloudECSSecurityGroupRuleSourceGroupOwnerIDCrossAccount(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC is not set")
	}
	resourceId := "alicloud_security_group_rule.test"
	egressResourceId := "alicloud_security_group_rule.egress"
	name := tfacctest.RandString(4)
	peer := testAccPrepareSecurityGroupRuleCrossAccountPeer(t, name)
	testAccCheck := resourceAttrInit(resourceId, map[string]string{}).resourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupRuleSourceGroupOwnerIDCrossAccount(name, peer.securityGroupID, peer.accountID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type":                     "ingress",
						"ip_protocol":              "tcp",
						"nic_type":                 "intranet",
						"policy":                   "accept",
						"port_range":               "22/22",
						"priority":                 "1",
						"security_group_id":        CHECKSET,
						"source_security_group_id": CHECKSET,
						"source_group_owner_id":    peer.accountID,
						"cidr_ip":                  "",
					}),
					resource.TestCheckResourceAttr(egressResourceId, "type", "egress"),
					resource.TestCheckResourceAttr(egressResourceId, "source_group_owner_account", peer.accountID),
					resource.TestCheckResourceAttr(egressResourceId, "source_group_owner_id", peer.accountID),
				),
			},
			{
				Config:             hclSecurityGroupRuleSourceGroupOwnerIDCrossAccount(name, peer.securityGroupID, peer.accountID),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudECSSecurityGroupRuleCidrIp covers the accepted single IPv4 CIDR
// form and the plan-time rejection of a comma separated CIDR list (#4888).
func TestAccAliCloudECSSecurityGroupRuleCidrIp(t *testing.T) {
	resourceId := "alicloud_security_group_rule.test"
	name := tfacctest.RandString(4)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSecurityGroupRuleCidrIpDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclSecurityGroupRuleCidrIpSingle(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "type", "ingress"),
					resource.TestCheckResourceAttr(resourceId, "ip_protocol", "tcp"),
					resource.TestCheckResourceAttr(resourceId, "nic_type", "intranet"),
					resource.TestCheckResourceAttr(resourceId, "policy", "accept"),
					resource.TestCheckResourceAttr(resourceId, "port_range", "22/22"),
					resource.TestCheckResourceAttr(resourceId, "priority", "1"),
					resource.TestCheckResourceAttr(resourceId, "cidr_ip", "192.168.0.0/16"),
					resource.TestCheckResourceAttr(resourceId, "description", "tf-testAccSGRCidrIp"),
					resource.TestCheckResourceAttrSet(resourceId, "security_group_id"),
					resource.TestCheckResourceAttr(resourceId, "source_security_group_id", ""),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The original defect created the rule and failed about ten minutes
				// later while reading it back; the list is rejected at plan time now.
				Config:      hclSecurityGroupRuleCidrIpMultiple(name),
				ExpectError: regexp.MustCompile("multiple CIDRs are not supported in one security group rule"),
			},
			{
				// Restore the valid configuration after the rejected plan so the
				// post-test destroy does not reuse the invalid CIDR list.
				Config: hclSecurityGroupRuleCidrIpSingle(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr_ip", "192.168.0.0/16"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

type testAccSecurityGroupRuleCrossAccountPeer struct {
	accountID       string
	vpcID           string
	securityGroupID string
}

func testAccPrepareSecurityGroupRuleCrossAccountPeer(t *testing.T, name string) *testAccSecurityGroupRuleCrossAccountPeer {
	t.Helper()
	ak1 := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_1"))
	sk1 := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_1"))
	ak2 := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_2"))
	sk2 := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_2"))
	if ak1 == "" || sk1 == "" || ak2 == "" || sk2 == "" {
		t.Fatal("set ALICLOUD_ACCESS_KEY_1, ALICLOUD_SECRET_KEY_1, ALICLOUD_ACCESS_KEY_2, and ALICLOUD_SECRET_KEY_2 for the cross-account test")
	}

	t.Setenv("ALICLOUD_ACCESS_KEY", ak1)
	t.Setenv("ALICLOUD_SECRET_KEY", sk1)

	region := strings.TrimSpace(os.Getenv("ALICLOUD_REGION"))
	if region == "" {
		region = "cn-beijing"
		t.Setenv("ALICLOUD_REGION", region)
	}
	callerAccountID := func(label, ak, sk string) string {
		client, err := sdk.NewClientWithAccessKey(region, ak, sk)
		if err != nil {
			t.Fatalf("failed to build STS client for %s: %s", label, err)
		}
		request := requests.NewCommonRequest()
		request.Method = requests.POST
		request.Scheme = "https"
		request.Domain = "sts.aliyuncs.com"
		request.Version = "2015-04-01"
		request.Product = "Sts"
		request.ApiName = "GetCallerIdentity"
		request.TransToAcsRequest()
		response, err := client.ProcessCommonRequest(request)
		if err != nil {
			t.Fatalf("failed to get caller identity for %s: %s", label, err)
		}
		result := struct {
			AccountID string `json:"AccountId"`
		}{}
		if err := json.Unmarshal([]byte(response.GetHttpContentString()), &result); err != nil {
			t.Fatalf("failed to decode caller identity for %s: %s", label, err)
		}
		if strings.TrimSpace(result.AccountID) == "" {
			t.Fatalf("STS GetCallerIdentity returned an empty AccountId for %s", label)
		}
		return strings.TrimSpace(result.AccountID)
	}
	account1ID := callerAccountID("account 1", ak1, sk1)
	account2ID := callerAccountID("account 2", ak2, sk2)
	if account1ID == account2ID {
		t.Fatal("cross-account test requires the numbered credentials to belong to different accounts")
	}

	vpcClient, err := vpc.NewClientWithAccessKey(region, ak2, sk2)
	if err != nil {
		t.Fatalf("failed to build account 2 VPC client: %s", err)
	}
	ecsClient, err := ecs.NewClientWithAccessKey(region, ak2, sk2)
	if err != nil {
		t.Fatalf("failed to build account 2 ECS client: %s", err)
	}

	peer := &testAccSecurityGroupRuleCrossAccountPeer{accountID: account2ID}
	vpcRequest := vpc.CreateCreateVpcRequest()
	vpcRequest.ClientToken = helper.BuildClientToken("CreateVpc")
	vpcRequest.VpcName = fmt.Sprintf("tf-testAccSGRSrcOwnerCross%s-peer", name)
	vpcRequest.CidrBlock = "192.168.0.0/16"
	vpcResponse, err := vpcClient.CreateVpc(vpcRequest)
	if err != nil {
		t.Fatalf("failed to create account 2 peer VPC: %s", err)
	}
	peer.vpcID = vpcResponse.VpcId
	if peer.vpcID == "" {
		t.Fatal("account 2 CreateVpc returned an empty VpcId")
	}
	t.Cleanup(func() {
		if err := testAccCleanupSecurityGroupRulePeerVpc(vpcClient, peer.vpcID); err != nil {
			t.Errorf("failed to delete account 2 peer VPC: %s", err)
		}
	})
	if err := testAccWaitSecurityGroupRulePeerVpcAvailable(vpcClient, peer.vpcID); err != nil {
		t.Fatalf("failed waiting for account 2 peer VPC to become available: %s", err)
	}

	securityGroupRequest := ecs.CreateCreateSecurityGroupRequest()
	securityGroupRequest.ClientToken = helper.BuildClientToken("CreateSecurityGroup")
	securityGroupRequest.SecurityGroupName = fmt.Sprintf("tf-testAccSGRSrcOwnerCross%s-peer", name)
	securityGroupRequest.VpcId = peer.vpcID
	securityGroupResponse, err := ecsClient.CreateSecurityGroup(securityGroupRequest)
	if err != nil {
		t.Fatalf("failed to create account 2 peer security group: %s", err)
	}
	peer.securityGroupID = securityGroupResponse.SecurityGroupId
	if peer.securityGroupID == "" {
		t.Fatal("account 2 CreateSecurityGroup returned an empty SecurityGroupId")
	}
	t.Cleanup(func() {
		if err := testAccCleanupSecurityGroupRulePeerSecurityGroup(ecsClient, peer.securityGroupID); err != nil {
			t.Errorf("failed to delete account 2 peer security group: %s", err)
		}
	})

	return peer
}

func testAccWaitSecurityGroupRulePeerVpcAvailable(client *vpc.Client, vpcID string) error {
	return retry.Retry(5*time.Minute, func() *retry.RetryError {
		request := vpc.CreateDescribeVpcsRequest()
		request.VpcId = vpcID
		response, err := client.DescribeVpcs(request)
		if err != nil {
			return retry.NonRetryableError(err)
		}
		if len(response.Vpcs.Vpc) == 0 {
			return retry.NonRetryableError(fmt.Errorf("VPC %s was not found", vpcID))
		}
		if response.Vpcs.Vpc[0].Status == "Available" {
			return nil
		}
		return retry.RetryableError(fmt.Errorf("VPC %s is in status %s", vpcID, response.Vpcs.Vpc[0].Status))
	})
}

func testAccCleanupSecurityGroupRulePeerSecurityGroup(client *ecs.Client, securityGroupID string) error {
	request := ecs.CreateDeleteSecurityGroupRequest()
	request.SecurityGroupId = securityGroupID
	if _, err := client.DeleteSecurityGroup(request); err != nil {
		if !tferrs.NotFoundError(err) && !tferrs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound"}) {
			return err
		}
	}

	return retry.Retry(5*time.Minute, func() *retry.RetryError {
		request := ecs.CreateDescribeSecurityGroupsRequest()
		request.SecurityGroupId = securityGroupID
		response, err := client.DescribeSecurityGroups(request)
		if err != nil {
			if tferrs.NotFoundError(err) || tferrs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound"}) {
				return nil
			}
			return retry.NonRetryableError(err)
		}
		if len(response.SecurityGroups.SecurityGroup) == 0 {
			return nil
		}
		return retry.RetryableError(fmt.Errorf("security group %s still exists", securityGroupID))
	})
}

func testAccCleanupSecurityGroupRulePeerVpc(client *vpc.Client, vpcID string) error {
	err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		request := vpc.CreateDeleteVpcRequest()
		request.VpcId = vpcID
		_, err := client.DeleteVpc(request)
		if err == nil || tferrs.NotFoundError(err) || tferrs.IsExpectedErrors(err, []string{"InvalidResource.NotFound", "InvalidVpcID.NotFound"}) {
			return nil
		}
		if tferrs.IsExpectedErrors(err, []string{"IncorrectVpcStatus"}) {
			return retry.RetryableError(err)
		}
		return retry.NonRetryableError(err)
	})
	if err != nil {
		return err
	}

	return retry.Retry(5*time.Minute, func() *retry.RetryError {
		request := vpc.CreateDescribeVpcsRequest()
		request.VpcId = vpcID
		response, err := client.DescribeVpcs(request)
		if err != nil {
			if tferrs.NotFoundError(err) || tferrs.IsExpectedErrors(err, []string{"InvalidResource.NotFound", "InvalidVpcID.NotFound"}) {
				return nil
			}
			return retry.NonRetryableError(err)
		}
		if len(response.Vpcs.Vpc) == 0 {
			return nil
		}
		return retry.RetryableError(fmt.Errorf("VPC %s still exists", vpcID))
	})
}

var testAccCheckSecurityGroupRuleBasicMap = map[string]string{
	"type":                     "ingress",
	"ip_protocol":              "tcp",
	"nic_type":                 "intranet",
	"policy":                   "drop",
	"port_range":               "22/22",
	"priority":                 "100",
	"security_group_id":        CHECKSET,
	"source_security_group_id": CHECKSET,
	"security_group_rule_id":   CHECKSET,
	"cidr_ip":                  "",
}

var testAccCheckSecurityGroupIngressRuleIpv6Map = map[string]string{
	"type":              "ingress",
	"ip_protocol":       "tcp",
	"nic_type":          "intranet",
	"policy":            "drop",
	"port_range":        "22/22",
	"priority":          "100",
	"security_group_id": CHECKSET,
	"cidr_ip":           "",
}

var testAccCheckSecurityGroupRulePrefixList = map[string]string{
	"type":              "ingress",
	"ip_protocol":       "tcp",
	"nic_type":          "intranet",
	"policy":            "accept",
	"port_range":        "22/22",
	"priority":          "100",
	"security_group_id": CHECKSET,
}

func testAccCheckSecurityGroupRuleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	ecsService := ecssvc.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_security_group_rule" {
			continue
		}
		_, err := ecsService.DescribeSecurityGroupRule(rs.Primary.ID)

		// Verify the error is what we want
		if err != nil && !tferrs.NotFoundError(err) {
			return tferrs.WrapError(err)
		}
	}

	return nil
}

// testAccCheckSecurityGroupRuleCidrIpDestroy fails when the rule is still
// readable after destroy; the shared helper only ignores NotFound errors.
func testAccCheckSecurityGroupRuleCidrIpDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	ecsService := ecssvc.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_security_group_rule" {
			continue
		}
		rule, err := ecsService.DescribeSecurityGroupRule(rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("security group rule %s still exists: %#v", rs.Primary.ID, rule)
		}
		if !tferrs.NotFoundError(err) {
			return tferrs.WrapError(err)
		}
	}

	return nil
}

func hclSecurityGroupRuleBasic(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRBase%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  count               = 2
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type                     = "ingress"
  ip_protocol              = "tcp"
  nic_type                 = "intranet"
  policy                   = "drop"
  port_range               = "22/22"
  priority                 = 100
  security_group_id        = alicloud_security_group.test.0.id
  source_security_group_id = alicloud_security_group.test.1.id
  description              = "abc"
}
`, name)
}

func hclSecurityGroupRulePrefix(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRPrefix%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.vpcs.0.id
  security_group_name = var.name
}

resource "alicloud_ecs_prefix_list" "test" {
  address_family   = "IPv4"
  max_entries      = 2
  prefix_list_name = "tftest"
  description      = "description"
  entry {
    cidr        = "192.168.0.0/24"
    description = "description"
  }
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  ip_protocol       = "tcp"
  prefix_list_id    = alicloud_ecs_prefix_list.test.id
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "22/22"
  priority          = 100
  security_group_id = alicloud_security_group.test.id
  description       = "abc"
}
`, name)
}

func hclSecurityGroupRuleCidrIp(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGR-CIRDIP%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  count               = 2
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "drop"
  port_range        = "22/22"
  priority          = 100
  security_group_id = alicloud_security_group.test.0.id
  cidr_ip           = "0.0.0.0/0"
  description       = "abcd"
}
`, name)
}

func hclSecurityGroupRuleCidrIpSingle(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRCidrIp%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "22/22"
  priority          = 1
  security_group_id = alicloud_security_group.test.id
  cidr_ip           = "192.168.0.0/16"
  description       = "tf-testAccSGRCidrIp"
}
`, name)
}

func hclSecurityGroupRuleCidrIpMultiple(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRCidrIpMulti%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "22/22"
  priority          = 1
  security_group_id = alicloud_security_group.test.id
  cidr_ip           = "192.168.0.0/16,10.0.0.0/8"
}
`, name)
}

func hclSecurityGroupRuleDescription(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGR-desc%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  count               = 2
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "drop"
  port_range        = "22/22"
  priority          = 100
  security_group_id = alicloud_security_group.test.0.id
  cidr_ip           = "0.0.0.0/0"
  description       = "description"
}
`, name)
}

func hclSecurityGroupRuleAll(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGR_all%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  count               = 2
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "drop"
  port_range        = "22/22"
  priority          = 100
  security_group_id = alicloud_security_group.test.0.id
  cidr_ip           = "0.0.0.0/0"
  description       = "abcd"
}
`, name)
}

func hclSecurityGroupRuleMulti(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRMulti%s"
}

variable "cidr_ip_list" {
  type    = list(string)
  default = ["50.255.255.255/32", "75.250.250.250/32", "45.20.250.240/32"]
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  security_group_name = var.name
  description         = "Security group for rules"
  vpc_id              = data.alicloud_vpcs.test.ids.0
}

resource "alicloud_security_group_rule" "test" {
  count             = length(compact(var.cidr_ip_list))
  security_group_id = alicloud_security_group.test.id
  type              = "ingress"
  policy            = "drop"
  port_range        = "22/22"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  priority          = 100
  cidr_ip           = element(var.cidr_ip_list, count.index)
}
`, name)
}

func hclSecurityGroupRuleBatch(name string) string {
	cidrIpList := make([]string, 0, 40)
	for i := 0; i < 40; i++ {
		cidrIpList = append(cidrIpList, fmt.Sprintf(`"192.168.%d.0/24"`, i))
	}
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRBatch%s"
}

variable "cidr_ip_list" {
  type    = list(string)
  default = [%s]
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  security_group_name = var.name
  description         = "Security group for batch rules"
  vpc_id              = data.alicloud_vpcs.test.ids.0
}

resource "alicloud_security_group_rule" "test" {
  count             = length(compact(var.cidr_ip_list))
  security_group_id = alicloud_security_group.test.id
  type              = "ingress"
  policy            = "drop"
  port_range        = "22/22"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  priority          = 100
  cidr_ip           = element(var.cidr_ip_list, count.index)
}
`, name, strings.Join(cidrIpList, ", "))
}

func hclSecurityGroupIngressRuleIpv6(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRIngressIpv6%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  security_group_name = var.name
  description         = "Security group for rules"
  vpc_id              = data.alicloud_vpcs.test.ids.0
}

resource "alicloud_security_group_rule" "test" {
  security_group_id = alicloud_security_group.test.id
  type              = "ingress"
  policy            = "drop"
  port_range        = "22/22"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  priority          = 100
  ipv6_cidr_ip      = "2408:4004:cc:400::/56"
}
`, name)
}

func hclSecurityGroupIngressRuleOtherIpv6(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGRIngressOtherIpv6%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  security_group_name = var.name
  description         = "Security group for rules"
  vpc_id              = data.alicloud_vpcs.test.ids.0
}

resource "alicloud_security_group_rule" "test" {
  security_group_id = alicloud_security_group.test.id
  type              = "ingress"
  policy            = "drop"
  port_range        = "22/22"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  priority          = 100
  ipv6_cidr_ip      = "2001:0db8:3c4d:0015:0000:0000:1a2f:1a2b/0"
}
`, name)
}

func hclSecurityGroupEgressRule(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGREgress%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "egress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "443/443"
  priority          = "1"
  security_group_id = alicloud_security_group.test.id
  cidr_ip           = "182.254.11.243/32"
  description       = "SHDRP-7513"
}
`, name)
}

func hclSecurityGroupEgressRuleIpv6(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGREgressIpv6%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "egress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "443/443"
  priority          = "1"
  security_group_id = alicloud_security_group.test.id
  ipv6_cidr_ip      = "2408:4004:cc:400::/56"
  description       = "SHDRP-7513"
}
`, name)
}

func hclSecurityGroupEgressRuleOtherIpv6(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGREgressOtherIpv6%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "egress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "443/443"
  priority          = "1"
  security_group_id = alicloud_security_group.test.id
  ipv6_cidr_ip      = "2001:0db8:3c4d:0015:0000:0000:1a2f:1a2b/0"
  description       = "SHDRP-7513"
}
`, name)
}

func hclSecurityGroupEgressRuleDescription(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGREgressDesc%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
  inner_access_policy = "Accept"
}

resource "alicloud_security_group_rule" "test" {
  type              = "egress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "443/443"
  priority          = "1"
  security_group_id = alicloud_security_group.test.id
  cidr_ip           = "182.254.11.243/32"
  description       = "SHDRP-7512"
}
`, name)
}

func hclSecurityGroupEgressRuleICMPv6(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSGREgressIpv6%s"
}

data "alicloud_vpcs" "test" {
  name_regex = "^default-NODELETING$"
}

resource "alicloud_security_group" "test" {
  vpc_id              = data.alicloud_vpcs.test.ids.0
  security_group_name = var.name
}

resource "alicloud_security_group_rule" "test" {
  type              = "ingress"
  ip_protocol       = "icmpv6"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "-1/-1"
  priority          = "1"
  security_group_id = alicloud_security_group.test.id
  ipv6_cidr_ip      = "::/0"
  description       = "SHDRP-7513"
}
`, name)
}

func hclSecurityGroupRuleSourceGroupOwnerIDCrossAccount(name string, peerSecurityGroupID string, peerAccountID string) string {
	resourceName := fmt.Sprintf("tf-testAccSGRSrcOwnerCross%s", name)
	return fmt.Sprintf(`
# Terraform owns only account 1 resources. The account 2 peer is created by the
# Go test with the numbered account 2 SDK client and passed here by literal ID.
resource "alicloud_vpc" "own" {
  vpc_name   = "%s-own"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_security_group" "test" {
  vpc_id              = alicloud_vpc.own.id
  security_group_name = "%s"
}

resource "alicloud_security_group_rule" "test" {
  type                     = "ingress"
  ip_protocol              = "tcp"
  nic_type                 = "intranet"
  policy                   = "accept"
  port_range               = "22/22"
  priority                 = 1
  security_group_id        = alicloud_security_group.test.id
  source_security_group_id = "%s"
  source_group_owner_id    = "%s"
  description              = "tf-testAccSGRSrcOwnerCross"
}

# Exercise independent legacy account and owner ID passthrough in the egress direction.
resource "alicloud_security_group_rule" "egress" {
  type                       = "egress"
  ip_protocol                = "tcp"
  nic_type                   = "intranet"
  policy                     = "accept"
  port_range                 = "443/443"
  priority                   = 1
  security_group_id          = alicloud_security_group.test.id
  source_security_group_id   = "%s"
  source_group_owner_account = "%s"
  source_group_owner_id      = "%s"
  description                = "tf-testAccSGRSrcOwnerCrossEgress"
}
`, resourceName, resourceName, peerSecurityGroupID, peerAccountID, peerSecurityGroupID, peerAccountID, peerAccountID)
}

func TestUnitECSSecurityGroupRuleInvalidImportID(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceAliyunSecurityGroupRule().Schema, map[string]interface{}{})
	// Reading a malformed ID must return a format error instead of panicking
	// with an index-out-of-range crash (#4888).
	for _, id := range []string{
		"sgr-wz94ntdd0kr6ns3m6hgy",
		"sg-bp11r3e0h88zlzt7n9y7_ingress_icmp_1_65535_0.0.0.0/0",
		"sg-12345678:ingress",
		"sg-12345678:ingress:tcp:80/80:internet:10.0.0.0/8:accept:1:extra",
	} {
		d.SetId(id)
		err := resourceAliyunSecurityGroupRuleRead(d, nil)
		if err == nil || !strings.Contains(err.Error(), "Expected ID in format") {
			t.Fatalf("expected a format error for malformed rule ID %q, got %v", id, err)
		}
	}

	// A legacy six-part ID must parse to an empty value instead of panicking.
	d.SetId("sg-12345678:ingress:tcp:80/80:internet:0.0.0.0/0")
	if v := parseSecurityRuleId(d, nil, 6); v != "" {
		t.Fatalf("expected empty policy for a six-part ID, got %q", v)
	}
}

func TestUnitECSSecurityGroupRuleCidrIpValidation(t *testing.T) {
	validateFunc := resourceAliyunSecurityGroupRule().Schema["cidr_ip"].ValidateFunc
	if validateFunc == nil {
		t.Fatal("expected cidr_ip to declare a ValidateFunc")
	}

	for _, value := range []string{"0.0.0.0/0", "192.168.0.0/16", "172.16.5.4", "182.254.11.243/32", "10.0.0.0/8"} {
		if _, errs := validateFunc(value, "cidr_ip"); len(errs) != 0 {
			t.Fatalf("expected %q to be accepted, got %v", value, errs)
		}
	}

	// A comma or whitespace separated list must be rejected at plan time instead
	// of being sent to the API and failing later while reading the rule back (#4888).
	for _, value := range []string{"192.168.0.0/16,10.0.0.0/8", "192.168.0.0/16 10.0.0.0/8", "1.2.3.4, 5.6.7.8"} {
		_, errs := validateFunc(value, "cidr_ip")
		if len(errs) != 1 {
			t.Fatalf("expected %q to be rejected, got %v", value, errs)
		}
		if !strings.Contains(errs[0].Error(), "multiple CIDRs are not supported in one security group rule") {
			t.Fatalf("expected the multi-CIDR advice for %q, got %v", value, errs[0])
		}
		if !strings.Contains(errs[0].Error(), "define one alicloud_security_group_rule resource per CIDR") {
			t.Fatalf("expected the per-CIDR resource advice for %q, got %v", value, errs[0])
		}
	}

	// A single value that is only padded or has a trailing separator keeps the
	// generic single-value message instead of the multi-CIDR advice.
	for _, value := range []string{" 192.168.0.0/16", "192.168.0.0/16 ", "192.168.0.0/16,"} {
		_, errs := validateFunc(value, "cidr_ip")
		if len(errs) != 1 {
			t.Fatalf("expected %q to be rejected, got %v", value, errs)
		}
		if strings.Contains(errs[0].Error(), "multiple CIDRs") {
			t.Fatalf("expected the generic message for %q, got %v", value, errs[0])
		}
		if !strings.Contains(errs[0].Error(), "must be a valid IPv4 address or CIDR block") {
			t.Fatalf("expected the generic IPv4 message for %q, got %v", value, errs[0])
		}
	}

	// IPv6 values belong to ipv6_cidr_ip and must say so.
	for _, value := range []string{"::/0", "2001:db8::/32", "::1", "::ffff:192.168.0.1"} {
		_, errs := validateFunc(value, "cidr_ip")
		if len(errs) != 1 {
			t.Fatalf("expected %q to be rejected, got %v", value, errs)
		}
		if !strings.Contains(errs[0].Error(), "ipv6_cidr_ip") {
			t.Fatalf("expected the ipv6_cidr_ip hint for %q, got %v", value, errs[0])
		}
	}

	// An explicitly empty value keeps the pre-existing "empty means unset"
	// behaviour: d.GetOk already skips it, so rejecting it here would break
	// configurations that pass an empty module or variable default.
	if _, errs := validateFunc("", "cidr_ip"); len(errs) != 0 {
		t.Fatalf("expected the empty string to be treated as unset, got %v", errs)
	}

	for _, value := range []string{"not-a-cidr", "192.168.0.0/33", "192.168.0.0/16/8"} {
		_, errs := validateFunc(value, "cidr_ip")
		if len(errs) != 1 {
			t.Fatalf("expected %q to be rejected, got %v", value, errs)
		}
		if !strings.Contains(errs[0].Error(), "must be a valid IPv4 address or CIDR block") {
			t.Fatalf("expected the generic IPv4 message for %q, got %v", value, errs[0])
		}
	}
}
