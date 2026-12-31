package ros

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAlicloudROSChangeSet(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"change_set_name":   "CreateChangeSetValue",
		"stack_name":        "CreateChangeSetValue",
		"change_set_type":   "CreateChangeSetValue",
		"description":       "CreateChangeSetValue",
		"template_body":     "CreateChangeSetValue",
		"disable_rollback":  false,
		"notification_urls": []string{"CreateChangeSetValue"},
		"ram_role_name":     "CreateChangeSetValue",
		"parameters": []map[string]interface{}{
			{
				"parameter_key":   "CreateChangeSetValue",
				"parameter_value": "CreateChangeSetValue",
			},
		},
		"replacement_option":              "CreateChangeSetValue",
		"stack_id":                        "CreateChangeSetValue",
		"stack_policy_body":               "CreateChangeSetValue",
		"stack_policy_during_update_body": "CreateChangeSetValue",
		"stack_policy_during_update_url":  "CreateChangeSetValue",
		"stack_policy_url":                "CreateChangeSetValue",
		"template_url":                    "CreateChangeSetValue",
		"timeout_in_minutes":              60,
		"use_previous_parameters":         false,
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
		// GetChangeSet
		"ChangeSetName":   "CreateChangeSetValue",
		"ChangeSetType":   "CreateChangeSetValue",
		"Description":     "CreateChangeSetValue",
		"DisableRollback": "CreateChangeSetValue",
		"Parameters": []interface{}{
			map[string]interface{}{
				"ParameterKey":   "CreateChangeSetValue",
				"ParameterValue": "CreateChangeSetValue",
			},
		},
		"StackId":          "CreateChangeSetValue",
		"StackName":        "CreateChangeSetValue",
		"Status":           "CREATE_COMPLETE",
		"TemplateBody":     "CreateChangeSetValue",
		"TimeoutInMinutes": 60,
		"ChangeSetId":      "CreateChangeSetValue",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateChangeSet
		"ChangeSetId": "CreateChangeSetValue",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ros_change_set", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	diags := resourceAlicloudRosChangeSetCreate(context.Background(), dInit, rawClient)
	patches.Reset()
	assert.True(t, diags.HasError())
	ReadMockResponseDiff := map[string]interface{}{
		// GetChangeSet Response
		"ChangeSetId": "CreateChangeSetValue",
	}
	oldWaitDelay := rosChangeSetCreateWaitDelay
	rosChangeSetCreateWaitDelay = 10 * time.Millisecond
	defer func() { rosChangeSetCreateWaitDelay = oldWaitDelay }()
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			if action == "GetChangeSet" {
				return ReadMockResponse, nil
			}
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
		})
		doRequestPatches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return ReadMockResponse, nil
		})
		diags = resourceAlicloudRosChangeSetCreate(context.Background(), dInit, rawClient)
		rpcPatches.Reset()
		doRequestPatches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.True(t, diags.HasError())
		default:
			assert.False(t, diags.HasError())
			dCompare, _ := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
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
			if *action == "GetChangeSet" {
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
		err := resourceAlicloudRosChangeSetRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewRosClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAlicloudRosChangeSetDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteChangeSet" {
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
		err := resourceAlicloudRosChangeSetDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}

}

func newChangeSetCreateTestData(t *testing.T) *schema.ResourceData {
	t.Helper()
	p := unitTestProviderResources()
	d, err := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
	assert.Nil(t, err)
	d.MarkNewResource()
	assert.Nil(t, d.Set("change_set_name", "change-set-name"))
	assert.Nil(t, d.Set("change_set_type", "CREATE"))
	assert.Nil(t, d.Set("stack_name", "stack-name"))
	assert.Nil(t, d.Set("template_body", `{"ROSTemplateFormatVersion":"2015-09-01"}`))
	return d
}

func TestUnitAlicloudROSChangeSetCreateActionInProgress(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := newChangeSetCreateTestData(t)

	oldDelay := rosChangeSetCreateWaitDelay
	rosChangeSetCreateWaitDelay = 10 * time.Millisecond
	defer func() { rosChangeSetCreateWaitDelay = oldDelay }()

	readResponse := map[string]interface{}{
		"ChangeSetId":      "change-set-id",
		"ChangeSetName":    "change-set-name",
		"ChangeSetType":    "CREATE",
		"Description":      "",
		"DisableRollback":  false,
		"Parameters":       []interface{}{},
		"StackId":          "stack-id",
		"StackName":        "stack-name",
		"Status":           "CREATE_COMPLETE",
		"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"TimeoutInMinutes": 60,
	}
	describePatches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return readResponse, nil
	})
	defer describePatches.Reset()

	attempts := 0
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if action == "GetChangeSet" {
			return readResponse, nil
		}
		attempts++
		if attempts == 1 {
			return nil, &tea.SDKError{
				Code:       helper.String("ActionInProgress"),
				Message:    helper.String("Stack change-set-name already has an action in progress"),
				StatusCode: tea.Int(409),
			}
		}
		return map[string]interface{}{"ChangeSetId": "change-set-id"}, nil
	})
	defer rpcPatches.Reset()

	diags := resourceAlicloudRosChangeSetCreate(context.Background(), d, rawClient)
	assert.False(t, diags.HasError(), "expected ActionInProgress to be retried, got %v", diags)
	assert.Equal(t, 2, attempts)
	assert.Equal(t, "change-set-id", d.Id())
}

