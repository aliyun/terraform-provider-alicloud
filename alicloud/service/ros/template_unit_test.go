package ros

import (
	"io"
	"log"
	"os"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// lintignore: R001
func TestUnitAlicloudROSTemplate(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_ros_template"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_ros_template"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"template_name":   "CreateTemplateValue",
		"template_body":   "CreateTemplateValue",
		"template_url":    "CreateTemplateValue",
		"description":     "CreateTemplateValue",
		"rotate_strategy": "None",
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
	rawClient = rawClient.(*connectivity.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetTemplate
		"TemplateBody": "CreateTemplateValue",
		"Description":  "CreateTemplateValue",
		"TemplateName": "CreateTemplateValue",
		"TagResources": []interface{}{
			map[string]interface{}{
				"TagKey":   "TagResourcesValue_1",
				"TagValue": "TagResourcesValue",
			},
			map[string]interface{}{
				"TagKey":   "TagResourcesValue_2",
				"TagValue": "TagResourcesValue",
			},
		},
		"TemplateId": "CreateTemplateValue",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateTemplate
		"TemplateId": "CreateTemplateValue",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ros_template", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewRosClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudRosTemplateCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// GetTemplate Response
		"TemplateId": "CreateTemplateValue",
	}
	var capturedCreateTemplateBody map[string]interface{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateTemplate" {
				capturedCreateTemplateBody = body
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
		err := resourceAlicloudRosTemplateCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ros_template"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}
	// CreateTemplate has no RotateStrategy parameter, so the configured value
	// must never leak into the create request even though rotate_strategy is set.
	assert.NotNil(t, capturedCreateTemplateBody)
	assert.NotContains(t, capturedCreateTemplateBody, "RotateStrategy")

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewRosClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudRosTemplateUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// TagResources
	attributesDiff := map[string]interface{}{
		"tags": map[string]interface{}{
			"TagResourcesValue_1": "TagResourcesValue_1",
			"TagResourcesValue_2": "TagResourcesValue_2",
		},
	}
	diff, err := newInstanceDiff("alicloud_ros_template", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ros_template"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetTemplate Response
		"TagResources": []interface{}{
			map[string]interface{}{
				"TagKey":   "TagResourcesValue_1",
				"TagValue": "TagResourcesValue_1",
			},
			map[string]interface{}{
				"TagKey":   "TagResourcesValue_2",
				"TagValue": "TagResourcesValue_2",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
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
		err := resourceAlicloudRosTemplateUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ros_template"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// UpdateTemplate
	attributesDiff = map[string]interface{}{
		"template_name": "UpdateTemplateValue",
		"template_body": "UpdateTemplateValue",
		"template_url":  "UpdateTemplateValue",
		"description":   "UpdateTemplateValue",
	}
	diff, err = newInstanceDiff("alicloud_ros_template", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ros_template"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetTemplate Response
		"TemplateBody": "UpdateTemplateValue",
		"Description":  "UpdateTemplateValue",
		"TemplateName": "UpdateTemplateValue",
	}
	var capturedUpdateTemplateBody map[string]interface{}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateTemplate" {
				capturedUpdateTemplateBody = body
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
		err := resourceAlicloudRosTemplateUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ros_template"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}
	// RotateStrategy is a request-only parameter and must be re-sent in every
	// UpdateTemplate request once configured even when its value is unchanged,
	// so the captured request body carries the configured value even though
	// the diff above contains no rotate_strategy change.
	assert.Equal(t, "None", capturedUpdateTemplateBody["RotateStrategy"])

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetTemplate" {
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
		err := resourceAlicloudRosTemplateRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewRosClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudRosTemplateDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "ChangeSetNotFound", "StackNotFound", "TemplateNotFound"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteTemplate" {
				switch errorCode {
				case "NonRetryableError", "ChangeSetNotFound", "StackNotFound", "TemplateNotFound":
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
		err := resourceAlicloudRosTemplateDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "ChangeSetNotFound", "StackNotFound", "TemplateNotFound":
			assert.Nil(t, err)
		}
	}

}

func TestUnitAlicloudROSTemplateRotateStrategyUpdateRequest(t *testing.T) {
	t.Setenv("ALICLOUD_ACCESS_KEY", "unit-test-access-key")
	t.Setenv("ALICLOUD_SECRET_KEY", "unit-test-secret-key")
	t.Setenv("ALICLOUD_SECURITY_TOKEN", "")
	t.Setenv("ALICLOUD_ACCOUNT_TYPE", "Domestic")
	endpointCache := sweep.SharedEndpointCacheForRegion("cn-hangzhou")
	endpointCache.Store("ros", "ros.cn-hangzhou.aliyuncs.com")
	t.Cleanup(func() { endpointCache.Delete("ros") })
	rawClient, err := sweep.SharedClientForRegion("cn-hangzhou")
	if err != nil {
		t.Fatalf("build test client: %s", err)
	}
	aliyunClient := rawClient.(*connectivity.AliyunClient)
	resourceSchema := unitTestProviderResources()["alicloud_ros_template"].Schema

	buildData := func(oldValue, newValue string) *schema.ResourceData {
		state := &terraform.InstanceState{ID: "template-id", Attributes: map[string]string{
			"rotate_strategy": oldValue,
			"template_url":    "https://example.com/template.json",
		}}
		diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"rotate_strategy": {Old: oldValue, New: newValue},
		}}
		data, err := schema.InternalMap(resourceSchema).Data(state, diff)
		if err != nil {
			t.Fatalf("build resource data: %s", err)
		}
		return data
	}

	run := func(data *schema.ResourceData) (map[string]int, map[string]map[string]interface{}, *gomonkey.Patches) {
		actionCounts := map[string]int{}
		captured := map[string]map[string]interface{}{}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
			func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				actionCounts[*action]++
				switch *action {
				case "UpdateTemplate":
					captured["UpdateTemplate"] = body
					return map[string]interface{}{"TemplateId": "template-id", "TemplateVersion": "v2"}, nil
				case "CreateTemplate":
					captured["CreateTemplate"] = body
					return map[string]interface{}{"TemplateId": "template-id"}, nil
				case "GetTemplate":
					return map[string]interface{}{"TemplateBody": "{}", "TemplateName": "name", "Description": "desc", "TemplateId": "template-id"}, nil
				case "ListTagResources":
					return map[string]interface{}{"TagResources": []interface{}{}}, nil
				}
				return map[string]interface{}{}, nil
			})
		return actionCounts, captured, patches
	}
	callUpdate := func(data *schema.ResourceData) (map[string]int, map[string]map[string]interface{}) {
		actionCounts, captured, patches := run(data)
		updateErr := resourceAlicloudRosTemplateUpdate(data, aliyunClient)
		patches.Reset()
		assert.NoError(t, updateErr)
		return actionCounts, captured
	}

	actionCounts, captured := callUpdate(buildData("DeleteOldestNonSharedVersionWhenLimitExceeded", "None"))
	assert.Equal(t, 1, actionCounts["UpdateTemplate"])
	assert.Equal(t, "None", captured["UpdateTemplate"]["RotateStrategy"])
	assert.NotContains(t, captured["UpdateTemplate"], "TemplateURL")

	actionCounts, captured = callUpdate(buildData("DeleteOldestNonSharedVersionWhenLimitExceeded", ""))
	assert.Equal(t, 1, actionCounts["UpdateTemplate"])
	assert.Equal(t, "None", captured["UpdateTemplate"]["RotateStrategy"])
	assert.NotContains(t, captured["UpdateTemplate"], "TemplateURL")

	noChange, err := schema.InternalMap(resourceSchema).Data(
		&terraform.InstanceState{ID: "template-id", Attributes: map[string]string{"rotate_strategy": "None"}}, nil)
	if err != nil {
		t.Fatalf("build resource data: %s", err)
	}
	actionCounts, _ = callUpdate(noChange)
	assert.Equal(t, 0, actionCounts["UpdateTemplate"])

	createData, err := schema.InternalMap(resourceSchema).Data(nil, nil)
	if err != nil {
		t.Fatalf("build resource data: %s", err)
	}
	createData.MarkNewResource()
	assert.NoError(t, createData.Set("template_name", "unit-test-template"))
	assert.NoError(t, createData.Set("rotate_strategy", "DeleteOldestNonSharedVersionWhenLimitExceeded"))
	createCounts, createBodies, createPatches := run(createData)
	createErr := resourceAlicloudRosTemplateCreate(createData, aliyunClient)
	createPatches.Reset()
	assert.NoError(t, createErr)
	assert.Equal(t, 1, createCounts["CreateTemplate"])
	assert.Equal(t, 0, createCounts["UpdateTemplate"])
	assert.NotContains(t, createBodies["CreateTemplate"], "RotateStrategy")
}

