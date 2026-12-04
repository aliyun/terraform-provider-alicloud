package ram_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudRamAccountAccessKeyPolicy_basic0(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_ram_account_access_key_policy.default"
	var policyBeforeImport string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRamAccountAccessKeyPolicyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudRamAccountAccessKeyPolicyConfig("Active", `"0.0.0.0/0", "::/0"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					testAccCheckAccountAccessKeyPolicyDocument(resourceId, "Active", []string{"0.0.0.0/0", "::/0"}),
					testAccCaptureAccountAccessKeyPolicy(resourceId, &policyBeforeImport),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"access_key_policy"},
				ImportStateCheck:        testAccCheckAccountAccessKeyPolicyImport(&policyBeforeImport),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					rs, ok := state.RootModule().Resources[resourceId]
					if !ok || rs.Primary == nil || rs.Primary.ID == "" {
						return "", fmt.Errorf("resource %s has no account ID in state", resourceId)
					}
					return rs.Primary.ID + "-invalid", nil
				},
				ExpectError: regexp.MustCompile(`(?s)does not match\s+the provider account`),
			},
			{
				Config: testAccAliCloudRamAccountAccessKeyPolicyConfig("Inactive", `"0.0.0.0/0", "::/0"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAccountAccessKeyPolicyDocument(resourceId, "Inactive", []string{"0.0.0.0/0", "::/0"}),
					testAccCaptureAccountAccessKeyPolicy(resourceId, &policyBeforeImport),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"access_key_policy"},
				ImportStateCheck:        testAccCheckAccountAccessKeyPolicyImport(&policyBeforeImport),
			},
			{
				Config: testAccAliCloudRamAccountAccessKeyPolicyConfig("Inactive", `"10.0.0.0/8"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAccountAccessKeyPolicyDocument(resourceId, "Inactive", []string{"10.0.0.0/8"}),
					testAccCaptureAccountAccessKeyPolicy(resourceId, &policyBeforeImport),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"access_key_policy"},
				ImportStateCheck:        testAccCheckAccountAccessKeyPolicyImport(&policyBeforeImport),
			},
		},
	})
}

func testAccAliCloudRamAccountAccessKeyPolicyConfig(status, classicIPList string) string {
	return fmt.Sprintf(`
resource "alicloud_ram_account_access_key_policy" "default" {
  access_key_policy = jsonencode({
    Version = 1
    Status  = %q
    Statements = [
      {
        Type   = "ClassicWhiteList"
        IPList = [%s]
      },
      {
        Type   = "VPCWhiteList"
        Value  = "AllowAllVPC"
        IPList = ["0.0.0.0/0", "::/0"]
      },
    ]
  })
}
`, status, classicIPList)
}

func testAccCheckAccountAccessKeyPolicyDocument(resourceId, status string, classicIPs []string) resource.TestCheckFunc {
	expectedIPs := append([]string(nil), classicIPs...)
	sort.Strings(expectedIPs)
	return resource.TestCheckResourceAttrWith(resourceId, "access_key_policy", func(value string) error {
		var document map[string]interface{}
		if err := json.Unmarshal([]byte(value), &document); err != nil {
			return fmt.Errorf("access_key_policy is not valid JSON: %w", err)
		}
		if got := document["Status"]; got != status {
			return fmt.Errorf("access_key_policy Status = %v, want %q", got, status)
		}
		statements, ok := document["Statements"].([]interface{})
		if !ok {
			return fmt.Errorf("access_key_policy has no Statements array")
		}
		for _, rawStatement := range statements {
			statement, ok := rawStatement.(map[string]interface{})
			if !ok || statement["Type"] != "ClassicWhiteList" {
				continue
			}
			rawIPs, ok := statement["IPList"].([]interface{})
			if !ok {
				return fmt.Errorf("ClassicWhiteList has no IPList array")
			}
			actualIPs := make([]string, 0, len(rawIPs))
			for _, rawIP := range rawIPs {
				actualIPs = append(actualIPs, fmt.Sprint(rawIP))
			}
			sort.Strings(actualIPs)
			if !reflect.DeepEqual(actualIPs, expectedIPs) {
				return fmt.Errorf("ClassicWhiteList IPList = %v, want %v", actualIPs, expectedIPs)
			}
			return nil
		}
		return fmt.Errorf("access_key_policy has no ClassicWhiteList statement")
	})
}

func testAccCaptureAccountAccessKeyPolicy(resourceId string, target *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		policy := rs.Primary.Attributes["access_key_policy"]
		if policy == "" {
			return fmt.Errorf("resource %s has an empty access_key_policy", resourceId)
		}
		*target = policy
		return nil
	}
}

func testAccCheckAccountAccessKeyPolicyDataSourceMatch(resourceId, dataSourceId string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		resources := state.RootModule().Resources
		resourceState, ok := resources[resourceId]
		if !ok || resourceState.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		dataSourceState, ok := resources[dataSourceId]
		if !ok || dataSourceState.Primary == nil {
			return fmt.Errorf("data source %s not found in state", dataSourceId)
		}
		expected, err := testAccNormalizeAccountAccessKeyPolicy(resourceState.Primary.Attributes["access_key_policy"])
		if err != nil {
			return fmt.Errorf("normalizing the resource access_key_policy: %w", err)
		}
		actual, err := testAccNormalizeAccountAccessKeyPolicy(dataSourceState.Primary.Attributes["access_key_policy"])
		if err != nil {
			return fmt.Errorf("normalizing the data source access_key_policy: %w", err)
		}
		if actual != expected {
			return fmt.Errorf("data source access_key_policy is not semantically equal to the resource policy")
		}
		return nil
	}
}

func testAccCheckAccountAccessKeyPolicyImport(original *string) func([]*terraform.InstanceState) error {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected one imported account policy, got %d", len(states))
		}
		if original == nil || *original == "" {
			return fmt.Errorf("the original access_key_policy was not captured")
		}
		expected, err := testAccNormalizeAccountAccessKeyPolicy(*original)
		if err != nil {
			return fmt.Errorf("normalizing the original access_key_policy: %w", err)
		}
		actual, err := testAccNormalizeAccountAccessKeyPolicy(states[0].Attributes["access_key_policy"])
		if err != nil {
			return fmt.Errorf("normalizing the imported access_key_policy: %w", err)
		}
		if actual != expected {
			return fmt.Errorf("imported access_key_policy is not semantically equal to the original policy")
		}
		return nil
	}
}

func testAccNormalizeAccountAccessKeyPolicy(value string) (string, error) {
	var document map[string]interface{}
	if err := json.Unmarshal([]byte(value), &document); err != nil {
		return "", err
	}
	delete(document, "Version")
	statements, ok := document["Statements"].([]interface{})
	if !ok {
		return "", fmt.Errorf("Statements is not an array")
	}
	canonicalStatements := make([]string, 0, len(statements))
	for _, rawStatement := range statements {
		statement, ok := rawStatement.(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("statement is not an object")
		}
		ips, ok := statement["IPList"].([]interface{})
		if !ok {
			return "", fmt.Errorf("statement IPList is not an array")
		}
		sort.Slice(ips, func(i, j int) bool { return fmt.Sprint(ips[i]) < fmt.Sprint(ips[j]) })
		canonical, err := json.Marshal(statement)
		if err != nil {
			return "", err
		}
		canonicalStatements = append(canonicalStatements, string(canonical))
	}
	sort.Strings(canonicalStatements)
	document["Statements"] = canonicalStatements
	canonical, err := json.Marshal(document)
	if err != nil {
		return "", err
	}
	return string(canonical), nil
}

var errAccountAccessKeyPolicyNotReset = errors.New("the account-level access key policy is still present after destroy")

func testAccCheckRamAccountAccessKeyPolicyDestroy(*terraform.State) error {
	meta := acctest.Provider.Meta()
	if meta == nil {
		return fmt.Errorf("provider meta is nil; cannot verify the account policy reset")
	}
	client, ok := meta.(*connectivity.AliyunClient)
	if !ok || client == nil {
		return fmt.Errorf("provider meta has type %T; cannot verify the account policy reset", meta)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return retry.RetryContext(ctx, time.Minute, func() *retry.RetryError {
		response, err := client.RpcPost("Ims", "2019-08-15", "GetAccessKeyPolicyForAccount", nil, map[string]interface{}{}, true)
		resetErr := testAccCheckAccountAccessKeyPolicyReset(response, err)
		if resetErr == nil {
			return nil
		}
		if !errors.Is(resetErr, errAccountAccessKeyPolicyNotReset) {
			return retry.NonRetryableError(resetErr)
		}
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return retry.NonRetryableError(ctx.Err())
		case <-timer.C:
			return retry.RetryableError(resetErr)
		}
	})
}

func testAccCheckAccountAccessKeyPolicyReset(response map[string]interface{}, err error) error {
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"EntityNotExist.AccessKeyPolicy"}) {
			return nil
		}
		return fmt.Errorf("reading the account-level access key policy after destroy: %w", err)
	}
	raw, ok := response["AccessKeyPolicy"]
	if !ok || raw == nil {
		return nil
	}
	policy := strings.TrimSpace(fmt.Sprint(raw))
	if policy == "" {
		return nil
	}
	var document map[string]interface{}
	if err := json.Unmarshal([]byte(policy), &document); err != nil {
		return fmt.Errorf("decoding the account-level access key policy after destroy: %w", err)
	}
	if len(document) == 0 {
		return nil
	}
	status, _ := document["Status"].(string)
	statements, hasStatements := document["Statements"].([]interface{})
	if strings.EqualFold(status, "Inactive") && (!hasStatements || len(statements) == 0) {
		return nil
	}
	return fmt.Errorf("%w: %s", errAccountAccessKeyPolicyNotReset, policy)
}

func TestUnitAliCloudRamAccountAccessKeyPolicyDestroyValidation(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		err      error
		wantErr  bool
	}{
		{name: "missing policy", response: map[string]interface{}{}},
		{name: "empty object baseline", response: map[string]interface{}{"AccessKeyPolicy": `{}`}},
		{name: "inactive empty baseline", response: map[string]interface{}{"AccessKeyPolicy": `{"Status":"Inactive","Statements":[]}`}},
		{name: "expected not found", err: errs.NewProviderError("EntityNotExist.AccessKeyPolicy", "policy not found")},
		{name: "generic not found is not proof of absence", err: errs.NewProviderError("NotFound", "policy not found"), wantErr: true},
		{name: "unrelated decodable 404 is not proof of absence", err: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("InvalidAction"), Message: tea.String("invalid action"), Data: tea.String("InvalidAction")}, wantErr: true},
		{name: "access denied", err: errs.NewProviderError("AccessDenied", "access denied"), wantErr: true},
		{name: "network failure", err: errors.New("network unavailable"), wantErr: true},
		{name: "active policy remains", response: map[string]interface{}{"AccessKeyPolicy": `{"Status":"Active","Statements":[]}`}, wantErr: true},
		{name: "inactive rules remain", response: map[string]interface{}{"AccessKeyPolicy": `{"Status":"Inactive","Statements":[{"Type":"ClassicWhiteList"}]}`}, wantErr: true},
		{name: "invalid response", response: map[string]interface{}{"AccessKeyPolicy": `not-json`}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := testAccCheckAccountAccessKeyPolicyReset(tc.response, tc.err)
			if got := err != nil; got != tc.wantErr {
				t.Fatalf("testAccCheckAccountAccessKeyPolicyReset() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
