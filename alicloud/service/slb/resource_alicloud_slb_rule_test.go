package slb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	slbsdk "github.com/aliyun/alibaba-cloud-sdk-go/services/slb"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/slb"
	"github.com/hashicorp/go-cty/cty"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAliCloudSLBRuleUpdate(t *testing.T) {
	var v *slbsdk.DescribeRuleAttributeResponse
	resourceId := "alicloud_slb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, ruleMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccSlbRuleBasic%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbRuleBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_protection_validation": "false",
					"load_balancer_id":             "${alicloud_slb_load_balancer.default.id}",
					"frontend_port":                "${alicloud_slb_listener.default.frontend_port}",
					"domain":                       "*.aliyun.com",
					"url":                          "/image",
					"server_group_id":              "${alicloud_slb_server_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				// listener_sync on: threshold values of 1 pass local plan
				// validation and are not rejected; diffs stay suppressed
				// because the rule inherits the listener settings
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold":   "1",
					"unhealthy_threshold": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_sync": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_sync": "off",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session":      "on",
					"sticky_session_type": "server",
					"cookie":              "23ffsa",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session":      "on",
						"sticky_session_type": "server",
						"cookie":              "23ffsa",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_http_code": "http_2xx",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_http_code": "http_2xx",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_uri": "/test1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_uri": "/test1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_connect_port": "90",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_connect_port": "90",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_timeout": "20",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_timeout": "20",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold": "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"unhealthy_threshold": "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"unhealthy_threshold": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": "wrr",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": "wrr",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_domain": "test1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_domain": "test1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cookie": "23ffsa1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cookie": "23ffsa1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cookie_timeout":      "100",
					"sticky_session_type": "insert",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_type": "insert",
						"cookie_timeout":      "100",
						"cookie":              "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cookie_timeout": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cookie_timeout": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check":              "off",
						"health_check_http_code":    "",
						"health_check_interval":     "0",
						"health_check_domain":       "",
						"health_check_uri":          "",
						"health_check_connect_port": "0",
						"health_check_timeout":      "0",
						"healthy_threshold":         "0",
						"unhealthy_threshold":       "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session":      "off",
						"sticky_session_type": "",
						"cookie_timeout":      "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": "${var.name}_change",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name + "_change",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_id": "${alicloud_slb_server_group.backup.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_sync":             "off",
					"health_check":              "on",
					"health_check_connect_port": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check":           "on",
						"health_check_http_code": "http_2xx",
						"health_check_interval":  "20",
						"health_check_domain":    "test1",
						"health_check_uri":       "/test1",
						"health_check_timeout":   "20",
						"healthy_threshold":      "5",
						"unhealthy_threshold":    "5",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_sync":             "off",
					"health_check":              "on",
					"health_check_interval":     "0",
					"health_check_timeout":      "10",
					"healthy_threshold":         "3",
					"unhealthy_threshold":       "3",
					"health_check_connect_port": "80",
				}),
				ExpectError: regexp.MustCompile("health_check_interval.*greater than 0"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_sync":             "off",
					"health_check":              "on",
					"health_check_interval":     "10",
					"health_check_timeout":      "0",
					"healthy_threshold":         "3",
					"unhealthy_threshold":       "3",
					"health_check_connect_port": "80",
				}),
				ExpectError: regexp.MustCompile("health_check_timeout.*greater than 0"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_sync":             "off",
					"health_check":              "on",
					"health_check_interval":     "10",
					"health_check_timeout":      "10",
					"healthy_threshold":         "3",
					"unhealthy_threshold":       "3",
					"health_check_connect_port": "0",
				}),
				ExpectError: regexp.MustCompile("health_check_connect_port.*greater than 0"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_sync":             "off",
					"health_check":              "on",
					"health_check_interval":     "10",
					"health_check_timeout":      "10",
					"healthy_threshold":         "0",
					"unhealthy_threshold":       "3",
					"health_check_connect_port": "80",
				}),
				ExpectError: regexp.MustCompile("healthy_threshold.*greater than 0"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_sync":             "off",
					"health_check":              "on",
					"health_check_interval":     "10",
					"health_check_timeout":      "10",
					"healthy_threshold":         "3",
					"unhealthy_threshold":       "0",
					"health_check_connect_port": "80",
				}),
				ExpectError: regexp.MustCompile("unhealthy_threshold.*greater than 0"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name":                      "${var.name}",
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"frontend_port":             "${alicloud_slb_listener.default.frontend_port}",
					"domain":                    "*.aliyun.com",
					"url":                       "/image",
					"server_group_id":           "${alicloud_slb_server_group.backup.id}",
					"cookie":                    "23ffsa",
					"cookie_timeout":            "100",
					"health_check_http_code":    "http_2xx",
					"health_check_interval":     "10",
					"health_check_uri":          "/test",
					"health_check_connect_port": "80",
					"health_check_timeout":      "10",
					"healthy_threshold":         "3",
					"unhealthy_threshold":       "3",
					"sticky_session":            "on",
					"sticky_session_type":       "server",
					"listener_sync":             "off",
					"scheduler":                 "rr",
					"health_check_domain":       "test",
					"health_check":              "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":          CHECKSET,
						"frontend_port":             "22",
						"name":                      name,
						"domain":                    "*.aliyun.com",
						"url":                       "/image",
						"server_group_id":           CHECKSET,
						"cookie":                    "23ffsa",
						"health_check_http_code":    "http_2xx",
						"health_check_interval":     "10",
						"health_check_domain":       "test",
						"health_check_uri":          "/test",
						"health_check_connect_port": "80",
						"health_check_timeout":      "10",
						"healthy_threshold":         "3",
						"unhealthy_threshold":       "3",
						"sticky_session":            "on",
						"sticky_session_type":       "server",
						"health_check":              "on",
						"listener_sync":             "off",
						"scheduler":                 "rr",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "server_group_id", "alicloud_slb_server_group.backup", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				// boundary values at both ends of the provider-compatible
				// 1-10 range; the value 1 is accepted by the SetRule API
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold":   "1",
					"unhealthy_threshold": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold":   "1",
						"unhealthy_threshold": "10",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				// both thresholds set to 1: accepted and applied, matching
				// existing configurations created before the range rework
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold":   "1",
					"unhealthy_threshold": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold":   "1",
						"unhealthy_threshold": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				// Re-planning the same configuration with both thresholds
				// set to 1 produces no diff.
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold":   "1",
					"unhealthy_threshold": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold": "0",
				}),
				ExpectError: regexp.MustCompile("healthy_threshold.*greater than 0"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold":   "1",
					"unhealthy_threshold": "11",
				}),
				ExpectError: regexp.MustCompile(`expected unhealthy_threshold to be in the range \(0 - 10\), got 11`),
			},
			{
				// reset unhealthy_threshold to a valid value so the post-test
				// destroy plan passes validation
				Config: testAccConfig(map[string]interface{}{
					"unhealthy_threshold": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold":   "1",
						"unhealthy_threshold": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func TestAccAliCloudSLBRule_listenerProtocol(t *testing.T) {
	var v *slbsdk.DescribeRuleAttributeResponse
	resourceId := "alicloud_slb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, ruleMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccSlbRuleListenerProtocol%d", tfacctest.RandIntRange(10000, 99999))
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbRuleListenerProtocolDependence)
	workingDir := t.TempDir()
	ruleId := ""
	ruleStateDetached := false
	t.Cleanup(func() {
		if !ruleStateDetached {
			return
		}
		ruleResource := slb.ResourceRule()
		ruleData := ruleResource.Data(nil)
		ruleData.SetId(ruleId)
		if err := ruleResource.Delete(ruleData, acctest.Provider.Meta()); err != nil {
			t.Errorf("delete SLB Rule %s after persisted import setup failure: %s", ruleId, err)
		}
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		WorkingDir:               workingDir,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name":              "${var.name}",
					"load_balancer_id":  "${alicloud_slb_load_balancer.default.id}",
					"frontend_port":     "${alicloud_slb_listener.default.frontend_port}",
					"domain":            "*.aliyun.com",
					"url":               "/image",
					"server_group_id":   "${alicloud_slb_server_group.default.id}",
					"listener_protocol": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
					testAccCheckSlbRuleListenerProtocol(resourceId, "http"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol": acctest.REMOVEKEY,
				}) + `
resource "alicloud_slb_rule" "explicit" {
  name              = "tf-slb-explicit"
  load_balancer_id  = alicloud_slb_load_balancer.default.id
  frontend_port     = alicloud_slb_listener.default.frontend_port
  domain            = "explicit.aliyun.com"
  url               = "/image"
  server_group_id   = alicloud_slb_server_group.default.id
  listener_protocol = "http"
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue("alicloud_slb_rule.explicit", tfjsonpath.New("listener_protocol"), knownvalue.StringExact("http")),
					},
				},
				Check: testAccCheckSlbRuleListenerProtocol("alicloud_slb_rule.explicit", "http"),
			},
			{
				ResourceName:            "alicloud_slb_rule.explicit",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol": "http",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_protocol": "http",
					}),
					testAccCheckSlbRuleListenerProtocol(resourceId, "http"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol": acctest.REMOVEKEY,
				}),
				PlanOnly: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol": "https",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				PreConfig: func() {
					if err := testAccSetSlbRuleListenerProtocolState(workingDir, ""); err != nil {
						t.Fatal(err)
					}
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol": "http",
				}),
				PlanOnly: true,
			},
			{
				PreConfig: func() {
					if err := testAccSetSlbRuleListenerProtocolState(workingDir, "http"); err != nil {
						t.Fatal(err)
					}
				},
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					resourceState, ok := state.RootModule().Resources[resourceId]
					if !ok || resourceState.Primary == nil || resourceState.Primary.ID == "" {
						return "", fmt.Errorf("SLB Rule %s is missing from the pre-import state", resourceId)
					}
					ruleId = resourceState.Primary.ID
					if err := testAccRemoveSlbRuleFromState(workingDir); err != nil {
						return "", err
					}
					ruleStateDetached = true
					return ruleId, nil
				},
				ImportStateCheck: func([]*terraform.InstanceState) error {
					ruleStateDetached = false
					return nil
				},
				ImportStateVerify:       true,
				ImportStatePersist:      true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol": acctest.REMOVEKEY,
				}),
				PlanOnly: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol": "http",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_protocol": "http",
					}),
					testAccCheckSlbRuleListenerProtocol(resourceId, "http"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func TestUnitAliCloudSLBRuleListenerProtocolRetryBudget(t *testing.T) {
	r := slb.ResourceRule()
	var describeRulesCalls atomic.Int32
	var mu sync.Mutex
	var protocols []string
	testClient := newSlbRuleUnitTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		_ = req.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch req.Form.Get("Action") {
		case "DescribeRuleAttribute":
			_, _ = w.Write([]byte(`{"RuleId":"rule-unit","RuleName":"rule-unit","LoadBalancerId":"lb-unit","ListenerPort":80,"Domain":"*.aliyun.com","Url":"/image","VServerGroupId":"rsp-unit","ListenerSync":"on","HealthCheck":"on"}`))
		case "DescribeRules":
			describeRulesCalls.Add(1)
			mu.Lock()
			protocols = append(protocols, req.Form.Get("ListenerProtocol"))
			mu.Unlock()
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"MDS.InternalError","Message":"synthetic failure"}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidAction","Message":"unexpected action"}`))
		}
	})
	d := sdkschema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"load_balancer_id": "lb-unit",
		"frontend_port":    80,
		"domain":           "*.aliyun.com",
		"url":              "/image",
		"server_group_id":  "rsp-unit",
	})
	d.SetId("rule-unit")
	if err := r.Read(d, testClient); err == nil {
		t.Fatal("expected the synthetic DescribeRules failure")
	}
	if got := describeRulesCalls.Load(); got != 3 {
		t.Fatalf("DescribeRules calls = %d, want one initial attempt and two retries across the whole protocol discovery", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(protocols) != 3 || protocols[0] != "http" || protocols[1] != "http" || protocols[2] != "http" {
		t.Fatalf("protocol sequence = %v, want the exhausted HTTP budget to prevent a fresh HTTPS budget", protocols)
	}
}

func TestUnitAliCloudSLBRuleListenerProtocolSharedRemainingBudget(t *testing.T) {
	r := slb.ResourceRule()
	r.Timeouts.Read = sdkschema.DefaultTimeout(600 * time.Millisecond)
	var mu sync.Mutex
	var protocols []string
	var httpsWait time.Duration
	httpsDone := make(chan struct{})
	var httpsDoneOnce sync.Once
	testClient := newSlbRuleUnitTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		_ = req.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch req.Form.Get("Action") {
		case "DescribeRuleAttribute":
			_, _ = w.Write([]byte(`{"RuleId":"rule-unit","RuleName":"rule-unit","LoadBalancerId":"lb-unit","ListenerPort":80,"Domain":"*.aliyun.com","Url":"/image","VServerGroupId":"rsp-unit","ListenerSync":"on","HealthCheck":"on"}`))
		case "DescribeRules":
			protocol := req.Form.Get("ListenerProtocol")
			mu.Lock()
			protocols = append(protocols, protocol)
			mu.Unlock()
			if protocol == "http" {
				time.Sleep(400 * time.Millisecond)
			}
			if protocol == "https" {
				started := time.Now()
				select {
				case <-req.Context().Done():
				case <-time.After(900 * time.Millisecond):
				}
				mu.Lock()
				httpsWait = time.Since(started)
				mu.Unlock()
				httpsDoneOnce.Do(func() { close(httpsDone) })
			}
			_, _ = w.Write([]byte(`{"Rules":{"Rule":[]}}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidAction","Message":"unexpected action"}`))
		}
	})
	d := r.Data(&sdktf.InstanceState{
		ID: "rule-unit",
		Attributes: map[string]string{
			"load_balancer_id": "lb-unit",
			"frontend_port":    "80",
			"domain":           "*.aliyun.com",
			"url":              "/image",
			"server_group_id":  "rsp-unit",
		},
	})
	if err := r.Read(d, testClient); err == nil {
		t.Fatal("expected no matching rule after the shared deadline")
	}
	select {
	case <-httpsDone:
	case <-time.After(time.Second):
		t.Fatal("HTTPS discovery did not observe the shared deadline")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(protocols) != 2 || protocols[0] != "http" || protocols[1] != "https" {
		t.Fatalf("protocol sequence = %v, want HTTP followed by HTTPS", protocols)
	}
	if httpsWait >= 350*time.Millisecond {
		t.Fatalf("HTTPS waited %s, want less than the 200ms remaining shared budget plus scheduling tolerance; a fresh 600ms budget would not terminate here", httpsWait)
	}
}

