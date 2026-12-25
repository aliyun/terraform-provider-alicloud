package ecs

import (
	"context"
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitECSDisk(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"advanced_features": "CreateDiskValue",
		"disk_name":         "CreateDiskValue",
		"description":       "CreateDiskValue",
		"zone_id":           "CreateDiskValue",
		"size":              500,
		"payment_type":      "PayAsYouGo",
		"category":          "CreateDiskValue",
		"resource_group_id": "CreateDiskValue",
		"snapshot_id":       "CreateDiskValue",
		"tags": map[string]string{
			"TagResourcesValue_1": "CreateDiskValue",
			"TagResourcesValue_2": "CreateDiskValue",
		},
		"encrypt_algorithm":            "CreateDiskValue",
		"instance_id":                  "CreateDiskValue",
		"kms_key_id":                   "CreateDiskValue",
		"performance_level":            "CreateDiskValue",
		"storage_set_id":               "CreateDiskValue",
		"storage_set_partition_number": 1,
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
	rawClient, err := unitTestSharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// DescribeDisks
		"Disks": map[string]interface{}{
			"Disk": []interface{}{
				map[string]interface{}{
					"DiskId":             "CreateDiskValue",
					"Category":           "CreateDiskValue",
					"DeleteAutoSnapshot": true,
					"DeleteWithInstance": true,
					"Description":        "CreateDiskValue",
					"DiskName":           "CreateDiskValue",
					"EnableAutoSnapshot": false,
					"Encrypted":          "CreateDiskValue",
					"InstanceId":         "CreateDiskValue",
					"KMSKeyId":           "CreateDiskValue",
					"DiskChargeType":     "PostPaid",
					"PerformanceLevel":   "CreateDiskValue",
					"ResourceGroupId":    "CreateDiskValue",
					"Size":               500,
					"SourceSnapshotId":   "CreateDiskValue",
					"Status":             "Available",
					"ZoneId":             "CreateDiskValue",
					"Tags": map[string]interface{}{
						"Tag": []interface{}{
							map[string]interface{}{
								"Key":   "TagResourcesValue_1",
								"Value": "CreateDiskValue",
							},
							map[string]interface{}{
								"Key":   "TagResourcesValue_2",
								"Value": "CreateDiskValue",
							},
						},
					},
				},
			},
		},
		"DiskId": "CreateDiskValue",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateDisk
		"DiskId": "CreateDiskValue",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ecs_disk", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceDiskCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// DescribeDisks Response
		"DiskId": "CreateDiskValue",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateDisk" {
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
		err := resourceDiskCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dInit.State(), nil)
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
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceDiskUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// ResizeDisk
	attributesDiff := map[string]interface{}{
		"size": 600,
		"type": "ResizeDiskValue",
	}
	diff, err := newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeDisks Response
		"Disks": map[string]interface{}{
			"Disk": []interface{}{
				map[string]interface{}{
					"Size": 600,
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ResizeDisk" {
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
		err := resourceDiskUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}
	// JoinResourceGroup
	attributesDiff = map[string]interface{}{
		"resource_group_id": "JoinResourceGroupValue",
	}
	diff, err = newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeDisks Response
		"Disks": map[string]interface{}{
			"Disk": []interface{}{
				map[string]interface{}{
					"ResourceGroupId": "JoinResourceGroupValue",
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "JoinResourceGroup" {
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
		err := resourceDiskUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}
	// ModifyDiskSpec
	attributesDiff = map[string]interface{}{
		"category":          "ModifyDiskSpecValue",
		"performance_level": "ModifyDiskSpecValue",
		"dry_run":           false,
	}
	diff, err = newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeDisks Response
		"Disks": map[string]interface{}{
			"Disk": []interface{}{
				map[string]interface{}{
					"Category":         "ModifyDiskSpecValue",
					"PerformanceLevel": "ModifyDiskSpecValue",
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ModifyDiskSpec" {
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
		err := resourceDiskUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}
	// ModifyDiskChargeType
	attributesDiff = map[string]interface{}{
		"instance_id":  "ModifyDiskChargeTypeValue",
		"payment_type": "Subscription",
	}
	diff, err = newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeDisks Response
		"Disks": map[string]interface{}{
			"Disk": []interface{}{
				map[string]interface{}{
					"InstanceId":     "ModifyDiskChargeTypeValue",
					"DiskChargeType": "PrePaid",
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ModifyDiskChargeType" {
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
		err := resourceDiskUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}
	// ModifyDiskAttribute
	attributesDiff = map[string]interface{}{
		"delete_auto_snapshot": false,
		"delete_with_instance": false,
		"disk_name":            "ModifyDiskAttributeValue",
		"name":                 "ModifyDiskAttributeValue",
		"description":          "ModifyDiskAttributeValue",
		"enable_auto_snapshot": true,
	}
	diff, err = newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeDisks Response
		"Disks": map[string]interface{}{
			"Disk": []interface{}{
				map[string]interface{}{
					"DeleteAutoSnapshot": false,
					"DeleteWithInstance": false,
					"Description":        "ModifyDiskAttributeValue",
					"DiskName":           "ModifyDiskAttributeValue",
					"EnableAutoSnapshot": true,
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ModifyDiskAttribute" {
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
		err := resourceDiskUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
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
	diff, err = newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeDisks Response
		"Disks": map[string]interface{}{
			"Disk": []interface{}{
				map[string]interface{}{
					"Tags": map[string]interface{}{
						"Tag": []interface{}{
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
		err := resourceDiskUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), nil)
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
	diff, err = newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeDisks Response
		"Disks": map[string]interface{}{
			"Disk": []interface{}{
				map[string]interface{}{
					"Tags": map[string]interface{}{
						"Tag": []interface{}{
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
		err := resourceDiskUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dExisted.State(), nil)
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
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeDisks" {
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
		err := resourceDiskRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceDiskDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_ecs_disk", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_disk"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "IncorrectDiskStatus.Initializing", "nil", "InvalidDiskId.NotFound"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteDisk" {
				switch errorCode {
				case "NonRetryableError", "InvalidDiskId.NotFound":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{
							"Disks": map[string]interface{}{
								"Disk": []interface{}{
									map[string]interface{}{
										"DiskId": "CreateDiskValue",
									},
								},
							},
						}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceDiskDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "InvalidDiskId.NotFound":
			assert.Nil(t, err)
		}
	}
}

func TestUnitEcsDiskCloudAgenticDiskSchema(t *testing.T) {
	for _, typeName := range []string{"alicloud_ecs_disk", "alicloud_disk"} {
		disk := ResourceDisk()
		if typeName == "alicloud_disk" {
			// Both registered names share the same ResourceDisk factory.
			for _, sdkResource := range ServicePackage().SDKResources {
				if sdkResource.TypeName == typeName {
					disk = sdkResource.Factory()
				}
			}
		}
		if _, errs := disk.Schema["category"].ValidateFunc("cloud_agentic_disk", "category"); len(errs) != 0 {
			t.Errorf("%s rejects cloud_agentic_disk: %v", typeName, errs)
		}
		storageCluster, ok := disk.Schema["storage_cluster_id"]
		if !ok {
			t.Fatalf("%s does not expose storage_cluster_id", typeName)
		}
		if !storageCluster.Optional || storageCluster.Required || storageCluster.ForceNew || !storageCluster.Computed {
			t.Fatalf("%s storage_cluster_id must be Optional and Computed without ForceNew", typeName)
		}
		if got := storageCluster.ConflictsWith; len(got) != 2 {
			t.Fatalf("%s storage_cluster_id ConflictsWith = %v, want storage_set_id and storage_set_partition_number", typeName, got)
		}
		for _, field := range []string{"storage_set_id", "storage_set_partition_number"} {
			if conflicts := disk.Schema[field].ConflictsWith; len(conflicts) != 1 || conflicts[0] != "storage_cluster_id" {
				t.Fatalf("%s %s ConflictsWith = %v, want storage_cluster_id", typeName, field, conflicts)
			}
		}
		if disk.CustomizeDiff == nil {
			t.Fatalf("%s has no CustomizeDiff", typeName)
		}
		diags := disk.Validate(terraform.NewResourceConfigRaw(map[string]interface{}{
			"category": "cloud_essd_entry", "zone_id": "cn-shanghai-d", "size": 20,
			"storage_cluster_id": "", "storage_set_id": "ss-unit-test",
		}))
		if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "storage_cluster_id") {
			t.Fatalf("%s explicit empty pool plus storage set validation diagnostics = %v, want conflict", typeName, diags)
		}
	}
}

func TestUnitEcsDiskCloudAgenticDiskDiff(t *testing.T) {
	cases := []struct {
		name               string
		stateAttributes    map[string]string
		config             map[string]interface{}
		wantErr            string
		wantCategoryNew    bool
		wantClusterNew     bool
		wantClusterInPlace bool
		wantRequiresNew    bool
		wantClusterValue   string
	}{
		{
			name: "missing storage_cluster_id is rejected at plan time",
			config: map[string]interface{}{
				"zone_id":  "cn-shanghai-c",
				"category": "cloud_agentic_disk",
				"size":     20,
			},
			wantErr: "storage_cluster_id is required",
		},
		{
			name: "subscription payment type is rejected for agentic disks",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"payment_type":       "Subscription",
			},
			wantErr: "only support pay-as-you-go billing",
		},
		{
			name: "agentic disk creation is allowed with storage_cluster_id",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
			},
		},
		{
			name: "changing category to cloud_agentic_disk forces a new disk",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_essd",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
			},
			wantCategoryNew: true,
			wantClusterNew:  true,
		},
		{
			name: "changing category away from cloud_agentic_disk forces a new disk",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_agentic_disk",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dp-unit-test",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_essd",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
			},
			wantCategoryNew: true,
		},
		{
			name: "omitting storage_cluster_id on an existing agentic disk is rejected",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_agentic_disk",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dp-unit-test",
			},
			config: map[string]interface{}{
				"zone_id":  "cn-shanghai-c",
				"category": "cloud_agentic_disk",
				"size":     20,
			},
			wantErr: "storage_cluster_id is required",
		},
		{
			name: "omitting storage_cluster_id during replacement by another ForceNew field is rejected",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_agentic_disk",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dp-unit-test",
			},
			config: map[string]interface{}{
				"zone_id":  "cn-shanghai-d",
				"category": "cloud_agentic_disk",
				"size":     20,
			},
			wantErr: "storage_cluster_id is required",
		},
		{
			name: "explicit empty storage_cluster_id is still rejected during replacement",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_agentic_disk",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dp-unit-test",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-d",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "",
			},
			wantErr: "storage_cluster_id is required",
		},
		{
			name: "replacing cloud_auto with cloud_agentic_disk is not blocked by removed spec fields",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_auto",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "",
				"provisioned_iops":   "100",
				"bursting_enabled":   "true",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
			},
			wantCategoryNew: true,
			wantClusterNew:  true,
		},
		{
			name: "instance_id is rejected for agentic disks",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"instance_id":        "i-unit-test",
			},
			wantErr: "instance_id is not supported",
		},
		{
			name: "replacing a subscription disk with an agentic disk does not reject inherited payment_type",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_essd",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "",
				"payment_type":       "Subscription",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
			},
			wantCategoryNew: true,
			wantClusterNew:  true,
		},
		{
			name: "replacement by a non-category ForceNew field skips in-place agentic spec guards",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_agentic_disk",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dp-unit-test",
				"provisioned_iops":   "100",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-d",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
			},
			wantCategoryNew: false,
		},
		{
			name: "unknown target category from an agentic disk is rejected at plan time",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_agentic_disk",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dp-unit-test",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "74D93920-ED26-11E3-AC10-0800200C9A66",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
			},
			wantErr: "category must be known at plan time",
		},
		{
			name: "new agentic disk with provisioned_iops is rejected",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"provisioned_iops":   100,
			},
			wantErr: "provisioned_iops is not supported",
		},
		{
			name: "new agentic disk with bursting_enabled is rejected",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"bursting_enabled":   true,
			},
			wantErr: "bursting_enabled is not supported",
		},
		{
			name: "new agentic disk with performance_level is rejected",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"performance_level":  "PL1",
			},
			wantErr: "performance_level is not supported",
		},
		{
			name: "explicit zero provisioned_iops is allowed for a new agentic disk",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"provisioned_iops":   0,
			},
		},
		{
			name: "explicit false bursting_enabled is allowed for a new agentic disk",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"bursting_enabled":   false,
			},
		},
		{
			name: "snapshot_id is rejected for agentic disks",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"snapshot_id":        "s-unit-test",
			},
			wantErr: "snapshot_id is not supported",
		},
		{
			name: "explicit empty snapshot_id is allowed for a new agentic disk",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"snapshot_id":        "",
			},
		},
		{
			name: "replacing cloud_auto with agentic while retaining spec fields is rejected",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_auto",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "",
				"provisioned_iops":   "100",
				"bursting_enabled":   "true",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"provisioned_iops":   100,
				"bursting_enabled":   true,
			},
			wantErr: "provisioned_iops is not supported",
		},
		{
			name: "replacement by a non-category Forcenew field with agentic spec field is rejected",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_agentic_disk",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dp-unit-test",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-d",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"bursting_enabled":   true,
			},
			wantErr: "bursting_enabled is not supported",
		},
		{
			name: "unknown category with another ForceNew field is allowed at plan time for a non-agentic disk",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_auto",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-d",
				"category":           "74D93920-ED26-11E3-AC10-0800200C9A66",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"provisioned_iops":   100,
			},
			wantRequiresNew: true,
		},
		{
			name: "valid unknown storage_cluster_id is allowed at plan time",
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "74D93920-ED26-11E3-AC10-0800200C9A66",
			},
		},
		{
			name: "changing provisioned_iops on an agentic disk is rejected",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_agentic_disk",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dp-unit-test",
				"provisioned_iops":   "100",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"provisioned_iops":   200,
			},
			wantErr: "provisioned_iops is not supported",
		},
		{
			name: "ordinary disk storage_cluster_id change migrates in place",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_essd",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dbsc-old",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_essd",
				"size":               20,
				"storage_cluster_id": "dbsc-new",
			},
			wantClusterInPlace: true,
		},
		{
			name: "explicit empty storage_cluster_id migrates an ordinary disk out in place",
			stateAttributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_essd",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"storage_cluster_id": "dbsc-old",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_essd",
				"size":               20,
				"storage_cluster_id": "",
			},
			wantClusterInPlace: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			disk := ResourceDisk()
			rawValues := map[string]cty.Value{
				"category":           cty.NullVal(cty.String),
				"storage_cluster_id": cty.NullVal(cty.String),
				"instance_id":        cty.NullVal(cty.String),
				"payment_type":       cty.NullVal(cty.String),
				"performance_level":  cty.NullVal(cty.String),
				"snapshot_id":        cty.NullVal(cty.String),
				"provisioned_iops":   cty.NullVal(cty.Number),
				"bursting_enabled":   cty.NullVal(cty.Bool),
			}
			for _, attr := range []string{"category", "storage_cluster_id", "instance_id", "payment_type", "performance_level", "snapshot_id"} {
				if v, ok := tc.config[attr].(string); ok {
					if v == "74D93920-ED26-11E3-AC10-0800200C9A66" {
						rawValues[attr] = cty.UnknownVal(cty.String)
					} else {
						rawValues[attr] = cty.StringVal(v)
					}
				}
			}
			if v, ok := tc.config["provisioned_iops"].(int); ok {
				rawValues["provisioned_iops"] = cty.NumberIntVal(int64(v))
			}
			if v, ok := tc.config["bursting_enabled"].(bool); ok {
				rawValues["bursting_enabled"] = cty.BoolVal(v)
			}
			rawConfig := cty.ObjectVal(rawValues)
			var state *terraform.InstanceState
			if tc.stateAttributes != nil {
				state = &terraform.InstanceState{
					ID: "d-unit-test", Attributes: tc.stateAttributes, RawConfig: rawConfig,
					RawState: cty.ObjectVal(map[string]cty.Value{
						"id":                 cty.StringVal("d-unit-test"),
						"storage_cluster_id": cty.StringVal(tc.stateAttributes["storage_cluster_id"]),
					}),
				}
			} else {
				state = &terraform.InstanceState{RawConfig: rawConfig}
			}
			diff, err := disk.Diff(context.Background(), state, terraform.NewResourceConfigRaw(tc.config), nil)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Diff error = %v, want error containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Diff error = %v", err)
			}
			if diff == nil {
				t.Fatalf("expected a diff")
			}
			if tc.wantRequiresNew && !diff.RequiresNew() {
				t.Fatalf("expected a replacement diff, got %#v", diff)
			}
			categoryAttr, ok := diff.Attributes["category"]
			if tc.wantCategoryNew {
				if !ok || !categoryAttr.RequiresNew {
					t.Fatalf("category diff = %#v, want RequiresNew", categoryAttr)
				}
			} else if ok && categoryAttr.RequiresNew {
				t.Fatalf("category must not be ForceNew for %q", tc.config["category"])
			}
			clusterAttr, ok := diff.Attributes["storage_cluster_id"]
			if tc.wantClusterValue != "" {
				if !ok || clusterAttr.New != tc.wantClusterValue || clusterAttr.NewComputed {
					t.Fatalf("storage_cluster_id diff = %#v, want restored value %q", clusterAttr, tc.wantClusterValue)
				}
			}
			if tc.wantClusterNew {
				if !ok || !clusterAttr.RequiresNew {
					t.Fatalf("storage_cluster_id diff = %#v, want RequiresNew", clusterAttr)
				}
			}
			if ok && !tc.wantClusterNew && clusterAttr.RequiresNew {
				t.Fatalf("storage_cluster_id diff = %#v, must not require replacement for %q", clusterAttr, tc.config["category"])
			}
			if tc.wantClusterInPlace {
				if !ok || clusterAttr.RequiresNew {
					t.Fatalf("storage_cluster_id diff = %#v, want an in-place update", clusterAttr)
				}
			}
		})
	}
}

