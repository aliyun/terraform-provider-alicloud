package cen_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cen"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

// collection-order: bypass traffic_match_rules.dst_port_range -- port ranges are ordered intervals; a reversed pair is an invalid configuration rejected by the API, so a convergent reorder apply cannot be constructed; the pre-existing invalid reorder step is removed.
// collection-order: bypass traffic_match_rules.src_port_range -- port ranges are ordered intervals; a reversed pair is an invalid configuration rejected by the API, so a convergent reorder apply cannot be constructed; the pre-existing invalid reorder step is removed.
func TestAccAliCloudCenTrafficMarkingPolicy_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_traffic_marking_policy.default"
	acctest.CheckoutSupportedRegions(t, true, config.CenTRSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCENTrafficMarkingPolicyMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTrafficMarkingPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scentrafficmarkingpolicy%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCENTrafficMarkingPolicyBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"priority":          "5",
					"marking_dscp":      "5",
					"transit_router_id": "${alicloud_cen_transit_router.default.transit_router_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"priority":          "5",
						"marking_dscp":      "5",
						"transit_router_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_marking_policy_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_marking_policy_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_match_rules": []map[string]interface{}{
						{
							"match_dscp":                     "11",
							"dst_cidr":                       "::/0",
							"traffic_match_rule_description": "xxx",
							"protocol":                       "UDP",
							"src_cidr":                       "::/0",
							"traffic_match_rule_name":        "ttt",
							"address_family":                 "IPv6",
							"dst_port_range": []string{
								"1", "2"},
							"src_port_range": []string{
								"1", "2"},
						},
						{
							"match_dscp":                     "13",
							"dst_cidr":                       "192.169.6.6/32",
							"traffic_match_rule_description": "xxxhg",
							"protocol":                       "UDP",
							"src_cidr":                       "192.166.3.3/32",
							"traffic_match_rule_name":        "ttt信息发达",
							"address_family":                 "IPv4",
							"dst_port_range": []string{
								"1", "105"},
							"src_port_range": []string{
								"1", "101"},
						},
						{
							"match_dscp":                     "15",
							"traffic_match_rule_description": "765432",
							"traffic_match_rule_name":        "09876",
							"dst_port_range": []string{
								"1", "105"},
							"src_port_range": []string{
								"1", "101"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_match_rules.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_match_rules": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_match_rules.#": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_match_rules": []map[string]interface{}{
						{
							"address_family":                 "IPv4",
							"match_dscp":                     "12",
							"dst_cidr":                       "10.0.4.0/24",
							"traffic_match_rule_description": "xxxxxtt",
							"protocol":                       "SSH",
							"traffic_match_rule_name":        "gdafdax",
							"src_cidr":                       "10.0.2.0/24",
							"dst_port_range": []string{
								"22", "22"},
							"src_port_range": []string{
								"22", "22"},
						},
						{
							"address_family":                 "IPv6",
							"match_dscp":                     "18",
							"traffic_match_rule_description": "zzxxxxxtt",
							"protocol":                       "SSH",
							"traffic_match_rule_name":        "gdafdaxd",
							"src_cidr":                       "::/0",
							"dst_port_range": []string{
								"22", "22"},
							"src_port_range": []string{
								"22", "22"},
						},
						{
							"match_dscp":                     "55",
							"traffic_match_rule_description": "xx",
							"traffic_match_rule_name":        "yy",
							"dst_port_range": []string{
								"1", "101"},
							"src_port_range": []string{
								"1", "105"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_match_rules.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_match_rules": []map[string]interface{}{
						{
							"match_dscp":                     "12",
							"traffic_match_rule_description": "reordertestdesc",
							"traffic_match_rule_name":        "reordertest",
							"dst_port_range":                 []string{"1", "2"},
							"src_port_range":                 []string{"1", "2"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_match_rules.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"force": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

func TestAccAliCloudCenTrafficMarkingPolicy_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_traffic_marking_policy.default"
	acctest.CheckoutSupportedRegions(t, true, config.CenTRSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCENTrafficMarkingPolicyMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTrafficMarkingPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scentrafficmarkingpolicy%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCENTrafficMarkingPolicyBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"priority":                    "5",
					"marking_dscp":                "5",
					"transit_router_id":           "${alicloud_cen_transit_router.default.transit_router_id}",
					"description":                 name,
					"traffic_marking_policy_name": name,
					"traffic_match_rules": []map[string]interface{}{
						{
							"address_family":                 "IPv4",
							"match_dscp":                     "12",
							"dst_cidr":                       "10.0.4.0/24",
							"traffic_match_rule_description": "xxxxxtt",
							"protocol":                       "SSH",
							"traffic_match_rule_name":        "gdafdax",
							"src_cidr":                       "10.0.2.0/24",
							"dst_port_range": []string{
								"22", "22"},
							"src_port_range": []string{
								"22", "22"},
						},
						{
							"address_family":                 "IPv6",
							"match_dscp":                     "18",
							"traffic_match_rule_description": "zzxxxxxtt",
							"protocol":                       "SSH",
							"traffic_match_rule_name":        "gdafdaxd",
							"src_cidr":                       "::/0",
							"dst_port_range": []string{
								"22", "22"},
							"src_port_range": []string{
								"22", "22"},
						},
						{
							"match_dscp":                     "55",
							"traffic_match_rule_description": "xx",
							"traffic_match_rule_name":        "yy",
							"dst_port_range": []string{
								"1", "101"},
							"src_port_range": []string{
								"1", "105"},
						},
					},
					"force":   "true",
					"dry_run": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"priority":                    "5",
						"marking_dscp":                "5",
						"transit_router_id":           acctest.CHECKSET,
						"description":                 name,
						"traffic_marking_policy_name": name,
						"traffic_match_rules.#":       "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

// Single ports and API-returned equal pairs are equivalent; ImportStateVerify
// still compares every other attribute. Set element codes are hashes, so the
// imported rules are discovered from the state instead of a fixed index.
func testAccCenTrafficMarkingPolicyImportEqualPortPairs(states []*terraform.InstanceState) error {
	if len(states) != 1 || states[0] == nil {
		return fmt.Errorf("expected one imported traffic marking policy state, got %d", len(states))
	}
	attributes := states[0].Attributes
	checked := 0
	for key := range attributes {
		if !strings.HasPrefix(key, "traffic_match_rules.") || !strings.HasSuffix(key, ".dst_port_range.#") {
			continue
		}
		code := strings.TrimSuffix(strings.TrimPrefix(key, "traffic_match_rules."), ".dst_port_range.#")
		for _, field := range []string{"dst_port_range", "src_port_range"} {
			prefix := "traffic_match_rules." + code + "." + field
			count := attributes[prefix+".#"]
			first, ok := attributes[prefix+".0"]
			if !ok || (count != "1" && count != "2") {
				return fmt.Errorf("%s must contain one port or an equal pair, got count %q", prefix, count)
			}
			if count == "2" && attributes[prefix+".1"] != first {
				return fmt.Errorf("%s must contain equal ports, got %q and %q", prefix, first, attributes[prefix+".1"])
			}
		}
		checked++
	}
	if checked == 0 {
		return fmt.Errorf("imported state contains no traffic_match_rules elements")
	}
	return nil
}

func TestAccAliCloudCenTrafficMarkingPolicy_singlePortRange(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_traffic_marking_policy.default"
	acctest.CheckoutSupportedRegions(t, true, config.CenTRSupportRegions)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCENTrafficMarkingPolicyMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTrafficMarkingPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scentrafficmarkingpolicy%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCENTrafficMarkingPolicyBasicDependence0)
	rule := func(dst, src []string) []map[string]interface{} {
		return []map[string]interface{}{
			{
				"address_family":                 "IPv4",
				"match_dscp":                     "11",
				"dst_cidr":                       "10.0.0.0/24",
				"src_cidr":                       "10.0.1.0/24",
				"protocol":                       "TCP",
				"traffic_match_rule_name":        "singleport",
				"traffic_match_rule_description": "singleport",
				"dst_port_range":                 dst,
				"src_port_range":                 src,
			},
		}
	}
	// Mixed plans change or add another rule while the single-port rule keeps
	// its config form against the equal-pair form the API writes back.
	ruleWithSecond := func(dscp string) []map[string]interface{} {
		rules := rule([]string{"80"}, []string{"80"})
		second := map[string]interface{}{
			"address_family":                 "IPv4",
			"match_dscp":                     dscp,
			"dst_cidr":                       "10.0.8.0/24",
			"src_cidr":                       "10.0.9.0/24",
			"protocol":                       "TCP",
			"traffic_match_rule_name":        "second",
			"traffic_match_rule_description": "second",
			"dst_port_range":                 []string{"22", "22"},
			"src_port_range":                 []string{"22", "22"},
		}
		return append(rules, second)
	}
	checkPortRange := func(dst, src map[string]string) resource.TestCheckFunc {
		values := make(map[string]string)
		for k, val := range dst {
			values["dst_port_range."+k] = val
		}
		for k, val := range src {
			values["src_port_range."+k] = val
		}
		return resource.TestCheckTypeSetElemNestedAttrs(resourceId, "traffic_match_rules.*", values)
	}
	// Each config step is immediately followed by an import step: the imported
	// state must match the applied state whatever single-port or equal-pair
	// form the service reports back.
	steps := []resource.TestStep{
		{
			Config: testAccConfig(map[string]interface{}{
				"priority":            "5",
				"marking_dscp":        "5",
				"transit_router_id":   "${alicloud_cen_transit_router.default.transit_router_id}",
				"traffic_match_rules": rule([]string{"80"}, []string{"80"}),
				"force":               "true",
			}),
			Check: resource.ComposeTestCheckFunc(
				testAccCheck(map[string]string{
					"traffic_match_rules.#": "1",
				}),
				checkPortRange(map[string]string{"0": "80"}, map[string]string{"0": "80"}),
			),
		},
		{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateVerifyIgnore: []string{"dry_run", "force",
				"traffic_match_rules.0.dst_port_range", "traffic_match_rules.0.src_port_range"},
			ImportStateCheck: testAccCenTrafficMarkingPolicyImportEqualPortPairs,
		},
	}
	// equalPortPairs marks configs whose rules only use single ports or equal
	// pairs, so the imported port form can be validated by the import check.
	// ImportStateVerify flattens TypeSet attributes by sequential index, so the
	// form-only port difference is ignored per index and re-checked by the
	// import check on the imported state.
	configWithImport := func(rules []map[string]interface{}, dst, src map[string]string, equalPortPairs bool) {
		importStep := resource.TestStep{
			ResourceName:            resourceId,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"dry_run", "force"},
		}
		if equalPortPairs {
			importStep.ImportStateCheck = testAccCenTrafficMarkingPolicyImportEqualPortPairs
			for i := 0; i < len(rules); i++ {
				importStep.ImportStateVerifyIgnore = append(importStep.ImportStateVerifyIgnore,
					fmt.Sprintf("traffic_match_rules.%d.dst_port_range", i),
					fmt.Sprintf("traffic_match_rules.%d.src_port_range", i))
			}
		}
		steps = append(steps,
			resource.TestStep{
				Config: testAccConfig(map[string]interface{}{
					"traffic_match_rules": rules,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_match_rules.#": fmt.Sprintf("%d", len(rules)),
					}),
					checkPortRange(dst, src),
				),
			},
			importStep,
		)
	}
	// Mixed plans change or add another rule while the single-port rule keeps
	// its config form against the equal-pair form the API writes back.
	configWithImport(ruleWithSecond("12"), map[string]string{"0": "80"}, map[string]string{"0": "80"}, true)
	configWithImport(ruleWithSecond("13"), map[string]string{"0": "80"}, map[string]string{"0": "80"}, true)
	configWithImport(rule([]string{"80"}, []string{"80"}), map[string]string{"0": "80"}, map[string]string{"0": "80"}, true)
	configWithImport(rule([]string{"20"}, []string{"80"}), map[string]string{"0": "20"}, map[string]string{"0": "80"}, true)
	configWithImport(rule([]string{"80"}, []string{"80"}), map[string]string{"0": "80"}, map[string]string{"0": "80"}, true)
	configWithImport(rule([]string{"-1", "-1"}, []string{"-1", "-1"}), map[string]string{"0": "-1", "1": "-1"}, map[string]string{"0": "-1", "1": "-1"}, true)
	configWithImport(rule([]string{"-1"}, []string{"-1"}), map[string]string{"0": "-1"}, map[string]string{"0": "-1"}, true)
	configWithImport(rule([]string{"22", "22"}, []string{"22", "22"}), map[string]string{"0": "22", "1": "22"}, map[string]string{"0": "22", "1": "22"}, true)
	// A real port range is never rewritten to another equivalent form.
	configWithImport(rule([]string{"1", "105"}, []string{"1", "101"}), map[string]string{"0": "1", "1": "105"}, map[string]string{"0": "1", "1": "101"}, false)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps:             steps,
	})
}

var AliCloudCENTrafficMarkingPolicyMap0 = map[string]string{
	"status":                    acctest.CHECKSET,
	"traffic_marking_policy_id": acctest.CHECKSET,
}

func AliCloudCENTrafficMarkingPolicyBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}
resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
}

resource "alicloud_cen_transit_router" "default" {
  cen_id              = alicloud_cen_instance.default.id
  transit_router_name = var.name
}
`, name)
}

func TestUnitAccAliCloudCENTrafficMarkingPolicy(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_cen_traffic_marking_policy"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_cen_traffic_marking_policy"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"priority":                    5,
		"dry_run":                     true,
		"description":                 "CreateCenTrafficMarkingPolicyValue",
		"traffic_marking_policy_name": "CreateCenTrafficMarkingPolicyValue",
		"marking_dscp":                5,
		"transit_router_id":           "CreateCenTrafficMarkingPolicyValue",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}

	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"TrafficMarkingPolicies": []interface{}{
			map[string]interface{}{
				"TrafficMarkingPolicyStatus":      "Active",
				"TrafficMarkingPolicyId":          "CreateCenTrafficMarkingPolicyValue",
				"MarkingDscp":                     5,
				"TrafficMarkingPolicyName":        "CreateCenTrafficMarkingPolicyValue",
				"Priority":                        5,
				"TrafficMarkingPolicyDescription": "CreateCenTrafficMarkingPolicyValue",
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		"TrafficMarkingPolicyId": "CreateCenTrafficMarkingPolicyValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_cen_traffic_marking_policy", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCbnClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = cen.ResourceAliCloudCenTrafficMarkingPolicyCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateTrafficMarkingPolicy" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := cen.ResourceAliCloudCenTrafficMarkingPolicyCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_cen_traffic_marking_policy"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCbnClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = cen.ResourceAliCloudCenTrafficMarkingPolicyUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"description":                 "UpdateCenTrafficMarkingPolicyValue",
		"traffic_marking_policy_name": "UpdateCenTrafficMarkingPolicyValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_cen_traffic_marking_policy", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_cen_traffic_marking_policy"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"TrafficMarkingPolicies": []interface{}{
			map[string]interface{}{
				"TrafficMarkingPolicyName":        "UpdateCenTrafficMarkingPolicyValue",
				"TrafficMarkingPolicyDescription": "UpdateCenTrafficMarkingPolicyValue",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateTrafficMarkingPolicyAttribute" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := cen.ResourceAliCloudCenTrafficMarkingPolicyUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_cen_traffic_marking_policy"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	diff, err = acctest.NewInstanceDiff("alicloud_cen_traffic_marking_policy", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_cen_traffic_marking_policy"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ListTrafficMarkingPolicies" {
				switch errorCode {
				case "{}":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := cen.ResourceAliCloudCenTrafficMarkingPolicyRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCbnClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = cen.ResourceAliCloudCenTrafficMarkingPolicyDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = acctest.NewInstanceDiff("alicloud_cen_traffic_marking_policy", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_cen_traffic_marking_policy"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteTrafficMarkingPolicy" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			if *action == "ListTrafficMarkingPolicies" {
				return notFoundResponseMock("{}")
			}
			return ReadMockResponse, nil
		})
		err := cen.ResourceAliCloudCenTrafficMarkingPolicyDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

// Test Cen TrafficMarkingPolicy. >>> Resource test cases, automatically generated.
// Case TR支持IPv6-善问-线上 7854
func TestAccAliCloudCenTrafficMarkingPolicy_basic7854(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_traffic_marking_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTrafficMarkingPolicyMap7854)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTrafficMarkingPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scentrafficmarkingpolicy%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTrafficMarkingPolicyBasicDependence7854)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"marking_dscp":      "11",
					"priority":          "11",
					"transit_router_id": "${alicloud_cen_transit_router.default8JJJSl.transit_router_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"marking_dscp":      "11",
						"priority":          "11",
						"transit_router_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "xxx",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "xxx",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_marking_policy_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_marking_policy_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_match_rules": []map[string]interface{}{
						{
							"address_family":                 "IPv4",
							"match_dscp":                     "12",
							"dst_cidr":                       "10.0.4.0/24",
							"traffic_match_rule_description": "xxxxxtt",
							"protocol":                       "SSH",
							"traffic_match_rule_name":        "gdafdax",
							"src_cidr":                       "10.0.2.0/24",
							"dst_port_range": []string{
								"22", "22"},
							"src_port_range": []string{
								"22", "22"},
						},
						{
							"address_family":                 "IPv6",
							"match_dscp":                     "18",
							"traffic_match_rule_description": "zzxxxxxtt",
							"protocol":                       "SSH",
							"traffic_match_rule_name":        "gdafdaxd",
							"src_cidr":                       "::/0",
							"dst_port_range": []string{
								"22", "22"},
							"src_port_range": []string{
								"22", "22"},
						},
						{
							"match_dscp":                     "55",
							"traffic_match_rule_description": "xx",
							"traffic_match_rule_name":        "yy",
							"dst_port_range": []string{
								"1", "101"},
							"src_port_range": []string{
								"1", "105"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_match_rules.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_match_rules": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_match_rules.#": "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_match_rules": []map[string]interface{}{
						{
							"address_family":                 "IPv4",
							"match_dscp":                     "12",
							"dst_cidr":                       "10.0.4.0/24",
							"traffic_match_rule_description": "xxxxxtt",
							"protocol":                       "SSH",
							"traffic_match_rule_name":        "gdafdax",
							"src_cidr":                       "10.0.2.0/24",
							"dst_port_range": []string{
								"22", "22"},
							"src_port_range": []string{
								"22", "22"},
						},
						{
							"address_family":                 "IPv6",
							"match_dscp":                     "18",
							"traffic_match_rule_description": "zzxxxxxtt",
							"protocol":                       "SSH",
							"traffic_match_rule_name":        "gdafdaxd",
							"src_cidr":                       "::/0",
							"dst_port_range": []string{
								"22", "22"},
							"src_port_range": []string{
								"22", "22"},
						},
						{
							"match_dscp":                     "55",
							"traffic_match_rule_description": "xx",
							"traffic_match_rule_name":        "yy",
							"dst_port_range": []string{
								"1", "101"},
							"src_port_range": []string{
								"1", "105"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_match_rules.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"force": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

func TestAccAliCloudCenTrafficMarkingPolicy_basic7854_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_traffic_marking_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCenTrafficMarkingPolicyMap7854)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCenServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCenTrafficMarkingPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scentrafficmarkingpolicy%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCenTrafficMarkingPolicyBasicDependence7854)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"traffic_marking_policy_name": name,
					"marking_dscp":                "11",
					"priority":                    "11",
					"transit_router_id":           "${alicloud_cen_transit_router.default8JJJSl.transit_router_id}",
					"traffic_match_rules": []map[string]interface{}{
						{
							"match_dscp":                     "11",
							"dst_cidr":                       "::/0",
							"traffic_match_rule_description": "xxx",
							"protocol":                       "UDP",
							"src_cidr":                       "::/0",
							"traffic_match_rule_name":        "ttt",
							"address_family":                 "IPv6",
							"dst_port_range": []string{
								"1", "2"},
							"src_port_range": []string{
								"1", "2"},
						},
						{
							"match_dscp":                     "13",
							"dst_cidr":                       "192.169.6.6/32",
							"traffic_match_rule_description": "xxxhg",
							"protocol":                       "UDP",
							"src_cidr":                       "192.166.3.3/32",
							"traffic_match_rule_name":        "ttt信息发达",
							"address_family":                 "IPv4",
							"dst_port_range": []string{
								"1", "105"},
							"src_port_range": []string{
								"1", "101"},
						},
						{
							"match_dscp":                     "15",
							"traffic_match_rule_description": "765432",
							"traffic_match_rule_name":        "09876",
							"dst_port_range": []string{
								"1", "105"},
							"src_port_range": []string{
								"1", "101"},
						},
					},
					"description": "ttt",
					"force":       "true",
					"dry_run":     "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"traffic_marking_policy_name": name,
						"marking_dscp":                "11",
						"priority":                    "11",
						"transit_router_id":           acctest.CHECKSET,
						"traffic_match_rules.#":       "3",
						"description":                 "ttt",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "force"},
			},
		},
	})
}

var AliCloudCenTrafficMarkingPolicyMap7854 = map[string]string{
	"status":                    acctest.CHECKSET,
	"traffic_marking_policy_id": acctest.CHECKSET,
}

func AliCloudCenTrafficMarkingPolicyBasicDependence7854(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_cen_instance" "defaultcIz05m" {
  cen_instance_name = var.name
}

resource "alicloud_cen_transit_router" "default8JJJSl" {
  support_multicast          = true
  cen_id                     = alicloud_cen_instance.defaultcIz05m.id
  transit_router_name        = format("%%s1", var.name)
  transit_router_description = "tr"
}


`, name)
}

