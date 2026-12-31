package ram_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ram"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Ram PasswordPolicy. >>> Resource test cases, automatically generated.
// Case  PasswordPolicy测试 9035
// lintignore: AT001
func TestAccAliCloudRamPasswordPolicy_basic9035(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_password_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRamPasswordPolicyMap9035)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamPasswordPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRamPasswordPolicyBasicDependence9035)

	var baseline *ramPasswordPolicyAccSnapshot
	var baselineClient *client.AliyunClient
	t.Cleanup(func() {
		if baseline == nil || baselineClient == nil {
			return
		}
		ramPasswordPolicyAccCleanup(t, baselineClient, baseline)
	})

	importStep := resource.TestStep{
		ResourceName:      resourceId,
		ImportState:       true,
		ImportStateVerify: true,
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			rawClient, err := ramTestClientForRegion(os.Getenv("ALICLOUD_REGION"))
			if err != nil {
				t.Fatalf("build RAM client for password policy baseline: %s", err)
			}
			aliyunClient, ok := rawClient.(*client.AliyunClient)
			if !ok {
				t.Fatalf("unexpected RAM client type %T", rawClient)
			}
			baselineClient = aliyunClient
			captured, err := ramPasswordPolicyAccCapture(baselineClient)
			if err != nil {
				t.Fatalf("capture alicloud_ram_password_policy baseline: %s", err)
			}
			baseline = captured
			log.Printf("[INFO] alicloud_ram_password_policy baseline captured: %s", ramPasswordPolicyAccSnapshotSummary(baseline))
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "8",
					"require_lowercase_characters":         "false",
					"require_numbers":                      "false",
					"max_password_age":                     "0",
					"password_reuse_prevention":            "1",
					"max_login_attemps":                    "1",
					"hard_expiry":                          "false",
					"require_uppercase_characters":         "false",
					"require_symbols":                      "false",
					"password_not_contain_user_name":       "false",
					"minimum_password_different_character": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "8",
						"require_lowercase_characters":         "false",
						"require_numbers":                      "false",
						"max_password_age":                     "0",
						"password_reuse_prevention":            "1",
						"max_login_attemps":                    "1",
						"hard_expiry":                          "false",
						"require_uppercase_characters":         "false",
						"require_symbols":                      "false",
						"password_not_contain_user_name":       "false",
						"minimum_password_different_character": "1",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "8",
					"require_lowercase_characters":         "false",
					"require_numbers":                      "false",
					"max_password_age":                     "0",
					"password_reuse_prevention":            "1",
					"max_login_attemps":                    "1",
					"hard_expiry":                          "false",
					"require_uppercase_characters":         "false",
					"require_symbols":                      "false",
					"password_not_contain_user_name":       "false",
					"minimum_password_different_character": "1",
					"initial_password_age":                 "90",
					"intercept_risk_password_on_api":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "8",
						"require_lowercase_characters":         "false",
						"require_numbers":                      "false",
						"max_password_age":                     "0",
						"password_reuse_prevention":            "1",
						"max_login_attemps":                    "1",
						"hard_expiry":                          "false",
						"require_uppercase_characters":         "false",
						"require_symbols":                      "false",
						"password_not_contain_user_name":       "false",
						"minimum_password_different_character": "1",
						"initial_password_age":                 "90",
						"intercept_risk_password_on_api":       "true",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "10",
					"require_lowercase_characters":         "true",
					"require_numbers":                      "true",
					"max_password_age":                     "99",
					"password_reuse_prevention":            "24",
					"max_login_attemps":                    "32",
					"hard_expiry":                          "true",
					"require_uppercase_characters":         "true",
					"require_symbols":                      "true",
					"password_not_contain_user_name":       "true",
					"minimum_password_different_character": "2",
					"initial_password_age":                 "30",
					"intercept_risk_password_on_api":       "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "10",
						"require_lowercase_characters":         "true",
						"require_numbers":                      "true",
						"max_password_age":                     "99",
						"password_reuse_prevention":            "24",
						"max_login_attemps":                    "32",
						"hard_expiry":                          "true",
						"require_uppercase_characters":         "true",
						"require_symbols":                      "true",
						"password_not_contain_user_name":       "true",
						"minimum_password_different_character": "2",
						"initial_password_age":                 "30",
						"intercept_risk_password_on_api":       "false",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "8",
					"require_lowercase_characters":         "false",
					"require_numbers":                      "false",
					"max_password_age":                     "0",
					"password_reuse_prevention":            "0",
					"max_login_attemps":                    "0",
					"hard_expiry":                          "false",
					"require_uppercase_characters":         "false",
					"require_symbols":                      "false",
					"password_not_contain_user_name":       "false",
					"minimum_password_different_character": "0",
					"initial_password_age":                 "0",
					"intercept_risk_password_on_api":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "8",
						"require_lowercase_characters":         "false",
						"require_numbers":                      "false",
						"max_password_age":                     "0",
						"password_reuse_prevention":            "0",
						"max_login_attemps":                    "0",
						"hard_expiry":                          "false",
						"require_uppercase_characters":         "false",
						"require_symbols":                      "false",
						"password_not_contain_user_name":       "false",
						"minimum_password_different_character": "0",
						"initial_password_age":                 "0",
						"intercept_risk_password_on_api":       "true",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "8",
					"require_lowercase_characters":         "false",
					"require_numbers":                      "false",
					"max_password_age":                     "0",
					"password_reuse_prevention":            "1",
					"max_login_attemps":                    "1",
					"hard_expiry":                          "false",
					"require_uppercase_characters":         "false",
					"require_symbols":                      "false",
					"password_not_contain_user_name":       "false",
					"minimum_password_different_character": "1",
					"initial_password_age":                 "0",
					"intercept_risk_password_on_api":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "8",
						"require_lowercase_characters":         "false",
						"require_numbers":                      "false",
						"max_password_age":                     "0",
						"password_reuse_prevention":            "1",
						"max_login_attemps":                    "1",
						"hard_expiry":                          "false",
						"require_uppercase_characters":         "false",
						"require_symbols":                      "false",
						"password_not_contain_user_name":       "false",
						"minimum_password_different_character": "1",
						"initial_password_age":                 "0",
						"intercept_risk_password_on_api":       "true",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "10",
					"require_lowercase_characters":         "true",
					"require_numbers":                      "true",
					"max_password_age":                     "99",
					"password_reuse_prevention":            "24",
					"max_login_attemps":                    "32",
					"hard_expiry":                          "true",
					"require_uppercase_characters":         "true",
					"require_symbols":                      "true",
					"password_not_contain_user_name":       "true",
					"minimum_password_different_character": "2",
					"initial_password_age":                 "90",
					"intercept_risk_password_on_api":       "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "10",
						"require_lowercase_characters":         "true",
						"require_numbers":                      "true",
						"max_password_age":                     "99",
						"password_reuse_prevention":            "24",
						"max_login_attemps":                    "32",
						"hard_expiry":                          "true",
						"require_uppercase_characters":         "true",
						"require_symbols":                      "true",
						"password_not_contain_user_name":       "true",
						"minimum_password_different_character": "2",
						"initial_password_age":                 "90",
						"intercept_risk_password_on_api":       "false",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "8",
					"require_lowercase_characters":         "false",
					"require_numbers":                      "false",
					"max_password_age":                     "0",
					"password_reuse_prevention":            "1",
					"max_login_attemps":                    "1",
					"hard_expiry":                          "false",
					"require_uppercase_characters":         "false",
					"require_symbols":                      "false",
					"password_not_contain_user_name":       "false",
					"minimum_password_different_character": "1",
					"initial_password_age":                 "90",
					"intercept_risk_password_on_api":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "8",
						"require_lowercase_characters":         "false",
						"require_numbers":                      "false",
						"max_password_age":                     "0",
						"password_reuse_prevention":            "1",
						"max_login_attemps":                    "1",
						"hard_expiry":                          "false",
						"require_uppercase_characters":         "false",
						"require_symbols":                      "false",
						"password_not_contain_user_name":       "false",
						"minimum_password_different_character": "1",
						"initial_password_age":                 "90",
						"intercept_risk_password_on_api":       "true",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "8",
					"require_lowercase_characters":         "false",
					"require_numbers":                      "false",
					"max_password_age":                     "0",
					"password_reuse_prevention":            "1",
					"max_login_attemps":                    "1",
					"hard_expiry":                          "false",
					"require_uppercase_characters":         "false",
					"require_symbols":                      "false",
					"password_not_contain_user_name":       "false",
					"minimum_password_different_character": "1",
					"initial_password_age":                 acctest.REMOVEKEY,
					"intercept_risk_password_on_api":       acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "8",
						"require_lowercase_characters":         "false",
						"require_numbers":                      "false",
						"max_password_age":                     "0",
						"password_reuse_prevention":            "1",
						"max_login_attemps":                    "1",
						"hard_expiry":                          "false",
						"require_uppercase_characters":         "false",
						"require_symbols":                      "false",
						"password_not_contain_user_name":       "false",
						"minimum_password_different_character": "1",
						"initial_password_age":                 "90",
						"intercept_risk_password_on_api":       "true",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length": "10",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"initial_password_age": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"initial_password_age": "30",
					}),
				),
			},
			importStep,
			{
				Config: testAccConfig(map[string]interface{}{
					"intercept_risk_password_on_api": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"intercept_risk_password_on_api": "false",
					}),
				),
			},
			importStep,
		},
	})
}

