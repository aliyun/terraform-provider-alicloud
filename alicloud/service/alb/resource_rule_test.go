package alb_test

// collection-order: bypass rule_actions.cors_config.allow_headers -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass rule_actions.cors_config.allow_methods -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass rule_actions.cors_config.allow_origin -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR
// collection-order: bypass rule_actions.cors_config.expose_headers -- pre-existing TypeList attribute; pure directory migration relocates the file into alicloud/service/alb without changing schema, CRUD or list-order handling — stock attribute not added or changed by this PR

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/alb"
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
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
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
				),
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
				),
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
				),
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
				),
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
				),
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
				),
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
				),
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
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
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

func TestAccAliCloudALBRule_trafficMirror(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alb_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudALBRuleMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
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
		return alb.NewAlbService(acctest.Provider.Meta().(*connectivity.AliyunClient))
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

// TestUnitAliCloudAlbRuleDeleteRetryPolicy covers the reported deletion-retry
// regression hermetically: Delete (DeleteRule) must retry the transient
// VIP-config status code -22031 (VipConfigStatusNotSupport), which
// DeleteListener already retries, within the delete timeout, and keep failing
// fast on terminal errors. Every RPC is served from a gomonkey patch, so the
// assertions always run in CI without cloud credentials. GetRetryTimeout is
// patched too, following resource_resource_group_test.go: the region-only
// client leaves the unexported config nil, and the patched delete path calls
// GetRetryTimeout before the first RPC.
func TestUnitAliCloudAlbRuleDeleteRetryPolicy(t *testing.T) {
	p := map[string]*schema.Resource{
		"alicloud_alb_rule": alb.ResourceRule(),
	}
	rawClient := &connectivity.AliyunClient{RegionId: "cn-hangzhou"}
	deleteNormalResponse := map[string]interface{}{}
	failedResponse := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String(errorCode),
			Data:       tea.String(errorCode),
			Message:    tea.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}

	t.Run("TransientErrorRetry", func(t *testing.T) {
		d, _ := schema.InternalMap(p["alicloud_alb_rule"].Schema).Data(nil, nil)
		d.SetId("MockRuleId")
		deleteCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost", func(_ *connectivity.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "DeleteRule":
				deleteCalls++
				if deleteCalls == 1 {
					return failedResponse("-22031")
				}
				return deleteNormalResponse, nil
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		patches.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "GetRetryTimeout", func(_ *connectivity.AliyunClient, _ time.Duration) time.Duration {
			// Keep the delete timeout comfortably above one write-policy
			// backoff (up to 3s of jitter) so the transient retry is never
			// cut short by the operation context.
			return 30 * time.Second
		})
		err := p["alicloud_alb_rule"].Delete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, 2, deleteCalls)
	})

	t.Run("TerminalErrorFailFast", func(t *testing.T) {
		d, _ := schema.InternalMap(p["alicloud_alb_rule"].Schema).Data(nil, nil)
		d.SetId("MockRuleId")
		deleteCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost", func(_ *connectivity.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "DeleteRule":
				deleteCalls++
				return failedResponse("InvalidParameter")
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		patches.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "GetRetryTimeout", func(_ *connectivity.AliyunClient, _ time.Duration) time.Duration {
			return 30 * time.Second
		})
		err := p["alicloud_alb_rule"].Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		assert.Equal(t, 1, deleteCalls)
	})
}