func TestUnitAliCloudSLBRuleHealthCheckUnknownSibling(t *testing.T) {
	r := slb.ResourceRule()
	_, config := testAccSlbRuleRawConfig(t, r, map[string]cty.Value{
		"listener_sync":         cty.UnknownVal(cty.String),
		"health_check":          cty.UnknownVal(cty.String),
		"health_check_interval": cty.NumberIntVal(0),
	})
	if _, err := r.Diff(context.Background(), nil, config, nil); err != nil {
		t.Fatalf("unknown health-check siblings must defer plan validation, got %v", err)
	}

	var requests atomic.Int32
	testClient := newSlbRuleUnitTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"Code":"UnexpectedRequest","Message":"validation must run before any cloud request"}`))
	})
	resolvedRaw, resolvedConfig := testAccSlbRuleRawConfig(t, r, map[string]cty.Value{
		"listener_sync":         cty.StringVal("off"),
		"health_check":          cty.StringVal("on"),
		"health_check_interval": cty.NumberIntVal(0),
	})
	resolvedResource := slb.ResourceRule()
	resolvedResource.CustomizeDiff = nil
	createDiff, err := resolvedResource.Diff(context.Background(), nil, resolvedConfig, nil)
	if err != nil {
		t.Fatalf("build resolved Create diff: %v", err)
	}
	createDiff.RawConfig = resolvedRaw
	_, diags := resolvedResource.Apply(context.Background(), nil, createDiff, testClient)
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "health_check_interval must be greater than 0") {
		t.Fatalf("expected resolved active health-check zero Create rejection, got %v", diags)
	}

	oldData := sdkschema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"load_balancer_id":      "lb-unit",
		"frontend_port":         80,
		"domain":                "*.aliyun.com",
		"url":                   "/image",
		"server_group_id":       "rsp-unit",
		"listener_sync":         "on",
		"health_check":          "on",
		"health_check_interval": 2,
	})
	oldData.SetId("rule-unit")
	updateDiff, err := resolvedResource.Diff(context.Background(), oldData.State(), resolvedConfig, nil)
	if err != nil {
		t.Fatalf("build resolved Update diff: %v", err)
	}
	updateDiff.RawConfig = resolvedRaw
	_, diags = resolvedResource.Apply(context.Background(), oldData.State(), updateDiff, testClient)
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "health_check_interval must be greater than 0") {
		t.Fatalf("expected resolved active health-check zero Update rejection, got %v", diags)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("cloud requests = %d, want zero before resolved active zero validation", got)
	}
}

func testAccSlbRuleRawConfig(t *testing.T, r *sdkschema.Resource, values map[string]cty.Value) (cty.Value, *sdktf.ResourceConfig) {
	t.Helper()
	block := r.CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["load_balancer_id"] = cty.StringVal("lb-unit")
	attrs["frontend_port"] = cty.NumberIntVal(80)
	attrs["domain"] = cty.StringVal("*.aliyun.com")
	attrs["url"] = cty.StringVal("/image")
	attrs["server_group_id"] = cty.StringVal("rsp-unit")
	for key, value := range values {
		attrs[key] = value
	}
	raw := cty.ObjectVal(attrs)
	return raw, sdktf.NewResourceConfigShimmed(raw, block)
}

func newSlbRuleUnitTestClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	endpoints.Store("slb", endpoint)
	clientConfig := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientReadTimeout: 2000, ClientConnectTimeout: 2000,
	}
	testClient, err := client.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	return testClient
}

func testAccCheckSlbRuleListenerProtocol(resourceId, listenerProtocol string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		resourceState, ok := state.RootModule().Resources[resourceId]
		if !ok || resourceState.Primary == nil || resourceState.Primary.ID == "" {
			return fmt.Errorf("SLB Rule %s is missing from state", resourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		request := slbsdk.CreateDescribeRulesRequest()
		request.RegionId = client.RegionId
		request.LoadBalancerId = resourceState.Primary.Attributes["load_balancer_id"]
		request.ListenerPort = requests.Integer(resourceState.Primary.Attributes["frontend_port"])
		request.ListenerProtocol = listenerProtocol
		raw, err := client.WithSlbClient(func(client *slbsdk.Client) (interface{}, error) {
			return client.DescribeRules(request)
		})
		if err != nil {
			return fmt.Errorf("DescribeRules for SLB Rule %s with listener protocol %s: %w", resourceState.Primary.ID, listenerProtocol, err)
		}
		response, ok := raw.(*slbsdk.DescribeRulesResponse)
		if !ok {
			return fmt.Errorf("DescribeRules returned unexpected response type %T", raw)
		}
		for _, rule := range response.Rules.Rule {
			if rule.RuleId == resourceState.Primary.ID {
				return nil
			}
		}
		return fmt.Errorf("SLB Rule %s was not returned for listener protocol %s, RequestId %s", resourceState.Primary.ID, listenerProtocol, response.RequestId)
	}
}

// The ID callback runs after v1.16.0 captures the verification baseline and before its persisted CLI import.
func testAccRemoveSlbRuleFromState(workingDir string) error {
	statePaths, err := filepath.Glob(filepath.Join(workingDir, "work*", "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("locate SLB Rule test state: %w", err)
	}
	if len(statePaths) != 1 {
		return fmt.Errorf("expected one SLB Rule test state, got %d", len(statePaths))
	}
	statePath := statePaths[0]
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		return fmt.Errorf("read SLB Rule test state: %w", err)
	}

	var state map[string]json.RawMessage
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return fmt.Errorf("decode SLB Rule test state: %w", err)
	}
	var resources []json.RawMessage
	if err := json.Unmarshal(state["resources"], &resources); err != nil {
		return fmt.Errorf("decode SLB Rule test state resources: %w", err)
	}

	remaining := make([]json.RawMessage, 0, len(resources))
	removed := 0
	for _, rawResource := range resources {
		var resource struct {
			Mode string `json:"mode"`
			Type string `json:"type"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(rawResource, &resource); err != nil {
			return fmt.Errorf("decode SLB Rule test state resource: %w", err)
		}
		if resource.Mode == "managed" && resource.Type == "alicloud_slb_rule" && resource.Name == "default" {
			removed++
			continue
		}
		remaining = append(remaining, rawResource)
	}
	if removed != 1 {
		return fmt.Errorf("expected one alicloud_slb_rule.default state entry, got %d", removed)
	}

	state["resources"], err = json.Marshal(remaining)
	if err != nil {
		return fmt.Errorf("encode SLB Rule test state resources: %w", err)
	}
	updatedState, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode SLB Rule test state: %w", err)
	}
	return testAccReplaceSlbRuleState(statePath, updatedState)
}

