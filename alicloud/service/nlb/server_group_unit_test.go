package nlb

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers(
		"alicloud_nlb_server_group",
		&resource.Sweeper{
			Name: "alicloud_nlb_server_group",
			F:    testSweepNlbServerGroup,
		})
}

func testSweepNlbServerGroup(region string) error {
	rawClient, err := nlbTestClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	aliyunClient := rawClient.(*tfclient.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "ListServerGroups"
	request := map[string]interface{}{}
	request["RegionId"] = aliyunClient.RegionId

	request["MaxResults"] = helper.PageSizeLarge

	var response map[string]interface{}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			response, err = aliyunClient.RpcPost("Nlb", "2022-04-30", action, nil, request, true)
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

		resp, err := jsonpath.Get("$.ServerGroups", response)
		if err != nil {
			log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.ServerGroups", action, err)
			return nil
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})

			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(item["ServerGroupName"].(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping Nlb Server Group: %s", item["ServerGroupName"].(string))
				continue
			}
			action := "DeleteServerGroup"
			request := map[string]interface{}{
				"ServerGroupId": item["ServerGroupId"],
				"RegionId":      aliyunClient.RegionId,
			}
			_, err = aliyunClient.RpcPost("Nlb", "2022-04-30", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete Nlb Server Group (%s): %s", item["ServerGroupName"].(string), err)
			}
			log.Printf("[INFO] Delete Nlb Server Group success: %s ", item["ServerGroupName"].(string))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil
}

func TestUnitAccAliCloudNlbServerGroup(t *testing.T) {
	dInit, _ := schema.InternalMap(ResourceServerGroup().Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(ResourceServerGroup().Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"resource_group_id": "CreateNlbServerGroupValue",
		"server_group_name": "CreateNlbServerGroupValue",
		"server_group_type": "CreateNlbServerGroupValue",
		"vpc_id":            "CreateNlbServerGroupValue",
		"scheduler":         "CreateNlbServerGroupValue",
		"protocol":          "CreateNlbServerGroupValue",
		"health_check": []map[string]interface{}{
			{
				"health_check_enabled":         true,
				"health_check_type":            "CreateNlbServerGroupValue",
				"health_check_connect_port":    0,
				"healthy_threshold":            2,
				"health_check_url":             "CreateNlbServerGroupValue",
				"health_check_domain":          "CreateNlbServerGroupValue",
				"unhealthy_threshold":          2,
				"health_check_connect_timeout": 5,
				"health_check_interval":        10,
				"http_check_method":            "CreateNlbServerGroupValue",
				"health_check_http_code":       []string{"CreateNlbServerGroupValue"},
			},
		},
		"connection_drain":           true,
		"connection_drain_timeout":   60,
		"address_ip_version":         "CreateNlbServerGroupValue",
		"ip_version_affinity_mode":   "CreateNlbServerGroupValue",
		"preserve_client_ip_enabled": true,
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
	rawClient, err := nlbTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}

	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"ServerGroups": []interface{}{
			map[string]interface{}{
				"RegionId":         "CreateNlbServerGroupValue",
				"ServerGroupId":    "CreateNlbServerGroupValue",
				"ServerGroupName":  "CreateNlbServerGroupValue",
				"ServerGroupType":  "CreateNlbServerGroupValue",
				"AddressIPVersion": "CreateNlbServerGroupValue",
				"VpcId":            "CreateNlbServerGroupValue",
				"Scheduler":        "CreateNlbServerGroupValue",
				"Protocol":         "CreateNlbServerGroupValue",
				"HealthCheck": map[string]interface{}{
					"HealthCheckEnabled":        true,
					"HealthCheckType":           "CreateNlbServerGroupValue",
					"HealthCheckConnectPort":    0,
					"HealthyThreshold":          2,
					"UnhealthyThreshold":        2,
					"HealthCheckConnectTimeout": 5,
					"HealthCheckInterval":       10,
					"HealthCheckDomain":         "CreateNlbServerGroupValue",
					"HealthCheckUrl":            "CreateNlbServerGroupValue",
					"HealthCheckHttpCode":       []string{"CreateNlbServerGroupValue"},
					"HttpCheckMethod":           "CreateNlbServerGroupValue",
					"HealthCheckHttpVersion":    "CreateNlbServerGroupValue",
				},
				"ConnectionDrainEnabled":  true,
				"ConnectionDrainTimeout":  60,
				"PreserveClientIpEnabled": true,
				"IpVersionAffinityMode":   "CreateNlbServerGroupValue",
				"ResourceGroupId":         "CreateNlbServerGroupValue",
				"ServerGroupStatus":       "Available",
				"ServerCount":             2,
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		"ServerGroupId": "CreateNlbServerGroupValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String(errorCode),
			Data:       tea.String(errorCode),
			Message:    tea.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_nlb_server_group", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewNlbClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("loadEndpoint error"),
			Data:       tea.String("loadEndpoint error"),
			Message:    tea.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceServerGroupCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateServerGroup" {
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
		err := resourceServerGroupCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(ResourceServerGroup().Schema).Data(dInit.State(), nil)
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
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewNlbClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("loadEndpoint error"),
			Data:       tea.String("loadEndpoint error"),
			Message:    tea.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceServerGroupUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"scheduler":                "UpdateNlbServerGroupValue",
		"connection_drain":         false,
		"connection_drain_timeout": 100,
		"health_check": []map[string]interface{}{
			{
				"health_check_enabled":         true,
				"health_check_type":            "UpdateNlbServerGroupValue",
				"health_check_connect_port":    0,
				"healthy_threshold":            2,
				"health_check_url":             "UpdateNlbServerGroupValue",
				"health_check_domain":          "UpdateNlbServerGroupValue",
				"unhealthy_threshold":          2,
				"health_check_connect_timeout": 5,
				"health_check_interval":        10,
				"http_check_method":            "UpdateNlbServerGroupValue",
				"health_check_http_code":       []string{"UpdateNlbServerGroupValue"},
			},
		},
	}
	diff, err := newInstanceDiff("alicloud_nlb_server_group", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceServerGroup().Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"ServerGroups": []interface{}{
			map[string]interface{}{
				"Scheduler":              "UpdateNlbServerGroupValue",
				"ConnectionDrainEnabled": false,
				"ConnectionDrainTimeout": 100,
				"HealthCheck": map[string]interface{}{
					"HealthCheckEnabled":        true,
					"HealthCheckType":           "UpdateNlbServerGroupValue",
					"HealthCheckConnectPort":    0,
					"HealthyThreshold":          2,
					"UnhealthyThreshold":        2,
					"HealthCheckConnectTimeout": 5,
					"HealthCheckInterval":       10,
					"HealthCheckDomain":         "UpdateNlbServerGroupValue",
					"HealthCheckUrl":            "UpdateNlbServerGroupValue",
					"HealthCheckHttpCode":       []string{"UpdateNlbServerGroupValue"},
					"HttpCheckMethod":           "UpdateNlbServerGroupValue",
					"HealthCheckHttpVersion":    "UpdateNlbServerGroupValue",
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateServerGroupAttribute" {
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
		err := resourceServerGroupUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(ResourceServerGroup().Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// ServerGroupName
	attributesDiff = map[string]interface{}{
		"server_group_name": "UpdateNlbServerGroupValue",
	}
	diff, err = newInstanceDiff("alicloud_nlb_server_group", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceServerGroup().Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"ServerGroups": []interface{}{
			map[string]interface{}{
				"ServerGroupName": "UpdateNlbServerGroupValue",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateServerGroupAttribute" {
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
		err := resourceServerGroupUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(ResourceServerGroup().Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// TagResources
	attributesDiff = map[string]interface{}{
		"tags": map[string]interface{}{
			"TagResourcesValue_1": "TagResourcesValue_1",
			"TagResourcesValue_2": "TagResourcesValue_2",
		},
	}
	diff, err = newInstanceDiff("alicloud_nlb_server_group", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceServerGroup().Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"ServerGroups": []interface{}{
			map[string]interface{}{
				"Tags": []interface{}{
					map[string]interface{}{
						"Key":   "TagResourcesValue_1",
						"Value": "TagResourcesValue_1",
					},
					map[string]interface{}{
						"Key":   "TagResourcesValue_2",
						"Value": "TagResourcesValue_2",
					},
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "TagResources" {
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
		err := resourceServerGroupUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(ResourceServerGroup().Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// UntagResources
	attributesDiff = map[string]interface{}{
		"tags": map[string]interface{}{
			"UntagResourcesValue3_1": "UnTagResourcesValue3_1",
			"UntagResourcesValue3_2": "UnTagResourcesValue3_2",
		},
	}
	diff, err = newInstanceDiff("alicloud_nlb_server_group", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceServerGroup().Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"ServerGroups": []interface{}{
			map[string]interface{}{
				"Tags": []interface{}{
					map[string]interface{}{
						"Key":   "UntagResourcesValue3_1",
						"Value": "UnTagResourcesValue3_1",
					},
					map[string]interface{}{
						"Key":   "UntagResourcesValue3_2",
						"Value": "UnTagResourcesValue3_2",
					},
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UntagResources" {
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
		err := resourceServerGroupUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(ResourceServerGroup().Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	diff, err = newInstanceDiff("alicloud_nlb_server_group", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceServerGroup().Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ListServerGroups" {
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
		err := resourceServerGroupRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewNlbClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("loadEndpoint error"),
			Data:       tea.String("loadEndpoint error"),
			Message:    tea.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceServerGroupDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_nlb_server_group", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(ResourceServerGroup().Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteServerGroup" {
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
			if *action == "ListServerGroups" {
				return notFoundResponseMock("{}")
			}
			return ReadMockResponse, nil
		})
		err := resourceServerGroupDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

// Test Nlb ServerGroup. >>> Resource test cases, automatically generated.
// Case 3734

func TestUnitNlbServerGroupHealthCheckHttpCodeDiffSuppressFunc(t *testing.T) {
	testCases := []struct {
		name     string
		old      string
		new      string
		expected bool
	}{
		{"ReorderOnly", "http_2xx,http_3xx", "http_3xx,http_2xx", true},
		{"ReorderDuplicates", "http_2xx,http_2xx,http_3xx", "http_3xx,http_2xx,http_2xx", true},
		{"MemberAdded", "http_2xx,http_3xx", "http_2xx,http_3xx,http_4xx", false},
		{"MemberRemoved", "http_2xx,http_3xx,http_4xx", "http_2xx,http_3xx", false},
		{"MemberReplaced", "http_2xx", "http_3xx", false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := nlbServerGroupHealthCheckHttpCodeDiffSuppressFunc("health_check.0.health_check_http_code.0", tc.old, tc.new, nil); got != tc.expected {
				t.Fatalf("case %s: suppressor = %v, want %v", tc.name, got, tc.expected)
			}
			diff, err := ResourceServerGroup().Diff(
				context.Background(),
				testNlbServerGroupHealthCheckHttpCodeState(tc.old),
				terraform.NewResourceConfigRaw(testNlbServerGroupHealthCheckHttpCodeConfig(tc.new)),
				nil)
			if err != nil {
				t.Fatalf("case %s: diff: %s", tc.name, err)
			}
			var elementDiffs bool
			if diff != nil {
				for k := range diff.Attributes {
					if strings.HasPrefix(k, "health_check.0.health_check_http_code.") {
						elementDiffs = true
						break
					}
				}
			}
			if elementDiffs == tc.expected {
				t.Fatalf("case %s: instance diff carries health_check_http_code changes = %v, want suppressed = %v", tc.name, elementDiffs, tc.expected)
			}
		})
	}
}

func testNlbServerGroupHealthCheckHttpCodeState(old string) *terraform.InstanceState {
	members := strings.Split(old, ",")
	attributes := map[string]string{
		"health_check.#":                          "1",
		"health_check.0.health_check_enabled":     "true",
		"health_check.0.health_check_type":        "HTTP",
		"health_check.0.health_check_http_code.#": fmt.Sprintf("%d", len(members)),
	}
	for i, member := range members {
		attributes[fmt.Sprintf("health_check.0.health_check_http_code.%d", i)] = member
	}
	return &terraform.InstanceState{ID: "ngp-unit", Attributes: attributes}
}

func testNlbServerGroupHealthCheckHttpCodeConfig(new string) map[string]interface{} {
	members := strings.Split(new, ",")
	values := make([]interface{}, len(members))
	for i, member := range members {
		values[i] = member
	}
	return map[string]interface{}{
		"health_check": []interface{}{
			map[string]interface{}{
				"health_check_enabled":   "true",
				"health_check_type":      "HTTP",
				"health_check_http_code": values,
			},
		},
	}
}

func TestUnitNlbServerGroupConnectionDrainTimeoutValidation(t *testing.T) {
	validate := ResourceServerGroup().Schema["connection_drain_timeout"].ValidateFunc
	if validate == nil {
		t.Fatal("connection_drain_timeout has no ValidateFunc")
	}
	for _, value := range []int{10, 900, 901, 3600} {
		_, errors := validate(value, "connection_drain_timeout")
		if len(errors) != 0 {
			t.Errorf("connection_drain_timeout value %d should be accepted, got: %v", value, errors)
		}
	}
	for _, value := range []int{9, 3601} {
		_, errors := validate(value, "connection_drain_timeout")
		if len(errors) == 0 {
			t.Errorf("connection_drain_timeout value %d should be rejected", value)
		}
	}
}

func TestUnitNlbServerGroupConnectionDrainTimeoutRequests(t *testing.T) {
	resourceSchema := ResourceServerGroup().Schema
	attributes := map[string]interface{}{
		"server_group_name":        "tf-testacc-timeout",
		"server_group_type":        "Instance",
		"vpc_id":                   "vpc-test",
		"protocol":                 "TCP",
		"connection_drain_timeout": 3600,
	}
	dInit, _ := schema.InternalMap(resourceSchema).Data(nil, nil)
	dInit.MarkNewResource()
	for key, value := range attributes {
		if err := dInit.Set(key, value); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}

	readTimeout := 3600
	var createRequest, updateRequest map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
		switch *action {
		case "CreateServerGroup":
			createRequest = body
			return map[string]interface{}{"ServerGroupId": "sg-test"}, nil
		case "UpdateServerGroupAttribute":
			updateRequest = body
			readTimeout = 901
			return map[string]interface{}{}, nil
		case "ListServerGroups":
			return map[string]interface{}{
				"ServerGroups": []interface{}{
					map[string]interface{}{
						"ServerGroupId":          "sg-test",
						"ServerGroupName":        "tf-testacc-timeout",
						"ServerGroupType":        "Instance",
						"VpcId":                  "vpc-test",
						"Protocol":               "TCP",
						"ServerGroupStatus":      "Available",
						"ConnectionDrainTimeout": readTimeout,
					},
				},
			}, nil
		default:
			return map[string]interface{}{}, nil
		}
	})
	defer patches.Reset()

	endpoints := &sync.Map{}
	endpoints.Store("nlb", "nlb.cn-hangzhou.aliyuncs.com")
	credentialConfig := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-ak").
		SetAccessKeySecret("unit-test-sk")
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		t.Fatalf("build credential: %v", err)
	}
	rawClient, err := tfclient.NewClient(&config.Config{
		Region:      config.Region("cn-hangzhou"),
		RegionId:    "cn-hangzhou",
		AccessKey:   "unit-test-ak",
		SecretKey:   "unit-test-sk",
		Protocol:    "HTTPS",
		AccountType: "Domestic",
		Endpoints:   endpoints,
		SignVersion: &sync.Map{},
		Credential:  credential,
	})
	if err != nil {
		t.Fatalf("build client: %v", err)
	}

	if err := resourceServerGroupCreate(dInit, rawClient); err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if createRequest == nil {
		t.Fatal("CreateServerGroup request was not captured")
	}
	if timeout, ok := createRequest["ConnectionDrainTimeout"].(int); !ok || timeout != 3600 {
		t.Fatalf("CreateServerGroup ConnectionDrainTimeout = %#v, want 3600", createRequest["ConnectionDrainTimeout"])
	}
	if got := dInit.Get("connection_drain_timeout"); got != 3600 {
		t.Fatalf("state connection_drain_timeout = %v, want 3600", got)
	}

	attributesDiff := map[string]interface{}{"connection_drain_timeout": 901}
	diff, err := newInstanceDiff("alicloud_nlb_server_group", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Fatalf("build diff: %v", err)
	}
	dUpdate, _ := schema.InternalMap(resourceSchema).Data(dInit.State(), diff)
	dUpdate.SetId("sg-test")
	if err := resourceServerGroupUpdate(dUpdate, rawClient); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updateRequest == nil {
		t.Fatal("UpdateServerGroupAttribute request was not captured")
	}
	if timeout, ok := updateRequest["ConnectionDrainTimeout"].(int); !ok || timeout != 901 {
		t.Fatalf("UpdateServerGroupAttribute ConnectionDrainTimeout = %#v, want 901", updateRequest["ConnectionDrainTimeout"])
	}
	if got := dUpdate.Get("connection_drain_timeout"); got != 901 {
		t.Fatalf("state connection_drain_timeout after update = %v, want 901", got)
	}

	readTimeout = 1800
	dRead, _ := schema.InternalMap(resourceSchema).Data(nil, nil)
	dRead.SetId("sg-test")
	if err := resourceServerGroupRead(dRead, rawClient); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if got := dRead.Get("connection_drain_timeout"); got != 1800 {
		t.Fatalf("read backfilled connection_drain_timeout = %v, want 1800", got)
	}
}

// Test Nlb ServerGroup. <<< Resource test cases, automatically generated.

// TestUnitNlbServerGroupValidateServerEntries covers the shared servers
// entry validation: the server_group_type and server_type linkage
// (formal review P1-01), the duplicate backend identity check (formal
// review P1-02), and the any_port_enabled and Optional+Computed member
// deferrals of the plan-time validation (formal review F-09), next to the
// per-entry checks the earlier steps of TestAccAliCloudNlbServerGroup_servers
// already exercise end to end.
func TestUnitNlbServerGroupValidateServerEntries(t *testing.T) {
	ipEntry := func(serverId, serverIp string, port int) map[string]interface{} {
		return map[string]interface{}{
			"server_id":   serverId,
			"server_type": "Ip",
			"server_ip":   serverIp,
			"port":        port,
		}
	}
	ecsEntry := func(serverId, serverIp string, port int) map[string]interface{} {
		return map[string]interface{}{
			"server_id":   serverId,
			"server_type": "Ecs",
			"server_ip":   serverIp,
			"port":        port,
		}
	}
	testCases := []struct {
		name           string
		groupType      string
		anyPortEnabled bool
		anyPortKnown   bool
		servers        []interface{}
		expectedError  string
	}{
		{
			name:      "IpGroupWithEcsEntry",
			groupType: "Ip",
			servers:   []interface{}{ecsEntry("i-test", "", 80)},
			// AddServersToServerGroup rejects the combination with 400
			// Mismatch.ServerType, and the update path would fail only
			// after the old backends are already removed.
			expectedError: `server_type must be "Ip" when server_group_type is "Ip", got "Ecs"`,
		},
		{
			name:      "InstanceGroupWithIpEntry",
			groupType: "Instance",
			servers:   []interface{}{ipEntry("172.16.0.1", "172.16.0.1", 80)},
			// The apply path maps an omitted group type to the API
			// default Instance, so the same rejection covers a group
			// created without server_group_type.
			expectedError: `server_type must be one of "Ecs", "Eni", "Eci" when server_group_type is "Instance", got "Ip"`,
		},
		{
			// server_group_type is unknown at plan time: the linkage is
			// skipped there and re-checked with the concrete value at
			// apply, so the entry must pass this call.
			name:    "UnknownGroupTypeSkipsLinkage",
			servers: []interface{}{ipEntry("172.16.0.1", "172.16.0.1", 80), ecsEntry("i-test", "", 80)},
		},
		{
			name:      "InstanceGroupWithEcsEniEci",
			groupType: "Instance",
			servers: []interface{}{
				ecsEntry("i-test", "", 80),
				map[string]interface{}{"server_id": "eni-test", "server_type": "Eni", "port": 80},
				map[string]interface{}{"server_id": "eci-test", "server_type": "Eci", "port": 8080},
			},
		},
		{
			name:      "IpGroupWithIpEntries",
			groupType: "Ip",
			servers: []interface{}{
				ipEntry("172.16.0.1", "172.16.0.1", 80),
				ipEntry("172.16.0.1", "172.16.0.1", 8080),
			},
		},
		{
			// The set hash includes weight and description while the API
			// identity does not, so the same backend declared twice with
			// different weight must be rejected before the batched add
			// fails with 400 DuplicatedParam.Server.
			name:      "DuplicateIpIdentityDifferentWeight",
			groupType: "Ip",
			servers: []interface{}{
				ipEntry("172.16.0.1", "172.16.0.1", 80),
				func() map[string]interface{} {
					entry := ipEntry("172.16.0.1", "172.16.0.1", 80)
					entry["weight"] = 50
					return entry
				}(),
			},
			expectedError: "servers.2: duplicate backend server",
		},
		{
			name:      "DuplicateIpIdentityDifferentDescription",
			groupType: "Ip",
			servers: []interface{}{
				ipEntry("172.16.0.1", "172.16.0.1", 80),
				func() map[string]interface{} {
					entry := ipEntry("172.16.0.1", "172.16.0.1", 80)
					entry["description"] = "tf-testacc-nlb-sg-duplicate"
					return entry
				}(),
			},
			expectedError: "servers.2: duplicate backend server",
		},
		{
			// The API derives server_ip from server_id for Ecs/Eni/Eci
			// backends, so an entry that declares the server_ip and one
			// that leaves it unset still resolve to the same backend.
			name:      "DuplicateEcsIdentityWithAndWithoutServerIp",
			groupType: "Instance",
			servers: []interface{}{
				ecsEntry("i-test", "", 80),
				ecsEntry("i-test", "172.16.0.9", 80),
			},
			expectedError: "servers.2: duplicate backend server",
		},
		{
			// The linkage check runs before the duplicate check reports the
			// entry, and the mismatch is the failure that would empty the
			// group, so it wins.
			name:      "MismatchReportedBeforeDuplicate",
			groupType: "Ip",
			servers: []interface{}{
				ecsEntry("i-test", "", 80),
				ecsEntry("i-test", "", 80),
			},
			expectedError: `server_type must be "Ip" when server_group_type is "Ip", got "Ecs"`,
		},
		{
			// A zero port on a group that does not enable all-port
			// forwarding is rejected before any API call, at plan time by
			// the CustomizeDiff and again at apply time.
			name:           "KnownAnyPortDisabledWithZeroPort",
			groupType:      "Instance",
			anyPortEnabled: false,
			anyPortKnown:   true,
			servers:        []interface{}{ecsEntry("i-test", "", 0)},
			expectedError:  "port must be 1 to 65535 unless any_port_enabled is true",
		},
		{
			// The same entry with an unset any_port_enabled: an unknown
			// value must not fold to false and reject a configuration whose
			// port is only resolved at apply time (formal review F-09).
			name:         "UnknownAnyPortWithOmittedPort",
			groupType:    "Instance",
			anyPortKnown: false,
			servers: []interface{}{
				map[string]interface{}{"server_id": "i-test", "server_type": "Ecs"},
			},
		},
		{
			// An Optional+Computed port the configuration leaves unset: the
			// plan value is the state value on update or the API default on
			// create, not 0, so the port checks defer to the apply-time
			// validation even when any_port_enabled is already known.
			name:           "OmittedPortDefersToApply",
			groupType:      "Instance",
			anyPortEnabled: false,
			anyPortKnown:   true,
			servers: []interface{}{
				map[string]interface{}{"server_id": "i-test", "server_type": "Ecs"},
			},
		},
		{
			// An all-port group must not carry backend ports, not even the
			// zero value: the request list always sends Port, and a
			// non-zero port conflicts with the frontend-request forwarding.
			name:           "KnownAnyPortEnabledWithPort",
			groupType:      "Instance",
			anyPortEnabled: true,
			anyPortKnown:   true,
			servers:        []interface{}{ecsEntry("i-test", "", 80)},
			expectedError:  "port must be 0 or omitted when any_port_enabled is true",
		},
		{
			// The all-port linkage also defers an omitted port to apply: a
			// port the configuration leaves unset is not 0 at plan time.
			name:           "KnownAnyPortEnabledWithOmittedPort",
			groupType:      "Instance",
			anyPortEnabled: true,
			anyPortKnown:   true,
			servers: []interface{}{
				map[string]interface{}{"server_id": "i-test", "server_type": "Ecs"},
			},
		},
		{
			// An Ip entry whose server_ip is unset defers the required check
			// to the apply-time validation; an explicitly empty server_ip is
			// a genuinely invalid entry and fails here.
			name:      "IpEntryWithOmittedServerIpDefersToApply",
			groupType: "Ip",
			servers: []interface{}{
				map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip"},
			},
		},
		{
			name:      "IpEntryWithEmptyServerIpFails",
			groupType: "Ip",
			servers: []interface{}{
				map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": ""},
			},
			expectedError: "server_ip is required when server_type is Ip",
		},
		{
			// The apply path reads the entries through the SDK, so every
			// member is present; the omitted-member maps above must exercise
			// the same outcome once the members resolve, here to the values
			// a create with all-port forwarding ends up sending.
			name:           "ApplyPathWithResolvedAllPortEntry",
			groupType:      "Instance",
			anyPortEnabled: true,
			anyPortKnown:   true,
			servers: []interface{}{
				map[string]interface{}{"server_id": "i-test", "server_type": "Ecs", "server_ip": "172.16.0.9", "port": 0},
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := nlbServerGroupValidateServerEntries(tc.groupType, tc.anyPortEnabled, tc.anyPortKnown, tc.servers)
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected error: %s", tc.name, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("case %s: no error, want %q", tc.name, tc.expectedError)
			}
			if !strings.Contains(err.Error(), tc.expectedError) {
				t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
			}
		})
	}
}

// TestUnitNlbServerGroupServersHash covers the servers set element hash
// (formal review F-08): two Ip entries that differ only in server_ip are
// two distinct backends on the API side, so the hash must keep them apart —
// with server_ip excluded the set silently dropped one of them. At the same
// time an Ecs/Eni/Eci entry keeps hashing the same before and after Read
// fills the derived server_ip into the state, so the entry is not rebuilt
// (remove+add) on every apply (the F-03 regression the conditional member
// must not reintroduce).
func TestUnitNlbServerGroupServersHash(t *testing.T) {
	ipEntry := func(serverIp string, weight interface{}) map[string]interface{} {
		return map[string]interface{}{
			"server_id":   "172.16.0.1",
			"server_type": "Ip",
			"server_ip":   serverIp,
			"port":        80,
			"weight":      weight,
		}
	}
	ecsEntry := func(serverIp interface{}, weight interface{}) map[string]interface{} {
		return map[string]interface{}{
			"server_id":   "i-test",
			"server_type": "Ecs",
			"server_ip":   serverIp,
			"port":        80,
			"weight":      weight,
		}
	}
	testCases := []struct {
		name   string
		first  map[string]interface{}
		second map[string]interface{}
		same   bool
	}{
		{
			// The API identity of a backend is the
			// ServerId/ServerType/ServerIp/Port tuple, so the cloud accepts
			// both entries; the hash must keep both in the set.
			name:   "IpEntriesDifferingOnlyInServerIp",
			first:  ipEntry("172.16.0.1", 100),
			second: ipEntry("172.16.0.9", 100),
		},
		{
			// The configuration side leaves server_ip unset while Read
			// fills the value the API derived from server_id; the hash must
			// stay equal so the entry is not rebuilt on every apply.
			name:   "EcsEntryBeforeAndAfterReadFillsServerIp",
			first:  ecsEntry(nil, 100),
			second: ecsEntry("172.16.0.5", 100),
			same:   true,
		},
		{
			// An explicit empty and a missing member both normalize to the
			// zero value.
			name:   "EcsEntryEmptyAndMissingServerIp",
			first:  ecsEntry("", 100),
			second: ecsEntry(nil, 100),
			same:   true,
		},
		{
			name:   "IpEntryIdentical",
			first:  ipEntry("172.16.0.1", 100),
			second: ipEntry("172.16.0.1", 100),
			same:   true,
		},
		{
			// Weight stays in the hash: the in-place update path depends on
			// the change being visible in the set difference.
			name:   "IpEntryWeightChange",
			first:  ipEntry("172.16.0.1", 100),
			second: ipEntry("172.16.0.1", 50),
		},
		{
			name:  "IpEntryPortChange",
			first: ipEntry("172.16.0.1", 100),
			second: func() map[string]interface{} {
				entry := ipEntry("172.16.0.1", 100)
				entry["port"] = 8080
				return entry
			}(),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			first := nlbServerGroupServersHash(tc.first)
			second := nlbServerGroupServersHash(tc.second)
			if (first == second) != tc.same {
				t.Fatalf("case %s: hash(first) = %d, hash(second) = %d, want same = %v", tc.name, first, second, tc.same)
			}
		})
	}
}

// testNlbServerGroupWrapperData builds the minimal ResourceData the servers
// write wrappers wait on the JobId with: only d.Id() takes part in the job
// wait, as the error context of the GetJobStatus call.
func testNlbServerGroupWrapperData(t *testing.T) *schema.ResourceData {
	t.Helper()
	d, err := schema.InternalMap(ResourceServerGroup().Schema).Data(nil, nil)
	if err != nil {
		t.Fatalf("wrapper resource data: %s", err)
	}
	d.SetId("sgp-unit")
	return d
}

// TestUnitNlbServerGroupRemoveServers covers the mixed-batch fallback of
// the servers removal (formal review F-07): RemoveServersFromServerGroup
// pre-validates the whole batch and rejects it with
// ResourceNotFound.BackendServer when any member is already absent,
// removing none of them. The whole-batch 404 must not be treated as success
// — the members that still exist keep being removed one per call, and only
// the member that is already gone converges as success. Any other error,
// including the group-level ResourceNotFound, still fails the apply.
func TestUnitNlbServerGroupRemoveServers(t *testing.T) {
	testServers := func() []interface{} {
		return []interface{}{
			map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 80, "weight": 100},
			map[string]interface{}{"server_id": "172.16.0.2", "server_type": "Ip", "server_ip": "172.16.0.2", "port": 80, "weight": 100},
		}
	}
	backendServerNotFound := func() (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("ResourceNotFound.BackendServer"),
			Data:       tea.String("ResourceNotFound.BackendServer"),
			Message:    tea.String("ResourceNotFound.BackendServer"),
			StatusCode: tea.Int(404),
		}
	}
	removedServerIds := func(body map[string]interface{}) []string {
		var ids []string
		for _, item := range body["Servers"].([]interface{}) {
			ids = append(ids, item.(map[string]interface{})["ServerId"].(string))
		}
		return ids
	}
	testCases := []struct {
		name          string
		servers       []interface{}
		rpcBehavior   func(call, serversInCall int) (map[string]interface{}, error)
		expectedError string
		expectRemoved []string
	}{
		{
			// The batch is rejected whole (one member already gone), and
			// the fallback removes the member that still exists.
			name:    "BatchNotFoundFallsBackPerServer",
			servers: testServers(),
			rpcBehavior: func(call, serversInCall int) (map[string]interface{}, error) {
				if serversInCall > 1 {
					return backendServerNotFound()
				}
				if serversInCall == 1 {
					return nil, nil
				}
				return nil, fmt.Errorf("unexpected call shape")
			},
			expectRemoved: []string{"172.16.0.1", "172.16.0.2"},
		},
		{
			// A single-member batch rejected with 404 only means that
			// member is already gone: the apply converges as success.
			name:    "SingleMemberNotFoundIsSuccess",
			servers: []interface{}{testServers()[0]},
			rpcBehavior: func(call, serversInCall int) (map[string]interface{}, error) {
				return backendServerNotFound()
			},
		},
		{
			// The fallback surfaces a real failure of one member instead of
			// swallowing it.
			name:    "BatchNotFoundThenMemberFails",
			servers: testServers(),
			rpcBehavior: func(call, serversInCall int) (map[string]interface{}, error) {
				if serversInCall > 1 {
					return backendServerNotFound()
				}
				if call == 1 {
					return nil, nil
				}
				return nil, &tea.SDKError{
					Code:       tea.String("NonRetryableError"),
					Data:       tea.String("NonRetryableError"),
					Message:    tea.String("NonRetryableError"),
					StatusCode: tea.Int(400),
				}
			},
			expectedError: "RemoveServersFromServerGroup",
		},
		{
			// The group-level ResourceNotFound.serverGroup is a different
			// failure: the remaining backends stay unmanaged, so the apply
			// fails fast and no per-server fallback runs.
			name:    "GroupNotFoundStillFails",
			servers: testServers(),
			rpcBehavior: func(call, serversInCall int) (map[string]interface{}, error) {
				return nil, &tea.SDKError{
					Code:       tea.String("ResourceNotFound.serverGroup"),
					Data:       tea.String("ResourceNotFound.serverGroup"),
					Message:    tea.String("ResourceNotFound.serverGroup"),
					StatusCode: tea.Int(404),
				}
			},
			expectedError: "RemoveServersFromServerGroup",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			var removed []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, product string, version string, action string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
				if action != "RemoveServersFromServerGroup" {
					return nil, fmt.Errorf("unexpected action %s", action)
				}
				calls++
				serversInCall := len(body["Servers"].([]interface{}))
				if serversInCall == 1 {
					removed = append(removed, removedServerIds(body)...)
				}
				return tc.rpcBehavior(calls, serversInCall)
			})
			defer patches.Reset()
			err := nlbServerGroupRemoveServers(testNlbServerGroupWrapperData(t), &tfclient.AliyunClient{RegionId: "cn-hangzhou"}, "sgp-unit", tc.servers, 10*time.Second)
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected error: %s", tc.name, err)
				}
			} else {
				if err == nil {
					t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
				}
			}
			if tc.expectRemoved != nil && !reflect.DeepEqual(removed, tc.expectRemoved) {
				t.Fatalf("case %s: removed = %v, want %v", tc.name, removed, tc.expectRemoved)
			}
			if tc.name == "GroupNotFoundStillFails" && calls > 1 {
				t.Fatalf("case %s: per-server fallback ran (%d calls) after a group-level 404", tc.name, calls)
			}
		})
	}
}

// TestUnitNlbServerGroupAddServers covers the DuplicatedParam.Server
// fallback of the add path (formal review F-12): an out-of-band backend that
// the state never listed rejects the batched add, and the per-member fallback
// adds the genuinely new members while adopting the duplicated one through
// the in-place attribute update instead of failing the apply forever.
func TestUnitNlbServerGroupAddServers(t *testing.T) {
	testServers := func() []interface{} {
		return []interface{}{
			map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 80, "weight": 100},
			map[string]interface{}{"server_id": "172.16.0.2", "server_type": "Ip", "server_ip": "172.16.0.2", "port": 80, "weight": 100},
		}
	}
	duplicatedServer := func() (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("DuplicatedParam.Server"),
			Data:       tea.String("DuplicatedParam.Server"),
			Message:    tea.String("DuplicatedParam.Server"),
			StatusCode: tea.Int(400),
		}
	}
	nonRetryable := func() (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("NonRetryableError"),
			Data:       tea.String("NonRetryableError"),
			Message:    tea.String("NonRetryableError"),
			StatusCode: tea.Int(400),
		}
	}
	testCases := []struct {
		name          string
		servers       []interface{}
		rpcBehavior   func(action string, ids []string) (map[string]interface{}, error)
		expectedCalls []string
		expectedError string
	}{
		{
			// The batch is rejected whole (one member exists out-of-band);
			// the fallback adds the genuinely new member and adopts the
			// duplicated one through the attribute update.
			name:    "BatchDuplicatedFallsBackPerServer",
			servers: testServers(),
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				switch action {
				case "AddServersToServerGroup":
					if len(ids) > 1 {
						return duplicatedServer()
					}
					if ids[0] == "172.16.0.1" {
						return duplicatedServer()
					}
					return map[string]interface{}{}, nil
				case "UpdateServerGroupServersAttribute":
					return map[string]interface{}{}, nil
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			},
			expectedCalls: []string{
				"AddServersToServerGroup(172.16.0.1,172.16.0.2)",
				"AddServersToServerGroup(172.16.0.1)",
				"UpdateServerGroupServersAttribute(172.16.0.1)",
				"AddServersToServerGroup(172.16.0.2)",
			},
		},
		{
			// A single-member batch that duplicates is adopted by the update
			// without any batch round-trip.
			name:    "SingleMemberDuplicatedAdoptedByUpdate",
			servers: []interface{}{testServers()[0]},
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				if action == "UpdateServerGroupServersAttribute" {
					return map[string]interface{}{}, nil
				}
				return duplicatedServer()
			},
			expectedCalls: []string{
				"AddServersToServerGroup(172.16.0.1)",
				"UpdateServerGroupServersAttribute(172.16.0.1)",
			},
		},
		{
			// The fallback surfaces a real failure of one member instead of
			// swallowing it.
			name:    "BatchDuplicatedThenMemberFails",
			servers: testServers(),
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				if len(ids) > 1 {
					return duplicatedServer()
				}
				return nonRetryable()
			},
			expectedCalls: []string{
				"AddServersToServerGroup(172.16.0.1,172.16.0.2)",
				"AddServersToServerGroup(172.16.0.1)",
			},
			expectedError: "AddServersToServerGroup",
		},
		{
			// A failure that is not the duplication code never triggers the
			// per-member fallback.
			name:    "BatchFailsNonDuplicated",
			servers: testServers(),
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				return nonRetryable()
			},
			expectedCalls: []string{
				"AddServersToServerGroup(172.16.0.1,172.16.0.2)",
			},
			expectedError: "AddServersToServerGroup",
		},
		{
			// A member the update cannot adopt fails the apply with the
			// update action, not with the raw duplication error.
			name:    "BatchDuplicatedThenUpdateFails",
			servers: testServers(),
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				if action == "UpdateServerGroupServersAttribute" {
					return nonRetryable()
				}
				return duplicatedServer()
			},
			expectedCalls: []string{
				"AddServersToServerGroup(172.16.0.1,172.16.0.2)",
				"AddServersToServerGroup(172.16.0.1)",
				"UpdateServerGroupServersAttribute(172.16.0.1)",
			},
			expectedError: "UpdateServerGroupServersAttribute",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
				var ids []string
				for _, item := range body["Servers"].([]interface{}) {
					ids = append(ids, item.(map[string]interface{})["ServerId"].(string))
				}
				calls = append(calls, fmt.Sprintf("%s(%s)", action, strings.Join(ids, ",")))
				return tc.rpcBehavior(action, ids)
			})
			defer patches.Reset()
			err := nlbServerGroupAddServers(testNlbServerGroupWrapperData(t), &tfclient.AliyunClient{RegionId: "cn-hangzhou"}, "sgp-unit", tc.servers, 10*time.Second)
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected error: %s", tc.name, err)
				}
			} else {
				if err == nil {
					t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
				}
			}
			if !reflect.DeepEqual(calls, tc.expectedCalls) {
				t.Fatalf("case %s: calls = %v, want %v", tc.name, calls, tc.expectedCalls)
			}
		})
	}
}

