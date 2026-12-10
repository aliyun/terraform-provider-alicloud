package cloudfirewall_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	connectivity "github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	path "github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	tfsdk "github.com/hashicorp/terraform-plugin-framework/tfsdk"
	types "github.com/hashicorp/terraform-plugin-framework/types"
	tftypes "github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	plancheck "github.com/hashicorp/terraform-plugin-testing/plancheck"
	terraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

// explicitProxyConfigRegions are the regions the acceptance conditions of this
// resource allow: a domestic account with Cloud Firewall activated, tested in
// cn-hangzhou or cn-shanghai. The product-wide region list also contains
// ap-southeast-1, which the shared region helper prefers as its backup, so
// this test declares its own narrower list instead.
var explicitProxyConfigRegions = []connectivity.Region{connectivity.Hangzhou, connectivity.Shanghai}

func TestAccAliCloudCloudFirewallExplicitProxyConfig_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_explicit_proxy_config.default"
	acctest.CheckoutSupportedRegions(t, true, explicitProxyConfigRegions)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallexplicitproxyconfig%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCloudFirewallExplicitProxyConfigDestroy,
		Steps: []resource.TestStep{
			{
				// The first step is the minimal legal configuration: only the
				// required argument, so the create path and the server defaults of
				// the Optional+Computed attributes are covered on their own.
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigMinimalCreate(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "config_name", name),
					resource.TestCheckResourceAttrSet(resourceId, "default_action"),
					resource.TestCheckResourceAttrSet(resourceId, "app_id_enabled"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigBasic0(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "config_name", name),
					resource.TestCheckResourceAttr(resourceId, "default_action", "ALLOW"),
					resource.TestCheckResourceAttr(resourceId, "app_id_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "description", name),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigBasic0Update(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "config_name", name+"-update"),
					resource.TestCheckResourceAttr(resourceId, "default_action", "MONITOR"),
					resource.TestCheckResourceAttr(resourceId, "app_id_enabled", "false"),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-update"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Optional+Computed attributes dropped from the configuration keep
				// the last applied values: the plan inherits the prior state and no
				// update request is sent, so the state must not fall back to null
				// while the server still holds the previous values.
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigBasic0Minimal(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "config_name", name+"-update"),
					resource.TestCheckResourceAttr(resourceId, "default_action", "MONITOR"),
					resource.TestCheckResourceAttr(resourceId, "app_id_enabled", "false"),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-update"),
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

// complete0 covers the header rewrite attributes that basic0 leaves out: the
// rewrite switch in both states, an ADD rule with a value and a DELETE rule
// without one, a renamed and re-typed rule, and the rule list replacement on
// update. Every successful create and update step is followed by an import.
func TestAccAliCloudCloudFirewallExplicitProxyConfig_complete0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_explicit_proxy_config.default"
	acctest.CheckoutSupportedRegions(t, true, explicitProxyConfigRegions)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallexplicitproxyconfig%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCloudFirewallExplicitProxyConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigComplete0(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "config_name", name),
					resource.TestCheckResourceAttr(resourceId, "default_action", "DENY"),
					resource.TestCheckResourceAttr(resourceId, "app_id_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.type", "ADD"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.header_name", "X-Tf-Test-Add"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.header_value", "tf-test-value"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.1.type", "DELETE"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.1.header_name", "X-Tf-Test-Delete"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The switch turns off and the list shrinks to one rule with a new
				// value.
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigComplete0Update(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_enabled", "false"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.type", "ADD"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.header_name", "X-Tf-Test-Add"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.header_value", "tf-test-value-updated"),
					// The server side is checked as well: a rule the API kept from
					// the previous apply would otherwise stay invisible behind an
					// identical state.
					testAccCheckCloudFirewallExplicitProxyConfigServerRules(&v, []map[string]string{
						{"Type": "ADD", "HeaderName": "X-Tf-Test-Add", "HeaderValue": "tf-test-value-updated"},
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The rule type and the header name both change in place: ADD
				// becomes DELETE under a new header name, and the switch turns back
				// on.
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigComplete0Retarget(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.type", "DELETE"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.header_name", "X-Tf-Test-Retargeted"),
					testAccCheckCloudFirewallExplicitProxyConfigServerRules(&v, []map[string]string{
						{"Type": "DELETE", "HeaderName": "X-Tf-Test-Retargeted"},
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Clearing description with an explicit empty string must stay a
				// known empty value in the state instead of turning into null on the
				// read-back. The rule list is switched back to a DELETE rule, which
				// is the valid form without a header value: the API rejects an ADD
				// rule without one (InvalidHeaderRewriteRules).
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigComplete0EmptyValues(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "description", ""),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.type", "DELETE"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.header_name", "X-Tf-Test-Add"),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.0.header_value", ""),
					testAccCheckCloudFirewallExplicitProxyConfigServerRules(&v, []map[string]string{
						{"Type": "DELETE", "HeaderName": "X-Tf-Test-Add"},
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"header_rewrite_rules.0.header_value"},
			},
			{
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigComplete0OrderBaseline(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.#", "2"),
					testAccCheckCloudFirewallExplicitProxyConfigServerRules(&v, []map[string]string{
						{"Type": "ADD", "HeaderName": "X-Tf-Test-Add", "HeaderValue": "tf-test-value-updated"},
						{"Type": "DELETE", "HeaderName": "X-Tf-Test-Delete"},
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"header_rewrite_rules.1.header_value"},
			},
			{
				Config: testAccAliCloudCloudFirewallExplicitProxyConfigComplete0ReorderOnly(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "header_rewrite_rules.#", "2"),
					testAccCheckCloudFirewallExplicitProxyConfigServerRules(&v, []map[string]string{
						{"Type": "DELETE", "HeaderName": "X-Tf-Test-Delete"},
						{"Type": "ADD", "HeaderName": "X-Tf-Test-Add", "HeaderValue": "tf-test-value-updated"},
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"header_rewrite_rules.0.header_value"},
			},
			{
				// Removing the whole block is rejected before any update request.
				Config:      testAccAliCloudCloudFirewallExplicitProxyConfigComplete0NoRules(name),
				ExpectError: regexp.MustCompile(`No update request\s+was sent\s+and\s+no other attributes\s+were changed`),
			},
		},
	})
}

func TestAccAliCloudCloudFirewallExplicitProxyConfig_createRecoveryLifecycle(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_firewall_explicit_proxy_config.default"
	acctest.CheckoutSupportedRegions(t, true, explicitProxyConfigRegions)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallrecovery%d", acctest.DefaultRegionToTest, rand)
	server, recorder := newExplicitProxyConfigCloudProxy(t, false)
	config := testAccAliCloudCloudFirewallExplicitProxyConfigRecoveryConfig(acctest.DefaultRegionToTest, strings.TrimPrefix(server.URL, "http://"), name)
	t.Cleanup(func() {
		testAccCloudFirewallExplicitProxyConfigDeleteKnown(t, recorder)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			attempts := recorder.createAttempts()
			if len(attempts) != 3 {
				return fmt.Errorf("Create calls = %d, want 3", len(attempts))
			}
			if got := recorder.count("DeleteExplicitProxyConfig"); got != 2 {
				return fmt.Errorf("Delete calls = %d, want 2", got)
			}
			for _, id := range []string{attempts[0].ConfigId, attempts[2].ConfigId} {
				if err := testAccCloudFirewallExplicitProxyConfigMissing(id); err != nil {
					return err
				}
			}
			ids, err := testAccCloudFirewallExplicitProxyConfigIDsWithName(name)
			if err != nil {
				return err
			}
			if len(ids) != 0 {
				return fmt.Errorf("remote configs named %q still exist: %v", name, ids)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile(`(?s)recovered ConfigId.*same ClientToken`),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources[resourceId]
					if !ok {
						return fmt.Errorf("not found: %s", resourceId)
					}
					if !rs.Primary.Tainted {
						return fmt.Errorf("recovered resource is not tainted")
					}
					attempts := recorder.createAttempts()
					if len(attempts) != 2 {
						return fmt.Errorf("Create calls after recovery = %d, want 2", len(attempts))
					}
					for _, attempt := range attempts {
						if attempt.Err != "" || attempt.StatusCode != http.StatusOK {
							return fmt.Errorf("real Create failed before replay validation: status=%d error=%s", attempt.StatusCode, attempt.Err)
						}
					}
					if attempts[0].ClientToken == "" || attempts[0].ClientToken != attempts[1].ClientToken {
						return fmt.Errorf("ClientToken changed across real service replay")
					}
					if attempts[0].ConfigName != name || attempts[0].ConfigName != attempts[1].ConfigName {
						return fmt.Errorf("ConfigName changed across real service replay")
					}
					if attempts[0].ConfigId == "" || attempts[0].ConfigId != attempts[1].ConfigId {
						return fmt.Errorf("real service replay returned different ConfigIds: %q != %q", attempts[0].ConfigId, attempts[1].ConfigId)
					}
					if rs.Primary.ID != attempts[0].ConfigId {
						return fmt.Errorf("state ID = %q, replayed ConfigId = %q", rs.Primary.ID, attempts[0].ConfigId)
					}
					ids, err := testAccCloudFirewallExplicitProxyConfigIDsWithName(name)
					if err != nil {
						return err
					}
					if len(ids) != 1 || ids[0] != attempts[0].ConfigId {
						return fmt.Errorf("real replay created duplicate configs: %v", ids)
					}
					return nil
				},
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCloudFirewallExplicitProxyConfigExists(resourceId, &v),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[resourceId]
						if rs.Primary.Tainted {
							return fmt.Errorf("replacement resource is still tainted")
						}
						attempts := recorder.createAttempts()
						if len(attempts) != 3 {
							return fmt.Errorf("Create calls after replacement = %d, want 3", len(attempts))
						}
						if attempts[2].Err != "" || attempts[2].StatusCode != http.StatusOK {
							return fmt.Errorf("replacement Create failed: status=%d error=%s", attempts[2].StatusCode, attempts[2].Err)
						}
						if attempts[2].ClientToken == attempts[0].ClientToken {
							return fmt.Errorf("replacement apply reused the original ClientToken")
						}
						if attempts[2].ConfigId == "" || attempts[2].ConfigId == attempts[0].ConfigId {
							return fmt.Errorf("replacement ConfigId = %q, original ConfigId = %q", attempts[2].ConfigId, attempts[0].ConfigId)
						}
						if rs.Primary.ID != attempts[2].ConfigId {
							return fmt.Errorf("replacement state ID = %q, remote ConfigId = %q", rs.Primary.ID, attempts[2].ConfigId)
						}
						if got := recorder.count("DeleteExplicitProxyConfig"); got != 1 {
							return fmt.Errorf("Delete calls after replacement = %d, want 1", got)
						}
						if err := testAccCloudFirewallExplicitProxyConfigMissing(attempts[0].ConfigId); err != nil {
							return err
						}
						ids, err := testAccCloudFirewallExplicitProxyConfigIDsWithName(name)
						if err != nil {
							return err
						}
						if len(ids) != 1 || ids[0] != attempts[2].ConfigId {
							return fmt.Errorf("replacement left unexpected remote configs: %v", ids)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallExplicitProxyConfig_createRecoveryDoubleFailureLifecycle(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, explicitProxyConfigRegions)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallrecoverydouble%d", acctest.DefaultRegionToTest, rand)
	server, recorder := newExplicitProxyConfigCloudProxy(t, true)
	config := testAccAliCloudCloudFirewallExplicitProxyConfigRecoveryConfig(acctest.DefaultRegionToTest, strings.TrimPrefix(server.URL, "http://"), name)
	t.Cleanup(func() {
		testAccCloudFirewallExplicitProxyConfigDoubleFailurePostTest(t, recorder, name)
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile(`(?s)ConfigId candidates.*delete it manually.*no candidate was adopted or deleted automatically`),
			},
		},
	})
}

func testAccCloudFirewallExplicitProxyConfigDoubleFailurePostTest(t *testing.T, recorder *explicitProxyConfigCloudRecorder, name string) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Log("ACC is not enabled; skipping double-failure post-test cloud assertions and cleanup")
		return
	}
	attempts := recorder.createAttempts()
	if len(attempts) == 0 {
		t.Errorf("ACC was enabled but no real Create attempt was recorded")
		return
	}
	if len(attempts) < 2 {
		t.Errorf("Create calls after double failure = %d, want at least 2", len(attempts))
	}
	for _, attempt := range attempts {
		if attempt.Err != "" || attempt.StatusCode != http.StatusOK {
			t.Errorf("real Create failed before double-failure validation: status=%d error=%s", attempt.StatusCode, attempt.Err)
		}
		if attempt.ClientToken == "" || attempt.ClientToken != attempts[0].ClientToken || attempt.ConfigName != name || attempt.ConfigId == "" || attempt.ConfigId != attempts[0].ConfigId {
			t.Errorf("real same-token replays returned different identities: %+v", attempts)
		}
	}
	if got := recorder.count("DeleteExplicitProxyConfig"); got != 0 {
		t.Errorf("Provider automatically deleted an unowned candidate %d times", got)
	}
	ids, err := testAccCloudFirewallExplicitProxyConfigIDsWithName(name)
	if err != nil {
		t.Errorf("listing double-failure candidates: %v", err)
	} else if len(attempts) > 0 && (len(ids) != 1 || ids[0] != attempts[0].ConfigId) {
		t.Errorf("double-failure cleanup candidates = %v, real ConfigId = %q", ids, attempts[0].ConfigId)
	}

	// Cleanup is unconditional after the pre-cleanup assertions, including when
	// one of them failed; only IDs observed from real upstream responses are used.
	if err := testAccCloudFirewallExplicitProxyConfigDeleteKnownConfigs(recorder); err != nil {
		t.Errorf("manual double-failure cleanup: %v", err)
	}
	if len(attempts) > 0 {
		if got := recorder.count("DeleteExplicitProxyConfig"); got != 1 {
			t.Errorf("manual cleanup Delete calls = %d, want 1", got)
		}
		if err := testAccCloudFirewallExplicitProxyConfigMissing(attempts[0].ConfigId); err != nil {
			t.Errorf("confirming double-failure cleanup: %v", err)
		}
	}
	ids, err = testAccCloudFirewallExplicitProxyConfigIDsWithName(name)
	if err != nil {
		t.Errorf("listing configs after double-failure cleanup: %v", err)
	} else if len(ids) != 0 {
		t.Errorf("remote configs named %q still exist after manual cleanup: %v", name, ids)
	}
	t.Logf("double-failure post-test assertions executed: Create calls=%d, Delete calls=%d", len(attempts), recorder.count("DeleteExplicitProxyConfig"))
}

type explicitProxyConfigCloudAttempt struct {
	Action      string
	ClientToken string
	ConfigName  string
	ConfigId    string
	StatusCode  int
	Err         string
}

type explicitProxyConfigCloudRecorder struct {
	mu       sync.Mutex
	attempts []explicitProxyConfigCloudAttempt
}

func (r *explicitProxyConfigCloudRecorder) begin(action, token, name string) (int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ordinal := 1
	for _, attempt := range r.attempts {
		if attempt.Action == action {
			ordinal++
		}
	}
	index := len(r.attempts)
	r.attempts = append(r.attempts, explicitProxyConfigCloudAttempt{Action: action, ClientToken: token, ConfigName: name})
	return ordinal, index
}

func (r *explicitProxyConfigCloudRecorder) finish(index, statusCode int, configId, errorMessage string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.attempts[index].StatusCode = statusCode
	r.attempts[index].ConfigId = configId
	r.attempts[index].Err = errorMessage
}

func (r *explicitProxyConfigCloudRecorder) snapshot() []explicitProxyConfigCloudAttempt {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]explicitProxyConfigCloudAttempt(nil), r.attempts...)
}

func (r *explicitProxyConfigCloudRecorder) count(action string) int {
	count := 0
	for _, attempt := range r.snapshot() {
		if attempt.Action == action {
			count++
		}
	}
	return count
}

func (r *explicitProxyConfigCloudRecorder) createAttempts() []explicitProxyConfigCloudAttempt {
	var attempts []explicitProxyConfigCloudAttempt
	for _, attempt := range r.snapshot() {
		if attempt.Action == "CreateExplicitProxyConfig" {
			attempts = append(attempts, attempt)
		}
	}
	return attempts
}

func newExplicitProxyConfigCloudProxy(t *testing.T, doubleFailure bool) (*httptest.Server, *explicitProxyConfigCloudRecorder) {
	t.Helper()
	for _, key := range []string{"NO_PROXY", "no_proxy"} {
		value := "127.0.0.1,localhost"
		if current := os.Getenv(key); current != "" {
			value = current + "," + value
		}
		t.Setenv(key, value)
	}
	recorder := &explicitProxyConfigCloudRecorder{}
	upstream := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		action := r.Form.Get("Action")
		ordinal, index := recorder.begin(action, r.Form.Get("ClientToken"), r.Form.Get("ConfigName"))
		upstreamURL := "https://cloudfw.aliyuncs.com"
		if r.URL.RawQuery != "" {
			upstreamURL += "?" + r.URL.RawQuery
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, upstreamURL, strings.NewReader(r.Form.Encode()))
		if err != nil {
			recorder.finish(index, 0, "", "building upstream request failed")
			panic(http.ErrAbortHandler)
		}
		req.Header.Set("Content-Type", r.Header.Get("Content-Type"))
		req.Header.Set("User-Agent", r.Header.Get("User-Agent"))
		resp, err := upstream.Do(req)
		if err != nil {
			recorder.finish(index, 0, "", "upstream request failed")
			panic(http.ErrAbortHandler)
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			recorder.finish(index, resp.StatusCode, "", "reading upstream response failed")
			panic(http.ErrAbortHandler)
		}
		var payload map[string]interface{}
		_ = json.Unmarshal(body, &payload)
		configId, _ := payload["ConfigId"].(string)
		recorder.finish(index, resp.StatusCode, configId, "")
		dropCreateResponse := false
		if action == "CreateExplicitProxyConfig" {
			firstToken := recorder.createAttempts()[0].ClientToken
			dropCreateResponse = (!doubleFailure && ordinal == 1) || (doubleFailure && r.Form.Get("ClientToken") == firstToken)
		}
		// Hide the selected real Create responses until cancellation; recovery gets an independent budget.
		if dropCreateResponse {
			select {
			case <-r.Context().Done():
			case <-time.After(15 * time.Second):
			}
			panic(http.ErrAbortHandler)
		}
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)
	return server, recorder
}

func testAccCloudFirewallExplicitProxyConfigIDsWithName(name string) ([]string, error) {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	items, _, err := cloudfirewall.NewService(client).ListCloudFirewallExplicitProxyConfigs(context.Background())
	if err != nil {
		return nil, fmt.Errorf("listing explicit proxy configs: %v", connectivity.RedactLogValue(err))
	}
	var ids []string
	for _, item := range items {
		if item["ConfigName"] != name {
			continue
		}
		id, _ := item["ConfigId"].(string)
		ids = append(ids, id)
	}
	return ids, nil
}

func testAccCloudFirewallExplicitProxyConfigMissing(id string) error {
	if id == "" {
		return fmt.Errorf("cannot verify an empty ConfigId")
	}
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	_, err := cloudfirewall.NewService(client).DescribeCloudFirewallExplicitProxyConfig(context.Background(), id)
	if errs.IsProviderNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("describing explicit proxy config %s: %v", id, connectivity.RedactLogValue(err))
	}
	return fmt.Errorf("explicit proxy config %s still exists", id)
}

func testAccCloudFirewallExplicitProxyConfigDeleteKnown(t *testing.T, recorder *explicitProxyConfigCloudRecorder) {
	t.Helper()
	if err := testAccCloudFirewallExplicitProxyConfigDeleteKnownConfigs(recorder); err != nil {
		t.Errorf("cleaning up explicit proxy configs: %v", err)
	}
}

func testAccCloudFirewallExplicitProxyConfigDeleteKnownConfigs(recorder *explicitProxyConfigCloudRecorder) error {
	attempts := recorder.createAttempts()
	if len(attempts) == 0 {
		return nil
	}
	client, ok := acctest.Provider.Meta().(*connectivity.AliyunClient)
	if !ok || client == nil {
		return fmt.Errorf("provider is not configured")
	}
	var cleanupErrors []string
	seen := make(map[string]bool)
	for _, attempt := range attempts {
		if attempt.ConfigId == "" || seen[attempt.ConfigId] {
			continue
		}
		seen[attempt.ConfigId] = true
		if err := testAccCloudFirewallExplicitProxyConfigMissing(attempt.ConfigId); err == nil {
			continue
		}
		_, err := client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", "DeleteExplicitProxyConfig", nil, map[string]interface{}{
			"ConfigId": attempt.ConfigId,
		}, false, "")
		if errs.IsProviderNotFound(err) {
			continue
		}
		if err != nil {
			cleanupErrors = append(cleanupErrors, fmt.Sprintf("deleting %s: %v", attempt.ConfigId, connectivity.RedactLogValue(err)))
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err = testAccCloudFirewallExplicitProxyConfigWaitMissing(ctx, client, attempt.ConfigId)
		cancel()
		if err != nil {
			cleanupErrors = append(cleanupErrors, fmt.Sprintf("confirming deletion of %s: %v", attempt.ConfigId, err))
		}
	}
	if len(cleanupErrors) > 0 {
		return fmt.Errorf("%s", strings.Join(cleanupErrors, "; "))
	}
	return nil
}

func testAccCloudFirewallExplicitProxyConfigWaitMissing(ctx context.Context, client *connectivity.AliyunClient, id string) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		_, err := cloudfirewall.NewService(client).DescribeCloudFirewallExplicitProxyConfig(ctx, id)
		if errs.IsProviderNotFound(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("describing deleted config: %v", connectivity.RedactLogValue(err))
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("config remains present: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

func testAccAliCloudCloudFirewallExplicitProxyConfigRecoveryConfig(region, endpoint, name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region   = %q
  protocol = "HTTP"
  endpoints {
    cloudfw = %q
  }
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name = %q
  timeouts {
    create = "10s"
  }
}
`, region, endpoint, name)
}

func testAccCheckCloudFirewallExplicitProxyConfigExists(n string, v *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no explicit proxy config ID is set")
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := cloudfirewall.NewService(client).DescribeCloudFirewallExplicitProxyConfig(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		*v = object
		return testAccCheckCloudFirewallExplicitProxyConfigAttributes(object)
	}
}

// testAccCheckCloudFirewallExplicitProxyConfigAttributes asserts that the Get
// response really carries the fields the resource state is built from, so a
// contract drift between the model and the API surfaces in the checks and not
// only as an inconsistent state.
func testAccCheckCloudFirewallExplicitProxyConfigAttributes(object map[string]interface{}) error {
	for _, key := range []string{"ConfigId", "ConfigName", "DefaultAction", "AppIdEnabled", "Description"} {
		if _, ok := object[key]; !ok {
			return fmt.Errorf("explicit proxy config response does not contain %s, response: %v", key, object)
		}
	}
	return nil
}

// testAccCheckCloudFirewallExplicitProxyConfigServerRules asserts the rule
// list the Get response reports, position by position. A value the API kept
// from a previous apply is caught here even when the state hides it.
func testAccCheckCloudFirewallExplicitProxyConfigServerRules(v *map[string]interface{}, want []map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		raw, _ := (*v)["HeaderRewriteRules"].([]interface{})
		if len(raw) != len(want) {
			return fmt.Errorf("explicit proxy config reports %d header rewrite rule(s), want %d: %v", len(raw), len(want), (*v)["HeaderRewriteRules"])
		}
		for i, expected := range want {
			item, ok := raw[i].(map[string]interface{})
			if !ok {
				return fmt.Errorf("header rewrite rule %d has an unexpected shape: %v", i, raw[i])
			}
			for key, value := range expected {
				got, _ := item[key].(string)
				if got != value {
					return fmt.Errorf("header rewrite rule %d reports %s=%q, want %q", i, key, got, value)
				}
			}
		}
		return nil
	}
}

func testAccCheckCloudFirewallExplicitProxyConfigDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cloud_firewall_explicit_proxy_config" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		_, err := cloudfirewall.NewService(client).DescribeCloudFirewallExplicitProxyConfig(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				continue
			}
			return fmt.Errorf("describing explicit proxy config %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("explicit proxy config %s still exists", rs.Primary.ID)
	}
	return nil
}

// Minimal create config: only the required argument, so the first step proves
// the server defaults of the Optional+Computed attributes.
func testAccAliCloudCloudFirewallExplicitProxyConfigMinimalCreate(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name = var.name
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigBasic0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name    = var.name
  default_action = "ALLOW"
  app_id_enabled = true
  description    = var.name
}
`, name)
}

// The update step also renames the config (config_name carries the -update
// suffix) so the in-place rename path of UpdateExplicitProxyConfig is covered
// end to end: the update request must send ConfigName and the read-back must
// report the new name.
func testAccAliCloudCloudFirewallExplicitProxyConfigBasic0Update(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name    = "${var.name}-update"
  default_action = "MONITOR"
  app_id_enabled = false
  description    = "${var.name}-update"
}
`, name)
}

// Minimal config: every optional attribute except config_name is dropped after
// the update step, so the plan has to inherit the prior state values.
func testAccAliCloudCloudFirewallExplicitProxyConfigBasic0Minimal(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name = "${var.name}-update"
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigComplete0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name            = var.name
  default_action         = "DENY"
  app_id_enabled         = true
  description            = var.name
  header_rewrite_enabled = true

  header_rewrite_rules {
    type         = "ADD"
    header_name  = "X-Tf-Test-Add"
    header_value = "tf-test-value"
  }

  header_rewrite_rules {
    type        = "DELETE"
    header_name = "X-Tf-Test-Delete"
  }
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigComplete0Update(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name            = var.name
  default_action         = "DENY"
  app_id_enabled         = true
  description            = var.name
  header_rewrite_enabled = false

  header_rewrite_rules {
    type         = "ADD"
    header_name  = "X-Tf-Test-Add"
    header_value = "tf-test-value-updated"
  }
}
`, name)
}