func TestUnitEcsDiskCategoryTransitionState(t *testing.T) {
	cases := []struct {
		status, category, target string
		expected                 string
	}{
		{"Modifying", "cloud_essd", "cloud_auto", "Modifying"},
		{"Modifying", "cloud_auto", "cloud_auto", "Modifying"},
		{"Available", "cloud_essd", "cloud_auto", "CategoryConverting"},
		{"In_use", "cloud_essd", "cloud_auto", "CategoryConverting"},
		{"Available", "cloud_auto", "cloud_auto", "Available"},
		{"In_use", "cloud_auto", "cloud_auto", "In_use"},
		{"Available", "cloud_essd", "cloud_essd", "Available"},
		{"Creating", "cloud_auto", "cloud_auto", "Creating"},
	}
	for _, c := range cases {
		if got := diskCategoryTransitionState(c.status, c.category, c.target); got != c.expected {
			t.Fatalf("diskCategoryTransitionState(%q, %q, %q) = %q, expected %q", c.status, c.category, c.target, got, c.expected)
		}
	}
}

func TestUnitEcsDiskCategoryTransitionWaitCompletesOnlyWhenStatusAndCategoryAgree(t *testing.T) {
	responses := []struct{ status, category string }{
		{"Available", "cloud_essd"},
		{"Modifying", "cloud_auto"},
		{"Available", "cloud_auto"},
	}
	calls := 0
	conf := helper.BuildStateConf([]string{"Modifying", "CategoryConverting"}, []string{"Available", "In_use"}, 30*time.Second, 0, func() (interface{}, string, error) {
		if calls >= len(responses) {
			return nil, "", fmt.Errorf("unexpected DescribeDisks call %d", calls)
		}
		r := responses[calls]
		calls++
		return map[string]interface{}{}, diskCategoryTransitionState(r.status, r.category, "cloud_auto"), nil
	})
	conf.MinTimeout = time.Millisecond
	conf.PollInterval = time.Millisecond
	if _, err := conf.WaitForState(); err != nil {
		t.Fatalf("combined wait should succeed through the race sequence: %v", err)
	}
	if calls != len(responses) {
		t.Fatalf("wait completed after %d refreshes, expected %d: it must not complete before Status and Category agree within one response", calls, len(responses))
	}
}