// TestUnitNlbServerGroupUpdateServers covers the ResourceNotFound.BackendServer
// fallback of the update path (formal review F-18): a backend deleted
// out-of-band after the plan paired it rejects the batched attribute update,
// and the per-member fallback updates the members that still exist while
// re-creating the absent one, so the whole attribute change lands.
func TestUnitNlbServerGroupUpdateServers(t *testing.T) {
	testServers := func() []interface{} {
		return []interface{}{
			map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 80, "weight": 100},
			map[string]interface{}{"server_id": "172.16.0.2", "server_type": "Ip", "server_ip": "172.16.0.2", "port": 80, "weight": 100},
		}
	}
	backendServerNotFound := func() (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("ResourceNotFound.BackendServer"),
			Data:       tea.String("ResourceNotFound.BackendServer"),
			Message:    tea.String("ResourceNotFound.BackendServer"),
			StatusCode: tea.Int(404),
		}
	}
	nonRetryable := func() (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("NonRetryableError"),
			Data:       tea.String("NonRetryableError"),
			Message:    tea.String("NonRetryableError"),
			StatusCode: tea.Int(400),
		}
	}
	testCases := []struct {
		name          string
		servers       []interface{}
		rpcBehavior   func(action string, ids []string) (map[string]interface{}, error)
		expectedCalls []string
		expectedError string
	}{
		{
			// The batch is rejected whole (one member is already absent);
			// the fallback updates the member that still exists and
			// re-creates the absent one with the configured attributes.
			name:    "BatchNotFoundFallsBackPerServer",
			servers: testServers(),
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				switch action {
				case "UpdateServerGroupServersAttribute":
					if len(ids) > 1 || ids[0] == "172.16.0.2" {
						return backendServerNotFound()
					}
					return map[string]interface{}{}, nil
				case "AddServersToServerGroup":
					return map[string]interface{}{}, nil
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			},
			expectedCalls: []string{
				"UpdateServerGroupServersAttribute(172.16.0.1,172.16.0.2)",
				"UpdateServerGroupServersAttribute(172.16.0.1)",
				"UpdateServerGroupServersAttribute(172.16.0.2)",
				"AddServersToServerGroup(172.16.0.2)",
			},
		},
		{
			// A single-member batch whose member is absent is re-created by
			// the add call without any batch round-trip.
			name:    "SingleMemberNotFoundRecreatedByAdd",
			servers: []interface{}{testServers()[1]},
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				if action == "AddServersToServerGroup" {
					return map[string]interface{}{}, nil
				}
				return backendServerNotFound()
			},
			expectedCalls: []string{
				"UpdateServerGroupServersAttribute(172.16.0.2)",
				"AddServersToServerGroup(172.16.0.2)",
			},
		},
		{
			// The fallback surfaces a real failure of one member instead of
			// swallowing it.
			name:    "BatchNotFoundThenMemberFails",
			servers: testServers(),
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				if len(ids) > 1 {
					return backendServerNotFound()
				}
				return nonRetryable()
			},
			expectedCalls: []string{
				"UpdateServerGroupServersAttribute(172.16.0.1,172.16.0.2)",
				"UpdateServerGroupServersAttribute(172.16.0.1)",
			},
			expectedError: "UpdateServerGroupServersAttribute",
		},
		{
			// A failure that is not the not-found code never triggers the
			// per-member fallback.
			name:    "BatchFailsNonNotFound",
			servers: testServers(),
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				return nonRetryable()
			},
			expectedCalls: []string{
				"UpdateServerGroupServersAttribute(172.16.0.1,172.16.0.2)",
			},
			expectedError: "UpdateServerGroupServersAttribute",
		},
		{
			// A member the add cannot re-create fails the apply with the add
			// action, not with the raw not-found error.
			name:    "BatchNotFoundThenAddFails",
			servers: testServers(),
			rpcBehavior: func(action string, ids []string) (map[string]interface{}, error) {
				if action == "AddServersToServerGroup" {
					return nonRetryable()
				}
				return backendServerNotFound()
			},
			expectedCalls: []string{
				"UpdateServerGroupServersAttribute(172.16.0.1,172.16.0.2)",
				"UpdateServerGroupServersAttribute(172.16.0.1)",
				"AddServersToServerGroup(172.16.0.1)",
			},
			expectedError: "AddServersToServerGroup",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
				var ids []string
				for _, item := range body["Servers"].([]interface{}) {
					ids = append(ids, item.(map[string]interface{})["ServerId"].(string))
				}
				calls = append(calls, fmt.Sprintf("%s(%s)", action, strings.Join(ids, ",")))
				return tc.rpcBehavior(action, ids)
			})
			defer patches.Reset()
			err := nlbServerGroupUpdateServers(testNlbServerGroupWrapperData(t), &tfclient.AliyunClient{RegionId: "cn-hangzhou"}, "sgp-unit", tc.servers, 10*time.Second)
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected error: %s", tc.name, err)
				}
			} else {
				if err == nil {
					t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
				}
			}
			if !reflect.DeepEqual(calls, tc.expectedCalls) {
				t.Fatalf("case %s: calls = %v, want %v", tc.name, calls, tc.expectedCalls)
			}
		})
	}
}

