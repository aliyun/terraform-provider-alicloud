package mnsopen_test

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"regexp"
	"testing"

	gomonkey "github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	tfacctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tferrs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfhelper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	mnsopen "github.com/aliyun/terraform-provider-alicloud/alicloud/service/mnsopen"
	tfsweep "github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/stretchr/testify/assert"
)

// lintignore: R001
func TestUnitAliCloudMessageServiceSubscription(t *testing.T) {
	p := sdkv2.Provider().ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"topic_name":            "CreateMessageServiceSubscriptionValue",
		"subscription_name":     "CreateMessageServiceSubscriptionValue",
		"endpoint":              "CreateMessageServiceSubscriptionValue",
		"push_type":             "CreateMessageServiceSubscriptionValue",
		"filter_tag":            "CreateMessageServiceSubscriptionValue",
		"notify_content_format": "CreateMessageServiceSubscriptionValue",
		"notify_strategy":       "CreateMessageServiceSubscriptionValue",
		"dm_attributes": []interface{}{
			map[string]interface{}{
				"account_name": "CreateMessageServiceSubscriptionValue",
				"subject":      "CreateMessageServiceSubscriptionValue",
			},
		},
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
	rawClient, err := tfsweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}

	rawClient = rawClient.(*connectivity.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetSubscriptionAttributes
		"Data": map[string]interface{}{
			"TopicName":           "CreateMessageServiceSubscriptionValue",
			"SubscriptionName":    "CreateMessageServiceSubscriptionValue",
			"Endpoint":            "CreateMessageServiceSubscriptionValue",
			"FilterTag":           "CreateMessageServiceSubscriptionValue",
			"NotifyContentFormat": "CreateMessageServiceSubscriptionValue",
			"NotifyStrategy":      "CreateMessageServiceSubscriptionValue",
		},
	}
	CreateMockResponse := map[string]interface{}{}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tfhelper.String(errorCode),
			Data:       tfhelper.String(errorCode),
			Message:    tfhelper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, tferrs.GetNotFoundErrorFromString(tferrs.GetNotFoundMessage("alicloud_message_service_subscription", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			tfhelper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewMnsClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tfhelper.String("loadEndpoint error"),
			Data:       tfhelper.String("loadEndpoint error"),
			Message:    tfhelper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = mnsopen.ResourceAliCloudMessageServiceSubscriptionCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "Subscribe" {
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
		err := mnsopen.ResourceAliCloudMessageServiceSubscriptionCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(dInit.State(), nil)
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
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewMnsClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tfhelper.String("loadEndpoint error"),
			Data:       tfhelper.String("loadEndpoint error"),
			Message:    tfhelper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = mnsopen.ResourceAliCloudMessageServiceSubscriptionUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"topic_name":        "CreateMessageServiceSubscriptionValue",
		"subscription_name": "CreateMessageServiceSubscriptionValue",
		"notify_strategy":   "PutMessageServiceSubscriptionValue",
	}
	diff, err := tfacctest.NewInstanceDiff("alicloud_message_service_subscription", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetSubscriptionAttributes Response
		"Data": map[string]interface{}{
			"TopicName":        "CreateMessageServiceSubscriptionValue",
			"SubscriptionName": "CreateMessageServiceSubscriptionValue",
			"NotifyStrategy":   "PutMessageServiceSubscriptionValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "SetSubscriptionAttributes" {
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
		err := mnsopen.ResourceAliCloudMessageServiceSubscriptionUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(dExisted.State(), nil)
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
	diff, err = tfacctest.NewInstanceDiff("alicloud_message_service_subscription", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetSubscriptionAttributes" {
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
		err := mnsopen.ResourceAliCloudMessageServiceSubscriptionRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewMnsClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tfhelper.String("loadEndpoint error"),
			Data:       tfhelper.String("loadEndpoint error"),
			Message:    tfhelper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = mnsopen.ResourceAliCloudMessageServiceSubscriptionDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = tfacctest.NewInstanceDiff("alicloud_message_service_subscription", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "Unsubscribe" {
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
			return ReadMockResponse, nil
		})
		err := mnsopen.ResourceAliCloudMessageServiceSubscriptionDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

// Case push_type 变更时重建订阅（SetSubscriptionAttributes 不支持修改推送类型）
// lintignore: R001
func TestUnitAliCloudMessageServiceSubscriptionPushTypeRecreates(t *testing.T) {
	dUpdated := newPushTypeChangedSubscriptionData(t, "queue")

	var actions []string
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost", func(_ *connectivity.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		actions = append(actions, apiName)
		if apiName == "GetSubscriptionAttributes" {
			return readSubscriptionMockResponse(), nil
		}
		return map[string]interface{}{}, nil
	})
	err := mnsopen.ResourceAliCloudMessageServiceSubscriptionUpdate(dUpdated, &connectivity.AliyunClient{})
	patches.Reset()
	assert.Nil(t, err)
	assert.Equal(t, []string{"Unsubscribe", "Subscribe", "GetSubscriptionAttributes"}, actions)
}

// Case push_type 变更重建后订阅暂不可读时不得清空 ID（远端已创建，只是尚未可见）
// lintignore: R001
func TestUnitAliCloudMessageServiceSubscriptionPushTypeRecreateReadRetries(t *testing.T) {
	dUpdated := newPushTypeChangedSubscriptionData(t, "queue")

	var actions []string
	readCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost", func(_ *connectivity.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		actions = append(actions, apiName)
		if apiName == "GetSubscriptionAttributes" {
			readCalls++
			if readCalls == 1 {
				return nil, &tea.SDKError{
					Code:       tfhelper.String("SubscriptionNotExist"),
					Data:       tfhelper.String("SubscriptionNotExist"),
					Message:    tfhelper.String("SubscriptionNotExist"),
					StatusCode: tea.Int(404),
				}
			}
			return readSubscriptionMockResponse(), nil
		}
		return map[string]interface{}{}, nil
	})
	err := mnsopen.ResourceAliCloudMessageServiceSubscriptionUpdate(dUpdated, &connectivity.AliyunClient{})
	patches.Reset()
	assert.Nil(t, err)
	assert.Equal(t, []string{"Unsubscribe", "Subscribe", "GetSubscriptionAttributes", "GetSubscriptionAttributes"}, actions)
	assert.Equal(t, "tfacc-push-type-topic:tfacc-push-type-sub", dUpdated.Id())
}

// Case push_type 变更重建失败时恢复原订阅
// lintignore: R001
func TestUnitAliCloudMessageServiceSubscriptionPushTypeRollback(t *testing.T) {
	dUpdated := newPushTypeChangedSubscriptionData(t, "queue")

	var actions []string
	var subscribeRequests []map[string]interface{}
	subscribeCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "RpcPost", func(_ *connectivity.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, request map[string]interface{}, _ bool) (map[string]interface{}, error) {
		actions = append(actions, apiName)
		switch apiName {
		case "Unsubscribe":
			return map[string]interface{}{}, nil
		case "Subscribe":
			subscribeCalls++
			subscribeRequests = append(subscribeRequests, request)
			if subscribeCalls == 1 {
				return nil, &tea.SDKError{
					Code:       tfhelper.String("EndpointInvalid"),
					Data:       tfhelper.String("EndpointInvalid"),
					Message:    tfhelper.String("EndpointInvalid"),
					StatusCode: tea.Int(400),
				}
			}
			return map[string]interface{}{}, nil
		default:
			return readSubscriptionMockResponse(), nil
		}
	})
	err := mnsopen.ResourceAliCloudMessageServiceSubscriptionUpdate(dUpdated, &connectivity.AliyunClient{})
	patches.Reset()
	assert.NotNil(t, err)
	assert.Equal(t, []string{"Unsubscribe", "Subscribe", "Subscribe"}, actions)
	assert.Len(t, subscribeRequests, 2)
	for _, request := range subscribeRequests {
		assert.Equal(t, "tfacc-push-type-topic", request["TopicName"])
		assert.Equal(t, "tfacc-push-type-sub", request["SubscriptionName"])
	}
}