func TestAccAliCloudRamPasswordPolicy_createWithNewAttributes(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_password_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRamPasswordPolicyMap9035)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRamPasswordPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRamPasswordPolicyBasicDependence9035)

	var baseline *ramPasswordPolicyAccSnapshot
	var baselineClient *client.AliyunClient
	t.Cleanup(func() {
		if baseline == nil || baselineClient == nil {
			return
		}
		ramPasswordPolicyAccCleanup(t, baselineClient, baseline)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			rawClient, err := ramTestClientForRegion(os.Getenv("ALICLOUD_REGION"))
			if err != nil {
				t.Fatalf("build RAM client for password policy baseline: %s", err)
			}
			aliyunClient, ok := rawClient.(*client.AliyunClient)
			if !ok {
				t.Fatalf("unexpected RAM client type %T", rawClient)
			}
			baselineClient = aliyunClient
			captured, err := ramPasswordPolicyAccCapture(baselineClient)
			if err != nil {
				t.Fatalf("capture alicloud_ram_password_policy baseline: %s", err)
			}
			baseline = captured
			log.Printf("[INFO] alicloud_ram_password_policy baseline captured: %s", ramPasswordPolicyAccSnapshotSummary(baseline))
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"minimum_password_length":              "8",
					"require_lowercase_characters":         "false",
					"require_numbers":                      "false",
					"max_password_age":                     "0",
					"password_reuse_prevention":            "1",
					"max_login_attemps":                    "1",
					"hard_expiry":                          "false",
					"require_uppercase_characters":         "false",
					"require_symbols":                      "false",
					"password_not_contain_user_name":       "false",
					"minimum_password_different_character": "1",
					"initial_password_age":                 "30",
					"intercept_risk_password_on_api":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"minimum_password_length":              "8",
						"require_lowercase_characters":         "false",
						"require_numbers":                      "false",
						"max_password_age":                     "0",
						"password_reuse_prevention":            "1",
						"max_login_attemps":                    "1",
						"hard_expiry":                          "false",
						"require_uppercase_characters":         "false",
						"require_symbols":                      "false",
						"password_not_contain_user_name":       "false",
						"minimum_password_different_character": "1",
						"initial_password_age":                 "30",
						"intercept_risk_password_on_api":       "true",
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

var AlicloudRamPasswordPolicyMap9035 = map[string]string{}

func AlicloudRamPasswordPolicyBasicDependence9035(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Test Ram PasswordPolicy. <<< Resource test cases, automatically generated.

type ramPasswordPolicyAccSnapshot struct {
	minimumPasswordLength             int
	requireLowercaseCharacters        bool
	requireUppercaseCharacters        bool
	requireNumbers                    bool
	requireSymbols                    bool
	hardExpire                        bool
	maxLoginAttemps                   int
	passwordReusePrevention           int
	maxPasswordAge                    int
	minimumPasswordDifferentCharacter int
	passwordNotContainUserName        bool
	initialPasswordAge                int
	interceptRiskPasswordOnApi        bool
}

func ramPasswordPolicyAccSnapshotSummary(s *ramPasswordPolicyAccSnapshot) string {
	return fmt.Sprintf("InitialPasswordAge=%d InterceptRiskPasswordOnApi=%t MinimumPasswordLength=%d RequireLowercaseCharacters=%t RequireUppercaseCharacters=%t RequireNumbers=%t RequireSymbols=%t HardExpire=%t MaxLoginAttemps=%d PasswordReusePrevention=%d MaxPasswordAge=%d MinimumPasswordDifferentCharacter=%d PasswordNotContainUserName=%t",
		s.initialPasswordAge, s.interceptRiskPasswordOnApi, s.minimumPasswordLength, s.requireLowercaseCharacters,
		s.requireUppercaseCharacters, s.requireNumbers, s.requireSymbols, s.hardExpire, s.maxLoginAttemps,
		s.passwordReusePrevention, s.maxPasswordAge, s.minimumPasswordDifferentCharacter, s.passwordNotContainUserName)
}

func ramPasswordPolicyAccCapture(c *client.AliyunClient) (*ramPasswordPolicyAccSnapshot, error) {
	response, err := c.RpcPost("Ims", "2019-08-15", "GetPasswordPolicy", map[string]interface{}{}, map[string]interface{}{}, true)
	if err != nil {
		return nil, err
	}
	raw, ok := response["PasswordPolicy"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("GetPasswordPolicy response does not contain PasswordPolicy")
	}
	snapshot := &ramPasswordPolicyAccSnapshot{}
	if snapshot.minimumPasswordLength, err = ramPasswordPolicyAccInt(raw, "MinimumPasswordLength"); err != nil {
		return nil, err
	}
	if snapshot.requireLowercaseCharacters, err = ramPasswordPolicyAccBool(raw, "RequireLowercaseCharacters"); err != nil {
		return nil, err
	}
	if snapshot.requireUppercaseCharacters, err = ramPasswordPolicyAccBool(raw, "RequireUppercaseCharacters"); err != nil {
		return nil, err
	}
	if snapshot.requireNumbers, err = ramPasswordPolicyAccBool(raw, "RequireNumbers"); err != nil {
		return nil, err
	}
	if snapshot.requireSymbols, err = ramPasswordPolicyAccBool(raw, "RequireSymbols"); err != nil {
		return nil, err
	}
	if snapshot.hardExpire, err = ramPasswordPolicyAccBool(raw, "HardExpire"); err != nil {
		return nil, err
	}
	if snapshot.maxLoginAttemps, err = ramPasswordPolicyAccInt(raw, "MaxLoginAttemps"); err != nil {
		return nil, err
	}
	if snapshot.passwordReusePrevention, err = ramPasswordPolicyAccInt(raw, "PasswordReusePrevention"); err != nil {
		return nil, err
	}
	if snapshot.maxPasswordAge, err = ramPasswordPolicyAccInt(raw, "MaxPasswordAge"); err != nil {
		return nil, err
	}
	if snapshot.minimumPasswordDifferentCharacter, err = ramPasswordPolicyAccInt(raw, "MinimumPasswordDifferentCharacter"); err != nil {
		return nil, err
	}
	if snapshot.passwordNotContainUserName, err = ramPasswordPolicyAccBool(raw, "PasswordNotContainUserName"); err != nil {
		return nil, err
	}
	if snapshot.initialPasswordAge, err = ramPasswordPolicyAccInt(raw, "InitialPasswordAge"); err != nil {
		return nil, err
	}
	if snapshot.interceptRiskPasswordOnApi, err = ramPasswordPolicyAccBool(raw, "InterceptRiskPasswordOnApi"); err != nil {
		return nil, err
	}
	return snapshot, nil
}

func ramPasswordPolicyAccRestore(c *client.AliyunClient, baseline *ramPasswordPolicyAccSnapshot) error {
	request := map[string]interface{}{
		"MinimumPasswordLength":             baseline.minimumPasswordLength,
		"RequireLowercaseCharacters":        baseline.requireLowercaseCharacters,
		"RequireUppercaseCharacters":        baseline.requireUppercaseCharacters,
		"RequireNumbers":                    baseline.requireNumbers,
		"RequireSymbols":                    baseline.requireSymbols,
		"HardExpire":                        baseline.hardExpire,
		"MaxLoginAttemps":                   baseline.maxLoginAttemps,
		"PasswordReusePrevention":           baseline.passwordReusePrevention,
		"MaxPasswordAge":                    baseline.maxPasswordAge,
		"MinimumPasswordDifferentCharacter": baseline.minimumPasswordDifferentCharacter,
		"PasswordNotContainUserName":        baseline.passwordNotContainUserName,
		"InitialPasswordAge":                baseline.initialPasswordAge,
		"InterceptRiskPasswordOnApi":        baseline.interceptRiskPasswordOnApi,
	}
	_, err := c.RpcPost("Ims", "2019-08-15", "SetPasswordPolicy", map[string]interface{}{}, request, true)
	return err
}

func ramPasswordPolicyAccCleanup(t *testing.T, c *client.AliyunClient, baseline *ramPasswordPolicyAccSnapshot) {
	beforeRestore, observationErr := ramPasswordPolicyAccCapture(c)
	if observationErr != nil {
		t.Logf("[WARN] alicloud_ram_password_policy capture state before restore failed (continuing restore): %s", observationErr)
	} else {
		log.Printf("[INFO] alicloud_ram_password_policy state before restore: %s", ramPasswordPolicyAccSnapshotSummary(beforeRestore))
	}
	if err := ramPasswordPolicyAccRestore(c, baseline); err != nil {
		t.Errorf("restore alicloud_ram_password_policy baseline: %s", err)
		return
	}
	restored, err := ramPasswordPolicyAccCapture(c)
	if err != nil {
		t.Errorf("read back alicloud_ram_password_policy after restore: %s", err)
		return
	}
	if *restored != *baseline {
		t.Errorf("alicloud_ram_password_policy restore mismatch: baseline=%s restored=%s", ramPasswordPolicyAccSnapshotSummary(baseline), ramPasswordPolicyAccSnapshotSummary(restored))
		return
	}
	log.Printf("[INFO] alicloud_ram_password_policy baseline restored and verified: %s", ramPasswordPolicyAccSnapshotSummary(restored))
}

func ramPasswordPolicyAccInt(raw map[string]interface{}, key string) (int, error) {
	value, ok := raw[key]
	if !ok || value == nil {
		return 0, fmt.Errorf("GetPasswordPolicy response missing %s", key)
	}
	if text, isString := value.(string); isString && text == "" {
		return 0, fmt.Errorf("GetPasswordPolicy %s is empty string", key)
	}
	switch typed := value.(type) {
	case float64:
		if float64(int(typed)) != typed {
			return 0, fmt.Errorf("GetPasswordPolicy %s is not an integer: %v", key, typed)
		}
	case float32:
		if float32(int(typed)) != typed {
			return 0, fmt.Errorf("GetPasswordPolicy %s is not an integer: %v", key, typed)
		}
	}
	parsed, err := convert.FormatInt(value)
	if err != nil {
		return 0, fmt.Errorf("GetPasswordPolicy %s conversion failed: %w", key, err)
	}
	return parsed, nil
}

func ramPasswordPolicyAccBool(raw map[string]interface{}, key string) (bool, error) {
	value, ok := raw[key]
	if !ok || value == nil {
		return false, fmt.Errorf("GetPasswordPolicy response missing %s", key)
	}
	if text, isString := value.(string); isString && text == "" {
		return false, fmt.Errorf("GetPasswordPolicy %s is empty string", key)
	}
	parsed, err := convert.FormatBool(value)
	if err != nil {
		return false, fmt.Errorf("GetPasswordPolicy %s conversion failed: %w", key, err)
	}
	return parsed, nil
}

type ramPasswordPolicyUnitMock struct {
	mu          sync.Mutex
	policy      map[string]interface{}
	setForms    []map[string][]string
	getCount    int
	getFailures int
	failureCode string
	failureText string
	afterSet    func(policy map[string]interface{})
}

func (m *ramPasswordPolicyUnitMock) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t.Helper()
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %v", err)
			return
		}
		switch r.Form.Get("Action") {
		case "SetPasswordPolicy":
			form := ramPasswordPolicyUnitFormCopy(r.Form)
			m.mu.Lock()
			m.setForms = append(m.setForms, form)
			for _, key := range ramPasswordPolicyUnitIntParams {
				if values, ok := form[key]; ok {
					parsed, err := strconv.Atoi(values[0])
					if err != nil {
						t.Errorf("parse SetPasswordPolicy %s: %v", key, err)
						continue
					}
					m.policy[key] = parsed
				}
			}
			for _, key := range ramPasswordPolicyUnitBoolParams {
				if values, ok := form[key]; ok {
					parsed, err := strconv.ParseBool(values[0])
					if err != nil {
						t.Errorf("parse SetPasswordPolicy %s: %v", key, err)
						continue
					}
					m.policy[key] = parsed
				}
			}
			if m.afterSet != nil {
				m.afterSet(m.policy)
			}
			m.mu.Unlock()
			ramPasswordPolicyUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{"RequestId": "mock"})
		case "GetPasswordPolicy":
			m.mu.Lock()
			m.getCount++
			if m.getFailures > 0 {
				m.getFailures--
				code := m.failureCode
				if code == "" {
					code = "MockObservationFailure"
				}
				m.mu.Unlock()
				ramPasswordPolicyUnitWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": code, "Message": m.failureText})
				return
			}
			body := ramPasswordPolicyUnitPolicyCopy(m.policy)
			m.mu.Unlock()
			ramPasswordPolicyUnitWriteJSON(t, w, http.StatusOK, map[string]interface{}{
				"RequestId":      "mock",
				"PasswordPolicy": body,
			})
		default:
			t.Errorf("unexpected RPC action: %s", r.Form.Get("Action"))
			ramPasswordPolicyUnitWriteJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}
}

