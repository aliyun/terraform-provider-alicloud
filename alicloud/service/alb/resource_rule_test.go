package alb_test

// collection-order: bypass rule_actions.cors_config.allow_headers -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass rule_actions.cors_config.allow_methods -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass rule_actions.cors_config.allow_origin -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass rule_actions.cors_config.expose_headers -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudALBRule_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"priority":    "666",
					"rule_conditions": []map[string]interface{}{
						{
							"cookie_config": []map[string]interface{}{
								{
									"values": []map[string]interface{}{
										{
											"key":   "created",
											"value": "tf",
										},
									},
								},
							},
							"type": "Cookie",
						},
					},
					"rule_actions": []map[string]interface{}{
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "666",
						"rule_actions.#":    "1",
						"rule_conditions.#": "1",
					}),
					checkAlbRuleActionIdentity(resourceId,
						albRuleActionExpectation{actionType: "ForwardGroup", order: "9", groupBlock: "forward_group_config", serverGroupAddr: "alicloud_alb_server_group.default"},
					),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A rule must end with one terminal action (ForwardGroup, Redirect
				// or FixedResponse); the API rejects a TrafficMirror-only rule
				// with IllegalParam.RuleAction, so mirror traffic and forward.
				// The mirror target must differ from the forward target server
				// group, otherwise the API rejects with
				// OperationDenied.SameGroupForForwardAndMirrorAction.
				Config: testAccConfig(map[string]interface{}{
					"rule_name": name + "Update",
					"rule_actions": []map[string]interface{}{
						{
							"traffic_mirror_config": []map[string]interface{}{
								{
									"target_type": "ForwardGroupMirror",
									"mirror_group_config": []map[string]interface{}{
										{
											"server_group_tuples": []map[string]interface{}{
												{
													"server_group_id": "${alicloud_alb_server_group.mirror.id}",
												},
											},
										},
									},
								},
							},
							"order": "1",
							"type":  "TrafficMirror",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name":      name + "Update",
						"rule_actions.#": "2",
					}),
					checkAlbRuleActionIdentity(resourceId,
						albRuleActionExpectation{actionType: "TrafficMirror", order: "1", groupBlock: "traffic_mirror_config", serverGroupAddr: "alicloud_alb_server_group.mirror"},
						albRuleActionExpectation{actionType: "ForwardGroup", order: "9", groupBlock: "forward_group_config", serverGroupAddr: "alicloud_alb_server_group.default"},
					),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"priority": "7",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"priority": "7",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"redirect_config": []map[string]interface{}{
								{
									"host":      "ww.ali.com",
									"http_code": "301",
									"path":      "/test",
									"port":      "10",
									"protocol":  "HTTP",
									"query":     "query",
								},
							},
							"order": "4",
							"type":  "Redirect",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"fixed_response_config": []map[string]interface{}{
								{
									"content":      "tf-testAcc",
									"content_type": "application/json",
									"http_code":    "200",
								},
							},
							"order": "2",
							"type":  "FixedResponse",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"insert_header_config": []map[string]interface{}{
								{
									"key":        "tf-insert-header",
									"value":      "SLBId",
									"value_type": "SystemDefined",
								},
							},
							"order": "3",
							"type":  "InsertHeader",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
											"weight":          "0",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "2",
					}),
					checkAlbRuleActionIdentity(resourceId,
						albRuleActionExpectation{actionType: "InsertHeader", order: "3"},
						albRuleActionExpectation{actionType: "ForwardGroup", order: "9", groupBlock: "forward_group_config", serverGroupAddr: "alicloud_alb_server_group.default"},
					),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"remove_header_config": []map[string]interface{}{
								{
									"key": "tf-remove-header",
								},
							},
							"order": "3",
							"type":  "RemoveHeader",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
											"weight":          "1",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "2",
					}),
					checkAlbRuleActionIdentity(resourceId,
						albRuleActionExpectation{actionType: "RemoveHeader", order: "3"},
						albRuleActionExpectation{actionType: "ForwardGroup", order: "9", groupBlock: "forward_group_config", serverGroupAddr: "alicloud_alb_server_group.default"},
					),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"rewrite_config": []map[string]interface{}{
								{
									"host":  "www.test.com",
									"path":  "/test",
									"query": "test",
								},
							},
							"order": "5",
							"type":  "Rewrite",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
											"weight":          "1",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "2",
					}),
					checkAlbRuleActionIdentity(resourceId,
						albRuleActionExpectation{actionType: "Rewrite", order: "5"},
						albRuleActionExpectation{actionType: "ForwardGroup", order: "9", groupBlock: "forward_group_config", serverGroupAddr: "alicloud_alb_server_group.default"},
					),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"redirect_config": []map[string]interface{}{
								{
									"host":      "ww.ali.com",
									"http_code": "301",
									"path":      "/test",
									"port":      "10",
									"protocol":  "HTTP",
									"query":     "query",
								},
							},
							"order": "2",
							"type":  "Redirect",
						},
						{
							"traffic_limit_config": []map[string]interface{}{
								{
									"qps":        "120",
									"per_ip_qps": "120",
								},
							},
							"order": "1",
							"type":  "TrafficLimit",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "3",
					}),
					checkAlbRuleActionIdentity(resourceId,
						albRuleActionExpectation{actionType: "TrafficLimit", order: "1"},
						albRuleActionExpectation{actionType: "Redirect", order: "2"},
						albRuleActionExpectation{actionType: "ForwardGroup", order: "9", groupBlock: "forward_group_config", serverGroupAddr: "alicloud_alb_server_group.default"},
					),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"cors_config": []map[string]interface{}{
								{
									"allow_origin":      []string{"http://test1.com", "http://test2.com", "http://test3.com"},
									"allow_methods":     []string{"GET", "POST", "PUT"},
									"allow_headers":     []string{"tf_test", "tf_test2", "tf_test3"},
									"expose_headers":    []string{"tf_test", "tf_test2", "tf_test3"},
									"allow_credentials": "on",
									"max_age":           "10",
								},
							},
							"order": "1",
							"type":  "Cors",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
											"weight":          "2",
										},
									},
								},
							},
							"order": "2",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "2",
					}),
					checkAlbRuleActionIdentity(resourceId,
						albRuleActionExpectation{actionType: "Cors", order: "1"},
						albRuleActionExpectation{actionType: "ForwardGroup", order: "2", groupBlock: "forward_group_config", serverGroupAddr: "alicloud_alb_server_group.default"},
					),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"cookie_config": []map[string]interface{}{
								{
									"values": []map[string]interface{}{
										{
											"key":   "createdupdate",
											"value": "tfupdate",
										},
									},
								},
							},
							"type": "Cookie",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"source_ip_config": []map[string]interface{}{
								{
									"values": []string{"192.168.1.0/24"},
								},
							},
							"type": "SourceIp",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"header_config": []map[string]interface{}{
								{
									"key":    "Port",
									"values": []string{"5006"},
								},
							},
							"type": "Header",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"host_config": []map[string]interface{}{
								{
									"values": []string{"www.test.com"},
								},
							},
							"type": "Host",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"method_config": []map[string]interface{}{
								{
									"values": []string{"PUT"},
								},
							},
							"type": "Method",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"path_config": []map[string]interface{}{
								{
									"values": []string{"/test"},
								},
							},
							"type": "Path",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"query_string_config": []map[string]interface{}{
								{
									"values": []map[string]interface{}{
										{
											"key":   "test",
											"value": "test",
										},
									},
								},
							},
							"type": "QueryString",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name": name,
					"priority":  "777",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": name,
						"priority":  "777",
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