func TestUnitAlicloudROSChangeSetCreateActionInProgressBudgetExhausted(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := newChangeSetCreateTestData(t)

	attempts := 0
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		attempts++
		return nil, &tea.SDKError{
			Code:       helper.String("ActionInProgress"),
			Message:    helper.String("Stack change-set-name already has an action in progress"),
			StatusCode: tea.Int(409),
		}
	})
	defer rpcPatches.Reset()

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	start := time.Now()
	diags := resourceAlicloudRosChangeSetCreate(ctx, d, rawClient)
	assert.True(t, diags.HasError())
	var msg strings.Builder
	for _, dg := range diags {
		msg.WriteString(dg.Summary)
		msg.WriteString(dg.Detail)
	}
	assert.Contains(t, msg.String(), "ActionInProgress")
	assert.GreaterOrEqual(t, attempts, 2)
	assert.Less(t, time.Since(start), 15*time.Second)
}

func TestUnitAlicloudROSChangeSetCreateActionInProgressCanceled(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := newChangeSetCreateTestData(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	attempts := 0
	var cancelOnce sync.Once
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		attempts++
		cancelOnce.Do(func() {
			go func() {
				time.Sleep(50 * time.Millisecond)
				cancel()
			}()
		})
		return nil, &tea.SDKError{
			Code:       helper.String("ActionInProgress"),
			Message:    helper.String("Stack change-set-name already has an action in progress"),
			StatusCode: tea.Int(409),
		}
	})

	diags := resourceAlicloudRosChangeSetCreate(ctx, d, rawClient)
	time.Sleep(20 * time.Millisecond)
	rpcPatches.Reset()
	assert.True(t, diags.HasError())
	var msg strings.Builder
	for _, dg := range diags {
		msg.WriteString(dg.Summary)
		msg.WriteString(dg.Detail)
	}
	assert.Contains(t, msg.String(), "was canceled")
	assert.Contains(t, msg.String(), "ActionInProgress")
	assert.NotContains(t, msg.String(), "Timeout:")
	assert.GreaterOrEqual(t, attempts, 1)
}

func TestUnitAlicloudROSChangeSetCreateNonTransientErrorsFailFast(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{
			name: "ChangeSetExists",
			err: &tea.SDKError{
				Code:       helper.String("ChangeSetExists"),
				Message:    helper.String("The ChangeSet already exists"),
				StatusCode: tea.Int(409),
			},
		},
		{
			name: "InvalidParameter",
			err: &tea.SDKError{
				Code:       helper.String("InvalidParameter"),
				Message:    helper.String("The specified parameter is invalid"),
				StatusCode: tea.Int(400),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
			d := newChangeSetCreateTestData(t)

			attempts := 0
			rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				attempts++
				return nil, tc.err
			})
			defer rpcPatches.Reset()

			start := time.Now()
			diags := resourceAlicloudRosChangeSetCreate(context.Background(), d, rawClient)
			assert.True(t, diags.HasError())
			assert.Equal(t, 1, attempts)
			var msg strings.Builder
			for _, dg := range diags {
				msg.WriteString(dg.Summary)
				msg.WriteString(dg.Detail)
			}
			assert.Contains(t, msg.String(), tc.name)
			assert.Less(t, time.Since(start), 5*time.Second)
		})
	}
}

