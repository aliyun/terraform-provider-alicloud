package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	terraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// collection-order: bypass file_ops -- pre-existing required TypeList, unchanged by the platform-attribute change
// collection-order: bypass file_paths -- pre-existing required TypeList, unchanged by the platform-attribute change
// collection-order: bypass proc_paths -- pre-existing required TypeList, unchanged by the platform-attribute change

// Test ThreatDetection ClientFileProtect. >>> Resource test cases, automatically generated.
// Case 4514
func TestAccAliCloudThreatDetectionClientFileProtect_basic4514(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_client_file_protect.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionClientFileProtectMap4514)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionClientFileProtect")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionclientfileprotect%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionClientFileProtectBasicDependence4514)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"alert_level": "0",
					"file_paths": []string{
						"/usr/local"},
					"file_ops": []string{
						"CREATE"},
					"rule_action": "pass",
					"proc_paths": []string{
						"/usr/local"},
					"rule_name": "ruleTest2_843",
					"status":    "0",
					"switch_id": "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929",
					"platform":  "windows",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_level":  "0",
						"file_paths.#": "1",
						"file_ops.#":   "1",
						"rule_action":  "pass",
						"proc_paths.#": "1",
						"rule_name":    acctest.CHECKSET,
						"status":       "0",
						"switch_id":    "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929",
						"platform":     "windows",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proc_paths": []string{
						"/usr/local"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proc_paths.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"alert_level": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_level": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"file_paths": []string{
						"/usr/local"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_paths.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"file_ops": []string{
						"CREATE"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_ops.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_action": "pass",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_action": "pass",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proc_paths": []string{
						"/usr/local"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proc_paths.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name": "ruleTest2_662",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"file_paths": []string{
						"/tmp"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_paths.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"file_ops": []string{
						"CHMOD"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_ops.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_action": "alert",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_action": "alert",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proc_paths": []string{
						"/tmp"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proc_paths.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"alert_level": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alert_level": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name": "ruleTest1_927",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"file_paths": []string{
						"/tmp21"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_paths.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"file_ops": []string{
						"DELETE"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_ops.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_action": "pass",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_action": "pass",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proc_paths": []string{
						"/tmp12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proc_paths.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name": "ruleTest_206",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "1",
					"file_paths": []string{
						"/usr/local"},
					"file_ops": []string{
						"CREATE"},
					"rule_action": "pass",
					"proc_paths": []string{
						"/usr/local"},
					"alert_level": "1",
					"switch_id":   "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929",
					"rule_name":   "ruleTest2_377",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":       "1",
						"file_paths.#": "1",
						"file_ops.#":   "1",
						"rule_action":  "pass",
						"proc_paths.#": "1",
						"alert_level":  "1",
						"switch_id":    "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929",
						"rule_name":    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudThreatDetectionClientFileProtectMap4514 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudThreatDetectionClientFileProtectBasicDependence4514(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case 4514  twin
func TestAccAliCloudThreatDetectionClientFileProtect_basic4514_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_client_file_protect.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionClientFileProtectMap4514)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionClientFileProtect")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionclientfileprotect%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionClientFileProtectBasicDependence4514)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "1",
					"file_paths": []string{
						"/tmp21", "/tmp1", "/tmp2"},
					"file_ops": []string{
						"DELETE", "CREATE", "UPDATE"},
					"rule_action": "pass",
					"proc_paths": []string{
						"/tmp12", "/tmp2", "/tmp3"},
					"alert_level": "1",
					"switch_id":   "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929",
					"rule_name":   "ruleTest_772",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":       "1",
						"file_paths.#": "3",
						"file_ops.#":   "3",
						"rule_action":  "pass",
						"proc_paths.#": "3",
						"alert_level":  "1",
						"switch_id":    "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929",
						"rule_name":    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"platform": "linux",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"platform": "linux",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Explicitly setting a different platform replaces the resource (ForceNew).
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"platform": "windows",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"platform": "windows",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// TestAccAliCloudThreatDetectionClientFileProtect_platformLifecycle creates a
// rule with an explicit platform, then removes the parameter (value retained,
// empty plan), updates another attribute while omitted, and explicitly changes
// the platform (replacement), covering import after every successful step.
func TestAccAliCloudThreatDetectionClientFileProtect_platformLifecycle(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_client_file_protect.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionClientFileProtectMap4514)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionClientFileProtect")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionclientfileprotect%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionClientFileProtectBasicDependence4514)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Create with an explicit platform so the linux value is sent to the API without relying on a default.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionCreate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"status": "1",
					"file_paths": []string{
						"/tmp21", "/tmp1", "/tmp2"},
					"file_ops": []string{
						"DELETE", "CREATE", "UPDATE"},
					"rule_action": "pass",
					"proc_paths": []string{
						"/tmp12", "/tmp2", "/tmp3"},
					"alert_level": "1",
					"switch_id":   "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929",
					"rule_name":   "ruleTest_platform_lifecycle",
					"platform":    "linux",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status":       "1",
						"file_paths.#": "3",
						"file_ops.#":   "3",
						"rule_action":  "pass",
						"proc_paths.#": "3",
						"alert_level":  "1",
						"switch_id":    "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929",
						"rule_name":    acctest.CHECKSET,
						"platform":     "linux",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Removing platform from the configuration retains the remote value (Optional+Computed) and plans no change.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"platform": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"platform": "linux",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Updating another attribute while platform stays omitted keeps platform unchanged and updates in place.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"rule_name": "ruleTestPlatformRemoved",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"platform":  "linux",
						"rule_name": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Explicitly setting a different platform replaces the resource (ForceNew).
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"platform": "windows",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"platform": "windows",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// Test ThreatDetection ClientFileProtect. <<< Resource test cases, automatically generated.

func clientFileProtectTestResource() *schema.Resource {
	for _, registered := range threatdetection.ServicePackage().SDKResources {
		if registered.TypeName == "alicloud_threat_detection_client_file_protect" {
			return registered.Factory()
		}
	}
	return nil
}

func newClientFileProtectWireClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build dummy credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("build client: %s", err)
	}
	endpoints.Store("sas", endpoint)
	return apiClient
}

// TestUnitThreatDetectionClientFileProtectPlatformLegacyStateUpgrade refreshes
// and plans a legacy state written before the platform attribute existed: the
// state has no platform key, refresh fills it from the API response, the
// omitted platform keeps the remote value without a diff, unrelated updates
// stay in place, and an explicit different value replaces the resource.
func TestUnitThreatDetectionClientFileProtectPlatformLegacyStateUpgrade(t *testing.T) {
	const (
		ruleID   = "rule-legacy-1"
		switchID = "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929"
	)
	const currentPlatform = "windows"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if action := r.Form.Get("Action"); action != "GetFileProtectRule" {
			t.Errorf("unexpected Action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		payload, err := json.Marshal(map[string]interface{}{
			"RequestId": "test-request-id",
			"Data": map[string]interface{}{
				"RuleId":     ruleID,
				"RuleName":   "legacy-rule",
				"Action":     "pass",
				"Platform":   currentPlatform,
				"Status":     1,
				"AlertLevel": 1,
				"SwitchId":   switchID,
				"FileOps":    []string{"WRITE"},
				"FilePaths":  []string{"/tmp/localfile"},
				"ProcPaths":  []string{"/tmp/localproc"},
			},
		})
		if err != nil {
			t.Errorf("marshal response: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}))
	defer server.Close()
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	apiClient := newClientFileProtectWireClient(t, endpoint)

	r := clientFileProtectTestResource()
	if r == nil {
		t.Fatal("alicloud_threat_detection_client_file_protect is not registered in threatdetection.ServicePackage()")
	}
	ctx := context.Background()

	legacy := &terraform.InstanceState{
		ID: ruleID,
		Attributes: map[string]string{
			"id":           ruleID,
			"alert_level":  "1",
			"file_ops.#":   "1",
			"file_ops.0":   "WRITE",
			"file_paths.#": "1",
			"file_paths.0": "/tmp/localfile",
			"proc_paths.#": "1",
			"proc_paths.0": "/tmp/localproc",
			"rule_action":  "pass",
			"rule_name":    "legacy-rule",
			"status":       "1",
			"switch_id":    switchID,
		},
	}
	refreshed, diags := r.RefreshWithoutUpgrade(ctx, legacy, apiClient)
	if diags.HasError() {
		t.Fatalf("refresh legacy state: %v", diags)
	}
	if refreshed == nil {
		t.Fatal("refresh dropped the legacy resource state")
	}
	if got := refreshed.Attributes["platform"]; got != currentPlatform {
		t.Fatalf("refreshed legacy state platform = %q, want %q", got, currentPlatform)
	}

	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"alert_level": 1,
			"file_ops":    []interface{}{"WRITE"},
			"file_paths":  []interface{}{"/tmp/localfile"},
			"proc_paths":  []interface{}{"/tmp/localproc"},
			"rule_action": "pass",
			"rule_name":   "legacy-rule",
			"status":      1,
			"switch_id":   switchID,
		}
	}
	diffConfig := func(t *testing.T, overrides map[string]interface{}) *terraform.InstanceDiff {
		t.Helper()
		config := baseConfig()
		for k, v := range overrides {
			config[k] = v
		}
		diff, err := r.Diff(ctx, refreshed, terraform.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatalf("diff config %v: %s", overrides, err)
		}
		return diff
	}

	if diff := diffConfig(t, nil); !diff.Empty() {
		t.Fatalf("upgraded config without platform must plan no changes, diff = %#v", diff)
	}
	if diff := diffConfig(t, map[string]interface{}{"platform": "windows"}); !diff.Empty() {
		t.Fatalf("platform matching the refreshed state must plan no changes, diff = %#v", diff)
	}

	updateDiff := diffConfig(t, map[string]interface{}{"rule_name": "legacy-rule-renamed"})
	if updateDiff == nil {
		t.Fatal("updating another attribute planned no change")
	}
	if _, changed := updateDiff.Attributes["rule_name"]; !changed {
		t.Fatalf("rule_name update was not planned, diff = %#v", updateDiff)
	}
	if _, changed := updateDiff.Attributes["platform"]; changed {
		t.Fatalf("platform must not be part of an unrelated update, diff = %#v", updateDiff)
	}
	if updateDiff.RequiresNew() {
		t.Fatalf("updating another attribute must not replace the resource, diff = %#v", updateDiff)
	}

	replaceDiff := diffConfig(t, map[string]interface{}{"platform": "linux"})
	if replaceDiff == nil || !replaceDiff.RequiresNew() {
		t.Fatalf("explicit platform change must force replacement, diff = %#v", replaceDiff)
	}
	platformAttr := replaceDiff.Attributes["platform"]
	if platformAttr == nil || platformAttr.New != "linux" || !platformAttr.RequiresNew {
		t.Fatalf("platform replacement diff = %#v, want new=linux requiresNew=true", platformAttr)
	}
}

// TestUnitThreatDetectionClientFileProtectPlatformRequestWire drives Create and
// Update through the resource entry and asserts the request: Platform is absent
// when unconfigured, carries the configured value when set, and is not sent by
// an unrelated update.
func TestUnitThreatDetectionClientFileProtectPlatformRequestWire(t *testing.T) {
	const (
		ruleID   = "rule-wire-1"
		switchID = "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929"
	)
	var (
		mu       sync.Mutex
		requests = map[string][]url.Values{}
		current  map[string]interface{}
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		action := r.Form.Get("Action")
		mu.Lock()
		requests[action] = append(requests[action], r.Form)
		var payload map[string]interface{}
		switch action {
		case "CreateFileProtectRule":
			platform := "windows"
			if values := r.Form["Platform"]; len(values) > 0 && values[0] != "" {
				platform = values[0]
			}
			current = map[string]interface{}{
				"RuleId":     ruleID,
				"RuleName":   r.Form.Get("RuleName"),
				"Action":     r.Form.Get("RuleAction"),
				"Platform":   platform,
				"Status":     1,
				"AlertLevel": 1,
				"SwitchId":   r.Form.Get("SwitchId"),
				"FileOps":    []string{"WRITE"},
				"FilePaths":  []string{"/tmp/localfile"},
				"ProcPaths":  []string{"/tmp/localproc"},
			}
			payload = map[string]interface{}{"RuleId": ruleID}
		case "UpdateFileProtectRule":
			if name := r.Form.Get("RuleName"); name != "" {
				current["RuleName"] = name
			}
			payload = map[string]interface{}{}
		case "GetFileProtectRule":
			data := make(map[string]interface{}, len(current))
			for k, v := range current {
				data[k] = v
			}
			payload = map[string]interface{}{"Data": data}
		default:
			t.Errorf("unexpected Action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			mu.Unlock()
			return
		}
		encoded, err := json.Marshal(payload)
		mu.Unlock()
		if err != nil {
			t.Errorf("marshal response: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(encoded)
	}))
	defer server.Close()
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	apiClient := newClientFileProtectWireClient(t, endpoint)

	r := clientFileProtectTestResource()
	if r == nil {
		t.Fatal("alicloud_threat_detection_client_file_protect is not registered in threatdetection.ServicePackage()")
	}
	ctx := context.Background()
	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"alert_level": 1,
			"file_ops":    []interface{}{"WRITE"},
			"file_paths":  []interface{}{"/tmp/localfile"},
			"proc_paths":  []interface{}{"/tmp/localproc"},
			"rule_action": "pass",
			"rule_name":   "legacy-rule",
			"status":      1,
			"switch_id":   switchID,
		}
	}

	createOmittedDiff, err := r.Diff(ctx, nil, terraform.NewResourceConfigRaw(baseConfig()), nil)
	if err != nil {
		t.Fatalf("diff create without platform: %s", err)
	}
	if createOmittedDiff == nil || createOmittedDiff.Empty() {
		t.Fatal("creating the resource must produce a diff")
	}
	createdOmitted, diags := r.Apply(ctx, nil, createOmittedDiff, apiClient)
	if diags.HasError() {
		t.Fatalf("apply create without platform: %v", diags)
	}
	if len(requests["CreateFileProtectRule"]) != 1 || requests["CreateFileProtectRule"][0].Has("Platform") {
		t.Fatalf("unconfigured create must not send Platform, requests = %#v", requests["CreateFileProtectRule"])
	}
	if got := createdOmitted.Attributes["platform"]; got != "windows" {
		t.Fatalf("created state platform = %q, want service default windows", got)
	}

	linuxConfig := baseConfig()
	linuxConfig["platform"] = "linux"
	createLinuxDiff, err := r.Diff(ctx, nil, terraform.NewResourceConfigRaw(linuxConfig), nil)
	if err != nil {
		t.Fatalf("diff create with platform: %s", err)
	}
	createdLinux, diags := r.Apply(ctx, nil, createLinuxDiff, apiClient)
	if diags.HasError() {
		t.Fatalf("apply create with platform: %v", diags)
	}
	if len(requests["CreateFileProtectRule"]) != 2 || requests["CreateFileProtectRule"][1].Get("Platform") != "linux" {
		t.Fatalf("configured create must send Platform=linux, requests = %#v", requests["CreateFileProtectRule"])
	}
	if got := createdLinux.Attributes["platform"]; got != "linux" {
		t.Fatalf("created state platform = %q, want linux", got)
	}

	updateConfig := baseConfig()
	updateConfig["rule_name"] = "legacy-rule-renamed"
	updateDiff, err := r.Diff(ctx, createdLinux, terraform.NewResourceConfigRaw(updateConfig), nil)
	if err != nil {
		t.Fatalf("diff unrelated update: %s", err)
	}
	if updateDiff == nil || updateDiff.Empty() || updateDiff.RequiresNew() {
		t.Fatalf("rule_name change must be an in-place update, diff = %#v", updateDiff)
	}
	if _, changed := updateDiff.Attributes["platform"]; changed {
		t.Fatalf("platform must not be diffed on an unrelated update, diff = %#v", updateDiff)
	}
	updated, diags := r.Apply(ctx, createdLinux, updateDiff, apiClient)
	if diags.HasError() {
		t.Fatalf("apply unrelated update: %v", diags)
	}
	updates := requests["UpdateFileProtectRule"]
	if len(updates) != 1 || updates[0].Has("Platform") {
		t.Fatalf("unrelated update must not send Platform, requests = %#v", updates)
	}
	if updates[0].Get("RuleName") != "legacy-rule-renamed" {
		t.Fatalf("update RuleName = %q, want legacy-rule-renamed", updates[0].Get("RuleName"))
	}
	if updated.Attributes["platform"] != "linux" || updated.Attributes["rule_name"] != "legacy-rule-renamed" {
		t.Fatalf("updated state = platform %q rule_name %q", updated.Attributes["platform"], updated.Attributes["rule_name"])
	}
}