// Retarget config changes the rule type and the header name at the same list
// position: the whole list is replaced, so both must be observable in the
// state and on the server.
func testAccAliCloudCloudFirewallExplicitProxyConfigComplete0Retarget(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name            = var.name
  default_action         = "DENY"
  app_id_enabled         = true
  description            = var.name
  header_rewrite_enabled = true

  header_rewrite_rules {
    type        = "DELETE"
    header_name = "X-Tf-Test-Retargeted"
  }
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigComplete0EmptyValues(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name            = var.name
  default_action         = "DENY"
  app_id_enabled         = true
  description            = ""
  header_rewrite_enabled = true

  header_rewrite_rules {
    type         = "DELETE"
    header_name  = "X-Tf-Test-Add"
    header_value = ""
  }
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigComplete0OrderBaseline(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name            = var.name
  default_action         = "DENY"
  app_id_enabled         = true
  description            = ""
  header_rewrite_enabled = true

  header_rewrite_rules {
    type         = "ADD"
    header_name  = "X-Tf-Test-Add"
    header_value = "tf-test-value-updated"
  }

  header_rewrite_rules {
    type         = "DELETE"
    header_name  = "X-Tf-Test-Delete"
    header_value = ""
  }
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigComplete0ReorderOnly(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name            = var.name
  default_action         = "DENY"
  app_id_enabled         = true
  description            = ""
  header_rewrite_enabled = true

  header_rewrite_rules {
    type         = "DELETE"
    header_name  = "X-Tf-Test-Delete"
    header_value = ""
  }

  header_rewrite_rules {
    type         = "ADD"
    header_name  = "X-Tf-Test-Add"
    header_value = "tf-test-value-updated"
  }
}
`, name)
}

func testAccAliCloudCloudFirewallExplicitProxyConfigComplete0NoRules(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name            = var.name
  default_action         = "DENY"
  app_id_enabled         = true
  description            = ""
  header_rewrite_enabled = true
}
`, name)
}

type explicitProxyConfigRecordedRequest struct {
	Action string
	Host   string
	Form   url.Values
}

type explicitProxyConfigRequestRecorder struct {
	mu       sync.Mutex
	requests []explicitProxyConfigRecordedRequest
}

func (r *explicitProxyConfigRequestRecorder) record(action, host string, form url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, explicitProxyConfigRecordedRequest{Action: action, Host: host, Form: form})
}