func TestAccAliCloudALBRule_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"priority":    "666",
					"rule_actions": []map[string]interface{}{
						{
							"cors_config": []map[string]interface{}{
								{
									"allow_origin":      []string{"http://test1.com", "http://test2.com", "http://test3.com"},
									"allow_methods":     []string{"GET", "POST", "PUT"},
									"allow_headers":     []string{"tf_test", "tf_test2", "tf_test3"},
									"expose_headers":    []string{"tf_test", "tf_test2", "tf_test3"},
									"allow_credentials": "on",
									"max_age":           "10",
								},
							},
							"order": "1",
							"type":  "Cors",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
											"weight":          "0",
										},
									},
								},
							},
							"order": "2",
							"type":  "ForwardGroup",
						},
					},
					"rule_conditions": []map[string]interface{}{
						{
							"cookie_config": []map[string]interface{}{
								{
									"values": []map[string]interface{}{
										{
											"key":   "created",
											"value": "tf",
										},
									},
								},
							},
							"type": "Cookie",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "666",
						"rule_actions.#":    "2",
						"rule_conditions.#": "1",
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

func TestAccAliCloudALBRule_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"priority":    "666",
					"direction":   "Response",
					"rule_conditions": []map[string]interface{}{
						{
							"header_config": []map[string]interface{}{
								{
									"key":    "Port",
									"values": []string{"5006"},
								},
							},
							"type": "Header",
						},
					},
					"rule_actions": []map[string]interface{}{
						{
							"fixed_response_config": []map[string]interface{}{
								{
									"content":      "tf-testAcc",
									"content_type": "application/json",
									"http_code":    "200",
								},
							},
							"order": "2",
							"type":  "FixedResponse",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "666",
						"direction":         "Response",
						"rule_actions.#":    "1",
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"response_header_config": []map[string]interface{}{
								{
									"key":    "Port",
									"values": []string{"5006"},
								},
							},
							"type": "ResponseHeader",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_conditions": []map[string]interface{}{
						{
							"response_status_code_config": []map[string]interface{}{
								{
									"values": []string{"500"},
								},
							},
							"type": "ResponseStatusCode",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_conditions.#": "1",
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

func TestAccAliCloudALBRule_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"priority":    "666",
					"direction":   "Request",
					"rule_conditions": []map[string]interface{}{
						{
							"host_config": []map[string]interface{}{
								{
									"values": []string{"www.test.com"},
								},
							},
							"type": "Host",
						},
					},
					"rule_actions": []map[string]interface{}{
						{
							"insert_header_config": []map[string]interface{}{
								{
									"key":        "tf-insert-header",
									"value":      "SLBId",
									"value_type": "SystemDefined",
								},
							},
							"order": "3",
							"type":  "InsertHeader",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
											"weight":          "1",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "666",
						"direction":         "Request",
						"rule_actions.#":    "2",
						"rule_conditions.#": "1",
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

// TestAccAliCloudALBRule_removeHeader covers RemoveHeader on the create path.
// TestAccAliCloudALBRule_basic0 only adds a RemoveHeader action at an update
// step, which is why the create path stayed broken. A rule must carry exactly
// one final action executed last, so RemoveHeader is declared next to a
// ForwardGroup with a larger order.
func TestAccAliCloudALBRule_removeHeader(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"priority":    "666",
					"rule_conditions": []map[string]interface{}{
						{
							"host_config": []map[string]interface{}{
								{
									"values": []string{"www.test.com"},
								},
							},
							"type": "Host",
						},
					},
					"rule_actions": []map[string]interface{}{
						{
							"remove_header_config": []map[string]interface{}{
								{
									"key": "tf-remove-header",
								},
							},
							"order": "3",
							"type":  "RemoveHeader",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "666",
						"rule_actions.#":    "2",
						"rule_conditions.#": "1",
					}),
					checkAlbRuleRemoveHeaderKey(resourceId, "tf-remove-header"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"remove_header_config": []map[string]interface{}{
								{
									"key": "tf-remove-header-update",
								},
							},
							"order": "3",
							"type":  "RemoveHeader",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "2",
					}),
					checkAlbRuleRemoveHeaderKey(resourceId, "tf-remove-header-update"),
				),
			},
		},
	})
}

// checkAlbRuleRemoveHeaderKey asserts the rule carries exactly one
// remove_header_config block holding the expected key. rule_actions and
// remove_header_config are both schema.TypeSet, so their state indexes are
// hashes and cannot be addressed with resource.TestCheckResourceAttr.
func checkAlbRuleRemoveHeaderKey(resourceID, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceID]
		if !ok {
			return fmt.Errorf("not found: %s", resourceID)
		}

		got := make([]string, 0)
		for k, v := range rs.Primary.Attributes {
			if strings.Contains(k, ".remove_header_config.") && strings.HasSuffix(k, ".key") {
				got = append(got, v)
			}
		}

		if len(got) != 1 || got[0] != expected {
			return fmt.Errorf("%s: remove_header_config keys expected [%s], got %v", resourceID, expected, got)
		}

		return nil
	}
}

func resolveAlbServerGroupID(s *terraform.State, address string) (string, error) {
	rs, ok := s.RootModule().Resources[address]
	if !ok {
		return "", fmt.Errorf("server group not found in state: %s", address)
	}
	if rs.Primary.ID == "" {
		return "", fmt.Errorf("server group %s has an empty ID", address)
	}
	return rs.Primary.ID, nil
}

type albRuleActionExpectation struct {
	actionType      string
	order           string
	groupBlock      string
	serverGroupAddr string
}