func TestUnitEcsDiskCategoryTransitionWaitRetriesWhenDiskTemporarilyNotFound(t *testing.T) {
	var objectRaw map[string]interface{}
	if res, state, err := diskCategoryTransitionRefresh(objectRaw, errs.GetNotFoundErrorFromString("InvalidDiskId.NotFound"), "cloud_auto"); res != nil || state != "" || err != nil {
		t.Fatalf("a NotFound DescribeDisk must surface as a nil refresh result, got result %#v, state %q, error %v", res, state, err)
	}

	calls := 0
	conf := helper.BuildStateConf([]string{"Modifying", "CategoryConverting"}, []string{"Available", "In_use"}, 30*time.Second, 0, func() (interface{}, string, error) {
		calls++
		switch calls {
		case 1:
			var objectRaw map[string]interface{}
			return diskCategoryTransitionRefresh(objectRaw, errs.GetNotFoundErrorFromString("InvalidDiskId.NotFound"), "cloud_auto")
		case 2:
			return diskCategoryTransitionRefresh(map[string]interface{}{"Status": "Available", "Category": "cloud_auto"}, nil, "cloud_auto")
		default:
			return nil, "", fmt.Errorf("unexpected DescribeDisks call %d", calls)
		}
	})
	conf.MinTimeout = time.Millisecond
	conf.PollInterval = time.Millisecond
	if _, err := conf.WaitForState(); err != nil {
		t.Fatalf("wait should keep polling when DescribeDisks temporarily returns NotFound: %v", err)
	}
	if calls != 2 {
		t.Fatalf("wait completed after %d refreshes, expected 2: it must retry the NotFound response instead of failing immediately", calls)
	}
}