func (r *explicitProxyConfigRequestRecorder) snapshot() []explicitProxyConfigRecordedRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]explicitProxyConfigRecordedRequest(nil), r.requests...)
}

func (r *explicitProxyConfigRequestRecorder) count(action string) int {
	count := 0
	for _, request := range r.snapshot() {
		if request.Action == action {
			count++
		}
	}
	return count
}

var explicitProxyConfigSharedProxy struct {
	once     sync.Once
	url      string
	mu       sync.RWMutex
	handler  func(action string, form url.Values) map[string]interface{}
	recorder *explicitProxyConfigRequestRecorder
}

func explicitProxyConfigSetSharedProxyEnvironment(t *testing.T) {
	t.Helper()
	explicitProxyConfigSharedProxy.once.Do(func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "invalid form", http.StatusBadRequest)
				return
			}
			explicitProxyConfigSharedProxy.mu.RLock()
			handler := explicitProxyConfigSharedProxy.handler
			recorder := explicitProxyConfigSharedProxy.recorder
			explicitProxyConfigSharedProxy.mu.RUnlock()
			if handler == nil {
				http.Error(w, "unexpected proxied request", http.StatusBadGateway)
				return
			}
			action := r.Form.Get("Action")
			recorder.record(action, r.Host, r.Form)
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(handler(action, r.Form)); err != nil {
				http.Error(w, "encoding response", http.StatusInternalServerError)
			}
		}))
		explicitProxyConfigSharedProxy.url = server.URL
	})
	t.Setenv("HTTP_PROXY", explicitProxyConfigSharedProxy.url)
	t.Setenv("http_proxy", explicitProxyConfigSharedProxy.url)
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
}