func checkAlbRuleActionIdentity(resourceID string, expectations ...albRuleActionExpectation) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceID]
		if !ok {
			return fmt.Errorf("not found: %s", resourceID)
		}
		log.Printf("[INFO] checkAlbRuleActionIdentity: resource=%s id=%s", resourceID, rs.Primary.ID)
		type actionInstance struct {
			actionType string
			order      string
			groupBlock string
			groupIDs   []string
		}
		instances := make(map[string]*actionInstance)
		for key, value := range rs.Primary.Attributes {
			if !strings.HasPrefix(key, "rule_actions.") {
				continue
			}
			hash, tail, ok := strings.Cut(strings.TrimPrefix(key, "rule_actions."), ".")
			if !ok {
				continue
			}
			instance, ok := instances[hash]
			if !ok {
				instance = &actionInstance{}
				instances[hash] = instance
			}
			switch {
			case tail == "type":
				instance.actionType = value
			case tail == "order":
				instance.order = value
			case strings.HasPrefix(tail, "forward_group_config.") && strings.HasSuffix(tail, ".server_group_id"):
				instance.groupBlock = "forward_group_config"
				instance.groupIDs = append(instance.groupIDs, value)
			case strings.HasPrefix(tail, "traffic_mirror_config.") && strings.HasSuffix(tail, ".server_group_id"):
				instance.groupBlock = "traffic_mirror_config"
				instance.groupIDs = append(instance.groupIDs, value)
			}
		}
		if len(instances) != len(expectations) {
			return fmt.Errorf("%s: expected %d rule_actions, got %d", resourceID, len(expectations), len(instances))
		}
		matched := make(map[string]bool, len(instances))
		for _, expectation := range expectations {
			expectedGroup := ""
			if expectation.serverGroupAddr != "" {
				id, err := resolveAlbServerGroupID(s, expectation.serverGroupAddr)
				if err != nil {
					return err
				}
				expectedGroup = id
			}
			log.Printf("[INFO] checkAlbRuleActionIdentity: expect type=%s order=%s block=%s group=%s", expectation.actionType, expectation.order, expectation.groupBlock, expectedGroup)
			found := ""
			for hash, instance := range instances {
				if matched[hash] || instance.actionType != expectation.actionType || instance.order != expectation.order || instance.groupBlock != expectation.groupBlock {
					continue
				}
				if expectation.groupBlock == "" {
					found = hash
					break
				}
				if len(instance.groupIDs) != 1 {
					continue
				}
				if expectedGroup != "" && instance.groupIDs[0] != expectedGroup {
					continue
				}
				found = hash
				break
			}
			if found != "" {
				instance := instances[found]
				log.Printf("[INFO] checkAlbRuleActionIdentity: matched type=%s order=%s block=%s groups=%v", instance.actionType, instance.order, instance.groupBlock, instance.groupIDs)
			}
			if found == "" {
				actual := make([]string, 0, len(instances))
				for hash, instance := range instances {
					actual = append(actual, fmt.Sprintf("%s{type:%q order:%q block:%q groups:%v}", hash, instance.actionType, instance.order, instance.groupBlock, instance.groupIDs))
				}
				sort.Strings(actual)
				return fmt.Errorf("%s: no rule action matched type=%q order=%q block=%q group=%q; actual=%v", resourceID, expectation.actionType, expectation.order, expectation.groupBlock, expectedGroup, actual)
			}
			matched[found] = true
		}
		return nil
	}
}

func TestAccAliCloudALBRule_trafficMirror(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRuleBasicDependenceTrafficMirror)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"priority":    "666",
					"rule_conditions": []map[string]interface{}{
						{
							"source_ip_config": []map[string]interface{}{
								{
									"values": []string{"192.168.0.0/24"},
								},
							},
							"type": "SourceIp",
						},
					},
					"rule_actions": []map[string]interface{}{
						{
							"traffic_mirror_config": []map[string]interface{}{
								{
									"target_type": "ForwardGroupMirror",
									"mirror_group_config": []map[string]interface{}{
										{
											"server_group_tuples": []map[string]interface{}{
												{
													"server_group_id": "${alicloud_alb_server_group.default.2.id}",
												},
											},
										},
									},
								},
							},
							"order": "1",
							"type":  "TrafficMirror",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.0.id}",
											"weight":          "1",
										},
										{
											"server_group_id": "${alicloud_alb_server_group.default.1.id}",
											"weight":          "2",
										},
									},
								},
							},
							"order": "2",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "666",
						"rule_actions.#":    "2",
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"traffic_mirror_config": []map[string]interface{}{
								{
									"target_type": "ForwardGroupMirror",
									"mirror_group_config": []map[string]interface{}{
										{
											"server_group_tuples": []map[string]interface{}{
												{
													"server_group_id": "${alicloud_alb_server_group.default.0.id}",
												},
											},
										},
									},
								},
							},
							"order": "1",
							"type":  "TrafficMirror",
						},
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.1.id}",
											"weight":          "2",
										},
										{
											"server_group_id": "${alicloud_alb_server_group.default.2.id}",
											"weight":          "3",
										},
									},
								},
							},
							"order": "2",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "2",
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