func TestUnitAlicloudROSChangeSetParametersMappingAndReadFilter(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := newChangeSetCreateTestData(t)
	assert.Nil(t, d.Set("parameters", []map[string]interface{}{
		{
			"parameter_key":   "VpcName",
			"parameter_value": "demo",
		},
	}))

	oldDelay := rosChangeSetCreateWaitDelay
	rosChangeSetCreateWaitDelay = 10 * time.Millisecond
	defer func() { rosChangeSetCreateWaitDelay = oldDelay }()

	readResponse := map[string]interface{}{
		"ChangeSetId":     "change-set-id",
		"ChangeSetName":   "change-set-name",
		"ChangeSetType":   "CREATE",
		"Description":     "",
		"DisableRollback": false,
		"Parameters": []interface{}{
			map[string]interface{}{"ParameterKey": "ALIYUN::Region", "ParameterValue": "cn-hangzhou"},
			map[string]interface{}{"ParameterKey": "VpcName", "ParameterValue": "demo"},
		},
		"StackId":          "stack-id",
		"StackName":        "stack-name",
		"Status":           "CREATE_COMPLETE",
		"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"TimeoutInMinutes": 60,
	}
	describePatches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return readResponse, nil
	})
	defer describePatches.Reset()

	var captured map[string]interface{}
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, request map[string]interface{}) (map[string]interface{}, error) {
		if action == "GetChangeSet" {
			return readResponse, nil
		}
		captured = request
		return map[string]interface{}{"ChangeSetId": "change-set-id"}, nil
	})
	defer rpcPatches.Reset()

	diags := resourceAlicloudRosChangeSetCreate(context.Background(), d, rawClient)
	assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	assert.Equal(t, []map[string]interface{}{
		{
			"ParameterKey":   "VpcName",
			"ParameterValue": "demo",
		},
	}, captured["Parameters"])

	parameters, ok := d.Get("parameters").(*schema.Set)
	assert.True(t, ok)
	assert.Equal(t, []interface{}{
		map[string]interface{}{
			"parameter_key":   "VpcName",
			"parameter_value": "demo",
		},
	}, parameters.List())
}

func TestUnitAlicloudROSChangeSetTemplateBodyDiffSuppress(t *testing.T) {
	p := unitTestProviderResources()
	templateBodySchema := p["alicloud_ros_change_set"].Schema["template_body"]
	body := `{"ROSTemplateFormatVersion":"2015-09-01"}`

	d, err := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
	assert.Nil(t, err)
	assert.False(t, templateBodySchema.DiffSuppressFunc("template_body", body, "", d))

	assert.Nil(t, d.Set("template_url", "oss://bucket/template.json"))
	assert.True(t, templateBodySchema.DiffSuppressFunc("template_body", body, "", d))
	assert.True(t, templateBodySchema.DiffSuppressFunc("template_body", body, body, d))
	assert.False(t, templateBodySchema.DiffSuppressFunc("template_body", body, `{"ROSTemplateFormatVersion":"2015-09-01","Description":"changed"}`, d))
}

func TestUnitAlicloudROSChangeSetReadUpdateStackName(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	readResponse := map[string]interface{}{
		"ChangeSetId":      "change-set-id",
		"ChangeSetName":    "change-set-name",
		"ChangeSetType":    "UPDATE",
		"Description":      "",
		"DisableRollback":  false,
		"Parameters":       []interface{}{},
		"StackId":          "stack-id",
		"StackName":        "referenced-stack-name",
		"Status":           "CREATE_COMPLETE",
		"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"TimeoutInMinutes": 60,
	}
	describePatches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return readResponse, nil
	})
	defer describePatches.Reset()

	p := unitTestProviderResources()
	configured, err := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
	assert.Nil(t, err)
	configured.SetId("change-set-id")
	assert.Nil(t, configured.Set("change_set_name", "change-set-name"))
	assert.Nil(t, configured.Set("change_set_type", "UPDATE"))
	assert.Nil(t, configured.Set("stack_name", "configured-stack-name"))
	assert.Nil(t, resourceAlicloudRosChangeSetRead(configured, rawClient))
	assert.Equal(t, "configured-stack-name", configured.Get("stack_name"))
	assert.Equal(t, "stack-id", configured.Get("stack_id"))

	unconfigured, err := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
	assert.Nil(t, err)
	unconfigured.SetId("change-set-id")
	assert.Nil(t, unconfigured.Set("change_set_name", "change-set-name"))
	assert.Nil(t, unconfigured.Set("change_set_type", "UPDATE"))
	assert.Nil(t, resourceAlicloudRosChangeSetRead(unconfigured, rawClient))
	assert.Equal(t, "referenced-stack-name", unconfigured.Get("stack_name"))
}

func TestUnitAlicloudROSChangeSetImportUpdateWithoutStackNameConverges(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	assert.True(t, r.Schema["stack_name"].Computed)
	describePatches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetId":      "change-set-id",
			"ChangeSetName":    "change-set-name",
			"ChangeSetType":    "UPDATE",
			"Description":      "",
			"DisableRollback":  false,
			"Parameters":       []interface{}{},
			"StackId":          "stack-id",
			"StackName":        "referenced-stack-name",
			"Status":           "CREATE_COMPLETE",
			"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			"TimeoutInMinutes": 60,
		}, nil
	})
	defer describePatches.Reset()

	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.Nil(t, err)
	d.SetId("change-set-id")
	imported, err := r.Importer.State(d, nil)
	assert.Nil(t, err)
	assert.Len(t, imported, 1)
	assert.Nil(t, resourceAlicloudRosChangeSetRead(imported[0], rawClient))
	assert.Equal(t, "referenced-stack-name", imported[0].Get("stack_name"))

	cfg := map[string]interface{}{
		"change_set_name": "change-set-name",
		"change_set_type": "UPDATE",
		"stack_id":        "stack-id",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
	}
	diff, err := r.Diff(context.Background(), imported[0].State(), sdkterraform.NewResourceConfigRaw(cfg), nil)
	assert.Nil(t, err)
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("import plan must not require replacement: %v", diff.Attributes)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("import plan must have no changes: %v", diff.Attributes)
	}
}

