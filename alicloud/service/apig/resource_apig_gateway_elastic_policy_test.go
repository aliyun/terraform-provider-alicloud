package apig_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigGatewayElasticPolicyResourceId = "alicloud_apig_gateway_elastic_policy.default"

var apigGatewayElasticPolicyGatewayID string

func TestAccAliCloudApigGatewayElasticPolicy_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-elastic-policy-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccApigGatewayElasticPolicyConfig(name, "CronHPA", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigGatewayElasticPolicyResourceId, "id"),
					resource.TestCheckResourceAttrPair(apigGatewayElasticPolicyResourceId, "gateway_id", "alicloud_apig_gateway.default", "id"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_enabled", "true"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_type", "CronHPA"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "time_policy_list.#", "1"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "time_policy_list.0.units", "2"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "time_policy_list.0.start_time", "09:00"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "time_policy_list.0.end_time", "18:00"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "elastic_enabled", "true"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "elastic_type", "CronHPA"),
					testAccApigGatewayElasticPolicyCaptureGateway(),
				),
			},
			{
				ResourceName:      apigGatewayElasticPolicyResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayElasticPolicyConfig(name, "AutoHPA", "4"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_type", "AutoHPA"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "max_units", "4"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "load_warning_threshold", "true"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "enable_scale_time_policy_list.#", "1"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "enable_scale_time_policy_list.0.start_time", "09:00"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "elastic_type", "AutoHPA"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "max_units", "4"),
				),
			},
			{
				ResourceName:      apigGatewayElasticPolicyResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayElasticPolicyDisabledConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccApigGatewayElasticPolicyDisabled(),
				),
			},
			{
				Config: testAccApigGatewayElasticPolicyConfig(name, "AutoHPA", "4"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_enabled", "true"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "max_units", "4"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_type", "AutoHPA"),
				),
			},
			{
				Config: testAccApigGatewayElasticPolicyDisabledEnabledConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_enabled", "false"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "max_units", "4"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_type", "AutoHPA"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "elastic_enabled", "false"),
				),
			},
			{
				Config: testAccApigGatewayElasticPolicyConfig(name, "AutoHPA", "4"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_enabled", "true"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "max_units", "4"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_type", "AutoHPA"),
				),
			},
			{
				ResourceName:      apigGatewayElasticPolicyResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayElasticPolicyOmitOptionalConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_enabled", "true"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "max_units", "4"),
				),
			},
		},
	})
}

func testAccApigGatewayElasticPolicyCaptureGateway() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_apig_gateway.default"]
		if !ok {
			return fmt.Errorf("gateway not found in state")
		}
		apigGatewayElasticPolicyGatewayID = rs.Primary.ID
		return nil
	}
}

func testAccApigGatewayElasticPolicyDisabled() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if apigGatewayElasticPolicyGatewayID == "" {
			return fmt.Errorf("gateway ID was not captured")
		}
		data, err := testAccApigGatewayElasticPolicyGet(apigGatewayElasticPolicyGatewayID)
		if err != nil {
			return err
		}
		rawPolicy, ok := data["elasticPolicy"].(map[string]interface{})
		if !ok || rawPolicy == nil {
			return nil
		}
		rawEnabled, exists := rawPolicy["elasticEnabled"]
		if !exists {
			return fmt.Errorf("elastic policy of gateway %s reports no elasticEnabled after destroy", apigGatewayElasticPolicyGatewayID)
		}
		enabled, ok := rawEnabled.(bool)
		if !ok {
			return fmt.Errorf("elastic policy of gateway %s reports elasticEnabled as %T, not a bool", apigGatewayElasticPolicyGatewayID, rawEnabled)
		}
		if enabled {
			return fmt.Errorf("elastic policy of gateway %s is still enabled after destroy", apigGatewayElasticPolicyGatewayID)
		}
		return nil
	}
}

func testAccApigGatewayElasticPolicyGet(gatewayID string) (map[string]interface{}, error) {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	action := fmt.Sprintf("/v1/gateways/%s/elastic-policy", gatewayID)
	response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	if err != nil {
		return nil, err
	}
	rawData, err := jsonpath.Get("$.data", response)
	if err != nil {
		return nil, err
	}
	if rawData == nil {
		return map[string]interface{}{}, nil
	}
	data, ok := rawData.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("GetGatewayElasticPolicy data is %T, not an object", rawData)
	}
	return data, nil
}

func testAccApigGatewayElasticPolicyConfig(name, elasticType, maxUnits string) string {
	maxUnitsLine := ""
	if maxUnits != "" {
		maxUnitsLine = fmt.Sprintf("\n  max_units              = %s\n  load_warning_threshold = true\n  enable_scale_time_policy_list {\n    start_time = \"09:00\"\n    end_time   = \"18:00\"\n  }", maxUnits)
	} else {
		maxUnitsLine = `
  time_policy_list {
    units      = 2
    start_time = "09:00"
    end_time   = "18:00"
  }`
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "API"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }

  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id     = alicloud_apig_gateway.default.id
  elastic_enabled = true
  elastic_type   = "%s"%s
}

