package cloudmonitorservice_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Cms AddonRelease. >>> Resource test cases, automatically generated.
// Case AddonRelease常规测试 8556
func TestAccAliCloudCmsAddonRelease_basic8556(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_cms_addon_release.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsAddonReleaseMap8556)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAddonRelease")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsAddonReleaseBasicDependence8556)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"integration_policy_id": "${alicloud_cms_integration_policy.cloud.id}",
					"addon_name":            "cloud-acs-ecs",
					"addon_version":         "2.0.7",
					"workspace":             "${alicloud_cms_integration_policy.cloud.workspace}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"integration_policy_id": acctest.CHECKSET,
						"addon_name":            "cloud-acs-ecs",
						"addon_version":         "2.0.7",
						"workspace":             acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"addon_version": "2.0.6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addon_version": "2.0.6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": `{\"discoverType\": \"StaticTarget\",\"discover\": {},\"targets\": \"127.0.0.1:8999\",\"metricPath\": \"/metrics\",\"scrapeInterval\": 15,\"honorTimestamps\": false,\"honorLabels\": false,\"queryParams\": {}}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": []map[string]interface{}{
						{
							"region_ids": []string{""},
						},
					},
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`region_ids\.0" to not be an empty string`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": []map[string]interface{}{
						{
							"resource_group_id": "resourceGroupId",
							"instance_ids":      []string{"a", "b", "c", "d", "e"},
							"entity_types":      []string{"a", "b", "c", "d", "e"},
							"region_ids":        []string{"a", "b", "c", "d", "e"},
							"ip_match_rule": []map[string]interface{}{
								{
									"ip_field_key": "ipFieldKey",
									"ip_cidr":      "ipCIDR",
								},
							},
							"tags": []map[string]interface{}{
								{
									"op":         "in",
									"tag_key":    "TF",
									"tag_values": []string{"a", "b", "c", "d", "e"},
								},
								{
									"op":         "notIn",
									"tag_key":    "TFTag",
									"tag_values": []string{"f", "g", "h", "i", "j"},
								},
								{
									"op":         "equals",
									"tag_key":    "TFTagKey",
									"tag_values": []string{"k", "l", "m", "n", "o"},
								},
							},
							"field_rules": []map[string]interface{}{
								{
									"op":           "startWith",
									"field_key":    "TF",
									"field_values": []string{"a", "b", "c", "d", "e"},
								},
								{
									"op":           "equals",
									"field_key":    "TFField",
									"field_values": []string{"f", "g", "h", "i", "j"},
								},
								{
									"op":           "inAll",
									"field_key":    "TFFieldKey",
									"field_values": []string{"k", "l", "m", "n", "o"},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": []map[string]interface{}{
						{
							"entity_types": []string{"acs.oss.bucket"},
							"ip_match_rule": []map[string]interface{}{
								{
									"ip_field_key": "ip",
									"ip_cidr":      "127.0.0.1/32",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#":              "1",
						"entity_rules.0.region_ids.#": "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": []map[string]interface{}{
						{
							"entity_types": []string{"acs.ecs.instance"},
							"ip_match_rule": []map[string]interface{}{
								{
									"ip_field_key": "ip",
									"ip_cidr":      "127.0.0.1/32",
								},
							},
							"region_ids": []string{},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#":              "1",
						"entity_rules.0.region_ids.#": "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": []map[string]interface{}{
						{
							"entity_types": []string{"acs.ecs.instance"},
							"ip_match_rule": []map[string]interface{}{
								{
									"ip_field_key": "ip",
									"ip_cidr":      "127.0.0.1/32",
								},
							},
							"region_ids": []string{"cn-hangzhou", "cn-shanghai"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#":              "1",
						"entity_rules.0.region_ids.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

func TestAccAliCloudCmsAddonRelease_basic8556_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_addon_release.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsAddonReleaseMap8556)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAddonRelease")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsAddonReleaseBasicDependence8556)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"integration_policy_id": "${alicloud_cms_integration_policy.cloud.id}",
					"addon_name":            "cloud-acs-ecs",
					"addon_version":         "2.0.7",
					"workspace":             "${alicloud_cms_integration_policy.cloud.workspace}",
					"addon_release_name":    name,
					"aliyun_lang":           "en",
					"env_type":              "Cloud",
					"config":                `{\"discoverType\": \"StaticTarget\",\"discover\": {},\"targets\": \"127.0.0.1:1111\",\"metricPath\": \"/metrics\",\"scrapeInterval\": 15,\"honorTimestamps\": false,\"honorLabels\": false,\"queryParams\": {},\"customRelabelConfigs\": \"\"}`,
					"entity_rules": []map[string]interface{}{
						{
							"resource_group_id": "resourceGroupId",
							"instance_ids":      []string{"a", "b", "c", "d", "e"},
							"entity_types":      []string{"a", "b", "c", "d", "e"},
							"region_ids":        []string{"a", "b", "c", "d", "e"},
							"ip_match_rule": []map[string]interface{}{
								{
									"ip_field_key": "ipFieldKey",
									"ip_cidr":      "ipCIDR",
								},
							},
							"tags": []map[string]interface{}{
								{
									"op":         "in",
									"tag_key":    "TF",
									"tag_values": []string{"a", "b", "c", "d", "e"},
								},
								{
									"op":         "notIn",
									"tag_key":    "TFTag",
									"tag_values": []string{"f", "g", "h", "i", "j"},
								},
								{
									"op":         "equals",
									"tag_key":    "TFTagKey",
									"tag_values": []string{"k", "l", "m", "n", "o"},
								},
							},
							"field_rules": []map[string]interface{}{
								{
									"op":           "startWith",
									"field_key":    "TF",
									"field_values": []string{"a", "b", "c", "d", "e"},
								},
								{
									"op":           "equals",
									"field_key":    "TFField",
									"field_values": []string{"f", "g", "h", "i", "j"},
								},
								{
									"op":           "inAll",
									"field_key":    "TFFieldKey",
									"field_values": []string{"k", "l", "m", "n", "o"},
								},
							},
						},
					},
					"dry_run": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"integration_policy_id": acctest.CHECKSET,
						"addon_name":            "cloud-acs-ecs",
						"addon_version":         "2.0.7",
						"workspace":             acctest.CHECKSET,
						"addon_release_name":    name,
						"aliyun_lang":           "en",
						"env_type":              "Cloud",
						"config":                acctest.CHECKSET,
						"entity_rules.#":        "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

var AliCloudCmsAddonReleaseMap8556 = map[string]string{
	"addon_release_name": acctest.CHECKSET,
	"aliyun_lang":        acctest.CHECKSET,
	"create_time":        acctest.CHECKSET,
	"region_id":          acctest.CHECKSET,
	"conditions.#":       acctest.CHECKSET,
}

func AliCloudCmsAddonReleaseBasicDependence8556(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_integration_policy" "cloud" {
  policy_type             = "Cloud"
  integration_policy_name = var.name
  workspace               = alicloud_cms_workspace.default.id
}
`, name)
}

// TestUnitAliCloudCmsAddonReleaseRegionIdsValidation covers the configuration-time
// rejection of empty region_ids elements, which the server answers with HTTP 500.
func TestUnitAliCloudCmsAddonReleaseRegionIdsValidation(t *testing.T) {
	var registered *schema.Resource
	for _, res := range cloudmonitorservice.ServicePackage().SDKResources {
		if res.TypeName == "alicloud_cms_addon_release" {
			registered = res.Factory()
			break
		}
	}
	if registered == nil {
		t.Fatal("alicloud_cms_addon_release is not declared in cloudmonitorservice.ServicePackage")
	}
	entityRules, ok := registered.Schema["entity_rules"].Elem.(*schema.Resource)
	if !ok {
		t.Fatalf("entity_rules Elem is %T, want *schema.Resource", registered.Schema["entity_rules"].Elem)
	}
	regionIds := entityRules.Schema["region_ids"]
	if regionIds == nil {
		t.Fatal("entity_rules has no region_ids entry")
	}
	elem, ok := regionIds.Elem.(*schema.Schema)
	if !ok {
		t.Fatalf("region_ids Elem is %T, want *schema.Schema", regionIds.Elem)
	}
	if elem.ValidateFunc == nil {
		t.Fatal("region_ids element has no ValidateFunc")
	}
	for _, value := range []string{"cn-hangzhou", "cn-shanghai"} {
		if _, errs := elem.ValidateFunc(value, "region_ids"); len(errs) > 0 {
			t.Fatalf("expected region_ids value %q to be accepted, got: %v", value, errs)
		}
	}
	if _, errs := elem.ValidateFunc("", "region_ids"); len(errs) == 0 {
		t.Fatal("expected an empty region_ids element to be rejected")
	}
}

// TestUnitCmsAddonReleaseReadIPMatchRule covers the Read mapping of
// entity_rules.0.ip_match_rule against the CMS addon-release response:
//   - the API returns an empty ipMatchRule object for an omitted rule, which
//     must not produce a phantom block in state;
//   - a populated ipMatchRule keeps its ip_field_key / ip_cidr values.
func TestUnitCmsAddonReleaseReadIPMatchRule(t *testing.T) {
	registered := unitTestProviderResources()["alicloud_cms_addon_release"]
	if registered == nil {
		t.Fatal("alicloud_cms_addon_release is not declared in cloudmonitorservice.ServicePackage")
	}

	cases := []struct {
		name         string
		ipMatchRule  map[string]interface{}
		wantRule     bool
		wantFieldKey string
		wantCIDR     string
	}{
		{
			name:        "empty ipMatchRule is treated as no rule",
			ipMatchRule: map[string]interface{}{},
			wantRule:    false,
		},
		{
			name: "non-empty ipMatchRule is preserved",
			ipMatchRule: map[string]interface{}{
				"ipFieldKey": "host.ip",
				"ipCIDR":     "10.0.0.0/8",
			},
			wantRule:     true,
			wantFieldKey: "host.ip",
			wantCIDR:     "10.0.0.0/8",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cli := cmsEventRulesTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("request method = %s, want GET", r.Method)
				}
				if got, want := r.URL.Path, "/integration-policies/policy-1/addon-releases/release-1"; got != want {
					t.Errorf("request path = %q, want %q", got, want)
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"requestId": "test-request-id",
					"release": map[string]interface{}{
						"addonName":   "cloud-acs-ecs",
						"version":     "2.0.9",
						"releaseName": "release-1",
						"policyId":    "policy-1",
						"workspace":   "test-cms2-ws",
						"entityRules": map[string]interface{}{
							"entityRules": map[string]interface{}{
								"entityTypes": []interface{}{"acs.ecs.instance"},
								"regionIds":   []interface{}{"cn-hongkong"},
								"ipMatchRule": tc.ipMatchRule,
							},
						},
					},
				}); err != nil {
					t.Errorf("encode response: %v", err)
				}
			})

			d := schema.TestResourceDataRaw(t, registered.Schema, map[string]interface{}{
				"integration_policy_id": "policy-1",
				"addon_name":            "cloud-acs-ecs",
				"addon_version":         "2.0.9",
				"workspace":             "test-cms2-ws",
				"entity_rules": []interface{}{map[string]interface{}{
					"entity_types": []interface{}{"acs.ecs.instance"},
					"region_ids":   []interface{}{"cn-hongkong"},
				}},
			})
			d.SetId("policy-1:release-1")

			if err := registered.Read(d, cli); err != nil {
				t.Fatalf("Read returned error: %v", err)
			}

			entityRules, ok := d.Get("entity_rules").([]interface{})
			if !ok || len(entityRules) != 1 {
				t.Fatalf("entity_rules = %#v, want a single block", d.Get("entity_rules"))
			}
			entityRule, ok := entityRules[0].(map[string]interface{})
			if !ok {
				t.Fatalf("entity_rules.0 = %#v, want a map", entityRules[0])
			}
			ipMatchRules, ok := entityRule["ip_match_rule"].([]interface{})
			if !ok {
				t.Fatalf("entity_rules.0.ip_match_rule = %#v, want a list", entityRule["ip_match_rule"])
			}

			if !tc.wantRule {
				if len(ipMatchRules) != 0 {
					t.Fatalf("entity_rules.0.ip_match_rule = %#v, want an empty list", ipMatchRules)
				}
				return
			}

			if len(ipMatchRules) != 1 {
				t.Fatalf("entity_rules.0.ip_match_rule = %#v, want a single block", ipMatchRules)
			}
			ipMatchRule, ok := ipMatchRules[0].(map[string]interface{})
			if !ok {
				t.Fatalf("entity_rules.0.ip_match_rule.0 = %#v, want a map", ipMatchRules[0])
			}
			if got := ipMatchRule["ip_field_key"]; got != tc.wantFieldKey {
				t.Errorf("ip_field_key = %#v, want %q", got, tc.wantFieldKey)
			}
			if got := ipMatchRule["ip_cidr"]; got != tc.wantCIDR {
				t.Errorf("ip_cidr = %#v, want %q", got, tc.wantCIDR)
			}
		})
	}
}

// Test Cms AddonRelease. <<< Resource test cases, automatically generated.

// Case AddonRelease entity_rules ip_match_rule omitted, configured and removed.
func TestAccAliCloudCmsAddonRelease_complete_entityRulesIPMatchRule(t *testing.T) {
	// Keep the provider request/response trace in the remote task log, so the
	// acceptance evidence can show the exact entityRules.ipMatchRule wire call.
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_cms_addon_release.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsAddonReleaseMap8556)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAddonRelease")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsAddonReleaseBasicDependence8556)

	entityRulesWithoutIPMatchRule := func(regionIds []string) []map[string]interface{} {
		return []map[string]interface{}{
			{
				"resource_group_id": "resourceGroupId",
				"instance_ids":      []string{"a", "b", "c"},
				"entity_types":      []string{"a", "b", "c"},
				"region_ids":        regionIds,
			},
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.TestSalveRegions)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"integration_policy_id": "${alicloud_cms_integration_policy.cloud.id}",
					"addon_name":            "cloud-acs-ecs",
					"addon_version":         "2.0.7",
					"workspace":             "${alicloud_cms_integration_policy.cloud.workspace}",
					"entity_rules":          entityRulesWithoutIPMatchRule([]string{"a", "b", "c"}),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#":                 "1",
						"entity_rules.0.ip_match_rule.#": "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": entityRulesWithoutIPMatchRule([]string{"d", "e", "f"}),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#":                 "1",
						"entity_rules.0.ip_match_rule.#": "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": []map[string]interface{}{
						{
							"resource_group_id": "resourceGroupId",
							"instance_ids":      []string{"a", "b", "c"},
							"entity_types":      []string{"a", "b", "c"},
							"region_ids":        []string{"d", "e", "f"},
							"ip_match_rule": []map[string]interface{}{
								{
									"ip_field_key": "ip",
									"ip_cidr":      "127.0.0.1/32",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#":                              "1",
						"entity_rules.0.ip_match_rule.#":              "1",
						"entity_rules.0.ip_match_rule.0.ip_field_key": "ip",
						"entity_rules.0.ip_match_rule.0.ip_cidr":      "127.0.0.1/32",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": entityRulesWithoutIPMatchRule([]string{"d", "e", "f"}),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#":                              "1",
						"entity_rules.0.ip_match_rule.#":              "0",
						"entity_rules.0.ip_match_rule.0.ip_field_key": acctest.REMOVEKEY,
						"entity_rules.0.ip_match_rule.0.ip_cidr":      acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entity_rules": []map[string]interface{}{
						{
							"resource_group_id": "resourceGroupId",
							"instance_ids":      []string{"a", "b", "c"},
							"entity_types":      []string{"a", "b", "c"},
							"region_ids":        []string{"d", "e", "f"},
							"ip_match_rule":     []map[string]interface{}{{}},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entity_rules.#":                 "1",
						"entity_rules.0.ip_match_rule.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "entity_rules.0.ip_match_rule"},
			},
		},
	})
}
