package mse

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// unitTestProviderResources supplies the schema the migrated unit tests inspect;
// the root alicloud package cannot be imported here (stock-method-disposition #4
// test-side equivalent).
func unitTestProviderResources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"alicloud_mse_cluster":          ResourceMseCluster(),
		"alicloud_mse_gateway":          ResourceMseGateway(),
		"alicloud_mse_znode":            ResourceMseZnode(),
		"alicloud_mse_engine_namespace": ResourceMseEngineNamespace(),
		"alicloud_mse_nacos_config":     ResourceMseNacosConfig(),
	}
}

var unitTestEndpoints sync.Map
var unitTestSignVersion sync.Map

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

// newInstanceDiff mirrors the root helper for the migrated resources.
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

func TestUnitAlicloudMSECluster(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_mse_cluster"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_mse_cluster"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"cluster_specification": "CreateClusterValue",
		"cluster_type":          "CreateClusterValue",
		"cluster_version":       "CreateClusterValue",
		"instance_count":        3,
		"net_type":              "CreateClusterValue",
		"vswitch_id":            "CreateClusterValue",
		"pub_network_flow":      "1",
		"cluster_alias_name":    "CreateClusterValue",
		"mse_version":           "CreateClusterValue",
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
		// QueryClusterDetail
		"Data": map[string]interface{}{
			"ClusterType":         "CreateClusterValue",
			"InstanceCount":       3,
			"PubNetworkFlow":      "1",
			"InitStatus":          "INIT_SUCCESS",
			"ClusterId":           "CreateClusterValue",
			"MseVersion":          "CreateClusterValue",
			"NetType":             "CreateClusterValue",
			"VSwitchId":           "CreateClusterValue",
			"OrderClusterVersion": "CreateClusterValue",
			"ClusterAliasName":    "CreateClusterValue",
		},
		"VSwitchId":  "CreateClusterValue",
		"VpcId":      "CreateClusterValue",
		"InstanceId": "CreateClusterValue",
		"Success":    "true",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateCluster
		"VSwitchId":  "CreateClusterValue",
		"VpcId":      "CreateClusterValue",
		"InstanceId": "CreateClusterValue",
		"Success":    "true",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_mse_cluster", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseClusterCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// QueryClusterDetail Response
		"VSwitchId":  "CreateClusterValue",
		"VpcId":      "CreateClusterValue",
		"InstanceId": "CreateClusterValue",
		"Success":    "true",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateCluster" {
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
		err := resourceAlicloudMseClusterCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_mse_cluster"].Schema).Data(dInit.State(), nil)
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
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseClusterUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// UpdateAcl
	attributesDiff := map[string]interface{}{
		"acl_entry_list": []string{"UpdateAclValue"},
	}
	diff, err := newInstanceDiff("alicloud_mse_cluster", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_mse_cluster"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// QueryClusterDetail
		"Success": "true",
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateAcl" {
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
		err := resourceAlicloudMseClusterUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_mse_cluster"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// UpdateCluster
	attributesDiff = map[string]interface{}{
		"cluster_alias_name": "UpdateCluster",
	}
	diff, err = newInstanceDiff("alicloud_mse_cluster", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_mse_cluster"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// QueryClusterDetail
		"Data": map[string]interface{}{
			"ClusterAliasName": "UpdateCluster",
		},
		"Success": "true",
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateCluster" {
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
		err := resourceAlicloudMseClusterUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_mse_cluster"].Schema).Data(dExisted.State(), nil)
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
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "QueryClusterDetail" {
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
		err := resourceAlicloudMseClusterRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseClusterDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteCluster" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{
							"Data": map[string]interface{}{
								"InitStatus": "DESTROY_SUCCESS",
							},
							"Success": "true",
						}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudMseClusterDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

func TestUnitAlicloudMSEEngineNamespace(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"instance_id":         "CreateMseEngineNamespaceValue",
		"namespace_show_name": "CreateMseEngineNamespaceValue",
		"namespace_id":        "CreateMseEngineNamespaceValue",
		"accept_language":     "CreateMseEngineNamespaceValue",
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
		"Data": []interface{}{
			map[string]interface{}{
				"Type":              0,
				"Quota":             10000,
				"ConfigCount":       0,
				"NamespaceShowName": "CreateMseEngineNamespaceValue",
				"Namespace":         "CreateMseEngineNamespaceValue",
				"ServiceCount":      0,
			},
		},
	}
	CreateMockResponse := map[string]interface{}{}
	ClusterMockResponse := map[string]interface{}{
		"Data": map[string]interface{}{
			"ClusterId": "CreateMseEngineNamespaceValue",
		},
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
		return nil, &tea.SDKError{
			Code:       helper.String("NotFound"),
			Data:       helper.String("InvalidParameter: " + errorCode),
			Message:    helper.String("InvalidParameter: " + errorCode),
			StatusCode: tea.Int(404),
		}
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseEngineNamespaceCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateEngineNamespace" {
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
			if *action == "QueryClusterDetail" {
				return ClusterMockResponse, nil
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudMseEngineNamespaceCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(dInit.State(), nil)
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
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseEngineNamespaceUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"namespace_show_name": "UpdateMseEngineNamespaceValue",
		"accept_language":     "UpdateMseEngineNamespaceValue",
	}
	diff, err := newInstanceDiff("alicloud_mse_engine_namespace", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"Data": []interface{}{
			map[string]interface{}{
				"Type":              0,
				"Quota":             10000,
				"ConfigCount":       0,
				"NamespaceShowName": "UpdateMseEngineNamespaceValue",
				"Namespace":         "CreateMseEngineNamespaceValue",
				"ServiceCount":      0,
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateEngineNamespace" {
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
			if *action == "QueryClusterDetail" {
				return ClusterMockResponse, nil
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudMseEngineNamespaceUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(dExisted.State(), nil)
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
	diff, err = newInstanceDiff("alicloud_mse_engine_namespace", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ListEngineNamespaces" {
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
			if *action == "QueryClusterDetail" {
				return ClusterMockResponse, nil
			}
			return ReadMockResponse, nil
		})
		err := resourceAlicloudMseEngineNamespaceRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError", "{}":
			assert.NotNil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseEngineNamespaceDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_mse_engine_namespace", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteEngineNamespace" {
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
		err := resourceAlicloudMseEngineNamespaceDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

func newMseUnitTestClient(t *testing.T) *tfclient.AliyunClient {
	t.Helper()
	endpoints := new(sync.Map)
	endpoints.Store("mse", "mse.cn-hangzhou.aliyuncs.com")
	credentialConfig := new(credentials.Config).SetType("access_key").SetAccessKeyId("test-access-key").SetAccessKeySecret("test-secret-key")
	testCredential, credErr := credentials.NewCredential(credentialConfig)
	assert.Nil(t, credErr)
	providerConfig := config.Config{
		Region:               config.Region("cn-hangzhou"),
		RegionId:             "cn-hangzhou",
		Protocol:             "HTTPS",
		AccessKey:            "test-access-key",
		SecretKey:            "test-secret-key",
		AccountType:          "Domestic",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		Credential:           testCredential,
	}
	aliyunClient, err := tfclient.NewClient(&providerConfig)
	assert.Nil(t, err)
	return aliyunClient
}

func mseNamespaceListResponse(namespaces ...string) map[string]interface{} {
	items := make([]interface{}, 0, len(namespaces))
	for _, namespace := range namespaces {
		items = append(items, map[string]interface{}{
			"Type":              0,
			"Quota":             10000,
			"ConfigCount":       0,
			"NamespaceShowName": "show-" + namespace,
			"Namespace":         namespace,
			"ServiceCount":      0,
		})
	}
	return map[string]interface{}{
		"Code":    "0",
		"Success": true,
		"Data":    items,
	}
}

func mseStatusError(statusCode int, code, message string) error {
	return &tea.SDKError{
		Code:       helper.String(code),
		Data:       helper.String(message),
		Message:    helper.String(message),
		StatusCode: tea.Int(statusCode),
	}
}

func TestUnitAlicloudMSEEngineNamespaceReadErrorContract(t *testing.T) {
	p := unitTestProviderResources()
	const (
		resourceId  = "mse-cn-hangzhou-1:ns-1"
		namespaceId = "ns-1"
		instanceId  = "mse-cn-hangzhou-1"
	)

	existingNamespaceData := func(t *testing.T) *schema.ResourceData {
		t.Helper()
		d, err := schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(nil, nil)
		assert.Nil(t, err)
		d.SetId(resourceId)
		return d
	}
	readWithMock := func(t *testing.T, d *schema.ResourceData, respond func(action string) (map[string]interface{}, error)) error {
		t.Helper()
		aliyunClient := newMseUnitTestClient(t)
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return respond(*action)
		})
		defer patches.Reset()
		return resourceAlicloudMseEngineNamespaceRead(d, aliyunClient)
	}

	t.Run("healthy refresh reads the namespace and cluster", func(t *testing.T) {
		d := existingNamespaceData(t)
		err := readWithMock(t, d, func(action string) (map[string]interface{}, error) {
			switch action {
			case "ListEngineNamespaces":
				return mseNamespaceListResponse(namespaceId), nil
			case "QueryClusterDetail":
				return map[string]interface{}{
					"Code":    "0",
					"Success": true,
					"Data":    map[string]interface{}{"ClusterId": "mse-cluster-1"},
				}, nil
			}
			t.Fatalf("unexpected action %s", action)
			return nil, nil
		})
		assert.Nil(t, err)
		assert.Equal(t, resourceId, d.Id())
		assert.Equal(t, namespaceId, d.Get("namespace_id"))
		assert.Equal(t, instanceId, d.Get("instance_id"))
		assert.Equal(t, "mse-cluster-1", d.Get("cluster_id"))
		assert.Equal(t, "show-ns-1", d.Get("namespace_show_name"))
	})

	nonAbsenceCases := []struct {
		name    string
		respond func(action string) (map[string]interface{}, error)
		want    string
	}{
		{
			name: "400 InternalError",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, mseStatusError(400, "InternalError", "InternalError")
			},
			want: "InternalError",
		},
		{
			name: "500 InternalError",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, mseStatusError(500, "InternalError", "InternalError")
			},
			want: "InternalError",
		},
		{
			name: "400 InvalidParameter",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, mseStatusError(400, "InvalidParameter", "InvalidParameter")
			},
			want: "InvalidParameter",
		},
		{
			name: "typed 404 NotFound is not a declared ListEngineNamespaces absence",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, mseStatusError(404, "NotFound", "InvalidParameter: engine namespace not found")
			},
			want: "NotFound",
		},
		{
			name: "400 InvalidParameter with unrelated not-exist wording",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, mseStatusError(400, "InvalidParameter", "Parameter error: namespace group not exist")
			},
			want: "InvalidParameter",
		},
		{
			name: "403 NoPermission with InvalidParameter and not-exist payload text",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, &tea.SDKError{
					Code:       helper.String("NoPermission"),
					Data:       helper.String(`{"Code":"InvalidParameter","Message":"target resource not exist"}`),
					Message:    helper.String("NoPermission: target resource not exist"),
					StatusCode: tea.Int(403),
				}
			},
			want: "NoPermission",
		},
		{
			name: "500 InternalError nested payload with InvalidParameter and target-absent text",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, &tea.SDKError{
					Code:       helper.String("InternalError"),
					Data:       helper.String(`{"Detail":{"Code":"InvalidParameter","Message":"Parameter error:目标不存在"}}`),
					Message:    helper.String("InternalError: Parameter error:目标不存在"),
					StatusCode: tea.Int(500),
				}
			},
			want: "InternalError",
		},
		{
			name: "400 InvalidParameter whose message embeds target-absent text",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, &tea.SDKError{
					Code:       helper.String("InvalidParameter"),
					Data:       helper.String(`{"Code":"InvalidParameter","Message":"Parameter error:目标不存在"}`),
					Message:    helper.String("code: 400, Parameter error:目标不存在; role not exist"),
					StatusCode: tea.Int(400),
				}
			},
			want: "InvalidParameter",
		},
		{
			name: "200 Success=false",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return map[string]interface{}{"Code": "0", "Success": false, "Message": "AccessDenied: request rejected"}, nil
			},
			want: "AccessDenied",
		},
		{
			name: "2xx body Code 404 is not transport absence",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, &tea.SDKError{
					Code:       helper.String("404"),
					Data:       helper.String("InvalidParameter: not found"),
					Message:    helper.String("InvalidParameter: not found"),
					StatusCode: tea.Int(200),
				}
			},
			want: "404",
		},
	}
	for _, tc := range nonAbsenceCases {
		t.Run("non-absence error "+tc.name+" keeps state", func(t *testing.T) {
			d := existingNamespaceData(t)
			err := readWithMock(t, d, tc.respond)
			assert.NotNil(t, err)
			assert.Equal(t, resourceId, d.Id())
			assert.False(t, errs.IsProviderNotFound(err))
			assert.Contains(t, err.Error(), tc.want)
		})
	}

	absenceCases := []struct {
		name    string
		respond func(action string) (map[string]interface{}, error)
	}{
		{
			name: "empty namespace list",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return mseNamespaceListResponse(), nil
			},
		},
		{
			name: "target namespace missing from list",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return mseNamespaceListResponse("other-namespace"), nil
			},
		},
		{
			name: "deleted-instance InvalidParameter target-absent response",
			respond: func(action string) (map[string]interface{}, error) {
				assert.Equal(t, "ListEngineNamespaces", action)
				return nil, &tea.SDKError{
					Code:       helper.String("InvalidParameter"),
					Data:       helper.String(`{"Code":"InvalidParameter","Message":"Parameter error:目标不存在"}`),
					Message:    helper.String("code: 400, Parameter error:目标不存在 request id: 00000000-0000-4000-8000-000000000001"),
					StatusCode: tea.Int(400),
				}
			},
		},
	}
	for _, tc := range absenceCases {
		t.Run("declared absence "+tc.name+" clears state", func(t *testing.T) {
			servicePatches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				return tc.respond(*action)
			})
			_, serviceErr := NewService(newMseUnitTestClient(t)).DescribeMseEngineNamespace(resourceId)
			servicePatches.Reset()
			assert.NotNil(t, serviceErr)
			assert.True(t, errs.IsProviderNotFound(serviceErr))

			d := existingNamespaceData(t)
			readErr := readWithMock(t, d, tc.respond)
			assert.Nil(t, readErr)
			assert.Equal(t, "", d.Id())
		})
	}

	t.Run("malformed Data container returns error and keeps state", func(t *testing.T) {
		d := existingNamespaceData(t)
		err := readWithMock(t, d, func(action string) (map[string]interface{}, error) {
			return map[string]interface{}{"Code": "0", "Success": true, "Data": "unexpected"}, nil
		})
		assert.NotNil(t, err)
		assert.Equal(t, resourceId, d.Id())
	})

	clusterFailureCases := []struct {
		name     string
		response func() (map[string]interface{}, error)
	}{
		{
			name: "400 InvalidParameter",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(400, "InvalidParameter", "InvalidParameter")
			},
		},
		{
			name: "400 mse-200-021",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(400, "mse-200-021", "mse-200-021")
			},
		},
		{
			name: "404 NotFound",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(404, "NotFound", "NotFound")
			},
		},
		{
			name: "403 NoPermission",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(403, "NoPermission", "NoPermission")
			},
		},
		{
			name: "500 InternalError",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(500, "InternalError", "InternalError")
			},
		},
		{
			name: "400 InvalidParameter whose message contains NotFound text",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(400, "InvalidParameter", "cluster NotFound but request is invalid")
			},
		},
	}
	for _, tc := range clusterFailureCases {
		t.Run("cluster lookup failure "+tc.name+" keeps state", func(t *testing.T) {
			d := existingNamespaceData(t)
			err := readWithMock(t, d, func(action string) (map[string]interface{}, error) {
				if action == "ListEngineNamespaces" {
					return mseNamespaceListResponse(namespaceId), nil
				}
				assert.Equal(t, "QueryClusterDetail", action)
				return tc.response()
			})
			assert.NotNil(t, err)
			assert.Equal(t, resourceId, d.Id())
		})
	}

	updateClusterFailureCases := []struct {
		name     string
		response func() (map[string]interface{}, error)
	}{
		{
			name: "400 InvalidParameter",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(400, "InvalidParameter", "InvalidParameter")
			},
		},
		{
			name: "400 mse-200-021",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(400, "mse-200-021", "mse-200-021")
			},
		},
		{
			name: "404 NotFound",
			response: func() (map[string]interface{}, error) {
				return nil, mseStatusError(404, "NotFound", "NotFound")
			},
		},
	}
	for _, tc := range updateClusterFailureCases {
		t.Run("update tail read keeps state when cluster lookup fails with "+tc.name, func(t *testing.T) {
			diff := terraform.NewInstanceDiff()
			diff.Attributes["namespace_show_name"] = &terraform.ResourceAttrDiff{Old: "show-ns-1", New: "show-ns-1-updated"}
			d, err := schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(nil, diff)
			assert.Nil(t, err)
			d.SetId(resourceId)
			aliyunClient := newMseUnitTestClient(t)
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				switch *action {
				case "UpdateEngineNamespace":
					return map[string]interface{}{"Code": "0", "Success": true}, nil
				case "ListEngineNamespaces":
					return mseNamespaceListResponse(namespaceId), nil
				case "QueryClusterDetail":
					return tc.response()
				}
				t.Fatalf("unexpected action %s", *action)
				return nil, nil
			})
			defer patches.Reset()
			err = resourceAlicloudMseEngineNamespaceUpdate(d, aliyunClient)
			assert.NotNil(t, err)
			assert.Equal(t, resourceId, d.Id())
		})
	}
}