func newPushTypeChangedSubscriptionData(t *testing.T, newPushType string) *schema.ResourceData {
	p := sdkv2.Provider().ResourcesMap
	attributes := map[string]interface{}{
		"topic_name":        "tfacc-push-type-topic",
		"subscription_name": "tfacc-push-type-sub",
		"endpoint":          "http://example.com",
		"push_type":         "http",
	}
	dInit, _ := schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(nil, nil)
	assert.Nil(t, dInit.Set("topic_name", "tfacc-push-type-topic"))
	assert.Nil(t, dInit.Set("subscription_name", "tfacc-push-type-sub"))
	assert.Nil(t, dInit.Set("endpoint", "http://example.com"))
	assert.Nil(t, dInit.Set("push_type", "http"))
	dInit.SetId("tfacc-push-type-topic:tfacc-push-type-sub")
	diff, err := tfacctest.NewInstanceDiff("alicloud_message_service_subscription", attributes, map[string]interface{}{"push_type": newPushType}, dInit.State())
	assert.Nil(t, err)
	dUpdated, _ := schema.InternalMap(p["alicloud_message_service_subscription"].Schema).Data(dInit.State(), diff)
	return dUpdated
}

func readSubscriptionMockResponse() map[string]interface{} {
	return map[string]interface{}{"Data": map[string]interface{}{
		"TopicName":        "tfacc-push-type-topic",
		"SubscriptionName": "tfacc-push-type-sub",
		"Endpoint":         "http://example.com",
	}}
}

