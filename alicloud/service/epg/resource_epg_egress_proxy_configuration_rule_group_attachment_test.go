package epg_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/epg"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwresourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const egressProxyConfigurationRuleGroupAttachmentResourceId = "alicloud_epg_egress_proxy_configuration_rule_group_attachment.default"

func TestAccAliCloudEpgEgressProxyConfigurationRuleGroupAttachment_basic0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-att-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEgressProxyConfigurationRuleGroupAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentBasic(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(100)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("phase"), knownvalue.StringExact("PreRequest")),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId: 100,
					}),
					testAccCheckEgressProxyConfigurationRuleGroupAttachmentIdUnchanged(egressProxyConfigurationRuleGroupAttachmentResourceId),
				),
			},
			{
				ResourceName:      egressProxyConfigurationRuleGroupAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccEgressProxyConfigurationRuleGroupAttachmentImportId,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentUpdate(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(egressProxyConfigurationRuleGroupAttachmentResourceId, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(200)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Deny")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(2)),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId: 200,
					}),
					testAccCheckEgressProxyConfigurationRuleGroupAttachmentIdUnchanged(egressProxyConfigurationRuleGroupAttachmentResourceId),
				),
			},
			{
				ResourceName:      egressProxyConfigurationRuleGroupAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccEgressProxyConfigurationRuleGroupAttachmentImportId,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config:             testAccEgressProxyConfigurationRuleGroupAttachmentUpdate(name),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyConfigurationRuleGroupAttachment_multiGroup(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-att-multi-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEgressProxyConfigurationRuleGroupAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentMultiGroup(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(100)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentSecondResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(200)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentSecondResourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId:       100,
						egressProxyRuleGroupSecondResourceId: 200,
					}),
				),
			},
			{
				ResourceName:      egressProxyConfigurationRuleGroupAttachmentSecondResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccEgressProxyConfigurationRuleGroupAttachmentSecondImportId,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentMultiGroupUpdate(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(egressProxyConfigurationRuleGroupAttachmentResourceId, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(egressProxyConfigurationRuleGroupAttachmentSecondResourceId, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(150)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentSecondResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(250)),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId:       150,
						egressProxyRuleGroupSecondResourceId: 250,
					}),
					testAccCheckEgressProxyConfigurationRuleGroupAttachmentIdUnchanged(egressProxyConfigurationRuleGroupAttachmentResourceId),
					testAccCheckEgressProxyConfigurationRuleGroupAttachmentIdUnchanged(egressProxyConfigurationRuleGroupAttachmentSecondResourceId),
				),
			},
			{
				ResourceName:      egressProxyConfigurationRuleGroupAttachmentSecondResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccEgressProxyConfigurationRuleGroupAttachmentSecondImportId,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentBasic(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(100)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId: 100,
					}),
				),
			},
			{
				ResourceName:      egressProxyConfigurationRuleGroupAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccEgressProxyConfigurationRuleGroupAttachmentImportId,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyConfigurationRuleGroupAttachment_duplicate(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-att-dup-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEgressProxyConfigurationRuleGroupAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccEgressProxyConfigurationRuleGroupAttachmentDuplicate(name),
				ExpectError: regexp.MustCompile(`already attached`),
			},
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentBasic(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(100)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId: 100,
					}),
				),
			},
			{
				ResourceName:      egressProxyConfigurationRuleGroupAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccEgressProxyConfigurationRuleGroupAttachmentImportId,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyConfigurationRuleGroupAttachment_priorityConflict(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-att-cft-%d", tfacctest.RandIntRange(10000, 99999))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEgressProxyConfigurationRuleGroupAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentTwoGroups(name, 0),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(100)),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId: 100,
					}),
				),
			},
			{
				ResourceName:      egressProxyConfigurationRuleGroupAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccEgressProxyConfigurationRuleGroupAttachmentImportId,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config:      testAccEgressProxyConfigurationRuleGroupAttachmentTwoGroups(name, 100),
				ExpectError: regexp.MustCompile(`priority 100 is already used by rule group`),
			},
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentTwoGroups(name, 200),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(100)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentSecondResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(200)),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId:       100,
						egressProxyRuleGroupSecondResourceId: 200,
					}),
				),
			},
			{
				ResourceName:      egressProxyConfigurationRuleGroupAttachmentSecondResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccEgressProxyConfigurationRuleGroupAttachmentSecondImportId,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config:      testAccEgressProxyConfigurationRuleGroupAttachmentTwoGroups(name, 100),
				ExpectError: regexp.MustCompile(`priority 100 is already used by rule group`),
			},
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentTwoGroups(name, 200),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(100)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentSecondResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(200)),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEgressProxyConfigurationRuleGroupPriorities(egressProxyConfigurationResourceId, map[string]int64{
						egressProxyRuleGroupResourceId:       100,
						egressProxyRuleGroupSecondResourceId: 200,
					}),
				),
			},
		},
	})
}

func testAccEgressProxyConfigurationRuleGroupAttachmentBase(name string) string {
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

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
}
`, name)
}

func testAccEgressProxyConfigurationRuleGroupAttachmentBasic(name string) string {
	return testAccEgressProxyConfigurationRuleGroupAttachmentBase(name) + `
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = var.name
  priority                   = 1
  phase                      = "PreRequest"
  action                     = "Allow"
  conditions = [
    {
      condition_key      = "request:DestinationDomain"
      condition_operator = "StringEquals"
      condition_values   = ["tf-testacc.example.com"]
    }
  ]
}

resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "default" {
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  egress_proxy_rule_group_id     = alicloud_epg_egress_proxy_rule_group.default.id
  priority                       = 100
}
`
}

func testAccEgressProxyConfigurationRuleGroupAttachmentUpdate(name string) string {
	return testAccEgressProxyConfigurationRuleGroupAttachmentBase(name) + `
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = var.name
  priority                   = 2
  phase                      = "PreRequest"
  action                     = "Deny"
  conditions = [
    {
      condition_key      = "request:DestinationDomain"
      condition_operator = "StringEquals"
      condition_values   = ["tf-testacc.example.com"]
    }
  ]
}

resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "default" {
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  egress_proxy_rule_group_id     = alicloud_epg_egress_proxy_rule_group.default.id
  priority                       = 200
}
`
}

func testAccEgressProxyConfigurationRuleGroupAttachmentMultiGroup(name string) string {
	return testAccEgressProxyConfigurationRuleGroupAttachmentMultiGroupWithPriorities(name, 100, 200)
}

func testAccEgressProxyConfigurationRuleGroupAttachmentMultiGroupUpdate(name string) string {
	return testAccEgressProxyConfigurationRuleGroupAttachmentMultiGroupWithPriorities(name, 150, 250)
}

func testAccEgressProxyConfigurationRuleGroupAttachmentMultiGroupWithPriorities(name string, firstPriority, secondPriority int64) string {
	return testAccEgressProxyConfigurationRuleGroupAttachmentBase(name) + fmt.Sprintf(`
resource "alicloud_epg_egress_proxy_rule_group" "second" {
  egress_proxy_rule_group_name = "${var.name}-2"
}

resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "default" {
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  egress_proxy_rule_group_id     = alicloud_epg_egress_proxy_rule_group.default.id
  priority                       = %d
}

resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "second" {
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  egress_proxy_rule_group_id    = alicloud_epg_egress_proxy_rule_group.second.id
  priority                      = %d
}
`, firstPriority, secondPriority)
}

func testAccEgressProxyConfigurationRuleGroupAttachmentDuplicate(name string) string {
	return testAccEgressProxyConfigurationRuleGroupAttachmentBasic(name) + `
resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "duplicate" {
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  egress_proxy_rule_group_id    = alicloud_epg_egress_proxy_rule_group.default.id
  priority                      = 300

  depends_on = [alicloud_epg_egress_proxy_configuration_rule_group_attachment.default]
}
`
}

func testAccEgressProxyConfigurationRuleGroupAttachmentTwoGroups(name string, secondPriority int64) string {
	second := testAccEgressProxyConfigurationRuleGroupAttachmentBase(name) + `
resource "alicloud_epg_egress_proxy_rule_group" "second" {
  egress_proxy_rule_group_name = "${var.name}-2"
}

resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "default" {
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  egress_proxy_rule_group_id     = alicloud_epg_egress_proxy_rule_group.default.id
  priority                       = 100
}
`
	if secondPriority == 0 {
		return second
	}
	return second + fmt.Sprintf(`
resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "second" {
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  egress_proxy_rule_group_id    = alicloud_epg_egress_proxy_rule_group.second.id
  priority                      = %d

  depends_on = [alicloud_epg_egress_proxy_configuration_rule_group_attachment.default]
}
`, secondPriority)
}

func testAccEgressProxyConfigurationRuleGroupAttachmentImportId(s *terraform.State) (string, error) {
	return testAccEgressProxyConfigurationRuleGroupAttachmentImportIdForGroup(s, egressProxyRuleGroupResourceId)
}

func testAccEgressProxyConfigurationRuleGroupAttachmentSecondImportId(s *terraform.State) (string, error) {
	return testAccEgressProxyConfigurationRuleGroupAttachmentImportIdForGroup(s, egressProxyRuleGroupSecondResourceId)
}

func testAccEgressProxyConfigurationRuleGroupAttachmentImportIdForGroup(s *terraform.State, groupResourceId string) (string, error) {
	configRs, ok := s.RootModule().Resources[egressProxyConfigurationResourceId]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", egressProxyConfigurationResourceId)
	}
	groupRs, ok := s.RootModule().Resources[groupResourceId]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", groupResourceId)
	}
	return configRs.Primary.ID + ":" + groupRs.Primary.ID, nil
}

func testAccDescribeEgressProxyConfiguration(configurationId string) (map[string]interface{}, error) {
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	request := map[string]interface{}{"EgressProxyConfigurationId": configurationId}
	return aliyunClient.RpcPostWithContext(context.Background(), "EPG", "2026-07-15", "GetEgressProxyConfigurationAttribute", nil, request)
}

func testAccEgressProxyConfigurationRuleGroupPriorities(object map[string]interface{}) map[string]int64 {
	raw, ok := object["RuleGroups"].([]interface{})
	if !ok {
		return nil
	}
	priorities := make(map[string]int64, len(raw))
	for _, item := range raw {
		group, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		groupId, _ := group["EgressProxyRuleGroupId"].(string)
		var priority int64
		switch value := group["Priority"].(type) {
		case float64:
			priority = int64(value)
		case int64:
			priority = value
		case int:
			priority = int64(value)
		}
		if groupId != "" {
			priorities[groupId] = priority
		}
	}
	return priorities
}

func testAccCheckEgressProxyConfigurationRuleGroupPriorities(configResourceId string, groupPriorities map[string]int64) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		configRs, ok := s.RootModule().Resources[configResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", configResourceId)
		}
		object, err := testAccDescribeEgressProxyConfiguration(configRs.Primary.ID)
		if err != nil {
			return fmt.Errorf("describing egress proxy configuration %s: %s", configRs.Primary.ID, err)
		}
		actual := testAccEgressProxyConfigurationRuleGroupPriorities(object)
		want := make(map[string]int64, len(groupPriorities))
		for groupResourceId, priority := range groupPriorities {
			groupRs, ok := s.RootModule().Resources[groupResourceId]
			if !ok {
				return fmt.Errorf("resource %s not found in state", groupResourceId)
			}
			want[groupRs.Primary.ID] = priority
		}
		if len(actual) != len(want) {
			return fmt.Errorf("configuration %s attached rule groups and priorities = %v, want %v", configRs.Primary.ID, actual, want)
		}
		for groupId, priority := range want {
			if actualPriority, ok := actual[groupId]; !ok || actualPriority != priority {
				return fmt.Errorf("configuration %s attached rule groups and priorities = %v, want %v", configRs.Primary.ID, actual, want)
			}
		}
		return nil
	}
}

func testAccCheckEgressProxyConfigurationRuleGroupAttachmentIdUnchanged(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if rs.Primary.ID != rs.Primary.Attributes["egress_proxy_configuration_id"]+":"+rs.Primary.Attributes["egress_proxy_rule_group_id"] {
			return fmt.Errorf("resource %s has unexpected composite ID %q", resourceId, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckEgressProxyConfigurationRuleGroupAttachmentDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_epg_egress_proxy_configuration_rule_group_attachment" {
			continue
		}
		configurationId := rs.Primary.Attributes["egress_proxy_configuration_id"]
		groupId := rs.Primary.Attributes["egress_proxy_rule_group_id"]
		if configurationId == "" || groupId == "" {
			parts := strings.SplitN(rs.Primary.ID, ":", 2)
			if len(parts) == 2 {
				configurationId, groupId = parts[0], parts[1]
			}
		}
		if configurationId == "" || groupId == "" {
			continue
		}
		object, err := testAccDescribeEgressProxyConfiguration(configurationId)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ResourceNotFound.EgressProxyConfiguration"}) {
				continue
			}
			return fmt.Errorf("describing egress proxy configuration %s: %s", configurationId, err)
		}
		if _, attached := testAccEgressProxyConfigurationRuleGroupPriorities(object)[groupId]; attached {
			return fmt.Errorf("egress proxy rule group %s is still attached to configuration %s", groupId, configurationId)
		}
	}
	return nil
}

const egressProxyRuleGroupSecondResourceId = "alicloud_epg_egress_proxy_rule_group.second"
const egressProxyConfigurationRuleGroupAttachmentSecondResourceId = "alicloud_epg_egress_proxy_configuration_rule_group_attachment.second"

func TestUnitAttachmentCreateRejectsTerminalConflict(t *testing.T) {
	var mu sync.Mutex
	attachCalls, detachCalls := 0, 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "get-1",
				"Status":     "Available",
				"RuleGroups": []interface{}{},
			}
		case "AttachEgressProxyRuleGroupsToConfiguration":
			attachCalls++
			return http.StatusBadRequest, map[string]interface{}{
				"Code":    "ResourceAlreadyAssociated.EgressProxyRuleGroup",
				"Message": "The rule group is already associated with the configuration.",
			}
		case "DetachEgressProxyRuleGroupsFromConfiguration":
			detachCalls++
			return http.StatusOK, map[string]interface{}{"RequestId": "detach"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	resp := runAttachmentCreate(context.Background(), t, wireClient)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail on a terminal ResourceAlreadyAssociated conflict")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "already attached") || !strings.Contains(detail, "import the existing attachment") {
		t.Fatalf("conflict detail %q must explain the duplicate and point to import", detail)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("Create must not keep an identity for an association it did not create")
	}
	mu.Lock()
	defer mu.Unlock()
	if attachCalls != 1 {
		t.Fatalf("Attach calls = %d, want 1 (terminal conflict is not retried)", attachCalls)
	}
	if detachCalls != 0 {
		t.Fatalf("Detach calls = %d, want 0", detachCalls)
	}
}

func TestUnitAttachmentCreateReconcilesUnreadableAttachResponse(t *testing.T) {
	var mu sync.Mutex
	getCalls := 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			getCalls++
			if getCalls == 1 {
				return http.StatusOK, map[string]interface{}{
					"RequestId":  "get-1",
					"Status":     "Available",
					"RuleGroups": []interface{}{},
				}
			}
			return http.StatusOK, map[string]interface{}{
				"RequestId": "get-2",
				"Status":    "Available",
				"RuleGroups": []interface{}{
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
				},
			}
		case "AttachEgressProxyRuleGroupsToConfiguration":
			return http.StatusOK, "not-json"
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	resp := runAttachmentCreate(context.Background(), t, wireClient)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must reconcile an unreadable Attach response, got: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Create must persist state after the reconciliation confirms the attachment")
	}
	var id types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &id); diags.HasError() {
		t.Fatalf("reading reconciled state id: %v", diags)
	}
	if got := id.ValueString(); got != "epg-cfg-1:epg-rg-1" {
		t.Fatalf("state id = %q, want epg-cfg-1:epg-rg-1", got)
	}
	var priority types.Int64
	if diags := resp.State.GetAttribute(context.Background(), path.Root("priority"), &priority); diags.HasError() {
		t.Fatalf("reading reconciled state priority: %v", diags)
	}
	if got := priority.ValueInt64(); got != 100 {
		t.Fatalf("state priority = %d, want 100", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if getCalls != 2 {
		t.Fatalf("Get calls = %d, want 2 (initial read plus reconciliation)", getCalls)
	}
}

func TestUnitAttachmentCreatePreCanceledContext(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		requests++
		return http.StatusOK, map[string]interface{}{
			"RequestId":  "unexpected",
			"Status":     "Available",
			"RuleGroups": []interface{}{},
		}
	})
	defer closeServer()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	resp := runAttachmentCreate(ctx, t, wireClient)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail when the operation context is already canceled")
	}
	if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, "rpc request was not sent") {
		t.Fatalf("pre-send cancellation detail = %q, want rpc request was not sent", detail)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("Create must not persist state for a request that was never sent")
	}
	mu.Lock()
	defer mu.Unlock()
	if requests != 0 {
		t.Fatalf("HTTP requests = %d, want 0 for a canceled operation context", requests)
	}
}

func TestUnitAttachmentCreateRejectsDefiniteWriteError(t *testing.T) {
	var mu sync.Mutex
	getCalls, attachCalls, detachCalls := 0, 0, 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			getCalls++
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "get-1",
				"Status":     "Available",
				"RuleGroups": []interface{}{},
			}
		case "AttachEgressProxyRuleGroupsToConfiguration":
			attachCalls++
			return http.StatusBadRequest, map[string]interface{}{
				"Code":    "InvalidParameter",
				"Message": "invalid parameter",
			}
		case "DetachEgressProxyRuleGroupsFromConfiguration":
			detachCalls++
			return http.StatusOK, map[string]interface{}{"RequestId": "detach"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	resp := runAttachmentCreate(context.Background(), t, wireClient)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail on a definite rejection")
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("Create must discard the tentative identity after a definite rejection")
	}
	mu.Lock()
	defer mu.Unlock()
	if getCalls != 1 || attachCalls != 1 || detachCalls != 0 {
		t.Fatalf("Get calls = %d, Attach calls = %d, Detach calls = %d; want 1, 1, 0", getCalls, attachCalls, detachCalls)
	}
}

func TestUnitAttachmentImportRejectsMalformedId(t *testing.T) {
	for _, id := range []string{"", "epg-cfg-1", "epg-cfg-1:", ":epg-rg-1", "epg-cfg-1:epg-rg-1:extra"} {
		r := epg.NewEgressProxyConfigurationRuleGroupAttachmentResource()
		importer, ok := r.(fwresource.ResourceWithImportState)
		if !ok {
			t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
		}
		schemaResp, objectType := attachmentTestSchema(t, context.Background(), r)
		resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
		importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("ImportState(%q) must report a malformed import ID", id)
		}
	}
}

func newAttachmentWireClient(t *testing.T, handler func(action string, form url.Values, attempt int) (int, interface{})) (*client.AliyunClient, func()) {
	t.Helper()
	attempts := map[string]int{}
	var attemptsMu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
		}
		action := r.Form.Get("Action")
		attemptsMu.Lock()
		attempts[action]++
		attempt := attempts[action]
		attemptsMu.Unlock()
		status, body := handler(action, r.Form, attempt)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		switch body := body.(type) {
		case nil:
		case string:
			if _, err := w.Write([]byte(body)); err != nil {
				t.Errorf("writing raw response body: %v", err)
			}
		default:
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Errorf("encoding response body: %v", err)
			}
		}
	}))

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		server.Close()
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	endpoints := new(sync.Map)
	config := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	wireClient, err := client.NewClient(config)
	if err != nil {
		server.Close()
		t.Fatal(err)
	}
	endpoints.Store("epg", endpoint)
	return wireClient, server.Close
}

func attachmentTestSchema(t *testing.T, ctx context.Context, r fwresource.Resource) (fwresource.SchemaResponse, tftypes.Object) {
	t.Helper()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp, objectType
}

func attachmentTestConfigure(t *testing.T, ctx context.Context, r fwresource.Resource, wireClient *client.AliyunClient) {
	t.Helper()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: wireClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
}

func runAttachmentCreate(ctx context.Context, t *testing.T, wireClient *client.AliyunClient) *fwresource.CreateResponse {
	t.Helper()
	r := epg.NewEgressProxyConfigurationRuleGroupAttachmentResource()
	attachmentTestConfigure(t, ctx, r, wireClient)
	schemaResp, objectType := attachmentTestSchema(t, ctx, r)
	planValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		planValues[name] = tftypes.NewValue(attributeType, nil)
	}
	planValues["egress_proxy_configuration_id"] = tftypes.NewValue(tftypes.String, "epg-cfg-1")
	planValues["egress_proxy_rule_group_id"] = tftypes.NewValue(tftypes.String, "epg-rg-1")
	planValues["priority"] = tftypes.NewValue(tftypes.Number, int64(100))
	planRaw := tftypes.NewValue(objectType, planValues)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw}}, resp)
	return resp
}

func TestUnitAttachmentCreateRejectsPriorityConflict(t *testing.T) {
	var mu sync.Mutex
	attachCalls := 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "get-1",
				"Status":    "Available",
				"RuleGroups": []interface{}{
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-other", "Priority": 100},
				},
			}
		case "AttachEgressProxyRuleGroupsToConfiguration":
			attachCalls++
			return http.StatusBadRequest, map[string]interface{}{"Code": "Conflict.Priority", "Message": "priority conflict"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	resp := runAttachmentCreate(context.Background(), t, wireClient)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must reject a priority already used by another attached rule group")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "priority 100 is already used by rule group epg-rg-other") {
		t.Fatalf("priority conflict detail = %q", detail)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("Create must not persist state after a pre-check rejection")
	}
	mu.Lock()
	defer mu.Unlock()
	if attachCalls != 0 {
		t.Fatalf("Attach calls = %d, want 0 before the priority pre-check passes", attachCalls)
	}
}

func TestUnitAttachmentCreateClearsIdentityOnPriorityMismatch(t *testing.T) {
	var mu sync.Mutex
	getCalls, attachCalls := 0, 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			getCalls++
			if getCalls == 1 {
				return http.StatusOK, map[string]interface{}{
					"RequestId":  "get-1",
					"Status":     "Available",
					"RuleGroups": []interface{}{},
				}
			}
			return http.StatusOK, map[string]interface{}{
				"RequestId": "get-2",
				"Status":    "Available",
				"RuleGroups": []interface{}{
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 300},
				},
			}
		case "AttachEgressProxyRuleGroupsToConfiguration":
			attachCalls++
			return http.StatusOK, "not-json"
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	resp := runAttachmentCreate(context.Background(), t, wireClient)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail when reconciliation finds a different priority")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "requested priority 100") || !strings.Contains(detail, "tentative identity was discarded") {
		t.Fatalf("reconciliation mismatch detail = %q", detail)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("Create must drop the tentative identity when the confirmation read shows another priority")
	}
	mu.Lock()
	defer mu.Unlock()
	if getCalls != 2 || attachCalls != 1 {
		t.Fatalf("Get calls = %d, Attach calls = %d; want 2 and 1", getCalls, attachCalls)
	}
}

func TestUnitAttachmentModifyPlanPriorityUpdate(t *testing.T) {
	for _, testCase := range []struct {
		name         string
		ruleGroups   []interface{}
		wantError    bool
		wantContains string
	}{
		{
			name: "target priority used by another group",
			ruleGroups: []interface{}{
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-other", "Priority": 200},
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
			},
			wantError:    true,
			wantContains: "priority 200 is already used by rule group epg-rg-other",
		},
		{
			name: "target priority free",
			ruleGroups: []interface{}{
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-other", "Priority": 300},
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
			},
			wantError: false,
		},
		{
			name: "group no longer attached",
			ruleGroups: []interface{}{
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-other", "Priority": 300},
			},
			wantError:    true,
			wantContains: "rule group epg-rg-1 is not attached to configuration epg-cfg-1",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				if action == "GetEgressProxyConfigurationAttribute" {
					return http.StatusOK, map[string]interface{}{
						"RequestId":  "get-1",
						"Status":     "Available",
						"RuleGroups": testCase.ruleGroups,
					}
				}
				return http.StatusOK, map[string]interface{}{"RequestId": "other"}
			})
			defer closeServer()

			resp := runAttachmentModifyPlan(t, wireClient, "epg-cfg-1", "epg-rg-1", "epg-cfg-1", "epg-rg-1", int64(100), int64(200))
			if resp.Diagnostics.HasError() != testCase.wantError {
				t.Fatalf("ModifyPlan diagnostics = %v, want error %v", resp.Diagnostics, testCase.wantError)
			}
			if testCase.wantError {
				detail := resp.Diagnostics[0].Detail()
				if !strings.Contains(detail, testCase.wantContains) {
					t.Fatalf("ModifyPlan detail = %q, want %q", detail, testCase.wantContains)
				}
				if strings.Contains(detail, "detach the existing binding") {
					t.Fatalf("in-place priority update must not report a replacement detach: %q", detail)
				}
				if strings.Contains(testCase.wantContains, "not attached") && strings.Contains(detail, "must use a unique priority") {
					t.Fatalf("unattached group detail must not be reported as a priority conflict: %q", detail)
				}
			}
		})
	}
}

func runAttachmentModifyPlan(t *testing.T, wireClient *client.AliyunClient, stateConfig, stateGroup, planConfig, planGroup string, statePriority, planPriority int64) *fwresource.ModifyPlanResponse {
	t.Helper()
	ctx := context.Background()
	r := epg.NewEgressProxyConfigurationRuleGroupAttachmentResource()
	attachmentTestConfigure(t, ctx, r, wireClient)
	modifiable, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	schemaResp, objectType := attachmentTestSchema(t, ctx, r)
	baseValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		baseValues[name] = tftypes.NewValue(attributeType, nil)
	}
	baseValues["id"] = tftypes.NewValue(tftypes.String, stateConfig+":"+stateGroup)
	stateValues := make(map[string]tftypes.Value, len(baseValues))
	for name, value := range baseValues {
		stateValues[name] = value
	}
	stateValues["egress_proxy_configuration_id"] = tftypes.NewValue(tftypes.String, stateConfig)
	stateValues["egress_proxy_rule_group_id"] = tftypes.NewValue(tftypes.String, stateGroup)
	stateValues["priority"] = tftypes.NewValue(tftypes.Number, statePriority)
	planValues := make(map[string]tftypes.Value, len(baseValues))
	for name, value := range baseValues {
		planValues[name] = value
	}
	planValues["id"] = tftypes.NewValue(tftypes.String, planConfig+":"+planGroup)
	planValues["egress_proxy_configuration_id"] = tftypes.NewValue(tftypes.String, planConfig)
	planValues["egress_proxy_rule_group_id"] = tftypes.NewValue(tftypes.String, planGroup)
	planValues["priority"] = tftypes.NewValue(tftypes.Number, planPriority)
	stateRaw := tftypes.NewValue(objectType, stateValues)
	planRaw := tftypes.NewValue(objectType, planValues)
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw}}
	modifiable.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
		State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Plan:  tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
	}, resp)
	return resp
}

func TestUnitAttachmentModifyPlanGroupReplacementSemantics(t *testing.T) {
	for _, testCase := range []struct {
		name         string
		ruleGroups   []interface{}
		stateConfig  string
		stateGroup   string
		planConfig   string
		planGroup    string
		wantContains string
	}{
		{
			name: "same configuration group replacement keeps priority released by old binding",
			ruleGroups: []interface{}{
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-old", "Priority": 100},
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-other", "Priority": 200},
			},
			stateConfig: "epg-cfg-1", stateGroup: "epg-rg-old", planConfig: "epg-cfg-1", planGroup: "epg-rg-new",
		},
		{
			name: "same configuration group replacement still conflicts with another group",
			ruleGroups: []interface{}{
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-old", "Priority": 100},
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-other", "Priority": 100},
			},
			stateConfig: "epg-cfg-1", stateGroup: "epg-rg-old", planConfig: "epg-cfg-1", planGroup: "epg-rg-new",
			wantContains: "priority 100 is already used by rule group epg-rg-other",
		},
		{
			name: "configuration replacement rejects a group already attached to the target",
			ruleGroups: []interface{}{
				map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
			},
			stateConfig: "epg-cfg-old", stateGroup: "epg-rg-1", planConfig: "epg-cfg-1", planGroup: "epg-rg-1",
			wantContains: "rule group epg-rg-1 is already attached to configuration epg-cfg-1",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				if action == "GetEgressProxyConfigurationAttribute" {
					return http.StatusOK, map[string]interface{}{
						"RequestId":  "get-1",
						"Status":     "Available",
						"RuleGroups": testCase.ruleGroups,
					}
				}
				return http.StatusOK, map[string]interface{}{"RequestId": "other"}
			})
			defer closeServer()

			resp := runAttachmentModifyPlan(t, wireClient, testCase.stateConfig, testCase.stateGroup, testCase.planConfig, testCase.planGroup, 100, 100)
			if testCase.wantContains == "" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("ModifyPlan diagnostics = %v, want no error", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatalf("ModifyPlan must report %q", testCase.wantContains)
			}
			if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, testCase.wantContains) {
				t.Fatalf("ModifyPlan detail = %q, want %q", detail, testCase.wantContains)
			}
		})
	}
}

func runAttachmentUpdate(t *testing.T, wireClient *client.AliyunClient, statePriority, planPriority int64) *fwresource.UpdateResponse {
	t.Helper()
	ctx := context.Background()
	r := epg.NewEgressProxyConfigurationRuleGroupAttachmentResource()
	attachmentTestConfigure(t, ctx, r, wireClient)
	schemaResp, objectType := attachmentTestSchema(t, ctx, r)
	baseValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		baseValues[name] = tftypes.NewValue(attributeType, nil)
	}
	baseValues["id"] = tftypes.NewValue(tftypes.String, "epg-cfg-1:epg-rg-1")
	stateValues := make(map[string]tftypes.Value, len(baseValues))
	for name, value := range baseValues {
		stateValues[name] = value
	}
	stateValues["egress_proxy_configuration_id"] = tftypes.NewValue(tftypes.String, "epg-cfg-1")
	stateValues["egress_proxy_rule_group_id"] = tftypes.NewValue(tftypes.String, "epg-rg-1")
	stateValues["priority"] = tftypes.NewValue(tftypes.Number, statePriority)
	planValues := make(map[string]tftypes.Value, len(baseValues))
	for name, value := range baseValues {
		planValues[name] = value
	}
	planValues["egress_proxy_configuration_id"] = tftypes.NewValue(tftypes.String, "epg-cfg-1")
	planValues["egress_proxy_rule_group_id"] = tftypes.NewValue(tftypes.String, "epg-rg-1")
	planValues["priority"] = tftypes.NewValue(tftypes.Number, planPriority)
	stateRaw := tftypes.NewValue(objectType, stateValues)
	planRaw := tftypes.NewValue(objectType, planValues)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Update(ctx, fwresource.UpdateRequest{
		State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Plan:  tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
	}, resp)
	return resp
}

func attachmentTestRuleGroupsValue(priorities map[string]int64) []interface{} {
	groups := make([]interface{}, 0, len(priorities))
	for groupId, priority := range priorities {
		groups = append(groups, map[string]interface{}{"EgressProxyRuleGroupId": groupId, "Priority": priority})
	}
	return groups
}

func attachmentTestStatePriority(t *testing.T, ctx context.Context, resp *fwresource.UpdateResponse) (int64, bool) {
	t.Helper()
	if resp.State.Raw.IsNull() {
		return 0, false
	}
	var priority types.Int64
	if diags := resp.State.GetAttribute(ctx, path.Root("priority"), &priority); diags.HasError() {
		t.Fatalf("reading update state priority: %v", diags)
	}
	return priority.ValueInt64(), true
}

func TestUnitAttachmentUpdatePriorityInPlace(t *testing.T) {
	var mu sync.Mutex
	remote := map[string]int64{"epg-rg-1": 100, "epg-rg-2": 400}
	updateCalls, attachCalls, detachCalls := 0, 0, 0
	var updateForm url.Values
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "get",
				"Status":     "Available",
				"RuleGroups": attachmentTestRuleGroupsValue(remote),
			}
		case "UpdateEgressProxyConfigurationAttribute":
			updateCalls++
			updateForm = url.Values{}
			for key, values := range form {
				updateForm[key] = append([]string(nil), values...)
			}
			groupId := form.Get("EgressProxyRuleGroups.1.EgressProxyRuleGroupId")
			priority, err := strconv.ParseInt(form.Get("EgressProxyRuleGroups.1.Priority"), 10, 64)
			if err != nil || groupId == "" {
				return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "unexpected update form"}
			}
			remote[groupId] = priority
			return http.StatusOK, map[string]interface{}{"RequestId": "update"}
		case "AttachEgressProxyRuleGroupsToConfiguration":
			attachCalls++
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "unexpected attach"}
		case "DetachEgressProxyRuleGroupsFromConfiguration":
			detachCalls++
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "unexpected detach"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	ctx := context.Background()
	resp := runAttachmentUpdate(t, wireClient, 100, 150)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update must succeed, got: %v", resp.Diagnostics)
	}
	if got, ok := attachmentTestStatePriority(t, ctx, resp); !ok || got != 150 {
		t.Fatalf("state priority = %d (present=%v), want 150", got, ok)
	}
	mu.Lock()
	defer mu.Unlock()
	if updateCalls != 1 || attachCalls != 0 || detachCalls != 0 {
		t.Fatalf("Update calls = %d, Attach calls = %d, Detach calls = %d; want 1, 0, 0", updateCalls, attachCalls, detachCalls)
	}
	if got := updateForm.Get("EgressProxyRuleGroups.1.EgressProxyRuleGroupId"); got != "epg-rg-1" {
		t.Fatalf("update request group = %q, want epg-rg-1", got)
	}
	if got := updateForm.Get("EgressProxyRuleGroups.1.Priority"); got != "150" {
		t.Fatalf("update request priority = %q, want 150", got)
	}
	if got := updateForm.Get("EgressProxyRuleGroups.2.EgressProxyRuleGroupId"); got != "" {
		t.Fatalf("update request must not send other groups, got %q", got)
	}
	if got := updateForm.Get("EgressProxyConfigurationId"); got != "epg-cfg-1" {
		t.Fatalf("update request configuration = %q, want epg-cfg-1", got)
	}
	if got := remote["epg-rg-2"]; got != 400 {
		t.Fatalf("other group priority = %d, want unchanged 400", got)
	}
}

func TestUnitAttachmentUpdateRejectsPriorityConflict(t *testing.T) {
	var mu sync.Mutex
	updateCalls := 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "get",
				"Status":    "Available",
				"RuleGroups": []interface{}{
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-2", "Priority": 200},
				},
			}
		case "UpdateEgressProxyConfigurationAttribute":
			updateCalls++
			return http.StatusOK, map[string]interface{}{"RequestId": "update"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	resp := runAttachmentUpdate(t, wireClient, 100, 200)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must reject a priority already used by another group")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "priority 200 is already used by rule group epg-rg-2") {
		t.Fatalf("priority conflict detail = %q", detail)
	}
	mu.Lock()
	defer mu.Unlock()
	if updateCalls != 0 {
		t.Fatalf("Update calls = %d, want 0 before the priority check passes", updateCalls)
	}
}

func TestUnitAttachmentUpdateRejectsDetachedGroup(t *testing.T) {
	var mu sync.Mutex
	updateCalls := 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			return http.StatusOK, map[string]interface{}{
				"RequestId": "get",
				"Status":    "Available",
				"RuleGroups": []interface{}{
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-2", "Priority": 200},
				},
			}
		case "UpdateEgressProxyConfigurationAttribute":
			updateCalls++
			return http.StatusOK, map[string]interface{}{"RequestId": "update"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	resp := runAttachmentUpdate(t, wireClient, 100, 150)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must reject an unbound rule group instead of attaching it")
	}
	detail := resp.Diagnostics[0].Detail()
	if !strings.Contains(detail, "rule group epg-rg-1 is not attached to configuration epg-cfg-1") {
		t.Fatalf("detached group detail = %q", detail)
	}
	mu.Lock()
	defer mu.Unlock()
	if updateCalls != 0 {
		t.Fatalf("Update calls = %d, want 0 for an unbound group", updateCalls)
	}
}

func TestUnitAttachmentUpdateReadsBackOnFailure(t *testing.T) {
	var mu sync.Mutex
	getCalls, updateCalls, detachCalls := 0, 0, 0
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			getCalls++
			return http.StatusOK, map[string]interface{}{
				"RequestId": "get",
				"Status":    "Available",
				"RuleGroups": []interface{}{
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-1", "Priority": 100},
					map[string]interface{}{"EgressProxyRuleGroupId": "epg-rg-2", "Priority": 400},
				},
			}
		case "UpdateEgressProxyConfigurationAttribute":
			updateCalls++
			return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "priority rejected"}
		case "DetachEgressProxyRuleGroupsFromConfiguration":
			detachCalls++
			return http.StatusOK, map[string]interface{}{"RequestId": "detach"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	ctx := context.Background()
	resp := runAttachmentUpdate(t, wireClient, 100, 150)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must fail when the priority update is rejected")
	}
	if got, ok := attachmentTestStatePriority(t, ctx, resp); !ok || got != 100 {
		t.Fatalf("state priority after read-back = %d (present=%v), want remote 100", got, ok)
	}
	mu.Lock()
	defer mu.Unlock()
	if updateCalls != 1 || detachCalls != 0 {
		t.Fatalf("Update calls = %d, Detach calls = %d; want 1 and 0", updateCalls, detachCalls)
	}
	if getCalls != 2 {
		t.Fatalf("Get calls = %d, want 2 (initial read plus read-back after failure)", getCalls)
	}
}

func TestUnitAttachmentUpdateVerifiesPlannedPriority(t *testing.T) {
	for _, testCase := range []struct {
		name         string
		applied      map[string]int64
		wantContains string
	}{
		{
			name:         "priority not applied",
			applied:      map[string]int64{"epg-rg-1": 100, "epg-rg-2": 400},
			wantContains: "not attached with the planned priority 150",
		},
		{
			name:         "priority collides with another group",
			applied:      map[string]int64{"epg-rg-1": 150, "epg-rg-2": 150},
			wantContains: "the priority 150 is also used by rule group epg-rg-2",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var mu sync.Mutex
			remote := map[string]int64{"epg-rg-1": 100, "epg-rg-2": 400}
			wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
				mu.Lock()
				defer mu.Unlock()
				switch action {
				case "GetEgressProxyConfigurationAttribute":
					groups := remote
					if attempt > 1 {
						groups = testCase.applied
					}
					return http.StatusOK, map[string]interface{}{
						"RequestId":  "get",
						"Status":     "Available",
						"RuleGroups": attachmentTestRuleGroupsValue(groups),
					}
				case "UpdateEgressProxyConfigurationAttribute":
					return http.StatusOK, map[string]interface{}{"RequestId": "update"}
				}
				return http.StatusOK, map[string]interface{}{"RequestId": "other"}
			})
			defer closeServer()

			ctx := context.Background()
			resp := runAttachmentUpdate(t, wireClient, 100, 150)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Update must fail when the planned priority is not confirmed")
			}
			detail := resp.Diagnostics[0].Detail()
			if !strings.Contains(detail, testCase.wantContains) {
				t.Fatalf("priority verification detail = %q, want %q", detail, testCase.wantContains)
			}
			if got, ok := attachmentTestStatePriority(t, ctx, resp); !ok || got != testCase.applied["epg-rg-1"] {
				t.Fatalf("state priority after read-back = %d (present=%v), want read-back %d", got, ok, testCase.applied["epg-rg-1"])
			}
		})
	}
}

func TestUnitAttachmentUpdateToleratesConcurrentSiblingChange(t *testing.T) {
	var mu sync.Mutex
	remote := map[string]int64{"epg-rg-1": 100, "epg-rg-2": 400}
	wireClient, closeServer := newAttachmentWireClient(t, func(action string, form url.Values, attempt int) (int, interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetEgressProxyConfigurationAttribute":
			return http.StatusOK, map[string]interface{}{
				"RequestId":  "get",
				"Status":     "Available",
				"RuleGroups": attachmentTestRuleGroupsValue(remote),
			}
		case "UpdateEgressProxyConfigurationAttribute":
			remote["epg-rg-1"] = 150
			remote["epg-rg-2"] = 500
			return http.StatusOK, map[string]interface{}{"RequestId": "update"}
		}
		return http.StatusOK, map[string]interface{}{"RequestId": "other"}
	})
	defer closeServer()

	ctx := context.Background()
	resp := runAttachmentUpdate(t, wireClient, 100, 150)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update must tolerate a concurrent sibling attachment change, got: %v", resp.Diagnostics)
	}
	if got, ok := attachmentTestStatePriority(t, ctx, resp); !ok || got != 150 {
		t.Fatalf("state priority = %d (present=%v), want 150", got, ok)
	}
}

func TestUnitAttachmentPriorityRangeValidator(t *testing.T) {
	r := epg.NewEgressProxyConfigurationRuleGroupAttachmentResource()
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	attribute, ok := schemaResp.Schema.Attributes["priority"].(fwresourceschema.Int64Attribute)
	if !ok {
		t.Fatalf("priority attribute is %T, want schema.Int64Attribute", schemaResp.Schema.Attributes["priority"])
	}
	for _, testCase := range []struct {
		value   int64
		wantErr bool
	}{
		{-1, true},
		{0, true},
		{1, false},
		{1000, false},
		{1001, true},
	} {
		var validationResp validator.Int64Response
		request := validator.Int64Request{
			Path:           path.Root("priority"),
			PathExpression: path.MatchRoot("priority"),
			ConfigValue:    types.Int64Value(testCase.value),
		}
		for _, attributeValidator := range attribute.Validators {
			attributeValidator.ValidateInt64(context.Background(), request, &validationResp)
		}
		if validationResp.Diagnostics.HasError() != testCase.wantErr {
			t.Fatalf("priority %d diagnostics = %v, want error %v", testCase.value, validationResp.Diagnostics, testCase.wantErr)
		}
	}
}

const egressProxyUncertainAttachRegion = "cn-hangzhou"

func epgUncertainRealEndpoint(region string) string {
	return fmt.Sprintf("epg.%s.aliyuncs.com", region)
}

func epgUncertainRealClient(t *testing.T) *client.AliyunClient {
	t.Helper()
	epgTestEndpoints.Store("epg", epgUncertainRealEndpoint(egressProxyUncertainAttachRegion))
	cli, err := epgTestClient(egressProxyUncertainAttachRegion)
	if err != nil {
		t.Fatalf("building real EPG client: %v", err)
	}
	return cli
}

func epgUncertainRpc(t *testing.T, cli *client.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return epgTestRpc(ctx, cli, action, request)
}

func epgUncertainMappingFrom(resp map[string]interface{}) map[string]int64 {
	mapping := map[string]int64{}
	raw, _ := resp["RuleGroups"].([]interface{})
	for _, item := range raw {
		group, _ := item.(map[string]interface{})
		groupId, _ := group["EgressProxyRuleGroupId"].(string)
		if groupId == "" {
			continue
		}
		switch value := group["Priority"].(type) {
		case float64:
			mapping[groupId] = int64(value)
		case int64:
			mapping[groupId] = value
		case int:
			mapping[groupId] = int64(value)
		}
	}
	return mapping
}

func epgUncertainMapping(cli *client.AliyunClient, configurationId string) (map[string]int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	resp, err := epgTestRpc(ctx, cli, "GetEgressProxyConfigurationAttribute", map[string]interface{}{"EgressProxyConfigurationId": configurationId})
	if err != nil {
		return nil, err
	}
	return epgUncertainMappingFrom(resp), nil
}

func epgUncertainWaitConfigurationAvailable(t *testing.T, cli *client.AliyunClient, configurationId string) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Minute)
	last := ""
	for {
		resp, err := epgUncertainRpc(t, cli, "GetEgressProxyConfigurationAttribute", map[string]interface{}{"EgressProxyConfigurationId": configurationId})
		if err == nil {
			last = fmt.Sprint(resp["Status"])
			if last == "Available" || last == "" || last == "<nil>" {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("waiting for EPG configuration %s to become Available, last status %q", configurationId, last)
		}
		time.Sleep(2 * time.Second)
	}
}

func epgUncertainCreateConfiguration(t *testing.T, cli *client.AliyunClient, name string) string {
	t.Helper()
	resp, err := epgUncertainRpc(t, cli, "CreateEgressProxyConfiguration", map[string]interface{}{
		"EgressProxyConfigurationName": name,
		"ClientToken":                  helper.BuildClientToken("CreateEgressProxyConfiguration"),
	})
	if err != nil {
		t.Fatalf("creating EPG configuration %q: %v", name, err)
	}
	id, _ := resp["EgressProxyConfigurationId"].(string)
	if id == "" {
		t.Fatalf("CreateEgressProxyConfiguration returned no EgressProxyConfigurationId: %v", resp)
	}
	t.Cleanup(func() {
		epgUncertainDeleteConfiguration(t, cli, id)
	})
	epgUncertainWaitConfigurationAvailable(t, cli, id)
	return id
}

func epgUncertainDeleteConfiguration(t *testing.T, cli *client.AliyunClient, configurationId string) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Minute)
	var lastErr error
	for {
		_, getErr := epgUncertainRpc(t, cli, "GetEgressProxyConfigurationAttribute", map[string]interface{}{"EgressProxyConfigurationId": configurationId})
		if getErr != nil && strings.Contains(strings.ToLower(getErr.Error()), "notfound") {
			return
		}
		_, deleteErr := epgUncertainRpc(t, cli, "DeleteEgressProxyConfiguration", map[string]interface{}{
			"EgressProxyConfigurationId": configurationId,
			"ClientToken":                helper.BuildClientToken("DeleteEgressProxyConfiguration"),
		})
		if deleteErr != nil && !strings.Contains(strings.ToLower(deleteErr.Error()), "notfound") {
			lastErr = deleteErr
		} else {
			lastErr = nil
		}
		if time.Now().After(deadline) {
			t.Errorf("cleanup of EPG configuration %s timed out: %v", configurationId, lastErr)
			return
		}
		time.Sleep(3 * time.Second)
	}
}

func epgUncertainAttachDirect(cli *client.AliyunClient, configurationId, groupId string, priority int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, err := epgTestRpc(ctx, cli, "AttachEgressProxyRuleGroupsToConfiguration", map[string]interface{}{
		"EgressProxyConfigurationId": configurationId,
		"EgressProxyRuleGroups":      []map[string]interface{}{{"EgressProxyRuleGroupId": groupId, "Priority": priority}},
		"ClientToken":                helper.BuildClientToken("AttachEgressProxyRuleGroupsToConfiguration"),
	})
	return err
}

func epgUncertainDetachDirect(cli *client.AliyunClient, configurationId, groupId string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, err := epgTestRpc(ctx, cli, "DetachEgressProxyRuleGroupsFromConfiguration", map[string]interface{}{
		"EgressProxyConfigurationId": configurationId,
		"EgressProxyRuleGroupIds":    []string{groupId},
		"ClientToken":                helper.BuildClientToken("DetachEgressProxyRuleGroupsFromConfiguration"),
	})
	return err
}

func epgUncertainWaitMapping(cli *client.AliyunClient, configurationId string, want map[string]int64) error {
	deadline := time.Now().Add(3 * time.Minute)
	var last map[string]int64
	var lastErr error
	for {
		mapping, err := epgUncertainMapping(cli, configurationId)
		if err == nil {
			last = mapping
			lastErr = nil
			matches := len(mapping) == len(want)
			for groupId, priority := range want {
				if got, ok := mapping[groupId]; !ok || got != priority {
					matches = false
					break
				}
			}
			if matches {
				return nil
			}
		} else {
			lastErr = err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("EPG configuration %s mapping %v (err %v) did not reach %v", configurationId, last, lastErr, want)
		}
		time.Sleep(2 * time.Second)
	}
}

type epgAttachFaultRelay struct {
	client           *client.AliyunClient
	server           *httptest.Server
	host             string
	mu               sync.Mutex
	dropAttachLeft   int
	observing        bool
	attachCalls      int
	droppedResponses int
	attachLog        []string
	observations     []string
}

func (relay *epgAttachFaultRelay) armDropAttachResponses(count int) {
	relay.mu.Lock()
	defer relay.mu.Unlock()
	relay.dropAttachLeft = count
	relay.observing = false
	relay.observations = nil
	relay.attachLog = nil
	relay.attachCalls = 0
	relay.droppedResponses = 0
}

func (relay *epgAttachFaultRelay) recordObservation(resp map[string]interface{}) {
	relay.mu.Lock()
	defer relay.mu.Unlock()
	if !relay.observing {
		return
	}
	groups := epgUncertainMappingFrom(resp)
	ids := make([]string, 0, len(groups))
	for id := range groups {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, fmt.Sprintf("%s:%d", id, groups[id]))
	}
	relay.observations = append(relay.observations, fmt.Sprintf("status=%v ruleGroups=[%s]", resp["Status"], strings.Join(parts, ",")))
}

func (relay *epgAttachFaultRelay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	action := r.Form.Get("Action")
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	switch action {
	case "GetEgressProxyConfigurationAttribute":
		resp, err := epgTestRpc(ctx, relay.client, action, map[string]interface{}{
			"EgressProxyConfigurationId": r.Form.Get("EgressProxyConfigurationId"),
		})
		if err != nil {
			writeEpgRelayRpcError(w, err)
			return
		}
		relay.recordObservation(resp)
		writeEpgRelayJSON(w, http.StatusOK, resp)
	case "AttachEgressProxyRuleGroupsToConfiguration":
		groups := make([]map[string]interface{}, 0)
		for i := 1; ; i++ {
			prefix := fmt.Sprintf("EgressProxyRuleGroups.%d.", i)
			groupId := r.Form.Get(prefix + "EgressProxyRuleGroupId")
			if groupId == "" {
				break
			}
			priority, _ := strconv.Atoi(r.Form.Get(prefix + "Priority"))
			groups = append(groups, map[string]interface{}{"EgressProxyRuleGroupId": groupId, "Priority": priority})
		}
		relay.mu.Lock()
		relay.attachCalls++
		call := relay.attachCalls
		relay.mu.Unlock()
		resp, err := epgTestRpc(ctx, relay.client, action, map[string]interface{}{
			"EgressProxyConfigurationId": r.Form.Get("EgressProxyConfigurationId"),
			"EgressProxyRuleGroups":      groups,
			"ClientToken":                r.Form.Get("ClientToken"),
		})
		if err != nil {
			relay.mu.Lock()
			relay.attachLog = append(relay.attachLog, fmt.Sprintf("call=%d outcome=upstream_error configuration=%s", call, r.Form.Get("EgressProxyConfigurationId")))
			relay.mu.Unlock()
			writeEpgRelayRpcError(w, err)
			return
		}
		relay.mu.Lock()
		drop := relay.dropAttachLeft > 0
		if drop {
			relay.dropAttachLeft--
			relay.droppedResponses++
			relay.observing = true
		}
		relay.attachLog = append(relay.attachLog, fmt.Sprintf("call=%d dropped=%t configuration=%s", call, drop, r.Form.Get("EgressProxyConfigurationId")))
		relay.mu.Unlock()
		if drop {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not-json"))
			return
		}
		writeEpgRelayJSON(w, http.StatusOK, resp)
	case "DetachEgressProxyRuleGroupsFromConfiguration":
		groupIds := make([]string, 0)
		for i := 1; ; i++ {
			groupId := r.Form.Get(fmt.Sprintf("EgressProxyRuleGroupIds.%d", i))
			if groupId == "" {
				break
			}
			groupIds = append(groupIds, groupId)
		}
		if len(groupIds) == 0 {
			if groupId := r.Form.Get("EgressProxyRuleGroupIds"); groupId != "" {
				groupIds = append(groupIds, groupId)
			}
		}
		resp, err := epgTestRpc(ctx, relay.client, action, map[string]interface{}{
			"EgressProxyConfigurationId": r.Form.Get("EgressProxyConfigurationId"),
			"EgressProxyRuleGroupIds":    groupIds,
			"ClientToken":                r.Form.Get("ClientToken"),
		})
		if err != nil {
			writeEpgRelayRpcError(w, err)
			return
		}
		writeEpgRelayJSON(w, http.StatusOK, resp)
	default:
		writeEpgRelayJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"RequestId": "relay",
			"Code":      "UnsupportedAction",
			"Message":   "unsupported action " + action,
		})
	}
}

func writeEpgRelayJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeEpgRelayRpcError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "InternalError"
	message := err.Error()
	cause := err
	for {
		complexErr, ok := cause.(*errs.ComplexError)
		if !ok || complexErr.Cause == nil {
			break
		}
		cause = complexErr.Cause
	}
	var teaErr *tea.SDKError
	if errors.As(cause, &teaErr) {
		if teaErr.StatusCode != nil {
			status = *teaErr.StatusCode
		}
		if teaErr.Code != nil && tea.StringValue(teaErr.Code) != "" {
			code = tea.StringValue(teaErr.Code)
		}
		if teaErr.Message != nil && tea.StringValue(teaErr.Message) != "" {
			message = tea.StringValue(teaErr.Message)
		}
	}
	writeEpgRelayJSON(w, status, map[string]interface{}{
		"RequestId": "relay",
		"Code":      code,
		"Message":   message,
	})
}

func epgUncertainRelayTLS(t *testing.T) (tls.Certificate, []byte) {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generating relay CA key: %v", err)
	}
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "EPG Test Relay CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("signing relay CA: %v", err)
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generating relay leaf key: %v", err)
	}
	leafTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:     []string{"localhost"},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTemplate, caTemplate, &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("signing relay leaf certificate: %v", err)
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
	return tls.Certificate{Certificate: [][]byte{leafDER, caDER}, PrivateKey: leafKey}, caPEM
}

func epgUncertainTrustBundle(caPEM []byte) []byte {
	var bundle []byte
	seen := map[string]bool{}
	appendFile := func(path string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		data, err := os.ReadFile(path)
		if err != nil || len(data) == 0 || !bytes.Contains(data, []byte("-----BEGIN CERTIFICATE-----")) {
			return
		}
		bundle = append(bundle, data...)
		if bundle[len(bundle)-1] != '\n' {
			bundle = append(bundle, '\n')
		}
	}
	appendFile(os.Getenv("SSL_CERT_FILE"))
	for _, dir := range strings.Split(os.Getenv("SSL_CERT_DIR"), ":") {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			appendFile(filepath.Join(dir, entry.Name()))
		}
	}
	for _, path := range []string{
		"/etc/pki/tls/certs/ca-bundle.crt",
		"/etc/ssl/certs/ca-certificates.crt",
		"/etc/ssl/ca-bundle.pem",
		"/etc/pki/tls/cacert.pem",
		"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem",
		"/etc/ssl/cert.pem",
	} {
		appendFile(path)
	}
	bundle = append(bundle, caPEM...)
	return bundle
}

func epgUncertainRunIsolated(t *testing.T) {
	t.Helper()
	tlsCert, caPEM := epgUncertainRelayTLS(t)
	dir := t.TempDir()
	var certPEM bytes.Buffer
	for _, der := range tlsCert.Certificate {
		certPEM.Write(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	}
	certPath := filepath.Join(dir, "relay-cert.pem")
	if err := os.WriteFile(certPath, certPEM.Bytes(), 0600); err != nil {
		t.Fatalf("writing relay certificate: %v", err)
	}
	leafKey, ok := tlsCert.PrivateKey.(*ecdsa.PrivateKey)
	if !ok {
		t.Fatalf("relay private key is %T, want *ecdsa.PrivateKey", tlsCert.PrivateKey)
	}
	keyDER, err := x509.MarshalECPrivateKey(leafKey)
	if err != nil {
		t.Fatalf("marshalling relay private key: %v", err)
	}
	keyPath := filepath.Join(dir, "relay-key.pem")
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0600); err != nil {
		t.Fatalf("writing relay private key: %v", err)
	}
	bundlePath := filepath.Join(dir, "ca-bundle.pem")
	if err := os.WriteFile(bundlePath, epgUncertainTrustBundle(caPEM), 0600); err != nil {
		t.Fatalf("writing relay trust bundle: %v", err)
	}
	command := exec.Command(os.Args[0], "-test.run=^TestAccAliCloudEpgEgressProxyConfigurationRuleGroupAttachment_uncertainAttach$", "-test.v", "-test.count=1")
	for _, entry := range os.Environ() {
		skip := false
		for _, prefix := range []string{
			"TF_EPG_UNCERTAIN_RELAY_CHILD=",
			"TF_EPG_UNCERTAIN_RELAY_CERT=",
			"TF_EPG_UNCERTAIN_RELAY_KEY=",
			"SSL_CERT_FILE=",
		} {
			if strings.HasPrefix(entry, prefix) {
				skip = true
				break
			}
		}
		if !skip {
			command.Env = append(command.Env, entry)
		}
	}
	command.Env = append(command.Env,
		"TF_EPG_UNCERTAIN_RELAY_CHILD=1",
		"TF_EPG_UNCERTAIN_RELAY_CERT="+certPath,
		"TF_EPG_UNCERTAIN_RELAY_KEY="+keyPath,
		"SSL_CERT_FILE="+bundlePath,
	)
	output, err := command.CombinedOutput()
	t.Logf("uncertain attach isolated child output:\n%s", output)
	if err != nil {
		t.Fatalf("isolated uncertain attach child failed: %v", err)
	}
	if !strings.Contains(string(output), "EPG_UNCERTAIN_ATTACH_EVIDENCE") {
		t.Fatalf("isolated uncertain attach child did not report relay evidence")
	}
}

func startEpgAttachFaultRelay(t *testing.T, cli *client.AliyunClient, tlsCert tls.Certificate) *epgAttachFaultRelay {
	t.Helper()
	relay := &epgAttachFaultRelay{client: cli}
	server := httptest.NewUnstartedServer(relay)
	server.TLS = &tls.Config{Certificates: []tls.Certificate{tlsCert}, MinVersion: tls.VersionTLS12}
	server.StartTLS()
	t.Cleanup(server.Close)
	relay.server = server
	relay.host = strings.TrimPrefix(server.URL, "https://")
	return relay
}

func appendNoProxy(current string, entries ...string) string {
	values := make([]string, 0, len(entries)+2)
	for _, entry := range strings.Split(current, ",") {
		if trimmed := strings.TrimSpace(entry); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	for _, entry := range entries {
		found := false
		for _, existing := range values {
			if existing == entry {
				found = true
				break
			}
		}
		if !found {
			values = append(values, entry)
		}
	}
	return strings.Join(values, ",")
}

func testAccEgressProxyConfigurationRuleGroupAttachmentUncertain(name, configurationId, groupId string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "default" {
  egress_proxy_configuration_id = "%s"
  egress_proxy_rule_group_id    = "%s"
  priority                      = 100
}
`, name, configurationId, groupId)
}