func TestUnitAlicloudMSEEngineNamespaceUpdateRequestClusterId(t *testing.T) {
	p := unitTestProviderResources()
	const (
		resourceId  = "mse-cn-hangzhou-1:ns-1"
		instanceId  = "mse-cn-hangzhou-1"
		namespaceId = "ns-1"
	)
	cases := []struct {
		name      string
		clusterId string
		want      string
	}{
		{name: "cluster_id attribute drives the update ClusterId parameter", clusterId: "mse-cluster-1", want: "mse-cluster-1"},
		{name: "absent cluster_id keeps the instance id fallback", clusterId: "", want: instanceId},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diff := terraform.NewInstanceDiff()
			diff.Attributes["namespace_show_name"] = &terraform.ResourceAttrDiff{Old: "show-ns-1", New: "show-ns-1-updated"}
			d, err := schema.InternalMap(p["alicloud_mse_engine_namespace"].Schema).Data(nil, diff)
			assert.Nil(t, err)
			d.SetId(resourceId)
			assert.Nil(t, d.Set("instance_id", instanceId))
			assert.Nil(t, d.Set("namespace_id", namespaceId))
			assert.Nil(t, d.Set("accept_language", "en"))
			if tc.clusterId != "" {
				assert.Nil(t, d.Set("cluster_id", tc.clusterId))
			}

			var captured map[string]interface{}
			aliyunClient := newMseUnitTestClient(t)
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, query map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				switch *action {
				case "UpdateEngineNamespace":
					captured = map[string]interface{}{}
					for key, value := range query {
						captured[key] = value
					}
					for key, value := range body {
						captured[key] = value
					}
					return map[string]interface{}{"Code": "0", "Success": true}, nil
				case "ListEngineNamespaces":
					return mseNamespaceListResponse(namespaceId), nil
				case "QueryClusterDetail":
					return map[string]interface{}{
						"Code":    "0",
						"Success": true,
						"Data":    map[string]interface{}{"ClusterId": "mse-cluster-1"},
					}, nil
				}
				t.Fatalf("unexpected action %s", *action)
				return nil, nil
			})
			defer patches.Reset()

			err = resourceAlicloudMseEngineNamespaceUpdate(d, aliyunClient)
			assert.Nil(t, err)
			assert.Equal(t, instanceId, captured["InstanceId"])
			assert.Equal(t, tc.want, captured["ClusterId"])
			assert.Equal(t, namespaceId, captured["Id"])
			assert.Equal(t, "show-ns-1-updated", captured["Name"])
			assert.Equal(t, "en", captured["AcceptLanguage"])
			assert.Equal(t, "mse-cluster-1", d.Get("cluster_id"))
		})
	}
}