func (m *ramPasswordPolicyUnitMock) recordedSetForms() []map[string][]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	forms := make([]map[string][]string, len(m.setForms))
	copy(forms, m.setForms)
	return forms
}

func (m *ramPasswordPolicyUnitMock) recordedGetCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getCount
}

var ramPasswordPolicyUnitIntParams = []string{
	"InitialPasswordAge",
	"MinimumPasswordLength",
	"MaxLoginAttemps",
	"PasswordReusePrevention",
	"MaxPasswordAge",
	"MinimumPasswordDifferentCharacter",
}

var ramPasswordPolicyUnitBoolParams = []string{
	"InterceptRiskPasswordOnApi",
	"RequireLowercaseCharacters",
	"RequireUppercaseCharacters",
	"RequireNumbers",
	"RequireSymbols",
	"HardExpire",
	"PasswordNotContainUserName",
}

func TestUnitAliCloudRamPasswordPolicyOptionalZeroValueRequests(t *testing.T) {
	t.Run("create omits both unconfigured arguments and reads server state", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
			"InitialPasswordAge":         77,
			"InterceptRiskPasswordOnApi": true,
		})}
		aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
		res := ramPasswordPolicyUnitResource(t)
		config := ramPasswordPolicyUnitBaseConfig()
		state := ramPasswordPolicyUnitCreate(t, res, aliyunClient, config)

		forms := mock.recordedSetForms()
		if len(forms) != 1 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 1", len(forms))
		}
		if _, present := forms[0]["InitialPasswordAge"]; present {
			t.Fatalf("Create InitialPasswordAge = %q, want omitted", forms[0]["InitialPasswordAge"])
		}
		if _, present := forms[0]["InterceptRiskPasswordOnApi"]; present {
			t.Fatalf("Create InterceptRiskPasswordOnApi = %q, want omitted", forms[0]["InterceptRiskPasswordOnApi"])
		}
		if mock.recordedGetCount() == 0 {
			t.Fatal("Create did not call GetPasswordPolicy")
		}
		if got := state.Attributes["initial_password_age"]; got != "77" {
			t.Fatalf("State initial_password_age = %q, want server value 77", got)
		}
		if got := state.Attributes["intercept_risk_password_on_api"]; got != "true" {
			t.Fatalf("State intercept_risk_password_on_api = %q, want server value true", got)
		}
	})

	t.Run("create sends explicit zero values and populates state from the response", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{
			policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
				"InitialPasswordAge":         77,
				"InterceptRiskPasswordOnApi": true,
			}),
			afterSet: func(policy map[string]interface{}) {
				policy["InitialPasswordAge"] = 44
				policy["InterceptRiskPasswordOnApi"] = true
			},
		}
		aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
		res := ramPasswordPolicyUnitResource(t)
		config := ramPasswordPolicyUnitBaseConfig()
		config["initial_password_age"] = 0
		config["intercept_risk_password_on_api"] = false
		state := ramPasswordPolicyUnitCreate(t, res, aliyunClient, config)

		forms := mock.recordedSetForms()
		if len(forms) != 1 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 1", len(forms))
		}
		if values := forms[0]["InitialPasswordAge"]; len(values) != 1 || values[0] != "0" {
			t.Fatalf("Create InitialPasswordAge = %q, want explicit 0", values)
		}
		if values := forms[0]["InterceptRiskPasswordOnApi"]; len(values) != 1 || values[0] != "false" {
			t.Fatalf("Create InterceptRiskPasswordOnApi = %q, want explicit false", values)
		}
		if mock.recordedGetCount() == 0 {
			t.Fatal("Create did not call GetPasswordPolicy")
		}
		if got := state.Attributes["initial_password_age"]; got != "44" {
			t.Fatalf("State initial_password_age = %q, want response value 44", got)
		}
		if got := state.Attributes["intercept_risk_password_on_api"]; got != "true" {
			t.Fatalf("State intercept_risk_password_on_api = %q, want response value true", got)
		}
	})

	t.Run("create sends non-zero configuration values", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{
			policy: ramPasswordPolicyUnitPolicy(nil),
			afterSet: func(policy map[string]interface{}) {
				policy["InitialPasswordAge"] = 31
				policy["InterceptRiskPasswordOnApi"] = false
			},
		}
		aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
		res := ramPasswordPolicyUnitResource(t)
		config := ramPasswordPolicyUnitBaseConfig()
		config["initial_password_age"] = 30
		config["intercept_risk_password_on_api"] = true
		state := ramPasswordPolicyUnitCreate(t, res, aliyunClient, config)

		forms := mock.recordedSetForms()
		if len(forms) != 1 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 1", len(forms))
		}
		if values := forms[0]["InitialPasswordAge"]; len(values) != 1 || values[0] != "30" {
			t.Fatalf("Create InitialPasswordAge = %q, want 30", values)
		}
		if values := forms[0]["InterceptRiskPasswordOnApi"]; len(values) != 1 || values[0] != "true" {
			t.Fatalf("Create InterceptRiskPasswordOnApi = %q, want true", values)
		}
		if got := state.Attributes["initial_password_age"]; got != "31" {
			t.Fatalf("State initial_password_age = %q, want response value 31", got)
		}
		if got := state.Attributes["intercept_risk_password_on_api"]; got != "false" {
			t.Fatalf("State intercept_risk_password_on_api = %q, want response value false", got)
		}
	})

	t.Run("update of an unrelated field omits arguments that were never configured", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
			"InitialPasswordAge":         77,
			"InterceptRiskPasswordOnApi": true,
		})}
		aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
		res := ramPasswordPolicyUnitResource(t)
		oldConfig := ramPasswordPolicyUnitBaseConfig()
		oldAttrs := ramPasswordPolicyUnitBaseConfig()
		oldAttrs["initial_password_age"] = 77
		oldAttrs["intercept_risk_password_on_api"] = true
		oldState := ramPasswordPolicyUnitState(t, res, oldAttrs, oldConfig, "1234567890")
		newConfig := ramPasswordPolicyUnitBaseConfig()
		newConfig["password_reuse_prevention"] = 2
		state := ramPasswordPolicyUnitUpdate(t, res, aliyunClient, oldState, newConfig)

		forms := mock.recordedSetForms()
		if len(forms) != 1 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 1", len(forms))
		}
		if _, present := forms[0]["InitialPasswordAge"]; present {
			t.Fatalf("Update InitialPasswordAge = %q, want omitted", forms[0]["InitialPasswordAge"])
		}
		if _, present := forms[0]["InterceptRiskPasswordOnApi"]; present {
			t.Fatalf("Update InterceptRiskPasswordOnApi = %q, want omitted", forms[0]["InterceptRiskPasswordOnApi"])
		}
		if values := forms[0]["PasswordReusePrevention"]; len(values) != 1 || values[0] != "2" {
			t.Fatalf("Update PasswordReusePrevention = %q, want 2", values)
		}
		if got := state.Attributes["initial_password_age"]; got != "77" {
			t.Fatalf("State initial_password_age = %q, want preserved 77", got)
		}
		if got := state.Attributes["intercept_risk_password_on_api"]; got != "true" {
			t.Fatalf("State intercept_risk_password_on_api = %q, want preserved true", got)
		}
	})

	t.Run("removing configured arguments plans no update", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
			"InitialPasswordAge":         90,
			"InterceptRiskPasswordOnApi": true,
		})}
		res := ramPasswordPolicyUnitResource(t)
		oldConfig := ramPasswordPolicyUnitBaseConfig()
		oldConfig["initial_password_age"] = 90
		oldConfig["intercept_risk_password_on_api"] = true
		oldAttrs := ramPasswordPolicyUnitBaseConfig()
		oldAttrs["initial_password_age"] = 90
		oldAttrs["intercept_risk_password_on_api"] = true
		oldState := ramPasswordPolicyUnitState(t, res, oldAttrs, oldConfig, "1234567890")
		newConfig := ramPasswordPolicyUnitBaseConfig()
		diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("removing configured arguments planned changes: %v", diff.Attributes)
		}
		if forms := mock.recordedSetForms(); len(forms) != 0 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 0 after removing configured arguments", len(forms))
		}
	})

	t.Run("unrelated update after removal omits the removed arguments", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
			"InitialPasswordAge":         90,
			"InterceptRiskPasswordOnApi": true,
		})}
		aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
		res := ramPasswordPolicyUnitResource(t)
		oldConfig := ramPasswordPolicyUnitBaseConfig()
		oldConfig["initial_password_age"] = 90
		oldConfig["intercept_risk_password_on_api"] = true
		oldAttrs := ramPasswordPolicyUnitBaseConfig()
		oldAttrs["initial_password_age"] = 90
		oldAttrs["intercept_risk_password_on_api"] = true
		oldState := ramPasswordPolicyUnitState(t, res, oldAttrs, oldConfig, "1234567890")
		newConfig := ramPasswordPolicyUnitBaseConfig()
		newConfig["max_password_age"] = 5
		state := ramPasswordPolicyUnitUpdate(t, res, aliyunClient, oldState, newConfig)

		forms := mock.recordedSetForms()
		if len(forms) != 1 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 1", len(forms))
		}
		if _, present := forms[0]["InitialPasswordAge"]; present {
			t.Fatalf("Update InitialPasswordAge = %q, want omitted after removal", forms[0]["InitialPasswordAge"])
		}
		if _, present := forms[0]["InterceptRiskPasswordOnApi"]; present {
			t.Fatalf("Update InterceptRiskPasswordOnApi = %q, want omitted after removal", forms[0]["InterceptRiskPasswordOnApi"])
		}
		if values := forms[0]["MaxPasswordAge"]; len(values) != 1 || values[0] != "5" {
			t.Fatalf("Update MaxPasswordAge = %q, want 5", values)
		}
		if got := state.Attributes["initial_password_age"]; got != "90" {
			t.Fatalf("State initial_password_age = %q, want preserved 90", got)
		}
		if got := state.Attributes["intercept_risk_password_on_api"]; got != "true" {
			t.Fatalf("State intercept_risk_password_on_api = %q, want preserved true", got)
		}
	})

	t.Run("explicit zero and false close previously enabled arguments", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{
			policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
				"InitialPasswordAge":         90,
				"InterceptRiskPasswordOnApi": true,
			}),
			afterSet: func(policy map[string]interface{}) {
				policy["InitialPasswordAge"] = 45
				policy["InterceptRiskPasswordOnApi"] = true
			},
		}
		aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
		res := ramPasswordPolicyUnitResource(t)
		oldConfig := ramPasswordPolicyUnitBaseConfig()
		oldConfig["initial_password_age"] = 90
		oldConfig["intercept_risk_password_on_api"] = true
		oldAttrs := ramPasswordPolicyUnitBaseConfig()
		oldAttrs["initial_password_age"] = 90
		oldAttrs["intercept_risk_password_on_api"] = true
		oldState := ramPasswordPolicyUnitState(t, res, oldAttrs, oldConfig, "1234567890")
		newConfig := ramPasswordPolicyUnitBaseConfig()
		newConfig["initial_password_age"] = 0
		newConfig["intercept_risk_password_on_api"] = false
		state := ramPasswordPolicyUnitUpdate(t, res, aliyunClient, oldState, newConfig)

		forms := mock.recordedSetForms()
		if len(forms) != 1 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 1", len(forms))
		}
		if values := forms[0]["InitialPasswordAge"]; len(values) != 1 || values[0] != "0" {
			t.Fatalf("Update InitialPasswordAge = %q, want explicit 0", values)
		}
		if values := forms[0]["InterceptRiskPasswordOnApi"]; len(values) != 1 || values[0] != "false" {
			t.Fatalf("Update InterceptRiskPasswordOnApi = %q, want explicit false", values)
		}
		if got := state.Attributes["initial_password_age"]; got != "45" {
			t.Fatalf("State initial_password_age = %q, want response value 45", got)
		}
		if got := state.Attributes["intercept_risk_password_on_api"]; got != "true" {
			t.Fatalf("State intercept_risk_password_on_api = %q, want response value true", got)
		}
	})

	t.Run("update sends changed non-zero configuration values", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{
			policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
				"InitialPasswordAge":         90,
				"InterceptRiskPasswordOnApi": false,
			}),
			afterSet: func(policy map[string]interface{}) {
				policy["InitialPasswordAge"] = 31
				policy["InterceptRiskPasswordOnApi"] = false
			},
		}
		aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
		res := ramPasswordPolicyUnitResource(t)
		oldConfig := ramPasswordPolicyUnitBaseConfig()
		oldConfig["initial_password_age"] = 90
		oldConfig["intercept_risk_password_on_api"] = false
		oldAttrs := ramPasswordPolicyUnitBaseConfig()
		oldAttrs["initial_password_age"] = 90
		oldAttrs["intercept_risk_password_on_api"] = false
		oldState := ramPasswordPolicyUnitState(t, res, oldAttrs, oldConfig, "1234567890")
		newConfig := ramPasswordPolicyUnitBaseConfig()
		newConfig["initial_password_age"] = 30
		newConfig["intercept_risk_password_on_api"] = true
		state := ramPasswordPolicyUnitUpdate(t, res, aliyunClient, oldState, newConfig)

		forms := mock.recordedSetForms()
		if len(forms) != 1 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 1", len(forms))
		}
		if values := forms[0]["InitialPasswordAge"]; len(values) != 1 || values[0] != "30" {
			t.Fatalf("Update InitialPasswordAge = %q, want 30", values)
		}
		if values := forms[0]["InterceptRiskPasswordOnApi"]; len(values) != 1 || values[0] != "true" {
			t.Fatalf("Update InterceptRiskPasswordOnApi = %q, want true", values)
		}
		if got := state.Attributes["initial_password_age"]; got != "31" {
			t.Fatalf("State initial_password_age = %q, want response value 31", got)
		}
		if got := state.Attributes["intercept_risk_password_on_api"]; got != "false" {
			t.Fatalf("State intercept_risk_password_on_api = %q, want response value false", got)
		}
	})

	t.Run("unrelated update keeps initial_password_age omitted", func(t *testing.T) {
		mock := &ramPasswordPolicyUnitMock{policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
			"InitialPasswordAge":         90,
			"InterceptRiskPasswordOnApi": false,
		})}
		aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
		res := ramPasswordPolicyUnitResource(t)
		oldConfig := ramPasswordPolicyUnitBaseConfig()
		oldConfig["intercept_risk_password_on_api"] = false
		oldAttrs := ramPasswordPolicyUnitBaseConfig()
		oldAttrs["initial_password_age"] = 90
		oldAttrs["intercept_risk_password_on_api"] = false
		oldState := ramPasswordPolicyUnitState(t, res, oldAttrs, oldConfig, "1234567890")
		newConfig := ramPasswordPolicyUnitBaseConfig()
		newConfig["intercept_risk_password_on_api"] = false
		newConfig["max_login_attemps"] = 2
		state := ramPasswordPolicyUnitUpdate(t, res, aliyunClient, oldState, newConfig)

		forms := mock.recordedSetForms()
		if len(forms) != 1 {
			t.Fatalf("SetPasswordPolicy calls = %d, want 1", len(forms))
		}
		if _, present := forms[0]["InitialPasswordAge"]; present {
			t.Fatalf("Update InitialPasswordAge = %q, want omitted", forms[0]["InitialPasswordAge"])
		}
		if _, present := forms[0]["InterceptRiskPasswordOnApi"]; present {
			t.Fatalf("Update InterceptRiskPasswordOnApi = %q, want omitted", forms[0]["InterceptRiskPasswordOnApi"])
		}
		if values := forms[0]["MaxLoginAttemps"]; len(values) != 1 || values[0] != "2" {
			t.Fatalf("Update MaxLoginAttemps = %q, want 2", values)
		}
		if got := state.Attributes["initial_password_age"]; got != "90" {
			t.Fatalf("State initial_password_age = %q, want preserved 90", got)
		}
		if got := state.Attributes["intercept_risk_password_on_api"]; got != "false" {
			t.Fatalf("State intercept_risk_password_on_api = %q, want preserved false", got)
		}
	})
}