func testNlbServerGroupRawType() cty.Type {
	return ResourceServerGroup().CoreConfigSchema().ImpliedType()
}

// testNlbServerGroupRawConfig builds a raw configuration with every
// attribute at null except the required members and the overrides; the
// CustomizeDiff reads this exact shape, so null members reproduce the
// plan-time omission semantics instead of the folded zero values of the
// apply-time maps.
func testNlbServerGroupRawConfig(values map[string]cty.Value) cty.Value {
	attrs := map[string]cty.Value{}
	for name, attrType := range testNlbServerGroupRawType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["server_group_name"] = cty.StringVal("tf-unit")
	attrs["vpc_id"] = cty.StringVal("vpc-unit")
	attrs["server_group_type"] = cty.StringVal("Instance")
	for name, value := range values {
		attrs[name] = value
	}
	return cty.ObjectVal(attrs)
}

func testNlbServerGroupServersType() cty.Type {
	return testNlbServerGroupRawType().AttributeTypes()["servers"]
}

// testNlbServerGroupServerEntry builds one servers entry with every
// member at null except the overrides, so a null port or server_ip is the
// omitted member the plan-time validation defers on.
func testNlbServerGroupServerEntry(values map[string]cty.Value) cty.Value {
	attrs := map[string]cty.Value{}
	for name, attrType := range testNlbServerGroupServersType().ElementType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range values {
		attrs[name] = value
	}
	return cty.ObjectVal(attrs)
}