func TestUnitEcsDiskStateRefreshFuncNotFoundReturnsNil(t *testing.T) {
	var objectRaw map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeDisk", func(_ *Service, _ string) (map[string]interface{}, error) {
		return objectRaw, errs.GetNotFoundErrorFromString("InvalidDiskId.NotFound")
	})
	defer patches.Reset()

	res, state, err := (&Service{}).DiskStateRefreshFunc("d-missing", "Status", []string{})()
	if res != nil || state != "" || err != nil {
		t.Fatalf("a NotFound DescribeDisk must surface as an untyped nil refresh result, got result %#v, state %q, error %v", res, state, err)
	}

	calls := 0
	conf := helper.BuildStateConf([]string{}, []string{"Available"}, 30*time.Second, 0, func() (interface{}, string, error) {
		calls++
		if calls == 1 {
			return res, state, err
		}
		return map[string]interface{}{"Status": "Available"}, "Available", nil
	})
	conf.MinTimeout = time.Millisecond
	conf.PollInterval = time.Millisecond
	if _, err := conf.WaitForState(); err != nil {
		t.Fatalf("wait should treat the NotFound refresh as retryable and converge: %v", err)
	}
	if calls != 2 {
		t.Fatalf("wait completed after %d refreshes, expected 2", calls)
	}
}

func TestUnitEcsDiskPlacementRefresh(t *testing.T) {
	if res, state, err := diskPlacementRefresh(nil, errs.GetNotFoundErrorFromString("InvalidDiskId.NotFound"), "dbsc-new"); res != nil || state != "" || err != nil {
		t.Fatalf("NotFound must surface as an untyped nil refresh result, got result %#v, state %q, error %v", res, state, err)
	}
	if res, state, err := diskPlacementRefresh(map[string]interface{}{"StorageClusterId": "dbsc-old", "Status": "Available"}, nil, "dbsc-new"); res == nil || state != "Available" || err != nil {
		t.Fatalf("old placement must not be reported as done, got result %#v, state %q, error %v", res, state, err)
	}
	if res, state, err := diskPlacementRefresh(map[string]interface{}{"StorageClusterId": "dbsc-new", "Status": "Available"}, nil, "dbsc-new"); res == nil || state != "done" || err != nil {
		t.Fatalf("target placement must be reported as done, got result %#v, state %q, error %v", res, state, err)
	}
	if res, state, err := diskPlacementRefresh(map[string]interface{}{"Status": "Available"}, nil, ""); res == nil || state != "done" || err != nil {
		t.Fatalf("migrate-out expects an empty or missing StorageClusterId, got result %#v, state %q, error %v", res, state, err)
	}

	calls := 0
	conf := helper.BuildStateConf([]string{}, []string{"done"}, 30*time.Second, 0, func() (interface{}, string, error) {
		calls++
		if calls == 1 {
			return diskPlacementRefresh(map[string]interface{}{"StorageClusterId": "dbsc-old", "Status": "Available"}, nil, "dbsc-new")
		}
		return diskPlacementRefresh(map[string]interface{}{"StorageClusterId": "dbsc-new", "Status": "Available"}, nil, "dbsc-new")
	})
	conf.MinTimeout = time.Millisecond
	conf.PollInterval = time.Millisecond
	if _, err := conf.WaitForState(); err != nil {
		t.Fatalf("placement wait should converge when the requested placement appears: %v", err)
	}
	if calls != 2 {
		t.Fatalf("placement wait completed after %d refreshes, expected 2", calls)
	}
}

func TestUnitEcsDiskAsyncTaskRefreshFuncTerminalStatuses(t *testing.T) {
	status := "Finished"
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeTask", func(_ *Service, _ string, _ time.Duration) (map[string]interface{}, error) {
		return map[string]interface{}{"TaskId": "t-1", "TaskStatus": status, "TaskAction": "ModifyDiskDeployment", "ResourceId": "d-1"}, nil
	})
	defer patches.Reset()
	refresh := (&Service{}).AsyncTaskStateRefreshFunc("t-1", []string{"Failed"}, time.Minute)

	cases := []struct {
		status    string
		wantState string
		wantErr   bool
	}{
		{status: "Processing", wantState: "Processing"},
		{status: "Finished", wantState: "Finished"},
		{status: "Failed", wantState: "Failed", wantErr: true},
		{status: "Cancelled", wantState: "Cancelled", wantErr: true},
	}
	for _, tc := range cases {
		status = tc.status
		_, state, err := refresh()
		if state != tc.wantState {
			t.Fatalf("status %q: state = %q, want %q", tc.status, state, tc.wantState)
		}
		if tc.wantErr != (err != nil) {
			t.Fatalf("status %q: error = %v, wantErr %v", tc.status, err, tc.wantErr)
		}
	}
}

func TestUnitEcsDiskAsyncTaskRefreshFuncNotFoundBudget(t *testing.T) {
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeTask", func(_ *Service, _ string, _ time.Duration) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString("task not found")
	})
	defer patches.Reset()
	refresh := (&Service{}).AsyncTaskStateRefreshFunc("t-missing", []string{"Failed"}, 40*time.Millisecond)
	res, state, err := refresh()
	if err != nil || state != "Processing" || res == nil {
		t.Fatalf("first NotFound must stay pending within the budget, got result %#v, state %q, error %v", res, state, err)
	}
	time.Sleep(30 * time.Millisecond)
	if _, _, err := refresh(); err == nil {
		t.Fatalf("persistent NotFound must fail after the timeout-derived budget")
	}
}