func ramPasswordPolicyUnitBaseConfig() map[string]interface{} {
	return map[string]interface{}{
		"minimum_password_length":              8,
		"require_lowercase_characters":         false,
		"require_numbers":                      false,
		"max_password_age":                     0,
		"password_reuse_prevention":            1,
		"max_login_attemps":                    1,
		"hard_expiry":                          false,
		"require_uppercase_characters":         false,
		"require_symbols":                      false,
		"password_not_contain_user_name":       false,
		"minimum_password_different_character": 1,
	}
}

func ramPasswordPolicyUnitPolicy(overrides map[string]interface{}) map[string]interface{} {
	policy := map[string]interface{}{
		"MinimumPasswordLength":             8,
		"RequireLowercaseCharacters":        false,
		"RequireUppercaseCharacters":        false,
		"RequireNumbers":                    false,
		"RequireSymbols":                    false,
		"HardExpire":                        false,
		"MaxLoginAttemps":                   1,
		"PasswordReusePrevention":           1,
		"MaxPasswordAge":                    0,
		"MinimumPasswordDifferentCharacter": 1,
		"PasswordNotContainUserName":        false,
		"InitialPasswordAge":                14,
		"InterceptRiskPasswordOnApi":        false,
	}
	for key, value := range overrides {
		policy[key] = value
	}
	return policy
}

