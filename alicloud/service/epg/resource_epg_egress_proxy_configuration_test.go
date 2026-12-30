package epg_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/epg"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const egressProxyConfigurationResourceId = "alicloud_epg_egress_proxy_configuration.default"

const egressProxyConfigurationsDataSourceId = "data.alicloud_epg_egress_proxy_configurations.default"

var (
	epgTestEndpoints   sync.Map
	epgTestSignVersion sync.Map
)

// epgTestClient builds a configured *client.AliyunClient straight from the
// ALICLOUD_* env vars so rule-group fixtures can be provisioned out-of-band;
// acctest.Provider.Meta() is nil until terraform configures the provider.
func epgTestClient(region string) (*client.AliyunClient, error) {
	accessKey := os.Getenv("ALICLOUD_ACCESS_KEY")
	secretKey := os.Getenv("ALICLOUD_SECRET_KEY")
	if accessKey == "" || secretKey == "" {
		return nil, fmt.Errorf("empty ALICLOUD_ACCESS_KEY/ALICLOUD_SECRET_KEY")
	}
	securityToken := os.Getenv("ALICLOUD_SECURITY_TOKEN")
	conf := config.Config{
		Region:      config.Region(region),
		RegionId:    region,
		AccessKey:   accessKey,
		SecretKey:   secretKey,
		Protocol:    "HTTPS",
		Endpoints:   &epgTestEndpoints,
		SignVersion: &epgTestSignVersion,
	}
	if securityToken != "" {
		conf.SecurityToken = securityToken
	}
	credentialConfig := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(accessKey).
		SetAccessKeySecret(secretKey)
	if v := strings.TrimSpace(securityToken); v != "" {
		credentialConfig.SetType("sts").SetSecurityToken(v)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, err
	}
	conf.Credential = credential
	return client.NewClient(&conf)
}

func epgTestRpc(ctx context.Context, c *client.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return c.RpcPostWithContext(ctx, "EPG", "2026-07-15", action, nil, request)
}

// createEgressProxyRuleGroupForTest isolates configuration tests from the rule-group resource lifecycle.
func createEgressProxyRuleGroupForTest(t *testing.T, c *client.AliyunClient, name string) string {
	t.Helper()
	id, err := createEgressProxyRuleGroupForTestWithWait(t, c, name, 3*time.Minute, 3*time.Second)
	if err != nil {
		t.Fatalf("creating egress proxy rule group fixture %q: %s", name, err)
	}
	return id
}

func createEgressProxyRuleGroupForTestWithWait(t *testing.T, c *client.AliyunClient, name string, waitTimeout, pollInterval time.Duration) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	response, err := epgTestRpc(ctx, c, "CreateEgressProxyRuleGroup", map[string]interface{}{
		"EgressProxyRuleGroupName": name,
	})
	if err != nil {
		return "", fmt.Errorf("creating egress proxy rule group: %w", err)
	}
	id, _ := response["EgressProxyRuleGroupId"].(string)
	if id == "" {
		return "", fmt.Errorf("CreateEgressProxyRuleGroup returned no EgressProxyRuleGroupId: %v", response)
	}
	registerEgressProxyRuleGroupCleanup(t, c, id)
	deadline := time.Now().Add(waitTimeout)
	for {
		object, err := epgTestRpc(ctx, c, "GetEgressProxyRuleGroupAttribute", map[string]interface{}{"EgressProxyRuleGroupId": id})
		if err == nil {
			if status, _ := object["Status"].(string); status == "Available" {
				return id, nil
			}
		} else if !strings.Contains(err.Error(), "ResourceNotFound") {
			return id, fmt.Errorf("reading egress proxy rule group after create: %w", err)
		}
		if time.Now().After(deadline) {
			return id, fmt.Errorf("egress proxy rule group did not become Available within the wait budget")
		}
		time.Sleep(pollInterval)
	}
}

func registerEgressProxyRuleGroupCleanup(t *testing.T, c *client.AliyunClient, ids ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, id := range ids {
			if err := deleteEgressProxyRuleGroupAndWait(c, id, 3*time.Minute); err != nil {
				t.Errorf("cleaning up egress proxy rule group %s: %s", id, err)
			}
		}
	})
}

// deleteEgressProxyRuleGroupAndWait deletes a fixture rule group and reads it
// back until the API reports it gone, because Delete is asynchronous.
func deleteEgressProxyRuleGroupAndWait(c *client.AliyunClient, id string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if _, err := epgTestRpc(ctx, c, "DeleteEgressProxyRuleGroup", map[string]interface{}{"EgressProxyRuleGroupId": id}); err != nil && !strings.Contains(err.Error(), "ResourceNotFound") {
			lastErr = err
		}
		_, err := epgTestRpc(ctx, c, "GetEgressProxyRuleGroupAttribute", map[string]interface{}{"EgressProxyRuleGroupId": id})
		if err != nil && strings.Contains(err.Error(), "ResourceNotFound") {
			return nil
		}
		if err == nil {
			lastErr = fmt.Errorf("rule group %s is still readable", id)
		}
		time.Sleep(3 * time.Second)
	}
	return fmt.Errorf("rule group %s was not deleted within %s: %v", id, timeout, lastErr)
}

func TestAccAliCloudEpgEgressProxyConfiguration_basic0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-conf-%d", tfacctest.RandIntRange(10000, 99999))
	updatedName := name + "-upd"
	var createdId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyConfigurationDestroy,
		Steps: []resource.TestStep{
			{
				// The first step keeps only the required arguments so the
				// minimal create, service defaults and read convergence are
				// exercised without explicit description, tags or phases.
				Config: testAccEpgEgressProxyConfigurationMinimal(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(egressProxyConfigurationResourceId, "create_time", regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)),
					resource.TestCheckResourceAttr(egressProxyConfigurationResourceId, "region_id", "cn-hangzhou"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", egressProxyConfigurationResourceId)
						}
						createdId = rs.Primary.ID
						if rs.Primary.Attributes["egress_proxy_configuration_id"] != rs.Primary.ID {
							return fmt.Errorf("egress_proxy_configuration_id %q differs from id %q", rs.Primary.Attributes["egress_proxy_configuration_id"], rs.Primary.ID)
						}
						return nil
					},
					testAccCheckEpgRemotePhaseActions(map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_configuration_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("description"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{})),
					// Omitted block: the service defaults are read back.
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_dns"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_request"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("post_response"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyConfigurationsDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// Explicit description, tags and null phases stay unmanaged in
				// state while the service applies Allow for null phases.
				Config: testAccEpgEgressProxyConfigurationBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(egressProxyConfigurationResourceId, "description", "tf-testacc-epg-conf"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", egressProxyConfigurationResourceId)
						}
						if rs.Primary.ID != createdId {
							return fmt.Errorf("explicit defaults update replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
					testAccCheckEpgRemotePhaseActions(map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-conf")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_dns"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_request"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("post_response"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
					})),
					statecheck.ExpectKnownValue(egressProxyConfigurationsDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
					// Explicit null phases are unmanaged defaults in state while import reads service values.
					"default_rule_phase_actions",
				},
			},
			{
				// Null phases must not trigger a provider inconsistency error:
				// post_response stays unmanaged (null) while pre_dns/pre_request
				// are managed explicitly.
				Config: testAccEpgEgressProxyConfigurationUpdate(updatedName),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state after update", egressProxyConfigurationResourceId)
						}
						if rs.Primary.ID != createdId {
							return fmt.Errorf("update replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
					testAccCheckEpgRemotePhaseActions(map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Allow"}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_configuration_name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-conf-updated")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_dns"), knownvalue.StringExact("Deny")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_request"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("post_response"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
						"Env":     knownvalue.StringExact("test"),
					})),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
					// Explicit null phases are unmanaged defaults in state while import reads service values.
					"default_rule_phase_actions",
				},
			},
			{
				Config: testAccEpgEgressProxyConfigurationOmitBlock(updatedName),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state after omitting phase actions", egressProxyConfigurationResourceId)
						}
						if rs.Primary.ID != createdId {
							return fmt.Errorf("omitting phase actions replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
					testAccCheckEpgRemotePhaseActions(map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Allow"}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_dns"), knownvalue.StringExact("Deny")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_request"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("post_response"), knownvalue.Null()),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
					"default_rule_phase_actions",
				},
			},
			{
				// Explicit null phases remain unmanaged and preserve the latest remote
				// values, while the omitted description and tags clear remote values.
				Config: testAccEpgEgressProxyConfigurationClear(updatedName),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state after clear", egressProxyConfigurationResourceId)
						}
						if rs.Primary.ID != createdId {
							return fmt.Errorf("clear replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
					testAccCheckEpgRemotePhaseActions(map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Allow"}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("description"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{})),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_dns"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_request"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("post_response"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
					// Explicit null phases are unmanaged defaults in state while import reads service values.
					"default_rule_phase_actions",
				},
			},
			{
				// Invalid phase values are rejected before any API call.
				Config:      testAccEpgEgressProxyConfigurationInvalidPhase(updatedName),
				ExpectError: regexp.MustCompile(`post_response must be ` + "`Allow` or `Deny`"),
			},
			{
				Config:      testAccEpgEgressProxyConfigurationEmptyResourceGroup(updatedName),
				ExpectError: regexp.MustCompile(`resource_group_id must not be an empty string`),
			},
			{
				// Invalid rule group entries are rejected before any API call.
				Config:      testAccEpgEgressProxyConfigurationInvalidRuleGroups(updatedName),
				ExpectError: regexp.MustCompile(`duplicate egress_proxy_rule_group_id`),
			},
			{
				// Duplicate priorities across different groups are rejected before any API call.
				Config:      testAccEpgEgressProxyConfigurationInvalidPriority(updatedName),
				ExpectError: regexp.MustCompile(`priority 100 is already used`),
			},
			{
				// More than 10 rule groups are rejected before any API call.
				Config:      testAccEpgEgressProxyConfigurationInvalidGroupCount(updatedName),
				ExpectError: regexp.MustCompile(`at most 10 entries`),
			},
			{
				// Null pre_dns preserves the remote Deny established before import setup.
				Config: testAccEpgEgressProxyConfigurationImportNullAndEmpty(updatedName),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found before persistent import", egressProxyConfigurationResourceId)
						}
						if rs.Primary.ID != createdId {
							return fmt.Errorf("import setup replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
					testAccCheckEpgRemotePhaseActions(map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Allow"}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_dns"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("pre_request"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("default_rule_phase_actions").AtMapKey("post_response"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
					"default_rule_phase_actions",
				},
			},
			{
				Config: testAccEpgEgressProxyConfigurationForget(),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						if _, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]; ok {
							return fmt.Errorf("%s is still managed before persistent import", egressProxyConfigurationResourceId)
						}
						return nil
					},
					testAccCheckEpgRemoteConfigurationIdentity(func() string { return createdId }),
				),
			},
			{
				Config:             testAccEpgEgressProxyConfigurationImportNullAndEmpty(updatedName),
				ResourceName:       egressProxyConfigurationResourceId,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					if createdId == "" {
						return "", fmt.Errorf("configuration ID was not captured before persistent import")
					}
					return createdId, nil
				},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 || states[0] == nil {
						return fmt.Errorf("persistent import returned %d states, want 1", len(states))
					}
					if states[0].ID != createdId {
						return fmt.Errorf("persistent import ID %q differs from %q", states[0].ID, createdId)
					}
					if got := states[0].Attributes["egress_proxy_configuration_name"]; got != updatedName {
						return fmt.Errorf("persistent import name %q differs from %q", got, updatedName)
					}
					return nil
				},
			},
			{
				// The plan must use the persisted import state, including null phases and empty tags.
				Config:             testAccEpgEgressProxyConfigurationImportNullAndEmpty(updatedName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// The imported description-only update must preserve remote PreDns=Deny.
				Config: testAccEpgEgressProxyConfigurationImportNullAndEmpty(updatedName, "tf-testacc-epg-conf-imported"),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found after imported update", egressProxyConfigurationResourceId)
						}
						if rs.Primary.ID != createdId {
							return fmt.Errorf("imported update replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
					testAccCheckEpgRemotePhaseActions(map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Allow"}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-conf-imported")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
					"default_rule_phase_actions",
				},
			},
			{
				// An explicit phase change after import must not mix config nulls with prior siblings.
				Config: testAccEpgEgressProxyConfigurationImportedPhaseUpdate(updatedName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEpgRemotePhaseActions(map[string]string{"PreDns": "Deny", "PreRequest": "Deny", "PostResponse": "Allow"}),
					resource.TestCheckResourceAttr(egressProxyConfigurationResourceId, "default_rule_phase_actions.pre_request", "Deny"),
				),
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
					"default_rule_phase_actions",
				},
			},
			{
				Config:             testAccEpgEgressProxyConfigurationImportedPhaseUpdate(updatedName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccCheckEpgRemotePhaseActions(expected map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", egressProxyConfigurationResourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.RpcPost("EPG", "2026-07-15", "GetEgressProxyConfigurationAttribute", nil, map[string]interface{}{"EgressProxyConfigurationId": rs.Primary.ID}, false)
		if err != nil {
			return fmt.Errorf("reading remote phase actions of %s: %s", rs.Primary.ID, err)
		}
		raw, ok := response["DefaultRulePhaseActions"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("remote DefaultRulePhaseActions of %s is %T, not an object", rs.Primary.ID, response["DefaultRulePhaseActions"])
		}
		for key, want := range expected {
			got, _ := raw[key].(string)
			if got != want {
				return fmt.Errorf("remote DefaultRulePhaseActions.%s of %s is %q, want %q", key, rs.Primary.ID, got, want)
			}
		}
		return nil
	}
}

func testAccCheckEpgRemoteRuleGroups(expected map[string]int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", egressProxyConfigurationResourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.RpcPost("EPG", "2026-07-15", "GetEgressProxyConfigurationAttribute", nil, map[string]interface{}{"EgressProxyConfigurationId": rs.Primary.ID}, false)
		if err != nil {
			return fmt.Errorf("reading remote rule groups of %s: %s", rs.Primary.ID, err)
		}
		rawGroups, ok := response["RuleGroups"].([]interface{})
		if !ok {
			return fmt.Errorf("remote RuleGroups of %s is %T, not an array", rs.Primary.ID, response["RuleGroups"])
		}
		actual := make(map[string]string, len(rawGroups))
		for _, raw := range rawGroups {
			group, ok := raw.(map[string]interface{})
			if !ok {
				return fmt.Errorf("remote rule group of %s is %T, not an object", rs.Primary.ID, raw)
			}
			id, _ := group["EgressProxyRuleGroupId"].(string)
			if id == "" {
				return fmt.Errorf("remote rule group of %s has an empty ID", rs.Primary.ID)
			}
			actual[id] = fmt.Sprint(group["Priority"])
		}
		if len(actual) != len(expected) {
			return fmt.Errorf("remote rule groups of %s are %v, want %v", rs.Primary.ID, actual, expected)
		}
		for id, want := range expected {
			if actual[id] != fmt.Sprint(want) {
				return fmt.Errorf("remote rule group %s priority of %s is %q, want %d", id, rs.Primary.ID, actual[id], want)
			}
		}
		return nil
	}
}

