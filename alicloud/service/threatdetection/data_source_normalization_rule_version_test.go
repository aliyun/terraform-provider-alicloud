package threatdetection_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const normalizationRuleVersionDataSourceId = "data.alicloud_threat_detection_normalization_rule_version.default"

func TestAccAliCloudThreatDetectionNormalizationRuleVersion_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests require TF_ACC; the normalization rule fixture needs the test account credentials")
	}
	t.Setenv("ALICLOUD_REGION", "cn-hangzhou")
	ruleId := normalizationRuleVersionFixture(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccNormalizationRuleVersionConfig(ruleId, "zh", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "normalization_rule_id", ruleId),
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "lang", "zh"),
					resource.TestCheckResourceAttrSet(normalizationRuleVersionDataSourceId, "id"),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "versions.#", regexp.MustCompile(`[1-9][0-9]*`)),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "ids.#", regexp.MustCompile(`[1-9][0-9]*`)),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "versions.0.create_time", regexp.MustCompile(`[0-9]+`)),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "versions.0.update_time", regexp.MustCompile(`[0-9]+`)),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "versions.0.normalization_rule_version", regexp.MustCompile(`[0-9]+`)),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "versions.0.normalization_rule_expression", regexp.MustCompile(`.+`)),
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "versions.0.normalization_rule_id", ruleId),
					testAccCheckNormalizationRuleVersionRuleId(ruleId),
				),
			},
			{
				Config: testAccNormalizationRuleVersionConfig(ruleId, "en", "[]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "lang", "en"),
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "ids.#", "0"),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "versions.#", regexp.MustCompile(`[1-9][0-9]*`)),
				),
			},
			{
				Config: testAccNormalizationRuleVersionFilterConfig(ruleId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "versions.#", "1"),
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "versions.0.normalization_rule_id", ruleId),
					testAccCheckNormalizationRuleVersionIdMatchesReturnedVersion(),
				),
			},
			{
				Config: testAccNormalizationRuleVersionConfig(ruleId, "zh", fmt.Sprintf(`[%q]`, fmt.Sprintf("%s:2147483647", ruleId))),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "versions.#", "0"),
				),
			},
			{
				Config: testAccNormalizationRuleVersionConfigWithoutLang(ruleId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "normalization_rule_id", ruleId),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "versions.#", regexp.MustCompile(`[1-9][0-9]*`)),
					testAccCheckNormalizationRuleVersionRuleId(ruleId),
				),
			},
			{
				Config: testAccNormalizationRuleVersionConfigWithoutRuleId(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "versions.#", regexp.MustCompile(`[1-9][0-9]*`)),
					resource.TestMatchResourceAttr(normalizationRuleVersionDataSourceId, "ids.#", regexp.MustCompile(`[1-9][0-9]*`)),
					testAccCheckNormalizationRuleVersionHasRuleId(),
				),
			},
			{
				Config: testAccNormalizationRuleVersionIdsOnlyConfig(ruleId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "versions.#", "1"),
					resource.TestCheckResourceAttr(normalizationRuleVersionDataSourceId, "versions.0.normalization_rule_id", ruleId),
					testAccCheckNormalizationRuleVersionIdMatchesReturnedVersion(),
				),
			},
		},
	})
}

// testAccCheckNormalizationRuleVersionRuleId verifies that a server which
// ignores the NormalizationRuleId filter cannot leak another rule's versions:
// every returned item must belong to the requested rule.
func testAccCheckNormalizationRuleVersionRuleId(ruleId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[normalizationRuleVersionDataSourceId]
		if !ok {
			return fmt.Errorf("data source %s is not in state", normalizationRuleVersionDataSourceId)
		}
		count := 0
		for key, value := range rs.Primary.Attributes {
			if key == "normalization_rule_id" || !strings.HasSuffix(key, ".normalization_rule_id") {
				continue
			}
			if value != ruleId {
				return fmt.Errorf("%s is %q, expected the requested rule %q", key, value, ruleId)
			}
			count++
		}
		if count == 0 {
			return fmt.Errorf("no versions were returned for normalization rule %s", ruleId)
		}
		return nil
	}
}