// TestUnitNlbServerGroupServersPlanValidation covers the plan half of the
// servers entry validation (formal review F-09): the CustomizeDiff runs
// through the real ResourceServerGroup Diff with a cty raw configuration
// (the recipe the SLB listener validation tests use) instead of a
// hand-built ResourceDiff, so the deferral of the unknown and the
// Optional+Computed members is exercised with the values the SDK actually
// delivers. Each case also runs the plain field validation: it must stay
// clean, the cross-field rejection the review reproduced is only the
// CustomizeDiff's business. The two known-value rejections double as
// sentinels — they fail if the raw configuration stops reaching the
// CustomizeDiff.
func TestUnitNlbServerGroupServersPlanValidation(t *testing.T) {
	r := ResourceServerGroup()
	ecsEntry := func(port cty.Value) cty.Value {
		return testNlbServerGroupServerEntry(map[string]cty.Value{
			"server_id":   cty.StringVal("i-test"),
			"server_type": cty.StringVal("Ecs"),
			"port":        port,
		})
	}
	ipEntry := func(serverIp, port cty.Value) cty.Value {
		return testNlbServerGroupServerEntry(map[string]cty.Value{
			"server_id":   cty.StringVal("172.16.0.1"),
			"server_type": cty.StringVal("Ip"),
			"server_ip":   serverIp,
			"port":        port,
		})
	}
	planDiff := func(t *testing.T, raw cty.Value, state *terraform.InstanceState) error {
		t.Helper()
		config := terraform.NewResourceConfigShimmed(raw, r.CoreConfigSchema())
		if diags := r.Validate(config); diags.HasError() {
			t.Fatalf("field validation must stay clean, got %v", diags)
		}
		_, err := r.Diff(context.Background(), state, config, nil)
		return err
	}
	updateState := func(anyPortEnabled string) *terraform.InstanceState {
		return &terraform.InstanceState{
			ID: "sgp-unit",
			Attributes: map[string]string{
				"id":                "sgp-unit",
				"server_group_name": "tf-unit",
				"vpc_id":            "vpc-unit",
				"server_group_type": "Instance",
				"any_port_enabled":  anyPortEnabled,
				"servers.#":         "0",
			},
		}
	}
	// updateStateWithServers extends updateState with servers entries the
	// state carries: the F-02 repro needs backends that differ only in their
	// state ports, which the flatmap state expresses as set elements keyed by
	// the set hash.
	updateStateWithServers := func(anyPortEnabled string, servers ...map[string]interface{}) *terraform.InstanceState {
		state := updateState(anyPortEnabled)
		state.Attributes["servers.#"] = fmt.Sprint(len(servers))
		for _, server := range servers {
			prefix := fmt.Sprintf("servers.%d", nlbServerGroupServersHash(server))
			for member, value := range server {
				state.Attributes[fmt.Sprintf("%s.%s", prefix, member)] = fmt.Sprint(value)
			}
		}
		return state
	}
	ecsEntryWeighted := func(port, weight int) cty.Value {
		return testNlbServerGroupServerEntry(map[string]cty.Value{
			"server_id":   cty.StringVal("i-test"),
			"server_type": cty.StringVal("Ecs"),
			"port":        cty.NumberIntVal(int64(port)),
			"weight":      cty.NumberIntVal(int64(weight)),
		})
	}
	serversSet := func(entries ...cty.Value) cty.Value {
		return cty.SetVal(entries)
	}
	testCases := []struct {
		name          string
		raw           cty.Value
		state         *terraform.InstanceState
		expectedError string
	}{
		{
			// The F-09 repro: any_port_enabled is (known after apply), the
			// entries declare the all-port form (port 0 or omitted). The
			// unknown flag must not fold to false and fail the plan.
			name: "UnknownAnyPortWithZeroPortPassesPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.UnknownVal(cty.Bool),
				"servers":          serversSet(ecsEntry(cty.NumberIntVal(0))),
			}),
			state: &terraform.InstanceState{},
		},
		{
			name: "UnknownAnyPortWithOmittedPortPassesPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.UnknownVal(cty.Bool),
				"servers":          serversSet(ecsEntry(cty.NullVal(cty.Number))),
			}),
			state: &terraform.InstanceState{},
		},
		{
			// The server_ip of an Ip entry is Optional+Computed as well: an
			// omitted member is the state or API value, not an empty one.
			name: "UnknownAnyPortWithIpEntryOmittedServerIpPassesPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"server_group_type": cty.StringVal("Ip"),
				"any_port_enabled":  cty.UnknownVal(cty.Bool),
				"servers":           serversSet(ipEntry(cty.NullVal(cty.String), cty.NullVal(cty.Number))),
			}),
			state: &terraform.InstanceState{},
		},
		{
			// A set Terraform has not resolved as a whole: the entries are
			// validated at apply time with the final values.
			name: "UnknownServersSetPassesPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.False,
				"servers":          cty.UnknownVal(testNlbServerGroupServersType()),
			}),
			state: &terraform.InstanceState{},
		},
		{
			name: "UndeclaredServersPassesPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.False,
			}),
			state: &terraform.InstanceState{},
		},
		{
			// A known-disabled group with an omitted port: the omitted
			// member defers to the apply-time validation instead of being
			// read as port 0.
			name: "KnownDisabledAnyPortWithOmittedPortPassesPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.False,
				"servers":          serversSet(ecsEntry(cty.NullVal(cty.Number))),
			}),
			state: &terraform.InstanceState{},
		},
		{
			// Sentinel: a genuinely invalid entry still fails the plan.
			name: "KnownDisabledAnyPortWithZeroPortFailsPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.False,
				"servers":          serversSet(ecsEntry(cty.NumberIntVal(0))),
			}),
			state:         &terraform.InstanceState{},
			expectedError: "port must be 1 to 65535 unless any_port_enabled is true",
		},
		{
			name: "KnownEnabledAnyPortWithPortFailsPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.True,
				"servers":          serversSet(ecsEntry(cty.NumberIntVal(80))),
			}),
			state:         &terraform.InstanceState{},
			expectedError: "port must be 0 or omitted when any_port_enabled is true",
		},
		{
			// The F-06 repro: an update whose any_port_enabled is unknown at
			// plan time must not fold into the zero value. Unknown is not
			// null, so the state fallback of the omitted form does not apply
			// and the port linkage defers to the apply-time validation
			// instead of rejecting the port-0 entry of a legal all-port
			// configuration whose state already carries true.
			name: "UpdateUnknownAnyPortWithZeroPortPassesPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.UnknownVal(cty.Bool),
				"servers":          serversSet(ecsEntry(cty.NumberIntVal(0))),
			}),
			state: updateState("true"),
		},
		{
			// Same deferral with a disabled state: the unknown value must not
			// inherit the state value either — only the omitted (null) form
			// does — so a genuinely resolved rejection at apply time is the
			// first answer, not a plan-time zero-value fold.
			name: "UpdateUnknownAnyPortDefersEvenWithDisabledState",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.UnknownVal(cty.Bool),
				"servers":          serversSet(ecsEntry(cty.NumberIntVal(0))),
			}),
			state: updateState("false"),
		},
		{
			// An update that omits any_port_enabled keeps the state value:
			// the plan resolves it from the state and runs the checks.
			name: "UpdateOmittedAnyPortAndPortInheritsAllPortState",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.NullVal(cty.Bool),
				"servers":          serversSet(ecsEntry(cty.NullVal(cty.Number))),
			}),
			state: updateState("true"),
		},
		{
			// Same fallback with a disabled state: a declared port 0 is a
			// real rejection the plan must keep raising.
			name: "UpdateOmittedAnyPortInheritsDisabledState",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.NullVal(cty.Bool),
				"servers":          serversSet(ecsEntry(cty.NumberIntVal(0))),
			}),
			state:         updateState("false"),
			expectedError: "port must be 1 to 65535 unless any_port_enabled is true",
		},
		{
			// The F-02 repro: the state carries two backends of the same
			// server that differ only in their inherited ports (80 and 81,
			// kept apart by weight in the set hash), and the update removes
			// the port from both entries. The plan-time duplicate check must
			// not fold the omitted Optional+Computed ports into 0 and reject
			// the plan; the identity check of such entries defers to the
			// apply-time validation, which sees the resolved ports.
			name: "OmittedPortsOfDistinctStateBackendsPassPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.NullVal(cty.Bool),
				"servers": serversSet(
					testNlbServerGroupServerEntry(map[string]cty.Value{
						"server_id":   cty.StringVal("i-test"),
						"server_type": cty.StringVal("Ecs"),
						"weight":      cty.NumberIntVal(100),
					}),
					testNlbServerGroupServerEntry(map[string]cty.Value{
						"server_id":   cty.StringVal("i-test"),
						"server_type": cty.StringVal("Ecs"),
						"weight":      cty.NumberIntVal(50),
					}),
				),
			}),
			state: updateStateWithServers("false",
				map[string]interface{}{"server_id": "i-test", "server_type": "Ecs", "port": 80, "weight": 100},
				map[string]interface{}{"server_id": "i-test", "server_type": "Ecs", "port": 81, "weight": 50},
			),
		},
		{
			// Sentinel: the deferral must not weaken the plan-time check for
			// entries whose port is declared — two identical backends still
			// fail the plan before any API call.
			name: "DeclaredDuplicatePortStillFailsPlan",
			raw: testNlbServerGroupRawConfig(map[string]cty.Value{
				"any_port_enabled": cty.False,
				"servers": serversSet(
					ecsEntryWeighted(80, 100),
					ecsEntryWeighted(80, 50),
				),
			}),
			state:         &terraform.InstanceState{},
			expectedError: "duplicate backend server",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.state != nil {
				tc.state.RawConfig = tc.raw
			}
			err := planDiff(t, tc.raw, tc.state)
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected plan error: %s", tc.name, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("case %s: no plan error, want it to contain %q", tc.name, tc.expectedError)
			}
			if !strings.Contains(err.Error(), tc.expectedError) {
				t.Fatalf("case %s: plan error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
			}
		})
	}
}