func testAccEgressProxyConfigurationRuleGroupAttachmentUncertainCleared() string {
	return `
provider "alicloud" {
  region = "cn-hangzhou"
}
`
}

func TestAccAliCloudEpgEgressProxyConfigurationRuleGroupAttachment_uncertainAttach(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	if os.Getenv("TF_EPG_UNCERTAIN_RELAY_CHILD") != "1" {
		epgUncertainRunIsolated(t)
		return
	}
	acctest.PreCheck(t)
	name := fmt.Sprintf("tf-testacc-epg-unc-%d", tfacctest.RandIntRange(10000, 99999))
	tlsCert, err := tls.LoadX509KeyPair(os.Getenv("TF_EPG_UNCERTAIN_RELAY_CERT"), os.Getenv("TF_EPG_UNCERTAIN_RELAY_KEY"))
	if err != nil {
		t.Fatalf("loading isolated relay certificate: %v", err)
	}
	realClient := epgUncertainRealClient(t)
	configurationId := epgUncertainCreateConfiguration(t, realClient, name+"-cfg")
	groupA := createEgressProxyRuleGroupForTest(t, realClient, name+"-a")
	groupB := createEgressProxyRuleGroupForTest(t, realClient, name+"-b")
	if err := epgUncertainAttachDirect(realClient, configurationId, groupB, 200); err != nil {
		t.Fatalf("attaching sibling rule group %s: %v", groupB, err)
	}
	if err := epgUncertainWaitMapping(realClient, configurationId, map[string]int64{groupB: 200}); err != nil {
		t.Fatalf("waiting for sibling binding: %v", err)
	}
	t.Cleanup(func() {
		mapping, err := epgUncertainMapping(realClient, configurationId)
		if err != nil {
			return
		}
		for _, groupId := range []string{groupA, groupB} {
			if _, attached := mapping[groupId]; !attached {
				continue
			}
			if err := epgUncertainDetachDirect(realClient, configurationId, groupId); err != nil && !strings.Contains(strings.ToLower(err.Error()), "notfound") {
				t.Errorf("detaching rule group %s during cleanup: %v", groupId, err)
			}
		}
	})

	relay := startEpgAttachFaultRelay(t, realClient, tlsCert)
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_EPG", relay.host)
	t.Setenv("NO_PROXY", appendNoProxy(os.Getenv("NO_PROXY"), relay.host, "127.0.0.1", "localhost"))
	t.Setenv("no_proxy", appendNoProxy(os.Getenv("no_proxy"), relay.host, "127.0.0.1", "localhost"))
	relay.armDropAttachResponses(50)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			mapping, err := epgUncertainMapping(realClient, configurationId)
			if err != nil {
				return fmt.Errorf("reading EPG configuration %s after destroy: %v", configurationId, err)
			}
			if _, attached := mapping[groupA]; attached {
				return fmt.Errorf("target rule group %s is still attached to configuration %s after destroy: %v", groupA, configurationId, mapping)
			}
			if priority, ok := mapping[groupB]; !ok || priority != 200 {
				return fmt.Errorf("sibling rule group %s was not preserved at priority 200 after target-only destroy: %v", groupB, mapping)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentUncertain(name, configurationId, groupA),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("id"), knownvalue.StringExact(configurationId+":"+groupA)),
					statecheck.ExpectKnownValue(egressProxyConfigurationRuleGroupAttachmentResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(100)),
				},
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						mapping, err := epgUncertainMapping(realClient, configurationId)
						if err != nil {
							return fmt.Errorf("independent read of EPG configuration %s after uncertain attach: %v", configurationId, err)
						}
						if mapping[groupA] != 100 || mapping[groupB] != 200 {
							return fmt.Errorf("remote mapping after uncertain attach = %v, want %s:100 and %s:200", mapping, groupA, groupB)
						}
						return nil
					},
				),
			},
			{
				Config: testAccEgressProxyConfigurationRuleGroupAttachmentUncertainCleared(),
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						mapping, err := epgUncertainMapping(realClient, configurationId)
						if err != nil {
							return fmt.Errorf("independent read of EPG configuration %s after target-only detach: %v", configurationId, err)
						}
						if _, attached := mapping[groupA]; attached {
							return fmt.Errorf("target rule group %s is still attached after destroy: %v", groupA, mapping)
						}
						if mapping[groupB] != 200 {
							return fmt.Errorf("sibling rule group %s mapping = %v, want priority 200 preserved", groupB, mapping)
						}
						return nil
					},
				),
			},
		},
	})

	relay.mu.Lock()
	attachCalls, dropped, observations, attachLog := relay.attachCalls, relay.droppedResponses, append([]string(nil), relay.observations...), append([]string(nil), relay.attachLog...)
	relay.mu.Unlock()
	if attachCalls < 1 || dropped < 1 {
		t.Fatalf("relay attach calls = %d, dropped responses = %d; want at least one attach response made unreadable", attachCalls, dropped)
	}
	if len(observations) == 0 {
		t.Fatal("reconciliation readback observed no configuration state after the uncertain attach")
	}
	t.Logf("EPG_UNCERTAIN_ATTACH_EVIDENCE attachCalls=%d droppedResponses=%d attachLog=%v reconcileObservations=%v", attachCalls, dropped, attachLog, observations)
}