data "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id = alicloud_apig_gateway.default.id

  depends_on = [alicloud_apig_gateway_elastic_policy.default]
}
`, name, elasticType, maxUnitsLine)
}

func testAccApigGatewayElasticPolicyDisabledConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "API"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }

  log_config {
    sls {
      enable = false
    }
  }
}
`, name)
}

func elasticPolicyStringPtr(value string) *string { return &value }

func elasticPolicyInt64Ptr(value int64) *int64 { return &value }

func TestUnitAliCloudApigGatewayElasticPolicyIsNotFound(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"exact gateway not found", &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("NotFound.GatewayNotFound")}, true},
		{"exact gateway deleted", &tea.SDKError{StatusCode: tea.Int(409), Code: tea.String("Conflict.GatewayIsDeleted")}, true},
		{"plain http 404", &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("")}, true},
		{"generic conflict", &tea.SDKError{StatusCode: tea.Int(409), Code: tea.String("Conflict"), Message: tea.String("gateway is busy")}, false},
		{"generic notfound code", &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("NotFound"), Message: tea.String("gateway lookup failed")}, false},
		{"forbidden message mentions notfound", &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("NotFound gateway")}, false},
		{"nil error", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := apig.GatewayElasticPolicyIsNotFoundForTest(c.err); got != c.want {
				t.Fatalf("expected %t, got %t", c.want, got)
			}
		})
	}
}

func TestUnitAliCloudApigGatewayElasticPolicyEnabledValue(t *testing.T) {
	if _, err := apig.GatewayElasticPolicyEnabledValueForTest(map[string]interface{}{"elasticPolicy": map[string]interface{}{}}); err == nil {
		t.Fatal("expected a missing elasticEnabled to be an error")
	}
	if _, err := apig.GatewayElasticPolicyEnabledValueForTest(map[string]interface{}{"elasticPolicy": "enabled"}); err == nil {
		t.Fatal("expected an elasticPolicy of the wrong type to be an error")
	}
	enabled, err := apig.GatewayElasticPolicyEnabledValueForTest(map[string]interface{}{"elasticPolicy": map[string]interface{}{"elasticEnabled": true}})
	if err != nil || !enabled {
		t.Fatalf("expected an enabled policy, got enabled=%t err=%v", enabled, err)
	}
	disabled, err := apig.GatewayElasticPolicyEnabledValueForTest(map[string]interface{}{})
	if err != nil || disabled {
		t.Fatalf("expected a missing policy to read as disabled, got enabled=%t err=%v", disabled, err)
	}
}

func TestUnitAliCloudApigGatewayElasticPolicyWaiterConvergesAfterStaleReads(t *testing.T) {
	stale := map[string]interface{}{
		"elasticPolicy": map[string]interface{}{"elasticEnabled": true, "elasticType": "CronHPA"},
	}
	fresh := map[string]interface{}{
		"elasticPolicy": map[string]interface{}{"elasticEnabled": true, "elasticType": "AutoHPA", "maxUnits": 4},
	}
	calls := 0
	fetch := func(ctx context.Context, deadline time.Time) (map[string]interface{}, error) {
		calls++
		if calls < 3 {
			return stale, nil
		}
		return fresh, nil
	}
	expectation := apig.ElasticPolicyExpectationForTest{
		GatewayId:   "gw-unit-elastic",
		Enabled:     true,
		ElasticType: elasticPolicyStringPtr("AutoHPA"),
		MaxUnits:    elasticPolicyInt64Ptr(4),
	}
	data, err := apig.GatewayElasticPolicyWaitMatchedForTest(context.Background(), fetch, expectation, time.Now().Add(30*time.Second), 50*time.Millisecond)
	if err != nil {
		t.Fatalf("expected the waiter to converge, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected two stale reads before the third converged read, got %d calls", calls)
	}
	policy, _ := data["elasticPolicy"].(map[string]interface{})
	if policy == nil || policy["elasticType"] != "AutoHPA" {
		t.Fatalf("expected the converged policy to be returned, got %v", data)
	}
}

