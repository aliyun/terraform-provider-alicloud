package cloudmonitorservice_test

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_cms_dynamic_tag_group",
		&resource.Sweeper{
			Name: "alicloud_cms_dynamic_tag_group",
			F:    testSweepCmsDynamicTagGroup,
		})
}

func testSweepCmsDynamicTagGroup(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*tfclient.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	action := "DescribeDynamicTagRuleList"
	request := map[string]interface{}{}

	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1

	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Cms", "2019-01-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			log.Printf("[ERROR] %s get an error: %#v", action, err)
			return nil
		}
		resp, err := jsonpath.Get("$.TagGroupList.TagGroup", response)
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			if !sweep.SweepAll() {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(item["TagKey"].(string)), strings.ToLower(prefix)) {
						skip = false
					}
				}
				if skip {
					log.Printf("[INFO] Skipping DynamicTagGroup: %s", item["TagKey"].(string))
					continue
				}
			}
			action := "DeleteDynamicTagGroup"
			request := map[string]interface{}{
				"DynamicTagRuleId": item["DynamicTagRuleId"],
			}
			_, err = client.RpcPost("Cms", "2019-01-01", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete DynamicTagGroup (%s): %s", item["TagKey"].(string), err)
			}
			log.Printf("[INFO] Delete DynamicTagGroup success: %s ", item["TagKey"].(string))
		}

		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	return nil
}

func TestAccAliCloudCmsDynamicTagGroup_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_dynamic_tag_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsDynamicTagGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCmsDynamicTagGroup", "tag_region_id")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sCmsDynamicTagGroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsDynamicTagGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_key":            name,
					"contact_group_list": "${alicloud_cms_alarm_contact_group.default.*.id}",
					"match_express": []map[string]interface{}{
						{
							"tag_value":                name + "all",
							"tag_value_match_function": "all",
						},
						{
							"tag_value":                name + "startWith",
							"tag_value_match_function": "startWith",
						},
						{
							"tag_value":                name + "endWith",
							"tag_value_match_function": "endWith",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_key":              name,
						"contact_group_list.#": "6",
						"match_express.#":      "3",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "match_express.*", map[string]string{
						"tag_name":                 name,
						"tag_value":                name + "all",
						"tag_value_match_function": "all",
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

func TestAccAliCloudCmsDynamicTagGroup_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_dynamic_tag_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsDynamicTagGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCmsDynamicTagGroup", "tag_region_id")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sCmsDynamicTagGroup%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsDynamicTagGroupBasicDependence0)
	var resourceIdBeforeReplace, resourceIdAfterReplace string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_key":                       name,
					"match_express_filter_relation": "or",
					"contact_group_list":            "${alicloud_cms_alarm_contact_group.default.*.id}",
					"template_id_list":              "${alicloud_cms_metric_rule_template.default.*.id}",
					"enable_install_agent":          "true",
					"enable_subscribe_event":        "true",
					"tag_region_id":                 "${data.alicloud_regions.default.regions.0.id}",
					"match_express": []map[string]interface{}{
						{
							"tag_value":                name + "contains",
							"tag_value_match_function": "contains",
						},
						{
							"tag_value":                name + "notContains",
							"tag_value_match_function": "notContains",
						},
						{
							"tag_value":                name + "equals",
							"tag_value_match_function": "equals",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_key":                       name,
						"match_express_filter_relation": "or",
						"contact_group_list.#":          "6",
						"template_id_list.#":            "6",
						"enable_install_agent":          "true",
						"enable_subscribe_event":        "true",
						"match_express.#":               "3",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "tag_region_id", "data.alicloud_regions.default", "regions.0.id"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "match_express.*", map[string]string{
						"tag_name":                 name,
						"tag_value":                name + "contains",
						"tag_value_match_function": "contains",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						resourceIdBeforeReplace = value
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_install_agent", "enable_subscribe_event"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_install_agent":   acctest.REMOVEKEY,
					"enable_subscribe_event": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_install_agent":   acctest.REMOVEKEY,
						"enable_subscribe_event": acctest.REMOVEKEY,
						"match_express.#":        "3",
					}),
					resource.TestCheckNoResourceAttr(resourceId, "enable_install_agent"),
					resource.TestCheckNoResourceAttr(resourceId, "enable_subscribe_event"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "match_express.*", map[string]string{
						"tag_name":                 name,
						"tag_value":                name + "contains",
						"tag_value_match_function": "contains",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value == resourceIdBeforeReplace {
							return fmt.Errorf("expected enabling attributes removal to replace the resource, still %s", value)
						}
						resourceIdAfterReplace = value
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_install_agent", "enable_subscribe_event"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_region_id": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"match_express.#": "3",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "tag_region_id", "data.alicloud_regions.default", "regions.0.id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != resourceIdAfterReplace {
							return fmt.Errorf("expected removing tag_region_id to keep the resource, got %s want %s", value, resourceIdAfterReplace)
						}
						return nil
					}),
				),
			},
		},
	})
}