func TestUnitAttachmentUncertainAttachSkipsWithoutTfAcc(t *testing.T) {
	command := exec.Command(os.Args[0], "-test.run=^TestAccAliCloudEpgEgressProxyConfigurationRuleGroupAttachment_uncertainAttach$", "-test.v", "-test.count=1")
	env := make([]string, 0)
	for _, entry := range os.Environ() {
		upper := strings.ToUpper(entry)
		if strings.HasPrefix(upper, "TF_ACC=") || strings.HasPrefix(upper, "TF_EPG_UNCERTAIN_RELAY_CHILD=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env,
		"ALICLOUD_ACCESS_KEY=skipped-without-tf-acc",
		"ALICLOUD_SECRET_KEY=skipped-without-tf-acc",
		"ALICLOUD_REGION=cn-hangzhou",
	)
	command.Env = env
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("no-TF_ACC run of the uncertain attach acceptance test must skip cleanly, got %v: %s", err, output)
	}
	text := string(output)
	if !strings.Contains(text, "--- SKIP: TestAccAliCloudEpgEgressProxyConfigurationRuleGroupAttachment_uncertainAttach") {
		t.Fatalf("no-TF_ACC run must report SKIP for the uncertain attach acceptance test: %s", text)
	}
	if strings.Contains(text, "EPG_UNCERTAIN_ATTACH_EVIDENCE") || strings.Contains(text, "isolated child") {
		t.Fatalf("no-TF_ACC run must not start the relay child or cloud operations: %s", text)
	}
}