func TestUnitAliCloudApigGatewayElasticPolicyWaiterRequiresExplicitThreshold(t *testing.T) {
	missing := map[string]interface{}{
		"elasticPolicy": map[string]interface{}{"elasticEnabled": true, "elasticType": "AutoHPA", "maxUnits": 4},
	}
	converged := map[string]interface{}{
		"elasticPolicy": map[string]interface{}{"elasticEnabled": true, "elasticType": "AutoHPA", "maxUnits": 4, "loadWarningThreshold": false},
	}
	calls := 0
	fetch := func(ctx context.Context, deadline time.Time) (map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return missing, nil
		}
		return converged, nil
	}
	expectation := apig.ElasticPolicyExpectationForTest{
		GatewayId:            "gw-unit-elastic-threshold",
		Enabled:              true,
		ElasticType:          elasticPolicyStringPtr("AutoHPA"),
		MaxUnits:             elasticPolicyInt64Ptr(4),
		LoadWarningThreshold: elasticPolicyBoolPtr(false),
	}
	data, err := apig.GatewayElasticPolicyWaitMatchedForTest(context.Background(), fetch, expectation, time.Now().Add(30*time.Second), 50*time.Millisecond)
	if err != nil {
		t.Fatalf("expected the waiter to converge, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected the read without loadWarningThreshold to stay pending and the second read to converge, got %d calls", calls)
	}
	policy, _ := data["elasticPolicy"].(map[string]interface{})
	if threshold, ok := policy["loadWarningThreshold"].(bool); !ok || threshold {
		t.Fatalf("expected the converged policy to carry loadWarningThreshold=false, got %v", data)
	}
}

func TestAccAliCloudApigGatewayElasticPolicy_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-elastic-complete-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccApigGatewayElasticPolicyCompleteConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_enabled", "true"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "elastic_type", "AutoHPA"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "max_units", "4"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "load_warning_threshold", "true"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "enable_scale_time_policy_list.#", "1"),
					resource.TestCheckResourceAttr(apigGatewayElasticPolicyResourceId, "enable_scale_time_policy_list.0.start_time", "09:00"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "elastic_type", "AutoHPA"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_elastic_policy.default", "max_units", "4"),
				),
			},
			{
				ResourceName:      apigGatewayElasticPolicyResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
		},
	})
}

func testAccApigGatewayElasticPolicyCompleteConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "API"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }

  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id              = alicloud_apig_gateway.default.id
  elastic_enabled         = true
  elastic_type            = "AutoHPA"
  max_units               = 4
  load_warning_threshold  = true

  enable_scale_time_policy_list {
    start_time = "09:00"
    end_time   = "18:00"
  }
}

data "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id = alicloud_apig_gateway_elastic_policy.default.gateway_id
}
`, name)
}

func testAccApigGatewayElasticPolicyDisabledEnabledConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "API"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }

  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id             = alicloud_apig_gateway.default.id
  elastic_enabled        = false
  elastic_type           = "AutoHPA"
  max_units              = 4
  load_warning_threshold = true
}

data "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id = alicloud_apig_gateway_elastic_policy.default.gateway_id
}
`, name)
}

func testAccApigGatewayElasticPolicyOmitOptionalConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "API"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }

  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id      = alicloud_apig_gateway.default.id
  elastic_enabled = true
  elastic_type    = "AutoHPA"
}
`, name)
}

func elasticPolicyBoolPtr(value bool) *bool { return &value }

func TestUnitAliCloudApigGatewayElasticPolicyRequestExplicitEmptyAndFalse(t *testing.T) {
	empty := []string{}
	body, message := apig.GatewayElasticPolicyRequestBodyForTest(apig.ElasticPolicyRequestBodyForTest{
		Enabled:              false,
		LoadWarningThreshold: elasticPolicyBoolPtr(false),
		TimePolicyList:       &empty,
	})
	if message != "" {
		t.Fatalf("expected a request without diagnostics, got %q", message)
	}
	policy, ok := body["elasticPolicy"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected an elasticPolicy object, got %v", body)
	}
	if enabled, ok := policy["elasticEnabled"].(bool); !ok || enabled {
		t.Fatalf("expected elasticEnabled=false to be sent, got %v", policy["elasticEnabled"])
	}
	if threshold, ok := policy["loadWarningThreshold"].(bool); !ok || threshold {
		t.Fatalf("expected loadWarningThreshold=false to be sent, got %v", policy["loadWarningThreshold"])
	}
	if list, ok := policy["timePolicyList"].([]map[string]interface{}); !ok || len(list) != 0 {
		t.Fatalf("expected an explicit empty timePolicyList, got %#v", policy["timePolicyList"])
	}

	omitted, message := apig.GatewayElasticPolicyRequestBodyForTest(apig.ElasticPolicyRequestBodyForTest{Enabled: true})
	if message != "" {
		t.Fatalf("expected a request without diagnostics, got %q", message)
	}
	omittedPolicy := omitted["elasticPolicy"].(map[string]interface{})
	if _, exists := omittedPolicy["timePolicyList"]; exists {
		t.Fatal("expected an unconfigured timePolicyList to be omitted")
	}
	if _, exists := omittedPolicy["loadWarningThreshold"]; exists {
		t.Fatal("expected an unconfigured loadWarningThreshold to be omitted")
	}
}