// testAccCheckNormalizationRuleVersionIdMatchesReturnedVersion verifies that a
// filtered read returns the exact version requested through ids.0.
func testAccCheckNormalizationRuleVersionIdMatchesReturnedVersion() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[normalizationRuleVersionDataSourceId]
		if !ok {
			return fmt.Errorf("data source %s is not in state", normalizationRuleVersionDataSourceId)
		}
		ids := rs.Primary.Attributes["ids.0"]
		ruleId := rs.Primary.Attributes["versions.0.normalization_rule_id"]
		version := rs.Primary.Attributes["versions.0.normalization_rule_version"]
		if ids == "" || ruleId == "" || version == "" {
			return fmt.Errorf("expected the filtered version to be returned, got ids.0=%q rule=%q version=%q", ids, ruleId, version)
		}
		if want := fmt.Sprintf("%s:%s", ruleId, version); ids != want {
			return fmt.Errorf("ids.0 is %q, expected the returned version %q", ids, want)
		}
		return nil
	}
}

// testAccCheckNormalizationRuleVersionHasRuleId verifies that an unfiltered
// read returns versions that all carry a non-empty parent rule ID.
func testAccCheckNormalizationRuleVersionHasRuleId() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[normalizationRuleVersionDataSourceId]
		if !ok {
			return fmt.Errorf("data source %s is not in state", normalizationRuleVersionDataSourceId)
		}
		count := 0
		for key, value := range rs.Primary.Attributes {
			if !strings.HasSuffix(key, ".normalization_rule_id") {
				continue
			}
			if value == "" {
				return fmt.Errorf("%s is empty", key)
			}
			count++
		}
		if count == 0 {
			return fmt.Errorf("no versions were returned for any normalization rule")
		}
		return nil
	}
}