func testAccCheckEpgRemoteResourceGroup(expectedGroupAddress string, createdId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", egressProxyConfigurationResourceId)
		}
		if rs.Primary.ID != *createdId {
			return fmt.Errorf("resource group transition replaced the configuration: id %q -> %q", *createdId, rs.Primary.ID)
		}
		group, ok := s.RootModule().Resources[expectedGroupAddress]
		if !ok {
			return fmt.Errorf("resource group %s not found in state", expectedGroupAddress)
		}
		if got := rs.Primary.Attributes["resource_group_id"]; got != group.Primary.ID {
			return fmt.Errorf("state resource_group_id = %q, want %s", got, group.Primary.ID)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.RpcPost("EPG", "2026-07-15", "GetEgressProxyConfigurationAttribute", nil, map[string]interface{}{"EgressProxyConfigurationId": rs.Primary.ID}, false)
		if err != nil {
			return fmt.Errorf("reading remote resource group of %s: %s", rs.Primary.ID, err)
		}
		if got, _ := response["ResourceGroupId"].(string); got != group.Primary.ID {
			return fmt.Errorf("remote resource_group_id of %s = %q, want %s", rs.Primary.ID, got, group.Primary.ID)
		}
		return nil
	}
}

func testAccCheckEpgRemoteConfigurationIdentity(id func() string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		want := id()
		if want == "" {
			return fmt.Errorf("remote configuration ID is empty")
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.RpcPost("EPG", "2026-07-15", "GetEgressProxyConfigurationAttribute", nil, map[string]interface{}{"EgressProxyConfigurationId": want}, false)
		if err != nil {
			return fmt.Errorf("reading forgotten configuration %s: %s", want, err)
		}
		if got, _ := response["EgressProxyConfigurationId"].(string); got != want {
			return fmt.Errorf("remote configuration ID %q differs from %q", got, want)
		}
		return nil
	}
}

func testAccEpgEgressProxyConfigurationMinimal(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
}

data "alicloud_epg_egress_proxy_configurations" "default" {
  ids = [alicloud_epg_egress_proxy_configuration.default.id]
}
`, name)
}

func testAccEpgEgressProxyConfigurationBasic(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "tf-testacc-epg-conf"
  default_rule_phase_actions = {
    pre_dns       = null
    pre_request   = "Allow"
    post_response = null
  }
  tags = {
    Created = "TF"
  }
}

data "alicloud_epg_egress_proxy_configurations" "default" {
  ids = [alicloud_epg_egress_proxy_configuration.default.id]
}
`, name)
}

func testAccEpgEgressProxyConfigurationUpdate(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "tf-testacc-epg-conf-updated"
  default_rule_phase_actions = {
    pre_dns       = "Deny"
    pre_request   = "Allow"
    post_response = null
  }
  tags = {
    Created = "TF"
    Env     = "test"
  }
}

data "alicloud_epg_egress_proxy_configurations" "default" {
  ids = [alicloud_epg_egress_proxy_configuration.default.id]
}
`, name)
}

func testAccEpgEgressProxyConfigurationClear(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  default_rule_phase_actions = {
    pre_dns       = null
    pre_request   = null
    post_response = null
  }
}

data "alicloud_epg_egress_proxy_configurations" "default" {
  ids = [alicloud_epg_egress_proxy_configuration.default.id]
}
`, name)
}

func testAccEpgEgressProxyConfigurationImportNullAndEmpty(name string, descriptions ...string) string {
	description := ""
	if len(descriptions) > 0 && descriptions[0] != "" {
		description = fmt.Sprintf("description = %q", descriptions[0])
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  %s
  default_rule_phase_actions = {
    pre_dns       = null
    pre_request   = "Allow"
    post_response = null
  }
  tags = {}
}

data "alicloud_epg_egress_proxy_configurations" "default" {
  ids = [alicloud_epg_egress_proxy_configuration.default.id]
}
`, name, description)
}

func testAccEpgEgressProxyConfigurationImportedPhaseUpdate(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "tf-testacc-epg-conf-imported"
  default_rule_phase_actions = {
    pre_dns       = null
    pre_request   = "Deny"
    post_response = null
  }
  tags = {}
}
`, name)
}

func testAccEpgEgressProxyConfigurationForget() string {
	return `
provider "alicloud" {
  region = "cn-hangzhou"
}

removed {
  from = alicloud_epg_egress_proxy_configuration.default
  lifecycle {
    destroy = false
  }
}
`
}

func testAccEpgEgressProxyConfigurationInvalidPhase(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  default_rule_phase_actions = {
    pre_dns       = "Allow"
    pre_request   = "Allow"
    post_response = "Invalid"
  }
}
`, name)
}

func testAccEpgEgressProxyConfigurationEmptyResourceGroup(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "invalid-resource-group-mixed-update"
  resource_group_id               = ""
  tags = {
    Created = "TF"
  }
}
`, name)
}

func testAccEpgEgressProxyConfigurationInvalidRuleGroups(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  egress_proxy_rule_groups = [
    {
      egress_proxy_rule_group_id = "eprg-testacc-invalid"
      priority                   = 0
    },
    {
      egress_proxy_rule_group_id = "eprg-testacc-invalid"
      priority                   = 2000
    },
  ]
}
`, name)
}

func testAccEpgEgressProxyConfigurationOmitBlock(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
}
`, name)
}

func testAccEpgEgressProxyConfigurationInvalidPriority(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  egress_proxy_rule_groups = [
    {
      egress_proxy_rule_group_id = "eprg-testacc-a"
      priority                   = 100
    },
    {
      egress_proxy_rule_group_id = "eprg-testacc-b"
      priority                   = 100
    },
  ]
}
`, name)
}

func testAccEpgEgressProxyConfigurationInvalidGroupCount(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  egress_proxy_rule_groups = [
%s  ]
}
`, name, testAccEpgInvalidRuleGroupEntries(11))
}

func testAccEpgInvalidRuleGroupEntries(count int) string {
	entries := ""
	for i := 0; i < count; i++ {
		entries += fmt.Sprintf("    {\n      egress_proxy_rule_group_id = \"eprg-testacc-%02d\"\n      priority                   = %d\n    },\n", i, 100+i)
	}
	return entries
}

func TestAccAliCloudEpgEgressProxyConfiguration_complete0(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	acctest.PreCheck(t)
	// Rule groups are provisioned in the same region the test configurations
	// pin on the provider block.
	c, err := epgTestClient("cn-hangzhou")
	if err != nil {
		t.Fatalf("building EPG test client: %s", err)
	}
	suffix := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-epg-conf-%d", suffix)
	ruleGroup1 := createEgressProxyRuleGroupForTest(t, c, fmt.Sprintf("tf-testacc-epg-rg1-%d", tfacctest.RandIntRange(10000, 99999)))
	ruleGroup2 := createEgressProxyRuleGroupForTest(t, c, fmt.Sprintf("tf-testacc-epg-rg2-%d", tfacctest.RandIntRange(10000, 99999)))
	var createdId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyConfigurationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyConfigurationWithRuleGroups(name, suffix, ruleGroup1, 100, ruleGroup2, 200, "one"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(egressProxyConfigurationResourceId, "tags.Created", "TF"),
					resource.TestCheckResourceAttr(egressProxyConfigurationResourceId, "tags.Env", "test"),
					resource.TestCheckResourceAttrPair(egressProxyConfigurationResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.one", "id"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state after create", egressProxyConfigurationResourceId)
						}
						createdId = rs.Primary.ID
						return nil
					},
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup1),
							"priority":                   knownvalue.Int64Exact(100),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup2),
							"priority":                   knownvalue.Int64Exact(200),
						}),
					})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// A dynamic priority is unknown during plan and resolved before attach.
				Config: testAccEpgEgressProxyConfigurationDynamicPriority(name, suffix, ruleGroup1, ruleGroup2),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup1),
							"priority":                   knownvalue.Int64Exact(150),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup2),
							"priority":                   knownvalue.Int64Exact(200),
						}),
					})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// Swap both retained groups' priorities without detaching either group.
				Config: testAccEpgEgressProxyConfigurationWithRuleGroups(name, suffix, ruleGroup1, 200, ruleGroup2, 150, "one"),
				Check:  testAccCheckEpgRemoteRuleGroups(map[string]int{ruleGroup1: 200, ruleGroup2: 150}),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup1),
							"priority":                   knownvalue.Int64Exact(200),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup2),
							"priority":                   knownvalue.Int64Exact(150),
						}),
					})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// Detach only the removed group and update the kept group's priority in place.
				Config: testAccEpgEgressProxyConfigurationRuleGroups(name, suffix, ruleGroup1, 50, "two"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(egressProxyConfigurationResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.two", "id"),
					resource.TestCheckResourceAttr(egressProxyConfigurationResourceId, "tags.Created", "TF"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state after rule group update", egressProxyConfigurationResourceId)
						}
						if rs.Primary.ID != createdId {
							return fmt.Errorf("rule group update replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup1),
							"priority":                   knownvalue.Int64Exact(50),
						}),
					})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// Removing the whole argument preserves the attached group.
				Config: testAccEpgEgressProxyConfigurationRuleGroupsOmitted(name, suffix, "tf-testacc-epg-conf"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEpgRemoteRuleGroups(map[string]int{ruleGroup1: 50}),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if rs.Primary.ID != createdId {
							return fmt.Errorf("omitting rule groups replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup1),
							"priority":                   knownvalue.Int64Exact(50),
						}),
					})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// Updating another attribute while the argument stays omitted also preserves the group.
				Config: testAccEpgEgressProxyConfigurationRuleGroupsOmitted(name, suffix, "tf-testacc-epg-conf-omit-preserved"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEpgRemoteRuleGroups(map[string]int{ruleGroup1: 50}),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if rs.Primary.ID != createdId {
							return fmt.Errorf("updating with omitted rule groups replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup1),
							"priority":                   knownvalue.Int64Exact(50),
						}),
					})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// A different explicit set replaces the preserved group instead of reattaching it.
				Config: testAccEpgEgressProxyConfigurationRuleGroups(name, suffix, ruleGroup2, 200, "two"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEpgRemoteRuleGroups(map[string]int{ruleGroup2: 200}),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[egressProxyConfigurationResourceId]
						if rs.Primary.ID != createdId {
							return fmt.Errorf("setting a different rule group replaced the configuration: id %q -> %q", createdId, rs.Primary.ID)
						}
						return nil
					},
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup2),
							"priority":                   knownvalue.Int64Exact(200),
						}),
					})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// An explicit empty set detaches every remaining rule group.
				Config: testAccEpgEgressProxyConfigurationRuleGroupsClear(name, suffix),
				Check:  resource.TestCheckResourceAttrPair(egressProxyConfigurationResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.two", "id"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				// Keep a group attached so the automatic final Destroy exercises deletion from the complete state.
				Config: testAccEpgEgressProxyConfigurationRuleGroups(name, suffix, ruleGroup1, 50, "two"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(egressProxyConfigurationResourceId, tfjsonpath.New("egress_proxy_rule_groups"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"egress_proxy_rule_group_id": knownvalue.StringExact(ruleGroup1),
							"priority":                   knownvalue.Int64Exact(50),
						}),
					})),
				},
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccEpgEgressProxyConfigurationRuleGroups(name, suffix, ruleGroup1, 50, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEpgRemoteResourceGroup("alicloud_resource_manager_resource_group.two", &createdId),
					testAccCheckEpgRemoteRuleGroups(map[string]int{ruleGroup1: 50}),
				),
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccEpgEgressProxyConfigurationRuleGroups(name, suffix, ruleGroup1, 50, "", "tf-testacc-epg-conf-rg-omitted"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEpgRemoteResourceGroup("alicloud_resource_manager_resource_group.two", &createdId),
					testAccCheckEpgRemoteRuleGroups(map[string]int{ruleGroup1: 50}),
					resource.TestCheckResourceAttr(egressProxyConfigurationResourceId, "description", "tf-testacc-epg-conf-rg-omitted"),
				),
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccEpgEgressProxyConfigurationRuleGroups(name, suffix, ruleGroup1, 50, "one", "tf-testacc-epg-conf-rg-omitted"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEpgRemoteResourceGroup("alicloud_resource_manager_resource_group.one", &createdId),
					testAccCheckEpgRemoteRuleGroups(map[string]int{ruleGroup1: 50}),
				),
			},
			{
				ResourceName:      egressProxyConfigurationResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
		},
	})
}