// Case Subscription全生命周期_TF_增加dlq版本 9850
func TestAccAliCloudMessageServiceSubscription_basic9850(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_message_service_subscription.default"
	ra := tfacctest.ResourceAttrInit(resourceId, AliCloudMessageServiceSubscriptionMap9850)
	rc := tfacctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return mnsopen.NewMessageServiceServiceV2(tfacctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeMessageServiceSubscription")
	rac := tfacctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := acctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccmessageservice%d", rand)
	testAccConfig := tfacctest.ResourceTestAccConfig(resourceId, name, AliCloudMessageServiceSubscriptionBasicDependence9850)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfacctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			tfacctest.PreCheck(t)
		},
		ProviderFactories: tfacctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"push_type":         "http",
					"endpoint":          "http://example.com",
					"subscription_name": name,
					"topic_name":        "${alicloud_message_service_topic.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"push_type":         "http",
						"endpoint":          "http://example.com",
						"subscription_name": name,
						"topic_name":        tfacctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"notify_strategy": "EXPONENTIAL_DECAY_RETRY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"notify_strategy": "EXPONENTIAL_DECAY_RETRY",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dlq_policy": []map[string]interface{}{
						{
							"enabled":                  "true",
							"dead_letter_target_queue": "${alicloud_mns_queue.default.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dlq_policy.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dlq_policy": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dlq_policy.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dlq_policy": []map[string]interface{}{
						{
							"enabled":                  "true",
							"dead_letter_target_queue": "${alicloud_mns_queue.default.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dlq_policy.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"push_type"},
			},
		},
	})
}

func TestAccAliCloudMessageServiceSubscription_basic9850_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_message_service_subscription.default"
	ra := tfacctest.ResourceAttrInit(resourceId, AliCloudMessageServiceSubscriptionMap9850)
	rc := tfacctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return mnsopen.NewMessageServiceServiceV2(tfacctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeMessageServiceSubscription")
	rac := tfacctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := acctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccmessageservice%d", rand)
	testAccConfig := tfacctest.ResourceTestAccConfig(resourceId, name, AliCloudMessageServiceSubscriptionBasicDependence9850)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfacctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			tfacctest.PreCheck(t)
		},
		ProviderFactories: tfacctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"push_type":             "http",
					"endpoint":              "http://example.com",
					"notify_strategy":       "EXPONENTIAL_DECAY_RETRY",
					"notify_content_format": "SIMPLIFIED",
					"subscription_name":     name,
					"filter_tag":            "important",
					"topic_name":            "${alicloud_message_service_topic.default.id}",
					"dlq_policy": []map[string]interface{}{
						{
							"enabled":                  "true",
							"dead_letter_target_queue": "${alicloud_mns_queue.default.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"push_type":             "http",
						"endpoint":              "http://example.com",
						"notify_strategy":       "EXPONENTIAL_DECAY_RETRY",
						"notify_content_format": "SIMPLIFIED",
						"subscription_name":     name,
						"filter_tag":            "important",
						"topic_name":            tfacctest.CHECKSET,
						"dlq_policy.#":          "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"push_type"},
			},
		},
	})
}