func TestUnitAlicloudROSChangeSetImportUpdateKeepsStackName(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	describePatches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetId":      "change-set-id",
			"ChangeSetName":    "change-set-name",
			"ChangeSetType":    "UPDATE",
			"Description":      "",
			"DisableRollback":  false,
			"Parameters":       []interface{}{},
			"StackId":          "stack-id",
			"StackName":        "update-stack-name",
			"Status":           "CREATE_COMPLETE",
			"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			"TimeoutInMinutes": 60,
		}, nil
	})
	defer describePatches.Reset()

	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.Nil(t, err)
	d.SetId("change-set-id")
	imported, err := r.Importer.State(d, nil)
	assert.Nil(t, err)
	assert.Len(t, imported, 1)
	assert.Nil(t, resourceAlicloudRosChangeSetRead(imported[0], rawClient))
	assert.Equal(t, "update-stack-name", imported[0].Get("stack_name"))

	cfg := map[string]interface{}{
		"change_set_name": "change-set-name",
		"change_set_type": "UPDATE",
		"stack_id":        "stack-id",
		"stack_name":      "update-stack-name",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
	}
	diff, err := r.Diff(context.Background(), imported[0].State(), sdkterraform.NewResourceConfigRaw(cfg), nil)
	assert.Nil(t, err)
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("import plan must not require replacement: %v", diff.Attributes)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("import plan must have no changes: %v", diff.Attributes)
	}
}

func TestUnitAlicloudROSChangeSetCreateFinalReadCanceled(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := newChangeSetCreateTestData(t)

	oldDelay := rosChangeSetCreateWaitDelay
	rosChangeSetCreateWaitDelay = 10 * time.Millisecond
	defer func() { rosChangeSetCreateWaitDelay = oldDelay }()

	readResponse := map[string]interface{}{
		"ChangeSetId":      "change-set-id",
		"ChangeSetName":    "change-set-name",
		"ChangeSetType":    "CREATE",
		"Description":      "",
		"DisableRollback":  false,
		"Parameters":       []interface{}{},
		"StackId":          "stack-id",
		"StackName":        "stack-name",
		"Status":           "CREATE_COMPLETE",
		"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"TimeoutInMinutes": 60,
	}
	describePatches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return readResponse, nil
	})
	defer describePatches.Reset()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	getCalls := atomic.Int32{}
	finalReadStarted := make(chan struct{})
	var finalReadOnce sync.Once
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, callCtx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if action == "CreateChangeSet" {
			return map[string]interface{}{"ChangeSetId": "change-set-id"}, nil
		}
		if getCalls.Add(1) == 1 {
			return readResponse, nil
		}
		finalReadOnce.Do(func() { close(finalReadStarted) })
		<-callCtx.Done()
		return nil, callCtx.Err()
	})
	defer rpcPatches.Reset()

	go func() {
		select {
		case <-finalReadStarted:
			time.Sleep(20 * time.Millisecond)
		case <-time.After(5 * time.Second):
		}
		cancel()
	}()

	diags := resourceAlicloudRosChangeSetCreate(ctx, d, rawClient)
	assert.True(t, diags.HasError())
	var msg strings.Builder
	for _, dg := range diags {
		msg.WriteString(dg.Summary)
		msg.WriteString(dg.Detail)
	}
	assert.Contains(t, msg.String(), "context canceled")
	assert.Contains(t, msg.String(), "change-set-id")
	assert.Equal(t, "change-set-id", d.Id())
	assert.GreaterOrEqual(t, int(getCalls.Load()), 2)
}