// TestUnitAlicloudROSTemplateMetadataOnlyUpdateKeepsVersions verifies that
// metadata-only edits (description, template_name) on a URL-backed template
// reach UpdateTemplate without the template content arguments: ROS creates a
// version only when TemplateBody or TemplateURL is supplied, so a
// description-only edit must not rotate away a historical version. A
// template_body change keeps the version-creating request shape, and a
// template_url change batched with a metadata change applies the new URL
// (base semantics restored); a template_url-only change still does not
// trigger an update (legacy gap, handled by a separate task).
func TestUnitAlicloudROSTemplateMetadataOnlyUpdateKeepsVersions(t *testing.T) {
	t.Setenv("ALICLOUD_ACCESS_KEY", "unit-test-access-key")
	t.Setenv("ALICLOUD_SECRET_KEY", "unit-test-secret-key")
	t.Setenv("ALICLOUD_SECURITY_TOKEN", "")
	t.Setenv("ALICLOUD_ACCOUNT_TYPE", "Domestic")
	endpointCache := sweep.SharedEndpointCacheForRegion("cn-hangzhou")
	endpointCache.Store("ros", "ros.cn-hangzhou.aliyuncs.com")
	t.Cleanup(func() { endpointCache.Delete("ros") })
	rawClient, err := sweep.SharedClientForRegion("cn-hangzhou")
	if err != nil {
		t.Fatalf("build test client: %s", err)
	}
	aliyunClient := rawClient.(*connectivity.AliyunClient)
	resourceSchema := unitTestProviderResources()["alicloud_ros_template"].Schema

	buildData := func(stateAttributes map[string]string, diffAttributes map[string]*terraform.ResourceAttrDiff) *schema.ResourceData {
		state := &terraform.InstanceState{ID: "template-id", Attributes: stateAttributes}
		diff := &terraform.InstanceDiff{Attributes: diffAttributes}
		data, err := schema.InternalMap(resourceSchema).Data(state, diff)
		if err != nil {
			t.Fatalf("build resource data: %s", err)
		}
		return data
	}

	capturedUpdate := map[string]int{}
	var capturedBody map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
		func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			switch *action {
			case "UpdateTemplate":
				capturedUpdate[*action]++
				capturedBody = body
				return map[string]interface{}{"TemplateId": "template-id", "TemplateVersion": "v2"}, nil
			case "GetTemplate":
				return map[string]interface{}{"TemplateBody": "{}", "TemplateName": "name", "Description": "desc", "TemplateId": "template-id"}, nil
			case "ListTagResources":
				return map[string]interface{}{"TagResources": []interface{}{}}, nil
			}
			return map[string]interface{}{}, nil
		})
	defer patches.Reset()

	// A description-only edit on a URL-backed template must not resend the URL.
	data := buildData(
		map[string]string{"template_url": "https://example.com/template.json", "description": "old"},
		map[string]*terraform.ResourceAttrDiff{"description": {Old: "old", New: "new"}},
	)
	assert.NoError(t, resourceAlicloudRosTemplateUpdate(data, aliyunClient))
	assert.Equal(t, 1, capturedUpdate["UpdateTemplate"])
	assert.Equal(t, "new", capturedBody["Description"])
	assert.NotContains(t, capturedBody, "TemplateURL")
	assert.NotContains(t, capturedBody, "TemplateBody")

	// A template_name-only edit takes the same metadata branch.
	capturedUpdate["UpdateTemplate"] = 0
	data = buildData(
		map[string]string{"template_url": "https://example.com/template.json", "template_name": "old-name"},
		map[string]*terraform.ResourceAttrDiff{"template_name": {Old: "old-name", New: "new-name"}},
	)
	assert.NoError(t, resourceAlicloudRosTemplateUpdate(data, aliyunClient))
	assert.Equal(t, 1, capturedUpdate["UpdateTemplate"])
	assert.Equal(t, "new-name", capturedBody["TemplateName"])
	assert.NotContains(t, capturedBody, "TemplateURL")
	assert.NotContains(t, capturedBody, "TemplateBody")

	// A template_body change is version-creating and keeps carrying the URL.
	capturedUpdate["UpdateTemplate"] = 0
	data = buildData(
		map[string]string{"template_url": "https://example.com/template.json", "template_body": `{"ROSTemplateFormatVersion":"2015-09-01"}`},
		map[string]*terraform.ResourceAttrDiff{"template_body": {Old: `{"ROSTemplateFormatVersion":"2015-09-01"}`, New: `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"VpcName":{"Type":"String"}}}`}},
	)
	assert.NoError(t, resourceAlicloudRosTemplateUpdate(data, aliyunClient))
	assert.Equal(t, 1, capturedUpdate["UpdateTemplate"])
	assert.Equal(t, `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"VpcName":{"Type":"String"}}}`, capturedBody["TemplateBody"])
	assert.Equal(t, "https://example.com/template.json", capturedBody["TemplateURL"])

	// A template_url change batched with a metadata change applies the new URL
	// (base semantics restored): the request carries the changed TemplateURL
	// without a body and is therefore version-creating.
	capturedUpdate["UpdateTemplate"] = 0
	data = buildData(
		map[string]string{"template_url": "https://example.com/template.json", "description": "old"},
		map[string]*terraform.ResourceAttrDiff{
			"template_url": {Old: "https://example.com/template.json", New: "https://example.com/template-v2.json"},
			"description":  {Old: "old", New: "new"},
		},
	)
	assert.NoError(t, resourceAlicloudRosTemplateUpdate(data, aliyunClient))
	assert.Equal(t, 1, capturedUpdate["UpdateTemplate"])
	assert.Equal(t, "new", capturedBody["Description"])
	assert.Equal(t, "https://example.com/template-v2.json", capturedBody["TemplateURL"])
	assert.NotContains(t, capturedBody, "TemplateBody")

	// A template_url-only change still does not trigger an update (legacy gap,
	// handled by a separate task).
	capturedUpdate["UpdateTemplate"] = 0
	data = buildData(
		map[string]string{"template_url": "https://example.com/template.json"},
		map[string]*terraform.ResourceAttrDiff{"template_url": {Old: "https://example.com/template.json", New: "https://example.com/template-v2.json"}},
	)
	assert.NoError(t, resourceAlicloudRosTemplateUpdate(data, aliyunClient))
	assert.Equal(t, 0, capturedUpdate["UpdateTemplate"])
}