// Case Subscription邮箱推送_dm_attributes 真值行使与替换语义
func TestAccAliCloudMessageServiceSubscription_dmAttributes(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_message_service_subscription.default"
	ra := tfacctest.ResourceAttrInit(resourceId, AliCloudMessageServiceSubscriptionMap9850)
	rc := tfacctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return mnsopen.NewMessageServiceServiceV2(tfacctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeMessageServiceSubscription")
	rac := tfacctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := acctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccmessageservicedm%d", rand)
	testAccConfig := tfacctest.ResourceTestAccConfig(resourceId, name, AliCloudMessageServiceSubscriptionDmBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tfacctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			tfacctest.PreCheck(t)
		},
		ProviderFactories: tfacctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"push_type":         "dm",
					"endpoint":          "smq-ep:dm:${data.alicloud_account.default.id}:__dynamic",
					"subscription_name": name,
					"topic_name":        "${alicloud_message_service_topic.default.id}",
					"dm_attributes": []map[string]interface{}{
						{
							"account_name": "notify@example.com",
							"subject":      name,
						},
					},
					"sts_role_arn": "acs:ram::${data.alicloud_account.default.id}:role/AliyunMNSNotificationRole",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"push_type":                    "dm",
						"endpoint":                     tfacctest.CHECKSET,
						"subscription_name":            name,
						"topic_name":                   tfacctest.CHECKSET,
						"dm_attributes.#":              "1",
						"dm_attributes.0.account_name": "notify@example.com",
						"dm_attributes.0.subject":      name,
						"sts_role_arn":                 tfacctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"push_type", "dm_attributes", "sts_role_arn"},
			},
			{
				// dm_attributes is ForceNew: changing a sub-field must replace the subscription.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"dm_attributes": []map[string]interface{}{
						{
							"account_name": "notify@example.com",
							"subject":      name + "-updated",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dm_attributes.#":              "1",
						"dm_attributes.0.account_name": "notify@example.com",
						"dm_attributes.0.subject":      name + "-updated",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"push_type", "dm_attributes", "sts_role_arn"},
			},
			{
				// Removing dm_attributes while push_type stays dm must fail at plan time,
				// before the ForceNew replacement destroys the existing subscription.
				Config: testAccConfig(map[string]interface{}{
					"dm_attributes": tfacctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("`dm_attributes` is required when `push_type` is `dm`"),
			},
		},
	})
}

var AliCloudMessageServiceSubscriptionMap9850 = map[string]string{
	"create_time":           tfacctest.CHECKSET,
	"notify_content_format": tfacctest.CHECKSET,
	"notify_strategy":       tfacctest.CHECKSET,
}

func AliCloudMessageServiceSubscriptionBasicDependence9850(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	resource "alicloud_message_service_topic" "default" {
  		topic_name = var.name
	}

	resource "alicloud_mns_queue" "default" {
  		name                     = var.name
  		delay_seconds            = 0
  		maximum_message_size     = 65536
  		message_retention_period = 345600
  		visibility_timeout       = 30
  		polling_wait_seconds     = 0
	}
`, name)
}

func AliCloudMessageServiceSubscriptionDmBasicDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_account" "default" {}

	resource "alicloud_message_service_topic" "default" {
		topic_name = var.name
	}
`, name)
}