func testAccEpgEgressProxyConfigurationResourceGroups(suffix int) string {
	return fmt.Sprintf(`
resource "alicloud_resource_manager_resource_group" "one" {
  display_name        = "tf-testacc-epg-rg-one"
  resource_group_name = "tf-testacc-epg-rg-one-%d"
}

resource "alicloud_resource_manager_resource_group" "two" {
  display_name        = "tf-testacc-epg-rg-two"
  resource_group_name = "tf-testacc-epg-rg-two-%d"
}
`, suffix, suffix)
}

func testAccEpgEgressProxyConfigurationWithRuleGroups(name string, suffix int, ruleGroup1 string, priority1 int, ruleGroup2 string, priority2 int, resourceGroup string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

%s
resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "tf-testacc-epg-conf"
  resource_group_id               = alicloud_resource_manager_resource_group.%s.id
  default_rule_phase_actions = {
    pre_dns       = "Allow"
    pre_request   = "Deny"
    post_response = "Allow"
  }
  tags = {
    Created = "TF"
    Env     = "test"
  }
  egress_proxy_rule_groups = [
    {
      egress_proxy_rule_group_id = "%s"
      priority                   = %d
    },
    {
      egress_proxy_rule_group_id = "%s"
      priority                   = %d
    },
  ]
}
`, name, testAccEpgEgressProxyConfigurationResourceGroups(suffix), resourceGroup, ruleGroup1, priority1, ruleGroup2, priority2)
}

func testAccEpgEgressProxyConfigurationDynamicPriority(name string, suffix int, ruleGroup1 string, ruleGroup2 string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

%s
resource "terraform_data" "dynamic_priority" {
  input = 150
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "tf-testacc-epg-conf"
  resource_group_id               = alicloud_resource_manager_resource_group.one.id
  default_rule_phase_actions = {
    pre_dns       = "Allow"
    pre_request   = "Deny"
    post_response = "Allow"
  }
  tags = {
    Created = "TF"
    Env     = "test"
  }
  egress_proxy_rule_groups = [
    {
      egress_proxy_rule_group_id = "%s"
      priority                   = terraform_data.dynamic_priority.output
    },
    {
      egress_proxy_rule_group_id = "%s"
      priority                   = 200
    },
  ]
}
`, name, testAccEpgEgressProxyConfigurationResourceGroups(suffix), ruleGroup1, ruleGroup2)
}

func testAccEpgEgressProxyConfigurationRuleGroups(name string, suffix int, ruleGroup1 string, priority1 int, resourceGroup string, descriptions ...string) string {
	description := "tf-testacc-epg-conf"
	if len(descriptions) > 0 {
		description = descriptions[0]
	}
	resourceGroupAttribute := ""
	if resourceGroup != "" {
		resourceGroupAttribute = fmt.Sprintf("resource_group_id = alicloud_resource_manager_resource_group.%s.id", resourceGroup)
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

%s
resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = %q
  %s
  default_rule_phase_actions = {
    pre_dns       = "Allow"
    pre_request   = "Deny"
    post_response = "Allow"
  }
  tags = {
    Created = "TF"
    Env     = "test"
  }
  egress_proxy_rule_groups = [
    {
      egress_proxy_rule_group_id = "%s"
      priority                   = %d
    },
  ]
}
`, name, testAccEpgEgressProxyConfigurationResourceGroups(suffix), description, resourceGroupAttribute, ruleGroup1, priority1)
}

func testAccEpgEgressProxyConfigurationRuleGroupsOmitted(name string, suffix int, description string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

%s
resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "%s"
  resource_group_id               = alicloud_resource_manager_resource_group.two.id
  default_rule_phase_actions = {
    pre_dns       = "Allow"
    pre_request   = "Deny"
    post_response = "Allow"
  }
  tags = {
    Created = "TF"
    Env     = "test"
  }
}
`, name, testAccEpgEgressProxyConfigurationResourceGroups(suffix), description)
}

func testAccEpgEgressProxyConfigurationRuleGroupsClear(name string, suffix int) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