func ramPasswordPolicyUnitPolicyCopy(source map[string]interface{}) map[string]interface{} {
	copied := make(map[string]interface{}, len(source))
	for key, value := range source {
		copied[key] = value
	}
	return copied
}

func ramPasswordPolicyUnitResource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, registered := range ram.ServicePackage().SDKResources {
		if registered.TypeName == "alicloud_ram_password_policy" {
			return registered.Factory()
		}
	}
	t.Fatal("alicloud_ram_password_policy is not registered")
	return nil
}

func ramPasswordPolicyUnitCreate(t *testing.T, r *schema.Resource, c *client.AliyunClient, config map[string]interface{}) *sdktf.InstanceState {
	t.Helper()
	diff, err := r.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("Create diff is empty")
	}
	diff.RawConfig = ramPasswordPolicyUnitRawConfigValue(r, config)
	state, diags := r.Apply(context.Background(), nil, diff, c)
	if diags.HasError() {
		t.Fatalf("Create diagnostics = %v", diags)
	}
	return state
}

func ramPasswordPolicyUnitUpdate(t *testing.T, r *schema.Resource, c *client.AliyunClient, oldState *sdktf.InstanceState, config map[string]interface{}) *sdktf.InstanceState {
	t.Helper()
	diff, err := r.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("Update diff is empty")
	}
	diff.RawConfig = ramPasswordPolicyUnitRawConfigValue(r, config)
	state, diags := r.Apply(context.Background(), oldState, diff, c)
	if diags.HasError() {
		t.Fatalf("Update diagnostics = %v", diags)
	}
	return state
}