func TestUnitAlicloudROSChangeSetCreateFinalReadTimeout(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := newChangeSetCreateTestData(t)

	oldDelay := rosChangeSetCreateWaitDelay
	rosChangeSetCreateWaitDelay = 10 * time.Millisecond
	defer func() { rosChangeSetCreateWaitDelay = oldDelay }()

	readResponse := map[string]interface{}{
		"ChangeSetId":      "change-set-id",
		"ChangeSetName":    "change-set-name",
		"ChangeSetType":    "CREATE",
		"Description":      "",
		"DisableRollback":  false,
		"Parameters":       []interface{}{},
		"StackId":          "stack-id",
		"StackName":        "stack-name",
		"Status":           "CREATE_COMPLETE",
		"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"TimeoutInMinutes": 60,
	}
	describePatches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return readResponse, nil
	})
	defer describePatches.Reset()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	getCalls := atomic.Int32{}
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, callCtx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if action == "CreateChangeSet" {
			return map[string]interface{}{"ChangeSetId": "change-set-id"}, nil
		}
		if getCalls.Add(1) == 1 {
			return readResponse, nil
		}
		<-callCtx.Done()
		return nil, callCtx.Err()
	})
	defer rpcPatches.Reset()

	start := time.Now()
	diags := resourceAlicloudRosChangeSetCreate(ctx, d, rawClient)
	assert.True(t, diags.HasError())
	var msg strings.Builder
	for _, dg := range diags {
		msg.WriteString(dg.Summary)
		msg.WriteString(dg.Detail)
	}
	assert.Contains(t, msg.String(), "deadline exceeded")
	assert.Contains(t, msg.String(), "change-set-id")
	assert.Equal(t, "change-set-id", d.Id())
	assert.GreaterOrEqual(t, int(getCalls.Load()), 2)
	assert.Less(t, time.Since(start), 5*time.Second)
}

func TestUnitAlicloudROSChangeSetCreateRetryBudgetBoundsRequestContext(t *testing.T) {
	var once sync.Once
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The net/http server only watches for a client disconnect after the
		// request body has been consumed.
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
			once.Do(func() { close(requestCanceled) })
			return
		case <-time.After(2 * time.Second):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId":   "test-request-id",
				"ChangeSetId": "late-change-set-id",
			})
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
		MaxRetryTimeout:      1,
	}
	rawClient, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ros", endpoint)

	d := newChangeSetCreateTestData(t)
	start := time.Now()
	diags := resourceAlicloudRosChangeSetCreate(context.Background(), d, rawClient)
	elapsed := time.Since(start)

	assert.True(t, diags.HasError())
	var msg strings.Builder
	for _, dg := range diags {
		msg.WriteString(dg.Summary)
		msg.WriteString(dg.Detail)
	}
	assert.Contains(t, strings.ToLower(msg.String()), "deadline exceeded")
	assert.Equal(t, "", d.Id())
	select {
	case <-requestCanceled:
	case <-time.After(2500 * time.Millisecond):
		t.Fatal("the in-flight request was not canceled when the retry budget ended")
	}
	assert.Less(t, elapsed, 2500*time.Millisecond)
}

func TestUnitAlicloudROSChangeSetReadKeepsConfiguredAliyunParameter(t *testing.T) {
	p := unitTestProviderResources()
	d, err := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
	assert.Nil(t, err)
	d.SetId("change-set-id")
	assert.Nil(t, d.Set("parameters", []map[string]interface{}{
		{
			"parameter_key":   "ALIYUN::Foo",
			"parameter_value": "user-value",
		},
		{
			"parameter_key":   "VpcName",
			"parameter_value": "demo",
		},
	}))

	response := map[string]interface{}{
		"ChangeSetId":   "change-set-id",
		"ChangeSetName": "change-set-name",
		"ChangeSetType": "CREATE",
		"Parameters": []interface{}{
			map[string]interface{}{"ParameterKey": "ALIYUN::Region", "ParameterValue": "cn-hangzhou"},
			map[string]interface{}{"ParameterKey": "ALIYUN::Foo", "ParameterValue": "user-value"},
			map[string]interface{}{"ParameterKey": "VpcName", "ParameterValue": "demo"},
		},
		"StackId":          "stack-id",
		"StackName":        "stack-name",
		"Status":           "CREATE_COMPLETE",
		"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"TimeoutInMinutes": 60,
	}
	assert.Nil(t, resourceAlicloudRosChangeSetSetState(d, response))
	parameters, ok := d.Get("parameters").(*schema.Set)
	assert.True(t, ok)
	assert.ElementsMatch(t, []interface{}{
		map[string]interface{}{"parameter_key": "ALIYUN::Foo", "parameter_value": "user-value"},
		map[string]interface{}{"parameter_key": "VpcName", "parameter_value": "demo"},
	}, parameters.List())
}

func TestUnitAlicloudROSChangeSetRawConfigParameterKeys(t *testing.T) {
	rawWithUserParameter := cty.ObjectVal(map[string]cty.Value{
		"parameters": cty.SetVal([]cty.Value{
			cty.ObjectVal(map[string]cty.Value{
				"parameter_key":   cty.StringVal("ALIYUN::Foo"),
				"parameter_value": cty.StringVal("user-value"),
			}),
			cty.ObjectVal(map[string]cty.Value{
				"parameter_key":   cty.StringVal("VpcName"),
				"parameter_value": cty.StringVal("demo"),
			}),
		}),
	})
	keys, ok := rosChangeSetRawConfigParameterKeys(rawWithUserParameter)
	assert.True(t, ok)
	assert.Equal(t, map[string]struct{}{"ALIYUN::Foo": {}, "VpcName": {}}, keys)

	rawWithoutParameters := cty.ObjectVal(map[string]cty.Value{
		"parameters": cty.NullVal(cty.Set(cty.Object(map[string]cty.Type{
			"parameter_key":   cty.String,
			"parameter_value": cty.String,
		}))),
	})
	keys, ok = rosChangeSetRawConfigParameterKeys(rawWithoutParameters)
	assert.True(t, ok)
	assert.Empty(t, keys)

	keys, ok = rosChangeSetRawConfigParameterKeys(cty.NullVal(cty.DynamicPseudoType))
	assert.False(t, ok)
	assert.Nil(t, keys)
}

