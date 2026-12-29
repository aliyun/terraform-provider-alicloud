package esa_test

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudEsaRoutineEnvironmentVariables_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	resourceId := "alicloud_esa_routine_environment_variables.default"
	name := fmt.Sprintf("tfaccrv%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaRoutineEnvironmentVariablesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEsaRoutineEnvironmentVariablesRoutineConfig(name),
				Check: testAccEsaRoutineEnvironmentVariablesSeed(name, "production", map[string]interface{}{
					"EXTRA": map[string]interface{}{"Type": "plain_text", "Value": "outside"},
					"FOO":   map[string]interface{}{"Type": "plain_text", "Value": "old"},
				}),
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfig(name, `{
    FOO = {
      type  = "plain_text"
      value = "bar"
    }
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "1"),
					resource.TestCheckResourceAttr(resourceId, "env", "production"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.FOO.type", "plain_text"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.FOO.value", "bar"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfig(name, `{
    FOO = {
      type  = "plain_text"
      value = "baz"
    }
    API_TOKEN = {
      type  = "secret_text"
      value = "example-secret-value"
    }
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "2"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.FOO.value", "baz"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.API_TOKEN.type", "secret_text"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.API_TOKEN.value", "example-secret-value"),
					testAccEsaRoutineEnvironmentVariablesSecretEvidence(name, "production", "API_TOKEN", "example-secret-value"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"environment_variables.API_TOKEN.value"},
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfig(name, `{
    API_TOKEN = {
      type  = "secret_text"
      value = "example-secret-value"
    }
    BAZ = {
      type  = "plain_text"
      value = "qux"
    }
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "2"),
					resource.TestCheckNoResourceAttr(resourceId, "environment_variables.FOO.value"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.BAZ.value", "qux"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"environment_variables.API_TOKEN.value"},
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfig(name, `{}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "0"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.%", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfig(name, `{
    FOO = {
      type  = "plain_text"
      value = "bar"
    }
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "1"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.FOO.value", "bar"),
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

func TestAccAliCloudEsaRoutineEnvironmentVariables_omitted(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	resourceId := "alicloud_esa_routine_environment_variables.default"
	name := fmt.Sprintf("tfaccrvo%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaRoutineEnvironmentVariablesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfigWithoutVariables(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "0"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.%", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfig(name, `{
    FOO = {
      type  = "plain_text"
      value = "bar"
    }
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "1"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.FOO.value", "bar"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfig(name, `null`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "1"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.FOO.value", "bar"),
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

func TestAccAliCloudEsaRoutineEnvironmentVariables_pagination(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	resourceId := "alicloud_esa_routine_environment_variables.default"
	name := fmt.Sprintf("tfaccrvp%d", rand)

	var builder strings.Builder
	builder.WriteString("{\n")
	for i := 0; i < 51; i++ {
		builder.WriteString(fmt.Sprintf("    KEY_%02d = { type = \"plain_text\"\n      value = \"v%02d\" }\n", i, i))
	}
	builder.WriteString("  }")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEsaRoutineEnvironmentVariablesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEsaRoutineEnvironmentVariablesConfig(name, builder.String()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "environment_variable_count", "51"),
					resource.TestCheckResourceAttr(resourceId, "environment_variables.KEY_50.value", "v50"),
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

func testAccCheckEsaRoutineEnvironmentVariablesDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "alicloud_esa_routine_environment_variables":
			parts := strings.SplitN(rs.Primary.ID, ":", 2)
			if len(parts) != 2 {
				return fmt.Errorf("unexpected ESA Routine environment variables ID %q", rs.Primary.ID)
			}
			remaining, err := testAccEsaRoutineEnvironmentVariablesRemaining(client, parts[0], parts[1])
			if err != nil {
				if testAccEsaRoutineNotFound(err) {
					fmt.Printf("destroy verification: variables %s absent with Routine\n", rs.Primary.ID)
					continue
				}
				return err
			}
			if remaining != 0 {
				return fmt.Errorf("ESA Routine environment variables %s still exist: %d keys", rs.Primary.ID, remaining)
			}
			fmt.Printf("destroy verification: variables %s have zero keys after full pagination\n", rs.Primary.ID)
		case "alicloud_esa_routine":
			_, err := client.RpcPost("ESA", "2024-09-10", "GetRoutine", nil, map[string]interface{}{"Name": rs.Primary.ID}, false)
			if err == nil {
				return fmt.Errorf("ESA Routine %s still exists", rs.Primary.ID)
			}
			if !testAccEsaRoutineNotFound(err) {
				return fmt.Errorf("checking ESA Routine %s after destroy: %w", rs.Primary.ID, err)
			}
			fmt.Printf("destroy verification: Routine %s is absent\n", rs.Primary.ID)
		}
	}
	return nil
}

func testAccEsaRoutineEnvironmentVariablesRemaining(client *client.AliyunClient, name, env string) (int, error) {
	remaining := 0
	for page := 1; page <= 100; page++ {
		response, err := client.RpcPost("ESA", "2024-09-10", "ListRoutineEnvironmentVariables", nil, map[string]interface{}{
			"Name":       name,
			"Env":        env,
			"PageNumber": page,
			"PageSize":   50,
		}, false)
		if err != nil {
			return 0, err
		}
		raw, present := response["EnvironmentVariables"]
		if !present {
			return 0, fmt.Errorf("ListRoutineEnvironmentVariables omitted EnvironmentVariables")
		}
		if raw == nil {
			return 0, fmt.Errorf("ListRoutineEnvironmentVariables returned null EnvironmentVariables")
		}
		vars, ok := raw.(map[string]interface{})
		if !ok {
			return 0, fmt.Errorf("ListRoutineEnvironmentVariables returned EnvironmentVariables as %T", raw)
		}
		for key, value := range vars {
			if _, ok := value.(map[string]interface{}); !ok {
				return 0, fmt.Errorf("ListRoutineEnvironmentVariables returned element %s as %T", key, value)
			}
		}
		pageItems := len(vars)
		remaining += pageItems
		if rawTotal, present := response["TotalCount"]; present {
			total, ok := testAccEsaRoutineEnvironmentVariablesTotal(rawTotal)
			if !ok {
				return 0, fmt.Errorf("ListRoutineEnvironmentVariables returned invalid TotalCount %#v", rawTotal)
			}
			if remaining > total {
				return 0, fmt.Errorf("ListRoutineEnvironmentVariables returned %d keys, exceeding TotalCount %d", remaining, total)
			}
			if remaining == total {
				return remaining, nil
			}
			if pageItems == 0 {
				return 0, fmt.Errorf("ListRoutineEnvironmentVariables returned an empty page with %d of %d keys", remaining, total)
			}
		} else if pageItems == 0 {
			return remaining, nil
		}
	}
	return 0, fmt.Errorf("ListRoutineEnvironmentVariables exceeded 100 pages during destroy verification")
}

func TestUnitEsaRoutineEnvironmentVariablesDestroyValidation(t *testing.T) {
	pageOne := map[string]interface{}{"FOO": map[string]interface{}{"Type": "plain_text", "Value": "bar"}}
	for _, test := range []struct {
		name         string
		responses    []map[string]interface{}
		wantRequests int
		wantError    string
	}{
		{name: "missing collection", responses: []map[string]interface{}{{}}, wantRequests: 1, wantError: "omitted EnvironmentVariables"},
		{name: "null collection", responses: []map[string]interface{}{{"EnvironmentVariables": nil}}, wantRequests: 1, wantError: "null EnvironmentVariables"},
		{name: "later page missing collection", responses: []map[string]interface{}{{"EnvironmentVariables": pageOne}, {}}, wantRequests: 2, wantError: "omitted EnvironmentVariables"},
		{name: "later page null collection", responses: []map[string]interface{}{{"EnvironmentVariables": pageOne}, {"EnvironmentVariables": nil}}, wantRequests: 2, wantError: "null EnvironmentVariables"},
		{name: "explicit empty terminal", responses: []map[string]interface{}{{"EnvironmentVariables": map[string]interface{}{}}}, wantRequests: 1},
		{name: "real zero", responses: []map[string]interface{}{{"EnvironmentVariables": map[string]interface{}{}, "TotalCount": 0}}, wantRequests: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			requests := 0
			client := testAccSiteDeliveryTaskRPCClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				requests++
				if r.Form.Get("Action") != "ListRoutineEnvironmentVariables" {
					t.Errorf("Action = %q, want ListRoutineEnvironmentVariables", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				page, _ := strconv.Atoi(r.Form.Get("PageNumber"))
				if page < 1 || page > len(test.responses) {
					t.Errorf("PageNumber = %d, want a fixture page", page)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(test.responses[page-1]); err != nil {
					t.Errorf("encode response: %v", err)
				}
			})
			remaining, err := testAccEsaRoutineEnvironmentVariablesRemaining(client, "routine-test", "production")
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) || remaining != 0 {
					t.Fatalf("remaining=%d error=%v, want fail-closed %q", remaining, err, test.wantError)
				}
			} else if err != nil || remaining != 0 {
				t.Fatalf("remaining=%d error=%v, want normal empty result", remaining, err)
			}
			if requests != test.wantRequests {
				t.Fatalf("requests = %d, want %d", requests, test.wantRequests)
			}
		})
	}
}

func testAccEsaRoutineEnvironmentVariablesTotal(value interface{}) (int, bool) {
	var total int64
	switch v := value.(type) {
	case float64:
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) || math.Trunc(v) != v || v >= 1<<63 {
			return 0, false
		}
		total = int64(v)
	case json.Number:
		parsed, err := v.Int64()
		if err != nil || parsed < 0 {
			return 0, false
		}
		total = parsed
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil || parsed < 0 {
			return 0, false
		}
		total = parsed
	default:
		return 0, false
	}
	return int(total), true
}

func testAccEsaRoutineNotFound(err error) bool {
	msg := strings.ToLower(fmt.Sprint(err))
	return strings.Contains(msg, "routinenotexist") || strings.Contains(msg, "routine not exist") || strings.Contains(msg, "400003")
}

func testAccEsaRoutineEnvironmentVariablesSeed(name, env string, vars map[string]interface{}) resource.TestCheckFunc {
	return func(*terraform.State) error {
		payload, err := json.Marshal(vars)
		if err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.RpcPost("ESA", "2024-09-10", "SetRoutineEnvironmentVariables", nil, map[string]interface{}{
			"Name": name, "Env": env, "EnvironmentVariables": string(payload),
		}, false)
		if err != nil {
			return fmt.Errorf("seeding ESA Routine environment variables: %w", err)
		}
		if raw, present := response["SetKeys"]; present {
			items, ok := raw.([]interface{})
			if !ok {
				return fmt.Errorf("SetRoutineEnvironmentVariables returned SetKeys as %T", raw)
			}
			ack := make(map[string]bool, len(items))
			for _, item := range items {
				key, ok := item.(string)
				if !ok {
					return fmt.Errorf("SetRoutineEnvironmentVariables returned SetKeys element as %T", item)
				}
				ack[key] = true
			}
			for key := range vars {
				if !ack[key] {
					return fmt.Errorf("SetRoutineEnvironmentVariables did not acknowledge seeded key %s", key)
				}
			}
		}
		readback, err := client.RpcPost("ESA", "2024-09-10", "ListRoutineEnvironmentVariables", nil, map[string]interface{}{
			"Name": name, "Env": env, "PageNumber": 1, "PageSize": 50,
		}, false)
		if err != nil {
			return fmt.Errorf("reading back seeded ESA Routine environment variables: %w", err)
		}
		rawLive, present := readback["EnvironmentVariables"]
		if !present {
			return fmt.Errorf("ListRoutineEnvironmentVariables omitted EnvironmentVariables while verifying the seed")
		}
		live, ok := rawLive.(map[string]interface{})
		if !ok {
			return fmt.Errorf("ListRoutineEnvironmentVariables returned EnvironmentVariables as %T", rawLive)
		}
		if len(live) != len(vars) {
			return fmt.Errorf("seeded variable count = %d, want %d", len(live), len(vars))
		}
		for key, expected := range vars {
			expectedItem, ok := expected.(map[string]interface{})
			if !ok {
				return fmt.Errorf("seed fixture %s is %T", key, expected)
			}
			rawActual, present := live[key]
			if !present {
				return fmt.Errorf("seeded key %s is absent from List readback", key)
			}
			actualItem, ok := rawActual.(map[string]interface{})
			if !ok {
				return fmt.Errorf("ListRoutineEnvironmentVariables returned seeded key %s as %T", key, rawActual)
			}
			for _, field := range []string{"Type", "Value"} {
				if fmt.Sprint(actualItem[field]) != fmt.Sprint(expectedItem[field]) {
					return fmt.Errorf("seeded key %s field %s = %v, want %v", key, field, actualItem[field], expectedItem[field])
				}
			}
		}
		return nil
	}
}

func testAccEsaRoutineEnvironmentVariablesSecretEvidence(name, env, key, configuredValue string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.RpcPost("ESA", "2024-09-10", "ListRoutineEnvironmentVariables", nil, map[string]interface{}{
			"Name": name, "Env": env, "PageNumber": 1, "PageSize": 50,
		}, false)
		if err != nil {
			return fmt.Errorf("reading secret variable evidence: %w", err)
		}
		rawVariables, present := response["EnvironmentVariables"]
		if !present || rawVariables == nil {
			return fmt.Errorf("ListRoutineEnvironmentVariables did not return a valid variable collection")
		}
		variables, ok := rawVariables.(map[string]interface{})
		if !ok {
			return fmt.Errorf("ListRoutineEnvironmentVariables returned EnvironmentVariables as %T", rawVariables)
		}
		rawItem, present := variables[key]
		if !present {
			return fmt.Errorf("secret variable %s is absent from the live response", key)
		}
		item, ok := rawItem.(map[string]interface{})
		if !ok {
			return fmt.Errorf("secret variable %s has type %T", key, rawItem)
		}
		if got := fmt.Sprint(item["Type"]); got != "secret_text" {
			return fmt.Errorf("variable %s type = %q, want secret_text", key, got)
		}
		rawValue, present := item["Value"]
		if !present {
			return fmt.Errorf("secret variable %s omitted Value", key)
		}
		value, ok := rawValue.(string)
		if !ok {
			return fmt.Errorf("secret variable %s Value has type %T", key, rawValue)
		}
		if value == configuredValue {
			return fmt.Errorf("secret variable %s was returned in cleartext; prior-state preservation would hide detectable drift", key)
		}
		fmt.Printf("secret live evidence: key=%s type=secret_text representation=non_cleartext\n", key)
		return nil
	}
}

func testAccEsaRoutineEnvironmentVariablesRoutineConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_esa_routine" "default" {
  name        = var.name
  description = var.name
}
`, name)
}

func testAccEsaRoutineEnvironmentVariablesConfig(name, environmentVariables string) string {
	return testAccEsaRoutineEnvironmentVariablesConfigWithAttribute(name, fmt.Sprintf("environment_variables = %s", environmentVariables))
}

func testAccEsaRoutineEnvironmentVariablesConfigWithoutVariables(name string) string {
	return testAccEsaRoutineEnvironmentVariablesConfigWithAttribute(name, "")
}

func testAccEsaRoutineEnvironmentVariablesConfigWithAttribute(name, attribute string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_esa_routine" "default" {
  name        = var.name
  description = var.name
}

resource "alicloud_esa_routine_environment_variables" "default" {
  routine_name = alicloud_esa_routine.default.name
  env          = "production"
  %s
}
`, name, attribute)
}