func ramPasswordPolicyUnitState(t *testing.T, r *schema.Resource, attrs map[string]interface{}, rawConfig map[string]interface{}, id string) *sdktf.InstanceState {
	t.Helper()
	data := schema.TestResourceDataRaw(t, r.Schema, attrs)
	data.SetId(id)
	state := data.State()
	state.RawConfig = ramPasswordPolicyUnitRawConfigValue(r, rawConfig)
	state.RawState = ramPasswordPolicyUnitRawStateValue(r, attrs, id)
	return state
}

func ramPasswordPolicyUnitRawConfigValue(r *schema.Resource, config map[string]interface{}) cty.Value {
	return cty.ObjectVal(ramPasswordPolicyUnitValues(r, config))
}

func ramPasswordPolicyUnitRawStateValue(r *schema.Resource, attrs map[string]interface{}, id string) cty.Value {
	values := ramPasswordPolicyUnitValues(r, attrs)
	values["id"] = cty.StringVal(id)
	return cty.ObjectVal(values)
}

func ramPasswordPolicyUnitValues(r *schema.Resource, config map[string]interface{}) map[string]cty.Value {
	implied := r.CoreConfigSchema().ImpliedType()
	values := make(map[string]cty.Value)
	for name, attrType := range implied.AttributeTypes() {
		raw, ok := config[name]
		switch {
		case !ok:
			values[name] = cty.NullVal(attrType)
		case attrType.Equals(cty.String):
			values[name] = cty.StringVal(raw.(string))
		case attrType.Equals(cty.Bool):
			values[name] = cty.BoolVal(raw.(bool))
		case attrType.Equals(cty.Number):
			values[name] = cty.NumberIntVal(int64(raw.(int)))
		default:
			values[name] = cty.NullVal(attrType)
		}
	}
	return values
}

func ramPasswordPolicyUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	staticCredential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("ims", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	aliyunClient, err := client.NewClient(&config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountId: "1234567890", AccountType: "ResourceOwner", Protocol: "HTTP",
		SkipRegionValidation: true, Endpoints: endpoints, SignVersion: &sync.Map{},
		ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	return aliyunClient
}

func ramPasswordPolicyUnitWriteJSON(t *testing.T, w http.ResponseWriter, status int, response map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		t.Errorf("write RPC response: %v", err)
	}
}

func ramPasswordPolicyUnitFormCopy(form map[string][]string) map[string][]string {
	copied := make(map[string][]string, len(form))
	for key, values := range form {
		copied[key] = append([]string(nil), values...)
	}
	return copied
}

func TestUnitAliCloudRamPasswordPolicyAccConversion(t *testing.T) {
	if got, err := ramPasswordPolicyAccInt(map[string]interface{}{"InitialPasswordAge": 30.0}, "InitialPasswordAge"); err != nil || got != 30 {
		t.Fatalf("float64 integer conversion = %d, %v, want 30, nil", got, err)
	}
	if got, err := ramPasswordPolicyAccInt(map[string]interface{}{"InitialPasswordAge": json.Number("30")}, "InitialPasswordAge"); err != nil || got != 30 {
		t.Fatalf("json.Number conversion = %d, %v, want 30, nil", got, err)
	}
	if got, err := ramPasswordPolicyAccInt(map[string]interface{}{"InitialPasswordAge": "30"}, "InitialPasswordAge"); err != nil || got != 30 {
		t.Fatalf("string conversion = %d, %v, want 30, nil", got, err)
	}
	if _, err := ramPasswordPolicyAccInt(map[string]interface{}{}, "InitialPasswordAge"); err == nil {
		t.Fatal("missing key must fail")
	}
	if _, err := ramPasswordPolicyAccInt(map[string]interface{}{"InitialPasswordAge": nil}, "InitialPasswordAge"); err == nil {
		t.Fatal("nil value must fail")
	}
	if _, err := ramPasswordPolicyAccInt(map[string]interface{}{"InitialPasswordAge": ""}, "InitialPasswordAge"); err == nil {
		t.Fatal("empty string must fail")
	}
	if _, err := ramPasswordPolicyAccInt(map[string]interface{}{"InitialPasswordAge": 30.5}, "InitialPasswordAge"); err == nil {
		t.Fatal("non-integer float64 must fail")
	}
	if _, err := ramPasswordPolicyAccInt(map[string]interface{}{"InitialPasswordAge": float32(30.5)}, "InitialPasswordAge"); err == nil {
		t.Fatal("non-integer float32 must fail")
	}
	if _, err := ramPasswordPolicyAccInt(map[string]interface{}{"InitialPasswordAge": "not-a-number"}, "InitialPasswordAge"); err == nil {
		t.Fatal("invalid numeric string must fail")
	}
	if got, err := ramPasswordPolicyAccBool(map[string]interface{}{"InterceptRiskPasswordOnApi": "true"}, "InterceptRiskPasswordOnApi"); err != nil || !got {
		t.Fatalf("string bool conversion = %t, %v, want true, nil", got, err)
	}
	if _, err := ramPasswordPolicyAccBool(map[string]interface{}{"InterceptRiskPasswordOnApi": nil}, "InterceptRiskPasswordOnApi"); err == nil {
		t.Fatal("nil bool value must fail")
	}
	if _, err := ramPasswordPolicyAccBool(map[string]interface{}{"InterceptRiskPasswordOnApi": ""}, "InterceptRiskPasswordOnApi"); err == nil {
		t.Fatal("empty bool string must fail")
	}
}