func TestUnitAlicloudMSEGateway(t *testing.T) {
	p := unitTestProviderResources()
	d, _ := schema.InternalMap(p["alicloud_mse_gateway"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_mse_gateway"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"spec":                      "spec",
		"replica":                   2,
		"vpc_id":                    "vpc_id",
		"vswitch_id":                "vswitch_id",
		"backup_vswitch_id":         "backup_vswitch_id",
		"gateway_name":              "gateway_name",
		"enterprise_security_group": true,
		"slb_spec":                  "slb_spec",
		"internet_slb_spec":         "internet_slb_spec",
		"delete_slb":                true,
		"resource_group_id":         "resource_group_id",
		"tags": map[string]interface{}{
			"Created": "TF",
			"For":     "Test",
		},
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := unitTestSharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"Success": "true",
		"Code":    "200",
		"Data": map[string]interface{}{
			"Spec":            "spec",
			"Replica":         2,
			"Vpc":             "vpc_id",
			"Vswitch":         "vswitch_id",
			"Vswitch2":        "backup_vswitch_id",
			"Name":            "gateway_name",
			"Status":          "2",
			"ResourceGroupId": "resource_group_id",
			"MseTag":          `{"Created":"TF-read","For":"Test-read","acs:rm:rgId":"rg-acs-test"}`,
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"errs.NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_mse_gateway", "gateway_unique_id"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"RequestFailed": func(errorCode string) (map[string]interface{}, error) {
			result := make(map[string]interface{})
			result["Success"] = false
			return result, nil
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["Data"].(map[string]interface{})["GatewayUniqueId"] = "gateway_unique_id"
			return result, nil
		},
		"SlbListNormal": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"SlbList": []interface{}{
					map[string]interface{}{
						"Id":               "Id",
						"SlbId":            "SlbId",
						"SlbIp":            "SlbIp",
						"SlbPort":          "SlbPort",
						"Type":             "Type",
						"GmtCreate":        "GmtCreate",
						"GatewaySlbMode":   "GatewaySlbMode",
						"GatewaySlbStatus": "GatewaySlbStatus",
					},
				},
			}
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteExpectedErrorCodes": func(errorCode string) (map[string]interface{}, error) {
			result := make(map[string]interface{})
			result["Code"] = 404
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudMseGatewayCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := resourceAlicloudMseGatewayCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		patchSlbList := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "ListGatewaySlb", func(*Service, string) (map[string]interface{}, error) {
			return responseMock["SlbListNormal"]("")
		})
		err := resourceAlicloudMseGatewayCreate(dCreate, rawClient)
		patches.Reset()
		patchSlbList.Reset()
		assert.Nil(t, err)
	})
	t.Run("CreateRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})

		err := resourceAlicloudMseGatewayCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateRequestFailed", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["RequestFailed"]("")
		})
		err := resourceAlicloudMseGatewayCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNoRetryError", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["CreateNormal"]("")
		})
		patchDescribe := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeMseGateway", func(*Service, string) (map[string]interface{}, error) {
			return responseMock["NoRetryError"]("NoRetryError")
		})
		err := resourceAlicloudMseGatewayCreate(d, rawClient)
		patches.Reset()
		patchDescribe.Reset()
		assert.NotNil(t, err)
	})

	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceAlicloudMseGatewayUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("gateway_unique_id")

	t.Run("UpdateModifyAttributeAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"gateway_name"} {
			switch p["alicloud_mse_gateway"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_mse_gateway"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := resourceAlicloudMseGatewayUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateModifyAttributeNoRetryErrorAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"gateway_name"} {
			switch p["alicloud_mse_gateway"].Schema[key].Type {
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
		resourceData, _ := schema.InternalMap(p["alicloud_mse_gateway"].Schema).Data(nil, diff)
		resourceData.SetId(d.Id())
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["RequestFailed"]("")
		})
		err := resourceAlicloudMseGatewayUpdate(resourceData, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateModifyAttributeNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"gateway_name"} {
			switch p["alicloud_mse_gateway"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_mse_gateway"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		patchSlbList := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "ListGatewaySlb", func(*Service, string) (map[string]interface{}, error) {
			return responseMock["SlbListNormal"]("")
		})
		err := resourceAlicloudMseGatewayUpdate(resourceData1, rawClient)
		patches.Reset()
		patchSlbList.Reset()
		assert.Nil(t, err)
	})
	t.Run("UpdateModifyResourceGroupNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		diff.Attributes["resource_group_id"] = &terraform.ResourceAttrDiff{Old: "resource_group_id_old", New: "resource_group_id"}
		resourceData1, _ := schema.InternalMap(p["alicloud_mse_gateway"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		patchDescribe := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeMseGateway", func(*Service, string) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		patchSlbList := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "ListGatewaySlb", func(*Service, string) (map[string]interface{}, error) {
			return responseMock["SlbListNormal"]("")
		})
		err := resourceAlicloudMseGatewayUpdate(resourceData1, rawClient)
		patches.Reset()
		patchDescribe.Reset()
		patchSlbList.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudMseGatewayDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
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
		err := resourceAlicloudMseGatewayDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteExpectedErrorCodes", func(t *testing.T) {

		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["DeleteExpectedErrorCodes"]("")
		})
		err := resourceAlicloudMseGatewayDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})
	t.Run("DeleteRequestFailed", func(t *testing.T) {

		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["RequestFailed"]("")
		})
		err := resourceAlicloudMseGatewayDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		patchDescribe := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeMseGateway", func(*Service, string) (map[string]interface{}, error) {
			return responseMock["NoRetryError"]("NoRetryError")
		})
		err := resourceAlicloudMseGatewayDelete(d, rawClient)
		patches.Reset()
		patchDescribe.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAlicloudMseGatewayDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadDescribeNotFound", func(t *testing.T) {
		patchRequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["errs.NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAlicloudMseGatewayRead(d, rawClient)
		patchRequest.Reset()
		assert.Nil(t, err)
	})
	t.Run("ReadSlbListNotFound", func(t *testing.T) {
		patchRequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		patchSlbList := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "ListGatewaySlb", func(*Service, string) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["errs.NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["SlbListNormal"]("")
		})
		err := resourceAlicloudMseGatewayRead(d, rawClient)
		patchRequest.Reset()
		patchSlbList.Reset()
		assert.Nil(t, err)
	})
	t.Run("ReadDescribeAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		patchSlbList := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "ListGatewaySlb", func(*Service, string) (map[string]interface{}, error) {
			return responseMock["SlbListNormal"]("")
		})
		err := resourceAlicloudMseGatewayRead(d, rawClient)
		patcheDorequest.Reset()
		patchSlbList.Reset()
		assert.Nil(t, err)
		// GetGateway returns tags in the MseTag JSON string; user tags must be
		// kept and acs: system tags filtered by the Read path.
		assert.Equal(t, map[string]interface{}{"Created": "TF-read", "For": "Test-read"}, d.Get("tags"))
	})
}