func TestUnitEcsDiskAsyncTaskRefreshFuncUsesRemainingBudget(t *testing.T) {
	var budgets []time.Duration
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeTask", func(_ *Service, _ string, timeout time.Duration) (map[string]interface{}, error) {
		budgets = append(budgets, timeout)
		return map[string]interface{}{"TaskId": "t-1", "TaskStatus": "Processing"}, nil
	})
	defer patches.Reset()
	refresh := (&Service{}).AsyncTaskStateRefreshFunc("t-1", []string{"Failed"}, 200*time.Millisecond)
	if _, _, err := refresh(); err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	time.Sleep(20 * time.Millisecond)
	if _, _, err := refresh(); err != nil {
		t.Fatalf("second refresh: %v", err)
	}
	if len(budgets) != 2 {
		t.Fatalf("DescribeTask calls = %d, want 2", len(budgets))
	}
	if budgets[0] <= 0 || budgets[0] > 200*time.Millisecond {
		t.Fatalf("first DescribeTask budget = %s, want a positive remainder of 200ms", budgets[0])
	}
	if budgets[1] <= 0 || budgets[1] >= budgets[0] {
		t.Fatalf("DescribeTask budgets = %v, want a reduced remaining budget", budgets)
	}
}

func TestUnitEcsDiskDescribeTaskRejectsExhaustedBudget(t *testing.T) {
	if _, err := (&Service{}).DescribeTask("t-exhausted", 0); err != context.DeadlineExceeded {
		t.Fatalf("DescribeTask error = %v, want context.DeadlineExceeded without an RPC", err)
	}
}

func TestUnitEcsDiskDeploymentBillingOrderDecision(t *testing.T) {
	cases := []struct {
		name             string
		oldPayment       string
		newPayment       string
		chargeTypeChange bool
		deploymentChange bool
		want             bool
	}{
		{name: "pay-as-you-go to subscription migrates first", oldPayment: "PayAsYouGo", newPayment: "Subscription", chargeTypeChange: true, deploymentChange: true, want: true},
		{name: "subscription to pay-as-you-go converts billing first", oldPayment: "Subscription", newPayment: "PayAsYouGo", chargeTypeChange: true, deploymentChange: true, want: false},
		{name: "unchanged billing keeps billing step before deployment", oldPayment: "PayAsYouGo", newPayment: "PayAsYouGo", chargeTypeChange: false, deploymentChange: true, want: false},
		{name: "no deployment change does not reorder", oldPayment: "PayAsYouGo", newPayment: "Subscription", chargeTypeChange: true, deploymentChange: false, want: false},
		{name: "converting from unknown billing does not migrate first", oldPayment: "", newPayment: "Subscription", chargeTypeChange: true, deploymentChange: true, want: false},
	}
	for _, tc := range cases {
		if got := diskDeploymentFirst(tc.oldPayment, tc.newPayment, tc.chargeTypeChange, tc.deploymentChange); got != tc.want {
			t.Fatalf("%s: diskDeploymentFirst = %v, want %v", tc.name, got, tc.want)
		}
	}
}

var unitTestEndpoints sync.Map
var unitTestSignVersion sync.Map

// unitTestProviderResources supplies the schema the migrated tests inspect;
// the root alicloud package cannot be imported here.
// unitTestProviderResources returns every ECS SDKv2 resource and data-source
// schema registered in this sub-package. The disk entry is kept explicit for
// continuity; ServicePackage iteration adds the rest so that the migrated
// white-box TestUnit functions (in package ecs) and newInstanceDiff can
// resolve any ECS type by name without importing the root alicloud package
// (which would form an import cycle: alicloud -> service/ecs).
func unitTestProviderResources() map[string]*schema.Resource {
	m := map[string]*schema.Resource{
		"alicloud_ecs_disk": ResourceDisk(),
	}
	sp := ServicePackage()
	for _, r := range sp.SDKResources {
		m[r.TypeName] = r.Factory()
	}
	for _, d := range sp.SDKDataSources {
		m[d.TypeName] = d.Factory()
	}
	return m
}

// unitTestSharedClientForRegion mirrors the root test helper so the unit test
// can be skipped when no cloud credentials are configured.
func unitTestSharedClientForRegion(region string) (interface{}, error) {
	var accessKey, secretKey, securityToken string
	if accessKey = os.Getenv("ALICLOUD_ACCESS_KEY"); accessKey == "" {
		return nil, fmt.Errorf("empty ALICLOUD_ACCESS_KEY")
	}

	if secretKey = os.Getenv("ALICLOUD_SECRET_KEY"); secretKey == "" {
		return nil, fmt.Errorf("empty ALICLOUD_SECRET_KEY")
	}

	securityToken = os.Getenv("ALICLOUD_SECURITY_TOKEN")

	conf := config.Config{
		Region:      config.Region(region),
		RegionId:    region,
		AccessKey:   accessKey,
		SecretKey:   secretKey,
		Protocol:    "HTTPS",
		Endpoints:   &unitTestEndpoints,
		SignVersion: &unitTestSignVersion,
	}
	if securityToken != "" {
		conf.SecurityToken = securityToken
	}
	accountId := os.Getenv("ALICLOUD_ACCOUNT_ID")
	if accountId == "" {
		accountId = os.Getenv("ALIBABA_CLOUD_ACCOUNT_ID")
	}
	if accountId != "" {
		conf.AccountId = accountId
	}
	accountType := os.Getenv("ALICLOUD_ACCOUNT_TYPE")
	if accountType == "" {
		accountType = os.Getenv("ALIBABA_CLOUD_ACCOUNT_TYPE")
	}
	if accountType != "" {
		conf.AccountType = accountType
	}
	credentialConfig := new(credentials.Config).SetType("access_key").SetAccessKeyId(accessKey).SetAccessKeySecret(secretKey)
	if v := strings.TrimSpace(securityToken); v != "" {
		credentialConfig.SetType("sts").SetSecurityToken(v)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		return nil, err
	}
	conf.Credential = credential

	client, err := tfclient.NewClient(&conf)
	if err != nil {
		return nil, err
	}

	return client, nil
}