// normalizationRuleVersionFixture returns a normalization rule that has at
// least one version. An existing rule (predefined or custom) is used first;
// when the account has none, a custom rule is created from an available
// normalization schema and deleted on cleanup. The account-provided
// TF_THREAT_DETECTION_NORMALIZATION_RULE_ID wins when set.
func normalizationRuleVersionFixture(t *testing.T) string {
	t.Helper()
	if v := os.Getenv("TF_THREAT_DETECTION_NORMALIZATION_RULE_ID"); v != "" {
		return v
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Fatalf("normalization rule fixture: resolving the test account client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)
	dataRegion, endpoint := normalizationRuleVersionDataRegion(region)

	request := map[string]interface{}{
		"RegionId":   dataRegion,
		"Lang":       "zh",
		"PageSize":   helper.PageSizeLarge,
		"PageNumber": 1,
	}
	response, err := normalizationRuleVersionRpcPost(context.Background(), client, endpoint, helper.DefaultReadPolicy(), "ListNormalizationRules", request)
	if err != nil {
		t.Fatalf("normalization rule fixture: listing normalization rules: %s", err)
	}
	if rules, ok := response["NormalizationRules"].([]interface{}); ok {
		for _, raw := range rules {
			rule, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			id, ok := rule["NormalizationRuleId"].(string)
			if !ok || id == "" {
				continue
			}
			count, err := normalizationRuleVersionCount(client, region, id)
			if err != nil {
				t.Fatalf("normalization rule fixture: listing versions of %s: %s", id, err)
			}
			if count > 0 {
				return id
			}
		}
	}

	return createNormalizationRuleFixture(t, client, dataRegion, endpoint)
}

// createNormalizationRuleFixture creates a custom normalization rule from an
// existing normalization schema, because the version data source needs at
// least one parent rule to read. The rule is deleted on test cleanup.
func createNormalizationRuleFixture(t *testing.T, client *tfclient.AliyunClient, dataRegion, endpoint string) string {
	t.Helper()
	categoryResponse, err := normalizationRuleVersionRpcPost(context.Background(), client, endpoint, helper.DefaultReadPolicy(), "ListNormalizationCategories", map[string]interface{}{
		"RegionId":   dataRegion,
		"Lang":       "zh",
		"MaxResults": helper.PageSizeLarge,
	})
	if err != nil {
		t.Fatalf("normalization rule fixture: listing normalization categories: %s", err)
	}
	categoryId := normalizationRuleVersionFirstString(categoryResponse["NormalizationCategories"], "NormalizationCategoryId")
	if categoryId == "" {
		t.Fatalf("normalization rule fixture: no normalization category is available, so a parent rule cannot be created")
	}

	schemaResponse, err := normalizationRuleVersionRpcPost(context.Background(), client, endpoint, helper.DefaultReadPolicy(), "ListNormalizationSchemas", map[string]interface{}{
		"RegionId":                dataRegion,
		"Lang":                    "zh",
		"MaxResults":              helper.PageSizeLarge,
		"NormalizationCategoryId": categoryId,
	})
	if err != nil {
		t.Fatalf("normalization rule fixture: listing normalization schemas: %s", err)
	}
	schema := normalizationRuleVersionFirstSchema(schemaResponse["NormalizationSchemas"])
	if schema == nil {
		t.Fatalf("normalization rule fixture: no normalization schema with vendor and product IDs is available, so a parent rule cannot be created")
	}

	createRequest := map[string]interface{}{
		"RegionId":                     dataRegion,
		"Lang":                         "zh",
		"NormalizationRuleName":        fmt.Sprintf("tf-acc-nrv-%d", time.Now().UnixNano()),
		"NormalizationRuleDescription": "terraform acceptance fixture",
		"NormalizationRuleFormat":      "SPL",
		"NormalizationRuleExpression":  `* | pack-fields -include='[\s\S]+' as extend_content`,
		"NormalizationCategoryId":      schema["NormalizationCategoryId"],
		"NormalizationSchemaId":        schema["NormalizationSchemaId"],
		"VendorId":                     schema["VendorId"],
		"ProductId":                    schema["ProductId"],
		"NormalizationRuleMode":        "both",
		"ExtendContentPacked":          "disabled",
		"NormalizationRuleType":        "custom",
		"OrderField":                   "Id",
		"NormalizationRuleVersion":     1,
		"ExtendFieldStoreMode":         "flat",
	}
	createResponse, err := normalizationRuleVersionRpcPost(context.Background(), client, endpoint, helper.NonIdempotentWritePolicy(), "CreateNormalizationRule", createRequest)
	if err != nil {
		t.Fatalf("normalization rule fixture: creating a custom normalization rule: %s", err)
	}
	ruleId, _ := createResponse["NormalizationRuleId"].(string)
	if ruleId == "" {
		t.Fatalf("normalization rule fixture: CreateNormalizationRule returned no NormalizationRuleId: %v", createResponse)
	}
	t.Cleanup(func() {
		deleteRequest := map[string]interface{}{
			"RegionId":            dataRegion,
			"Lang":                "zh",
			"NormalizationRuleId": ruleId,
		}
		if _, err := normalizationRuleVersionRpcPost(context.Background(), client, endpoint, helper.DefaultWritePolicy(), "DeleteNormalizationRule", deleteRequest); err != nil {
			t.Errorf("normalization rule fixture: deleting %s: %s", ruleId, err)
		}
	})

	region := os.Getenv("ALICLOUD_REGION")
	for attempt := 0; attempt < 5; attempt++ {
		count, err := normalizationRuleVersionCount(client, region, ruleId)
		if err != nil {
			t.Fatalf("normalization rule fixture: listing versions of the created rule %s: %s", ruleId, err)
		}
		if count > 0 {
			return ruleId
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("normalization rule fixture: the created rule %s has no versions", ruleId)
	return ""
}

func normalizationRuleVersionRpcPost(ctx context.Context, client *tfclient.AliyunClient, endpoint string, policy helper.RetryPolicy, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, 3*time.Minute, policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("cloud-siem", "2024-12-12", action, nil, request, false, endpoint)
	})
}

func normalizationRuleVersionFirstString(value interface{}, key string) string {
	items, ok := value.([]interface{})
	if !ok {
		return ""
	}
	for _, raw := range items {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if v, ok := item[key].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func normalizationRuleVersionFirstSchema(value interface{}) map[string]interface{} {
	items, ok := value.([]interface{})
	if !ok {
		return nil
	}
	for _, raw := range items {
		schema, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if v, ok := schema["NormalizationSchemaId"].(string); ok && v != "" {
			if _, ok := schema["VendorId"].(string); !ok {
				continue
			}
			if _, ok := schema["ProductId"].(string); !ok {
				continue
			}
			return schema
		}
	}
	return nil
}

// normalizationRuleVersionDataRegion returns the data management center region
// and the documented gateway endpoint for the provider region.
func normalizationRuleVersionDataRegion(region string) (string, string) {
	if strings.HasPrefix(region, "cn-") {
		return "cn-hangzhou", "cloud-siem.cn-shanghai.aliyuncs.com"
	}
	return "ap-southeast-1", "cloud-siem.ap-southeast-1.aliyuncs.com"
}

func normalizationRuleVersionCount(client *tfclient.AliyunClient, region, ruleId string) (int, error) {
	dataRegion, endpoint := normalizationRuleVersionDataRegion(region)
	request := map[string]interface{}{
		"RegionId":            dataRegion,
		"Lang":                "zh",
		"NormalizationRuleId": ruleId,
	}
	response, err := helper.RetryWithPolicy(context.Background(), 3*time.Minute, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("cloud-siem", "2024-12-12", "ListNormalizationRuleVersions", nil, request, false, endpoint)
	})
	if err != nil {
		return 0, err
	}
	versions, ok := response["NormalizationRuleVersions"].([]interface{})
	if !ok {
		return 0, fmt.Errorf("unexpected ListNormalizationRuleVersions response shape for $.NormalizationRuleVersions: %T", response["NormalizationRuleVersions"])
	}
	return len(versions), nil
}

func testAccNormalizationRuleVersionConfig(ruleId, lang, ids string) string {
	idsConfig := ""
	if ids != "" {
		idsConfig = fmt.Sprintf("\n  ids = %s", ids)
	}
	return fmt.Sprintf(`
data "alicloud_threat_detection_normalization_rule_version" "default" {
  normalization_rule_id = %q
  lang                  = %q%s
}
`, ruleId, lang, idsConfig)
}

func testAccNormalizationRuleVersionConfigWithoutLang(ruleId string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_normalization_rule_version" "default" {
  normalization_rule_id = %q
}
`, ruleId)
}

func testAccNormalizationRuleVersionConfigWithoutRuleId() string {
	return `
data "alicloud_threat_detection_normalization_rule_version" "default" {
  lang = "zh"
}
`
}

// testAccNormalizationRuleVersionIdsOnlyConfig configures ids without
// normalization_rule_id: the provider reads all rules and filters locally.
func testAccNormalizationRuleVersionIdsOnlyConfig(ruleId string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_normalization_rule_version" "probe" {
  normalization_rule_id = %q
  lang                  = "zh"
}

data "alicloud_threat_detection_normalization_rule_version" "default" {
  ids = [data.alicloud_threat_detection_normalization_rule_version.probe.ids.0]
}
`, ruleId)
}

// testAccNormalizationRuleVersionFilterConfig reads the versions twice: one
// unfiltered probe supplies a real version ID, and the filtered data source
// proves the client-side ids filter keeps exactly the requested version.
func testAccNormalizationRuleVersionFilterConfig(ruleId string) string {
	return fmt.Sprintf(`
data "alicloud_threat_detection_normalization_rule_version" "probe" {
  normalization_rule_id = %q
  lang                  = "zh"
}

data "alicloud_threat_detection_normalization_rule_version" "default" {
  normalization_rule_id = %q
  lang                  = "zh"
  ids                   = [data.alicloud_threat_detection_normalization_rule_version.probe.ids.0]
}
`, ruleId, ruleId)
}