// TestUnitNlbServerGroupServersListPagination covers the pagination
// contract of DescribeNlbServerGroupServers (formal review F-20): the
// normal terminations stay silent, while a malformed Servers value or a
// terminating page that contradicts the TotalCount of the response fails
// the read instead of silently returning a truncated list.
func TestUnitNlbServerGroupServersListPagination(t *testing.T) {
	server := func(id string) map[string]interface{} {
		return map[string]interface{}{"ServerId": id, "ServerType": "Ip", "ServerIp": id, "Port": 80}
	}
	serverList := func(ids ...string) []interface{} {
		values := make([]interface{}, len(ids))
		for i, id := range ids {
			values[i] = server(id)
		}
		return values
	}
	testCases := []struct {
		name          string
		pages         []map[string]interface{}
		expectedCount int
		expectedError string
	}{
		{
			name: "SinglePageWithTotal",
			pages: []map[string]interface{}{
				{"Servers": serverList("srv-1"), "NextToken": "", "TotalCount": 1},
			},
			expectedCount: 1,
		},
		{
			// The POP serialization omits empty arrays: a page without the
			// Servers key is the normal empty group, not a truncation.
			name: "MissingServersKeyEndsPagination",
			pages: []map[string]interface{}{
				{"TotalCount": 0},
			},
			expectedCount: 0,
		},
		{
			name: "NilServersValueEndsPagination",
			pages: []map[string]interface{}{
				{"Servers": nil, "TotalCount": 0},
			},
			expectedCount: 0,
		},
		{
			// A TotalCount that is not a number cannot be cross-checked
			// with the collected size, so the plain termination stays.
			name: "UnusableTotalCountKeepsTermination",
			pages: []map[string]interface{}{
				{"Servers": serverList("srv-1"), "NextToken": "", "TotalCount": "1"},
			},
			expectedCount: 1,
		},
		{
			// The Tea/RPC decoding path configures decoder.UseNumber, so a
			// numeric TotalCount arrives as json.Number rather than
			// float64: the cross-check must still see the count.
			name: "JsonNumberTotalCountCrossChecks",
			pages: []map[string]interface{}{
				{"Servers": serverList("srv-1"), "NextToken": "", "TotalCount": json.Number("1")},
			},
			expectedCount: 1,
		},
		{
			// The same json.Number decoding on the truncated shape: the
			// terminating page contradicts the count and the read fails
			// instead of silently returning a truncated list.
			name: "JsonNumberTruncatedEmptyPageFails",
			pages: []map[string]interface{}{
				{"Servers": serverList("srv-1", "srv-2"), "NextToken": "t1", "TotalCount": json.Number("5")},
				{"Servers": []interface{}{}, "TotalCount": json.Number("5")},
			},
			expectedError: "truncated ListServerGroupServers response, got 2 servers of 5",
		},
		{
			// A json.Number that does not parse to an integer is as
			// unusable as a non-numeric TotalCount: the plain termination
			// stays.
			name: "UnparsableJsonNumberKeepsTermination",
			pages: []map[string]interface{}{
				{"Servers": serverList("srv-1"), "NextToken": "", "TotalCount": json.Number("1.5")},
			},
			expectedCount: 1,
		},
		{
			// An empty page while the response itself declares more
			// entries: the mid-pagination failure the review reported.
			name: "TruncatedEmptyPageFails",
			pages: []map[string]interface{}{
				{"Servers": serverList("srv-1", "srv-2"), "NextToken": "t1", "TotalCount": 5},
				{"Servers": []interface{}{}, "TotalCount": 5},
			},
			expectedError: "truncated ListServerGroupServers response, got 2 servers of 5",
		},
		{
			// The same contradiction on the repeated-token branch.
			name: "TruncatedRepeatedTokenFails",
			pages: []map[string]interface{}{
				{"Servers": serverList("srv-1"), "NextToken": "t1", "TotalCount": 3},
				{"Servers": serverList("srv-2"), "NextToken": "t1", "TotalCount": 3},
			},
			expectedError: "truncated ListServerGroupServers response, got 2 servers of 3",
		},
		{
			// The issue-55967769 shape: a repeated NextToken that is
			// consistent with the collected size is a normal termination.
			name: "RepeatedTokenConsistentTerminates",
			pages: []map[string]interface{}{
				{"Servers": serverList("srv-1"), "NextToken": "t1", "TotalCount": 2},
				{"Servers": serverList("srv-2"), "NextToken": "t1", "TotalCount": 2},
			},
			expectedCount: 2,
		},
		{
			name: "MalformedServersFails",
			pages: []map[string]interface{}{
				{"Servers": "oops", "TotalCount": 1},
			},
			expectedError: "malformed Servers in ListServerGroupServers response, expect an array, got string",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				if calls >= len(tc.pages) {
					return nil, fmt.Errorf("unexpected call %d beyond the %d pages", calls+1, len(tc.pages))
				}
				page := tc.pages[calls]
				calls++
				return page, nil
			})
			defer patches.Reset()
			objects, err := NewService(&tfclient.AliyunClient{RegionId: "cn-hangzhou"}).DescribeNlbServerGroupServers("sgp-unit")
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected error: %s", tc.name, err)
				}
				if len(objects) != tc.expectedCount {
					t.Fatalf("case %s: listed %d servers, want %d", tc.name, len(objects), tc.expectedCount)
				}
				return
			}
			if err == nil {
				t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
			}
			if !strings.Contains(err.Error(), tc.expectedError) {
				t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
			}
		})
	}
}