func newExplicitProxyConfigTransportClient(t *testing.T, endpoint string) *connectivity.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building credential: %s", err)
	}
	var endpoints sync.Map
	endpoints.Store("cloudfw", endpoint)
	client, err := connectivity.NewClient(&connectivity.Config{
		SkipRegionValidation: true,
		RegionId:             "cn-hangzhou",
		Protocol:             "HTTP",
		AccountType:          "Normal",
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		Endpoints:            &endpoints,
		SignVersion:          &sync.Map{},
	})
	if err != nil {
		t.Fatalf("building transport client: %s", err)
	}
	return client
}

func newExplicitProxyConfigTestServer(t *testing.T, handler func(action string, form url.Values) map[string]interface{}) (*connectivity.AliyunClient, *explicitProxyConfigRequestRecorder) {
	t.Helper()
	explicitProxyConfigSetSharedProxyEnvironment(t)
	recorder := &explicitProxyConfigRequestRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %s", err)
		}
		action := r.Form.Get("Action")
		recorder.record(action, r.Host, r.Form)
		w.Header().Set("Content-Type", "application/json")
		response := handler(action, r.Form)
		if raw, ok := response["__raw"].(string); ok {
			_, _ = w.Write([]byte(raw))
			return
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("encoding response: %s", err)
		}
	}))
	t.Cleanup(server.Close)
	return newExplicitProxyConfigTransportClient(t, strings.TrimPrefix(server.URL, "http://")), recorder
}

func newExplicitProxyConfigTestProxy(t *testing.T, handler func(action string, form url.Values) map[string]interface{}) (*connectivity.AliyunClient, *explicitProxyConfigRequestRecorder) {
	t.Helper()
	explicitProxyConfigSetSharedProxyEnvironment(t)
	recorder := &explicitProxyConfigRequestRecorder{}
	explicitProxyConfigSharedProxy.mu.Lock()
	explicitProxyConfigSharedProxy.handler = handler
	explicitProxyConfigSharedProxy.recorder = recorder
	explicitProxyConfigSharedProxy.mu.Unlock()
	t.Cleanup(func() {
		explicitProxyConfigSharedProxy.mu.Lock()
		explicitProxyConfigSharedProxy.handler = nil
		explicitProxyConfigSharedProxy.recorder = nil
		explicitProxyConfigSharedProxy.mu.Unlock()
	})
	return newExplicitProxyConfigTransportClient(t, "cloudfw-default.invalid"), recorder
}

func newExplicitProxyConfigPublicResource(t *testing.T, client *connectivity.AliyunClient) fwresource.Resource {
	t.Helper()
	r := cloudfirewall.NewExplicitProxyConfigResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", resp.Diagnostics)
	}
	return r
}

func explicitProxyConfigResourceTestType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	var resp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", resp.Schema.Type().TerraformType(context.Background()))
	}
	return resp.Schema, objectType
}

func explicitProxyConfigTestValue(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

func explicitProxyConfigTestOverrides(base, overrides map[string]tftypes.Value) map[string]tftypes.Value {
	for name, value := range overrides {
		base[name] = value
	}
	return base
}

func explicitProxyConfigTestRulesValue(t *testing.T, objectType tftypes.Object, rules []map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	listType, ok := objectType.AttributeTypes["header_rewrite_rules"].(tftypes.List)
	if !ok {
		t.Fatalf("header_rewrite_rules type is %T", objectType.AttributeTypes["header_rewrite_rules"])
	}
	if rules == nil {
		return tftypes.NewValue(listType, nil)
	}
	ruleType, ok := listType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("header rewrite rule type is %T", listType.ElementType)
	}
	values := make([]tftypes.Value, 0, len(rules))
	for _, overrides := range rules {
		values = append(values, explicitProxyConfigTestValue(ruleType, overrides))
	}
	return tftypes.NewValue(listType, values)
}

func explicitProxyConfigTestRule(ruleType, headerName string, headerValue tftypes.Value) map[string]tftypes.Value {
	return map[string]tftypes.Value{
		"type":         tftypes.NewValue(tftypes.String, ruleType),
		"header_name":  tftypes.NewValue(tftypes.String, headerName),
		"header_value": headerValue,
	}
}