var AliCloudCmsDynamicTagGroupMap0 = map[string]string{
	"match_express_filter_relation": acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
}

func AliCloudCmsDynamicTagGroupBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}

	data "alicloud_regions" "default" {
		current = true
	}

	resource "alicloud_cms_alarm_contact_group" "default" {
  		count                    = 6
  		alarm_contact_group_name = "${var.name}-${count.index}"
	}

	resource "alicloud_cms_metric_rule_template" "default" {
  		count                     = 6
  		metric_rule_template_name = "${var.name}-${count.index}"
	}
`, name)
}

func TestUnitAliCloudCmsDynamicTagGroup(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_cms_dynamic_tag_group"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_cms_dynamic_tag_group"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"contact_group_list":     []string{"CreateDynamicTagGroupValue", "CreateDynamicTagGroupValue"},
		"tag_key":                "CreateDynamicTagGroupValue",
		"enable_install_agent":   true,
		"enable_subscribe_event": true,
		"tag_region_id":          "CreateDynamicTagGroupRegion",
		"match_express": []map[string]interface{}{
			{
				"tag_name":                 "CreateDynamicTagGroupTagName",
				"tag_value":                "CreateDynamicTagGroupValue",
				"tag_value_match_function": "CreateDynamicTagGroupValue",
			},
		},
		"template_id_list": []string{"CreateDynamicTagGroupValue", "CreateDynamicTagGroupValue"},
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
		// DescribeDynamicTagRuleList
		"TagGroupList": map[string]interface{}{
			"TagGroup": []interface{}{
				map[string]interface{}{
					"DynamicTagRuleId":           "CreateDynamicTagGroupValue",
					"Status":                     "CreateDynamicTagGroupValue",
					"MatchExpressFilterRelation": "CreateDynamicTagGroupValue",
					"RegionId":                   "CreateDynamicTagGroupRegion",
					"ContactGroupList": map[string]interface{}{
						"ContactGroupList": []interface{}{"CreateDynamicTagGroupValue", "CreateDynamicTagGroupValue"},
					},
					"TemplateIdList": map[string]interface{}{
						"TemplateIdList": []interface{}{"CreateDynamicTagGroupValue", "CreateDynamicTagGroupValue"},
					},
					"MatchExpress": map[string]interface{}{
						"MatchExpress": []interface{}{
							map[string]interface{}{
								"TagKey":                "CreateDynamicTagGroupTagName",
								"TagValue":              "CreateDynamicTagGroupValue",
								"TagValueMatchFunction": "CreateDynamicTagGroupValue",
							},
						},
					},
					"TagKey": "CreateDynamicTagGroupValue",
				},
			},
		},
		"Id": "CreateDynamicTagGroupValue",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateDynamicTagGroup
		"Id": "CreateDynamicTagGroupValue",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_cms_dynamic_tag_group", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCmsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = p["alicloud_cms_dynamic_tag_group"].Create(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// DescribeDynamicTagRuleList Response
		"Id": "CreateDynamicTagGroupValue",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateDynamicTagGroup" {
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
		err := p["alicloud_cms_dynamic_tag_group"].Create(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_cms_dynamic_tag_group"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeDynamicTagRuleList" {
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
		err := p["alicloud_cms_dynamic_tag_group"].Read(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCmsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = p["alicloud_cms_dynamic_tag_group"].Delete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteDynamicTagGroup" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{
							"Success": true,
						}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := p["alicloud_cms_dynamic_tag_group"].Delete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}

}

func TestUnitAliCloudCmsDynamicTagGroupReadRegion(t *testing.T) {
	p := unitTestProviderResources()
	resourceSchema := p["alicloud_cms_dynamic_tag_group"].Schema
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}

	notFoundResponse := map[string]interface{}{
		"TagGroupList": map[string]interface{}{
			"TagGroup": []interface{}{},
		},
	}
	foundResponse := map[string]interface{}{
		"TagGroupList": map[string]interface{}{
			"TagGroup": []interface{}{
				map[string]interface{}{
					"DynamicTagRuleId": "rule-id",
					"Status":           "FINISH",
					"RegionId":         "cn-shanghai",
					"TagKey":           "tag-key",
					"ContactGroupList": map[string]interface{}{
						"ContactGroupList": []interface{}{"group-1"},
					},
					"MatchExpress": map[string]interface{}{
						"MatchExpress": []interface{}{
							map[string]interface{}{
								"TagKey":                "tag-key",
								"TagValue":              "tag-value",
								"TagValueMatchFunction": "all",
							},
						},
					},
				},
			},
		},
	}
	readData := func(tagRegionId string) *schema.ResourceData {
		d, _ := schema.InternalMap(resourceSchema).Data(nil, nil)
		d.SetId("rule-id")
		if tagRegionId != "" {
			assert.Nil(t, d.Set("tag_region_id", tagRegionId))
		}
		return d
	}

	t.Run("missing state region keeps id when lookup misses in fallback region", func(t *testing.T) {
		var regions []string
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
			regions = append(regions, fmt.Sprint(body["TagRegionId"]))
			return notFoundResponse, nil
		})
		defer patches.Reset()

		d := readData("")
		err := p["alicloud_cms_dynamic_tag_group"].Read(d, rawClient)
		assert.NotNil(t, err)
		assert.Equal(t, "rule-id", d.Id())
		assert.Equal(t, []string{"cn-hangzhou"}, regions)
	})

	t.Run("state region lookup miss clears id", func(t *testing.T) {
		var regions []string
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
			regions = append(regions, fmt.Sprint(body["TagRegionId"]))
			return notFoundResponse, nil
		})
		defer patches.Reset()

		d := readData("cn-shanghai")
		err := p["alicloud_cms_dynamic_tag_group"].Read(d, rawClient)
		assert.Nil(t, err)
		assert.Equal(t, "", d.Id())
		assert.Equal(t, []string{"cn-shanghai"}, regions)
	})

	t.Run("read populates tag_region_id and tag_name from response", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
			return foundResponse, nil
		})
		defer patches.Reset()

		d := readData("")
		assert.Nil(t, p["alicloud_cms_dynamic_tag_group"].Read(d, rawClient))
		assert.Equal(t, "rule-id", d.Id())
		assert.Equal(t, "cn-shanghai", d.Get("tag_region_id"))
		matchExpress, ok := d.Get("match_express").(*schema.Set)
		if assert.True(t, ok) && assert.Len(t, matchExpress.List(), 1) {
			assert.Equal(t, "tag-key", matchExpress.List()[0].(map[string]interface{})["tag_name"])
		}
	})
}

func TestUnitAliCloudCmsDynamicTagGroupRegionRequests(t *testing.T) {
	p := unitTestProviderResources()
	resourceSchema := p["alicloud_cms_dynamic_tag_group"].Schema
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	describedResponse := func(regionId string) map[string]interface{} {
		return map[string]interface{}{
			"TagGroupList": map[string]interface{}{
				"TagGroup": []interface{}{
					map[string]interface{}{
						"DynamicTagRuleId": "rule-id",
						"Status":           "FINISH",
						"RegionId":         regionId,
						"TagKey":           "tag-key",
						"ContactGroupList": map[string]interface{}{
							"ContactGroupList": []interface{}{"group-1"},
						},
						"MatchExpress": map[string]interface{}{
							"MatchExpress": []interface{}{
								map[string]interface{}{
									"TagKey":                "tag-key",
									"TagValue":              "tag-value",
									"TagValueMatchFunction": "all",
								},
							},
						},
					},
				},
			},
		}
	}

	t.Run("create forwards configured tag_region_id and enable flags and refreshes in that region", func(t *testing.T) {
		var createBody map[string]interface{}
		var describeRegions []string
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
			switch apiName {
			case "CreateDynamicTagGroup":
				createBody = body
				return map[string]interface{}{"Success": true, "Id": "rule-id"}, nil
			case "DescribeDynamicTagRuleList":
				describeRegions = append(describeRegions, fmt.Sprint(body["TagRegionId"]))
				return describedResponse("cn-shanghai"), nil
			}
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()

		d, _ := schema.InternalMap(resourceSchema).Data(nil, nil)
		d.MarkNewResource()
		assert.Nil(t, d.Set("tag_key", "tag-key"))
		assert.Nil(t, d.Set("contact_group_list", []string{"group-1"}))
		assert.Nil(t, d.Set("enable_install_agent", true))
		assert.Nil(t, d.Set("enable_subscribe_event", true))
		assert.Nil(t, d.Set("tag_region_id", "cn-shanghai"))
		assert.Nil(t, d.Set("match_express", []map[string]interface{}{{"tag_value": "tag-value", "tag_value_match_function": "all"}}))

		assert.Nil(t, p["alicloud_cms_dynamic_tag_group"].Create(d, rawClient))
		assert.Equal(t, "cn-shanghai", fmt.Sprint(createBody["TagRegionId"]))
		assert.Equal(t, true, createBody["EnableInstallAgent"])
		assert.Equal(t, true, createBody["EnableSubscribeEvent"])
		assert.NotEmpty(t, describeRegions)
		for _, region := range describeRegions {
			assert.Equal(t, "cn-shanghai", region)
		}
		assert.Equal(t, "cn-shanghai", d.Get("tag_region_id"))
	})

	t.Run("create falls back to provider region when tag_region_id is omitted", func(t *testing.T) {
		var createBody map[string]interface{}
		var describeRegions []string
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
			switch apiName {
			case "CreateDynamicTagGroup":
				createBody = body
				return map[string]interface{}{"Success": true, "Id": "rule-id"}, nil
			case "DescribeDynamicTagRuleList":
				describeRegions = append(describeRegions, fmt.Sprint(body["TagRegionId"]))
				return describedResponse("cn-hangzhou"), nil
			}
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()

		d, _ := schema.InternalMap(resourceSchema).Data(nil, nil)
		d.MarkNewResource()
		assert.Nil(t, d.Set("tag_key", "tag-key"))
		assert.Nil(t, d.Set("contact_group_list", []string{"group-1"}))
		assert.Nil(t, d.Set("match_express", []map[string]interface{}{{"tag_value": "tag-value", "tag_value_match_function": "all"}}))

		assert.Nil(t, p["alicloud_cms_dynamic_tag_group"].Create(d, rawClient))
		assert.Equal(t, "cn-hangzhou", fmt.Sprint(createBody["TagRegionId"]))
		assert.NotEmpty(t, describeRegions)
		for _, region := range describeRegions {
			assert.Equal(t, "cn-hangzhou", region)
		}
		assert.Equal(t, "cn-hangzhou", d.Get("tag_region_id"))
	})

	t.Run("delete waits in the state region", func(t *testing.T) {
		var describeRegions []string
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
			switch apiName {
			case "DeleteDynamicTagGroup":
				return map[string]interface{}{"Success": true}, nil
			case "DescribeDynamicTagRuleList":
				describeRegions = append(describeRegions, fmt.Sprint(body["TagRegionId"]))
				return map[string]interface{}{
					"TagGroupList": map[string]interface{}{
						"TagGroup": []interface{}{},
					},
				}, nil
			}
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()

		d, _ := schema.InternalMap(resourceSchema).Data(nil, nil)
		d.SetId("rule-id")
		assert.Nil(t, d.Set("tag_region_id", "cn-shanghai"))
		assert.Nil(t, p["alicloud_cms_dynamic_tag_group"].Delete(d, rawClient))
		assert.NotEmpty(t, describeRegions)
		for _, region := range describeRegions {
			assert.Equal(t, "cn-shanghai", region)
		}
	})
}

// TypeList order coverage for alicloud_cms_dynamic_tag_group.contact_group_list.
func TestAccAliCloudCmsDynamicTagGroup_contactGroupListOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_dynamic_tag_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsDynamicTagGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCmsDynamicTagGroup", "tag_region_id")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sCmsDynamicTagGroupOrder%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsDynamicTagGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_key": name,
					"contact_group_list": []string{
						"${alicloud_cms_alarm_contact_group.default[0].id}",
						"${alicloud_cms_alarm_contact_group.default[1].id}",
					},
					"match_express": []map[string]interface{}{
						{
							"tag_value":                name,
							"tag_value_match_function": "all",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"contact_group_list.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"contact_group_list": []string{
						"${alicloud_cms_alarm_contact_group.default[1].id}",
						"${alicloud_cms_alarm_contact_group.default[0].id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"contact_group_list.#": "2",
					}),
				),
			},
		},
	})
}

// TypeList order coverage for alicloud_cms_dynamic_tag_group.template_id_list.
func TestAccAliCloudCmsDynamicTagGroup_templateIdListOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_dynamic_tag_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsDynamicTagGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCmsDynamicTagGroup", "tag_region_id")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sCmsDynamicTagGroupTmpl%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsDynamicTagGroupBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"tag_key": name,
					"contact_group_list": []string{
						"${alicloud_cms_alarm_contact_group.default[0].id}",
						"${alicloud_cms_alarm_contact_group.default[1].id}",
					},
					"template_id_list": []string{
						"${alicloud_cms_metric_rule_template.default[0].id}",
						"${alicloud_cms_metric_rule_template.default[1].id}",
					},
					"match_express": []map[string]interface{}{
						{
							"tag_value":                name,
							"tag_value_match_function": "all",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_id_list.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"template_id_list": []string{
						"${alicloud_cms_metric_rule_template.default[1].id}",
						"${alicloud_cms_metric_rule_template.default[0].id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_id_list.#": "2",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudCmsDynamicTagGroup_defaultTagName(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_dynamic_tag_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsDynamicTagGroupMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeCmsDynamicTagGroup", "tag_region_id")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sCmsDynamicTagGroupName%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsDynamicTagGroupBasicDependence0)
	config := testAccConfig(map[string]interface{}{
		"tag_key":            name,
		"contact_group_list": "${alicloud_cms_alarm_contact_group.default.*.id}",
		"match_express": []map[string]interface{}{
			{
				"tag_value":                name,
				"tag_value_match_function": "all",
			},
		},
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tag_key":         name,
						"match_express.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "match_express.*", map[string]string{
						"tag_name":                 name,
						"tag_value":                name,
						"tag_value_match_function": "all",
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