func TestAccAliCloudALBRule_basicStickySession(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRuleBasicDependenceStickySession)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"priority":    "666",
					"rule_conditions": []map[string]interface{}{
						{
							"query_string_config": []map[string]interface{}{
								{
									"values": []map[string]interface{}{
										{
											"key":   "test",
											"value": "test",
										},
									},
								},
							},
							"type": "QueryString",
						},
					},
					"rule_actions": []map[string]interface{}{
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.0.id}",
											"weight":          "100",
										},
										{
											"server_group_id": "${alicloud_alb_server_group.default[1].id}",
											"weight":          "100",
										},
									},
									"server_group_sticky_session": []map[string]interface{}{
										{
											"enabled": "true",
											"timeout": "1000",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "666",
						"rule_actions.#":    "1",
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.0.id}",
											"weight":          "100",
										},
										{
											"server_group_id": "${alicloud_alb_server_group.default[1].id}",
											"weight":          "100",
										},
									},
									"server_group_sticky_session": []map[string]interface{}{
										{
											"enabled": "true",
											"timeout": "10",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.0.id}",
											"weight":          "100",
										},
										{
											"server_group_id": "${alicloud_alb_server_group.default[1].id}",
											"weight":          "100",
										},
									},
									"server_group_sticky_session": []map[string]interface{}{
										{
											"enabled": "false",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "1",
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

func TestAccAliCloudALBRule_redirectConfigDefaults(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRuleBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// A redirect_config without host/path/query (the reported customer
			// scenario: only protocol and port set besides http_code) must be
			// created and read back with the API placeholder defaults
			// (${host}, ${path}, ${query}) without a permanent diff.
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"priority":    "666",
					"rule_conditions": []map[string]interface{}{
						{
							"host_config": []map[string]interface{}{
								{
									"values": []string{"www.test.com"},
								},
							},
							"type": "Host",
						},
					},
					"rule_actions": []map[string]interface{}{
						{
							"redirect_config": []map[string]interface{}{
								{
									"http_code": "301",
									"port":      "443",
									"protocol":  "HTTPS",
								},
							},
							"order": "9",
							"type":  "Redirect",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "666",
						"rule_actions.#":    "1",
						"rule_conditions.#": "1",
					}),
				),
			},
			// The identical configuration must keep producing an empty plan
			// even though the read-back state holds the placeholder values.
			{
				Config:             testAccConfig(nil),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config:             testAccConfig(nil),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			// Explicit placeholder values are documented defaults too and
			// must validate, apply and converge the same way. The port change
			// forces a real update that carries the placeholders on the wire
			// (the API forbids host/path/query/port/protocol all being
			// defaults at once, so protocol and port stay concrete). The
			// $${...} escaping keeps the placeholders literal HCL strings
			// instead of interpolations.
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"redirect_config": []map[string]interface{}{
								{
									"host":      "$${host}",
									"http_code": "301",
									"path":      "$${path}",
									"port":      "8443",
									"protocol":  "HTTPS",
									"query":     "$${query}",
								},
							},
							"order": "9",
							"type":  "Redirect",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "1",
					}),
				),
			},
			{
				Config:             testAccConfig(nil),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config:             testAccConfig(nil),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			// Explicit concrete values keep the documented behaviour of a
			// real redirect and must not be affected by the normalization.
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_actions": []map[string]interface{}{
						{
							"redirect_config": []map[string]interface{}{
								{
									"host":      "ww.ali.com",
									"http_code": "301",
									"path":      "/test",
									"port":      "10",
									"protocol":  "HTTP",
									"query":     "query",
								},
							},
							"order": "9",
							"type":  "Redirect",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_actions.#": "1",
					}),
				),
			},
			{
				Config:             testAccConfig(nil),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config:             testAccConfig(nil),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudALBRule_priorityAutoAssigned covers the Optional+Computed
// semantics of priority: creating a rule without priority allocates the next
// available priority of the listener (max + 1, across both directions),
// re-applying the same config does not drift it, updating without priority
// omits the field, an explicit priority is still honored, and a ForceNew
// recreate on another listener with priority omitted re-allocates in the new
// listener's scope. Both cross-direction orders are covered: a Response rule
// allocated after an existing Request rule, and a Request rule allocated after
// an existing Response rule — ListRules defaults to the Request direction, so
// the second order is the one a direction-blind scan would get wrong.
func TestAccAliCloudALBRule_priorityAutoAssigned(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudALBRulePriorityDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// priority is omitted: the provider allocates max(priority)+1
				// of the fresh listener, which holds no rule yet.
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.default.id}",
					"rule_name":   name,
					"rule_conditions": []map[string]interface{}{
						{
							"cookie_config": []map[string]interface{}{
								{
									"values": []map[string]interface{}{
										{
											"key":   "created",
											"value": "tf",
										},
									},
								},
							},
							"type": "Cookie",
						},
					},
					"rule_actions": []map[string]interface{}{
						{
							"forward_group_config": []map[string]interface{}{
								{
									"server_group_tuples": []map[string]interface{}{
										{
											"server_group_id": "${alicloud_alb_server_group.default.id}",
										},
									},
								},
							},
							"order": "9",
							"type":  "ForwardGroup",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_id":       acctest.CHECKSET,
						"rule_name":         name,
						"priority":          "1",
						"rule_actions.#":    "1",
						"rule_conditions.#": "1",
					}),
				),
			},
			{
				// Re-applying the identical config must keep the plan empty:
				// the auto-assigned priority does not drift on every apply.
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"priority": "1",
					}),
				),
			},
			{
				// Updating another attribute with priority still unset must
				// not send Priority and must keep the allocated value.
				Config: testAccConfig(map[string]interface{}{
					"rule_name": name + "Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": name + "Update",
						"priority":  "1",
					}),
				),
			},
			{
				// An explicit priority is still sent and applied.
				Config: testAccConfig(map[string]interface{}{
					"priority": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"priority": "9",
					}),
				),
			},
			{
				// Removing priority from the config keeps the cloud value: the
				// update omits Priority, so the value stays exactly the last
				// explicit one instead of drifting.
				Config: testAccConfig(map[string]interface{}{
					"priority":  acctest.REMOVEKEY,
					"rule_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": name,
						"priority":  "9",
					}),
				),
			},
			{
				// Priorities are unique per listener regardless of direction,
				// so a Response-direction rule created on the same listener
				// with priority omitted must account for the Request rule's
				// priority 9: it is allocated 10, not 1. A direction-scoped
				// scan would have returned 1 here.
				Config: testAccConfig(map[string]interface{}{
					"rule_name": name,
				}) + fmt.Sprintf(`
resource "alicloud_alb_rule" "response" {
	listener_id = alicloud_alb_listener.default.id
	rule_name   = "%s"
	direction   = "Response"
	rule_conditions {
		type = "Header"
		header_config {
			key    = "Port"
			values = ["5006"]
		}
	}
	rule_actions {
		type  = "FixedResponse"
		order = 2
		fixed_response_config {
			content      = "tf-testAcc"
			content_type = "application/json"
			http_code    = "200"
		}
	}
}
`, name+"Resp"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"priority": "9",
					}),
					resource.TestCheckResourceAttr("alicloud_alb_rule.response", "direction", "Response"),
					resource.TestCheckResourceAttr("alicloud_alb_rule.response", "priority", "10"),
				),
			},
			{
				// Give the Response rule an explicit higher priority: the
				// listener then holds Request 9 (config-unset) and Response 20.
				Config: testAccConfig(map[string]interface{}{
					"rule_name": name,
				}) + fmt.Sprintf(`
resource "alicloud_alb_rule" "response" {
	listener_id = alicloud_alb_listener.default.id
	rule_name   = "%s"
	direction   = "Response"
	priority    = 20
	rule_conditions {
		type = "Header"
		header_config {
			key    = "Port"
			values = ["5006"]
		}
	}
	rule_actions {
		type  = "FixedResponse"
		order = 2
		fixed_response_config {
			content      = "tf-testAcc"
			content_type = "application/json"
			http_code    = "200"
		}
	}
}
`, name+"Resp"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"priority": "9",
					}),
					resource.TestCheckResourceAttr("alicloud_alb_rule.response", "direction", "Response"),
					resource.TestCheckResourceAttr("alicloud_alb_rule.response", "priority", "20"),
				),
			},
			{
				// Reverse cross-direction case: the listener already holds a
				// Response rule with priority 20, so a Request rule created
				// with priority omitted must be allocated 21, not 10.
				// ListRules defaults to the Request direction, so a scan that
				// ignored the Response direction would return 9 here and the
				// create would keep conflicting on Conflict.Priority.
				Config: testAccConfig(map[string]interface{}{
					"rule_name": name,
				}) + fmt.Sprintf(`
resource "alicloud_alb_rule" "response" {
	listener_id = alicloud_alb_listener.default.id
	rule_name   = "%s"
	direction   = "Response"
	priority    = 20
	rule_conditions {
		type = "Header"
		header_config {
			key    = "Port"
			values = ["5006"]
		}
	}
	rule_actions {
		type  = "FixedResponse"
		order = 2
		fixed_response_config {
			content      = "tf-testAcc"
			content_type = "application/json"
			http_code    = "200"
		}
	}
}

resource "alicloud_alb_rule" "request_second" {
	listener_id = alicloud_alb_listener.default.id
	rule_name   = "%s"
	rule_conditions {
		type = "Header"
		header_config {
			key    = "Port"
			values = ["5007"]
		}
	}
	rule_actions {
		type  = "FixedResponse"
		order = 2
		fixed_response_config {
			content      = "tf-testAcc"
			content_type = "application/json"
			http_code    = "200"
		}
	}
}
`, name+"Resp", name+"Second"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"priority": "9",
					}),
					resource.TestCheckResourceAttr("alicloud_alb_rule.response", "priority", "20"),
					resource.TestCheckResourceAttr("alicloud_alb_rule.request_second", "direction", "Request"),
					resource.TestCheckResourceAttr("alicloud_alb_rule.request_second", "priority", "21"),
				),
			},
			{
				// Changing listener_id is a ForceNew recreate: the old rule is
				// destroyed and, with priority omitted, the recreate must
				// re-allocate in the new listener's scope instead of carrying
				// the old value over. The second listener holds no rule yet,
				// so the fresh allocation must be 1.
				Config: testAccConfig(map[string]interface{}{
					"listener_id": "${alicloud_alb_listener.second.id}",
					"priority":    acctest.REMOVEKEY,
					"rule_name":   name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": name,
						"priority":  "1",
					}),
					resource.TestCheckResourceAttrPair("alicloud_alb_rule.default", "listener_id", "alicloud_alb_listener.second", "id"),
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

// TestAccAliCloudALBRule_priorityAutoAssignedConcurrent covers the concurrent
// auto-allocation: a single apply creates ten rules on the same fresh
// listener (Terraform applies sibling count instances in parallel), every
// rule omits priority and uses a distinct match condition. All ten must be
// created, their priorities must be pairwise distinct and, on an empty
// listener, exactly the set 1..10 — with no binding between a rule's
// creation order and its priority, because the winner of each Conflict.Priority
// race is nondeterministic. The second plan must stay empty: no rule may
// drift its allocated priority.
func TestAccAliCloudALBRule_priorityAutoAssignedConcurrent(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlbRule", []string{"direction"}...)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%salbrule%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccALBRulePriorityConcurrentConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckALBRulePriorityConcurrentAllocation(),
				),
			},
			{
				Config:             testAccALBRulePriorityConcurrentConfig(name),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

// testAccALBRulePriorityConcurrentConfig creates one listener — empty, no
// pre-existing rule — and ten rules on it in a single apply. All omit
// priority; each matches a distinct path so the rules are not otherwise
// identical.
func testAccALBRulePriorityConcurrentConfig(name string) string {
	return AliCloudALBRuleBasicDependence0(name) + fmt.Sprintf(`
resource "alicloud_alb_rule" "concurrent" {
	count       = 10
	listener_id = alicloud_alb_listener.default.id
	rule_name   = "%s-${count.index}"

	rule_conditions {
		type = "Path"
		path_config {
			values = ["/concurrent-${count.index}"]
		}
	}

	rule_actions {
		type  = "ForwardGroup"
		order = 9
		forward_group_config {
			server_group_tuples {
				server_group_id = alicloud_alb_server_group.default.id
			}
		}
	}
}
`, name)
}

// testAccCheckALBRulePriorityConcurrentAllocation asserts that the ten
// concurrent rules exist, hold pairwise distinct priorities and that the set
// is exactly 1..10: an empty listener has no smaller free priority, and a
// correct max+1 allocation under conflict never reuses a value. The check
// deliberately does not bind a priority to a creation index.
func testAccCheckALBRulePriorityConcurrentAllocation() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		priorities := make(map[int]struct{}, 10)
		for i := 0; i < 10; i++ {
			rs, ok := s.RootModule().Resources[fmt.Sprintf("alicloud_alb_rule.concurrent.%d", i)]
			if !ok {
				return errs.Error("rule alicloud_alb_rule.concurrent.%d is missing from the state", i)
			}
			if rs.Primary.ID == "" {
				return errs.Error("rule alicloud_alb_rule.concurrent.%d has no ID", i)
			}
			priority, err := strconv.Atoi(rs.Primary.Attributes["priority"])
			if err != nil {
				return errs.WrapErrorf(err, "rule alicloud_alb_rule.concurrent.%d has a non-numeric priority %q", i, rs.Primary.Attributes["priority"])
			}
			if _, duplicate := priorities[priority]; duplicate {
				return errs.Error("rules share priority %d: the concurrent allocation is not unique", priority)
			}
			priorities[priority] = struct{}{}
		}
		for want := 1; want <= 10; want++ {
			if _, ok := priorities[want]; !ok {
				return errs.Error("priority %d is missing from the allocated set: an empty listener must allocate exactly 1..10", want)
			}
		}
		return nil
	}
}

