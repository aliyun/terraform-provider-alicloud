package ros

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAlicloudROSTemplate(t *testing.T) {
	t.Setenv("ALICLOUD_ACCESS_KEY", "unit-test-access-key")
	t.Setenv("ALICLOUD_SECRET_KEY", "unit-test-secret-key")
	t.Setenv("ALICLOUD_SECURITY_TOKEN", "")
	t.Setenv("ALICLOUD_ACCOUNT_TYPE", "Domestic")
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_ros_template"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_ros_template"].Schema).Data(&terraform.InstanceState{
		ID: "CreateTemplateValue",
		Attributes: map[string]string{
			"template_name":   "CreateTemplateValue",
			"template_body":   "CreateTemplateValue",
			"template_url":    "CreateTemplateValue",
			"description":     "CreateTemplateValue",
			"rotate_strategy": "None",
		},
	}, &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
		"description": {Old: "CreateTemplateValue", New: "UpdateTemplateValue"},
	}})
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"template_name":   "CreateTemplateValue",
		"template_body":   "CreateTemplateValue",
		"template_url":    "CreateTemplateValue",
		"description":     "CreateTemplateValue",
		"rotate_strategy": "None",
	}
	for key, value := range attributes {
		assert.NoError(t, dInit.Set(key, value))
		assert.NoError(t, dExisted.Set(key, value))
	}
	readResponse := map[string]interface{}{
		"TemplateBody": "CreateTemplateValue",
		"Description":  "CreateTemplateValue",
		"TemplateName": "CreateTemplateValue",
		"TagResources": []interface{}{
			map[string]interface{}{"TagKey": "TagResourcesValue_1", "TagValue": "TagResourcesValue"},
			map[string]interface{}{"TagKey": "TagResourcesValue_2", "TagValue": "TagResourcesValue"},
		},
		"TemplateId": "CreateTemplateValue",
	}
	failed := func(code string) error {
		return &tea.SDKError{Code: helper.String(code), Data: helper.String(code), Message: helper.String(code), StatusCode: tea.Int(400)}
	}
	var getTemplateFailures []error
	getTemplateRead := readResponse
	getTemplateCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		if r.Form.Get("Action") != "GetTemplate" {
			t.Errorf("unexpected real transport action %s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		index := getTemplateCalls
		getTemplateCalls++
		if index < len(getTemplateFailures) && getTemplateFailures[index] != nil {
			statusCode := http.StatusNotFound
			code := "TemplateNotFound"
			message := "TemplateNotFound"
			var sdkErr *tea.SDKError
			if errors.As(getTemplateFailures[index], &sdkErr) {
				code = *sdkErr.Code
				message = *sdkErr.Message
				if sdkErr.StatusCode != nil {
					statusCode = *sdkErr.StatusCode
				}
			}
			w.WriteHeader(statusCode)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": message}); err != nil {
				t.Error(err)
			}
			return
		}
		if err := json.NewEncoder(w).Encode(getTemplateRead); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := server.URL[len("http://"):]
	t.Setenv("NO_PROXY", endpoint)
	clientConfig := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	aliyunClient, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ros", endpoint)
	mockAPI := func(failures map[string][]error, read map[string]interface{}) map[string]int {
		calls := map[string]int{}
		getTemplateFailures = failures["GetTemplate"]
		getTemplateRead = read
		getTemplateCalls = 0
		mockRosTemplateRPC(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			calls[action]++
			sequence := failures[action]
			if index := calls[action] - 1; index < len(sequence) && sequence[index] != nil {
				return nil, sequence[index]
			}
			switch action {
			case "CreateTemplate":
				return map[string]interface{}{"TemplateId": "CreateTemplateValue"}, nil
			case "UpdateTemplate":
				return map[string]interface{}{"TemplateId": "CreateTemplateValue", "TemplateVersion": "v2"}, nil
			case "GetTemplate":
				return read, nil
			case "ListTagResources":
				return read, nil
			default:
				return map[string]interface{}{}, nil
			}
		})
		return calls
	}

	mockAPI(map[string][]error{"CreateTemplate": {failed("loadEndpoint error")}}, readResponse)
	assert.Error(t, resourceAlicloudRosTemplateCreate(dInit, aliyunClient))
	endpointCalls := mockAPI(map[string][]error{"UpdateTemplate": {failed("loadEndpoint error")}}, readResponse)
	assert.Error(t, resourceAlicloudRosTemplateUpdate(dExisted, aliyunClient))
	assert.Equal(t, 1, endpointCalls["UpdateTemplate"])
	mockAPI(map[string][]error{"DeleteTemplate": {failed("loadEndpoint error")}}, readResponse)
	assert.Error(t, resourceAlicloudRosTemplateDelete(dExisted, aliyunClient))

	mockAPI(map[string][]error{"CreateTemplate": {failed("NonRetryableError")}}, readResponse)
	assert.Error(t, resourceAlicloudRosTemplateCreate(dInit, aliyunClient))
	mockAPI(map[string][]error{"CreateTemplate": {failed("Throttling"), nil}}, readResponse)
	assert.NoError(t, resourceAlicloudRosTemplateCreate(dInit, aliyunClient))
	var capturedCreate map[string]interface{}
	mockRosTemplateRPC(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "CreateTemplate":
			capturedCreate = body
			return map[string]interface{}{"TemplateId": "CreateTemplateValue"}, nil
		case "GetTemplate", "ListTagResources":
			return readResponse, nil
		default:
			return map[string]interface{}{}, nil
		}
	})
	assert.NoError(t, resourceAlicloudRosTemplateCreate(dInit, aliyunClient))
	assert.NotNil(t, capturedCreate)
	assert.NotContains(t, capturedCreate, "RotateStrategy")
	assert.Equal(t, "CreateTemplateValue", dInit.Get("template_body"))
	assert.Equal(t, "CreateTemplateValue", dInit.Get("template_name"))
	assert.Equal(t, "CreateTemplateValue", dInit.Get("description"))

	tagDiff := map[string]interface{}{
		"tags": map[string]interface{}{"TagResourcesValue_1": "TagResourcesValue_1", "TagResourcesValue_2": "TagResourcesValue_2"},
	}
	diff, err := newInstanceDiff("alicloud_ros_template", attributes, tagDiff, dInit.State())
	assert.NoError(t, err)
	dExisted, _ = schema.InternalMap(p["alicloud_ros_template"].Schema).Data(dInit.State(), diff)
	mockAPI(map[string][]error{"TagResources": {failed("NonRetryableError")}}, readResponse)
	assert.Error(t, resourceAlicloudRosTemplateUpdate(dExisted, aliyunClient))
	readResponse["TagResources"] = []interface{}{
		map[string]interface{}{"TagKey": "TagResourcesValue_1", "TagValue": "TagResourcesValue_1"},
		map[string]interface{}{"TagKey": "TagResourcesValue_2", "TagValue": "TagResourcesValue_2"},
	}
	mockAPI(map[string][]error{"TagResources": {failed("Throttling"), nil}}, readResponse)
	assert.NoError(t, resourceAlicloudRosTemplateUpdate(dExisted, aliyunClient))
	tagState := dExisted.Get("tags").(map[string]interface{})
	assert.Len(t, tagState, 2)
	assert.Equal(t, "TagResourcesValue_1", tagState["TagResourcesValue_1"])
	assert.Equal(t, "TagResourcesValue_2", tagState["TagResourcesValue_2"])

	updateDiff := map[string]interface{}{
		"template_name": "UpdateTemplateValue",
		"template_body": "UpdateTemplateValue",
		"template_url":  "UpdateTemplateValue",
		"description":   "UpdateTemplateValue",
	}
	diff, err = newInstanceDiff("alicloud_ros_template", attributes, updateDiff, dExisted.State())
	assert.NoError(t, err)
	dExisted, _ = schema.InternalMap(p["alicloud_ros_template"].Schema).Data(dExisted.State(), diff)
	readResponse["TemplateBody"] = "UpdateTemplateValue"
	readResponse["Description"] = "UpdateTemplateValue"
	readResponse["TemplateName"] = "UpdateTemplateValue"
	mockAPI(map[string][]error{"UpdateTemplate": {failed("NonRetryableError")}}, readResponse)
	assert.Error(t, resourceAlicloudRosTemplateUpdate(dExisted, aliyunClient))
	mockAPI(map[string][]error{"UpdateTemplate": {failed("Throttling"), nil}}, readResponse)
	assert.NoError(t, resourceAlicloudRosTemplateUpdate(dExisted, aliyunClient))
	var capturedUpdate map[string]interface{}
	mockRosTemplateRPC(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "UpdateTemplate":
			capturedUpdate = body
			return map[string]interface{}{"TemplateId": "CreateTemplateValue", "TemplateVersion": "v2"}, nil
		case "GetTemplate", "ListTagResources":
			return readResponse, nil
		default:
			return map[string]interface{}{}, nil
		}
	})
	assert.NoError(t, resourceAlicloudRosTemplateUpdate(dExisted, aliyunClient))
	assert.Equal(t, "None", capturedUpdate["RotateStrategy"])
	assert.Equal(t, "UpdateTemplateValue", dExisted.Get("template_body"))
	assert.Equal(t, "UpdateTemplateValue", dExisted.Get("template_name"))
	assert.Equal(t, "UpdateTemplateValue", dExisted.Get("description"))

	mockAPI(map[string][]error{"GetTemplate": {failed("NonRetryableError")}}, readResponse)
	assert.Error(t, resourceAlicloudRosTemplateRead(dExisted, aliyunClient))
	throttling := &tea.SDKError{Code: helper.String("Throttling"), Data: helper.String("Throttling"), Message: helper.String("Throttling"), StatusCode: tea.Int(500)}
	mockAPI(map[string][]error{"GetTemplate": {throttling, nil}}, readResponse)
	assert.NoError(t, resourceAlicloudRosTemplateRead(dExisted, aliyunClient))
	mockAPI(map[string][]error{"GetTemplate": {errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ros_template", "TemplateNotFound"))}}, readResponse)
	assert.NoError(t, resourceAlicloudRosTemplateRead(dExisted, aliyunClient))

	for _, code := range []string{"NonRetryableError", "ChangeSetNotFound", "StackNotFound", "TemplateNotFound"} {
		mockAPI(map[string][]error{"DeleteTemplate": {failed(code)}}, readResponse)
		deleteErr := resourceAlicloudRosTemplateDelete(dExisted, aliyunClient)
		if code == "NonRetryableError" {
			assert.Error(t, deleteErr)
		} else {
			assert.NoError(t, deleteErr)
		}
	}
	mockAPI(map[string][]error{"DeleteTemplate": {failed("Throttling"), nil}}, readResponse)
	assert.NoError(t, resourceAlicloudRosTemplateDelete(dExisted, aliyunClient))
}

func mockRosTemplateRPC(t *testing.T, handler func(context.Context, *tfclient.AliyunClient, string, map[string]interface{}) (map[string]interface{}, error)) {
	t.Helper()
	previous := rosTemplateRpcPostWithContext
	rosTemplateRpcPostWithContext = func(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		switch action {
		case "CreateTemplate", "UpdateTemplate", "DeleteTemplate", "MoveResourceGroup", "GetTemplate", "ListTagResources", "TagResources", "UntagResources":
			return handler(ctx, client, action, request)
		default:
			return nil, fmt.Errorf("unexpected real transport action %s", action)
		}
	}
	t.Cleanup(func() { rosTemplateRpcPostWithContext = previous })
}

func mockRosTemplateUpdateAPI(t *testing.T, handler func(context.Context, *tfclient.AliyunClient, string, map[string]interface{}) (map[string]interface{}, error)) {
	t.Helper()
	mockRosTemplateRPC(t, handler)
	previousDescribe := rosTemplateDescribe
	rosTemplateDescribe = func(service RosService, _ string) (map[string]interface{}, error) {
		return handler(context.Background(), service.client, "GetTemplate", nil)
	}
	t.Cleanup(func() { rosTemplateDescribe = previousDescribe })
}

func applyRosTemplateUpdate(prior *terraform.InstanceState, diff *terraform.InstanceDiff, client *tfclient.AliyunClient) error {
	_, diags := resourceAlicloudRosTemplate().Apply(context.Background(), prior, diff, client)
	if diags.HasError() {
		return fmt.Errorf("%v", diags)
	}
	return nil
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
	aliyunClient := rawClient.(*tfclient.AliyunClient)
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

	run := func(data *schema.ResourceData) (map[string]int, map[string]map[string]interface{}) {
		actionCounts := map[string]int{}
		captured := map[string]map[string]interface{}{}
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			actionCounts[action]++
			switch action {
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
		return actionCounts, captured
	}
	callUpdate := func(data *schema.ResourceData) (map[string]int, map[string]map[string]interface{}) {
		actionCounts, captured := run(data)
		updateErr := resourceAlicloudRosTemplateUpdate(data, aliyunClient)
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
	createCounts, createBodies := run(createData)
	createErr := resourceAlicloudRosTemplateCreate(createData, aliyunClient)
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
	aliyunClient := rawClient.(*tfclient.AliyunClient)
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
	mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "UpdateTemplate":
			capturedUpdate[action]++
			capturedBody = body
			return map[string]interface{}{"TemplateId": "template-id", "TemplateVersion": "v2"}, nil
		case "GetTemplate":
			return map[string]interface{}{"TemplateBody": "{}", "TemplateName": "name", "Description": "desc", "TemplateId": "template-id"}, nil
		case "ListTagResources":
			return map[string]interface{}{"TagResources": []interface{}{}}, nil
		}
		return map[string]interface{}{}, nil
	})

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
	aliyunClient := rawClient.(*tfclient.AliyunClient)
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

	updateTemplateCalls := func(failures []error) *int {
		calls := new(int)
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			switch action {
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
		return calls
	}

	// The first write is committed server-side but its response is dropped;
	// a replayed request would create a second version, so exactly one write
	// must reach the service and the failure must report the unknown result.
	dropped := []error{io.ErrUnexpectedEOF}
	calls := updateTemplateCalls(dropped)
	updateErr := resourceAlicloudRosTemplateUpdate(contentData(), aliyunClient)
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
	calls = updateTemplateCalls([]error{beingProcessed})
	updateErr = resourceAlicloudRosTemplateUpdate(contentData(), aliyunClient)
	assert.NoError(t, updateErr)
	assert.Equal(t, 2, *calls)

	// A metadata-only update creates no version, so it keeps the idempotent
	// write policy and still retries a dropped response.
	calls = updateTemplateCalls(dropped)
	updateErr = resourceAlicloudRosTemplateUpdate(metadataData(), aliyunClient)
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

func TestUnitAlicloudROSTemplateUpdateFailureRecovery(t *testing.T) {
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
	aliyunClient := rawClient.(*tfclient.AliyunClient)
	resourceSchema := unitTestProviderResources()["alicloud_ros_template"].Schema
	oldBody := `{"ROSTemplateFormatVersion":"2015-09-01"}`
	newBody := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"VpcName":{"Type":"String"}}}`
	buildData := func(state *terraform.InstanceState, diff *terraform.InstanceDiff) *schema.ResourceData {
		data, err := schema.InternalMap(resourceSchema).Data(state, diff)
		if err != nil {
			t.Fatalf("build resource data: %s", err)
		}
		return data
	}
	readResponse := func(action string) map[string]interface{} {
		switch action {
		case "GetTemplate":
			return map[string]interface{}{
				"TemplateBody": newBody,
				"TemplateName": "name",
				"Description":  "desc",
				"TemplateId":   "template-id",
			}
		case "ListTagResources":
			return map[string]interface{}{"TagResources": []interface{}{}}
		default:
			return map[string]interface{}{}
		}
	}

	t.Run("tag delay does not consume update budget", func(t *testing.T) {
		diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"tags.Created":  {Old: "", New: "TF"},
			"template_body": {Old: oldBody, New: newBody},
		}}
		diff.Meta = map[string]interface{}{
			schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: 50 * time.Millisecond},
		}
		prior := &terraform.InstanceState{ID: "template-id", Attributes: map[string]string{
			"template_body": oldBody,
		}}
		tagCalls := 0
		updateCalls := 0
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "TagResources":
				tagCalls++
				time.Sleep(100 * time.Millisecond)
				return map[string]interface{}{}, nil
			case "UpdateTemplate":
				updateCalls++
				return map[string]interface{}{"TemplateId": "template-id", "TemplateVersion": "v2"}, nil
			default:
				return readResponse(action), nil
			}
		})
		updateErr := applyRosTemplateUpdate(prior, diff, aliyunClient)
		assert.NoError(t, updateErr)
		assert.Equal(t, 1, tagCalls)
		assert.Equal(t, 1, updateCalls)
	})

	t.Run("move failure prevents content update", func(t *testing.T) {
		data := buildData(&terraform.InstanceState{ID: "template-id", Attributes: map[string]string{
			"template_body":     oldBody,
			"resource_group_id": "rg-old",
		}}, &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"template_body":     {Old: oldBody, New: newBody},
			"resource_group_id": {Old: "rg-old", New: "rg-invalid"},
		}})
		moveCalls := 0
		updateCalls := 0
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "UpdateTemplate":
				updateCalls++
				return map[string]interface{}{"TemplateId": "template-id", "TemplateVersion": "v2"}, nil
			case "MoveResourceGroup":
				moveCalls++
				return nil, &tea.SDKError{
					Code:       helper.String("ResourceGroupIdNotFound"),
					Data:       helper.String("ResourceGroupIdNotFound"),
					Message:    helper.String("ResourceGroupIdNotFound"),
					StatusCode: tea.Int(404),
				}
			default:
				return readResponse(action), nil
			}
		})
		updateErr := resourceAlicloudRosTemplateUpdate(data, aliyunClient)
		assert.Error(t, updateErr)
		assert.Equal(t, 1, moveCalls)
		assert.Equal(t, 0, updateCalls)
		partialState := data.State()
		assert.Equal(t, oldBody, partialState.Attributes["template_body"])
		assert.Equal(t, "rg-old", partialState.Attributes["resource_group_id"])
		rerunData := buildData(partialState, &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"resource_group_id": {Old: "rg-old", New: "rg-invalid"},
		}})
		assert.Nil(t, rosTemplateUpdateRequest(rerunData))
	})

	t.Run("unstarted content update has a known result", func(t *testing.T) {
		diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"template_body":     {Old: oldBody, New: newBody},
			"resource_group_id": {Old: "rg-old", New: "rg-new"},
		}}
		diff.Meta = map[string]interface{}{
			schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: 50 * time.Millisecond},
		}
		prior := &terraform.InstanceState{ID: "template-id", Attributes: map[string]string{
			"template_body":     oldBody,
			"resource_group_id": "rg-old",
		}}
		updateCalls := 0
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "MoveResourceGroup":
				time.Sleep(100 * time.Millisecond)
				return map[string]interface{}{}, nil
			case "UpdateTemplate":
				updateCalls++
				return map[string]interface{}{"TemplateId": "template-id", "TemplateVersion": "v2"}, nil
			default:
				return readResponse(action), nil
			}
		})
		updateErr := applyRosTemplateUpdate(prior, diff, aliyunClient)
		assert.Equal(t, 0, updateCalls)
		if assert.Error(t, updateErr) {
			assert.NotContains(t, updateErr.Error(), "unknown")
		}
	})

	t.Run("pre-transport rejection has a known result", func(t *testing.T) {
		data := buildData(&terraform.InstanceState{ID: "template-id", Attributes: map[string]string{
			"template_body": oldBody,
		}}, &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"template_body": {Old: oldBody, New: newBody},
		}})
		updateCalls := 0
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			if action == "UpdateTemplate" {
				updateCalls++
				return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled)
			}
			return readResponse(action), nil
		})
		updateErr := resourceAlicloudRosTemplateUpdate(data, aliyunClient)
		assert.Equal(t, 1, updateCalls)
		if assert.Error(t, updateErr) {
			assert.NotContains(t, updateErr.Error(), "unknown")
		}
	})

	t.Run("late pre-transport rejection remains known after abandonment", func(t *testing.T) {
		diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"template_body": {Old: oldBody, New: newBody},
		}}
		diff.Meta = map[string]interface{}{
			schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: 50 * time.Millisecond},
		}
		prior := &terraform.InstanceState{ID: "template-id", Attributes: map[string]string{
			"template_body": oldBody,
		}}
		var updateCalls atomic.Int32
		finished := make(chan struct{})
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			if action == "UpdateTemplate" {
				updateCalls.Add(1)
				time.Sleep(100 * time.Millisecond)
				close(finished)
				return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.DeadlineExceeded)
			}
			return readResponse(action), nil
		})
		updateErr := applyRosTemplateUpdate(prior, diff, aliyunClient)
		<-finished
		assert.Equal(t, int32(1), updateCalls.Load())
		if assert.Error(t, updateErr) {
			assert.NotContains(t, updateErr.Error(), "unknown")
		}
	})

	t.Run("dispatched content update remains unknown after abandonment", func(t *testing.T) {
		diff := &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"template_body": {Old: oldBody, New: newBody},
		}}
		diff.Meta = map[string]interface{}{
			schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: 50 * time.Millisecond},
		}
		prior := &terraform.InstanceState{ID: "template-id", Attributes: map[string]string{
			"template_body": oldBody,
		}}
		var updateCalls atomic.Int32
		finished := make(chan struct{})
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			if action == "UpdateTemplate" {
				updateCalls.Add(1)
				time.Sleep(100 * time.Millisecond)
				close(finished)
				return nil, io.ErrUnexpectedEOF
			}
			return readResponse(action), nil
		})
		updateErr := applyRosTemplateUpdate(prior, diff, aliyunClient)
		<-finished
		assert.Equal(t, int32(1), updateCalls.Load())
		if assert.Error(t, updateErr) {
			assert.Contains(t, updateErr.Error(), "unknown")
		}
	})

	t.Run("move retries only transient processing rejection", func(t *testing.T) {
		data := buildData(&terraform.InstanceState{ID: "template-id", Attributes: map[string]string{
			"resource_group_id": "rg-old",
		}}, &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"resource_group_id": {Old: "rg-old", New: "rg-new"},
		}})
		moveCalls := 0
		mockRosTemplateUpdateAPI(t, func(_ context.Context, _ *tfclient.AliyunClient, action string, body map[string]interface{}) (map[string]interface{}, error) {
			switch action {
			case "MoveResourceGroup":
				moveCalls++
				if moveCalls == 1 {
					return nil, &tea.SDKError{
						Code:       helper.String("TemplateBeingProcessed"),
						Data:       helper.String("TemplateBeingProcessed"),
						Message:    helper.String("TemplateBeingProcessed"),
						StatusCode: tea.Int(400),
					}
				}
				return map[string]interface{}{}, nil
			default:
				return readResponse(action), nil
			}
		})
		updateErr := resourceAlicloudRosTemplateUpdate(data, aliyunClient)
		assert.NoError(t, updateErr)
		assert.Equal(t, 2, moveCalls)
	})
}

func TestUnitAlicloudROSTemplateUnreadableContentUpdateOutcome(t *testing.T) {
	for name, statusCode := range map[string]int{"empty 200": http.StatusOK, "undecodable 408": http.StatusRequestTimeout} {
		t.Run(name, func(t *testing.T) {
			var updateCalls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
					return
				}
				if r.Form.Get("Action") != "UpdateTemplate" {
					t.Errorf("unexpected action %s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				updateCalls.Add(1)
				w.WriteHeader(statusCode)
				if statusCode == http.StatusRequestTimeout {
					if _, err := w.Write([]byte("not-json")); err != nil {
						t.Error(err)
					}
				}
			}))
			t.Cleanup(server.Close)
			credential, err := credentials.NewCredential(new(credentials.Config).
				SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
			if err != nil {
				t.Fatal(err)
			}
			endpoints := new(sync.Map)
			endpoint := server.URL[len("http://"):]
			t.Setenv("NO_PROXY", endpoint)
			clientConfig := &config.Config{
				AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
				RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
				Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
			}
			aliyunClient, err := tfclient.NewClient(clientConfig)
			if err != nil {
				t.Fatal(err)
			}
			endpoints.Store("ros", endpoint)
			resourceSchema := unitTestProviderResources()["alicloud_ros_template"].Schema
			oldBody := `{"ROSTemplateFormatVersion":"2015-09-01"}`
			newBody := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"VpcName":{"Type":"String"}}}`
			data, err := schema.InternalMap(resourceSchema).Data(&terraform.InstanceState{
				ID: "template-id", Attributes: map[string]string{"template_body": oldBody},
			}, &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
				"template_body": {Old: oldBody, New: newBody},
			}})
			if err != nil {
				t.Fatal(err)
			}
			updateErr := resourceAlicloudRosTemplateUpdate(data, aliyunClient)
			assert.Equal(t, int32(1), updateCalls.Load())
			if assert.Error(t, updateErr) {
				assert.Contains(t, updateErr.Error(), "unknown")
				assert.Contains(t, updateErr.Error(), "check the latest template version")
			}
		})
	}
}