func TestUnitAlicloudROSChangeSetCreateActionInProgressThenInFlightCanceled(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := newChangeSetCreateTestData(t)

	actionInProgress := &tea.SDKError{
		Code:       helper.String("ActionInProgress"),
		Message:    helper.String("Stack change-set-name already has an action in progress"),
		StatusCode: tea.Int(409),
	}
	var attempts atomic.Int32
	secondAttempt := make(chan struct{})
	var secondOnce sync.Once
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, callCtx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if attempts.Add(1) == 1 {
			return nil, actionInProgress
		}
		secondOnce.Do(func() { close(secondAttempt) })
		<-callCtx.Done()
		return nil, callCtx.Err()
	})
	defer rpcPatches.Reset()

	go func() {
		select {
		case <-secondAttempt:
			time.Sleep(20 * time.Millisecond)
		case <-time.After(10 * time.Second):
		}
		cancel()
	}()

	diags := resourceAlicloudRosChangeSetCreate(ctx, d, rawClient)
	assert.True(t, diags.HasError())
	var msg strings.Builder
	for _, dg := range diags {
		msg.WriteString(dg.Summary)
		msg.WriteString(dg.Detail)
	}
	assert.Contains(t, msg.String(), "was canceled")
	assert.Contains(t, msg.String(), "ActionInProgress")
	assert.NotContains(t, msg.String(), "Timeout:")
	assert.GreaterOrEqual(t, int(attempts.Load()), 2)
}

func TestUnitAlicloudROSChangeSetCreateActionInProgressThenInFlightDeadline(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := newChangeSetCreateTestData(t)

	actionInProgress := &tea.SDKError{
		Code:       helper.String("ActionInProgress"),
		Message:    helper.String("Stack change-set-name already has an action in progress"),
		StatusCode: tea.Int(409),
	}
	var attempts atomic.Int32
	rpcPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, callCtx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		if attempts.Add(1) == 1 {
			return nil, actionInProgress
		}
		<-callCtx.Done()
		return nil, callCtx.Err()
	})
	defer rpcPatches.Reset()

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	start := time.Now()
	diags := resourceAlicloudRosChangeSetCreate(ctx, d, rawClient)
	assert.True(t, diags.HasError())
	var msg strings.Builder
	for _, dg := range diags {
		msg.WriteString(dg.Summary)
		msg.WriteString(dg.Detail)
	}
	assert.Contains(t, msg.String(), "ActionInProgress")
	assert.Contains(t, msg.String(), "deadline exceeded")
	assert.GreaterOrEqual(t, int(attempts.Load()), 2)
	assert.Less(t, time.Since(start), 15*time.Second)

	cause := rosChangeSetCreateAttemptCause(actionInProgress, nil, context.DeadlineExceeded)
	if !errors.Is(cause, context.DeadlineExceeded) {
		t.Fatalf("attempt cause lost the deadline error: %v", cause)
	}
	if !errors.Is(cause, actionInProgress) {
		t.Fatalf("attempt cause lost the service error: %v", cause)
	}
}

func newROSChangeSetTestClient(t *testing.T, serverURL string, maxRetryTimeout int) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
		MaxRetryTimeout:      maxRetryTimeout,
	}
	rawClient, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ros", endpoint)
	return rawClient
}