var AliCloudALBRuleMap0 = map[string]string{
	"direction": acctest.CHECKSET,
	"status":    acctest.CHECKSET,
}

func AliCloudALBRuleBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_alb_zones" "default" {
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "vswitch_1" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_alb_zones.default.zones.0.id
  		vswitch_name = var.name
	}

	resource "alicloud_vswitch" "vswitch_2" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
  		zone_id      = data.alicloud_alb_zones.default.zones.1.id
  		vswitch_name = var.name
	}

	resource "alicloud_alb_load_balancer" "default" {
  		vpc_id                 = alicloud_vpc.default.id
  		address_type           = "Internet"
  		address_allocated_mode = "Fixed"
  		load_balancer_name     = var.name
  		load_balancer_edition  = "Standard"
  		load_balancer_billing_config {
    		pay_type = "PayAsYouGo"
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_1.id
    		zone_id    = data.alicloud_alb_zones.default.zones.0.id
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_2.id
    		zone_id    = data.alicloud_alb_zones.default.zones.1.id
  		}
	}

	resource "alicloud_alb_server_group" "default" {
  		protocol          = "HTTP"
  		vpc_id            = alicloud_vpc.default.id
  		server_group_name = var.name
  		health_check_config {
    		health_check_enabled = "false"
  		}
  		sticky_session_config {
    		sticky_session_enabled = "false"
  		}
	}

	# TrafficMirror actions must mirror to a server group different from the
	# rule's ForwardGroup target, so basic0's update step needs a second group.
	resource "alicloud_alb_server_group" "mirror" {
  		protocol          = "HTTP"
  		vpc_id            = alicloud_vpc.default.id
  		server_group_name = format("%%s-mirror", var.name)
  		health_check_config {
    		health_check_enabled = "false"
  		}
  		sticky_session_config {
    		sticky_session_enabled = "false"
  		}
	}

	resource "alicloud_alb_listener" "default" {
  		load_balancer_id     = alicloud_alb_load_balancer.default.id
  		listener_protocol    = "HTTP"
  		listener_port        = 8080
  		listener_description = var.name
  		default_actions {
			type = "ForwardGroup"
			forward_group_config {
				server_group_tuples {
        			server_group_id = alicloud_alb_server_group.default.id
      			}
			}
  		}
	}
`, name)
}

// AliCloudALBRulePriorityDependence0 reuses the basic dependence and adds a
// second listener, so the priority auto-allocation test can force a recreate
// by switching listener_id without touching the shared template.
func AliCloudALBRulePriorityDependence0(name string) string {
	return AliCloudALBRuleBasicDependence0(name) + fmt.Sprintf(`
	resource "alicloud_alb_listener" "second" {
  		load_balancer_id     = alicloud_alb_load_balancer.default.id
  		listener_protocol    = "HTTP"
  		listener_port        = 8081
  		listener_description = "${var.name}2"
  		default_actions {
			type = "ForwardGroup"
			forward_group_config {
				server_group_tuples {
        			server_group_id = alicloud_alb_server_group.default.id
      			}
			}
  		}
	}