func explicitProxyConfigTestCreateValues(objectType tftypes.Object, planOverrides, configOverrides map[string]tftypes.Value) (tftypes.Value, tftypes.Value) {
	plan := explicitProxyConfigTestOverrides(map[string]tftypes.Value{
		"id":                     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"config_name":            tftypes.NewValue(tftypes.String, "test"),
		"default_action":         tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"app_id_enabled":         tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue),
		"description":            tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"header_rewrite_enabled": tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue),
	}, planOverrides)
	config := explicitProxyConfigTestOverrides(map[string]tftypes.Value{
		"config_name": tftypes.NewValue(tftypes.String, "test"),
	}, configOverrides)
	return explicitProxyConfigTestValue(objectType, plan), explicitProxyConfigTestValue(objectType, config)
}

func explicitProxyConfigTestAPIObject(id, name string) map[string]interface{} {
	return map[string]interface{}{
		"ConfigId":             id,
		"ConfigName":           name,
		"DefaultAction":        "ALLOW",
		"AppIdEnabled":         true,
		"Description":          name,
		"HeaderRewriteEnabled": false,
	}
}

func explicitProxyConfigTestStringAttribute(t *testing.T, state tfsdk.State, attributePath path.Path) types.String {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), attributePath, &value); diags.HasError() {
		t.Fatalf("reading state attribute %s: %v", attributePath, diags)
	}
	return value
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicCreateValidation(t *testing.T) {
	unknown := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	cases := []struct {
		name            string
		planOverrides   func(tftypes.Object) map[string]tftypes.Value
		configOverrides func(tftypes.Object) map[string]tftypes.Value
		wantDiagnostic  string
	}{
		{
			name: "required config name unknown",
			planOverrides: func(tftypes.Object) map[string]tftypes.Value {
				return map[string]tftypes.Value{"config_name": unknown}
			},
			configOverrides: func(tftypes.Object) map[string]tftypes.Value {
				return map[string]tftypes.Value{"config_name": unknown}
			},
			wantDiagnostic: "config_name",
		},
		{
			name: "configured optional value unknown",
			planOverrides: func(tftypes.Object) map[string]tftypes.Value {
				return map[string]tftypes.Value{"default_action": unknown}
			},
			configOverrides: func(tftypes.Object) map[string]tftypes.Value {
				return map[string]tftypes.Value{"default_action": unknown}
			},
			wantDiagnostic: "default_action",
		},
		{
			name: "ADD rule without value",
			planOverrides: func(objectType tftypes.Object) map[string]tftypes.Value {
				rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
					explicitProxyConfigTestRule("ADD", "X-Test", tftypes.NewValue(tftypes.String, nil)),
				})
				return map[string]tftypes.Value{"header_rewrite_rules": rules}
			},
			configOverrides: func(objectType tftypes.Object) map[string]tftypes.Value {
				rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
					explicitProxyConfigTestRule("ADD", "X-Test", tftypes.NewValue(tftypes.String, nil)),
				})
				return map[string]tftypes.Value{"header_rewrite_rules": rules}
			},
			wantDiagnostic: "must not be empty for an ADD rule",
		},
		{
			name: "DELETE rule with non-empty value",
			planOverrides: func(objectType tftypes.Object) map[string]tftypes.Value {
				rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
					explicitProxyConfigTestRule("DELETE", "X-Test", tftypes.NewValue(tftypes.String, "value")),
				})
				return map[string]tftypes.Value{"header_rewrite_rules": rules}
			},
			configOverrides: func(objectType tftypes.Object) map[string]tftypes.Value {
				rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
					explicitProxyConfigTestRule("DELETE", "X-Test", tftypes.NewValue(tftypes.String, "value")),
				})
				return map[string]tftypes.Value{"header_rewrite_rules": rules}
			},
			wantDiagnostic: "must not be set to a non-empty value",
		},
		{
			name: "rule value unknown",
			planOverrides: func(objectType tftypes.Object) map[string]tftypes.Value {
				rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
					explicitProxyConfigTestRule("ADD", "X-Test", unknown),
				})
				return map[string]tftypes.Value{"header_rewrite_rules": rules}
			},
			configOverrides: func(objectType tftypes.Object) map[string]tftypes.Value {
				rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
					explicitProxyConfigTestRule("ADD", "X-Test", unknown),
				})
				return map[string]tftypes.Value{"header_rewrite_rules": rules}
			},
			wantDiagnostic: "header_rewrite_rules.0.header_value",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
				return map[string]interface{}{}
			})
			r := newExplicitProxyConfigPublicResource(t, client)
			resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
			plan, config := explicitProxyConfigTestCreateValues(objectType, tc.planOverrides(objectType), tc.configOverrides(objectType))
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
			r.Create(context.Background(), fwresource.CreateRequest{
				Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
				Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
			}, resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantDiagnostic) {
				t.Fatalf("diagnostics %v do not contain %q", resp.Diagnostics, tc.wantDiagnostic)
			}
			if got := len(recorder.snapshot()); got != 0 {
				t.Fatalf("local validation sent %d requests", got)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicCreateAllowsUnsetComputed(t *testing.T) {
	client, recorder := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
		if action == "CreateExplicitProxyConfig" {
			return map[string]interface{}{"ConfigId": "id-1"}
		}
		return explicitProxyConfigTestAPIObject("id-1", "test")
	})
	r := newExplicitProxyConfigPublicResource(t, client)
	resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
	plan, config := explicitProxyConfigTestCreateValues(objectType, nil, nil)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("creating minimal config: %v", resp.Diagnostics)
	}
	if got := recorder.count("CreateExplicitProxyConfig"); got != 1 {
		t.Fatalf("Create calls = %d, want 1", got)
	}
	if got := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("id")).ValueString(); got != "id-1" {
		t.Fatalf("id = %q, want id-1", got)
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigCreateRedactsMissingIDResponse(t *testing.T) {
	secrets := []string{"synthetic-access-key", "synthetic-signature", "synthetic-token"}
	client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
		return map[string]interface{}{
			"Echo":          "https://cloudfw.example/?AccessKeyId=synthetic-access-key&Signature=synthetic-signature&SecurityToken=synthetic-token",
			"AccessKeyId":   secrets[0],
			"SecurityToken": secrets[2],
		}
	})
	r := newExplicitProxyConfigPublicResource(t, client)
	resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
	plan, config := explicitProxyConfigTestCreateValues(objectType, nil, nil)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	message := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(message, "no ConfigId") {
		t.Fatalf("missing ConfigId was not diagnosed: %v", resp.Diagnostics)
	}
	for _, secret := range secrets {
		if strings.Contains(message, secret) {
			t.Fatalf("diagnostic exposes synthetic secret %q", secret)
		}
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicUpdateValidation(t *testing.T) {
	t.Run("required config name unknown sends no request", func(t *testing.T) {
		client, recorder := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
			return map[string]interface{}{}
		})
		r := newExplicitProxyConfigPublicResource(t, client)
		resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
		state := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "before"),
		})
		plan := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		})
		config := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
			"config_name": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		})
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, State: tfsdk.State{Schema: resourceSchema, Raw: state}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		}, resp)
		if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "config_name") {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		if got := len(recorder.snapshot()); got != 0 {
			t.Fatalf("unknown config_name sent %d requests", got)
		}
	})

	t.Run("block removal has a pre-write diagnostic", func(t *testing.T) {
		client, recorder := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
			return map[string]interface{}{}
		})
		r := newExplicitProxyConfigPublicResource(t, client)
		resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
		stateRules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
			explicitProxyConfigTestRule("DELETE", "X-Test", tftypes.NewValue(tftypes.String, nil)),
		})
		state := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"), "header_rewrite_rules": stateRules,
		})
		plan := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"),
		})
		config := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
			"config_name": tftypes.NewValue(tftypes.String, "test"),
		})
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, State: tfsdk.State{Schema: resourceSchema, Raw: state}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		}, resp)
		message := fmt.Sprint(resp.Diagnostics)
		if !resp.Diagnostics.HasError() || !strings.Contains(message, "No update request was sent and no other attributes were changed") {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		if strings.Contains(message, "the API kept") {
			t.Fatalf("pre-write rejection reused the read-back diagnostic: %v", resp.Diagnostics)
		}
		if got := len(recorder.snapshot()); got != 0 {
			t.Fatalf("block removal sent %d requests", got)
		}
	})
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicUpdateDeleteEmptyValue(t *testing.T) {
	client, recorder := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
		if action == "UpdateExplicitProxyConfig" {
			return map[string]interface{}{}
		}
		object := explicitProxyConfigTestAPIObject("id-1", "test")
		object["HeaderRewriteRules"] = []interface{}{
			map[string]interface{}{"Type": "DELETE", "HeaderName": "X-Test"},
		}
		return object
	})
	r := newExplicitProxyConfigPublicResource(t, client)
	resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
	state := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"),
	})
	rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
		explicitProxyConfigTestRule("DELETE", "X-Test", tftypes.NewValue(tftypes.String, "")),
	})
	plan := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"), "header_rewrite_rules": rules,
	})
	config := explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
		"config_name": tftypes.NewValue(tftypes.String, "test"), "header_rewrite_rules": rules,
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, State: tfsdk.State{Schema: resourceSchema, Raw: state}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("updating DELETE empty value: %v", resp.Diagnostics)
	}
	var update *explicitProxyConfigRecordedRequest
	for _, request := range recorder.snapshot() {
		if request.Action == "UpdateExplicitProxyConfig" {
			update = &request
		}
	}
	if update == nil {
		t.Fatal("UpdateExplicitProxyConfig was not called")
	}
	var wireRules []map[string]interface{}
	if err := json.Unmarshal([]byte(update.Form.Get("HeaderRewriteRules")), &wireRules); err != nil {
		t.Fatalf("decoding captured rules: %s", err)
	}
	if len(wireRules) != 1 {
		t.Fatalf("captured %d rules, want 1", len(wireRules))
	}
	if _, ok := wireRules[0]["HeaderValue"]; ok {
		t.Fatalf("DELETE empty value was sent: %v", wireRules[0])
	}
	value := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("header_rewrite_rules").AtListIndex(0).AtName("header_value"))
	if value.IsNull() || value.ValueString() != "" {
		t.Fatalf("applied state did not retain explicit empty value: %v", value)
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigCreateReadbackMismatchMessage(t *testing.T) {
	client, _ := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
		if action == "CreateExplicitProxyConfig" {
			return map[string]interface{}{"ConfigId": "id-1"}
		}
		return explicitProxyConfigTestAPIObject("id-1", "test")
	})
	r := newExplicitProxyConfigPublicResource(t, client)
	resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
	rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
		explicitProxyConfigTestRule("ADD", "X-Test", tftypes.NewValue(tftypes.String, "value")),
	})
	plan, config := explicitProxyConfigTestCreateValues(objectType,
		map[string]tftypes.Value{"header_rewrite_rules": rules}, map[string]tftypes.Value{"header_rewrite_rules": rules})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	message := fmt.Sprint(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(message, "server reported a different header rewrite rule list") {
		t.Fatalf("unexpected read-back diagnostics: %v", resp.Diagnostics)
	}
	if got := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("id")).ValueString(); got != "id-1" {
		t.Fatalf("created ID was not retained: %q", got)
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigCreateRejectsReorderedReadback(t *testing.T) {
	client, _ := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
		if action == "CreateExplicitProxyConfig" {
			return map[string]interface{}{"ConfigId": "id-1"}
		}
		object := explicitProxyConfigTestAPIObject("id-1", "test")
		object["HeaderRewriteRules"] = []interface{}{
			map[string]interface{}{"Type": "DELETE", "HeaderName": "X-Delete"},
			map[string]interface{}{"Type": "ADD", "HeaderName": "X-Add", "HeaderValue": "value"},
		}
		return object
	})
	r := newExplicitProxyConfigPublicResource(t, client)
	resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
	rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
		explicitProxyConfigTestRule("ADD", "X-Add", tftypes.NewValue(tftypes.String, "value")),
		explicitProxyConfigTestRule("DELETE", "X-Delete", tftypes.NewValue(tftypes.String, "")),
	})
	plan, config := explicitProxyConfigTestCreateValues(objectType,
		map[string]tftypes.Value{"header_rewrite_rules": rules}, map[string]tftypes.Value{"header_rewrite_rules": rules})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
	}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "server reported a different header rewrite rule list") {
		t.Fatalf("reordered read-back was accepted as applied: %v", resp.Diagnostics)
	}
	if got := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("id")).ValueString(); got != "id-1" {
		t.Fatalf("created ID was not retained: %q", got)
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicReadStateRules(t *testing.T) {
	cases := []struct {
		name       string
		priorValue tftypes.Value
		wantNull   bool
	}{
		{name: "non-empty prior is not restored", priorValue: tftypes.NewValue(tftypes.String, "old"), wantNull: true},
		{name: "explicit empty prior is preserved", priorValue: tftypes.NewValue(tftypes.String, ""), wantNull: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
				object := explicitProxyConfigTestAPIObject("id-1", "test")
				object["HeaderRewriteRules"] = []interface{}{map[string]interface{}{"Type": "DELETE", "HeaderName": "X-Test"}}
				return object
			})
			r := newExplicitProxyConfigPublicResource(t, client)
			resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
			rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
				explicitProxyConfigTestRule("DELETE", "X-Test", tc.priorValue),
			})
			state := tfsdk.State{Schema: resourceSchema, Raw: explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"), "header_rewrite_rules": rules,
			})}
			resp := &fwresource.ReadResponse{State: state}
			r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("reading state: %v", resp.Diagnostics)
			}
			value := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("header_rewrite_rules").AtListIndex(0).AtName("header_value"))
			if value.IsNull() != tc.wantNull {
				t.Fatalf("header_value null = %v, want %v", value.IsNull(), tc.wantNull)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicReadReorderedRules(t *testing.T) {
	client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
		object := explicitProxyConfigTestAPIObject("id-1", "test")
		object["HeaderRewriteRules"] = []interface{}{
			map[string]interface{}{"Type": "DELETE", "HeaderName": "X-Delete"},
			map[string]interface{}{"Type": "ADD", "HeaderName": "X-Add", "HeaderValue": "value"},
		}
		return object
	})
	r := newExplicitProxyConfigPublicResource(t, client)
	resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
	rules := explicitProxyConfigTestRulesValue(t, objectType, []map[string]tftypes.Value{
		explicitProxyConfigTestRule("ADD", "X-Add", tftypes.NewValue(tftypes.String, "value")),
		explicitProxyConfigTestRule("DELETE", "X-Delete", tftypes.NewValue(tftypes.String, "")),
	})
	state := tfsdk.State{Schema: resourceSchema, Raw: explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"), "header_rewrite_rules": rules,
	})}
	resp := &fwresource.ReadResponse{State: state}
	r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading reordered rules: %v", resp.Diagnostics)
	}
	if got := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("header_rewrite_rules").AtListIndex(0).AtName("header_name")).ValueString(); got != "X-Delete" {
		t.Fatalf("first rule = %q, want server order X-Delete", got)
	}
	if got := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("header_rewrite_rules").AtListIndex(0).AtName("header_value")); !got.IsNull() {
		t.Fatalf("out-of-band order and empty-value drift were hidden: %v", got)
	}
	if got := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("header_rewrite_rules").AtListIndex(1).AtName("header_name")).ValueString(); got != "X-Add" {
		t.Fatalf("second rule = %q, want server order X-Add", got)
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicReadIdentityAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(map[string]interface{})
		want   string
	}{
		{name: "missing ConfigId", mutate: func(object map[string]interface{}) { delete(object, "ConfigId") }, want: "returned no ConfigId"},
		{name: "different ConfigId", mutate: func(object map[string]interface{}) { object["ConfigId"] = "other" }, want: "for requested config"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
				object := explicitProxyConfigTestAPIObject("id-1", "test")
				tc.mutate(object)
				return object
			})
			r := newExplicitProxyConfigPublicResource(t, client)
			resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
			state := tfsdk.State{Schema: resourceSchema, Raw: explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"),
			})}
			resp := &fwresource.ReadResponse{State: state}
			r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.want) {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if got := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("id")).ValueString(); got != "id-1" {
				t.Fatalf("state identity changed to %q", got)
			}
		})
	}

	for _, tc := range []struct {
		name        string
		code        string
		message     string
		statusCode  int
		wantRemoved bool
	}{
		{name: "ResourceNotFound removes state", code: "ResourceNotFound", message: "missing", statusCode: 404, wantRemoved: true},
		{name: "empty code does not remove state", code: "", message: "request failed", statusCode: 400},
		{name: "non ResourceNotFound 404 does not remove state", code: "InvalidAction", message: "action not supported", statusCode: 404},
		{name: "NotFound message does not remove state", code: "InvalidParameter", message: "NotFound in unrelated metadata", statusCode: 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
				response := map[string]interface{}{"Code": tc.code, "Message": tc.message, "StatusCode": tc.statusCode}
				return response
			})
			r := newExplicitProxyConfigPublicResource(t, client)
			resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
			state := tfsdk.State{Schema: resourceSchema, Raw: explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"),
			})}
			resp := &fwresource.ReadResponse{State: state}
			r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
			if resp.State.Raw.IsNull() != tc.wantRemoved {
				t.Fatalf("state removed = %v, want %v", resp.State.Raw.IsNull(), tc.wantRemoved)
			}
			if resp.Diagnostics.HasError() == tc.wantRemoved {
				t.Fatalf("unexpected diagnostics for removal expectation %v: %v", tc.wantRemoved, resp.Diagnostics)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicDeleteNotFound(t *testing.T) {
	for _, tc := range []struct {
		name           string
		deleteResponse map[string]interface{}
		getResponse    map[string]interface{}
		wantError      bool
		wantGetCalls   int
	}{
		{
			name:           "ResourceNotFound is idempotent",
			deleteResponse: map[string]interface{}{"Code": "ResourceNotFound", "Message": "missing", "StatusCode": 404},
		},
		{
			name:           "non ResourceNotFound 404 is an error",
			deleteResponse: map[string]interface{}{"Code": "InvalidAction", "Message": "action not supported", "StatusCode": 404},
			wantError:      true,
		},
		{
			name:           "NotFound message is an error",
			deleteResponse: map[string]interface{}{"Code": "InvalidParameter", "Message": "NotFound in unrelated metadata", "StatusCode": 400},
			wantError:      true,
		},
		{
			name:           "delete poll rejects non ResourceNotFound 404",
			deleteResponse: map[string]interface{}{"Success": true},
			getResponse:    map[string]interface{}{"Code": "InvalidAction", "Message": "action not supported", "StatusCode": 404},
			wantError:      true,
			wantGetCalls:   1,
		},
		{
			name:           "delete poll accepts ResourceNotFound",
			deleteResponse: map[string]interface{}{"Success": true},
			getResponse:    map[string]interface{}{"Code": "ResourceNotFound", "Message": "missing", "StatusCode": 404},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
				if action == "DeleteExplicitProxyConfig" {
					return tc.deleteResponse
				}
				return tc.getResponse
			})
			r := newExplicitProxyConfigPublicResource(t, client)
			resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
			state := tfsdk.State{Schema: resourceSchema, Raw: explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"),
			})}
			resp := &fwresource.DeleteResponse{State: state}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, resp)
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("diagnostics error = %v, want %v: %v", resp.Diagnostics.HasError(), tc.wantError, resp.Diagnostics)
			}
			if got := recorder.count("DeleteExplicitProxyConfig"); got != 1 {
				t.Fatalf("Delete calls = %d, want 1", got)
			}
			wantGetCalls := tc.wantGetCalls
			if tc.getResponse != nil {
				wantGetCalls = 1
			}
			if got := recorder.count("GetExplicitProxyConfig"); got != wantGetCalls {
				t.Fatalf("Get calls = %d, want %d", got, wantGetCalls)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigPublicReadNumericBooleans(t *testing.T) {
	client, _ := newExplicitProxyConfigTestServer(t, func(string, url.Values) map[string]interface{} {
		object := explicitProxyConfigTestAPIObject("id-1", "test")
		object["AppIdEnabled"] = 1
		object["HeaderRewriteEnabled"] = 0
		return object
	})
	r := newExplicitProxyConfigPublicResource(t, client)
	resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
	state := tfsdk.State{Schema: resourceSchema, Raw: explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"),
	})}
	resp := &fwresource.ReadResponse{State: state}
	r.Read(context.Background(), fwresource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading numeric booleans: %v", resp.Diagnostics)
	}
	for name, want := range map[string]bool{"app_id_enabled": true, "header_rewrite_enabled": false} {
		var value types.Bool
		if diags := resp.State.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
			t.Fatalf("reading %s: %v", name, diags)
		}
		if value.IsNull() || value.IsUnknown() || value.ValueBool() != want {
			t.Fatalf("%s = %v, want %t", name, value, want)
		}
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigDoubleFailurePostTestRequiresAccOptIn(t *testing.T) {
	t.Setenv("TF_ACC", "")
	recorder := &explicitProxyConfigCloudRecorder{}
	testAccCloudFirewallExplicitProxyConfigDoubleFailurePostTest(t, recorder, "unused")
	if got := len(recorder.snapshot()); got != 0 {
		t.Fatalf("no-ACC cleanup recorded %d unexpected upstream attempts", got)
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigCreateRecovery(t *testing.T) {
	for _, tc := range []struct {
		name               string
		createResponse     map[string]interface{}
		transportError     bool
		recoveryLoss       bool
		recoveryListIds    []string
		cancelCreate       bool
		cancelBeforeCreate bool
		expireBeforeCreate bool
		createDelay        time.Duration
		contextTimeout     time.Duration
		wantId             string
		wantDiagnostic     string
		wantCreateCalls    int
		wantGetCalls       int
		wantListCalls      int
		wantSuccess        bool
	}{
		{
			name:            "transport loss recovers with the same client token",
			transportError:  true,
			contextTimeout:  50 * time.Millisecond,
			wantId:          "id-recovered",
			wantDiagnostic:  "recovered ConfigId",
			wantCreateCalls: 2,
		},
		{
			name:            "double transport loss reports candidate IDs without adoption",
			transportError:  true,
			recoveryLoss:    true,
			recoveryListIds: []string{"id-list-candidate"},
			contextTimeout:  50 * time.Millisecond,
			wantDiagnostic:  "id-list-candidate",
			wantCreateCalls: 2,
			wantListCalls:   1,
		},
		{
			name:            "double transport loss reports but does not adopt a pre-existing same-name config",
			transportError:  true,
			recoveryLoss:    true,
			contextTimeout:  50 * time.Millisecond,
			wantDiagnostic:  "external-id",
			wantCreateCalls: 2,
			wantListCalls:   1,
		},
		{
			name:            "double transport loss reports all ambiguous candidates without adoption",
			transportError:  true,
			recoveryLoss:    true,
			recoveryListIds: []string{"id-new-1", "id-new-2"},
			contextTimeout:  50 * time.Millisecond,
			wantDiagnostic:  "external-id, id-new-1, id-new-2",
			wantCreateCalls: 2,
			wantListCalls:   1,
		},
		{
			name:            "missing ConfigId recovers with the same client token",
			createResponse:  map[string]interface{}{"Success": true},
			wantId:          "id-recovered",
			wantDiagnostic:  "recovered ConfigId",
			wantCreateCalls: 2,
		},
		{
			name:            "undecodable response recovers with the same client token",
			createResponse:  map[string]interface{}{"__raw": "not-json"},
			contextTimeout:  50 * time.Millisecond,
			wantId:          "id-recovered",
			wantDiagnostic:  "recovered ConfigId",
			wantCreateCalls: 2,
		},
		{
			name:            "decoded 5xx recovers with the same client token after the retry budget ends",
			createResponse:  map[string]interface{}{"Code": "ServiceUnavailable", "Message": "temporary failure", "StatusCode": 503},
			contextTimeout:  50 * time.Millisecond,
			wantId:          "id-recovered",
			wantDiagnostic:  "recovered ConfigId",
			wantCreateCalls: 2,
		},
		{
			name:            "post send cancellation recovers with independent context",
			cancelCreate:    true,
			createResponse:  map[string]interface{}{"ConfigId": "id-unobserved"},
			wantId:          "id-recovered",
			wantDiagnostic:  "recovered ConfigId",
			wantCreateCalls: 2,
		},
		{
			name:            "expired write context gets independent recovery budget",
			createDelay:     100 * time.Millisecond,
			contextTimeout:  50 * time.Millisecond,
			createResponse:  map[string]interface{}{"ConfigId": "id-unobserved"},
			wantId:          "id-recovered",
			wantDiagnostic:  "recovered ConfigId",
			wantCreateCalls: 2,
		},
		{
			name:               "pre-send cancellation returns without recovery or adoption",
			cancelBeforeCreate: true,
			wantDiagnostic:     "context canceled",
			wantCreateCalls:    0,
		},
		{
			name:               "pre-send expired deadline returns without recovery",
			expireBeforeCreate: true,
			wantDiagnostic:     "context deadline exceeded",
			wantCreateCalls:    0,
		},
		{
			name:            "throttling retries with the same token and then succeeds",
			createResponse:  map[string]interface{}{"Code": "Throttling", "Message": "request was throttled", "StatusCode": 429},
			wantId:          "id-recovered",
			wantCreateCalls: 2,
			wantGetCalls:    1,
			wantSuccess:     true,
		},
		{
			name:            "business rejection does not retry or search for adoption",
			createResponse:  map[string]interface{}{"Code": "InvalidParameter", "Message": "duplicate config name", "StatusCode": 400},
			wantDiagnostic:  "InvalidParameter",
			wantCreateCalls: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			var cancel context.CancelFunc
			if tc.cancelCreate || tc.cancelBeforeCreate {
				ctx, cancel = context.WithCancel(ctx)
			}
			if tc.contextTimeout > 0 {
				ctx, cancel = context.WithTimeout(ctx, tc.contextTimeout)
			}
			if tc.expireBeforeCreate {
				ctx, cancel = context.WithDeadline(ctx, time.Now().Add(-time.Second))
			}
			if cancel != nil {
				defer cancel()
			}
			if tc.cancelBeforeCreate {
				cancel()
			}
			var client *connectivity.AliyunClient
			var recorder *explicitProxyConfigRequestRecorder
			client, recorder = newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
				if action == "GetExplicitProxyConfig" {
					return explicitProxyConfigTestAPIObject("id-recovered", "test")
				}
				if action == "ListExplicitProxyConfigs" {
					configs := []interface{}{
						map[string]interface{}{"ConfigId": "external-id", "ConfigName": "test", "CreationTime": fmt.Sprint(time.Now().Unix())},
					}
					if recorder.count("CreateExplicitProxyConfig") >= 2 {
						for _, configId := range tc.recoveryListIds {
							configs = append(configs, map[string]interface{}{"ConfigId": configId, "ConfigName": "test"})
						}
					}
					return map[string]interface{}{"Configs": configs, "TotalCount": len(configs)}
				}
				attempt := recorder.count("CreateExplicitProxyConfig")
				if tc.cancelBeforeCreate || tc.expireBeforeCreate {
					return map[string]interface{}{"ConfigId": "id-recovered"}
				}
				if attempt > 1 {
					if tc.recoveryLoss {
						panic(http.ErrAbortHandler)
					}
					return map[string]interface{}{"ConfigId": "id-recovered"}
				}
				if tc.transportError {
					panic(http.ErrAbortHandler)
				}
				if tc.cancelCreate {
					cancel()
				}
				if tc.createDelay > 0 {
					time.Sleep(tc.createDelay)
				}
				return tc.createResponse
			})
			r := newExplicitProxyConfigPublicResource(t, client)
			resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
			plan, config := explicitProxyConfigTestCreateValues(objectType, nil, nil)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
			r.Create(ctx, fwresource.CreateRequest{
				Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
			}, resp)
			message := fmt.Sprint(resp.Diagnostics)
			if tc.wantSuccess {
				if resp.Diagnostics.HasError() {
					t.Fatalf("idempotent retry did not succeed: %v", resp.Diagnostics)
				}
			} else if !resp.Diagnostics.HasError() || !strings.Contains(message, tc.wantDiagnostic) {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			requests := recorder.snapshot()
			var tokens []string
			for _, request := range requests {
				if request.Action == "CreateExplicitProxyConfig" {
					token := request.Form.Get("ClientToken")
					if token == "" {
						t.Fatal("Create request has no ClientToken")
					}
					tokens = append(tokens, token)
				}
			}
			if len(tokens) != tc.wantCreateCalls {
				t.Fatalf("Create calls = %d, want %d", len(tokens), tc.wantCreateCalls)
			}
			for i, token := range tokens {
				if i > 0 && token != tokens[0] {
					t.Fatalf("ClientToken changed across idempotent recovery: %q != %q", token, tokens[0])
				}
			}
			if got := recorder.count("ListExplicitProxyConfigs"); got != tc.wantListCalls {
				t.Fatalf("List calls = %d, want %d", got, tc.wantListCalls)
			}
			if got := recorder.count("GetExplicitProxyConfig"); got != tc.wantGetCalls {
				t.Fatalf("Get calls = %d, want %d", got, tc.wantGetCalls)
			}
			if got := recorder.count("DeleteExplicitProxyConfig"); got != 0 {
				t.Fatalf("Delete calls = %d, recovery must never delete an unowned candidate", got)
			}
			if tc.wantId == "" {
				value := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("id"))
				if !value.IsUnknown() {
					t.Fatalf("state id was adopted unexpectedly: %v", value)
				}
				return
			}
			if got := explicitProxyConfigTestStringAttribute(t, resp.State, path.Root("id")).ValueString(); got != tc.wantId {
				t.Fatalf("recovered state id = %q, want %q", got, tc.wantId)
			}
		})
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigDeletePollRetriesTransientOnce(t *testing.T) {
	getCalls := 0
	client, _ := newExplicitProxyConfigTestServer(t, func(action string, form url.Values) map[string]interface{} {
		if action == "DeleteExplicitProxyConfig" {
			return map[string]interface{}{"Success": true}
		}
		getCalls++
		if getCalls == 1 {
			return map[string]interface{}{"Code": "ServiceUnavailable", "Message": "temporary failure", "StatusCode": 503}
		}
		return map[string]interface{}{"Code": "ResourceNotFound", "Message": "missing", "StatusCode": 404}
	})
	r := newExplicitProxyConfigPublicResource(t, client)
	resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
	state := tfsdk.State{Schema: resourceSchema, Raw: explicitProxyConfigTestValue(objectType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "id-1"), "config_name": tftypes.NewValue(tftypes.String, "test"),
	})}
	resp := &fwresource.DeleteResponse{State: state}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("delete poll did not use the inner transient retry: %v", resp.Diagnostics)
	}
	if getCalls != 2 {
		t.Fatalf("Get calls = %d, want one transient retry", getCalls)
	}
}