func TestUnitAliCloudRamPasswordPolicyBaselineRestoreObservationFailure(t *testing.T) {
	mock := &ramPasswordPolicyUnitMock{policy: ramPasswordPolicyUnitPolicy(map[string]interface{}{
		"MinimumPasswordLength":             12,
		"RequireLowercaseCharacters":        true,
		"RequireUppercaseCharacters":        true,
		"RequireNumbers":                    true,
		"RequireSymbols":                    true,
		"MaxLoginAttemps":                   5,
		"PasswordReusePrevention":           0,
		"MinimumPasswordDifferentCharacter": 1,
		"InitialPasswordAge":                90,
		"InterceptRiskPasswordOnApi":        true,
	})}
	aliyunClient := ramPasswordPolicyUnitClient(t, mock.handler(t))
	baseline, err := ramPasswordPolicyAccCapture(aliyunClient)
	if err != nil {
		t.Fatalf("capture baseline: %v", err)
	}
	mock.policy = ramPasswordPolicyUnitPolicy(map[string]interface{}{
		"MinimumPasswordLength":             10,
		"InitialPasswordAge":                30,
		"InterceptRiskPasswordOnApi":        false,
		"MaxLoginAttemps":                   1,
		"PasswordReusePrevention":           1,
		"MinimumPasswordDifferentCharacter": 1,
	})
	mock.getFailures = 1
	ramPasswordPolicyAccCleanup(t, aliyunClient, baseline)

	if forms := mock.recordedSetForms(); len(forms) != 1 {
		t.Fatalf("SetPasswordPolicy restore calls = %d, want 1 even after observation failure", len(forms))
	}
	if got := mock.recordedGetCount(); got != 3 {
		t.Fatalf("GetPasswordPolicy calls = %d, want baseline capture + failed observation + restore readback = 3", got)
	}
	restored, err := ramPasswordPolicyAccCapture(aliyunClient)
	if err != nil {
		t.Fatalf("capture restored policy: %v", err)
	}
	if *restored != *baseline {
		t.Fatalf("restored policy mismatch: baseline=%s restored=%s", ramPasswordPolicyAccSnapshotSummary(baseline), ramPasswordPolicyAccSnapshotSummary(restored))
	}
}