`)
}

func AliCloudALBRuleBasicDependenceTrafficMirror(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_alb_zones" "default" {
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "vswitch_1" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_alb_zones.default.zones.0.id
  		vswitch_name = var.name
	}

	resource "alicloud_vswitch" "vswitch_2" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
  		zone_id      = data.alicloud_alb_zones.default.zones.1.id
  		vswitch_name = var.name
	}

	resource "alicloud_alb_load_balancer" "default" {
  		vpc_id                 = alicloud_vpc.default.id
  		address_type           = "Internet"
  		address_allocated_mode = "Fixed"
  		load_balancer_name     = var.name
  		load_balancer_edition  = "Standard"
  		load_balancer_billing_config {
    		pay_type = "PayAsYouGo"
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_1.id
    		zone_id    = data.alicloud_alb_zones.default.zones.0.id
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_2.id
    		zone_id    = data.alicloud_alb_zones.default.zones.1.id
  		}
	}

	resource "alicloud_alb_server_group" "default" {
  		count             = 3
  		protocol          = "HTTP"
  		vpc_id            = alicloud_vpc.default.id
  		server_group_name = var.name
  		health_check_config {
    		health_check_enabled = "false"
  		}
  		sticky_session_config {
    		sticky_session_enabled = "false"
  		}
	}

	resource "alicloud_alb_listener" "default" {
  		load_balancer_id     = alicloud_alb_load_balancer.default.id
  		listener_protocol    = "HTTP"
  		listener_port        = 8080
  		listener_description = var.name
  		default_actions {
    		type = "ForwardGroup"
    		forward_group_config {
      			server_group_tuples {
        			server_group_id = alicloud_alb_server_group.default.0.id
      			}
    		}
  		}
	}
`, name)
}

func AliCloudALBRuleBasicDependenceStickySession(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_alb_zones" "default" {
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "vswitch_1" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 2)
  		zone_id      = data.alicloud_alb_zones.default.zones.0.id
  		vswitch_name = var.name
	}

	resource "alicloud_vswitch" "vswitch_2" {
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
  		zone_id      = data.alicloud_alb_zones.default.zones.1.id
  		vswitch_name = var.name
	}

	resource "alicloud_alb_load_balancer" "default" {
  		vpc_id                 = alicloud_vpc.default.id
  		address_type           = "Internet"
  		address_allocated_mode = "Fixed"
  		load_balancer_name     = var.name
  		load_balancer_edition  = "Standard"
  		load_balancer_billing_config {
    		pay_type = "PayAsYouGo"
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_1.id
    		zone_id    = data.alicloud_alb_zones.default.zones.0.id
  		}
  		zone_mappings {
    		vswitch_id = alicloud_vswitch.vswitch_2.id
    		zone_id    = data.alicloud_alb_zones.default.zones.1.id
  		}
	}

	resource "alicloud_alb_server_group" "default" {
  		count             = 2
  		protocol          = "HTTP"
  		vpc_id            = alicloud_vpc.default.id
  		server_group_name = var.name
  		health_check_config {
    		health_check_enabled = "false"
  		}
  		sticky_session_config {
    	sticky_session_enabled = "false"
  		}
	}

	resource "alicloud_alb_listener" "default" {
  		load_balancer_id     = alicloud_alb_load_balancer.default.id
  		listener_protocol    = "HTTP"
  		listener_port        = 8080
  		listener_description = var.name
  		default_actions {
    		type = "ForwardGroup"
    		forward_group_config {
      			server_group_tuples {
        			server_group_id = alicloud_alb_server_group.default.0.id
      			}
    		}
  		}
	}