// TestUnitAlicloudROSTemplateContentUpdateNotReplayedAfterDroppedResponse
// verifies the non-idempotent write policy for content-carrying UpdateTemplate
// requests: when the first write is committed server-side but its response is
// dropped (unexpected EOF), the request is never replayed — exactly one write
// reaches the service and the error reports the unknown outcome. A
// TemplateBeingProcessed pre-execution rejection is still retried, and a
// metadata-only update keeps the idempotent default policy.
func TestUnitAlicloudROSTemplateContentUpdateNotReplayedAfterDroppedResponse(t *testing.T) {
	t.Setenv("ALICLOUD_ACCESS_KEY", "unit-test-access-key")
	t.Setenv("ALICLOUD_SECRET_KEY", "unit-test-secret-key")
	t.Setenv("ALICLOUD_SECURITY_TOKEN", "")
	t.Setenv("ALICLOUD_ACCOUNT_TYPE", "Domestic")
	endpointCache := sweep.SharedEndpointCacheForRegion("cn-hangzhou")
	endpointCache.Store("ros", "ros.cn-hangzhou.aliyuncs.com")
	t.Cleanup(func() { endpointCache.Delete("ros") })
	rawClient, err := sweep.SharedClientForRegion("cn-hangzhou")
	if err != nil {
		t.Fatalf("build test client: %s", err)
	}
	aliyunClient := rawClient.(*connectivity.AliyunClient)
	resourceSchema := unitTestProviderResources()["alicloud_ros_template"].Schema

	buildData := func(stateAttributes map[string]string, diffAttributes map[string]*terraform.ResourceAttrDiff) *schema.ResourceData {
		state := &terraform.InstanceState{ID: "template-id", Attributes: stateAttributes}
		diff := &terraform.InstanceDiff{Attributes: diffAttributes}
		data, err := schema.InternalMap(resourceSchema).Data(state, diff)
		if err != nil {
			t.Fatalf("build resource data: %s", err)
		}
		return data
	}
	contentData := func() *schema.ResourceData {
		return buildData(
			map[string]string{"template_body": `{"ROSTemplateFormatVersion":"2015-09-01"}`},
			map[string]*terraform.ResourceAttrDiff{"template_body": {Old: `{"ROSTemplateFormatVersion":"2015-09-01"}`, New: `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"VpcName":{"Type":"String"}}}`}},
		)
	}
	metadataData := func() *schema.ResourceData {
		return buildData(
			map[string]string{"description": "old"},
			map[string]*terraform.ResourceAttrDiff{"description": {Old: "old", New: "new"}},
		)
	}

	// updateTemplateCalls installs a DoRequest mock whose UpdateTemplate
	// handler is driven by the failures sequence: each entry returns that
	// error, and every call after the sequence succeeds. It returns the
	// counter of UpdateTemplate calls that reached the service and the
	// patches, which the caller must reset.
	updateTemplateCalls := func(failures []error) (*int, *gomonkey.Patches) {
		calls := new(int)
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
			func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				switch *action {
				case "UpdateTemplate":
					index := *calls
					*calls++
					if index < len(failures) {
						return nil, failures[index]
					}
					return map[string]interface{}{"TemplateId": "template-id", "TemplateVersion": "v2"}, nil
				case "GetTemplate":
					return map[string]interface{}{"TemplateBody": "{}", "TemplateName": "name", "Description": "desc", "TemplateId": "template-id"}, nil
				case "ListTagResources":
					return map[string]interface{}{"TagResources": []interface{}{}}, nil
				}
				return map[string]interface{}{}, nil
			})
		return calls, patches
	}

	// The first write is committed server-side but its response is dropped;
	// a replayed request would create a second version, so exactly one write
	// must reach the service and the failure must report the unknown result.
	dropped := []error{io.ErrUnexpectedEOF}
	calls, patches := updateTemplateCalls(dropped)
	updateErr := resourceAlicloudRosTemplateUpdate(contentData(), aliyunClient)
	patches.Reset()
	if !assert.NotNil(t, updateErr) {
		assert.FailNow(t, "expected the dropped response to fail the update")
	}
	assert.Equal(t, 1, *calls)
	assert.Contains(t, updateErr.Error(), "unknown")
	assert.Contains(t, updateErr.Error(), "check the latest template version")

	// Control: TemplateBeingProcessed is an explicit pre-execution rejection,
	// so the update is retried and succeeds.
	beingProcessed := &tea.SDKError{
		Code:       helper.String("TemplateBeingProcessed"),
		Data:       helper.String("TemplateBeingProcessed"),
		Message:    helper.String("TemplateBeingProcessed"),
		StatusCode: tea.Int(400),
	}
	calls, patches = updateTemplateCalls([]error{beingProcessed})
	updateErr = resourceAlicloudRosTemplateUpdate(contentData(), aliyunClient)
	patches.Reset()
	assert.NoError(t, updateErr)
	assert.Equal(t, 2, *calls)

	// A metadata-only update creates no version, so it keeps the idempotent
	// write policy and still retries a dropped response.
	calls, patches = updateTemplateCalls(dropped)
	updateErr = resourceAlicloudRosTemplateUpdate(metadataData(), aliyunClient)
	patches.Reset()
	assert.NoError(t, updateErr)
	assert.Equal(t, 2, *calls)
}

