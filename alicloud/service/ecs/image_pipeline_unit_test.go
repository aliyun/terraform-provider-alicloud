package ecs

// White-box unit test for alicloud_ecs_image_pipeline, split out of the external
// ecs_test file. This test calls unexported CRUD funcs (resourceEcsImagePipeline
// Create/Read/Delete), newInstanceDiff and the mapMerge/String aliases, so it
// must live in the internal package ecs test binary (mirroring disk_unit_test.go).
// Provider().ResourcesMap / sharedClientForRegion are replaced with the
// package-internal unitTestProviderResources / unitTestSharedClientForRegion
// copies to avoid importing acctest (import cycle: alicloud -> service/ecs).

import (
	"log"
	"os"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func TestUnitAlicloudEcsImagePipeline(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_ecs_image_pipeline"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_ecs_image_pipeline"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"base_image_type":            "CreateEcsImagePipelineValue",
		"name":                       "CreateEcsImagePipelineValue",
		"description":                "CreateEcsImagePipelineValue",
		"system_disk_size":           40,
		"vswitch_id":                 "CreateEcsImagePipelineValue",
		"image_name":                 "CreateEcsImagePipelineValue",
		"delete_instance_on_failure": true,
		"internet_max_bandwidth_out": 20,
		"to_region_id":               []string{"CreateEcsImagePipelineValue"},
		"add_account":                []string{"CreateEcsImagePipelineValue"},
		"instance_type":              "CreateEcsImagePipelineValue",
		"base_image":                 "CreateEcsImagePipelineValue",
		"build_content":              "CreateEcsImagePipelineValue",
		"resource_group_id":          "CreateEcsImagePipelineValue",
		"tags":                       map[string]interface{}{"TestKey": "TestValue"},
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
		"ImagePipeline": map[string]interface{}{
			"ImagePipelineSet": []interface{}{
				map[string]interface{}{
					"Description":     "CreateEcsImagePipelineValue",
					"BaseImageType":   "CreateEcsImagePipelineValue",
					"ResourceGroupId": "CreateEcsImagePipelineValue",
					"SystemDiskSize":  40,
					"ImagePipelineId": "CreateEcsImagePipelineValue",
					"VSwitchId":       "CreateEcsImagePipelineValue",
					"ToRegionIds": map[string]interface{}{
						"ToRegionId": []interface{}{
							"CreateEcsImagePipelineValue",
						},
					},
					"Name":                    "CreateEcsImagePipelineValue",
					"DeleteInstanceOnFailure": true,
					"ImageName":               "CreateEcsImagePipelineValue",
					"AddAccounts": map[string]interface{}{
						"AddAccount": []interface{}{
							"CreateEcsImagePipelineValue",
						},
					},
					"InternetMaxBandwidthOut": 20,
					"CreationTime":            "CreateEcsImagePipelineValue",
					"InstanceType":            "CreateEcsImagePipelineValue",
					"BaseImage":               "CreateEcsImagePipelineValue",
					"BuildContent":            "CreateEcsImagePipelineValue",
					"Tags": map[string]interface{}{
						"Tag": []interface{}{
							map[string]interface{}{
								"TagKey":   "TestKey",
								"TagValue": "TestValue",
							},
						},
					},
				},
			},
		},
	}
	CreateMockResponse := map[string]interface{}{}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ecs_image_pipeline", errorCode))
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
	err = resourceEcsImagePipelineCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateImagePipeline" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						_, _ = successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceEcsImagePipelineCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_image_pipeline"].Schema).Data(dInit.State(), nil)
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
	attributesDiff := map[string]interface{}{}
	diff, err := newInstanceDiff("alicloud_ecs_image_pipeline", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_image_pipeline"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeImagePipelines" {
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
		err := resourceEcsImagePipelineRead(dExisted, rawClient)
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
	err = resourceEcsImagePipelineDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_ecs_image_pipeline", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_image_pipeline"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteImagePipeline" {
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
		err := resourceEcsImagePipelineDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

func TestUnitAliCloudEcsImagePipelineOptionBlockExpansion(t *testing.T) {
	expanders := []func(map[string]interface{}, interface{}){
		expandImagePipelineAdvancedOptions,
		expandImagePipelineImageOptions,
		expandImagePipelineImageSecurityOptions,
		expandImagePipelineImportImageOptions,
	}
	for _, expand := range expanders {
		request := map[string]interface{}{}
		expand(request, nil)
		expand(request, map[string]interface{}{})
		if len(request) != 0 {
			t.Fatalf("empty option block produced request entries: %v", request)
		}
	}

	request := map[string]interface{}{}
	expandImagePipelineAdvancedOptions(request, map[string]interface{}{
		"retain_cloud_assistant": false,
		"image_name_suffix":      "",
	})
	if len(request) != 0 {
		t.Fatalf("zero-valued advanced options produced request entries: %v", request)
	}
	expandImagePipelineAdvancedOptions(request, map[string]interface{}{
		"retain_cloud_assistant": true,
		"image_name_suffix":      "disable",
	})
	if request["AdvancedOptions.RetainCloudAssistant"] != true {
		t.Fatalf("expected retain cloud assistant true, got %v", request["AdvancedOptions.RetainCloudAssistant"])
	}
	if request["AdvancedOptions.ImageNameSuffix"] != "disable" {
		t.Fatalf("expected image name suffix disable, got %v", request["AdvancedOptions.ImageNameSuffix"])
	}

	request = map[string]interface{}{}
	expandImagePipelineImageSecurityOptions(request, map[string]interface{}{"security_scan_mode": "agentless"})
	if request["ImageSecurityOptions.SecurityScanMode"] != "agentless" {
		t.Fatalf("expected security scan mode agentless, got %v", request["ImageSecurityOptions.SecurityScanMode"])
	}

	request = map[string]interface{}{}
	expandImagePipelineImageOptions(request, map[string]interface{}{
		"image_name":     "image-name",
		"image_features": []interface{}{nil},
		"image_tags":     nil,
	})
	if request["ImageOptions.ImageName"] != "image-name" {
		t.Fatalf("expected image name image-name, got %v", request["ImageOptions.ImageName"])
	}
	if len(request) != 1 {
		t.Fatalf("expected only image name request entry, got %v", request)
	}

	request = map[string]interface{}{}
	expandImagePipelineImportImageOptions(request, map[string]interface{}{
		"disk_device_mappings": []interface{}{nil, map[string]interface{}{
			"disk_image_size": 40,
			"oss_bucket":      "bucket",
			"oss_object":      "object",
			"format":          "RAW",
		}},
		"features":              []interface{}{nil},
		"import_image_tags":     nil,
		"retain_imported_image": false,
		"retention_strategy":    "RetainNever",
		"role_name":             "role-name",
	})
	if request["ImportImageOptions.DiskDeviceMappings.1.DiskImageSize"] != 40 {
		t.Fatalf("expected disk image size 40, got %v", request["ImportImageOptions.DiskDeviceMappings.1.DiskImageSize"])
	}
	if request["ImportImageOptions.DiskDeviceMappings.1.OSSBucket"] != "bucket" {
		t.Fatalf("expected oss bucket, got %v", request["ImportImageOptions.DiskDeviceMappings.1.OSSBucket"])
	}
	if request["ImportImageOptions.RoleName"] != "role-name" {
		t.Fatalf("expected role name, got %v", request["ImportImageOptions.RoleName"])
	}
	if request["ImportImageOptions.RetentionStrategy"] != "RetainNever" {
		t.Fatalf("expected retention strategy, got %v", request["ImportImageOptions.RetentionStrategy"])
	}
	if _, ok := request["ImportImageOptions.RetainImportedImage"]; ok {
		t.Fatalf("expected retain imported image false to be omitted")
	}

	request = map[string]interface{}{}
	expandImagePipelineImportImageOptions(request, map[string]interface{}{
		"retain_imported_image": true,
	})
	if request["ImportImageOptions.RetainImportedImage"] != true {
		t.Fatalf("expected retain imported image true, got %v", request["ImportImageOptions.RetainImportedImage"])
	}
}