%s
resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  description                     = "tf-testacc-epg-conf"
  default_rule_phase_actions = {
    pre_dns       = "Allow"
    pre_request   = "Deny"
    post_response = "Allow"
  }
  tags = {
    Created = "TF"
    Env     = "test"
  }
  egress_proxy_rule_groups = []
}
`, name, testAccEpgEgressProxyConfigurationResourceGroups(suffix))
}

func testAccCheckEpgEgressProxyConfigurationDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_epg_egress_proxy_configuration" {
			continue
		}
		request := map[string]interface{}{"EgressProxyConfigurationId": rs.Primary.ID}
		_, err := client.RpcPost("EPG", "2026-07-15", "GetEgressProxyConfigurationAttribute", nil, request, false)
		if err == nil {
			return fmt.Errorf("the egress proxy configuration %s still exists", rs.Primary.ID)
		}
		if !strings.Contains(err.Error(), "ResourceNotFound") {
			return fmt.Errorf("checking the delete of the egress proxy configuration %s: %v", rs.Primary.ID, err)
		}
	}
	return nil
}

// epgUnitClient builds a real AliyunClient whose EPG endpoint is a local
// httptest server. The production request signing, transport and retry layers
// run unchanged; only the far end is fictional and no cloud account is used.
func epgUnitClient(t *testing.T, handler http.Handler) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("building unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("building unit client: %s", err)
	}
	endpoints.Store("epg", endpoint)
	return apiClient
}

// epgUnitResource configures the public resource entry with the unit client
// and returns the schema plus its Terraform object type.
func epgUnitResource(t *testing.T, apiClient *client.AliyunClient) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := epg.NewEgressProxyConfigurationResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objType
}

func epgUnitPhaseActionsValue(t *testing.T, objType tftypes.Object) tftypes.Value {
	t.Helper()
	return epgUnitPhaseActionsValueWith(t, objType,
		tftypes.NewValue(tftypes.String, "Allow"),
		tftypes.NewValue(tftypes.String, "Allow"),
		tftypes.NewValue(tftypes.String, "Allow"),
	)
}

func epgUnitPhaseActionsValueWith(t *testing.T, objType tftypes.Object, preDns, preRequest, postResponse tftypes.Value) tftypes.Value {
	t.Helper()
	phaseType, ok := objType.AttributeTypes["default_rule_phase_actions"].(tftypes.Object)
	if !ok {
		t.Fatalf("default_rule_phase_actions type is %T, want tftypes.Object", objType.AttributeTypes["default_rule_phase_actions"])
	}
	return tftypes.NewValue(phaseType, map[string]tftypes.Value{
		"pre_dns":       preDns,
		"pre_request":   preRequest,
		"post_response": postResponse,
	})
}

func epgUnitValueWithChanges(t *testing.T, objType tftypes.Object, base tftypes.Value, changes map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	var baseValues map[string]tftypes.Value
	if err := base.As(&baseValues); err != nil {
		t.Fatalf("reading object values: %s", err)
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for key, value := range baseValues {
		values[key] = value
	}
	for key, value := range changes {
		values[key] = value
	}
	return tftypes.NewValue(objType, values)
}

func epgUnitResourceValue(t *testing.T, objType tftypes.Object, description string) tftypes.Value {
	t.Helper()
	return epgUnitResourceValueWithRuleGroups(t, objType, description, []tftypes.Value{})
}

func epgUnitResourceValueWithRuleGroups(t *testing.T, objType tftypes.Object, description string, groups []tftypes.Value) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	groupsType, ok := objType.AttributeTypes["egress_proxy_rule_groups"].(tftypes.Set)
	if !ok {
		t.Fatalf("egress_proxy_rule_groups type is %T, want tftypes.Set", objType.AttributeTypes["egress_proxy_rule_groups"])
	}
	values["id"] = tftypes.NewValue(tftypes.String, "epc-unit-1")
	values["egress_proxy_configuration_id"] = tftypes.NewValue(tftypes.String, "epc-unit-1")
	values["egress_proxy_configuration_name"] = tftypes.NewValue(tftypes.String, "tf-testacc-epg-unit")
	values["description"] = tftypes.NewValue(tftypes.String, description)
	values["default_rule_phase_actions"] = epgUnitPhaseActionsValue(t, objType)
	values["egress_proxy_rule_groups"] = tftypes.NewValue(groupsType, groups)
	values["resource_group_id"] = tftypes.NewValue(tftypes.String, "rg-unit")
	values["tags"] = tftypes.NewValue(objType.AttributeTypes["tags"], nil)
	values["status"] = tftypes.NewValue(tftypes.String, "Available")
	values["create_time"] = tftypes.NewValue(tftypes.String, "2026-12-22T12:00:00Z")
	values["region_id"] = tftypes.NewValue(tftypes.String, "cn-hangzhou")
	values["timeouts"] = tftypes.NewValue(objType.AttributeTypes["timeouts"], nil)
	return tftypes.NewValue(objType, values)
}

func epgUnitRuleGroupValue(t *testing.T, objType tftypes.Object, id string, priority tftypes.Value) tftypes.Value {
	t.Helper()
	groupsType, ok := objType.AttributeTypes["egress_proxy_rule_groups"].(tftypes.Set)
	if !ok {
		t.Fatalf("egress_proxy_rule_groups type is %T, want tftypes.Set", objType.AttributeTypes["egress_proxy_rule_groups"])
	}
	groupType, ok := groupsType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("egress_proxy_rule_groups element type is %T, want tftypes.Object", groupsType.ElementType)
	}
	return tftypes.NewValue(groupType, map[string]tftypes.Value{
		"egress_proxy_rule_group_id": tftypes.NewValue(tftypes.String, id),
		"priority":                   priority,
	})
}

func TestUnitEpgEgressProxyConfigurationStatusPlanConsistency(t *testing.T) {
	r, resourceSchema, objType := epgUnitResource(t, nil)
	modifier, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	changedTimeouts := tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, nil),
		"update": tftypes.NewValue(tftypes.String, "20m"),
		"delete": tftypes.NewValue(tftypes.String, nil),
	})
	tests := []struct {
		name        string
		changes     map[string]tftypes.Value
		wantUnknown bool
	}{
		{name: "no change preserves refreshed Configuring"},
		{name: "timeouts only change leaves status unknown", changes: map[string]tftypes.Value{"timeouts": changedTimeouts}, wantUnknown: true},
		{name: "description change leaves status unknown", changes: map[string]tftypes.Value{"description": tftypes.NewValue(tftypes.String, "changed")}, wantUnknown: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withChanges := func(base tftypes.Value, changes map[string]tftypes.Value) tftypes.Value {
				var baseValues map[string]tftypes.Value
				if err := base.As(&baseValues); err != nil {
					t.Fatalf("reading object values: %s", err)
				}
				values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
				for key, value := range baseValues {
					values[key] = value
				}
				for key, value := range changes {
					values[key] = value
				}
				return tftypes.NewValue(objType, values)
			}
			state := withChanges(epgUnitResourceValue(t, objType, "before"), map[string]tftypes.Value{
				"status": tftypes.NewValue(tftypes.String, "Configuring"),
			})
			planChanges := map[string]tftypes.Value{"status": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}
			for key, value := range tt.changes {
				planChanges[key] = value
			}
			plan := withChanges(state, planChanges)
			config := withChanges(plan, map[string]tftypes.Value{"status": tftypes.NewValue(tftypes.String, nil)})
			resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}}
			modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
				State:  tfsdk.State{Schema: resourceSchema, Raw: state},
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("ModifyPlan returned diagnostics: %v", resp.Diagnostics)
			}
			var plannedAttributes map[string]tftypes.Value
			if err := resp.Plan.Raw.As(&plannedAttributes); err != nil {
				t.Fatalf("reading planned attributes: %s", err)
			}
			status := plannedAttributes["status"]
			if !status.IsKnown() != tt.wantUnknown {
				t.Fatalf("status unknown = %t, want %t; value=%s", !status.IsKnown(), tt.wantUnknown, status.String())
			}
			if !tt.wantUnknown {
				var got string
				if err := status.As(&got); err != nil {
					t.Fatalf("reading planned status: %s", err)
				}
				if got != "Configuring" {
					t.Fatalf("status = %q, want Configuring", got)
				}
			}
		})
	}
}

func TestUnitEpgEgressProxyConfigurationValidateConfigPriority(t *testing.T) {
	known := func(value int64) tftypes.Value { return tftypes.NewValue(tftypes.Number, value) }
	unknown := tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	null := tftypes.NewValue(tftypes.Number, nil)
	tests := []struct {
		name       string
		priorities []tftypes.Value
		want       string
	}{
		{name: "unknown is deferred", priorities: []tftypes.Value{unknown}},
		{name: "known boundaries", priorities: []tftypes.Value{known(1), known(1000)}},
		{name: "unknown does not reserve a priority", priorities: []tftypes.Value{unknown, known(100)}},
		{name: "null is rejected", priorities: []tftypes.Value{null}, want: "priority must be a known integer between 1 and 1000"},
		{name: "zero is rejected", priorities: []tftypes.Value{known(0)}, want: "priority must be between 1 and 1000"},
		{name: "above maximum is rejected", priorities: []tftypes.Value{known(1001)}, want: "priority must be between 1 and 1000"},
		{name: "duplicate is rejected", priorities: []tftypes.Value{known(100), known(100)}, want: "priority 100 is already used"},
	}

	r, resourceSchema, objType := epgUnitResource(t, nil)
	validator, ok := r.(fwresource.ResourceWithValidateConfig)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithValidateConfig", r)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			groups := make([]tftypes.Value, 0, len(tt.priorities))
			for i, priority := range tt.priorities {
				groups = append(groups, epgUnitRuleGroupValue(t, objType, fmt.Sprintf("eprg-unit-%d", i), priority))
			}
			configValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", groups)
			resp := &fwresource.ValidateConfigResponse{}
			validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}}, resp)
			if tt.want == "" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("ValidateConfig returned unexpected diagnostics: %v", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatalf("ValidateConfig must reject the priority values, diagnostics: %v", resp.Diagnostics)
			}
			if diagnostics := fmt.Sprintf("%v", resp.Diagnostics); !strings.Contains(diagnostics, tt.want) {
				t.Fatalf("diagnostics %q do not contain %q", diagnostics, tt.want)
			}
		})
	}
}

func TestUnitEpgEgressProxyConfigurationCreateValidatesPriorityBeforeWrite(t *testing.T) {
	known := func(value int64) tftypes.Value { return tftypes.NewValue(tftypes.Number, value) }
	tests := []struct {
		name       string
		priorities []tftypes.Value
		want       string
	}{
		{name: "unknown", priorities: []tftypes.Value{tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)}, want: "priority must be a known integer between 1 and 1000"},
		{name: "null", priorities: []tftypes.Value{tftypes.NewValue(tftypes.Number, nil)}, want: "priority must be a known integer between 1 and 1000"},
		{name: "zero", priorities: []tftypes.Value{known(0)}, want: "priority must be a known integer between 1 and 1000"},
		{name: "above maximum", priorities: []tftypes.Value{known(1001)}, want: "priority must be a known integer between 1 and 1000"},
		{name: "duplicate", priorities: []tftypes.Value{known(100), known(100)}, want: "contains duplicate priority 100"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls int32
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				w.WriteHeader(http.StatusInternalServerError)
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			groups := make([]tftypes.Value, 0, len(tt.priorities))
			for i, priority := range tt.priorities {
				groups = append(groups, epgUnitRuleGroupValue(t, objType, fmt.Sprintf("eprg-unit-%d", i), priority))
			}
			planValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", groups)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Create must reject an invalid resolved priority")
			}
			if diagnostics := fmt.Sprintf("%v", resp.Diagnostics); !strings.Contains(diagnostics, tt.want) {
				t.Fatalf("diagnostics %q do not contain %q", diagnostics, tt.want)
			}
			if got := atomic.LoadInt32(&calls); got != 0 {
				t.Fatalf("cloud write calls = %d, want 0", got)
			}
		})
	}
}

func epgUnitAction(r *http.Request) string {
	_ = r.ParseForm()
	return r.Form.Get("Action")
}

func epgUnitFormClone(form map[string][]string) map[string][]string {
	clone := make(map[string][]string, len(form))
	for key, values := range form {
		clone[key] = append([]string(nil), values...)
	}
	return clone
}

type epgUnitGroup struct {
	id       string
	priority int64
}

func epgUnitConfigurationJSON(description string, phases map[string]string, groups []epgUnitGroup) string {
	return epgUnitConfigurationJSONWithResourceGroup(description, phases, groups, "rg-unit")
}

func epgUnitConfigurationJSONWithResourceGroup(description string, phases map[string]string, groups []epgUnitGroup, resourceGroupId string) string {
	ruleGroups := make([]map[string]interface{}, 0, len(groups))
	for _, group := range groups {
		ruleGroups = append(ruleGroups, map[string]interface{}{
			"EgressProxyRuleGroupId": group.id,
			"Priority":               group.priority,
		})
	}
	body := map[string]interface{}{
		"RequestId":                    "mock-request-id",
		"EgressProxyConfigurationId":   "epc-unit-1",
		"EgressProxyConfigurationName": "tf-testacc-epg-unit",
		"Description":                  description,
		"ResourceGroupId":              resourceGroupId,
		"Status":                       "Available",
		"CreateTime":                   "2026-12-22T12:00:00Z",
		"DefaultRulePhaseActions":      phases,
		"RuleGroups":                   ruleGroups,
		"Tags":                         []interface{}{},
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func epgUnitGroupsValue(t *testing.T, objType tftypes.Object, groups []epgUnitGroup) []tftypes.Value {
	t.Helper()
	values := make([]tftypes.Value, 0, len(groups))
	for _, group := range groups {
		values = append(values, epgUnitRuleGroupValue(t, objType, group.id, tftypes.NewValue(tftypes.Number, group.priority)))
	}
	return values
}

func epgUnitStateGroups(t *testing.T, state tfsdk.State) map[string]int64 {
	t.Helper()
	var set types.Set
	diags := state.GetAttribute(context.Background(), path.Root("egress_proxy_rule_groups"), &set)
	if diags.HasError() {
		t.Fatalf("reading state rule groups: %v", diags)
	}
	result := make(map[string]int64, len(set.Elements()))
	for _, element := range set.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			t.Fatalf("rule group state element is %T", element)
		}
		attributes := object.Attributes()
		id := attributes["egress_proxy_rule_group_id"].(types.String).ValueString()
		priority := attributes["priority"].(types.Int64).ValueInt64()
		result[id] = priority
	}
	return result
}

func epgUnitUpdate(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, stateValue, planValue tftypes.Value) *fwresource.UpdateResponse {
	t.Helper()
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	return resp
}

func TestUnitAliCloudEpgEgressProxyConfigurationRuleGroupFixtureWaitFailureCleanup(t *testing.T) {
	const fixtureID = "eprg-unit-wait-failure"
	var mutex sync.Mutex
	var actions []string
	deleted := false
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		action := epgUnitAction(r)
		mutex.Lock()
		defer mutex.Unlock()
		actions = append(actions, action)
		switch action {
		case "CreateEgressProxyRuleGroup":
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyRuleGroupId":"eprg-unit-wait-failure"}`))
		case "GetEgressProxyRuleGroupAttribute":
			if deleted {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"ResourceNotFound.EgressProxyRuleGroup","Message":"not found"}`))
				return
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","EgressProxyRuleGroupId":"eprg-unit-wait-failure","Status":"Provisioning"}`))
		case "DeleteEgressProxyRuleGroup":
			deleted = true
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		default:
			t.Errorf("unexpected fixture action %q", action)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))

	t.Run("wait timeout", func(t *testing.T) {
		id, err := createEgressProxyRuleGroupForTestWithWait(t, apiClient, "unit-wait-failure", 0, time.Millisecond)
		if err == nil {
			t.Fatal("the fixture must report the injected wait timeout")
		}
		if id != fixtureID {
			t.Fatalf("fixture ID = %q, want %q", id, fixtureID)
		}
	})

	mutex.Lock()
	defer mutex.Unlock()
	if !deleted {
		t.Fatal("fixture cleanup did not delete the rule group after wait failure")
	}
	want := []string{"CreateEgressProxyRuleGroup", "GetEgressProxyRuleGroupAttribute", "DeleteEgressProxyRuleGroup", "GetEgressProxyRuleGroupAttribute"}
	if !reflect.DeepEqual(actions, want) {
		t.Fatalf("fixture actions = %v, want %v", actions, want)
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationUpdateRuleGroupsInPlace(t *testing.T) {
	tests := []struct {
		name      string
		current   []epgUnitGroup
		planned   []epgUnitGroup
		readback  []epgUnitGroup
		wantError string
	}{
		{
			name:    "single group priority changes from 100 to 150",
			current: []epgUnitGroup{{id: "eprg-a", priority: 100}},
			planned: []epgUnitGroup{{id: "eprg-a", priority: 150}},
		},
		{
			name: "A and B swap priorities in one update",
			current: []epgUnitGroup{
				{id: "eprg-a", priority: 100},
				{id: "eprg-b", priority: 200},
			},
			planned: []epgUnitGroup{
				{id: "eprg-a", priority: 200},
				{id: "eprg-b", priority: 100},
			},
		},
		{
			name:      "mismatched final priority is rejected and read back",
			current:   []epgUnitGroup{{id: "eprg-a", priority: 100}},
			planned:   []epgUnitGroup{{id: "eprg-a", priority: 150}},
			readback:  []epgUnitGroup{{id: "eprg-a", priority: 99}},
			wantError: "does not match the plan",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updateCalls, getCalls, attachDetachCalls int32
			var updateForm map[string][]string
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch epgUnitAction(r) {
				case "GetEgressProxyConfigurationAttribute":
					atomic.AddInt32(&getCalls, 1)
					groups := tt.current
					if atomic.LoadInt32(&updateCalls) > 0 {
						groups = tt.planned
						if tt.readback != nil {
							groups = tt.readback
						}
					}
					_, _ = w.Write([]byte(epgUnitConfigurationJSON("tf-testacc-epg-unit", map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}, groups)))
				case "UpdateEgressProxyConfigurationAttribute":
					atomic.AddInt32(&updateCalls, 1)
					updateForm = epgUnitFormClone(r.Form)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				case "AttachEgressProxyRuleGroupsToConfiguration", "DetachEgressProxyRuleGroupsFromConfiguration":
					atomic.AddInt32(&attachDetachCalls, 1)
					t.Errorf("priority-only update called %s", epgUnitAction(r))
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"Conflict.Priority","Message":"unexpected attach or detach"}`))
				default:
					t.Errorf("unexpected action %q", epgUnitAction(r))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			stateValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, tt.current))
			planValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, tt.planned))
			resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
			if tt.wantError == "" && resp.Diagnostics.HasError() {
				t.Fatalf("priority-only update failed: %v", resp.Diagnostics)
			}
			if tt.wantError != "" && (!resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), tt.wantError)) {
				t.Fatalf("update diagnostics %v do not contain %q", resp.Diagnostics, tt.wantError)
			}
			if got := atomic.LoadInt32(&updateCalls); got != 1 {
				t.Fatalf("UpdateEgressProxyConfigurationAttribute calls = %d, want 1", got)
			}
			if got := atomic.LoadInt32(&attachDetachCalls); got != 0 {
				t.Fatalf("Attach/Detach calls = %d, want 0", got)
			}
			if got := atomic.LoadInt32(&getCalls); got < 2 {
				t.Fatalf("Get calls = %d, want pre-update and post-update reads", got)
			}
			planned := append([]epgUnitGroup(nil), tt.planned...)
			sort.Slice(planned, func(i, j int) bool { return planned[i].id < planned[j].id })
			for i, group := range planned {
				prefix := fmt.Sprintf("EgressProxyRuleGroups.%d.", i+1)
				if got := updateForm[prefix+"EgressProxyRuleGroupId"]; !reflect.DeepEqual(got, []string{group.id}) {
					t.Fatalf("update group %d ID = %v, want %s", i, got, group.id)
				}
				if got := updateForm[prefix+"Priority"]; !reflect.DeepEqual(got, []string{fmt.Sprintf("%d", group.priority)}) {
					t.Fatalf("update group %d priority = %v, want %d", i, got, group.priority)
				}
			}
			wantState := tt.planned
			if tt.readback != nil {
				wantState = tt.readback
			}
			if got := epgUnitStateGroups(t, resp.State); !reflect.DeepEqual(got, groupPriorities(wantState)) {
				t.Fatalf("state rule groups = %v, want %v", got, groupPriorities(wantState))
			}
		})
	}
}

func groupPriorities(groups []epgUnitGroup) map[string]int64 {
	result := make(map[string]int64, len(groups))
	for _, group := range groups {
		result[group.id] = group.priority
	}
	return result
}

func TestUnitAliCloudEpgEgressProxyConfigurationMixedRuleGroupUpdateUsesActualDiff(t *testing.T) {
	current := []epgUnitGroup{{id: "eprg-a", priority: 100}, {id: "eprg-b", priority: 200}}
	planned := []epgUnitGroup{{id: "eprg-a", priority: 200}, {id: "eprg-c", priority: 300}}
	remote := append([]epgUnitGroup(nil), current...)
	var updateForm map[string][]string
	var writeActions []string
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch epgUnitAction(r) {
		case "GetEgressProxyConfigurationAttribute":
			_, _ = w.Write([]byte(epgUnitConfigurationJSON("tf-testacc-epg-unit", map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}, remote)))
		case "UpdateEgressProxyConfigurationAttribute":
			writeActions = append(writeActions, "Update")
			updateForm = epgUnitFormClone(r.Form)
			if r.Form.Get("EgressProxyRuleGroups.1.EgressProxyRuleGroupId") == "eprg-a" && r.Form.Get("EgressProxyRuleGroups.1.Priority") == "200" {
				for _, group := range remote {
					if group.id == "eprg-b" && group.priority == 200 {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"Conflict.Priority","Message":"outgoing group still owns priority 200"}`))
						return
					}
				}
			}
			for i := range remote {
				if remote[i].id == "eprg-a" {
					remote[i].priority = 200
				}
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "DetachEgressProxyRuleGroupsFromConfiguration":
			writeActions = append(writeActions, "Detach")
			if got := r.Form.Get("EgressProxyRuleGroupIds.1"); got != "eprg-b" {
				t.Errorf("detached ID = %q, want eprg-b", got)
			}
			remote = []epgUnitGroup{{id: "eprg-a", priority: 100}}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "AttachEgressProxyRuleGroupsToConfiguration":
			writeActions = append(writeActions, "Attach")
			if got := r.Form.Get("EgressProxyRuleGroups.1.EgressProxyRuleGroupId"); got != "eprg-c" {
				t.Errorf("attached ID = %q, want eprg-c", got)
			}
			remote = append([]epgUnitGroup(nil), planned...)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		default:
			t.Errorf("unexpected action %q", epgUnitAction(r))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	stateValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, current))
	planValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, planned))
	resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
	if resp.Diagnostics.HasError() {
		t.Fatalf("mixed update failed: %v", resp.Diagnostics)
	}
	if !reflect.DeepEqual(writeActions, []string{"Detach", "Update", "Attach"}) {
		t.Fatalf("write actions = %v, want actual Detach before one in-place Update and Attach", writeActions)
	}
	if got := updateForm["EgressProxyRuleGroups.1.EgressProxyRuleGroupId"]; !reflect.DeepEqual(got, []string{"eprg-a"}) {
		t.Fatalf("incremental Update ID = %v, want only retained eprg-a", got)
	}
	if got := updateForm["EgressProxyRuleGroups.1.Priority"]; !reflect.DeepEqual(got, []string{"200"}) {
		t.Fatalf("incremental Update priority = %v, want 200", got)
	}
	if _, present := updateForm["EgressProxyRuleGroups.2.EgressProxyRuleGroupId"]; present {
		t.Fatalf("incremental Update must not contain removed or unbound groups: %v", updateForm)
	}
	if got := epgUnitStateGroups(t, resp.State); !reflect.DeepEqual(got, groupPriorities(planned)) {
		t.Fatalf("state groups = %v, want %v", got, groupPriorities(planned))
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationWaitTimeoutReadsBack(t *testing.T) {
	current := []epgUnitGroup{{id: "eprg-a", priority: 100}}
	planned := []epgUnitGroup{{id: "eprg-a", priority: 150}}
	recovered := []epgUnitGroup{{id: "eprg-a", priority: 99}}
	var getCalls, updateCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch epgUnitAction(r) {
		case "GetEgressProxyConfigurationAttribute":
			call := atomic.AddInt32(&getCalls, 1)
			groups := current
			status := "Available"
			if atomic.LoadInt32(&updateCalls) > 0 {
				groups = recovered
				if call == 2 {
					status = "Provisioning"
				}
			}
			body := epgUnitConfigurationJSON("tf-testacc-epg-unit", map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}, groups)
			if status != "Available" {
				var decoded map[string]interface{}
				if err := json.Unmarshal([]byte(body), &decoded); err != nil {
					t.Errorf("decoding fixture: %v", err)
				}
				decoded["Status"] = status
				encoded, _ := json.Marshal(decoded)
				body = string(encoded)
			}
			_, _ = w.Write([]byte(body))
		case "UpdateEgressProxyConfigurationAttribute":
			atomic.AddInt32(&updateCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		default:
			t.Errorf("unexpected action %q", epgUnitAction(r))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	stateValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, current))
	planValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, planned))
	timeoutsType := objType.AttributeTypes["timeouts"].(tftypes.Object)
	shortTimeout := tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, nil),
		"update": tftypes.NewValue(tftypes.String, "4s"),
		"delete": tftypes.NewValue(tftypes.String, nil),
	})
	stateValue = epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{"timeouts": shortTimeout})
	planValue = epgUnitValueWithChanges(t, objType, planValue, map[string]tftypes.Value{"timeouts": shortTimeout})
	resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
	if diagnostics := fmt.Sprintf("%v", resp.Diagnostics); !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "waiting for status Available") {
		t.Fatalf("the injected wait timeout must be returned: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&updateCalls); got != 1 {
		t.Fatalf("Update calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&getCalls); got < 3 {
		t.Fatalf("Get calls = %d, want initial, wait and post-timeout recovery reads", got)
	}
	if got := epgUnitStateGroups(t, resp.State); !reflect.DeepEqual(got, groupPriorities(recovered)) {
		t.Fatalf("state after recovery read-back = %v, want actual remote %v rather than plan %v", got, groupPriorities(recovered), groupPriorities(planned))
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationUpdatePriorityConflictPreservesBinding(t *testing.T) {
	current := []epgUnitGroup{{id: "eprg-a", priority: 100}}
	var updateCalls, attachDetachCalls, getCalls int32
	var mutex sync.Mutex
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mutex.Lock()
		defer mutex.Unlock()
		switch epgUnitAction(r) {
		case "GetEgressProxyConfigurationAttribute":
			getCalls++
			_, _ = w.Write([]byte(epgUnitConfigurationJSON("tf-testacc-epg-unit", map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}, current)))
		case "UpdateEgressProxyConfigurationAttribute":
			updateCalls++
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"Conflict.Priority","Message":"priority conflicts with an unchanged group"}`))
		case "DetachEgressProxyRuleGroupsFromConfiguration":
			attachDetachCalls++
			current = nil
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "AttachEgressProxyRuleGroupsToConfiguration":
			attachDetachCalls++
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"Conflict.Priority","Message":"priority conflicts with an unchanged group"}`))
		default:
			t.Errorf("unexpected action %q", epgUnitAction(r))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	stateValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, []epgUnitGroup{{id: "eprg-a", priority: 100}}))
	planValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, []epgUnitGroup{{id: "eprg-a", priority: 150}}))
	resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "Conflict.Priority") {
		t.Fatalf("update must preserve the injected Conflict.Priority error: %v", resp.Diagnostics)
	}
	if updateCalls != 1 {
		t.Fatalf("UpdateEgressProxyConfigurationAttribute calls = %d, want 1", updateCalls)
	}
	if attachDetachCalls != 0 {
		t.Fatalf("Attach/Detach calls = %d, want 0", attachDetachCalls)
	}
	if getCalls < 2 {
		t.Fatalf("Get calls = %d, want the initial read and failure read-back", getCalls)
	}
	if got := epgUnitStateGroups(t, resp.State); !reflect.DeepEqual(got, map[string]int64{"eprg-a": 100}) {
		t.Fatalf("read-back state after rejection = %v, want original binding", got)
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationUpdatePhaseActionsPreservesRemoteValues(t *testing.T) {
	null := tftypes.NewValue(tftypes.String, nil)
	allow := tftypes.NewValue(tftypes.String, "Allow")
	deny := tftypes.NewValue(tftypes.String, "Deny")
	tests := []struct {
		name           string
		statePhases    [3]tftypes.Value
		planPhases     [3]tftypes.Value
		remotePhases   map[string]string
		wantRequest    map[string]string
		rejectPostDeny bool
	}{
		{
			name:         "changing pre_request preserves remote PreDns and PostResponse Deny",
			statePhases:  [3]tftypes.Value{null, allow, null},
			planPhases:   [3]tftypes.Value{null, deny, null},
			remotePhases: map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Deny"},
			wantRequest:  map[string]string{"PreDns": "Deny", "PreRequest": "Deny", "PostResponse": "Deny"},
		},
		{
			name:         "explicit post_response Deny is passed through",
			statePhases:  [3]tftypes.Value{null, allow, allow},
			planPhases:   [3]tftypes.Value{null, allow, deny},
			remotePhases: map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Allow"},
			wantRequest:  map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Deny"},
		},
		{
			name:           "service rejection of post_response Deny is not replaced by Allow",
			statePhases:    [3]tftypes.Value{null, allow, allow},
			planPhases:     [3]tftypes.Value{null, allow, deny},
			remotePhases:   map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Allow"},
			wantRequest:    map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Deny"},
			rejectPostDeny: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updateCalls, getCalls int32
			var updateForm map[string][]string
			remotePhases := make(map[string]string, len(tt.remotePhases))
			for key, value := range tt.remotePhases {
				remotePhases[key] = value
			}
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch epgUnitAction(r) {
				case "GetEgressProxyConfigurationAttribute":
					atomic.AddInt32(&getCalls, 1)
					_, _ = w.Write([]byte(epgUnitConfigurationJSON("tf-testacc-epg-unit", remotePhases, nil)))
				case "UpdateEgressProxyConfigurationAttribute":
					atomic.AddInt32(&updateCalls, 1)
					updateForm = epgUnitFormClone(r.Form)
					if tt.rejectPostDeny {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IllegalParam.PostResponse","Message":"PostResponse only supports Allow on this service version"}`))
						return
					}
					remotePhases = map[string]string{
						"PreDns":       r.Form.Get("DefaultRulePhaseActions.PreDns"),
						"PreRequest":   r.Form.Get("DefaultRulePhaseActions.PreRequest"),
						"PostResponse": r.Form.Get("DefaultRulePhaseActions.PostResponse"),
					}
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				default:
					t.Errorf("unexpected action %q", epgUnitAction(r))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			stateValue := epgUnitValueWithChanges(t, objType, epgUnitResourceValue(t, objType, "tf-testacc-epg-unit"), map[string]tftypes.Value{
				"default_rule_phase_actions": epgUnitPhaseActionsValueWith(t, objType, tt.statePhases[0], tt.statePhases[1], tt.statePhases[2]),
			})
			planValue := epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{
				"default_rule_phase_actions": epgUnitPhaseActionsValueWith(t, objType, tt.planPhases[0], tt.planPhases[1], tt.planPhases[2]),
			})
			resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
			if tt.rejectPostDeny {
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "IllegalParam.PostResponse") {
					t.Fatalf("update must preserve IllegalParam.PostResponse: %v", resp.Diagnostics)
				}
			} else if resp.Diagnostics.HasError() {
				t.Fatalf("phase update failed: %v", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&updateCalls); got != 1 {
				t.Fatalf("UpdateEgressProxyConfigurationAttribute calls = %d, want 1; no fallback request is allowed", got)
			}
			for wire, want := range tt.wantRequest {
				if got := updateForm["DefaultRulePhaseActions."+wire]; !reflect.DeepEqual(got, []string{want}) {
					t.Fatalf("request %s = %v, want %q", wire, got, want)
				}
			}
			if got := atomic.LoadInt32(&getCalls); got < 2 {
				t.Fatalf("Get calls = %d, want latest-value read and final/failure read-back", got)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationUpdatePhaseActionsRequiresPreservedValues(t *testing.T) {
	null := tftypes.NewValue(tftypes.String, nil)
	allow := tftypes.NewValue(tftypes.String, "Allow")
	deny := tftypes.NewValue(tftypes.String, "Deny")
	var updateCalls, detachCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch epgUnitAction(r) {
		case "GetEgressProxyConfigurationAttribute":
			_, _ = w.Write([]byte(epgUnitConfigurationJSON("tf-testacc-epg-unit", map[string]string{"PreRequest": "Allow", "PostResponse": "Allow"}, []epgUnitGroup{{id: "eprg-a", priority: 100}})))
		case "UpdateEgressProxyConfigurationAttribute":
			atomic.AddInt32(&updateCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "DetachEgressProxyRuleGroupsFromConfiguration":
			atomic.AddInt32(&detachCalls, 1)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		default:
			t.Errorf("unexpected action %q", epgUnitAction(r))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	stateValue := epgUnitValueWithChanges(t, objType, epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, []epgUnitGroup{{id: "eprg-a", priority: 100}})), map[string]tftypes.Value{
		"default_rule_phase_actions": epgUnitPhaseActionsValueWith(t, objType, null, allow, null),
	})
	planValue := epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{
		"default_rule_phase_actions": epgUnitPhaseActionsValueWith(t, objType, null, deny, null),
		"egress_proxy_rule_groups":   tftypes.NewValue(objType.AttributeTypes["egress_proxy_rule_groups"], []tftypes.Value{}),
	})
	resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
	if diagnostics := fmt.Sprintf("%v", resp.Diagnostics); !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "PreDns") || !strings.Contains(diagnostics, "missing") {
		t.Fatalf("update must report the missing preserved PreDns value: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&updateCalls); got != 0 {
		t.Fatalf("Update calls = %d, want 0 when a preserved value is missing", got)
	}
	if got := atomic.LoadInt32(&detachCalls); got != 0 {
		t.Fatalf("Detach calls = %d, want 0; validation must finish before any mutation", got)
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationUpdateSkipsOmittedAndNullOnlyPhases(t *testing.T) {
	null := tftypes.NewValue(tftypes.String, nil)
	allow := tftypes.NewValue(tftypes.String, "Allow")
	deny := tftypes.NewValue(tftypes.String, "Deny")
	tests := []struct {
		name              string
		changeDescription bool
		wantUpdates       int32
	}{
		{name: "null-only phase difference does not send an empty update", wantUpdates: 0},
		{name: "whole object omitted during description update preserves phases", changeDescription: true, wantUpdates: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updateCalls int32
			var updateForm map[string][]string
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch epgUnitAction(r) {
				case "GetEgressProxyConfigurationAttribute":
					description := "tf-testacc-epg-unit"
					if tt.changeDescription {
						description = "tf-testacc-epg-unit-updated"
					}
					_, _ = w.Write([]byte(epgUnitConfigurationJSON(description, map[string]string{"PreDns": "Deny", "PreRequest": "Allow", "PostResponse": "Allow"}, nil)))
				case "UpdateEgressProxyConfigurationAttribute":
					atomic.AddInt32(&updateCalls, 1)
					updateForm = epgUnitFormClone(r.Form)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				default:
					t.Errorf("unexpected action %q", epgUnitAction(r))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			stateValue := epgUnitValueWithChanges(t, objType, epgUnitResourceValue(t, objType, "tf-testacc-epg-unit"), map[string]tftypes.Value{
				"default_rule_phase_actions": epgUnitPhaseActionsValueWith(t, objType, deny, allow, allow),
			})
			planPhases := epgUnitPhaseActionsValueWith(t, objType, null, allow, allow)
			if tt.changeDescription {
				planPhases = tftypes.NewValue(objType.AttributeTypes["default_rule_phase_actions"], nil)
			}
			planDescription := "tf-testacc-epg-unit"
			if tt.changeDescription {
				planDescription = "tf-testacc-epg-unit-updated"
			}
			planValue := epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{
				"default_rule_phase_actions": planPhases,
				"description":                tftypes.NewValue(tftypes.String, planDescription),
			})
			resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
			if resp.Diagnostics.HasError() {
				t.Fatalf("update failed: %v", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&updateCalls); got != tt.wantUpdates {
				t.Fatalf("Update calls = %d, want %d", got, tt.wantUpdates)
			}
			for key := range updateForm {
				if strings.HasPrefix(key, "DefaultRulePhaseActions.") {
					t.Fatalf("omitted or null-only phases must not be updated; got %s=%v", key, updateForm[key])
				}
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationValidateConfigPhaseActionsAndDescription(t *testing.T) {
	tests := []struct {
		name        string
		phase       string
		value       tftypes.Value
		description string
		want        string
	}{
		{name: "pre_dns Deny accepted", phase: "pre_dns", value: tftypes.NewValue(tftypes.String, "Deny"), description: "valid"},
		{name: "pre_request Deny accepted", phase: "pre_request", value: tftypes.NewValue(tftypes.String, "Deny"), description: "valid"},
		{name: "post_response Deny accepted", phase: "post_response", value: tftypes.NewValue(tftypes.String, "Deny"), description: "valid"},
		{name: "post_response Allow accepted", phase: "post_response", value: tftypes.NewValue(tftypes.String, "Allow"), description: "valid"},
		{name: "pre_dns invalid rejected", phase: "pre_dns", value: tftypes.NewValue(tftypes.String, "Invalid"), description: "valid", want: "must be `Allow` or `Deny`"},
		{name: "pre_request invalid rejected", phase: "pre_request", value: tftypes.NewValue(tftypes.String, "Invalid"), description: "valid", want: "must be `Allow` or `Deny`"},
		{name: "post_response invalid rejected", phase: "post_response", value: tftypes.NewValue(tftypes.String, "Invalid"), description: "valid", want: "must be `Allow` or `Deny`"},
		{name: "empty description allowed for clearing", description: ""},
		{name: "one character description rejected", description: "a", want: "2 to 256"},
		{name: "two character description accepted", description: "ab"},
		{name: "256 multibyte characters accepted", description: strings.Repeat("界", 256)},
		{name: "257 multibyte characters rejected", description: strings.Repeat("界", 257), want: "2 to 256"},
		{name: "Chinese letters digits and separators accepted", description: "中文/ab-1_2.3"},
		{name: "question mark rejected", description: "bad?", want: "description may contain only"},
		{name: "space rejected", description: "bad description", want: "description may contain only"},
		{name: "emoji rejected", description: "a😀", want: "description may contain only"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, resourceSchema, objType := epgUnitResource(t, nil)
			validator := r.(fwresource.ResourceWithValidateConfig)
			phases := map[string]tftypes.Value{
				"pre_dns":       tftypes.NewValue(tftypes.String, "Allow"),
				"pre_request":   tftypes.NewValue(tftypes.String, "Allow"),
				"post_response": tftypes.NewValue(tftypes.String, "Allow"),
			}
			if tt.phase != "" {
				phases[tt.phase] = tt.value
			}
			configValue := epgUnitValueWithChanges(t, objType, epgUnitResourceValue(t, objType, tt.description), map[string]tftypes.Value{
				"default_rule_phase_actions": epgUnitPhaseActionsValueWith(t, objType, phases["pre_dns"], phases["pre_request"], phases["post_response"]),
			})
			resp := &fwresource.ValidateConfigResponse{}
			validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}}, resp)
			if tt.want == "" && resp.Diagnostics.HasError() {
				t.Fatalf("ValidateConfig returned unexpected diagnostics: %v", resp.Diagnostics)
			}
			if tt.want != "" && (!resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), tt.want)) {
				t.Fatalf("ValidateConfig diagnostics %v do not contain %q", resp.Diagnostics, tt.want)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationValidateConfigNameAndTags(t *testing.T) {
	validName := tftypes.NewValue(tftypes.String, "tf-testacc-epg-unit")
	tests := []struct {
		name      string
		nameValue tftypes.Value
		tags      map[string]tftypes.Value
		want      string
	}{
		{name: "minimum ASCII name", nameValue: tftypes.NewValue(tftypes.String, "ab")},
		{name: "Chinese name and separators", nameValue: tftypes.NewValue(tftypes.String, "配置-A_1.2")},
		{name: "128 Chinese characters", nameValue: tftypes.NewValue(tftypes.String, strings.Repeat("界", 128))},
		{name: "unknown name is deferred", nameValue: tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		{name: "one character name", nameValue: tftypes.NewValue(tftypes.String, "a"), want: "2 to 128"},
		{name: "129 character name", nameValue: tftypes.NewValue(tftypes.String, strings.Repeat("界", 129)), want: "2 to 128"},
		{name: "digit initial", nameValue: tftypes.NewValue(tftypes.String, "1abc"), want: "must start with an ASCII letter or Chinese character"},
		{name: "underscore initial", nameValue: tftypes.NewValue(tftypes.String, "_abc"), want: "must start with an ASCII letter or Chinese character"},
		{name: "slash in name", nameValue: tftypes.NewValue(tftypes.String, "ab/c"), want: "must start with an ASCII letter or Chinese character"},
		{name: "emoji in name", nameValue: tftypes.NewValue(tftypes.String, "a😀"), want: "must start with an ASCII letter or Chinese character"},
		{name: "empty tags", nameValue: validName, tags: map[string]tftypes.Value{}},
		{name: "maximum multibyte tag lengths", nameValue: validName, tags: map[string]tftypes.Value{strings.Repeat("界", 128): tftypes.NewValue(tftypes.String, strings.Repeat("值", 256))}},
		{name: "empty tag value", nameValue: validName, tags: map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, "")}},
		{name: "unknown tag value is deferred", nameValue: validName, tags: map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}},
		{name: "empty tag key", nameValue: validName, tags: map[string]tftypes.Value{"": tftypes.NewValue(tftypes.String, "value")}, want: "Tag keys must not be empty"},
		{name: "129 character tag key", nameValue: validName, tags: map[string]tftypes.Value{strings.Repeat("界", 129): tftypes.NewValue(tftypes.String, "value")}, want: "Tag keys must contain at most 128"},
		{name: "257 character tag value", nameValue: validName, tags: map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, strings.Repeat("值", 257))}, want: "Tag values must contain at most 256"},
		{name: "aliyun tag key prefix", nameValue: validName, tags: map[string]tftypes.Value{"aliyun-created": tftypes.NewValue(tftypes.String, "value")}, want: "must not start with aliyun or acs:"},
		{name: "mixed case aliyun tag key prefix", nameValue: validName, tags: map[string]tftypes.Value{"Aliyun-created": tftypes.NewValue(tftypes.String, "value")}, want: "must not start with aliyun or acs:"},
		{name: "acs tag key prefix", nameValue: validName, tags: map[string]tftypes.Value{"acs:created": tftypes.NewValue(tftypes.String, "value")}, want: "must not start with aliyun or acs:"},
		{name: "URL in tag key", nameValue: validName, tags: map[string]tftypes.Value{"prefix-HTTPS://example.invalid": tftypes.NewValue(tftypes.String, "value")}, want: "Tag keys must not contain http:// or https://"},
		{name: "URL in tag value", nameValue: validName, tags: map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, "https://example.invalid")}, want: "Tag values must not contain http:// or https://"},
		{name: "mixed case URL in tag value", nameValue: validName, tags: map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, "HTTP://example.invalid")}, want: "Tag values must not contain http:// or https://"},
		{name: "null tag value", nameValue: validName, tags: map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, nil)}, want: "Tag values must not be null"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, resourceSchema, objType := epgUnitResource(t, nil)
			validator := r.(fwresource.ResourceWithValidateConfig)
			tagsValue := tftypes.NewValue(objType.AttributeTypes["tags"], nil)
			if tt.tags != nil {
				tagsValue = tftypes.NewValue(objType.AttributeTypes["tags"], tt.tags)
			}
			configValue := epgUnitValueWithChanges(t, objType, epgUnitResourceValue(t, objType, "valid"), map[string]tftypes.Value{
				"egress_proxy_configuration_name": tt.nameValue,
				"tags":                            tagsValue,
			})
			resp := &fwresource.ValidateConfigResponse{}
			validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}}, resp)
			if tt.want == "" && resp.Diagnostics.HasError() {
				t.Fatalf("ValidateConfig returned unexpected diagnostics: %v", resp.Diagnostics)
			}
			if tt.want != "" && (!resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), tt.want)) {
				t.Fatalf("ValidateConfig diagnostics %v do not contain %q", resp.Diagnostics, tt.want)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationValidateConfigResourceGroupId(t *testing.T) {
	tests := []struct {
		name  string
		value tftypes.Value
		want  string
	}{
		{name: "null is preserved", value: tftypes.NewValue(tftypes.String, nil)},
		{name: "unknown is deferred", value: tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		{name: "valid resource group", value: tftypes.NewValue(tftypes.String, "rg-valid")},
		{name: "explicit empty string", value: tftypes.NewValue(tftypes.String, ""), want: "resource_group_id must not be an empty string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, resourceSchema, objType := epgUnitResource(t, nil)
			validator := r.(fwresource.ResourceWithValidateConfig)
			configValue := epgUnitValueWithChanges(t, objType, epgUnitResourceValue(t, objType, "valid"), map[string]tftypes.Value{
				"resource_group_id": tt.value,
			})
			resp := &fwresource.ValidateConfigResponse{}
			validator.ValidateConfig(context.Background(), fwresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue}}, resp)
			if tt.want == "" && resp.Diagnostics.HasError() {
				t.Fatalf("ValidateConfig returned unexpected diagnostics: %v", resp.Diagnostics)
			}
			if tt.want != "" && (!resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), tt.want)) {
				t.Fatalf("ValidateConfig diagnostics %v do not contain %q", resp.Diagnostics, tt.want)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationInvalidMixedUpdatesPreventWrites(t *testing.T) {
	tests := []struct {
		name              string
		configurationName string
		description       string
		resourceGroupId   string
		tags              map[string]tftypes.Value
		want              string
	}{
		{
			name:              "invalid name with group removal and tag replacement",
			configurationName: "x",
			description:       "after",
			resourceGroupId:   "rg-next",
			tags:              map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, "TF")},
			want:              "2 to 128",
		},
		{
			name:              "invalid tag with group removal and name update",
			configurationName: "tf-testacc-epg-unit-renamed",
			description:       "after",
			resourceGroupId:   "rg-next",
			tags:              map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, "https://blocked.example.invalid")},
			want:              "Tag values must not contain http:// or https://",
		},
		{
			name:              "invalid description with group removal and name update",
			configurationName: "tf-testacc-epg-unit-renamed",
			description:       "bad?",
			resourceGroupId:   "rg-next",
			tags:              map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, "TF")},
			want:              "description may contain only",
		},
		{
			name:              "empty resource group with group removal and attribute updates",
			configurationName: "tf-testacc-epg-unit-renamed",
			description:       "after",
			resourceGroupId:   "",
			tags:              map[string]tftypes.Value{"Created": tftypes.NewValue(tftypes.String, "TF")},
			want:              "resource_group_id must not be an empty string",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests, writeRequests int32
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&requests, 1)
				w.Header().Set("Content-Type", "application/json")
				action := epgUnitAction(r)
				switch action {
				case "GetEgressProxyConfigurationAttribute":
					_, _ = w.Write([]byte(epgUnitConfigurationJSON("before", map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}, []epgUnitGroup{{id: "eprg-a", priority: 100}})))
				case "DetachEgressProxyRuleGroupsFromConfiguration", "UpdateEgressProxyConfigurationAttribute", "MoveResourceGroup", "AttachEgressProxyRuleGroupsToConfiguration", "TagResources", "UntagResources":
					atomic.AddInt32(&writeRequests, 1)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"unexpected write"}`))
				default:
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InvalidParameter","Message":"unexpected action"}`))
				}
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			stateValue := epgUnitResourceValueWithRuleGroups(t, objType, "before", epgUnitGroupsValue(t, objType, []epgUnitGroup{{id: "eprg-a", priority: 100}}))
			stateValue = epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{
				"tags": tftypes.NewValue(objType.AttributeTypes["tags"], map[string]tftypes.Value{"Old": tftypes.NewValue(tftypes.String, "value")}),
			})
			planValue := epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{
				"egress_proxy_configuration_name": tftypes.NewValue(tftypes.String, tt.configurationName),
				"description":                     tftypes.NewValue(tftypes.String, tt.description),
				"egress_proxy_rule_groups":        tftypes.NewValue(objType.AttributeTypes["egress_proxy_rule_groups"], []tftypes.Value{}),
				"resource_group_id":               tftypes.NewValue(tftypes.String, tt.resourceGroupId),
				"tags":                            tftypes.NewValue(objType.AttributeTypes["tags"], tt.tags),
			})
			resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), tt.want) {
				t.Fatalf("Update diagnostics %v do not contain %q", resp.Diagnostics, tt.want)
			}
			if got := atomic.LoadInt32(&writeRequests); got != 0 {
				t.Fatalf("Detach/Update/Move/Attach/Tag/Untag requests = %d, want zero", got)
			}
			if got := atomic.LoadInt32(&requests); got != 0 {
				t.Fatalf("cloud requests = %d, want zero before deterministic validation", got)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationEmptyResourceGroupIdPreventsWrites(t *testing.T) {
	for _, operation := range []string{"create", "update"} {
		operation := operation
		t.Run(operation, func(t *testing.T) {
			var requests int32
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&requests, 1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"UnexpectedRequest","Message":"unexpected cloud request"}`))
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			stateValue := epgUnitResourceValue(t, objType, "before")
			planValue := epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{
				"resource_group_id": tftypes.NewValue(tftypes.String, ""),
			})
			var hasErrors bool
			var diagnosticText string
			if operation == "create" {
				resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
				r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
				hasErrors = resp.Diagnostics.HasError()
				diagnosticText = fmt.Sprintf("%v", resp.Diagnostics)
			} else {
				resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
				hasErrors = resp.Diagnostics.HasError()
				diagnosticText = fmt.Sprintf("%v", resp.Diagnostics)
			}
			if !hasErrors || !strings.Contains(diagnosticText, "resource_group_id must not be an empty string") {
				t.Fatalf("%s diagnostics %s do not contain the resource_group_id validation error", operation, diagnosticText)
			}
			if got := atomic.LoadInt32(&requests); got != 0 {
				t.Fatalf("%s cloud requests = %d, want zero", operation, got)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationValidResourceGroupMigration(t *testing.T) {
	var moveCalls int32
	var moveForm map[string][]string
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch epgUnitAction(r) {
		case "MoveResourceGroup":
			atomic.AddInt32(&moveCalls, 1)
			moveForm = epgUnitFormClone(r.Form)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "GetEgressProxyConfigurationAttribute":
			_, _ = w.Write([]byte(epgUnitConfigurationJSONWithResourceGroup("before", map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}, nil, "rg-next")))
		default:
			t.Errorf("unexpected action %q", epgUnitAction(r))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	stateValue := epgUnitResourceValue(t, objType, "before")
	planValue := epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{
		"resource_group_id": tftypes.NewValue(tftypes.String, "rg-next"),
	})
	resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
	if resp.Diagnostics.HasError() {
		t.Fatalf("valid resource group migration failed: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&moveCalls); got != 1 {
		t.Fatalf("MoveResourceGroup calls = %d, want 1", got)
	}
	if got := moveForm["NewResourceGroupId"]; !reflect.DeepEqual(got, []string{"rg-next"}) {
		t.Fatalf("NewResourceGroupId = %v, want rg-next", got)
	}
	if got := moveForm["ResourceId"]; !reflect.DeepEqual(got, []string{"epc-unit-1"}) {
		t.Fatalf("ResourceId = %v, want epc-unit-1", got)
	}
	var resourceGroupId types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("resource_group_id"), &resourceGroupId); diags.HasError() {
		t.Fatalf("reading resource_group_id after migration: %v", diags)
	}
	if resourceGroupId.ValueString() != "rg-next" {
		t.Fatalf("state resource_group_id = %q, want rg-next", resourceGroupId.ValueString())
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationCreatePassesPostResponseDenyWithoutFallback(t *testing.T) {
	var createCalls int32
	var createForm map[string][]string
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch epgUnitAction(r) {
		case "CreateEgressProxyConfiguration":
			atomic.AddInt32(&createCalls, 1)
			createForm = epgUnitFormClone(r.Form)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IllegalParam.PostResponse","Message":"PostResponse only supports Allow on this service version"}`))
		default:
			t.Errorf("unexpected action %q", epgUnitAction(r))
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	planValue := epgUnitValueWithChanges(t, objType, epgUnitResourceValue(t, objType, "tf-testacc-epg-unit"), map[string]tftypes.Value{
		"default_rule_phase_actions": epgUnitPhaseActionsValueWith(t, objType,
			tftypes.NewValue(tftypes.String, "Allow"),
			tftypes.NewValue(tftypes.String, "Allow"),
			tftypes.NewValue(tftypes.String, "Deny")),
		"tags": tftypes.NewValue(objType.AttributeTypes["tags"], tftypes.UnknownValue),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprintf("%v", resp.Diagnostics), "IllegalParam.PostResponse") {
		t.Fatalf("Create must preserve IllegalParam.PostResponse: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Fatalf("Create calls = %d, want 1 without an Allow fallback", got)
	}
	if got := createForm["DefaultRulePhaseActions.PostResponse"]; !reflect.DeepEqual(got, []string{"Deny"}) {
		t.Fatalf("Create PostResponse = %v, want explicit Deny", got)
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationUpdateDescriptionPresence(t *testing.T) {
	tests := []struct {
		name            string
		planDescription tftypes.Value
		wantPresent     bool
		wantValue       string
	}{
		{name: "explicit removal sends empty string", planDescription: tftypes.NewValue(tftypes.String, nil), wantPresent: true, wantValue: ""},
		{name: "unchanged description omitted during name update", planDescription: tftypes.NewValue(tftypes.String, "before"), wantPresent: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updateForm map[string][]string
			var updateCalls int32
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch epgUnitAction(r) {
				case "GetEgressProxyConfigurationAttribute":
					_, _ = w.Write([]byte(epgUnitConfigurationJSON("", map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}, nil)))
				case "UpdateEgressProxyConfigurationAttribute":
					atomic.AddInt32(&updateCalls, 1)
					updateForm = epgUnitFormClone(r.Form)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				default:
					t.Errorf("unexpected action %q", epgUnitAction(r))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			stateValue := epgUnitResourceValue(t, objType, "before")
			planValue := epgUnitValueWithChanges(t, objType, stateValue, map[string]tftypes.Value{
				"description": tt.planDescription,
			})
			if !tt.wantPresent {
				planValue = epgUnitValueWithChanges(t, objType, planValue, map[string]tftypes.Value{
					"egress_proxy_configuration_name": tftypes.NewValue(tftypes.String, "tf-testacc-epg-unit-renamed"),
				})
			}
			resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
			if resp.Diagnostics.HasError() {
				t.Fatalf("description update failed: %v", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&updateCalls); got != 1 {
				t.Fatalf("Update calls = %d, want 1", got)
			}
			values, present := updateForm["Description"]
			if present != tt.wantPresent {
				t.Fatalf("Description presence = %t, want %t; form=%v", present, tt.wantPresent, updateForm)
			}
			if present && !reflect.DeepEqual(values, []string{tt.wantValue}) {
				t.Fatalf("Description = %v, want %q", values, tt.wantValue)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationExplicitEmptyRuleGroups(t *testing.T) {
	tests := []struct {
		name         string
		remote       []epgUnitGroup
		wantDetaches int32
	}{
		{name: "all current groups detached in one request", remote: []epgUnitGroup{{id: "eprg-a", priority: 100}, {id: "eprg-b", priority: 200}}, wantDetaches: 1},
		{name: "already empty remote skips detach and empty update", remote: nil, wantDetaches: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var detachCalls, updateCalls, attachCalls int32
			var detachForm map[string][]string
			remote := append([]epgUnitGroup(nil), tt.remote...)
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch epgUnitAction(r) {
				case "GetEgressProxyConfigurationAttribute":
					_, _ = w.Write([]byte(epgUnitConfigurationJSON("tf-testacc-epg-unit", map[string]string{"PreDns": "Allow", "PreRequest": "Allow", "PostResponse": "Allow"}, remote)))
				case "DetachEgressProxyRuleGroupsFromConfiguration":
					atomic.AddInt32(&detachCalls, 1)
					detachForm = epgUnitFormClone(r.Form)
					remote = nil
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				case "AttachEgressProxyRuleGroupsToConfiguration":
					atomic.AddInt32(&attachCalls, 1)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				case "UpdateEgressProxyConfigurationAttribute":
					atomic.AddInt32(&updateCalls, 1)
					_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
				default:
					t.Errorf("unexpected action %q", epgUnitAction(r))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			stateGroups := []epgUnitGroup{{id: "eprg-a", priority: 100}, {id: "eprg-b", priority: 200}}
			stateValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, stateGroups))
			planValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", nil)
			resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
			if resp.Diagnostics.HasError() {
				t.Fatalf("explicit empty update failed: %v", resp.Diagnostics)
			}
			if got := atomic.LoadInt32(&detachCalls); got != tt.wantDetaches {
				t.Fatalf("Detach calls = %d, want %d", got, tt.wantDetaches)
			}
			if atomic.LoadInt32(&updateCalls) != 0 || atomic.LoadInt32(&attachCalls) != 0 {
				t.Fatalf("clear must not send empty Update or Attach: update=%d attach=%d", updateCalls, attachCalls)
			}
			if tt.wantDetaches == 1 {
				if got := detachForm["EgressProxyRuleGroupIds.1"]; !reflect.DeepEqual(got, []string{"eprg-a"}) {
					t.Fatalf("first detached ID = %v, want eprg-a", got)
				}
				if got := detachForm["EgressProxyRuleGroupIds.2"]; !reflect.DeepEqual(got, []string{"eprg-b"}) {
					t.Fatalf("second detached ID = %v, want eprg-b", got)
				}
			}
			if got := epgUnitStateGroups(t, resp.State); len(got) != 0 {
				t.Fatalf("state groups after clear = %v, want empty", got)
			}
		})
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationUpdateRejectsExcessRuleGroupsBeforeWrite(t *testing.T) {
	var calls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	current := make([]epgUnitGroup, 0, 10)
	planned := make([]epgUnitGroup, 0, 11)
	for i := 0; i < 10; i++ {
		current = append(current, epgUnitGroup{id: fmt.Sprintf("eprg-%02d", i), priority: int64(i + 1)})
		planned = append(planned, current[i])
	}
	planned = append(planned, epgUnitGroup{id: "eprg-10", priority: 11})
	stateValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, current))
	planValue := epgUnitResourceValueWithRuleGroups(t, objType, "tf-testacc-epg-unit", epgUnitGroupsValue(t, objType, planned))
	resp := epgUnitUpdate(t, r, resourceSchema, stateValue, planValue)
	if diagnostics := fmt.Sprintf("%v", resp.Diagnostics); !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "at most 10") {
		t.Fatalf("Update must reject more than 10 total groups: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("cloud calls = %d, want 0", got)
	}
}

// TestUnitAliCloudEpgEgressProxyConfigurationUpdateRetriesIncorrectStatus
// drives the public Update path over a local HTTP fixture: the first
// UpdateEgressProxyConfigurationAttribute call answers the transient
// IncorrectStatus.EgressProxyConfiguration conflict, the retry inside the same
// operation budget succeeds, and the configuration identity is preserved.
func TestUnitAliCloudEpgEgressProxyConfigurationUpdateRetriesIncorrectStatus(t *testing.T) {
	var updateCalls, getCalls, tokenSeen int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		action := epgUnitAction(r)
		switch action {
		case "UpdateEgressProxyConfigurationAttribute":
			call := atomic.AddInt32(&updateCalls, 1)
			if r.Form.Get("ClientToken") != "" {
				atomic.StoreInt32(&tokenSeen, 1)
			}
			t.Logf("wire request #%d: Action=%s EgressProxyConfigurationId=%s Description=%q", call, action, r.Form.Get("EgressProxyConfigurationId"), r.Form.Get("Description"))
			if call == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IncorrectStatus.EgressProxyConfiguration","Message":"The configuration is in a transitional status"}`))
				return
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "GetEgressProxyConfigurationAttribute":
			atomic.AddInt32(&getCalls, 1)
			body := `{"RequestId":"mock-request-id","EgressProxyConfigurationId":"epc-unit-1","EgressProxyConfigurationName":"tf-testacc-epg-unit","Description":"tf-testacc-epg-unit-updated","Status":"Available","DefaultRulePhaseActions":{"PreDns":"Allow","PreRequest":"Allow","PostResponse":"Allow"},"RuleGroups":[],"Tags":[]}`
			t.Logf("wire response: Action=%s Status=Available Description=%q", action, "tf-testacc-epg-unit-updated")
			_, _ = w.Write([]byte(body))
		default:
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	stateValue := epgUnitResourceValue(t, objType, "tf-testacc-epg-unit")
	planValue := epgUnitResourceValue(t, objType, "tf-testacc-epg-unit-updated")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("update must retry the IncorrectStatus conflict and succeed: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&updateCalls); got != 2 {
		t.Fatalf("expected 2 UpdateEgressProxyConfigurationAttribute attempts, got %d", got)
	}
	if atomic.LoadInt32(&tokenSeen) == 0 {
		t.Fatal("update request must carry a ClientToken")
	}
	if got := atomic.LoadInt32(&getCalls); got < 1 {
		t.Fatalf("expected the read-back Get after update, got %d", got)
	}
	var id, description types.String
	resp.State.GetAttribute(context.Background(), path.Root("id"), &id)
	resp.State.GetAttribute(context.Background(), path.Root("description"), &description)
	if id.ValueString() != "epc-unit-1" {
		t.Fatalf("update changed the configuration id: %q", id.ValueString())
	}
	if description.ValueString() != "tf-testacc-epg-unit-updated" {
		t.Fatalf("state description = %q, want updated description", description.ValueString())
	}
}

// TestUnitAliCloudEpgEgressProxyConfigurationDeleteRetriesIncorrectStatus
// drives the public Delete path over a local HTTP fixture: the first
// DeleteEgressProxyConfiguration call answers IncorrectStatus, the retry
// succeeds, and the subsequent read-back observes the resource as absent.
func TestUnitAliCloudEpgEgressProxyConfigurationDeleteRetriesIncorrectStatus(t *testing.T) {
	var deleteCalls, getCalls int32
	apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		action := epgUnitAction(r)
		switch action {
		case "DeleteEgressProxyConfiguration":
			call := atomic.AddInt32(&deleteCalls, 1)
			t.Logf("wire request #%d: Action=%s EgressProxyConfigurationId=%s ClientTokenPresent=%t", call, action, r.Form.Get("EgressProxyConfigurationId"), r.Form.Get("ClientToken") != "")
			if call == 1 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"IncorrectStatus.EgressProxyConfiguration","Message":"The configuration is in a transitional status"}`))
				return
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
		case "GetEgressProxyConfigurationAttribute":
			atomic.AddInt32(&getCalls, 1)
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"ResourceNotFound.EgressProxyConfiguration","Message":"The configuration does not exist"}`))
		default:
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	r, resourceSchema, objType := epgUnitResource(t, apiClient)
	stateValue := epgUnitResourceValue(t, objType, "tf-testacc-epg-unit")
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("delete must retry the IncorrectStatus conflict and succeed: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&deleteCalls); got != 2 {
		t.Fatalf("expected 2 DeleteEgressProxyConfiguration attempts, got %d", got)
	}
	if got := atomic.LoadInt32(&getCalls); got < 1 {
		t.Fatalf("expected a read-back Get to confirm the deletion, got %d", got)
	}
}

func TestUnitAliCloudEpgEgressProxyConfigurationCreateOutcomeClassification(t *testing.T) {
	tests := []struct {
		name                string
		cancel              bool
		cancelAfterResponse bool
		handler             http.HandlerFunc
		wantCalls           int
		want                string
		alsoWant            []string
		wantNot             []string
	}{
		{
			name: "UnreadableResponseIsAmbiguousWithoutNameAdoption",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"EgressProxyConfigurationId":`))
			},
			wantCalls: 1,
			want:      "may have been created",
			alsoWant:  []string{"terraform import alicloud_epg_egress_proxy_configuration.<name> <configuration_id>", "does not adopt a configuration by name"},
		},
		{
			name: "SuccessfulResponseWithoutIDIsAmbiguous",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id"}`))
			},
			wantCalls: 1,
			want:      "may have been created",
			alsoWant:  []string{"terraform import alicloud_epg_egress_proxy_configuration.<name> <configuration_id>"},
		},
		{
			name: "CancellationAfterAttemptRemainsAmbiguous",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"RequestId":"mock-request-id","Code":"InternalError","Message":"temporary server error"}`))
			},
			cancelAfterResponse: true,
			wantCalls:           1,
			want:                "may have been created",
			wantNot:             []string{"was not sent"},
		},
		{
			name:   "RequestNotSentIsDefinitive",
			cancel: true,
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"RequestId":"unexpected"}`))
			},
			wantCalls: 0,
			want:      "was not sent",
			wantNot:   []string{"may have been created", "terraform import"},
		},
		{
			name: "ExplicitRejectionIsNotAmbiguous",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`not-json`))
			},
			wantCalls: 1,
			want:      "explicitly rejected",
			wantNot:   []string{"may have been created", "terraform import"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var createCalls int32
			var tokens []string
			ctx := context.Background()
			cancelAfterResponse := func() {}
			if tt.cancelAfterResponse {
				ctx, cancelAfterResponse = context.WithCancel(ctx)
			}
			apiClient := epgUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				action := epgUnitAction(r)
				if action != "CreateEgressProxyConfiguration" {
					t.Errorf("unexpected reconciliation or read action %q", action)
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				atomic.AddInt32(&createCalls, 1)
				tokens = append(tokens, r.Form.Get("ClientToken"))
				t.Logf("wire request: Action=%s ClientTokenPresent=%t", action, r.Form.Get("ClientToken") != "")
				tt.handler(w, r)
				cancelAfterResponse()
			}))
			r, resourceSchema, objType := epgUnitResource(t, apiClient)
			planValue := epgUnitResourceValue(t, objType, "tf-testacc-epg-unit")
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)}}
			if tt.cancel {
				cancelCtx, cancel := context.WithCancel(ctx)
				cancel()
				ctx = cancelCtx
			}
			r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("create must return the classified terminal diagnostic")
			}
			diagnostics := fmt.Sprintf("%v", resp.Diagnostics)
			if !strings.Contains(diagnostics, tt.want) {
				t.Fatalf("diagnostics %q do not contain %q", diagnostics, tt.want)
			}
			for _, wanted := range tt.alsoWant {
				if !strings.Contains(diagnostics, wanted) {
					t.Fatalf("diagnostics %q do not contain %q", diagnostics, wanted)
				}
			}
			for _, unwanted := range tt.wantNot {
				if strings.Contains(diagnostics, unwanted) {
					t.Fatalf("diagnostics %q unexpectedly contain %q", diagnostics, unwanted)
				}
			}
			if got := atomic.LoadInt32(&createCalls); got != int32(tt.wantCalls) {
				t.Fatalf("CreateEgressProxyConfiguration calls = %d, want %d", got, tt.wantCalls)
			}
			for _, token := range tokens {
				if token == "" || token != tokens[0] {
					t.Fatalf("logical create attempts must share one non-empty ClientToken: %q", tokens)
				}
			}
		})
	}
}