func TestUnitAlicloudROSChangeSetCreateWaitPollingContext(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout time.Duration
		cancel  bool
	}{
		{name: "deadline", timeout: 900 * time.Millisecond},
		{name: "canceled", cancel: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var getRequests atomic.Int32
			waitStarted := make(chan struct{})
			waitCanceled := make(chan struct{})
			var waitOnce, canceledOnce sync.Once
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				action := r.URL.Query().Get("Action")
				_, _ = io.Copy(io.Discard, r.Body)
				switch action {
				case "CreateChangeSet":
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"RequestId":   "test-request-id",
						"ChangeSetId": "change-set-id",
					})
				case "GetChangeSet":
					getRequests.Add(1)
					waitOnce.Do(func() { close(waitStarted) })
					<-r.Context().Done()
					canceledOnce.Do(func() { close(waitCanceled) })
				default:
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id"})
				}
			}))
			t.Cleanup(server.Close)

			rawClient := newROSChangeSetTestClient(t, server.URL, 0)
			d := newChangeSetCreateTestData(t)
			oldDelay := rosChangeSetCreateWaitDelay
			rosChangeSetCreateWaitDelay = 10 * time.Millisecond
			defer func() { rosChangeSetCreateWaitDelay = oldDelay }()

			var ctx context.Context
			var cancel context.CancelFunc
			if tc.cancel {
				ctx, cancel = context.WithCancel(context.Background())
				go func() {
					select {
					case <-waitStarted:
						time.Sleep(50 * time.Millisecond)
					case <-time.After(10 * time.Second):
					}
					cancel()
				}()
			} else {
				ctx, cancel = context.WithTimeout(context.Background(), tc.timeout)
			}
			defer cancel()

			start := time.Now()
			diags := resourceAlicloudRosChangeSetCreate(ctx, d, rawClient)
			elapsed := time.Since(start)
			assert.True(t, diags.HasError())
			var msg strings.Builder
			for _, dg := range diags {
				msg.WriteString(dg.Summary)
				msg.WriteString(dg.Detail)
			}
			if tc.cancel {
				assert.Contains(t, msg.String(), "context canceled")
			} else {
				lowerMsg := strings.ToLower(msg.String())
				if !strings.Contains(lowerMsg, "timeout") && !strings.Contains(lowerMsg, "deadline exceeded") {
					t.Fatalf("expected a wait budget error, got %s", msg.String())
				}
			}
			assert.Contains(t, msg.String(), "change-set-id")
			assert.Equal(t, "change-set-id", d.Id())
			assert.Less(t, elapsed, 5*time.Second)
			select {
			case <-waitCanceled:
			case <-time.After(3 * time.Second):
				t.Fatal("the wait-phase GetChangeSet request was not canceled when the context ended")
			}
			time.Sleep(150 * time.Millisecond)
			assert.Equal(t, int32(1), getRequests.Load())
		})
	}
}

func TestUnitAlicloudROSChangeSetImportPreservesUserAliyunParameter(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	r := unitTestProviderResources()["alicloud_ros_change_set"]

	describePatches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetId":     "change-set-id",
			"ChangeSetName":   "change-set-name",
			"ChangeSetType":   "CREATE",
			"Description":     "",
			"DisableRollback": false,
			"Parameters": []interface{}{
				map[string]interface{}{"ParameterKey": "ALIYUN::Region", "ParameterValue": "cn-hangzhou"},
				map[string]interface{}{"ParameterKey": "ALIYUN::Foo", "ParameterValue": "user-value"},
				map[string]interface{}{"ParameterKey": "VpcName", "ParameterValue": "demo"},
			},
			"StackId":          "stack-id",
			"StackName":        "stack-name",
			"Status":           "CREATE_COMPLETE",
			"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			"TimeoutInMinutes": 60,
		}, nil
	})
	defer describePatches.Reset()

	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.Nil(t, err)
	d.SetId("change-set-id")
	imported, err := r.Importer.State(d, nil)
	assert.Nil(t, err)
	assert.Len(t, imported, 1)
	assert.Nil(t, resourceAlicloudRosChangeSetRead(imported[0], rawClient))

	parameters, ok := imported[0].Get("parameters").(*schema.Set)
	assert.True(t, ok)
	assert.ElementsMatch(t, []interface{}{
		map[string]interface{}{"parameter_key": "ALIYUN::Foo", "parameter_value": "user-value"},
		map[string]interface{}{"parameter_key": "VpcName", "parameter_value": "demo"},
	}, parameters.List())

	cfg := map[string]interface{}{
		"change_set_name": "change-set-name",
		"change_set_type": "CREATE",
		"stack_name":      "stack-name",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"parameters": []interface{}{
			map[string]interface{}{"parameter_key": "ALIYUN::Foo", "parameter_value": "user-value"},
			map[string]interface{}{"parameter_key": "VpcName", "parameter_value": "demo"},
		},
	}
	diff, err := r.Diff(context.Background(), imported[0].State(), sdkterraform.NewResourceConfigRaw(cfg), nil)
	assert.Nil(t, err)
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("import plan must not require replacement: %v", diff.Attributes)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("import plan must have no changes: %v", diff.Attributes)
	}
}

func TestUnitAlicloudROSChangeSetParameterValueSensitive(t *testing.T) {
	resourceSchema := unitTestProviderResources()["alicloud_ros_change_set"]
	parametersSchema, ok := resourceSchema.Schema["parameters"].Elem.(*schema.Resource)
	if !ok {
		t.Fatal("parameters is not a nested resource")
	}
	if !parametersSchema.Schema["parameter_value"].Sensitive {
		t.Error("parameters.parameter_value must be Sensitive so plan and show hide the value")
	}
	if parametersSchema.Schema["parameter_key"].Sensitive {
		t.Error("parameters.parameter_key must stay readable")
	}
}