// TestUnitNlbServerGroupDeleteDirectly covers the destroy path of review
// comment 270879875: DeleteServerGroup deletes the server group together
// with the backend servers it carries, so the destroy never unbinds the
// backends first — import and refresh write the remote backends into the
// state, and a pre-delete batch removal would strip the backends of a group
// whose configuration never declared servers while a listener still uses
// the group. A group deleted out-of-band answers the delete with the
// group-level 404 and converges as destroyed instead of failing the
// destroy forever (formal review F-01); a group still referenced by a
// listener fails with ResourceInUse.ServerGroup, keeps its backends, and
// the error tells the user to remove the references first.
func TestUnitNlbServerGroupDeleteDirectly(t *testing.T) {
	testServers := func() []interface{} {
		return []interface{}{
			map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 80, "weight": 100},
			map[string]interface{}{"server_id": "172.16.0.2", "server_type": "Ip", "server_ip": "172.16.0.2", "port": 80, "weight": 100},
		}
	}
	testCases := []struct {
		name          string
		servers       []interface{}
		deleteError   error
		expectedCalls []string
		expectedError string
	}{
		{
			// The backends the state carries are not unbound: the group is
			// deleted with them attached, one DeleteServerGroup call instead
			// of the remove-wait-delete chain of the pre-unbind design.
			name:          "DeletesGroupWithoutUnbindingServers",
			servers:       testServers(),
			expectedCalls: []string{"DeleteServerGroup", "GetJobStatus"},
		},
		{
			name:          "EmptyStateKeepsPlainDelete",
			expectedCalls: []string{"DeleteServerGroup", "GetJobStatus"},
		},
		{
			// A group already deleted out-of-band answers DeleteServerGroup
			// with the group-level 404: the backends went down with the
			// group, the destroy goal is already achieved, and the state is
			// cleaned instead of failing the destroy forever.
			name:    "GroupNotFoundConvergesAsDestroyed",
			servers: testServers(),
			deleteError: &tea.SDKError{
				Code:       tea.String("ResourceNotFound.serverGroup"),
				Data:       tea.String("ResourceNotFound.serverGroup"),
				Message:    tea.String("ResourceNotFound.serverGroup"),
				StatusCode: tea.Int(404),
			},
			expectedCalls: []string{"DeleteServerGroup"},
		},
		{
			// A group still referenced by a listener fails the delete with
			// ResourceInUse.ServerGroup: the backends stay attached and the
			// error prompts the user to remove the references first.
			name:    "InUseFailsWithListenerHint",
			servers: testServers(),
			deleteError: &tea.SDKError{
				Code:       tea.String("ResourceInUse.ServerGroup"),
				Data:       tea.String("ResourceInUse.ServerGroup"),
				Message:    tea.String("ResourceInUse.ServerGroup"),
				StatusCode: tea.Int(400),
			},
			expectedCalls: []string{"DeleteServerGroup"},
			expectedError: "listener still references it",
		},
		{
			name:    "DeleteFailureFails",
			servers: testServers(),
			deleteError: &tea.SDKError{
				Code:       tea.String("NonRetryableError"),
				Data:       tea.String("NonRetryableError"),
				Message:    tea.String("NonRetryableError"),
				StatusCode: tea.Int(400),
			},
			expectedCalls: []string{"DeleteServerGroup"},
			expectedError: "DeleteServerGroup",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				calls = append(calls, action)
				switch action {
				case "DeleteServerGroup":
					if tc.deleteError != nil {
						return nil, tc.deleteError
					}
					return map[string]interface{}{"JobId": "job-delete"}, nil
				case "GetJobStatus":
					return map[string]interface{}{"Status": "Succeeded"}, nil
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			})
			defer patches.Reset()
			d, err := schema.InternalMap(ResourceServerGroup().Schema).Data(nil, nil)
			if err != nil {
				t.Fatalf("resource data: %s", err)
			}
			d.SetId("sgp-unit")
			if tc.servers != nil {
				if err := d.Set("servers", tc.servers); err != nil {
					t.Fatalf("setting servers: %s", err)
				}
			}
			err = resourceServerGroupDelete(d, &tfclient.AliyunClient{RegionId: "cn-hangzhou"})
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected error: %s", tc.name, err)
				}
			} else {
				if err == nil {
					t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
				}
			}
			if !reflect.DeepEqual(calls, tc.expectedCalls) {
				t.Fatalf("case %s: calls = %v, want %v", tc.name, calls, tc.expectedCalls)
			}
		})
	}
}

// testNlbServerGroupSyncData builds the apply-side resource data of an
// update whose servers set goes from oldServers to newServers: the state
// side carries oldServers, the diff side carries newServers, so
// resourceServerGroupSyncServers sees the same GetChange pair a real apply
// would.
func testNlbServerGroupSyncData(t *testing.T, oldServers, newServers []interface{}) *schema.ResourceData {
	t.Helper()
	resourceSchema := ResourceServerGroup().Schema
	attributes := map[string]interface{}{
		"server_group_name": "tf-unit-sync",
		"server_group_type": "Ip",
		"vpc_id":            "vpc-test",
		"servers":           oldServers,
	}
	dState, err := schema.InternalMap(resourceSchema).Data(nil, nil)
	if err != nil {
		t.Fatalf("state resource data: %s", err)
	}
	dState.SetId("sgp-unit")
	for key, value := range attributes {
		if err := dState.Set(key, value); err != nil {
			t.Fatalf("set %s: %s", key, err)
		}
	}
	diff, err := newInstanceDiff("alicloud_nlb_server_group", attributes, map[string]interface{}{"servers": newServers}, dState.State())
	if err != nil {
		t.Fatalf("build diff: %s", err)
	}
	d, err := schema.InternalMap(resourceSchema).Data(dState.State(), diff)
	if err != nil {
		t.Fatalf("apply resource data: %s", err)
	}
	d.SetId("sgp-unit")
	if !d.HasChange("servers") {
		t.Fatal("the built diff must mark servers as changed")
	}
	return d
}

// TestUnitNlbServerGroupSyncServersAddBeforeRemove covers the replacement
// order of review comment 270880031: the co-existable new backends are
// added before any old backend is removed, so a failure of the add — the
// reviewer's simulated case of the only backend A being replaced by B —
// stops the reconciliation before the first RemoveServersFromServerGroup
// and keeps the old backends attached instead of leaving the group empty.
// A weight-only change keeps the in-place update, and a rebuild pair
// (a description being cleared) shares the API identity, so its old member
// is removed before the new one is added.
func TestUnitNlbServerGroupSyncServersAddBeforeRemove(t *testing.T) {
	serverEntry := func(serverId string, weight int, description string) map[string]interface{} {
		entry := map[string]interface{}{"server_id": serverId, "server_type": "Ip", "server_ip": serverId, "port": 80, "weight": weight}
		if description != "" {
			entry["description"] = description
		}
		return entry
	}
	testCases := []struct {
		name          string
		oldServers    []interface{}
		newServers    []interface{}
		addError      error
		expectedCalls []string
		expectedError string
	}{
		{
			// The reviewer's scenario: the only backend A is replaced by B.
			// B is added while A is still attached, and A is removed only
			// after the add landed — never a window where the group carries
			// no backend at all.
			name:          "ReplacesSoleBackendAddBeforeRemove",
			oldServers:    []interface{}{serverEntry("172.16.0.1", 100, "")},
			newServers:    []interface{}{serverEntry("172.16.0.2", 100, "")},
			expectedCalls: []string{"AddServersToServerGroup", "ListServerGroups", "RemoveServersFromServerGroup", "ListServerGroups"},
		},
		{
			// The regression the reviewer asked for: the add of the new
			// backend fails (a quota rejection answers the same way), and no
			// RemoveServersFromServerGroup is issued — the old backend A
			// stays attached.
			name:       "AddFailureKeepsOldBackends",
			oldServers: []interface{}{serverEntry("172.16.0.1", 100, "")},
			newServers: []interface{}{serverEntry("172.16.0.2", 100, "")},
			addError: &tea.SDKError{
				Code:       tea.String("QuotaExceeded.BackendServer"),
				Data:       tea.String("QuotaExceeded.BackendServer"),
				Message:    tea.String("QuotaExceeded.BackendServer"),
				StatusCode: tea.Int(400),
			},
			expectedCalls: []string{"AddServersToServerGroup"},
			expectedError: "AddServersToServerGroup",
		},
		{
			// A weight-only change keeps the in-place update: the backend is
			// never detached.
			name:          "WeightChangeUpdatesInPlace",
			oldServers:    []interface{}{serverEntry("172.16.0.1", 100, "")},
			newServers:    []interface{}{serverEntry("172.16.0.1", 50, "")},
			expectedCalls: []string{"UpdateServerGroupServersAttribute", "ListServerGroups"},
		},
		{
			// A description being cleared cannot be applied in place: the
			// pair shares the API identity, so the old member is removed
			// before the new one is added, one pair at a time.
			name:          "ClearedDescriptionRebuildsMember",
			oldServers:    []interface{}{serverEntry("172.16.0.1", 100, "old-description")},
			newServers:    []interface{}{serverEntry("172.16.0.1", 100, "")},
			expectedCalls: []string{"RemoveServersFromServerGroup", "ListServerGroups", "AddServersToServerGroup", "ListServerGroups"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			var added, removed []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
				calls = append(calls, action)
				switch action {
				case "AddServersToServerGroup":
					for _, item := range body["Servers"].([]interface{}) {
						added = append(added, item.(map[string]interface{})["ServerId"].(string))
					}
					if tc.addError != nil {
						return nil, tc.addError
					}
					return map[string]interface{}{}, nil
				case "RemoveServersFromServerGroup":
					for _, item := range body["Servers"].([]interface{}) {
						removed = append(removed, item.(map[string]interface{})["ServerId"].(string))
					}
					return map[string]interface{}{}, nil
				case "UpdateServerGroupServersAttribute":
					return map[string]interface{}{}, nil
				case "ListServerGroups":
					return map[string]interface{}{
						"ServerGroups": []interface{}{
							map[string]interface{}{"ServerGroupId": "sgp-unit", "ServerGroupStatus": "Available"},
						},
					}, nil
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			})
			defer patches.Reset()
			d := testNlbServerGroupSyncData(t, tc.oldServers, tc.newServers)
			err := resourceServerGroupSyncServers(d, &tfclient.AliyunClient{RegionId: "cn-hangzhou"}, 2*time.Minute)
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected error: %s", tc.name, err)
				}
			} else {
				if err == nil {
					t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
				}
			}
			if !reflect.DeepEqual(calls, tc.expectedCalls) {
				t.Fatalf("case %s: calls = %v, want %v", tc.name, calls, tc.expectedCalls)
			}
			if tc.name == "ReplacesSoleBackendAddBeforeRemove" {
				if !reflect.DeepEqual(added, []string{"172.16.0.2"}) {
					t.Fatalf("case %s: added = %v, want the new backend", tc.name, added)
				}
				if !reflect.DeepEqual(removed, []string{"172.16.0.1"}) {
					t.Fatalf("case %s: removed = %v, want the old backend", tc.name, removed)
				}
			}
			if tc.name == "AddFailureKeepsOldBackends" && len(removed) != 0 {
				t.Fatalf("case %s: removed = %v, want no removal on add failure", tc.name, removed)
			}
		})
	}
}