// newInstanceDiff mirrors the root helper for the migrated resource.
func newInstanceDiff(resourceName string, attributes, attributesDiff map[string]interface{}, state *terraform.InstanceState) (*terraform.InstanceDiff, error) {
	p := unitTestProviderResources()
	dOld, _ := schema.InternalMap(p[resourceName].Schema).Data(state, nil)
	dNew, _ := schema.InternalMap(p[resourceName].Schema).Data(state, nil)
	for key, value := range attributes {
		err := dOld.Set(key, value)
		if err != nil {
			return nil, errs.WrapErrorf(err, "[ERROR] the field %s setting error.", key)
		}
	}
	for key, value := range attributesDiff {
		attributes[key] = value
	}

	for key, value := range attributes {
		err := dNew.Set(key, value)
		if err != nil {
			return nil, errs.WrapErrorf(err, "[ERROR] the field %s setting error.", key)
		}
	}

	diff := terraform.NewInstanceDiff()
	objectKey := ""
	for _, key := range helper.MapSort(dNew.State().Attributes) {
		newValue := dNew.State().Attributes[key]
		if objectKey != "" && !strings.HasPrefix(key, objectKey) {
			objectKey = ""
		}
		if objectKey == "" {
			for _, suffix := range []string{"#", "%"} {
				if strings.HasSuffix(key, suffix) {
					objectKey = strings.TrimSuffix(key, suffix)
					break
				}
			}
		}
		oldValue, ok := dOld.State().Attributes[key]
		if ok && oldValue == newValue {
			continue
		}
		if oldValue == "" {
			for _, suffix := range []string{"#", "%"} {
				if strings.HasSuffix(key, suffix) {
					oldValue = "0"
				}
			}
		}
		diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: oldValue, New: newValue}

		if objectKey != "" {
			for removeKey, removeValue := range dOld.State().Attributes {
				if strings.HasPrefix(removeKey, objectKey) {
					if _, ok := dNew.State().Attributes[removeKey]; !ok {
						if len(strings.Split(removeKey, ".")) > 2 {
							delete(diff.Attributes, removeKey)
						} else {
							diff.Attributes[removeKey] = &terraform.ResourceAttrDiff{Old: removeValue, New: ""}
						}
					}
				}
			}
			objectKey = ""
		}
	}
	return diff, nil
}

// TestUnitEcsDiskStorageClusterIdLegacyUpgrade covers the storage_cluster_id
// backfill rules in resourceDiskRead for disks that live in a dedicated block
// storage cluster (DBSC):
//   - Read backfills the server-side placement for every disk, including a
//     legacy disk whose state never tracked storage_cluster_id, so placement
//     drift is visible; because the attribute is Optional+Computed, omitting it
//     from the config keeps the refreshed value without a diff;
//   - an explicit storage_cluster_id = "" plans an in-place migrate-out for
//     legacy, managed and freshly imported disks;
//   - a fresh terraform import backfills the server-side value so
//     ImportStateVerify sees the complete attribute set.
func TestUnitEcsDiskStorageClusterIdLegacyUpgrade(t *testing.T) {
	resource := ResourceDisk()
	meta := &tfclient.AliyunClient{}
	diskMock := func() map[string]interface{} {
		return map[string]interface{}{
			"DiskId":           "d-legacy",
			"Category":         "cloud_essd",
			"Status":           "Available",
			"CreationTime":     "2026-01-01T00:00:00Z",
			"RegionId":         "cn-shanghai",
			"ZoneId":           "cn-shanghai-f",
			"Size":             20,
			"DiskChargeType":   "PostPaid",
			"StorageClusterId": "dbsc-test",
			"Tags": map[string]interface{}{
				"Tag": []interface{}{},
			},
		}
	}
	// The original configuration of a disk that never declared
	// storage_cluster_id (the legacy upgrade scenario).
	config := map[string]interface{}{
		"zone_id":  "cn-shanghai-f",
		"category": "cloud_essd",
		"size":     20,
	}
	rawConfig := cty.ObjectVal(map[string]cty.Value{
		"zone_id":  cty.StringVal("cn-shanghai-f"),
		"category": cty.StringVal("cloud_essd"),
		"size":     cty.NumberIntVal(20),
	})
	legacyAttributes := func() map[string]string {
		return map[string]string{
			"id":          "d-legacy",
			"category":    "cloud_essd",
			"zone_id":     "cn-shanghai-f",
			"size":        "20",
			"status":      "Available",
			"create_time": "2026-01-01T00:00:00Z",
			"region_id":   "cn-shanghai",
		}
	}
	readState := func(t *testing.T, attributes map[string]string) *terraform.InstanceState {
		state := &terraform.InstanceState{
			ID:         "d-legacy",
			Attributes: attributes,
			RawConfig:  rawConfig,
			RawState: cty.ObjectVal(map[string]cty.Value{
				"id":                 cty.StringVal("d-legacy"),
				"storage_cluster_id": cty.StringVal(attributes["storage_cluster_id"]),
			}),
		}
		d, err := schema.InternalMap(resource.Schema).Data(state, nil)
		if err != nil {
			t.Fatalf("building ResourceData from state failed: %v", err)
		}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeDisk", func(_ *Service, _ string) (map[string]interface{}, error) {
			return diskMock(), nil
		})
		defer patches.Reset()
		if err := resourceDiskRead(d, meta); err != nil {
			t.Fatalf("resourceDiskRead failed: %v", err)
		}
		post := d.State()
		if post == nil {
			t.Fatalf("state disappeared after Read")
		}
		post.RawConfig = rawConfig
		return post
	}

	t.Run("legacy upgraded disk backfills the server-side storage_cluster_id without changing placement", func(t *testing.T) {
		post := readState(t, legacyAttributes())
		if got := post.Attributes["storage_cluster_id"]; got != "dbsc-test" {
			t.Fatalf("storage_cluster_id = %q after Read, want dbsc-test: refresh must backfill the server-side placement", got)
		}
		diff, err := resource.Diff(context.Background(), post, terraform.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatalf("Diff error = %v", err)
		}
		if diff != nil {
			if attr, ok := diff.Attributes["storage_cluster_id"]; ok {
				t.Fatalf("omitting storage_cluster_id must keep the refreshed placement, got %#v", attr)
			}
			if diff.RequiresNew() {
				t.Fatalf("plan after provider upgrade must not force a replacement, got %#v", diff)
			}
		}
	})

	t.Run("legacy upgraded disk with explicit empty storage_cluster_id requests an in-place migrate-out", func(t *testing.T) {
		post := readState(t, legacyAttributes())
		if got := post.Attributes["storage_cluster_id"]; got != "dbsc-test" {
			t.Fatalf("storage_cluster_id = %q after Read, want dbsc-test", got)
		}
		explicitEmpty := map[string]interface{}{
			"zone_id":            "cn-shanghai-f",
			"category":           "cloud_essd",
			"size":               20,
			"storage_cluster_id": "",
		}
		post.RawConfig = cty.ObjectVal(map[string]cty.Value{
			"zone_id":            cty.StringVal("cn-shanghai-f"),
			"category":           cty.StringVal("cloud_essd"),
			"size":               cty.NumberIntVal(20),
			"storage_cluster_id": cty.StringVal(""),
		})
		diff, err := resource.Diff(context.Background(), post, terraform.NewResourceConfigRaw(explicitEmpty), nil)
		if err != nil {
			t.Fatalf("Diff error = %v", err)
		}
		if diff == nil {
			t.Fatalf("explicit empty storage_cluster_id must produce an in-place migrate-out diff, got nil")
		}
		attr := diff.Attributes["storage_cluster_id"]
		if attr == nil || attr.RequiresNew || attr.New != "" {
			t.Fatalf("storage_cluster_id diff = %#v, want an in-place migrate-out", attr)
		}
	})

	t.Run("managed disk keeps its placement when storage_cluster_id is omitted from the config", func(t *testing.T) {
		attributes := legacyAttributes()
		attributes["storage_cluster_id"] = "dbsc-test"
		post := readState(t, attributes)
		if got := post.Attributes["storage_cluster_id"]; got != "dbsc-test" {
			t.Fatalf("storage_cluster_id = %q after Read, want dbsc-test: drift detection must keep working for managed disks", got)
		}
		diff, err := resource.Diff(context.Background(), post, terraform.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatalf("Diff error = %v", err)
		}
		if diff != nil {
			if attr, ok := diff.Attributes["storage_cluster_id"]; ok {
				t.Fatalf("omitting storage_cluster_id from the config must keep the current placement, got %#v", attr)
			}
			if diff.RequiresNew() {
				t.Fatalf("omitting storage_cluster_id must not replace the disk, got %#v", diff)
			}
		}
	})

	t.Run("explicit empty storage_cluster_id requests an in-place migrate-out", func(t *testing.T) {
		attributes := legacyAttributes()
		attributes["storage_cluster_id"] = "dbsc-test"
		post := readState(t, attributes)
		explicitEmpty := map[string]interface{}{
			"zone_id":            "cn-shanghai-f",
			"category":           "cloud_essd",
			"size":               20,
			"storage_cluster_id": "",
		}
		post.RawConfig = cty.ObjectVal(map[string]cty.Value{
			"zone_id":            cty.StringVal("cn-shanghai-f"),
			"category":           cty.StringVal("cloud_essd"),
			"size":               cty.NumberIntVal(20),
			"storage_cluster_id": cty.StringVal(""),
		})
		diff, err := resource.Diff(context.Background(), post, terraform.NewResourceConfigRaw(explicitEmpty), nil)
		if err != nil {
			t.Fatalf("Diff error = %v", err)
		}
		if diff == nil {
			t.Fatalf("explicit empty storage_cluster_id must produce an in-place migration diff, got nil")
		}
		attr := diff.Attributes["storage_cluster_id"]
		if attr == nil || attr.RequiresNew || attr.New != "" {
			t.Fatalf("storage_cluster_id diff = %#v, want an in-place migrate-out", attr)
		}
	})

	t.Run("fresh import backfills the server-side storage_cluster_id", func(t *testing.T) {
		post := readState(t, map[string]string{"id": "d-legacy"})
		if got := post.Attributes["storage_cluster_id"]; got != "dbsc-test" {
			t.Fatalf("storage_cluster_id = %q after import Read, want dbsc-test", got)
		}
	})
}