func testAccSetSlbRuleListenerProtocolState(workingDir, listenerProtocol string) error {
	statePaths, err := filepath.Glob(filepath.Join(workingDir, "work*", "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("locate SLB Rule test state: %w", err)
	}
	if len(statePaths) != 1 {
		return fmt.Errorf("expected one SLB Rule test state, got %d", len(statePaths))
	}
	statePath := statePaths[0]
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		return fmt.Errorf("read SLB Rule test state: %w", err)
	}
	var state map[string]interface{}
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return fmt.Errorf("decode SLB Rule test state: %w", err)
	}
	resources, ok := state["resources"].([]interface{})
	if !ok {
		return fmt.Errorf("decode SLB Rule test state resources")
	}
	updated := false
	for _, rawResource := range resources {
		resource, ok := rawResource.(map[string]interface{})
		if !ok || resource["mode"] != "managed" || resource["type"] != "alicloud_slb_rule" || resource["name"] != "default" {
			continue
		}
		instances, ok := resource["instances"].([]interface{})
		if !ok || len(instances) != 1 {
			return fmt.Errorf("expected one alicloud_slb_rule.default state instance")
		}
		instance, ok := instances[0].(map[string]interface{})
		if !ok {
			return fmt.Errorf("decode alicloud_slb_rule.default state instance")
		}
		attributes, ok := instance["attributes"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("decode alicloud_slb_rule.default state attributes")
		}
		if listenerProtocol == "" {
			delete(attributes, "listener_protocol")
		} else {
			attributes["listener_protocol"] = listenerProtocol
		}
		updated = true
	}
	if !updated {
		return fmt.Errorf("alicloud_slb_rule.default is missing from state")
	}
	updatedState, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode SLB Rule test state: %w", err)
	}
	return testAccReplaceSlbRuleState(statePath, updatedState)
}

