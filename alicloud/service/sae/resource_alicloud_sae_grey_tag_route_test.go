package sae_test

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	roa "github.com/alibabacloud-go/tea-roa/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sae"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudSAEGreyTagRoute_basic0(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.SaeSupportRegions)
	resourceId := "alicloud_sae_grey_tag_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSAEGreyTagRouteMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return sae.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSaeGreyTagRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 100)
	name := fmt.Sprintf("tftestacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSAEGreyTagRouteBasicDependence0)
	resource.Test(t, resource.TestCase{
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"app_id":              "${alicloud_sae_application.default.id}",
					"grey_tag_route_name": name,
					"sc_rules": []map[string]interface{}{
						{
							"path":      "/tf/test",
							"condition": "AND",
							"items": []map[string]interface{}{
								{
									"name":     "tftest",
									"type":     "param",
									"value":    "test",
									"cond":     "==",
									"operator": "rawvalue",
								},
								{
									"name":     "tftest",
									"type":     "param",
									"value":    "test1",
									"cond":     "!=",
									"operator": "rawvalue",
								},
							},
						},
					},
					"dubbo_rules": []map[string]interface{}{
						{
							"method_name":  "test",
							"service_name": "com.test.service",
							"version":      "1.0.0",
							"group":        "DUBBO",
							"condition":    "OR",
							"items": []map[string]interface{}{
								{
									"index":    "1",
									"expr":     ".key1",
									"cond":     "==",
									"value":    "value1",
									"operator": "rawvalue",
								},
								{
									"index":    "0",
									"expr":     ".key2",
									"cond":     "==",
									"value":    "value2",
									"operator": "rawvalue",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"app_id":              acctest.CHECKSET,
						"grey_tag_route_name": name,
						"sc_rules.#":          "1",
						"dubbo_rules.#":       "1",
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
					"sc_rules": []map[string]interface{}{
						{
							"path":      "/tf/test1",
							"condition": "OR",
							"items": []map[string]interface{}{
								{
									"name":     "tftestupdate",
									"type":     "header",
									"cond":     "==",
									"value":    "test2",
									"operator": "mod",
								},
								{
									"name":     "tftestupdate",
									"type":     "header",
									"cond":     "!=",
									"value":    "test3",
									"operator": "mod",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sc_rules.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dubbo_rules": []map[string]interface{}{
						{
							"method_name":  "test1",
							"service_name": "com.test1.service",
							"version":      "1.2.0",
							"group":        "DUBBO",
							"condition":    "AND",
							"items": []map[string]interface{}{
								{
									"index":    "0",
									"expr":     ".key2",
									"cond":     "!=",
									"value":    "value3",
									"operator": "mod",
								},
								{
									"index":    "1",
									"expr":     ".key1",
									"cond":     "!=",
									"value":    "value3",
									"operator": "mod",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dubbo_rules.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
					"sc_rules": []map[string]interface{}{
						{
							"path":      "/tf/test",
							"condition": "AND",
							"items": []map[string]interface{}{
								{
									"name":     "tftest",
									"type":     "param",
									"cond":     "==",
									"value":    "test",
									"operator": "rawvalue",
								},
								{
									"name":     "tftest",
									"type":     "param",
									"cond":     "!=",
									"value":    "test1",
									"operator": "rawvalue",
								},
							},
						},
					},
					"dubbo_rules": []map[string]interface{}{
						{
							"method_name":  "test",
							"service_name": "com.test.service",
							"version":      "1.0.0",
							"group":        "DUBBO",
							"condition":    "OR",
							"items": []map[string]interface{}{
								{
									"index":    "1",
									"expr":     ".key1",
									"cond":     "==",
									"value":    "value1",
									"operator": "rawvalue",
								},
								{
									"index":    "0",
									"expr":     ".key2",
									"value":    "value2",
									"cond":     "==",
									"operator": "rawvalue",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":   name + "update",
						"sc_rules.#":    "1",
						"dubbo_rules.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Exercise the dubbo_rules.group update path: the prior steps hold
			// group constant ("DUBBO"); this step changes it so the
			// TestingCoverageRate modification metric observes a real value
			// change. dubbo_rules is a TypeSet; only the group scalar is
			// modified here, not member order.
			{
				Config: testAccConfig(map[string]interface{}{
					"dubbo_rules": []map[string]interface{}{
						{
							"method_name":  "test1",
							"service_name": "com.test1.service",
							"version":      "1.2.0",
							"group":        "DUBBO_UPDATE",
							"condition":    "AND",
							"items": []map[string]interface{}{
								{
									"index":    "0",
									"expr":     ".key2",
									"cond":     "!=",
									"value":    "value3",
									"operator": "mod",
								},
								{
									"index":    "1",
									"expr":     ".key1",
									"cond":     "!=",
									"value":    "value3",
									"operator": "mod",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dubbo_rules.#": "1",
					}),
				),
			},
		},
	})
}

var AliCloudSAEGreyTagRouteMap0 = map[string]string{}

func AliCloudSAEGreyTagRouteBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}

	data "alicloud_vpcs" "default" {
  		name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
  		vpc_id = data.alicloud_vpcs.default.ids.0
	}

	resource "alicloud_sae_namespace" "default" {
  		namespace_description = var.name
  		namespace_id          = join(":", ["%s", var.name])
  		namespace_name        = var.name
	}

	resource "alicloud_sae_application" "default" {
  		app_description = var.name
  		app_name        = var.name
  		namespace_id    = alicloud_sae_namespace.default.namespace_id
  		image_url       = "registry-vpc.cn-hangzhou.aliyuncs.com/lxepoo/apache-php5"
  		package_type    = "Image"
  		jdk             = "Open JDK 8"
  		vswitch_id      = data.alicloud_vswitches.default.ids.0
  		vpc_id          = data.alicloud_vpcs.default.ids.0
  		timezone        = "Asia/Shanghai"
  		replicas        = "5"
  		cpu             = "500"
  		memory          = "2048"
	}
`, name, acctest.DefaultRegionToTest)
}

func TestUnitAliCloudSAEGreyTagRoute(t *testing.T) {
	resourceSchema := sae.ResourceAliCloudSaeGreyTagRoute()
	d, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"description": "description",
		"app_id":      "app_id",
		"sc_rules": []map[string]interface{}{
			{
				"items": []map[string]interface{}{
					{
						"type":     "param",
						"name":     "name",
						"operator": "rawvalue",
						"value":    "value",
						"cond":     "==",
					},
				},
				"path":      "/tf/test",
				"condition": "AND",
			},
		},
		"dubbo_rules": []map[string]interface{}{
			{
				"items": []map[string]interface{}{
					{
						"cond":     "==",
						"expr":     "expr",
						"index":    1,
						"operator": "rawvalue",
						"value":    "value",
					},
				},
				"condition":    "OR",
				"group":        "DUBBO",
				"method_name":  "test",
				"service_name": "com.test.service",
				"version":      "1.0.0",
			},
		},
		"grey_tag_route_name": "grey_tag_route_name",
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*client.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"body": map[string]interface{}{
			"Data": map[string]interface{}{
				"GreyTagRouteId": "grey_tag_route_id",
				"AppId":          "app_id",
				"Name":           "rule-grey_tag_route_name",
				"Description":    "description",
				"ScRules": []interface{}{
					map[string]interface{}{
						"items": []interface{}{
							map[string]interface{}{
								"type":     "param",
								"name":     "name",
								"operator": "rawvalue",
								"value":    "value",
								"cond":     "==",
							},
						},
						"path":      "/tf/test",
						"condition": "AND",
					},
				},
				"DubboRules": []interface{}{
					map[string]interface{}{
						"items": []interface{}{
							map[string]interface{}{
								"cond":     "==",
								"expr":     "expr",
								"index":    1,
								"operator": "rawvalue",
								"value":    "value",
							},
						},
						"condition":   "OR",
						"group":       "DUBBO",
						"methodName":  "test",
						"serviceName": "com.test.service",
						"version":     "1.0.0",
					},
				},
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:    helper.String(errorCode),
				Data:    helper.String(errorCode),
				Message: helper.String(errorCode),
			}
		},
		"errs.NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_sae_grey_tag_route", "grey_tag_route_id"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:    helper.String(errorCode),
				Data:    helper.String(errorCode),
				Message: helper.String(errorCode),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"UpdateStatusNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "NewServerlessClient", func(_ *client.AliyunClient) (*roa.Client, error) {
			return nil, &tea.SDKError{
				Code:    helper.String("loadEndpoint error"),
				Data:    helper.String("loadEndpoint error"),
				Message: helper.String("loadEndpoint error"),
			}
		})
		err := resourceSchema.Create(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceSchema.Create(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceSchema.Create(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})
	t.Run("CreateRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceSchema.Create(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("grey_tag_route_id")

	// Update
	t.Run("UpdateModifySaeGreyTagRouteAttributeAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description"} {
			switch resourceSchema.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(1200)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := resourceSchema.Update(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateModifySaeGreyTagRouteAttributeNoRetryErrorAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description"} {
			switch resourceSchema.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(1200)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, diff)
		resourceData.SetId(d.Id())
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["NoRetryError"]("NoRetryError")
		})
		err := resourceSchema.Update(resourceData, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateModifySaeGreyTagRouteAttributeNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description", "dubbo_rules", "sc_rules"} {
			switch resourceSchema.Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(1200)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			case schema.TypeSet:
				diff.Attributes[fmt.Sprintf("%s.#", key)] = &terraform.ResourceAttrDiff{Old: "1", New: "1"}
				diff.Attributes[fmt.Sprintf("%s.0.items.#", key)] = &terraform.ResourceAttrDiff{Old: "1", New: "1"}
				diff.Attributes[fmt.Sprintf("%s.0.items.0.value", key)] = &terraform.ResourceAttrDiff{Old: "value1", New: "value2"}
				diff.Attributes[fmt.Sprintf("%s.0.items.0.operator", key)] = &terraform.ResourceAttrDiff{Old: "rawvalue", New: "list"}
				diff.Attributes[fmt.Sprintf("%s.0.condition", key)] = &terraform.ResourceAttrDiff{Old: "AND", New: "OR"}
			}
		}
		resourceData1, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		err := resourceSchema.Update(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "NewServerlessClient", func(_ *client.AliyunClient) (*roa.Client, error) {
			return nil, &tea.SDKError{
				Code:    helper.String("loadEndpoint error"),
				Data:    helper.String("loadEndpoint error"),
				Message: helper.String("loadEndpoint error"),
			}
		})
		err := resourceSchema.Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				// retry until the timeout comes
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceSchema.Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceSchema.Delete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})
	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceSchema.Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadDescribeVpcSaeGreyTagRouteNotFound", func(t *testing.T) {
		patchRequest := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["errs.NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceSchema.Read(d, rawClient)
		patchRequest.Reset()
		assert.Nil(t, err)
	})
	t.Run("ReadDescribeSaeGreyTagRouteAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&roa.Client{}), "DoRequest", func(_ *roa.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]*string, _ map[string]*string, _ interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		err := resourceSchema.Read(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})
}