// TestUnitNlbServerGroupSyncServersWaitsForJob covers formal review F-05:
// the servers write calls answer with a JobId, and the server group itself
// returns to the Available state while the job is still Processing, so the
// reconciliation must wait on the job's own terminal state — a change whose
// job ends Failed fails the apply instead of being counted as applied
// because the group shows Available. A response without a JobId converges
// through the group-level wait the way the earlier calls already do.
func TestUnitNlbServerGroupSyncServersWaitsForJob(t *testing.T) {
	serverEntry := func(serverId string) map[string]interface{} {
		return map[string]interface{}{"server_id": serverId, "server_type": "Ip", "server_ip": serverId, "port": 80, "weight": 100}
	}
	testCases := []struct {
		name          string
		jobStatus     string
		expectedCalls []string
		expectedError string
	}{
		{
			// The add answered with a JobId: GetJobStatus reports Succeeded
			// before the removal continues, and the answer without a JobId
			// (the removal) keeps converging through the group-level wait.
			name:          "JobSucceededContinuesReconciliation",
			jobStatus:     "Succeeded",
			expectedCalls: []string{"AddServersToServerGroup", "GetJobStatus", "ListServerGroups", "RemoveServersFromServerGroup", "ListServerGroups"},
		},
		{
			// The F-05 repro: the group is Available again, but the job ended
			// Failed — the apply fails with the job's status instead of
			// counting the change as applied, and no removal runs.
			name:          "FailedJobFailsApply",
			jobStatus:     "Failed",
			expectedCalls: []string{"AddServersToServerGroup", "GetJobStatus"},
			expectedError: "Failed to reach target status",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				calls = append(calls, action)
				switch action {
				case "AddServersToServerGroup":
					return map[string]interface{}{"JobId": "job-unit"}, nil
				case "GetJobStatus":
					return map[string]interface{}{"Status": tc.jobStatus}, nil
				case "RemoveServersFromServerGroup":
					return map[string]interface{}{}, nil
				case "ListServerGroups":
					return map[string]interface{}{
						"ServerGroups": []interface{}{
							map[string]interface{}{"ServerGroupId": "sgp-unit", "ServerGroupStatus": "Available"},
						},
					}, nil
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			})
			defer patches.Reset()
			d := testNlbServerGroupSyncData(t,
				[]interface{}{serverEntry("172.16.0.1")},
				[]interface{}{serverEntry("172.16.0.2")})
			err := resourceServerGroupSyncServers(d, &tfclient.AliyunClient{RegionId: "cn-hangzhou"}, 2*time.Minute)
			if tc.expectedError == "" {
				if err != nil {
					t.Fatalf("case %s: unexpected error: %s", tc.name, err)
				}
			} else {
				if err == nil {
					t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
				}
			}
			if !reflect.DeepEqual(calls, tc.expectedCalls) {
				t.Fatalf("case %s: calls = %v, want %v", tc.name, calls, tc.expectedCalls)
			}
		})
	}
}

// TestUnitNlbServerGroupAllPortInPlaceUpdate covers formal review F-01: an
// all-port forwarding backend (port 0) whose weight or description changes
// is updated in place with UpdateServerGroupServersAttribute — the API
// bounds Port to 0..65535, so the identity the pair shares is the one the
// request sends — instead of the remove+add rebuild that would briefly
// detach the backend from the group.
func TestUnitNlbServerGroupAllPortInPlaceUpdate(t *testing.T) {
	allPortEntry := func(weight int) map[string]interface{} {
		return map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 0, "weight": weight}
	}
	testCases := []struct {
		name          string
		oldServers    []interface{}
		newServers    []interface{}
		expectedCalls []string
	}{
		{
			// The F-01 repro: any_port_enabled group, backend port 0, weight
			// 100 -> 50. The change must not detach the backend.
			name:          "AllPortWeightChangeUpdatesInPlace",
			oldServers:    []interface{}{allPortEntry(100)},
			newServers:    []interface{}{allPortEntry(50)},
			expectedCalls: []string{"UpdateServerGroupServersAttribute", "ListServerGroups"},
		},
		{
			// A description change on an all-port backend is in place too;
			// only a description being cleared keeps the rebuild.
			name: "AllPortDescriptionChangeUpdatesInPlace",
			oldServers: []interface{}{
				map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 0, "weight": 100},
			},
			newServers: []interface{}{
				map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 0, "weight": 100, "description": "new-description"},
			},
			expectedCalls: []string{"UpdateServerGroupServersAttribute", "ListServerGroups"},
		},
		{
			// Sentinel: a description being cleared on an all-port backend
			// still cannot be applied in place, so the pair is rebuilt.
			name: "AllPortClearedDescriptionRebuilds",
			oldServers: []interface{}{
				map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 0, "weight": 100, "description": "old-description"},
			},
			newServers:    []interface{}{allPortEntry(100)},
			expectedCalls: []string{"RemoveServersFromServerGroup", "ListServerGroups", "AddServersToServerGroup", "ListServerGroups"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			var updateBody map[string]interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
				calls = append(calls, action)
				switch action {
				case "UpdateServerGroupServersAttribute":
					updateBody = body
					return map[string]interface{}{}, nil
				case "AddServersToServerGroup", "RemoveServersFromServerGroup":
					return map[string]interface{}{}, nil
				case "ListServerGroups":
					return map[string]interface{}{
						"ServerGroups": []interface{}{
							map[string]interface{}{"ServerGroupId": "sgp-unit", "ServerGroupStatus": "Available"},
						},
					}, nil
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			})
			defer patches.Reset()
			d := testNlbServerGroupSyncData(t, tc.oldServers, tc.newServers)
			// The all-port group flags any_port_enabled: the apply-time
			// validation of resourceServerGroupSyncServers reads it and gates
			// the port-0 entries on it, so the data without the flag would
			// fail before the reconciliation runs.
			if err := d.Set("any_port_enabled", true); err != nil {
				t.Fatalf("case %s: set any_port_enabled: %s", tc.name, err)
			}
			err := resourceServerGroupSyncServers(d, &tfclient.AliyunClient{RegionId: "cn-hangzhou"}, 2*time.Minute)
			if err != nil {
				t.Fatalf("case %s: unexpected error: %s", tc.name, err)
			}
			if !reflect.DeepEqual(calls, tc.expectedCalls) {
				t.Fatalf("case %s: calls = %v, want %v", tc.name, calls, tc.expectedCalls)
			}
			if len(calls) > 0 && calls[0] == "UpdateServerGroupServersAttribute" {
				servers := updateBody["Servers"].([]interface{})
				if len(servers) != 1 {
					t.Fatalf("case %s: update body carries %d servers, want 1", tc.name, len(servers))
				}
				server := servers[0].(map[string]interface{})
				if port, ok := server["Port"].(int); !ok || port != 0 {
					t.Fatalf("case %s: update body Port = %#v, want the pair's own port 0", tc.name, server["Port"])
				}
				if tc.name == "AllPortWeightChangeUpdatesInPlace" {
					if weight, ok := server["Weight"].(int); !ok || weight != 50 {
						t.Fatalf("case %s: update body Weight = %#v, want 50", tc.name, server["Weight"])
					}
				}
			}
		})
	}
}

// TestUnitNlbServerGroupReadFillsServers covers the servers discovery of the
// Read: ListServerGroupServers runs for every read of the server group - a
// legacy state that carries no servers while the group carries out-of-band
// backends is refreshed with them, so the first configuration that declares
// servers = [A] plans the removal of the out-of-band B next to the add of A
// instead of skipping the discovery and failing the apply with an
// inconsistent result after the tail read pulls [A, B] back. The same Read
// fills the state of an import: the Importer is the standard
// schema.ImportStatePassthrough, so the SDK-driven refresh after the import
// discovers and fills the backends the group carries.
func TestUnitNlbServerGroupReadFillsServers(t *testing.T) {
	groupResponse := func() (map[string]interface{}, error) {
		return map[string]interface{}{
			"ServerGroups": []interface{}{
				map[string]interface{}{
					"ServerGroupId":     "sgp-unit",
					"ServerGroupName":   "tf-unit",
					"ServerGroupType":   "Ip",
					"ServerGroupStatus": "Available",
					"VpcId":             "vpc-test",
					"Scheduler":         "Ghh",
					"Protocol":          "TCP",
					"AddressIPVersion":  "IPv4",
					"RegionId":          "cn-hangzhou",
				},
			},
		}, nil
	}
	testCases := []struct {
		name          string
		listResponse  map[string]interface{}
		listError     error
		expectedError string
		expectedLen   int
	}{
		{
			name: "FillsServersFromList",
			listResponse: map[string]interface{}{
				"Servers": []interface{}{
					map[string]interface{}{"ServerId": "i-a", "ServerType": "Ecs", "ServerIp": "10.0.0.1", "Port": 80, "Weight": 100, "Description": "a", "Status": "Healthy", "ZoneId": "cn-hangzhou-a"},
					map[string]interface{}{"ServerId": "172.16.0.2", "ServerType": "Ip", "ServerIp": "172.16.0.2", "Port": 80, "Weight": 100},
				},
				"TotalCount": 2,
			},
			expectedLen: 2,
		},
		{
			name: "EmptyGroupKeepsEmptySet",
			listResponse: map[string]interface{}{
				"Servers":    []interface{}{},
				"TotalCount": 0,
			},
			expectedLen: 0,
		},
		{
			// A failing discovery fails the read instead of silently
			// refreshing a group whose backends are unknown.
			name: "ListErrorFailsRead",
			listError: &tea.SDKError{
				Code:       tea.String("NonRetryableError"),
				Data:       tea.String("NonRetryableError"),
				Message:    tea.String("NonRetryableError"),
				StatusCode: tea.Int(400),
			},
			expectedError: "ListServerGroupServers",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				calls = append(calls, action)
				switch action {
				case "ListServerGroups":
					return groupResponse()
				case "ListServerGroupServers":
					if tc.listError != nil {
						return nil, tc.listError
					}
					return tc.listResponse, nil
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			})
			defer patches.Reset()
			d, err := schema.InternalMap(ResourceServerGroup().Schema).Data(nil, nil)
			if err != nil {
				t.Fatalf("resource data: %s", err)
			}
			d.SetId("sgp-unit")
			err = resourceServerGroupRead(d, &tfclient.AliyunClient{RegionId: "cn-hangzhou"})
			if tc.expectedError != "" {
				if err == nil {
					t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
				}
				return
			}
			if err != nil {
				t.Fatalf("case %s: unexpected error: %s", tc.name, err)
			}
			if !reflect.DeepEqual(calls, []string{"ListServerGroups", "ListServerGroupServers"}) {
				t.Fatalf("case %s: calls = %v, want the group read followed by the servers read", tc.name, calls)
			}
			servers := d.Get("servers").(*schema.Set).List()
			if len(servers) != tc.expectedLen {
				t.Fatalf("case %s: %d servers refreshed, want %d", tc.name, len(servers), tc.expectedLen)
			}
			if tc.name == "FillsServersFromList" {
				first := servers[0].(map[string]interface{})
				want := map[string]interface{}{
					"server_id":   "i-a",
					"server_type": "Ecs",
					"server_ip":   "10.0.0.1",
					"port":        80,
					"weight":      100,
					"description": "a",
					"status":      "Healthy",
					"zone_id":     "cn-hangzhou-a",
				}
				if !reflect.DeepEqual(first, want) {
					t.Fatalf("case %s: refreshed entry = %v, want %v", tc.name, first, want)
				}
			}
		})
	}
}