// Test Cen TrafficMarkingPolicy. <<< Resource test cases, automatically generated.

func TestUnitAliCloudCenTrafficMarkingPolicyPortRangeHash(t *testing.T) {
	resourceSchema := acctest.Provider.ResourcesMap["alicloud_cen_traffic_marking_policy"]
	if !assert.NotNil(t, resourceSchema) {
		return
	}
	setFunc := resourceSchema.Schema["traffic_match_rules"].Set
	if !assert.NotNil(t, setFunc) {
		return
	}
	rule := func(dst, src []interface{}) map[string]interface{} {
		return map[string]interface{}{
			"match_dscp":                     11,
			"dst_cidr":                       "10.0.0.0/24",
			"src_cidr":                       "10.0.1.0/24",
			"protocol":                       "TCP",
			"address_family":                 "IPv4",
			"traffic_match_rule_name":        "rule",
			"traffic_match_rule_description": "rule",
			"dst_port_range":                 dst,
			"src_port_range":                 src,
		}
	}

	// A pair of equal ports is the same rule identity as the single port it stands for.
	assert.Equal(t, setFunc(rule([]interface{}{80}, []interface{}{81})), setFunc(rule([]interface{}{80, 80}, []interface{}{81})))
	assert.Equal(t, setFunc(rule([]interface{}{80}, []interface{}{81})), setFunc(rule([]interface{}{80}, []interface{}{81, 81})))
	// Real ranges, different ports and a reordered range keep distinct identities.
	assert.NotEqual(t, setFunc(rule([]interface{}{80}, []interface{}{81})), setFunc(rule([]interface{}{80, 81}, []interface{}{81})))
	assert.NotEqual(t, setFunc(rule([]interface{}{80}, []interface{}{81})), setFunc(rule([]interface{}{80}, []interface{}{82})))
	assert.NotEqual(t, setFunc(rule([]interface{}{1, 2}, []interface{}{81})), setFunc(rule([]interface{}{2, 1}, []interface{}{81})))
	// A single -1 is the documented "any port" value and stands for the [-1, -1] pair.
	assert.Equal(t, setFunc(rule([]interface{}{-1}, []interface{}{81})), setFunc(rule([]interface{}{-1, -1}, []interface{}{81})))
}