func TestUnitAliCloudCloudFirewallExplicitProxyConfigTransportFallback(t *testing.T) {
	t.Run("numeric 202 falls back exactly once through real transport", func(t *testing.T) {
		createCalls := 0
		client, recorder := newExplicitProxyConfigTestProxy(t, func(action string, form url.Values) map[string]interface{} {
			if action == "CreateExplicitProxyConfig" {
				createCalls++
				if createCalls == 1 {
					return map[string]interface{}{"Code": 202, "Message": "not buy user", "StatusCode": 400}
				}
				return map[string]interface{}{"ConfigId": "id-fallback"}
			}
			return explicitProxyConfigTestAPIObject("id-fallback", "test")
		})
		r := newExplicitProxyConfigPublicResource(t, client)
		resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
		plan, config := explicitProxyConfigTestCreateValues(objectType, nil, nil)
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("creating through endpoint fallback: %v", resp.Diagnostics)
		}
		var hosts []string
		for _, request := range recorder.snapshot() {
			if request.Action == "CreateExplicitProxyConfig" {
				hosts = append(hosts, request.Host)
			}
		}
		if len(hosts) != 2 || hosts[0] != "cloudfw-default.invalid" || hosts[1] != connectivity.CloudFirewallOpenAPIEndpointControlPolicy {
			t.Fatalf("fallback hosts = %v", hosts)
		}
		if got := recorder.count("GetExplicitProxyConfig"); got != 1 {
			t.Fatalf("Get calls = %d, want 1", got)
		}
	})

	t.Run("second not buy response stops", func(t *testing.T) {
		client, recorder := newExplicitProxyConfigTestProxy(t, func(string, url.Values) map[string]interface{} {
			return map[string]interface{}{"Code": 202, "Message": "not buy user"}
		})
		r := newExplicitProxyConfigPublicResource(t, client)
		resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
		plan, config := explicitProxyConfigTestCreateValues(objectType, nil, nil)
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("second not buy response unexpectedly succeeded")
		}
		if message := fmt.Sprint(resp.Diagnostics); !strings.Contains(message, "not buy user") {
			t.Fatalf("terminal diagnostic does not contain the user-facing not buy user text: %v", resp.Diagnostics)
		}
		if got := recorder.count("CreateExplicitProxyConfig"); got != 2 {
			t.Fatalf("Create calls = %d, want exactly 2", got)
		}
		if got := recorder.count("GetExplicitProxyConfig"); got != 0 {
			t.Fatalf("unexpected Get calls after terminal failure: %d", got)
		}
	})

	t.Run("unrelated business error does not fall back", func(t *testing.T) {
		client, recorder := newExplicitProxyConfigTestProxy(t, func(string, url.Values) map[string]interface{} {
			return map[string]interface{}{"Code": "InvalidParameter", "Message": "bad request"}
		})
		r := newExplicitProxyConfigPublicResource(t, client)
		resourceSchema, objectType := explicitProxyConfigResourceTestType(t, r)
		plan, config := explicitProxyConfigTestCreateValues(objectType, nil, nil)
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Plan: tfsdk.Plan{Schema: resourceSchema, Raw: plan}, Config: tfsdk.Config{Schema: resourceSchema, Raw: config},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("unrelated business error unexpectedly succeeded")
		}
		if got := recorder.count("CreateExplicitProxyConfig"); got != 1 {
			t.Fatalf("Create calls = %d, want 1", got)
		}
	})
}