func testAccReplaceSlbRuleState(statePath string, updatedState []byte) error {
	stateInfo, err := os.Stat(statePath)
	if err != nil {
		return fmt.Errorf("stat SLB Rule test state: %w", err)
	}
	temporaryState, err := os.CreateTemp(filepath.Dir(statePath), ".terraform.tfstate-")
	if err != nil {
		return fmt.Errorf("create temporary SLB Rule test state: %w", err)
	}
	temporaryStatePath := temporaryState.Name()
	defer os.Remove(temporaryStatePath)
	if _, err := temporaryState.Write(updatedState); err != nil {
		temporaryState.Close()
		return fmt.Errorf("write temporary SLB Rule test state: %w", err)
	}
	if err := temporaryState.Chmod(stateInfo.Mode().Perm()); err != nil {
		temporaryState.Close()
		return fmt.Errorf("set temporary SLB Rule test state permissions: %w", err)
	}
	if err := temporaryState.Close(); err != nil {
		return fmt.Errorf("close temporary SLB Rule test state: %w", err)
	}
	if err := os.Rename(temporaryStatePath, statePath); err != nil {
		return fmt.Errorf("replace SLB Rule test state: %w", err)
	}
	return nil
}

func resourceSlbRuleListenerProtocolDependence(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_slb_listener" "udp" {
  load_balancer_id = alicloud_slb_load_balancer.default.id
  backend_port     = 22
  frontend_port    = 22
  protocol         = "udp"
  bandwidth        = 5
  depends_on       = [alicloud_slb_listener.default]
}

