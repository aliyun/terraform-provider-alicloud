package cloudsso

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
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	sweep "github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

// TestUnitAliCloudCloudSSOAccessAssignment mock-driven unit test; lives in the internal
// cloudsso package so it can call the unexported CRUD funcs.
func TestUnitAliCloudCloudSSOAccessAssignment(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_cloud_sso_access_assignment"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_cloud_sso_access_assignment"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"directory_id":            "CreateAccessAssignmentValue",
		"access_configuration_id": "CreateAccessAssignmentValue",
		"principal_id":            "CreateAccessAssignmentValue",
		"principal_type":          "CreateAccessAssignmentValue",
		"target_id":               "CreateAccessAssignmentValue",
		"target_type":             "CreateAccessAssignmentValue",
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
		// ListAccessAssignments
		"AccessAssignments": []interface{}{
			map[string]interface{}{
				"PrincipalId":           "CreateAccessAssignmentValue",
				"DirectoryId":           "CreateAccessAssignmentValue",
				"AccessConfigurationId": "CreateAccessAssignmentValue",
				"TargetType":            "CreateAccessAssignmentValue",
				"TargetId":              "CreateAccessAssignmentValue",
				"PrincipalType":         "CreateAccessAssignmentValue",
			},
		},
		"Task": map[string]interface{}{
			"TaskId": "CreateAccessAssignmentValue",
		},
		"TaskStatus": map[string]interface{}{
			"Status": "Success",
		},
	}
	CreateMockResponse := map[string]interface{}{
		// CreateAccessAssignment
		"Task": map[string]interface{}{
			"TaskId": "CreateAccessAssignmentValue",
		},
	}
	ReadMockResponseDiff := map[string]interface{}{}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_cloud_sso_access_assignment", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	t.Run("Create", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCloudssoClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudCloudSSOAccessAssignmentCreate(dInit, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		ReadMockResponseDiff = map[string]interface{}{
			// ListAccessAssignments Response
			"Task": map[string]interface{}{
				"TaskId": "CreateAccessAssignmentValue",
			},
		}
		errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1 // a counter used to cover retry scenario; the same below
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "CreateAccessAssignment" {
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
			err := resourceAliCloudCloudSSOAccessAssignmentCreate(dInit, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			default:
				assert.Nil(t, err)
				dCompare, _ := schema.InternalMap(p["alicloud_cloud_sso_access_assignment"].Schema).Data(dInit.State(), nil)
				for key, value := range attributes {
					_ = dCompare.Set(key, value)
				}
				assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
			}
			if retryIndex >= len(errorCodes)-1 {
				break
			}
		}
	})

	// Update
	t.Run("Update", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCloudssoClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudCloudSSOAccessAssignmentUpdate(dExisted, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	// Read
	t.Run("Read", func(t *testing.T) {
		attributesDiff := map[string]interface{}{}
		diff, err := newInstanceDiff("alicloud_cloud_sso_access_assignment", attributes, attributesDiff, dInit.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(p["alicloud_cloud_sso_access_assignment"].Schema).Data(dInit.State(), diff)
		errorCodes := []string{"NonRetryableError", "Throttling", "nil", "{}"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "ListAccessAssignments" {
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
			err := resourceAliCloudCloudSSOAccessAssignmentRead(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			case "{}":
				assert.Nil(t, err)
			}
		}
	})

	// Delete
	t.Run("Delete", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCloudssoClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudCloudSSOAccessAssignmentDelete(dExisted, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		attributesDiff := map[string]interface{}{}
		diff, err := newInstanceDiff("alicloud_cloud_sso_access_assignment", attributes, attributesDiff, dInit.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(p["alicloud_cloud_sso_access_assignment"].Schema).Data(dInit.State(), diff)
		errorCodes := []string{"NonRetryableError", "Throttling", "OperationConflict.Task", "DeletionConflict.AccessConfigurationProvisioning.AccessAssignment", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "DeleteAccessAssignment" {
					switch errorCode {
					case "NonRetryableError":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if errorCodes[retryIndex] == "nil" {
							ReadMockResponse = map[string]interface{}{
								"Task": map[string]interface{}{
									"TaskId": "CreateAccessAssignmentValue",
								},
								"TaskStatus": map[string]interface{}{
									"Status": "Success",
								},
							}
							return ReadMockResponse, nil
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceAliCloudCloudSSOAccessAssignmentDelete(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			case "nil":
				assert.Nil(t, err)
			}

		}
	})
}

func TestUnitAliCloudCloudSSOAccessAssignmentOriginTargetId(t *testing.T) {
	p := unitTestProviderResources()
	schemaMap := p["alicloud_cloud_sso_access_assignment"].Schema
	baseAttributes := map[string]interface{}{
		"directory_id":            "d-1234567890",
		"access_configuration_id": "ac-1234567890",
		"principal_type":          "User",
		"principal_id":            "u-1234567890",
		"target_type":             "RD-Account",
		"target_id":               "1142405247840000",
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
	}
	rawClient = rawClient.(*tfclient.AliyunClient)

	cases := []struct {
		name               string
		configuredOriginId string
		serverOriginId     string
	}{
		{name: "configured", configuredOriginId: "1142405247840001", serverOriginId: "1142405247840001"},
		{name: "omitted", configuredOriginId: "", serverOriginId: "1142405247840002"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, _ := schema.InternalMap(schemaMap).Data(nil, nil)
			d.MarkNewResource()
			for key, value := range baseAttributes {
				assert.Nil(t, d.Set(key, value))
			}
			if tc.configuredOriginId != "" {
				assert.Nil(t, d.Set("origin_target_id", tc.configuredOriginId))
			}
			var createRequest map[string]interface{}
			var deleteRequest map[string]interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, product, version, apiName string, query map[string]interface{}, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
				switch apiName {
				case "CreateAccessAssignment":
					createRequest = body
					return map[string]interface{}{"Task": map[string]interface{}{
						"TaskId":                "t-123",
						"AccessConfigurationId": "ac-1234567890",
						"TargetType":            "RD-Account",
						"TargetId":              "1142405247840000",
						"PrincipalType":         "User",
						"PrincipalId":           "u-1234567890",
						"OriginTargetId":        tc.serverOriginId,
					}}, nil
				case "GetTaskStatus":
					return map[string]interface{}{"TaskStatus": map[string]interface{}{"Status": "Success"}}, nil
				case "ListAccessAssignments":
					return map[string]interface{}{"AccessAssignments": []interface{}{map[string]interface{}{
						"AccessConfigurationId": "ac-1234567890",
						"TargetType":            "RD-Account",
						"TargetId":              "1142405247840000",
						"PrincipalType":         "User",
						"PrincipalId":           "u-1234567890",
						"CreateTime":            "2027-01-01T00:00:00Z",
						"OriginTargetId":        tc.serverOriginId,
					}}}, nil
				case "DeleteAccessAssignment":
					deleteRequest = body
					return map[string]interface{}{"Task": map[string]interface{}{"TaskId": "t-124"}}, nil
				}
				return map[string]interface{}{}, nil
			})
			assert.Nil(t, resourceAliCloudCloudSSOAccessAssignmentCreate(d, rawClient))
			if tc.configuredOriginId == "" {
				_, ok := createRequest["OriginTargetId"]
				assert.False(t, ok)
			} else {
				assert.Equal(t, tc.configuredOriginId, createRequest["OriginTargetId"])
			}
			assert.Equal(t, tc.serverOriginId, d.Get("origin_target_id"))
			assert.Nil(t, resourceAliCloudCloudSSOAccessAssignmentDelete(d, rawClient))
			expectedDeleteOrigin := tc.configuredOriginId
			if expectedDeleteOrigin == "" {
				expectedDeleteOrigin = tc.serverOriginId
			}
			assert.Equal(t, expectedDeleteOrigin, deleteRequest["OriginTargetId"])
			patches.Reset()
		})
	}
}