func TestUnitAlicloudMSEZnode(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_mse_znode"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_mse_znode"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"path":            "CreateMseZnodeValue",
		"data":            "CreateMseZnodeValue",
		"cluster_id":      "CreateMseZnodeValue",
		"accept_language": "CreateMseZnodeValue",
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
		"Data": map[string]interface{}{
			"Path": "CreateMseZnodeValue",
			"Data": "CreateMseZnodeValue",
			"Dir":  true,
			"Name": "CreateMseZnodeValue",
		},
		"Success": true,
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_mse_znode", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}
	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseZnodeCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateZnode" {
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
		err := resourceAlicloudMseZnodeCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_mse_znode"].Schema).Data(dInit.State(), nil)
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
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseZnodeUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff := map[string]interface{}{
		"data": "UpdateZnodeValue",
	}
	diff, err := newInstanceDiff("alicloud_mse_znode", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_mse_znode"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		"Data": map[string]interface{}{
			"Data": "UpdateZnodeValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateZnode" {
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
		err := resourceAlicloudMseZnodeUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_mse_znode"].Schema).Data(dExisted.State(), nil)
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
	diff, err = newInstanceDiff("alicloud_mse_znode", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_mse_znode"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "QueryZnodeDetail" {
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
		err := resourceAlicloudMseZnodeRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewMseClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudMseZnodeDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_mse_znode", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_mse_znode"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteZnode" {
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
		err := resourceAlicloudMseZnodeDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}