// TestUnitEcsDiskAgenticReplacementUnknownArgs covers the plan-time guard for
// replacing an existing disk with cloud_agentic_disk while a forbidden argument
// is still unknown: a replacement destroys the old disk before CreateDisk runs,
// so the conflict must fail at plan time. storage_cluster_id is required (not
// forbidden) and keeps accepting unknown references, and arguments removed from
// the configuration (absent or null) keep being merged from prior state without
// being rejected.
func TestUnitEcsDiskAgenticReplacementUnknownArgs(t *testing.T) {
	unknown := "74D93920-ED26-11E3-AC10-0800200C9A66"
	cases := []struct {
		name            string
		stateAttributes map[string]string
		config          map[string]interface{}
		wantErr         string
		wantCategoryNew bool
		wantRequiresNew bool
	}{
		{
			name: "unknown instance_id is rejected before the existing disk is destroyed",
			stateAttributes: map[string]string{
				"id":       "d-unit-test",
				"category": "cloud_essd",
				"zone_id":  "cn-shanghai-c",
				"size":     "20",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": "dp-unit-test",
				"instance_id":        unknown,
			},
			wantErr: "its value is still unknown at plan time",
		},
		{
			name: "removed instance_id with unknown storage_cluster_id still replaces the disk",
			stateAttributes: map[string]string{
				"id":          "d-unit-test",
				"category":    "cloud_essd",
				"zone_id":     "cn-shanghai-c",
				"size":        "20",
				"instance_id": "i-unit-test",
			},
			config: map[string]interface{}{
				"zone_id":            "cn-shanghai-c",
				"category":           "cloud_agentic_disk",
				"size":               20,
				"storage_cluster_id": unknown,
			},
			wantCategoryNew: true,
			wantRequiresNew: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			disk := ResourceDisk()
			rawValues := map[string]cty.Value{
				"category":           cty.NullVal(cty.String),
				"storage_cluster_id": cty.NullVal(cty.String),
				"instance_id":        cty.NullVal(cty.String),
			}
			for _, attr := range []string{"category", "storage_cluster_id", "instance_id"} {
				if v, ok := tc.config[attr].(string); ok {
					if v == unknown {
						rawValues[attr] = cty.UnknownVal(cty.String)
					} else {
						rawValues[attr] = cty.StringVal(v)
					}
				}
			}
			rawConfig := cty.ObjectVal(rawValues)
			state := &terraform.InstanceState{
				ID: "d-unit-test", Attributes: tc.stateAttributes, RawConfig: rawConfig,
				RawState: cty.ObjectVal(map[string]cty.Value{
					"id":          cty.StringVal("d-unit-test"),
					"instance_id": cty.StringVal(tc.stateAttributes["instance_id"]),
				}),
			}
			diff, err := disk.Diff(context.Background(), state, terraform.NewResourceConfigRaw(tc.config), nil)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Diff error = %v, want error containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Diff error = %v", err)
			}
			if diff == nil || !diff.RequiresNew() {
				t.Fatalf("expected a replacement diff, got %#v", diff)
			}
			categoryAttr := diff.Attributes["category"]
			if categoryAttr == nil || !categoryAttr.RequiresNew {
				t.Fatalf("category diff = %#v, want RequiresNew", categoryAttr)
			}
		})
	}
}