`, name)
}

// TestUnitAliCloudAlbRuleDeleteRetryPolicy checks Delete (DeleteRule) retries
// the transient -22031 VipConfigStatusNotSupport code within the delete
// timeout and fails fast on terminal errors. The API is served by a local
// HTTP endpoint, so this runs in CI without cloud credentials or gomonkey.
func TestUnitAliCloudAlbRuleDeleteRetryPolicy(t *testing.T) {
	resourceSchema := alb.ResourceRule()
	errorBody := func(code string) string {
		return `{"Code":"` + code + `","Message":"` + code + `","RequestId":"unit-test"}`
	}
	t.Run("TransientErrorRetry", func(t *testing.T) {
		var mu sync.Mutex
		deleteCalls := 0
		endpoint := startAlbUnitTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing request form: %v", err)
				return
			}
			if action := r.Form.Get("Action"); action != "DeleteRule" {
				writeAlbUnitJSON(w, http.StatusBadRequest, errorBody("UnexpectedAction"))
				return
			}
			mu.Lock()
			deleteCalls++
			call := deleteCalls
			mu.Unlock()
			if call == 1 {
				writeAlbUnitJSON(w, http.StatusBadRequest, errorBody("-22031"))
				return
			}
			writeAlbUnitJSON(w, http.StatusOK, `{}`)
		})
		d, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
		d.SetId("MockRuleId")
		err := resourceSchema.Delete(d, newAlbUnitTestClient(t, endpoint))
		assert.Nil(t, err)
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, 2, deleteCalls)
	})
	t.Run("TerminalErrorFailFast", func(t *testing.T) {
		var mu sync.Mutex
		deleteCalls := 0
		endpoint := startAlbUnitTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parsing request form: %v", err)
				return
			}
			if action := r.Form.Get("Action"); action != "DeleteRule" {
				writeAlbUnitJSON(w, http.StatusBadRequest, errorBody("UnexpectedAction"))
				return
			}
			mu.Lock()
			deleteCalls++
			mu.Unlock()
			writeAlbUnitJSON(w, http.StatusBadRequest, errorBody("InvalidParameter"))
		})
		d, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
		d.SetId("MockRuleId")
		err := resourceSchema.Delete(d, newAlbUnitTestClient(t, endpoint))
		assert.NotNil(t, err)
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, 1, deleteCalls)
	})
}

// TestUnitAliCloudAlbRuleCreateDeadlineJoin pins the create-deadline join
// contract: when the create retry loop
// returns on the create deadline, the last dispatched CreateRule is joined
// within the join grace — a success still in flight is adopted so the created
// rule reaches the state instead of becoming an invisible orphan, an earlier
// attempt's stale outcome is not adopted over the deadline, no further
// CreateRule is dispatched after the loop returned, and the whole write phase
// (retry loop plus join) stays within the configured create timeout because
// the grace is paid out of that budget, never added on top of it.
// RpcPost and the waiter's WaitForStateContext are patched, so this runs in
// CI without cloud credentials; the create budget comes from the resource's
// own Timeouts definition through the real d.Timeout code path.
func TestUnitAliCloudAlbRuleCreateDeadlineJoin(t *testing.T) {
	p := map[string]*schema.Resource{
		"alicloud_alb_rule": alb.ResourceRule(),
	}

	r := p["alicloud_alb_rule"]

	// The real waiter sleeps the 5s delay before the first refresh and adds a
	// 30s refresh grace period on timeout, so the wait phase is shrunk to one
	// recorded call. The patch target is the large WaitForStateContext method:
	// the small BuildStateConf constructor and GetRetryTimeout get inlined
	// into their callers under CI's default inlining, which silently defeats
	// gomonkey patches on them (the 20-minute default timeout then leaked
	// into these tests), while a method this size is always a real call.
	// The create's wait conf is the only one built without pending states
	// (helper.BuildStateConf copies the caller's empty pending list), so only
	// it is shortcut: SDK retry.Retry waiters — the DescribeAlbRule read
	// inside the success path — carry pending states and keep their real
	// refresh behaviour, translated the way the real waiter would answer a
	// first refresh: an error exits immediately, a target state returns the
	// result, and polling continues on a pending state until the conf's own
	// timeout.
	var stateConfTimeout, stateConfDelay int64
	waitPatch := gomonkey.ApplyMethod(reflect.TypeOf(&retry.StateChangeConf{}), "WaitForStateContext", func(conf *retry.StateChangeConf, _ context.Context) (interface{}, error) {
		if len(conf.Pending) == 0 {
			atomic.StoreInt64(&stateConfTimeout, int64(conf.Timeout))
			atomic.StoreInt64(&stateConfDelay, int64(conf.Delay))
			return nil, nil
		}
		wait := conf.MinTimeout
		if wait <= 0 {
			wait = 100 * time.Millisecond
		}
		deadline := time.Now().Add(conf.Timeout)
		for {
			result, state, err := conf.Refresh()
			if err != nil {
				return nil, err
			}
			for _, target := range conf.Target {
				if state == target {
					return result, nil
				}
			}
			if !time.Now().Add(wait).Before(deadline) {
				return nil, &retry.TimeoutError{LastState: state, Timeout: conf.Timeout, ExpectedState: conf.Target}
			}
			time.Sleep(wait)
		}
	})
	defer waitPatch.Reset()

	t.Run("LateInFlightSuccessIsAdopted", func(t *testing.T) {
		rawClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
		// 4s budget with the join grace capped at half of it: the retry loop
		// runs on the remaining 2s and returns on its deadline while the only
		// CreateRule is still in flight; the call succeeds at 3s, inside the
		// 2s join grace that ends exactly on the 4s create deadline. The
		// budget rides the resource's Timeouts definition through the real
		// d.Timeout code path — the same knob a user shrinks with a timeouts
		// block — because a GetRetryTimeout patch does not survive CI's
		// default inlining.
		r.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(4 * time.Second)}

		var createCalls int32
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "CreateRule":
				// The only CreateRule is still in flight when the retry
				// loop's 2s budget expires and succeeds at 3s: the join
				// must adopt this late success and keep the rule in state.
				atomic.AddInt32(&createCalls, 1)
				time.Sleep(3 * time.Second)
				return map[string]interface{}{"RuleId": "rule-late"}, nil
			case "ListRules":
				if _, scanning := body["ListenerIds"]; scanning {
					// Priority scan: the listener has no rule yet.
					return map[string]interface{}{"Rules": []interface{}{}, "TotalCount": 0}, nil
				}
				// DescribeAlbRule read: the created rule is Available.
				return map[string]interface{}{
					"Rules": []interface{}{map[string]interface{}{
						"RuleId":     "rule-late",
						"RuleName":   "rule-late",
						"RuleStatus": "Available",
						"ListenerId": "listener-unit",
						"Direction":  "Request",
						"Priority":   1,
					}},
					"TotalCount": 1,
				}, nil
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		defer patches.Reset()

		d := r.Data(nil)
		d.MarkNewResource()
		if err := d.Set("listener_id", "listener-unit"); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		err := r.Create(d, rawClient)
		elapsed := time.Since(start)
		assert.Nil(t, err)
		assert.Equal(t, "rule-late", d.Id())
		assert.Equal(t, int32(1), atomic.LoadInt32(&createCalls))
		// F-19: the write phase — retry loop plus the deadline join — ends
		// within the 4s create budget, not budget plus the 30s grace.
		assert.Less(t, elapsed, 5*time.Second, "write phase must stay within the create budget, took %s", elapsed)
		// F-19: the wait phase receives the budget the write phase left, not a
		// fresh full TimeoutCreate.
		waitTimeout := time.Duration(atomic.LoadInt64(&stateConfTimeout))
		assert.LessOrEqual(t, waitTimeout, 4*time.Second, "wait phase must get the remaining create budget, got %s", waitTimeout)
		// F-01: the write phase ends with less than the waiter's 5s first
		// round left, so the delay converges to the remaining budget and stays
		// strictly below the wait timeout — the SDK waiter would otherwise
		// cancel the first refresh before any state query and fail the create
		// on a rule that is already available.
		waitDelay := time.Duration(atomic.LoadInt64(&stateConfDelay))
		assert.LessOrEqual(t, waitDelay, 5*time.Second, "wait delay must never exceed the 5s first round, got %s", waitDelay)
		assert.Less(t, waitDelay, waitTimeout, "first refresh must start within the wait budget, delay %s vs timeout %s", waitDelay, waitTimeout)
	})

	t.Run("WritePhaseStaysWithinCreateTimeout", func(t *testing.T) {
		rawClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
		// 1s budget: the join grace caps at 0.5s, so a CreateRule that never
		// returns must end in the deadline error after roughly the 1s budget —
		// not after budget + ruleCreateJoinGrace.
		// Same inline-immune timeout knob as the sibling subtest above.
		r.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(1 * time.Second)}

		createGate := make(chan struct{})
		var createCalls int32
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "CreateRule":
				// The only CreateRule never returns before the deadline.
				atomic.AddInt32(&createCalls, 1)
				<-createGate
				return map[string]interface{}{"RuleId": "rule-never-joined"}, nil
			case "ListRules":
				if _, scanning := body["ListenerIds"]; scanning {
					// Priority scan: the listener has no rule yet.
					return map[string]interface{}{"Rules": []interface{}{}, "TotalCount": 0}, nil
				}
				return nil, fmt.Errorf("unexpected DescribeAlbRule read during a failed create")
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		defer patches.Reset()

		d := r.Data(nil)
		d.MarkNewResource()
		if err := d.Set("listener_id", "listener-unit"); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		err := r.Create(d, rawClient)
		elapsed := time.Since(start)
		assert.NotNil(t, err)
		assert.True(t, strings.Contains(err.Error(), "context deadline exceeded"), "error should keep the deadline root cause, got: %v", err)
		assert.Equal(t, "", d.Id())
		assert.Equal(t, int32(1), atomic.LoadInt32(&createCalls))
		// The 1s budget plus scheduling slack — far from the old 31s.
		assert.Less(t, elapsed, 3*time.Second, "write phase must stay within the create timeout, took %s", elapsed)
		// Release the gate so the abandoned in-flight CreateRule can return
		// before the RpcPost patch is reset.
		close(createGate)
		time.Sleep(200 * time.Millisecond)
	})

	t.Run("DeadlineAfterPriorityConflictKeepsRootCauseAndNoOrphanDispatch", func(t *testing.T) {
		rawClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
		// 14s budget, half of it the join grace: the retry loop runs on 7s,
		// and the [3s,6s) jittered backoff after Conflict.Priority always fits
		// before the loop's deadline, so the second retry attempt
		// deterministically starts its rescan, which then blocks on the gate
		// until after the loop deadline. Same inline-immune timeout knob as
		// the sibling subtests above.
		r.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(14 * time.Second)}

		rescanGate := make(chan struct{})
		var createCalls, scanCalls int32
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "CreateRule":
				atomic.AddInt32(&createCalls, 1)
				return nil, &tea.SDKError{
					Code:       tea.String("Conflict.Priority"),
					Message:    tea.String("rule priority conflicts"),
					StatusCode: tea.Int(400),
				}
			case "ListRules":
				if _, scanning := body["ListenerIds"]; scanning {
					// The first two calls are the initial Request/Response
					// scan; the third one is the post-conflict rescan of the
					// second retry attempt, which blocks until released.
					if atomic.AddInt32(&scanCalls, 1) <= 2 {
						return map[string]interface{}{"Rules": []interface{}{}, "TotalCount": 0}, nil
					}
					<-rescanGate
					return map[string]interface{}{"Rules": []interface{}{}, "TotalCount": 0}, nil
				}
				return nil, fmt.Errorf("unexpected DescribeAlbRule read during a failed create")
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		defer patches.Reset()

		d := r.Data(nil)
		d.MarkNewResource()
		if err := d.Set("listener_id", "listener-unit"); err != nil {
			t.Fatal(err)
		}
		err := r.Create(d, rawClient)
		assert.NotNil(t, err)
		// The deadline stands: the join must not adopt the first attempt's
		// stale Conflict.Priority outcome once the second attempt started.
		assert.True(t, strings.Contains(err.Error(), "context deadline exceeded"), "error should keep the deadline root cause, got: %v", err)
		assert.Equal(t, "", d.Id())
		assert.Equal(t, int32(1), atomic.LoadInt32(&createCalls))
		// The second attempt did start its rescan before the deadline.
		assert.Equal(t, int32(3), atomic.LoadInt32(&scanCalls))
		// Release the rescan gate so the abandoned in-flight scan call can
		// return: neither the deadline-abandoned callback nor its leaked RPC
		// may trigger another CreateRule — an orphan write nobody observes.
		close(rescanGate)
		time.Sleep(200 * time.Millisecond)
		assert.Equal(t, int32(1), atomic.LoadInt32(&createCalls))
	})
}

// TestUnitAliCloudAlbRuleReadPriorityGuard pins the Read priority backfill
// contract: priority is Optional+Computed, so the
// read is the only writer of the state value on import and refresh — a
// ListRules entry that cannot provide a usable Priority must fail the read
// instead of silently leaving the zero value in state (which would pin an
// import to priority 0 and hide the drift of a config that omits priority).
// RpcPost is patched, so this runs in CI without cloud credentials.
func TestUnitAliCloudAlbRuleReadPriorityGuard(t *testing.T) {
	p := map[string]*schema.Resource{
		"alicloud_alb_rule": alb.ResourceRule(),
	}
	rawClient := &client.AliyunClient{RegionId: "cn-hangzhou"}

	rpcPatch := func(entry map[string]interface{}) *gomonkey.Patches {
		return gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "ListRules":
				// DescribeAlbRule read path: one matching entry.
				return map[string]interface{}{"Rules": []interface{}{entry}, "TotalCount": 1}, nil
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
	}
	readEntry := func(priority interface{}) map[string]interface{} {
		entry := map[string]interface{}{
			"RuleId":     "rule-guard",
			"RuleName":   "rule-guard",
			"RuleStatus": "Available",
			"ListenerId": "listener-unit",
			"Direction":  "Request",
		}
		if priority != nil {
			entry["Priority"] = priority
		}
		return entry
	}

	t.Run("ValidPriorityIsBackfilled", func(t *testing.T) {
		patches := rpcPatch(readEntry(7))
		defer patches.Reset()
		d := schema.TestResourceDataRaw(t, p["alicloud_alb_rule"].Schema, map[string]interface{}{
			"listener_id": "listener-unit",
		})
		d.SetId("rule-guard")
		err := p["alicloud_alb_rule"].Read(d, rawClient)
		assert.Nil(t, err)
		assert.Equal(t, 7, d.Get("priority"))
	})

	t.Run("MissingPriorityFailsRead", func(t *testing.T) {
		patches := rpcPatch(readEntry(nil))
		defer patches.Reset()
		d := schema.TestResourceDataRaw(t, p["alicloud_alb_rule"].Schema, map[string]interface{}{
			"listener_id": "listener-unit",
		})
		d.SetId("rule-guard")
		err := p["alicloud_alb_rule"].Read(d, rawClient)
		assert.NotNil(t, err)
		assert.True(t, strings.Contains(err.Error(), "Priority"), "error should name the missing attribute, got: %v", err)
		// The entry exists — the read failed on a malformed response, not on
		// a missing rule, so the id must not be cleared (that would plan a
		// destroy/recreate of a real rule).
		assert.Equal(t, "rule-guard", d.Id())
	})

	t.Run("ZeroPriorityFailsRead", func(t *testing.T) {
		patches := rpcPatch(readEntry("0"))
		defer patches.Reset()
		d := schema.TestResourceDataRaw(t, p["alicloud_alb_rule"].Schema, map[string]interface{}{
			"listener_id": "listener-unit",
		})
		d.SetId("rule-guard")
		err := p["alicloud_alb_rule"].Read(d, rawClient)
		assert.NotNil(t, err)
		assert.True(t, strings.Contains(err.Error(), "Priority"), "error should name the unusable attribute, got: %v", err)
		assert.Equal(t, "rule-guard", d.Id())
	})
}

// TestUnitAliCloudAlbRulePriorityScanRetryPolicy pins the priority-scan retry
// contract: the scan's ListRules retries the same
// domain transient states the create's retry policy retries on CreateRule, so
// a priority-omitting create does not fail on a scan that an
// explicit-priority create would have retried on the same listener state.
// RpcPost is patched, so this runs in CI without cloud credentials.
func TestUnitAliCloudAlbRulePriorityScanRetryPolicy(t *testing.T) {
	rawClient := &client.AliyunClient{RegionId: "cn-hangzhou"}
	svc := alb.NewAlbService(rawClient)

	t.Run("TransientListenerErrorIsRetried", func(t *testing.T) {
		var scanCalls int32
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "ListRules":
				n := atomic.AddInt32(&scanCalls, 1)
				// The first Request-direction call answers a busy listener
				// with the structured SystemBusy the create policy retries
				// on CreateRule; the scan must retry it too.
				if n == 1 {
					return nil, &tea.SDKError{
						Code:       tea.String("SystemBusy"),
						Message:    tea.String("SystemBusy"),
						StatusCode: tea.Int(400),
					}
				}
				if body["Direction"] == "Response" {
					return map[string]interface{}{"Rules": []interface{}{}, "TotalCount": 0}, nil
				}
				return map[string]interface{}{
					"Rules": []interface{}{map[string]interface{}{
						"RuleId":   "rule-a",
						"Priority": 5,
					}},
					"TotalCount": 1,
				}, nil
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		defer patches.Reset()
		priority, err := svc.AlbRuleNextAvailablePriority("listener-unit", 30*time.Second)
		assert.Nil(t, err)
		assert.Equal(t, 6, priority)
		assert.Equal(t, int32(3), atomic.LoadInt32(&scanCalls))
	})

	t.Run("Server5xxScanErrorIsRetried", func(t *testing.T) {
		var scanCalls int32
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "ListRules":
				n := atomic.AddInt32(&scanCalls, 1)
				// The first Request-direction call answers a message-class
				// 5xx product error the create policy retries on CreateRule
				// via MessageClassServer5xx; the scan must retry it too.
				if n == 1 {
					return nil, &tea.SDKError{
						Code:       tea.String("InternalError"),
						Message:    tea.String("code: 503, please retry later"),
						StatusCode: tea.Int(400),
					}
				}
				return map[string]interface{}{"Rules": []interface{}{}, "TotalCount": 0}, nil
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		defer patches.Reset()
		priority, err := svc.AlbRuleNextAvailablePriority("listener-unit", 30*time.Second)
		assert.Nil(t, err)
		assert.Equal(t, 1, priority)
		assert.Equal(t, int32(3), atomic.LoadInt32(&scanCalls))
	})
}