// A mixed plan changes another rule while an unchanged rule holds a different
// but equivalent port form than the raw form kept in state. The plan must not
// report port-range length changes for that unchanged rule, because Update
// only sends Delete/Add requests for really changed rules, and the planned
// state must keep every element that is not really changed. A real port
// change keeps its diff and reaches the planned state.
func TestUnitAliCloudCenTrafficMarkingPolicyMixedPlanSteadyForm(t *testing.T) {
	res := acctest.Provider.ResourcesMap["alicloud_cen_traffic_marking_policy"]
	if !assert.NotNil(t, res) {
		return
	}
	single := func(port int) []interface{} { return []interface{}{port} }
	pair := func(port int) []interface{} { return []interface{}{port, port} }
	portRange := func(from, to int) []interface{} { return []interface{}{from, to} }
	rule := func(name string, dscp int, dst, src []interface{}) map[string]interface{} {
		return map[string]interface{}{
			"match_dscp":                     dscp,
			"dst_cidr":                       "10.0.0.0/24",
			"src_cidr":                       "10.0.1.0/24",
			"protocol":                       "TCP",
			"address_family":                 "IPv4",
			"traffic_match_rule_name":        name,
			"traffic_match_rule_description": name,
			"dst_port_range":                 dst,
			"src_port_range":                 src,
		}
	}
	portOnlyRule := func(dst, src []interface{}) map[string]interface{} {
		return map[string]interface{}{
			"dst_port_range": dst,
			"src_port_range": src,
		}
	}
	state := func(rules ...map[string]interface{}) *sdkterraform.InstanceState {
		writer := &schema.MapFieldWriter{Schema: res.Schema}
		for key, value := range map[string]interface{}{
			"priority":                  5,
			"marking_dscp":              5,
			"transit_router_id":         "tr-123",
			"status":                    "Active",
			"traffic_marking_policy_id": "tmp-123",
		} {
			assert.Nil(t, writer.WriteField([]string{key}, value))
		}
		items := make([]interface{}, 0, len(rules))
		for _, item := range rules {
			items = append(items, item)
		}
		assert.Nil(t, writer.WriteField([]string{"traffic_match_rules"}, items))
		return &sdkterraform.InstanceState{ID: "tr-123:tmp-123", Attributes: writer.Map()}
	}
	config := func(rules ...map[string]interface{}) *sdkterraform.ResourceConfig {
		raw := map[string]interface{}{
			"priority":          5,
			"marking_dscp":      5,
			"transit_router_id": "tr-123",
		}
		items := make([]interface{}, 0, len(rules))
		for _, item := range rules {
			items = append(items, item)
		}
		raw["traffic_match_rules"] = items
		return sdkterraform.NewResourceConfigRaw(raw)
	}
	// Terraform hands the provider a cty plan value, so a rule field that is
	// not yet known is a genuine unknown there. Shimming a cty config keeps
	// that unknown through ComputedKeys; NewResourceConfigRaw cannot express
	// one, and its unknown-value sentinel is just an ordinary string.
	ruleConfigType := res.CoreConfigSchema().ImpliedType().AttributeType("traffic_match_rules").ElementType()
	ctyRule := func(item map[string]interface{}, unknownName bool) cty.Value {
		value := make(map[string]cty.Value)
		for name, typ := range ruleConfigType.AttributeTypes() {
			value[name] = cty.NullVal(typ)
		}
		value["match_dscp"] = cty.NumberIntVal(int64(item["match_dscp"].(int)))
		value["dst_cidr"] = cty.StringVal(item["dst_cidr"].(string))
		value["src_cidr"] = cty.StringVal(item["src_cidr"].(string))
		value["protocol"] = cty.StringVal(item["protocol"].(string))
		value["address_family"] = cty.StringVal(item["address_family"].(string))
		value["traffic_match_rule_name"] = cty.StringVal(item["traffic_match_rule_name"].(string))
		value["traffic_match_rule_description"] = cty.StringVal(item["traffic_match_rule_description"].(string))
		if unknownName {
			value["traffic_match_rule_name"] = cty.UnknownVal(cty.String)
		}
		ports := func(key string) cty.Value {
			values := make([]cty.Value, 0, 2)
			for _, port := range item[key].([]interface{}) {
				values = append(values, cty.NumberIntVal(int64(port.(int))))
			}
			return cty.ListVal(values)
		}
		value["dst_port_range"] = ports("dst_port_range")
		value["src_port_range"] = ports("src_port_range")
		return cty.ObjectVal(value)
	}
	shimmedConfig := func(rules ...cty.Value) *sdkterraform.ResourceConfig {
		attrs := make(map[string]cty.Value)
		for name, typ := range res.CoreConfigSchema().ImpliedType().AttributeTypes() {
			attrs[name] = cty.NullVal(typ)
		}
		attrs["priority"] = cty.NumberIntVal(5)
		attrs["marking_dscp"] = cty.NumberIntVal(5)
		attrs["transit_router_id"] = cty.StringVal("tr-123")
		attrs["traffic_match_rules"] = cty.SetVal(rules)
		return sdkterraform.NewResourceConfigShimmed(cty.ObjectVal(attrs), res.CoreConfigSchema())
	}
	// A mixed plan also removes the old form of the changed rule and adds its
	// new one; those whole-element removals/additions legitimately touch the
	// port-range attributes with one side empty ("" for values, "0" for list
	// counts). The phantom this resource suppresses always diffs both forms
	// of the same unchanged element, so only attributes holding values on
	// both sides must stay equal.
	assertNoPortRangeDiff := func(t *testing.T, diff *sdkterraform.InstanceDiff) {
		if diff == nil {
			return
		}
		for key, attr := range diff.Attributes {
			if !strings.Contains(key, "port_range") {
				continue
			}
			if attr.Old == "" || attr.New == "" || attr.Old == "0" || attr.New == "0" {
				continue
			}
			if attr.New != attr.Old {
				t.Errorf("unexpected port range diff %s: %#v", key, attr)
			}
		}
	}
	plannedRuleCode := func(attrs map[string]string, name string) string {
		for key, value := range attrs {
			if !strings.HasPrefix(key, "traffic_match_rules.") || !strings.HasSuffix(key, ".traffic_match_rule_name") {
				continue
			}
			if value == name {
				return strings.TrimSuffix(strings.TrimPrefix(key, "traffic_match_rules."), ".traffic_match_rule_name")
			}
		}
		return ""
	}
	plannedPortRange := func(t *testing.T, attrs map[string]string, name, field string, want ...int) {
		code := plannedRuleCode(attrs, name)
		if !assert.NotEmpty(t, code, "rule %q is missing from the planned state", name) {
			return
		}
		prefix := "traffic_match_rules." + code + "." + field
		assert.Equal(t, strconv.Itoa(len(want)), attrs[prefix+".#"])
		for i, port := range want {
			assert.Equal(t, strconv.Itoa(port), attrs[fmt.Sprintf("%s.%d", prefix, i)])
		}
	}
	plannedElementCount := func(t *testing.T, attrs map[string]string, want int) {
		codes := make(map[string]bool)
		for key := range attrs {
			if !strings.HasPrefix(key, "traffic_match_rules.") || !strings.HasSuffix(key, ".dst_port_range.#") {
				continue
			}
			codes[strings.TrimSuffix(strings.TrimPrefix(key, "traffic_match_rules."), ".dst_port_range.#")] = true
		}
		assert.Equal(t, want, len(codes), "planned traffic_match_rules elements: %v", codes)
	}
	plannedPortOnlyRule := func(t *testing.T, attrs map[string]string, want ...int) {
		found := false
		for key, count := range attrs {
			if !strings.HasPrefix(key, "traffic_match_rules.") || !strings.HasSuffix(key, ".dst_port_range.#") {
				continue
			}
			if count != strconv.Itoa(len(want)) {
				continue
			}
			prefix := strings.TrimSuffix(key, ".#")
			matched := true
			for i, port := range want {
				if attrs[fmt.Sprintf("%s.%d", prefix, i)] != strconv.Itoa(port) {
					matched = false
					break
				}
			}
			if matched {
				found = true
			}
		}
		assert.True(t, found, "port-only rule with ports %v is missing from the planned state", want)
	}
	scenarios := []struct {
		name     string
		state    []map[string]interface{}
		config   []map[string]interface{}
		configFn func() *sdkterraform.ResourceConfig
		wantPlan bool
		planned  func(t *testing.T, attrs map[string]string)
	}{
		{
			name:   "mixed plan, single-port config against equal-pair state",
			state:  []map[string]interface{}{rule("steady", 11, pair(80), pair(80)), rule("changed", 12, pair(22), pair(22))},
			config: []map[string]interface{}{rule("steady", 11, single(80), single(80)), rule("changed", 13, pair(22), pair(22))},
			planned: func(t *testing.T, attrs map[string]string) {
				plannedElementCount(t, attrs, 2)
				plannedPortRange(t, attrs, "steady", "dst_port_range", 80, 80)
				plannedPortRange(t, attrs, "steady", "src_port_range", 80, 80)
			},
			wantPlan: true,
		},
		{
			name:   "mixed plan, equal-pair config against single-port state",
			state:  []map[string]interface{}{rule("steady", 11, single(80), single(80)), rule("changed", 12, pair(22), pair(22))},
			config: []map[string]interface{}{rule("steady", 11, pair(80), pair(80)), rule("changed", 13, pair(22), pair(22))},
			planned: func(t *testing.T, attrs map[string]string) {
				plannedElementCount(t, attrs, 2)
				plannedPortRange(t, attrs, "steady", "dst_port_range", 80)
				plannedPortRange(t, attrs, "steady", "src_port_range", 80)
			},
			wantPlan: true,
		},
		{
			name:     "steady plan, single-port config against equal-pair state",
			state:    []map[string]interface{}{rule("steady", 11, pair(80), pair(80))},
			config:   []map[string]interface{}{rule("steady", 11, single(80), single(80))},
			wantPlan: false,
		},
		{
			name:   "real port change to another single port",
			state:  []map[string]interface{}{rule("steady", 11, pair(80), pair(80))},
			config: []map[string]interface{}{rule("steady", 11, single(81), pair(80))},
			planned: func(t *testing.T, attrs map[string]string) {
				plannedElementCount(t, attrs, 1)
				plannedPortRange(t, attrs, "steady", "dst_port_range", 81)
				plannedPortRange(t, attrs, "steady", "src_port_range", 80, 80)
			},
			wantPlan: true,
		},
		{
			name:   "real port change to a port range",
			state:  []map[string]interface{}{rule("steady", 11, pair(80), pair(80))},
			config: []map[string]interface{}{rule("steady", 11, portRange(80, 81), pair(80))},
			planned: func(t *testing.T, attrs map[string]string) {
				plannedElementCount(t, attrs, 1)
				plannedPortRange(t, attrs, "steady", "dst_port_range", 80, 81)
				plannedPortRange(t, attrs, "steady", "src_port_range", 80, 80)
			},
			wantPlan: true,
		},
		{
			name:   "port-only rule keeps its element in a mixed plan",
			state:  []map[string]interface{}{portOnlyRule(pair(80), pair(80)), rule("changed", 12, pair(22), pair(22))},
			config: []map[string]interface{}{portOnlyRule(single(80), single(80)), rule("changed", 13, pair(22), pair(22))},
			planned: func(t *testing.T, attrs map[string]string) {
				plannedElementCount(t, attrs, 2)
				plannedPortOnlyRule(t, attrs, 80, 80)
			},
			wantPlan: true,
		},
		{
			name:  "mixed plan with unknown values reports no phantom port diff",
			state: []map[string]interface{}{rule("steady", 11, pair(80), pair(80)), rule("changing", 12, pair(22), pair(22))},
			configFn: func() *sdkterraform.ResourceConfig {
				return shimmedConfig(
					ctyRule(rule("steady", 11, single(80), single(80)), false),
					ctyRule(rule("changing", 13, pair(22), pair(22)), true),
				)
			},
			planned: func(t *testing.T, attrs map[string]string) {
				plannedElementCount(t, attrs, 2)
				plannedPortRange(t, attrs, "steady", "dst_port_range", 80, 80)
				plannedPortRange(t, attrs, "steady", "src_port_range", 80, 80)
			},
			wantPlan: true,
		},
	}
	for _, tt := range scenarios {
		t.Run(tt.name, func(t *testing.T) {
			instance := state(tt.state...)
			resourceConfig := config(tt.config...)
			if tt.configFn != nil {
				resourceConfig = tt.configFn()
			}
			diff, err := res.Diff(context.Background(), instance, resourceConfig, nil)
			if !assert.Nil(t, err) {
				return
			}
			assertNoPortRangeDiff(t, diff)
			planned := false
			if diff != nil {
				for _, attr := range diff.Attributes {
					if attr.New != attr.Old || attr.NewComputed {
						planned = true
						break
					}
				}
			}
			assert.Equal(t, tt.wantPlan, planned)
			if diff == nil || tt.planned == nil {
				return
			}
			attrs, err := diff.Apply(instance.Attributes, res.CoreConfigSchema())
			if !assert.Nil(t, err) {
				return
			}
			tt.planned(t, attrs)
		})
	}
}