// TestUnitEcsDiskStorageClusterIdInstanceIdConflict covers the
// InvalidStorageClusterId.ConflictWithInstanceId contract: storage_cluster_id
// and instance_id cannot both be configured, both at plan time (raw
// configuration only, so instance_id written into the state by
// alicloud_ecs_disk_attachment is not a conflict) and as an apply-time guard
// before CreateDisk.
func TestUnitEcsDiskStorageClusterIdInstanceIdConflict(t *testing.T) {
	resource := ResourceDisk()

	t.Run("ordinary disk with both storage_cluster_id and instance_id is rejected at plan time", func(t *testing.T) {
		config := map[string]interface{}{
			"zone_id":            "cn-shanghai-c",
			"category":           "cloud_essd",
			"size":               20,
			"storage_cluster_id": "dbsc-test",
			"instance_id":        "i-unit-test",
		}
		rawConfig := cty.ObjectVal(map[string]cty.Value{
			"category":           cty.StringVal("cloud_essd"),
			"storage_cluster_id": cty.StringVal("dbsc-test"),
			"instance_id":        cty.StringVal("i-unit-test"),
		})
		state := &terraform.InstanceState{RawConfig: rawConfig}
		_, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
		if err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
			t.Fatalf("Diff error = %v, want error containing %q", err, "mutually exclusive")
		}
	})

	t.Run("ordinary disk with both storage_cluster_id and instance_id is rejected before CreateDisk", func(t *testing.T) {
		d, err := schema.InternalMap(resource.Schema).Data(nil, nil)
		if err != nil {
			t.Fatalf("building ResourceData failed: %v", err)
		}
		for key, value := range map[string]interface{}{
			"zone_id":            "cn-shanghai-c",
			"category":           "cloud_essd",
			"size":               20,
			"storage_cluster_id": "dbsc-test",
			"instance_id":        "i-unit-test",
		} {
			if err := d.Set(key, value); err != nil {
				t.Fatalf("setting %s failed: %v", key, err)
			}
		}
		// The guard fires before any RPC, so no client is needed.
		err = resourceDiskCreate(d, &tfclient.AliyunClient{})
		if err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
			t.Fatalf("resourceDiskCreate error = %v, want error containing %q", err, "mutually exclusive")
		}
	})

	t.Run("existing ordinary disk allows storage_cluster_id change with instance_id configured", func(t *testing.T) {
		config := map[string]interface{}{
			"zone_id":            "cn-shanghai-c",
			"category":           "cloud_essd",
			"size":               20,
			"storage_cluster_id": "dbsc-new",
			"instance_id":        "i-unit-test",
		}
		rawConfig := cty.ObjectVal(map[string]cty.Value{
			"category":           cty.StringVal("cloud_essd"),
			"storage_cluster_id": cty.StringVal("dbsc-new"),
			"instance_id":        cty.StringVal("i-unit-test"),
		})
		state := &terraform.InstanceState{
			ID: "d-unit-test",
			Attributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_essd",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"instance_id":        "i-unit-test",
				"storage_cluster_id": "dbsc-old",
			},
			RawConfig: rawConfig,
			RawState: cty.ObjectVal(map[string]cty.Value{
				"id":                 cty.StringVal("d-unit-test"),
				"instance_id":        cty.StringVal("i-unit-test"),
				"storage_cluster_id": cty.StringVal("dbsc-old"),
			}),
		}
		diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatalf("Diff error = %v, want an allowed in-place migration", err)
		}
		if diff == nil || diff.RequiresNew() {
			t.Fatalf("expected an in-place migration diff, got %#v", diff)
		}
		attr := diff.Attributes["storage_cluster_id"]
		if attr == nil || attr.RequiresNew || attr.New != "dbsc-new" {
			t.Fatalf("storage_cluster_id diff = %#v, want an in-place update to dbsc-new", attr)
		}
	})

	t.Run("replacement with both storage_cluster_id and instance_id is rejected at plan time", func(t *testing.T) {
		config := map[string]interface{}{
			"zone_id":            "cn-shanghai-d",
			"category":           "cloud_essd",
			"size":               20,
			"storage_cluster_id": "dbsc-new",
			"instance_id":        "i-unit-test",
		}
		rawConfig := cty.ObjectVal(map[string]cty.Value{
			"category":           cty.StringVal("cloud_essd"),
			"storage_cluster_id": cty.StringVal("dbsc-new"),
			"instance_id":        cty.StringVal("i-unit-test"),
		})
		state := &terraform.InstanceState{
			ID: "d-unit-test",
			Attributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_essd",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"instance_id":        "i-unit-test",
				"storage_cluster_id": "dbsc-old",
			},
			RawConfig: rawConfig,
			RawState: cty.ObjectVal(map[string]cty.Value{
				"id":                 cty.StringVal("d-unit-test"),
				"instance_id":        cty.StringVal("i-unit-test"),
				"storage_cluster_id": cty.StringVal("dbsc-old"),
			}),
		}
		_, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
		if err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
			t.Fatalf("Diff error = %v, want error containing %q", err, "mutually exclusive")
		}
	})

	t.Run("instance_id only in state from alicloud_ecs_disk_attachment is not a conflict", func(t *testing.T) {
		config := map[string]interface{}{
			"zone_id":            "cn-shanghai-c",
			"category":           "cloud_essd",
			"size":               20,
			"storage_cluster_id": "dbsc-test",
		}
		rawConfig := cty.ObjectVal(map[string]cty.Value{
			"category":           cty.StringVal("cloud_essd"),
			"storage_cluster_id": cty.StringVal("dbsc-test"),
			"instance_id":        cty.NullVal(cty.String),
		})
		state := &terraform.InstanceState{
			ID: "d-unit-test",
			Attributes: map[string]string{
				"id":                 "d-unit-test",
				"category":           "cloud_essd",
				"zone_id":            "cn-shanghai-c",
				"size":               "20",
				"instance_id":        "i-attached",
				"storage_cluster_id": "",
			},
			RawConfig: rawConfig,
			RawState: cty.ObjectVal(map[string]cty.Value{
				"id":                 cty.StringVal("d-unit-test"),
				"instance_id":        cty.StringVal("i-attached"),
				"storage_cluster_id": cty.StringVal(""),
			}),
		}
		diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatalf("Diff error = %v", err)
		}
		if diff == nil {
			t.Fatalf("expected a diff that sets storage_cluster_id, got nil")
		}
		attr := diff.Attributes["storage_cluster_id"]
		if attr == nil || attr.RequiresNew || attr.New != "dbsc-test" {
			t.Fatalf("storage_cluster_id diff = %#v, want an in-place update to dbsc-test", attr)
		}
	})
}

// TestUnitEcsDiskRawConfigPresence covers the type-agnostic raw configuration
// helper used by the agentic replacement guard: null and absent values are not
// present, unresolved references of any attribute type are present but
// unknown, and known values of every type are reported as known.
func TestUnitEcsDiskRawConfigPresence(t *testing.T) {
	raw := cty.ObjectVal(map[string]cty.Value{
		"known_string":   cty.StringVal("v"),
		"unknown_string": cty.UnknownVal(cty.String),
		"null_string":    cty.NullVal(cty.String),
		"known_number":   cty.NumberIntVal(100),
		"unknown_number": cty.UnknownVal(cty.Number),
		"known_bool":     cty.False,
		"unknown_bool":   cty.UnknownVal(cty.Bool),
	})

	cases := []struct {
		attr    string
		present bool
		known   bool
	}{
		{attr: "known_string", present: true, known: true},
		{attr: "unknown_string", present: true, known: false},
		{attr: "null_string", present: false, known: false},
		{attr: "known_number", present: true, known: true},
		{attr: "unknown_number", present: true, known: false},
		{attr: "known_bool", present: true, known: true},
		{attr: "unknown_bool", present: true, known: false},
		{attr: "missing", present: false, known: false},
	}
	for _, tc := range cases {
		present, known := diskRawConfigPresence(raw, tc.attr)
		if present != tc.present || known != tc.known {
			t.Fatalf("diskRawConfigPresence(%q) = (present=%v, known=%v), want (present=%v, known=%v)", tc.attr, present, known, tc.present, tc.known)
		}
	}

	if present, known := diskRawConfigPresence(cty.NilVal, "known_string"); present || known {
		t.Fatalf("diskRawConfigPresence(NilVal) = (present=%v, known=%v), want both false", present, known)
	}
}