func TestUnitAlicloudROSTemplateRotateStrategyValidation(t *testing.T) {
	validate := unitTestProviderResources()["alicloud_ros_template"].Schema["rotate_strategy"].ValidateFunc
	if !assert.NotNil(t, validate) {
		return
	}
	for _, value := range []string{"None", "DeleteOldestNonSharedVersionWhenLimitExceeded"} {
		_, errs := validate(value, "rotate_strategy")
		assert.Empty(t, errs)
	}
	_, errs := validate("DeleteOldestSharedVersionWhenLimitExceeded", "rotate_strategy")
	if assert.Len(t, errs, 1) {
		assert.Contains(t, errs[0].Error(), "expected rotate_strategy to be one of")
	}
}

func TestUnitAlicloudROSTemplateTemplateBodyDiffSuppress(t *testing.T) {
	suppress := unitTestProviderResources()["alicloud_ros_template"].Schema["template_body"].DiffSuppressFunc
	if !assert.NotNil(t, suppress) {
		return
	}
	ordered := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"VpcName":{"Type":"String"}}}`
	reordered := `{ "Parameters": { "VpcName": { "Type": "String" } }, "ROSTemplateFormatVersion": "2015-09-01" }`
	assert.True(t, suppress("template_body", ordered, reordered, nil))
	different := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"VpcName":{"Type":"String"},"InstanceType":{"Type":"String"}}}`
	assert.False(t, suppress("template_body", ordered, different, nil))
}
