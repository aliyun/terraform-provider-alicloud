package eflo_test

import (
	stderrors "errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testAccEfloVccGrantRuleResourceName = "alicloud_eflo_vcc_grant_rule.default"
	testAccEfloVccGrantRuleRegion       = "cn-wulanchabu"
	testAccEfloVccGrantRuleZone         = "cn-wulanchabu-b"
)

// TestAccAliCloudEfloVccGrantRule_basic covers the whole configurable surface
// of the resource: instance_id, er_id and grant_tenant_id are all Required and
// ForceNew, so basic and complete configurations are identical and are kept in
// one case. The steps verify create, import, replacement on an argument change
// and import after replacement.
//
// The VCC prerequisite is borrowed from the test account instead of being
// created by the test: the provider has no VCC resource, and an active
// (Available) prepaid VCC cannot be released through the Eflo API (RefundVcc
// returns 1009 "status not operable", BSS refund reports the commodity as not
// supported), so creating one per run would leak a prepaid VCC. The borrowed
// VCC is only read, never modified or deleted.
func TestAccAliCloudEfloVccGrantRule_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests require TF_ACC; the VCC fixture needs the test account credentials")
	}
	t.Setenv("ALICLOUD_REGION", testAccEfloVccGrantRuleRegion)
	vccId := testAccEfloVccGrantRuleExistingVcc(t)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacc-eflo-vcc-grant-rule-%d", rand)
	firstId := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.WuLanChaBu})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEfloVccGrantRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEfloVccGrantRuleConfig(name, vccId, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccEfloVccGrantRuleResourceName, "instance_id", vccId),
					resource.TestCheckResourceAttrPair(testAccEfloVccGrantRuleResourceName, "er_id", "alicloud_eflo_er.default", "id"),
					resource.TestCheckResourceAttrPair(testAccEfloVccGrantRuleResourceName, "grant_tenant_id", "data.alicloud_account.default", "id"),
					resource.TestCheckResourceAttrSet(testAccEfloVccGrantRuleResourceName, "grant_rule_id"),
					resource.TestCheckResourceAttrSet(testAccEfloVccGrantRuleResourceName, "instance_name"),
					resource.TestCheckResourceAttrSet(testAccEfloVccGrantRuleResourceName, "tenant_id"),
					resource.TestCheckResourceAttr(testAccEfloVccGrantRuleResourceName, "product", "VCC"),
					resource.TestCheckResourceAttrSet(testAccEfloVccGrantRuleResourceName, "create_time"),
					resource.TestCheckResourceAttr(testAccEfloVccGrantRuleResourceName, "used", "false"),
					resource.TestCheckResourceAttr(testAccEfloVccGrantRuleResourceName, "region_id", testAccEfloVccGrantRuleRegion),
					testAccEfloVccGrantRuleCaptureId(&firstId),
				),
			},
			{
				ResourceName:      testAccEfloVccGrantRuleResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing er_id replaces the grant rule: every configurable
				// argument is ForceNew.
				Config: testAccEfloVccGrantRuleConfig(name, vccId, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(testAccEfloVccGrantRuleResourceName, "er_id", "alicloud_eflo_er.replacement", "id"),
					testAccEfloVccGrantRuleIdChanged(&firstId),
					testAccEfloVccGrantRuleDeleted(&firstId),
				),
			},
			{
				ResourceName:      testAccEfloVccGrantRuleResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckEfloVccGrantRuleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_eflo_vcc_grant_rule" {
			continue
		}
		parts := strings.Split(rs.Primary.ID, ":")
		if len(parts) != 2 || parts[1] == "" {
			return fmt.Errorf("unexpected %s id %q in state", rs.Type, rs.Primary.ID)
		}
		request := map[string]interface{}{
			"GrantRuleId": parts[1],
			"RegionId":    client.RegionId,
		}
		_, err := client.RpcPost("eflo", "2022-05-30", "GetVccGrantRule", nil, request, false)
		if err == nil {
			return fmt.Errorf("Eflo VCC grant rule %s still exists", rs.Primary.ID)
		}
		if testAccEfloVccGrantRuleIsNotFound(err) {
			continue
		}
		return fmt.Errorf("checking that Eflo VCC grant rule %s was deleted: %s", rs.Primary.ID, err)
	}
	return nil
}

func testAccEfloVccGrantRuleIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		return tea.StringValue(sdkErr.Code) == "1003"
	}
	var coded interface{ ErrorCode() string }
	if stderrors.As(err, &coded) {
		return coded.ErrorCode() == "1003"
	}
	return false
}

func testAccEfloVccGrantRuleCaptureId(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[testAccEfloVccGrantRuleResourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", testAccEfloVccGrantRuleResourceName)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func testAccEfloVccGrantRuleIdChanged(before *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[testAccEfloVccGrantRuleResourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", testAccEfloVccGrantRuleResourceName)
		}
		if *before == "" {
			return fmt.Errorf("previous grant rule id was not captured")
		}
		if rs.Primary.ID == *before {
			return fmt.Errorf("expected the grant rule to be replaced after changing er_id, but id stayed %s", *before)
		}
		return nil
	}
}

func testAccEfloVccGrantRuleDeleted(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if *id == "" {
			return fmt.Errorf("previous grant rule id was not captured")
		}
		parts := strings.Split(*id, ":")
		if len(parts) != 2 || parts[1] == "" {
			return fmt.Errorf("unexpected previous grant rule id %q", *id)
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		request := map[string]interface{}{
			"GrantRuleId": parts[1],
			"RegionId":    client.RegionId,
		}
		_, err := client.RpcPost("eflo", "2022-05-30", "GetVccGrantRule", nil, request, false)
		if err == nil {
			return fmt.Errorf("replaced Eflo VCC grant rule %s still exists on the service", *id)
		}
		if testAccEfloVccGrantRuleIsNotFound(err) {
			return nil
		}
		return fmt.Errorf("checking that the replaced Eflo VCC grant rule %s was deleted: %s", *id, err)
	}
}

func testAccEfloVccGrantRuleConfig(name, vccId string, replacement bool) string {
	erResource := fmt.Sprintf(`
resource "alicloud_eflo_er" "default" {
  er_name        = "%s"
  master_zone_id = "%s"
}
`, name, testAccEfloVccGrantRuleZone)
	erRef := "alicloud_eflo_er.default.id"
	if replacement {
		erResource += fmt.Sprintf(`
resource "alicloud_eflo_er" "replacement" {
  er_name        = "%s-replacement"
  master_zone_id = "%s"
}
`, name, testAccEfloVccGrantRuleZone)
		erRef = "alicloud_eflo_er.replacement.id"
	}
	return fmt.Sprintf(`
data "alicloud_account" "default" {
}
%s
resource "alicloud_eflo_vcc_grant_rule" "default" {
  instance_id     = "%s"
  er_id           = %s
  grant_tenant_id = data.alicloud_account.default.id
}
`, erResource, vccId, erRef)
}

// testAccEfloVccGrantRuleExistingVcc returns an Available VCC from the test
// account in the test region. The VCC is a borrowed prerequisite (see the test
// comment); it is not created, modified or deleted by the test.
func testAccEfloVccGrantRuleExistingVcc(t *testing.T) string {
	t.Helper()
	rawClient, err := sweep.SharedClientForRegion(testAccEfloVccGrantRuleRegion)
	if err != nil {
		t.Fatalf("resolving the test account client for the VCC prerequisite: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)
	var available []string
	for page := 1; page <= 20; page++ {
		request := map[string]interface{}{
			"RegionId":   testAccEfloVccGrantRuleRegion,
			"PageNumber": page,
			"PageSize":   50,
		}
		response, err := client.RpcPost("eflo", "2022-05-30", "ListVccs", nil, request, false)
		if err != nil {
			t.Fatalf("listing VCC instances for the test prerequisite: %s", err)
		}
		content, _ := response["Content"].(map[string]interface{})
		data, _ := content["Data"].([]interface{})
		for _, item := range data {
			object, _ := item.(map[string]interface{})
			if object == nil {
				continue
			}
			vccId, _ := object["VccId"].(string)
			status, _ := object["Status"].(string)
			if vccId != "" && status == "Available" {
				available = append(available, vccId)
			}
		}
		total, _ := content["Total"].(float64)
		if len(data) == 0 || int(total) <= page*50 {
			break
		}
	}
	if len(available) == 0 {
		t.Fatalf("no Available VCC instance found in %s for the test account; this test borrows an existing VCC because the provider has no VCC resource and active VCC instances cannot be released through the Eflo API", testAccEfloVccGrantRuleRegion)
	}
	return available[0]
}