`, resourceSlbRuleBasicDependence(name))
}

func resourceSlbRuleBasicDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_instance_types" "default" {
		instance_type_family = "ecs.g7"
		system_disk_category = "cloud_essd"
	}

	data "alicloud_images" "default" {
		name_regex    = "^ubuntu"
		most_recent   = true
		owners        = "system"
		instance_type = data.alicloud_instance_types.default.instance_types.0.id
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/24"
		zone_id      = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
	}

	resource "alicloud_security_group" "default" {
  		name   = var.name
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_instance" "default" {
  		image_id                   = data.alicloud_images.default.images.0.id
  		instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  		security_groups            = alicloud_security_group.default.*.id
  		internet_charge_type       = "PayByTraffic"
  		internet_max_bandwidth_out = "10"
  		availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  		instance_charge_type       = "PostPaid"
		system_disk_category       = "cloud_essd"
  		vswitch_id                 = alicloud_vswitch.default.id
  		instance_name              = var.name
	}

	resource "alicloud_slb_load_balancer" "default" {
  		load_balancer_name = var.name
  		vswitch_id         = alicloud_vswitch.default.id
  		load_balancer_spec = "slb.s1.small"
	}

	resource "alicloud_slb_listener" "default" {
  		load_balancer_id          = alicloud_slb_load_balancer.default.id
  		backend_port              = 22
  		frontend_port             = 22
  		protocol                  = "http"
  		bandwidth                 = 5
  		health_check_connect_port = "20"
	}

	resource "alicloud_slb_server_group" "default" {
  		load_balancer_id = alicloud_slb_load_balancer.default.id
  		servers {
    		server_ids = alicloud_instance.default.*.id
    		port       = 80
    		weight     = 100
  		}
	}

	resource "alicloud_slb_server_group" "backup" {
		name             = "${var.name}-2"
  		load_balancer_id = alicloud_slb_load_balancer.default.id
  		servers {
    		server_ids = alicloud_instance.default.*.id
    		port       = 81
    		weight     = 100
  		}
	}
`, name)
}

var ruleMap = map[string]string{
	"load_balancer_id": CHECKSET,
	"frontend_port":    "22",
	"domain":           "*.aliyun.com",
	"url":              "/image",
	"server_group_id":  CHECKSET,
}
