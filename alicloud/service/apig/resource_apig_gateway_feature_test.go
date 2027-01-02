package apig_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"

	"github.com/PaesslerAG/jsonpath"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigGatewayFeatureResourceId = "alicloud_apig_gateway_feature.default"

var (
	apigGatewayFeatureGatewayID       string
	apigGatewayFeatureName            string
	apigGatewayFeatureDefaultValue    string
	apigGatewayLogConfigValueBaseline string
)

// The resource has no optional argument, so the basic and complete cases share
// the same minimal configuration; the update and replacement steps below cover
// the remaining lifecycle transitions.
func TestAccAliCloudApigGatewayFeature_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-gateway-feature-%d", rand)
	updatedValue := "false"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigGatewayFeatureDestroy,
		Steps: []resource.TestStep{
			{
				// Capture the log-config baseline before the feature resource
				// writes anything, so a later comparison cannot be self-proving.
				Config: testAccApigGatewayOnlyConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccApigGatewayFeatureCaptureGateway(),
				),
			},
			{
				Config: testAccApigGatewayFeatureConfig(name, "enable-gzip", "true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigGatewayFeatureResourceId, "id"),
					resource.TestCheckResourceAttrSet(apigGatewayFeatureResourceId, "gateway_id"),
					resource.TestCheckResourceAttr(apigGatewayFeatureResourceId, "feature_name", "enable-gzip"),
					resource.TestCheckResourceAttr(apigGatewayFeatureResourceId, "value", "true"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "names.0", "enable-gzip"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "features.0.value", "true"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "features.0.read_only", "false"),
					testAccApigGatewayFeatureCapture("enable-gzip"),
				),
			},
			{
				ResourceName:      apigGatewayFeatureResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccApigGatewayFeatureConfig(name, "enable-gzip", updatedValue),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayFeatureResourceId, "value", updatedValue),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "features.0.value", updatedValue),
					testAccApigGatewayFeatureLogConfigUnchanged(),
				),
			},
			{
				ResourceName:      apigGatewayFeatureResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccApigGatewayFeatureConfig(name, "zip-algorithm", "gzip"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayFeatureResourceId, "feature_name", "zip-algorithm"),
					resource.TestCheckResourceAttr(apigGatewayFeatureResourceId, "value", "gzip"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_features.default", "features.0.value", "gzip"),
					testAccApigGatewayFeatureCapture("zip-algorithm"),
					testAccApigGatewayFeatureLogConfigUnchanged(),
				),
			},
			{
				ResourceName:      apigGatewayFeatureResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:      testAccApigGatewayFeatureConfig(name, "log-config", "{}"),
				ExpectError: regexp.MustCompile(`log-config`),
			},
			{
				Config: testAccApigGatewayFeatureRemovedConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccApigGatewayFeatureRestoredToDefault(),
					testAccApigGatewayFeatureLogConfigUnchanged(),
				),
			},
		},
	})
}

func testAccCheckApigGatewayFeatureDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_gateway_feature" {
			continue
		}
		return fmt.Errorf("gateway feature %s is still tracked in state", rs.Primary.ID)
	}
	if apigGatewayFeatureGatewayID == "" {
		return nil
	}
	if _, err := testAccApigGatewayFeatureList(apigGatewayFeatureGatewayID); err == nil {
		return fmt.Errorf("gateway %s still exists after destroy", apigGatewayFeatureGatewayID)
	} else if !testAccApigGatewayFeatureNotFound(err) {
		return fmt.Errorf("CheckDestroy (ListGatewayFeatures %s): %s", apigGatewayFeatureGatewayID, err)
	}
	return nil
}

func testAccApigGatewayFeatureCaptureGateway() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_apig_gateway.default"]
		if !ok {
			return fmt.Errorf("gateway not found in state")
		}
		apigGatewayFeatureGatewayID = rs.Primary.ID
		items, err := testAccApigGatewayFeatureList(apigGatewayFeatureGatewayID)
		if err != nil {
			return err
		}
		logConfigValue, found, err := testAccApigGatewayFeatureValue(items, "log-config")
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("gateway feature log-config is not returned by ListGatewayFeatures")
		}
		apigGatewayLogConfigValueBaseline = logConfigValue
		return nil
	}
}