func TestUnitAlicloudROSChangeSetMasksParameterValueInDebugLog(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	previousOutput := log.Writer()
	defer log.SetOutput(previousOutput)

	resourceSchema := unitTestProviderResources()["alicloud_ros_change_set"]
	d, err := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
	if err != nil {
		t.Fatalf("create ResourceData: %v", err)
	}
	d.MarkNewResource()
	attributes := map[string]interface{}{
		"change_set_name": "tf-test-change-set",
		"stack_name":      "tf-test-stack",
		"change_set_type": "CREATE",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"parameters": []map[string]interface{}{
			{
				"parameter_key":   "DBPassword",
				"parameter_value": "S3cr3t!",
			},
		},
	}
	for key, value := range attributes {
		if err := d.Set(key, value); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}

	var createCalls, getCalls int32
	var wireRequestHasSecret bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		action := r.Form.Get("Action")
		switch action {
		case "CreateChangeSet":
			atomic.AddInt32(&createCalls, 1)
			for _, values := range r.Form {
				for _, value := range values {
					if strings.Contains(value, "S3cr3t!") {
						wireRequestHasSecret = true
					}
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ChangeSetId": "cs-test-id",
				"RequestId":   "test-request-id",
			})
		case "GetChangeSet":
			atomic.AddInt32(&getCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ChangeSetId":     "cs-test-id",
				"ChangeSetName":   "tf-test-change-set",
				"ChangeSetType":   "CREATE",
				"Description":     "tf-test-description",
				"DisableRollback": false,
				"Parameters": []interface{}{
					map[string]interface{}{
						"ParameterKey":   "DBPassword",
						"ParameterValue": "S3cr3t!",
					},
				},
				"RequestId":        "test-request-id",
				"StackId":          "stack-test-id",
				"StackName":        "tf-test-stack",
				"Status":           "CREATE_COMPLETE",
				"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
				"TimeoutInMinutes": 60,
			})
		default:
			t.Errorf("unexpected RPC action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("mock-access-key").SetAccessKeySecret("mock-secret-key"))
	if err != nil {
		t.Fatalf("create mock credential: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	conf := config.Config{
		RegionId:             "cn-hangzhou",
		AccessKey:            "mock-access-key",
		SecretKey:            "mock-secret-key",
		Credential:           credential,
		AccountType:          "Domestic",
		SkipRegionValidation: true,
		Protocol:             "http",
		Endpoints:            new(sync.Map),
		SignVersion:          new(sync.Map),
	}
	aliyunClient, err := tfclient.NewClient(&conf)
	if err != nil {
		t.Fatalf("create mock AliyunClient: %v", err)
	}
	conf.Endpoints.Store("ros", endpoint)

	var buf bytes.Buffer
	log.SetOutput(&buf)

	waitPatches := gomonkey.ApplyMethod(reflect.TypeOf(&retry.StateChangeConf{}), "WaitForStateContext", func(conf *retry.StateChangeConf, _ context.Context) (interface{}, error) {
		if len(conf.Pending) == 0 {
			return nil, nil
		}
		result, state, err := conf.Refresh()
		if err != nil {
			return nil, err
		}
		for _, target := range conf.Target {
			if state == target {
				return result, nil
			}
		}
		return result, nil
	})
	defer waitPatches.Reset()

	if diags := resourceAlicloudRosChangeSetCreate(context.Background(), d, aliyunClient); diags.HasError() {
		t.Fatalf("resourceAlicloudRosChangeSetCreate: %v", diags)
	}
	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Errorf("CreateChangeSet calls = %d, want 1", got)
	}
	if got := atomic.LoadInt32(&getCalls); got < 1 {
		t.Errorf("GetChangeSet calls = %d, want at least 1", got)
	}

	out := buf.String()
	if strings.Contains(out, "S3cr3t!") {
		t.Errorf("debug log leaked parameter_value:\n%s", out)
	}
	for _, expected := range []string{"DBPassword", "CreateChangeSet", "GetChangeSet", "cs-test-id", "***"} {
		if !strings.Contains(out, expected) {
			t.Errorf("debug log lost %q:\n%s", expected, out)
		}
	}
	if !wireRequestHasSecret {
		t.Error("CreateChangeSet wire request must keep the original parameter value")
	}

	parameters, ok := d.Get("parameters").(*schema.Set)
	if !ok {
		t.Fatal("parameters state is not a set")
	}
	parametersList := parameters.List()
	if len(parametersList) != 1 {
		t.Fatalf("parameters state length = %d, want 1", len(parametersList))
	}
	if got := parametersList[0].(map[string]interface{})["parameter_value"]; got != "S3cr3t!" {
		t.Errorf("parameters state parameter_value = %v, want kept value", got)
	}
}