// TestUnitNlbServerGroupReadServersNotFound covers the tail-query 404 of
// the Read (formal review F-05): a not-found ListServerGroupServers after
// the main ListServerGroups call already confirmed the group must not
// clear the state (R-ERR-02) — the read re-checks the main resource
// instead. The group being gone between the two queries converges as a
// deleted resource through the main query's own absence, and a group that
// still exists fails the read with the sub-query error so the next
// refresh retries instead of planning a rebuild of a group that carries
// traffic. The plain group-level 404 keeps clearing the state directly.
func TestUnitNlbServerGroupReadServersNotFound(t *testing.T) {
	groupResponse := func() (map[string]interface{}, error) {
		return map[string]interface{}{
			"ServerGroups": []interface{}{
				map[string]interface{}{
					"ServerGroupId":     "sgp-unit",
					"ServerGroupName":   "tf-unit",
					"ServerGroupType":   "Ip",
					"ServerGroupStatus": "Available",
					"VpcId":             "vpc-test",
					"Scheduler":         "Ghh",
					"Protocol":          "TCP",
					"AddressIPVersion":  "IPv4",
					"RegionId":          "cn-hangzhou",
				},
			},
		}, nil
	}
	emptyGroupResponse := func() (map[string]interface{}, error) {
		return map[string]interface{}{"ServerGroups": []interface{}{}}, nil
	}
	serversNotFound := func() (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("ResourceNotFound.serverGroup"),
			Data:       tea.String("ResourceNotFound.serverGroup"),
			Message:    tea.String("ResourceNotFound.serverGroup"),
			StatusCode: tea.Int(404),
		}
	}
	recheckFailed := func() (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String("InternalError"),
			Data:       tea.String("InternalError"),
			Message:    tea.String("InternalError"),
			StatusCode: tea.Int(500),
		}
	}
	stateServers := []interface{}{
		map[string]interface{}{"server_id": "172.16.0.1", "server_type": "Ip", "server_ip": "172.16.0.1", "port": 80, "weight": 100},
	}
	testCases := []struct {
		name            string
		groupBehavior   func(call int) (map[string]interface{}, error)
		expectedError   string
		expectIdCleared bool
	}{
		{
			// The tail query 404s while the group still exists: the read
			// fails and the state keeps the group.
			name:          "TailNotFoundGroupStillThereKeepsState",
			groupBehavior: func(call int) (map[string]interface{}, error) { return groupResponse() },
			expectedError: "ListServerGroupServers",
		},
		{
			// The destroy landed between the two queries: the re-check of
			// the main resource is the not-found signal, and only then is
			// the state cleaned.
			name: "TailNotFoundGroupGoneClearsState",
			groupBehavior: func(call int) (map[string]interface{}, error) {
				if call <= 1 {
					return groupResponse()
				}
				return emptyGroupResponse()
			},
			expectIdCleared: true,
		},
		{
			// The tail query 404s and the re-check itself fails: the read
			// surfaces the re-check failure instead of guessing.
			name: "TailNotFoundRecheckFails",
			groupBehavior: func(call int) (map[string]interface{}, error) {
				if call <= 1 {
					return groupResponse()
				}
				return recheckFailed()
			},
			expectedError: "ListServerGroups",
		},
		{
			// Sentinel: the main query itself 404s — the plain delete
			// detection keeps clearing the state without the tail query.
			name:            "MainQueryNotFoundClearsState",
			groupBehavior:   func(call int) (map[string]interface{}, error) { return emptyGroupResponse() },
			expectIdCleared: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var groupCalls int
			var calls []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				calls = append(calls, action)
				switch action {
				case "ListServerGroups":
					groupCalls++
					return tc.groupBehavior(groupCalls)
				case "ListServerGroupServers":
					return serversNotFound()
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			})
			defer patches.Reset()
			d, err := schema.InternalMap(ResourceServerGroup().Schema).Data(nil, nil)
			if err != nil {
				t.Fatalf("resource data: %s", err)
			}
			d.SetId("sgp-unit")
			if err := d.Set("servers", stateServers); err != nil {
				t.Fatalf("setting servers: %s", err)
			}
			err = resourceServerGroupRead(d, &tfclient.AliyunClient{RegionId: "cn-hangzhou"})
			if tc.expectedError != "" {
				if err == nil {
					t.Fatalf("case %s: no error, want it to contain %q", tc.name, tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Fatalf("case %s: error = %q, want it to contain %q", tc.name, err.Error(), tc.expectedError)
				}
			} else if err != nil {
				t.Fatalf("case %s: unexpected error: %s", tc.name, err)
			}
			if tc.expectIdCleared && d.Id() != "" {
				t.Fatalf("case %s: state id = %q, want it cleared", tc.name, d.Id())
			}
			if !tc.expectIdCleared && d.Id() == "" {
				t.Fatalf("case %s: state id cleared, want the group kept", tc.name)
			}
		})
	}
}

func testNlbServerGroupHealthCheckEntry(values map[string]cty.Value) cty.Value {
	attrs := map[string]cty.Value{}
	for name, attrType := range testNlbServerGroupRawType().AttributeTypes()["health_check"].ElementType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range values {
		attrs[name] = value
	}
	return cty.ObjectVal(attrs)
}

func TestUnitNlbServerGroupHealthCheckEnabledCreateRequests(t *testing.T) {
	r := ResourceServerGroup()
	testCases := []struct {
		name              string
		rawEnabled        cty.Value
		configHealthCheck []interface{}
		wantSent          bool
		wantValue         bool
	}{
		{
			name:              "UnsetOmittedFromCreateRequest",
			rawEnabled:        cty.NullVal(cty.Bool),
			configHealthCheck: []interface{}{map[string]interface{}{"health_check_type": "TCP"}},
			wantSent:          false,
		},
		{
			name:              "ExplicitFalseSentInCreateRequest",
			rawEnabled:        cty.False,
			configHealthCheck: []interface{}{map[string]interface{}{"health_check_type": "TCP", "health_check_enabled": false}},
			wantSent:          true,
			wantValue:         false,
		},
		{
			name:              "ExplicitTrueSentInCreateRequest",
			rawEnabled:        cty.True,
			configHealthCheck: []interface{}{map[string]interface{}{"health_check_type": "TCP", "health_check_enabled": true}},
			wantSent:          true,
			wantValue:         true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			raw := testNlbServerGroupRawConfig(map[string]cty.Value{
				"health_check": cty.ListVal([]cty.Value{
					testNlbServerGroupHealthCheckEntry(map[string]cty.Value{
						"health_check_type":    cty.StringVal("TCP"),
						"health_check_enabled": tc.rawEnabled,
					}),
				}),
			})
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"server_group_name": "tf-unit",
				"vpc_id":            "vpc-unit",
				"server_group_type": "Instance",
				"health_check":      tc.configHealthCheck,
			})
			diff, err := r.Diff(context.Background(), nil, config, nil)
			if err != nil {
				t.Fatalf("diff: %v", err)
			}
			if diff == nil {
				t.Fatal("expected a create diff")
			}
			diff.RawConfig = raw

			var createRequest map[string]interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, request map[string]interface{}, _ bool) (map[string]interface{}, error) {
				switch action {
				case "CreateServerGroup":
					createRequest = request
					return map[string]interface{}{"ServerGroupId": "sgp-unit"}, nil
				case "ListServerGroups":
					return map[string]interface{}{
						"ServerGroups": []interface{}{
							map[string]interface{}{
								"ServerGroupId":     "sgp-unit",
								"ServerGroupName":   "tf-unit",
								"ServerGroupType":   "Instance",
								"ServerGroupStatus": "Available",
								"VpcId":             "vpc-unit",
								"Protocol":          "TCP",
							},
						},
					}, nil
				case "ListServerGroupServers":
					return map[string]interface{}{"Servers": []interface{}{}, "TotalCount": 0}, nil
				}
				return map[string]interface{}{}, nil
			})
			defer patches.Reset()

			nextState, diags := r.Apply(context.Background(), nil, diff, &tfclient.AliyunClient{RegionId: "cn-hangzhou"})
			if diags.HasError() {
				t.Fatalf("apply: %v", diags)
			}
			if nextState == nil || nextState.ID != "sgp-unit" {
				t.Fatalf("apply state = %#v, want sgp-unit", nextState)
			}
			if createRequest == nil {
				t.Fatal("CreateServerGroup request was not captured")
			}
			healthCheckConfig, ok := createRequest["HealthCheckConfig"].(map[string]interface{})
			if !ok {
				t.Fatalf("HealthCheckConfig = %#v, want a map", createRequest["HealthCheckConfig"])
			}
			if healthCheckConfig["HealthCheckType"] != "TCP" {
				t.Fatalf("HealthCheckType = %#v, want TCP", healthCheckConfig["HealthCheckType"])
			}
			sent, present := healthCheckConfig["HealthCheckEnabled"]
			if !tc.wantSent {
				if present {
					t.Fatalf("HealthCheckEnabled must be omitted when unset, got %#v", sent)
				}
				return
			}
			if !present {
				t.Fatal("HealthCheckEnabled must be sent when explicitly configured")
			}
			if value, ok := sent.(bool); !ok || value != tc.wantValue {
				t.Fatalf("HealthCheckEnabled = %#v, want %v", sent, tc.wantValue)
			}
		})
	}
}

func TestUnitNlbServerGroupHealthCheckEnabledReadDefault(t *testing.T) {
	testCases := []struct {
		name        string
		healthCheck map[string]interface{}
		wantEnabled bool
	}{
		{
			name:        "OmittedFallsBackToTrue",
			healthCheck: map[string]interface{}{"HealthCheckType": "TCP"},
			wantEnabled: true,
		},
		{
			name:        "ExplicitFalsePreserved",
			healthCheck: map[string]interface{}{"HealthCheckType": "TCP", "HealthCheckEnabled": false},
			wantEnabled: false,
		},
		{
			name:        "ExplicitTruePreserved",
			healthCheck: map[string]interface{}{"HealthCheckType": "TCP", "HealthCheckEnabled": true},
			wantEnabled: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				switch action {
				case "ListServerGroups":
					return map[string]interface{}{
						"ServerGroups": []interface{}{
							map[string]interface{}{
								"ServerGroupId":     "sgp-unit",
								"ServerGroupName":   "tf-unit",
								"ServerGroupType":   "Instance",
								"ServerGroupStatus": "Available",
								"VpcId":             "vpc-unit",
								"Protocol":          "TCP",
								"HealthCheck":       tc.healthCheck,
							},
						},
					}, nil
				case "ListServerGroupServers":
					return map[string]interface{}{"Servers": []interface{}{}, "TotalCount": 0}, nil
				}
				return nil, fmt.Errorf("unexpected action %s", action)
			})
			defer patches.Reset()
			d, err := schema.InternalMap(ResourceServerGroup().Schema).Data(nil, nil)
			if err != nil {
				t.Fatalf("resource data: %s", err)
			}
			d.SetId("sgp-unit")
			if err := resourceServerGroupRead(d, &tfclient.AliyunClient{RegionId: "cn-hangzhou"}); err != nil {
				t.Fatalf("read: %s", err)
			}
			if got := d.Get("health_check.#"); got != 1 {
				t.Fatalf("health_check.# = %v, want 1", got)
			}
			if got := d.Get("health_check.0.health_check_enabled"); got != tc.wantEnabled {
				t.Fatalf("health_check.0.health_check_enabled = %v, want %v", got, tc.wantEnabled)
			}
		})
	}
}