func testAccApigGatewayFeatureCapture(featureName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_apig_gateway.default"]
		if !ok {
			return fmt.Errorf("gateway not found in state")
		}
		apigGatewayFeatureGatewayID = rs.Primary.ID
		apigGatewayFeatureName = featureName

		items, err := testAccApigGatewayFeatureList(apigGatewayFeatureGatewayID)
		if err != nil {
			return err
		}
		if _, foundFeature, err := testAccApigGatewayFeatureValue(items, featureName); err != nil {
			return err
		} else if !foundFeature {
			return fmt.Errorf("gateway feature %s is not returned by ListGatewayFeatures", featureName)
		}

		apigGatewayFeatureDefaultValue, err = testAccApigGatewayFeatureDefault(apigGatewayFeatureGatewayID, featureName)
		return err
	}
}

func testAccApigGatewayFeatureLogConfigUnchanged() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if apigGatewayFeatureGatewayID == "" {
			return fmt.Errorf("gateway ID was not captured")
		}
		items, err := testAccApigGatewayFeatureList(apigGatewayFeatureGatewayID)
		if err != nil {
			return err
		}
		logConfigValue, found, err := testAccApigGatewayFeatureValue(items, "log-config")
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("gateway feature log-config is not returned by ListGatewayFeatures")
		}
		if logConfigValue != apigGatewayLogConfigValueBaseline {
			return fmt.Errorf("log-config value changed from %q to %q", apigGatewayLogConfigValueBaseline, logConfigValue)
		}
		return nil
	}
}

func testAccApigGatewayFeatureRestoredToDefault() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		items, err := testAccApigGatewayFeatureList(apigGatewayFeatureGatewayID)
		if err != nil {
			return err
		}
		value, found, err := testAccApigGatewayFeatureValue(items, apigGatewayFeatureName)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("gateway feature %s is not returned by ListGatewayFeatures", apigGatewayFeatureName)
		}
		if value != apigGatewayFeatureDefaultValue {
			return fmt.Errorf("%s value %q was not restored to the published default %q", apigGatewayFeatureName, value, apigGatewayFeatureDefaultValue)
		}
		return nil
	}
}

func testAccApigGatewayFeatureList(gatewayID string) ([]interface{}, error) {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	action := fmt.Sprintf("/v1/gateways/%s/gateway-features", gatewayID)
	response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	if err != nil {
		return nil, err
	}
	rawItems, err := jsonpath.Get("$.data.items[*]", response)
	if err != nil {
		return nil, err
	}
	return convert.ConvertToInterfaceArray(rawItems), nil
}

func testAccApigGatewayFeatureValue(items []interface{}, featureName string) (string, bool, error) {
	for _, rawItem := range items {
		item, ok := rawItem.(map[string]interface{})
		if !ok {
			continue
		}
		definition, ok := item["definition"].(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := definition["name"].(string)
		if name != featureName {
			continue
		}
		value, _ := item["value"].(string)
		return value, true, nil
	}
	return "", false, nil
}

func testAccApigGatewayFeatureDefault(gatewayID, featureName string) (string, error) {
	items, err := testAccApigGatewayFeatureList(gatewayID)
	if err != nil {
		return "", err
	}
	for _, rawItem := range items {
		item, ok := rawItem.(map[string]interface{})
		if !ok {
			continue
		}
		definition, ok := item["definition"].(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := definition["name"].(string)
		if name != featureName {
			continue
		}
		defaultValue, ok := definition["defaultValue"].(string)
		if !ok {
			return "", fmt.Errorf("gateway feature %s does not publish a defaultValue", featureName)
		}
		return defaultValue, nil
	}
	return "", fmt.Errorf("gateway feature %s is not returned by ListGatewayFeatures", featureName)
}

func testAccApigGatewayFeatureNotFound(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*tea.SDKError); ok {
		code := tea.StringValue(e.Code)
		return tea.IntValue(e.StatusCode) == 404 || code == "NotFound.GatewayNotFound" || code == "Conflict.GatewayIsDeleted"
	}
	if e, ok := err.(*errs.ComplexError); ok {
		if e.Err != nil && strings.HasPrefix(e.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return testAccApigGatewayFeatureNotFound(e.Cause)
	}
	return false
}

func testAccApigGatewayOnlyConfig(name string) string {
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

func testAccApigGatewayFeatureConfig(name, featureName, value string) string {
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

resource "alicloud_apig_gateway_feature" "default" {
  gateway_id   = alicloud_apig_gateway.default.id
  feature_name = "%s"
  value        = "%s"
}

data "alicloud_apig_gateway_features" "default" {
  gateway_id = alicloud_apig_gateway.default.id
  name_regex = "^%s$"

  depends_on = [alicloud_apig_gateway_feature.default]
}
`, name, featureName, value, featureName)
}

func testAccApigGatewayFeatureRemovedConfig(name string) string {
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
