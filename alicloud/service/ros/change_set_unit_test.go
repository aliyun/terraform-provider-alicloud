package ros

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func rosChangeSetPatchRpcPostContext(double func(*tfclient.AliyunClient, context.Context, string, string, string, map[string]interface{}, map[string]interface{}) (map[string]interface{}, error)) *gomonkey.Patches {
	return gomonkey.ApplyGlobalVar(&rosChangeSetRpcPostWithContext, double)
}

func rosChangeSetPatchRpcPostLegacy(double func(*tfclient.AliyunClient, string, string, string, map[string]interface{}, map[string]interface{}, bool) (map[string]interface{}, error)) *gomonkey.Patches {
	return gomonkey.ApplyGlobalVar(&rosChangeSetRpcPost, double)
}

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
		"replacement_option": "CreateChangeSetValue",
		"resource_group_id":  "CreateChangeSetValue",
		"resources_to_import": []map[string]interface{}{
			{
				"resource_identifier": map[string]interface{}{"VpcId": "CreateChangeSetValue"},
				"logical_resource_id": "CreateChangeSetValue",
				"resource_type":       "CreateChangeSetValue",
			},
		},
		"stack_id":                        "CreateChangeSetValue",
		"stack_policy_body":               "CreateChangeSetValue",
		"stack_policy_during_update_body": "CreateChangeSetValue",
		"stack_policy_during_update_url":  "CreateChangeSetValue",
		"stack_policy_url":                "CreateChangeSetValue",
		"tags":                            map[string]interface{}{"Created": "TF"},
		"taint_resources":                 []string{"CreateChangeSetValue"},
		"template_id":                     "CreateChangeSetValue",
		"template_scratch_id":             "CreateChangeSetValue",
		"template_url":                    "CreateChangeSetValue",
		"template_version":                "CreateChangeSetValue",
		"parallelism":                     10,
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
	stateConfPatch := gomonkey.ApplyFunc(helper.BuildStateConf, func(pending, target []string, timeout, delay time.Duration, f retry.StateRefreshFunc) *retry.StateChangeConf {
		return &retry.StateChangeConf{
			Pending:    pending,
			Target:     target,
			Refresh:    f,
			Timeout:    timeout,
			Delay:      0,
			MinTimeout: 0,
		}
	})
	defer stateConfPatch.Reset()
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
		"ResourceGroupId":  "CreateChangeSetValue",
		"Tags": []interface{}{
			map[string]interface{}{
				"Key":   "Created",
				"Value": "TF",
			},
		},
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
	patches := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
		return failedResponseMock("loadEndpoint error")
	})
	diags := resourceAlicloudRosChangeSetCreate(context.Background(), dInit, rawClient)
	patches.Reset()
	assert.True(t, diags.HasError())
	ReadMockResponseDiff := map[string]interface{}{
		// GetChangeSet Response
		"ChangeSetId": "CreateChangeSetValue",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		rpcPatches := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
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
	patches = rosChangeSetPatchRpcPostLegacy(func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		return failedResponseMock("loadEndpoint error")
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

func TestUnitAlicloudROSChangeSetReadClearsOmittedFields(t *testing.T) {
	p := unitTestProviderResources()
	responses := []map[string]interface{}{
		{
			"ChangeSetName":    "name",
			"ChangeSetType":    "CREATE",
			"Status":           "CREATE_COMPLETE",
			"TimeoutInMinutes": 60,
		},
		{
			"ChangeSetName":    "name",
			"ChangeSetType":    "CREATE",
			"Status":           "CREATE_COMPLETE",
			"TimeoutInMinutes": 60,
			"Parameters": []interface{}{
				map[string]interface{}{"ParameterKey": "ALIYUN::Region", "ParameterValue": "cn-hangzhou"},
			},
			"ResourceGroupId": "",
		},
	}
	for _, response := range responses {
		d, _ := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
		d.SetId("cs-omitted")
		assert.Nil(t, d.Set("parameters", []map[string]interface{}{
			{"parameter_key": "VpcName", "parameter_value": "vpc-name"},
		}))
		assert.Nil(t, d.Set("resource_group_id", "rg-stale"))
		assert.Nil(t, d.Set("tags", map[string]interface{}{"Old": "stale"}))
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
			return response, nil
		})
		err := resourceAlicloudRosChangeSetRead(d, &tfclient.AliyunClient{})
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, 0, d.Get("parameters").(*schema.Set).Len())
		assert.Equal(t, "", d.Get("resource_group_id"))
		assert.Equal(t, 0, len(d.Get("tags").(map[string]interface{})))
	}
}

func TestUnitAlicloudROSChangeSetReadMissingParameterValue(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.NoError(t, err)
	d.SetId("cs-null-default")
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetName": "cs-null-default",
			"ChangeSetType": "CREATE",
			"Status":        "CREATE_COMPLETE",
			"Parameters": []interface{}{
				map[string]interface{}{"ParameterKey": "Nullable"},
				map[string]interface{}{"ParameterKey": "VpcName", "ParameterValue": "vpc-name"},
			},
			"TimeoutInMinutes": 60,
		}, nil
	})
	defer patches.Reset()
	assert.NoError(t, resourceAlicloudRosChangeSetRead(d, &tfclient.AliyunClient{}))
	parameters := d.Get("parameters").(*schema.Set).List()
	values := make(map[string]string, len(parameters))
	for _, item := range parameters {
		parameter := item.(map[string]interface{})
		values[fmt.Sprint(parameter["parameter_key"])] = fmt.Sprint(parameter["parameter_value"])
	}
	assert.Equal(t, map[string]string{"Nullable": "", "VpcName": "vpc-name"}, values)
}

func TestUnitAlicloudROSChangeSetTemplateSourceValidation(t *testing.T) {
	minimalTemplateBody := `{"ROSTemplateFormatVersion":"2015-09-01"}`
	build := func(attrs map[string]string) cty.Value {
		values := map[string]cty.Value{}
		for _, attr := range []string{"template_body", "template_url", "template_id", "template_scratch_id", "template_version"} {
			if v, ok := attrs[attr]; ok {
				values[attr] = cty.StringVal(v)
			} else {
				values[attr] = cty.NullVal(cty.String)
			}
		}
		return cty.ObjectVal(values)
	}
	oneOf := "one of `template_body,template_id,template_scratch_id,template_url` must be specified"
	onlyOne := "only one of `template_body,template_id,template_scratch_id,template_url` can be specified"
	versionRequiresId := "`template_version` requires `template_id`"
	for _, tc := range []struct {
		name     string
		creating bool
		attrs    map[string]string
		wantErr  string
	}{
		{name: "creating_body_only", creating: true, attrs: map[string]string{"template_body": minimalTemplateBody}},
		{name: "creating_id_with_version", creating: true, attrs: map[string]string{"template_id": "tpl-1", "template_version": "v1"}},
		{name: "creating_id_without_version", creating: true, attrs: map[string]string{"template_id": "tpl-1"}},
		{name: "creating_scratch_only", creating: true, attrs: map[string]string{"template_scratch_id": "scratch-1"}},
		{name: "creating_url_only", creating: true, attrs: map[string]string{"template_url": "https://ros-template.example.com/template.json"}},
		{name: "creating_empty_body_with_valid_url", creating: true, attrs: map[string]string{"template_body": "", "template_url": "https://ros-template.example.com/template.json"}},
		{name: "creating_id_with_empty_version", creating: true, attrs: map[string]string{"template_id": "tpl-1", "template_version": ""}},
		{name: "creating_no_source", creating: true, wantErr: oneOf},
		{name: "creating_only_empty_source", creating: true, attrs: map[string]string{"template_id": ""}, wantErr: oneOf},
		{name: "creating_body_and_url", creating: true, attrs: map[string]string{"template_body": minimalTemplateBody, "template_url": "https://ros-template.example.com/template.json"}, wantErr: onlyOne},
		{name: "creating_body_and_scratch", creating: true, attrs: map[string]string{"template_body": minimalTemplateBody, "template_scratch_id": "scratch-1"}, wantErr: onlyOne},
		{name: "creating_id_and_url", creating: true, attrs: map[string]string{"template_id": "tpl-1", "template_url": "https://ros-template.example.com/template.json"}, wantErr: onlyOne},
		{name: "creating_version_without_id", creating: true, attrs: map[string]string{"template_body": minimalTemplateBody, "template_version": "v1"}, wantErr: versionRequiresId},
		{name: "existing_minimal_config_without_source", creating: false},
		{name: "existing_id_with_empty_version", creating: false, attrs: map[string]string{"template_id": "tpl-1", "template_version": ""}},
		{name: "existing_version_without_id", creating: false, attrs: map[string]string{"template_version": "v1"}, wantErr: versionRequiresId},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := rosChangeSetValidateTemplateSource(build(tc.attrs), tc.creating)
			if tc.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			if assert.Error(t, err) {
				assert.Contains(t, err.Error(), tc.wantErr)
			}
		})
	}
	// Unknown values defer the source-count check until Create time.
	assert.NoError(t, rosChangeSetValidateTemplateSource(cty.ObjectVal(map[string]cty.Value{
		"template_body":       cty.NullVal(cty.String),
		"template_id":         cty.NullVal(cty.String),
		"template_scratch_id": cty.NullVal(cty.String),
		"template_url":        cty.UnknownVal(cty.String),
		"template_version":    cty.NullVal(cty.String),
	}), true))
	// A null configuration (destroy planning) never fails source validation.
	assert.NoError(t, rosChangeSetValidateTemplateSource(cty.NullVal(cty.EmptyObject), true))
	// Attributes absent from the raw configuration object count as unset.
	err := rosChangeSetValidateTemplateSource(cty.ObjectVal(map[string]cty.Value{
		"change_set_name": cty.StringVal("cs-minimal"),
	}), true)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), oneOf)
	}
}

func TestUnitAlicloudROSChangeSetTemplateSourceZeroValueSemantics(t *testing.T) {
	oneOf := "one of `template_body,template_id,template_scratch_id,template_url` must be specified"
	build := func(attr string, value cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{attr: value})
	}
	for _, attr := range []string{"template_body", "template_url", "template_id", "template_scratch_id"} {
		// An explicit empty string is treated as unset, never as "must not be
		// empty": creating with no effective source still requires one source.
		err := rosChangeSetValidateTemplateSource(build(attr, cty.StringVal("")), true)
		if assert.Error(t, err, attr) {
			assert.NotContains(t, err.Error(), "must not be empty")
			assert.Contains(t, err.Error(), oneOf)
		}
		// Existing resources and non-create paths accept the empty string.
		assert.NoError(t, rosChangeSetValidateTemplateSource(build(attr, cty.StringVal("")), false), attr)
		// A null source is unset, so creating with only a null source has no
		// effective source; an unknown source defers the count check.
		err = rosChangeSetValidateTemplateSource(build(attr, cty.NullVal(cty.String)), true)
		if assert.Error(t, err, attr) {
			assert.Contains(t, err.Error(), oneOf)
		}
		assert.NoError(t, rosChangeSetValidateTemplateSource(build(attr, cty.NullVal(cty.String)), false), attr)
		assert.NoError(t, rosChangeSetValidateTemplateSource(build(attr, cty.UnknownVal(cty.String)), true), attr)
		assert.NoError(t, rosChangeSetValidateTemplateSource(build(attr, cty.StringVal("value")), true), attr)
	}
	// template_version is only constrained by its non-empty value: an empty
	// string is never rejected as "must not be empty".
	err := rosChangeSetValidateTemplateSource(build("template_version", cty.StringVal("")), true)
	if assert.Error(t, err) {
		assert.NotContains(t, err.Error(), "must not be empty")
		assert.Contains(t, err.Error(), oneOf)
	}
	assert.NoError(t, rosChangeSetValidateTemplateSource(build("template_version", cty.StringVal("")), false))
	// A non-empty template_version requires a non-empty template_id; a valid
	// source still satisfies the exactly-one check first.
	err = rosChangeSetValidateTemplateSource(cty.ObjectVal(map[string]cty.Value{
		"template_body":    cty.StringVal(`{"ROSTemplateFormatVersion":"2015-09-01"}`),
		"template_version": cty.StringVal("v1"),
	}), true)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "`template_version` requires `template_id`")
	}
	// Explicit empty template_version together with template_id is valid.
	assert.NoError(t, rosChangeSetValidateTemplateSource(cty.ObjectVal(map[string]cty.Value{
		"template_id":      cty.StringVal("tpl-1"),
		"template_version": cty.StringVal(""),
	}), true))
}

func TestUnitAlicloudROSChangeSetTemplateSourceSchemaCompatibility(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	minimalTemplateBody := `{"ROSTemplateFormatVersion":"2015-09-01"}`
	for _, tc := range []struct {
		name  string
		attrs map[string]interface{}
	}{
		{
			name: "minimal_config_without_template_source",
			attrs: map[string]interface{}{
				"change_set_name": "cs-minimal",
			},
		},
		{
			name: "empty_source_with_valid_source",
			attrs: map[string]interface{}{
				"change_set_name": "cs-empty-body",
				"template_body":   "",
				"template_url":    "https://ros-template.example.com/template.json",
			},
		},
		{
			name: "template_id_with_empty_version",
			attrs: map[string]interface{}{
				"change_set_name":  "cs-empty-version",
				"template_id":      "tpl-1",
				"template_version": "",
			},
		},
		{
			name: "template_body_only",
			attrs: map[string]interface{}{
				"change_set_name": "cs-body",
				"template_body":   minimalTemplateBody,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := r.Validate(sdkterraform.NewResourceConfigRaw(tc.attrs))
			assert.False(t, diags.HasError(), "%v", diags)
		})
	}
	// Schema validation no longer shrinks the accepted configuration domain;
	// the exactly-one source contract is evaluated by CustomizeDiff/Create.
	diags := r.Validate(sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"change_set_name": "cs-conflict",
		"template_body":   minimalTemplateBody,
		"template_url":    "https://ros-template.example.com/template.json",
	}))
	assert.False(t, diags.HasError(), "%v", diags)
}

func TestUnitAlicloudROSChangeSetResourcesToImportValidation(t *testing.T) {
	entry := func(identifier, logicalResourceId, resourceType cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"resource_identifier": identifier,
			"logical_resource_id": logicalResourceId,
			"resource_type":       resourceType,
		})
	}
	rawConfig := func(entries ...cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"resources_to_import": cty.ListVal(entries),
		})
	}
	validIdentifier := cty.MapVal(map[string]cty.Value{"VpcId": cty.StringVal("vpc-123456")})
	for _, tc := range []struct {
		name    string
		raw     cty.Value
		wantErr string
	}{
		{
			name: "complete_entry",
			raw:  rawConfig(entry(validIdentifier, cty.StringVal("Vpc"), cty.StringVal("ALIYUN::ECS::VPC"))),
		},
		{
			name: "unknown_logical_id_deferred",
			raw:  rawConfig(entry(validIdentifier, cty.UnknownVal(cty.String), cty.StringVal("ALIYUN::ECS::VPC"))),
		},
		{
			name:    "missing_resource_identifier",
			raw:     rawConfig(entry(cty.NullVal(cty.Map(cty.String)), cty.StringVal("Vpc"), cty.StringVal("ALIYUN::ECS::VPC"))),
			wantErr: "resource_identifier is required",
		},
		{
			name:    "empty_resource_identifier",
			raw:     rawConfig(entry(cty.MapValEmpty(cty.String), cty.StringVal("Vpc"), cty.StringVal("ALIYUN::ECS::VPC"))),
			wantErr: "resource_identifier is required",
		},
		{
			name:    "missing_logical_resource_id",
			raw:     rawConfig(entry(validIdentifier, cty.NullVal(cty.String), cty.StringVal("ALIYUN::ECS::VPC"))),
			wantErr: "logical_resource_id is required",
		},
		{
			name:    "empty_logical_resource_id",
			raw:     rawConfig(entry(validIdentifier, cty.StringVal(""), cty.StringVal("ALIYUN::ECS::VPC"))),
			wantErr: "logical_resource_id is required",
		},
		{
			name:    "missing_resource_type",
			raw:     rawConfig(entry(validIdentifier, cty.StringVal("Vpc"), cty.NullVal(cty.String))),
			wantErr: "resource_type is required",
		},
		{
			name:    "empty_resource_type",
			raw:     rawConfig(entry(validIdentifier, cty.StringVal("Vpc"), cty.StringVal(""))),
			wantErr: "resource_type is required",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := rosChangeSetValidateResourcesToImport(tc.raw)
			if tc.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			if assert.Error(t, err) {
				assert.Contains(t, err.Error(), tc.wantErr)
			}
		})
	}
}

func TestUnitAlicloudROSChangeSetResourcesToImportUnknownReplacement(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attrs := map[string]interface{}{
		"change_set_name": "cs-import-unknown",
		"stack_name":      "stack-import-unknown",
		"change_set_type": "IMPORT",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"resources_to_import": []interface{}{map[string]interface{}{
			"resource_identifier": map[string]interface{}{"VpcId": "vpc-123456"},
			"logical_resource_id": "Vpc",
			"resource_type":       "ALIYUN::ECS::VPC",
		}},
	}
	for _, tc := range []struct {
		name  string
		value cty.Value
	}{
		{name: "resource_identifier", value: cty.UnknownVal(cty.Map(cty.String))},
		{name: "logical_resource_id", value: cty.UnknownVal(cty.String)},
		{name: "resource_type", value: cty.UnknownVal(cty.String)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := schema.InternalMap(r.Schema).Data(nil, nil)
			assert.NoError(t, err)
			d.SetId("cs-import-unknown")
			assert.NoError(t, d.Set("change_set_name", "cs-import-unknown"))
			assert.NoError(t, d.Set("stack_name", "stack-import-unknown"))
			assert.NoError(t, d.Set("change_set_type", "IMPORT"))
			assert.NoError(t, d.Set("template_body", `{"ROSTemplateFormatVersion":"2015-09-01"}`))
			assert.NoError(t, d.Set("parameters", []interface{}{}))
			assert.NoError(t, d.Set("tags", map[string]interface{}{}))
			assert.NoError(t, d.Set("resource_group_id", ""))
			assert.NoError(t, d.Set("stack_id", "stack-1"))
			assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
			assert.NoError(t, d.Set("timeout_in_minutes", 60))
			state := d.State()
			rawValues := rosChangeSetUnitRawConfig(r, attrs).AsValueMap()
			entryValues := map[string]cty.Value{
				"resource_identifier": cty.MapVal(map[string]cty.Value{"VpcId": cty.StringVal("vpc-123456")}),
				"logical_resource_id": cty.StringVal("Vpc"),
				"resource_type":       cty.StringVal("ALIYUN::ECS::VPC"),
			}
			entryValues[tc.name] = tc.value
			rawValues["resources_to_import"] = cty.SetVal([]cty.Value{cty.ObjectVal(entryValues)})
			state.RawConfig = cty.ObjectVal(rawValues)
			diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(attrs), cli)
			if assert.Error(t, err, "unknown replacement members must fail before apply deletes the old object") {
				assert.Contains(t, err.Error(), "resources_to_import values must be known at plan time")
			}
			assert.Nil(t, diff)
		})
	}

	t.Run("initial_create_defers_unknown_members", func(t *testing.T) {
		rawValues := rosChangeSetUnitRawConfig(r, attrs).AsValueMap()
		rawValues["resources_to_import"] = cty.SetVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
			"resource_identifier": cty.MapVal(map[string]cty.Value{"VpcId": cty.StringVal("vpc-123456")}),
			"logical_resource_id": cty.UnknownVal(cty.String),
			"resource_type":       cty.StringVal("ALIYUN::ECS::VPC"),
		})})
		state := &sdkterraform.InstanceState{RawConfig: cty.ObjectVal(rawValues)}
		diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(attrs), cli)
		assert.NoError(t, err)
		assert.NotNil(t, diff)
	})
}

func rosChangeSetIntPtr(v int) *int {
	return &v
}

func rosChangeSetUnitRawConfig(r *schema.Resource, attrs map[string]interface{}) cty.Value {
	schemaType := r.CoreConfigSchema().ImpliedType()
	values := make(map[string]cty.Value, len(schemaType.AttributeTypes()))
	for name, attrType := range schemaType.AttributeTypes() {
		values[name] = cty.NullVal(attrType)
	}
	for key, value := range attrs {
		attrType, ok := schemaType.AttributeTypes()[key]
		if !ok {
			panic(fmt.Sprintf("unknown raw config attribute %s", key))
		}
		raw, err := json.Marshal(value)
		if err != nil {
			panic(err)
		}
		converted, err := ctyjson.Unmarshal(raw, attrType)
		if err != nil {
			panic(fmt.Sprintf("invalid raw config value for %s: %v", key, err))
		}
		values[key] = converted
	}
	return cty.ObjectVal(values)
}

func rosChangeSetUnitSetCreateTimeout(t *testing.T, diff *sdkterraform.InstanceDiff) {
	t.Helper()
	createTimeout := 5 * time.Second
	timeouts := &schema.ResourceTimeout{Create: &createTimeout}
	assert.NoError(t, timeouts.DiffEncode(diff))
}

func TestUnitAlicloudROSChangeSetParallelismRequest(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	stateConfPatch := gomonkey.ApplyFunc(helper.BuildStateConf, func(pending, target []string, timeout, delay time.Duration, f retry.StateRefreshFunc) *retry.StateChangeConf {
		return &retry.StateChangeConf{
			Pending:    pending,
			Target:     target,
			Refresh:    f,
			Timeout:    timeout,
			Delay:      0,
			MinTimeout: 0,
		}
	})
	defer stateConfPatch.Reset()
	readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSetWithContext", func(_ *RosService, _ context.Context, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetName":    "cs-unit",
			"ChangeSetType":    "CREATE",
			"Status":           "CREATE_COMPLETE",
			"TimeoutInMinutes": 60,
		}, nil
	})
	defer readPatch.Reset()

	for _, tc := range []struct {
		name        string
		parallelism *int
		wantSent    bool
		wantValue   int
	}{
		{name: "omitted", parallelism: nil, wantSent: false},
		{name: "explicit_zero", parallelism: rosChangeSetIntPtr(0), wantSent: true, wantValue: 0},
		{name: "positive", parallelism: rosChangeSetIntPtr(7), wantSent: true, wantValue: 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createRequest map[string]interface{}
			reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
				createRequest = body
				return map[string]interface{}{"ChangeSetId": "cs-unit-id"}, nil
			})
			defer reqPatch.Reset()
			attrs := map[string]interface{}{
				"change_set_name": "cs-unit",
				"stack_name":      "stack-unit",
				"change_set_type": "CREATE",
				"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			}
			if tc.parallelism != nil {
				attrs["parallelism"] = *tc.parallelism
			}
			config := sdkterraform.NewResourceConfigRaw(attrs)
			diff, err := r.Diff(context.Background(), nil, config, cli)
			assert.NoError(t, err)
			if !assert.NotNil(t, diff) {
				return
			}
			diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
			rosChangeSetUnitSetCreateTimeout(t, diff)
			_, diags := r.Apply(context.Background(), nil, diff, cli)
			assert.False(t, diags.HasError(), "%v", diags)
			if !assert.NotNil(t, createRequest) {
				return
			}
			value, exists := createRequest["Parallelism"]
			if tc.wantSent {
				assert.True(t, exists, "Parallelism must be present in the CreateChangeSet request")
				assert.Equal(t, tc.wantValue, value)
			} else {
				assert.False(t, exists, "Parallelism must be absent from the CreateChangeSet request")
			}
		})
	}
}

func rosChangeSetWireClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-access-key").
		SetAccessKeySecret("unit-secret-key"))
	if err != nil {
		t.Fatalf("create unit credential: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := &sync.Map{}
	endpoints.Store("ros", endpoint)
	aliClient, err := tfclient.NewClient(&tfconfig.Config{
		RegionId:             "cn-hangzhou",
		AccessKey:            "unit-access-key",
		SecretKey:            "unit-secret-key",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          &sync.Map{},
		SkipRegionValidation: true,
		Credential:           credential,
		ClientReadTimeout:    5000,
		ClientConnectTimeout: 5000,
	})
	if err != nil {
		t.Fatalf("create unit client: %v", err)
	}
	return aliClient
}

func TestUnitAlicloudROSChangeSetParallelismWire(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	stateConfPatch := gomonkey.ApplyFunc(helper.BuildStateConf, func(pending, target []string, timeout, delay time.Duration, f retry.StateRefreshFunc) *retry.StateChangeConf {
		return &retry.StateChangeConf{Pending: pending, Target: target, Refresh: f, Timeout: timeout, Delay: 0, MinTimeout: 0}
	})
	defer stateConfPatch.Reset()
	for _, tc := range []struct {
		name        string
		parallelism *int
		wantSent    bool
		wantValue   string
	}{
		{name: "omitted", parallelism: nil, wantSent: false},
		{name: "explicit_zero", parallelism: rosChangeSetIntPtr(0), wantSent: true, wantValue: "0"},
		{name: "positive", parallelism: rosChangeSetIntPtr(7), wantSent: true, wantValue: "7"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var wireValues []string
			var wirePresent bool
			cli := rosChangeSetWireClient(t, func(w http.ResponseWriter, req *http.Request) {
				switch req.FormValue("Action") {
				case "CreateChangeSet":
					wireValues, wirePresent = req.Form["Parallelism"]
					fmt.Fprint(w, `{"ChangeSetId":"cs-wire-id","RequestId":"req-create"}`)
				case "GetChangeSet":
					fmt.Fprint(w, `{"ChangeSetId":"cs-wire-id","ChangeSetName":"cs-wire","ChangeSetType":"CREATE","Status":"CREATE_COMPLETE","Parameters":[],"Tags":[],"TimeoutInMinutes":60,"RequestId":"req-get"}`)
				default:
					t.Errorf("unexpected action %q", req.FormValue("Action"))
					fmt.Fprint(w, `{}`)
				}
			})
			attrs := map[string]interface{}{
				"change_set_name": "cs-wire",
				"stack_name":      "stack-wire",
				"change_set_type": "CREATE",
				"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			}
			if tc.parallelism != nil {
				attrs["parallelism"] = *tc.parallelism
			}
			diff, err := r.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(attrs), cli)
			assert.NoError(t, err)
			if !assert.NotNil(t, diff) {
				return
			}
			diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
			rosChangeSetUnitSetCreateTimeout(t, diff)
			_, diags := r.Apply(context.Background(), nil, diff, cli)
			assert.False(t, diags.HasError(), "%v", diags)
			assert.Equal(t, tc.wantSent, wirePresent)
			if tc.wantSent {
				assert.Equal(t, []string{tc.wantValue}, wireValues)
			}
		})
	}
}

func TestUnitAlicloudROSChangeSetCreateGetChangeSetCancellationWire(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	stateConfPatch := gomonkey.ApplyFunc(helper.BuildStateConf, func(pending, target []string, timeout, delay time.Duration, f retry.StateRefreshFunc) *retry.StateChangeConf {
		return &retry.StateChangeConf{Pending: pending, Target: target, Refresh: f, Timeout: timeout, Delay: 0, MinTimeout: 10 * time.Millisecond}
	})
	defer stateConfPatch.Reset()
	for _, phase := range []string{"wait", "final_read"} {
		t.Run(phase, func(t *testing.T) {
			var getCalls int32
			requestStarted := make(chan struct{})
			requestCanceled := make(chan struct{})
			cli := rosChangeSetWireClient(t, func(w http.ResponseWriter, req *http.Request) {
				switch req.FormValue("Action") {
				case "CreateChangeSet":
					fmt.Fprint(w, `{"ChangeSetId":"cs-cancel-wire","RequestId":"req-create"}`)
				case "GetChangeSet":
					call := atomic.AddInt32(&getCalls, 1)
					block := (phase == "wait" && call == 1) || (phase == "final_read" && call == 2)
					if block {
						close(requestStarted)
						<-req.Context().Done()
						close(requestCanceled)
						return
					}
					fmt.Fprint(w, `{"ChangeSetId":"cs-cancel-wire","ChangeSetName":"cs-cancel-wire","ChangeSetType":"CREATE","Status":"CREATE_COMPLETE","Parameters":[],"Tags":[],"TimeoutInMinutes":60,"RequestId":"req-get"}`)
				default:
					t.Errorf("unexpected action %q", req.FormValue("Action"))
					fmt.Fprint(w, `{}`)
				}
			})
			attrs := map[string]interface{}{
				"change_set_name": "cs-cancel-wire",
				"stack_name":      "stack-cancel-wire",
				"change_set_type": "CREATE",
				"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			}
			diff, err := r.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(attrs), cli)
			assert.NoError(t, err)
			if !assert.NotNil(t, diff) {
				return
			}
			diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
			rosChangeSetUnitSetCreateTimeout(t, diff)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			go func() {
				select {
				case <-requestStarted:
					cancel()
				case <-ctx.Done():
				}
			}()
			_, diags := r.Apply(ctx, nil, diff, cli)
			assert.True(t, diags.HasError())
			select {
			case <-requestCanceled:
			case <-time.After(2 * time.Second):
				t.Fatalf("GetChangeSet request did not receive cancellation during %s", phase)
			}
		})
	}
}

func TestUnitAlicloudROSChangeSetGetChangeSetRetriesWithinBudget(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	stateConfPatch := gomonkey.ApplyFunc(helper.BuildStateConf, func(pending, target []string, timeout, delay time.Duration, f retry.StateRefreshFunc) *retry.StateChangeConf {
		return &retry.StateChangeConf{Pending: pending, Target: target, Refresh: f, Timeout: timeout, Delay: 0, MinTimeout: 10 * time.Millisecond}
	})
	defer stateConfPatch.Reset()
	for _, phase := range []string{"wait", "final_read"} {
		t.Run(phase, func(t *testing.T) {
			var getCalls int32
			cli := rosChangeSetWireClient(t, func(w http.ResponseWriter, req *http.Request) {
				switch req.FormValue("Action") {
				case "CreateChangeSet":
					fmt.Fprint(w, `{"ChangeSetId":"cs-retry-wire","RequestId":"req-create"}`)
				case "GetChangeSet":
					call := atomic.AddInt32(&getCalls, 1)
					fail := (phase == "wait" && call == 1) || (phase == "final_read" && call == 2)
					if fail {
						w.WriteHeader(http.StatusInternalServerError)
						fmt.Fprint(w, `{"Code":"InternalError","Message":"transient failure","RequestId":"req-transient"}`)
						return
					}
					fmt.Fprint(w, `{"ChangeSetId":"cs-retry-wire","ChangeSetName":"cs-retry-wire","ChangeSetType":"CREATE","Status":"CREATE_COMPLETE","Parameters":[],"Tags":[],"TimeoutInMinutes":60,"RequestId":"req-get"}`)
				default:
					t.Errorf("unexpected action %q", req.FormValue("Action"))
					fmt.Fprint(w, `{}`)
				}
			})
			attrs := map[string]interface{}{
				"change_set_name": "cs-retry-wire",
				"stack_name":      "stack-retry-wire",
				"change_set_type": "CREATE",
				"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			}
			diff, err := r.Diff(context.Background(), nil, sdkterraform.NewResourceConfigRaw(attrs), cli)
			assert.NoError(t, err)
			if !assert.NotNil(t, diff) {
				return
			}
			diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
			createTimeout := 10 * time.Second
			timeouts := &schema.ResourceTimeout{Create: &createTimeout}
			assert.NoError(t, timeouts.DiffEncode(diff))
			_, diags := r.Apply(context.Background(), nil, diff, cli)
			assert.False(t, diags.HasError(), "%v", diags)
			assert.Equal(t, int32(3), atomic.LoadInt32(&getCalls))
		})
	}
}

func TestUnitAlicloudROSChangeSetCreateRetry(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attrs := map[string]interface{}{
		"change_set_name": "cs-retry",
		"stack_name":      "stack-retry",
		"change_set_type": "CREATE",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
	}
	stateConfPatch := gomonkey.ApplyFunc(helper.BuildStateConf, func(pending, target []string, timeout, delay time.Duration, f retry.StateRefreshFunc) *retry.StateChangeConf {
		return &retry.StateChangeConf{
			Pending:    pending,
			Target:     target,
			Refresh:    f,
			Timeout:    timeout,
			Delay:      0,
			MinTimeout: 0,
		}
	})
	defer stateConfPatch.Reset()
	readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSetWithContext", func(_ *RosService, _ context.Context, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetName":    "cs-retry",
			"ChangeSetType":    "CREATE",
			"Status":           "CREATE_COMPLETE",
			"TimeoutInMinutes": 60,
		}, nil
	})
	defer readPatch.Reset()

	t.Run("action_in_progress_retries_within_operation_budget", func(t *testing.T) {
		var calls int
		reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			if calls == 1 {
				return nil, &tea.SDKError{
					Code:       helper.String("ActionInProgress"),
					Message:    helper.String("Stack stack-retry already has an action in progress."),
					StatusCode: tea.Int(409),
				}
			}
			return map[string]interface{}{"ChangeSetId": "cs-retry-success"}, nil
		})
		defer reqPatch.Reset()
		config := sdkterraform.NewResourceConfigRaw(attrs)
		diff, err := r.Diff(context.Background(), nil, config, cli)
		assert.NoError(t, err)
		if !assert.NotNil(t, diff) {
			return
		}
		diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
		rosChangeSetUnitSetCreateTimeout(t, diff)
		_, diags := r.Apply(context.Background(), nil, diff, cli)
		assert.False(t, diags.HasError(), "%v", diags)
		assert.Equal(t, 2, calls)
	})

	t.Run("missing_change_set_id_reconciles_with_same_token", func(t *testing.T) {
		var bodies []map[string]interface{}
		reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			bodies = append(bodies, body)
			if len(bodies) == 1 {
				// 200 response without a usable ChangeSetId: the service may
				// already have created the change set.
				return map[string]interface{}{"RequestId": "req-missing-id"}, nil
			}
			return map[string]interface{}{"ChangeSetId": "cs-reconciled-id"}, nil
		})
		defer reqPatch.Reset()
		config := sdkterraform.NewResourceConfigRaw(attrs)
		diff, err := r.Diff(context.Background(), nil, config, cli)
		assert.NoError(t, err)
		if !assert.NotNil(t, diff) {
			return
		}
		diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
		rosChangeSetUnitSetCreateTimeout(t, diff)
		st, diags := r.Apply(context.Background(), nil, diff, cli)
		assert.False(t, diags.HasError(), "%v", diags)
		assert.Len(t, bodies, 2)
		if len(bodies) == 2 {
			assert.Equal(t, bodies[0]["ClientToken"], bodies[1]["ClientToken"])
			assert.NotEmpty(t, bodies[0]["ClientToken"])
		}
		if assert.NotNil(t, st) {
			assert.Equal(t, "cs-reconciled-id", st.ID)
		}
	})

	t.Run("terminal_error_fails_fast", func(t *testing.T) {
		var calls int
		reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{
				Code:       helper.String("InvalidTemplateSection"),
				Message:    helper.String("template section is invalid"),
				StatusCode: tea.Int(400),
			}
		})
		defer reqPatch.Reset()
		config := sdkterraform.NewResourceConfigRaw(attrs)
		diff, err := r.Diff(context.Background(), nil, config, cli)
		assert.NoError(t, err)
		if !assert.NotNil(t, diff) {
			return
		}
		diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
		rosChangeSetUnitSetCreateTimeout(t, diff)
		_, diags := r.Apply(context.Background(), nil, diff, cli)
		assert.True(t, diags.HasError())
		assert.Equal(t, 1, calls)
	})
}

func TestUnitAlicloudROSChangeSetCreateDeadlineReconcilesWithSameToken(t *testing.T) {
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	request := map[string]interface{}{
		"ChangeSetName": "cs-recover",
		"ClientToken":   "stable-token",
	}
	parentCtx, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()
	opCtx, cancelOp := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancelOp()
	started := make(chan struct{})
	var mu sync.Mutex
	var tokens []interface{}
	calls := 0
	reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, ctx context.Context, _ string, _ string, _ string, _ map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		calls++
		callIndex := calls
		tokens = append(tokens, body["ClientToken"])
		mu.Unlock()
		if callIndex == 1 {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return map[string]interface{}{"ChangeSetId": "cs-recovered"}, nil
	})
	defer reqPatch.Reset()
	type createResult struct {
		response map[string]interface{}
		err      error
	}
	done := make(chan createResult, 1)
	go func() {
		response, err := rosChangeSetCreateChangeSet(opCtx, cli, "CreateChangeSet", request)
		done <- createResult{response: response, err: err}
	}()
	<-started
	cancelParent()
	result := <-done
	assert.NoError(t, result.err)
	assert.Equal(t, "cs-recovered", result.response["ChangeSetId"])
	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, 2, calls)
	if assert.Len(t, tokens, 2) {
		assert.Equal(t, "stable-token", tokens[0])
		assert.Equal(t, tokens[0], tokens[1])
	}
}

func TestUnitAlicloudROSChangeSetCreateOutcomeUnknown(t *testing.T) {
	policy := helper.DefaultWritePolicy().WithExtraCodes("ActionInProgress")
	liveCtx, liveCancel := context.WithCancel(context.Background())
	defer liveCancel()
	doneCtx, doneCancel := context.WithCancel(context.Background())
	doneCancel()
	assert.False(t, rosChangeSetCreateOutcomeUnknown(liveCtx, nil, policy, 1))
	assert.False(t, rosChangeSetCreateOutcomeUnknown(liveCtx, context.DeadlineExceeded, policy, 0))
	// A decodable 2xx response without ChangeSetId leaves the outcome unknown.
	assert.False(t, rosChangeSetCreateOutcomeUnknown(liveCtx, errRosChangeSetMissingChangeSetID, policy, 0))
	assert.True(t, rosChangeSetCreateOutcomeUnknown(liveCtx, errRosChangeSetMissingChangeSetID, policy, 1))
	// Exhausted ActionInProgress retries leave the server-side outcome unknown.
	assert.True(t, rosChangeSetCreateOutcomeUnknown(liveCtx, &tea.SDKError{
		Code:       helper.String("ActionInProgress"),
		Message:    helper.String("Stack stack-retry already has an action in progress."),
		StatusCode: tea.Int(409),
	}, policy, 1))
	// Inner retry-timeout expiry after an attempt was dispatched (e.g. when
	// max_retry_timeout is configured below the create budget).
	assert.True(t, rosChangeSetCreateOutcomeUnknown(liveCtx, context.DeadlineExceeded, policy, 1))
	assert.True(t, rosChangeSetCreateOutcomeUnknown(doneCtx, errors.New("abandoned"), policy, 1))
	assert.False(t, rosChangeSetCreateOutcomeUnknown(doneCtx, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled), policy, 1))
	assert.True(t, rosChangeSetCreateOutcomeUnknown(doneCtx, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled), policy, 2))
	assert.True(t, rosChangeSetCreateOutcomeUnknown(liveCtx, &tfclient.UnreadableResponseError{
		StatusCode: 200,
		Cause:      fmt.Errorf("%w: status 200", tfclient.ErrUnreadableResponse),
	}, policy, 1))
	assert.False(t, rosChangeSetCreateOutcomeUnknown(liveCtx, &tea.SDKError{
		Code:       helper.String("InvalidTemplateSection"),
		Message:    helper.String("template section is invalid"),
		StatusCode: tea.Int(400),
	}, policy, 1))
	assert.True(t, rosChangeSetCreateOutcomeUnknown(liveCtx, &tea.SDKError{
		Code:       helper.String("InternalError"),
		Message:    helper.String("internal error"),
		StatusCode: tea.Int(500),
	}, policy, 1))
}

func TestUnitAlicloudROSChangeSetCreateSingleBudgetAndCancellation(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	if assert.NotNil(t, r.Timeouts) && assert.NotNil(t, r.Timeouts.Create) {
		assert.Equal(t, 11*time.Minute, *r.Timeouts.Create)
	}
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attrs := map[string]interface{}{
		"change_set_name": "cs-single-budget",
		"stack_name":      "stack-single-budget",
		"change_set_type": "CREATE",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
	}
	createTimeout := 800 * time.Millisecond
	const apiDelay = 250 * time.Millisecond
	var createDeadline, getDeadline time.Time
	getStarted := make(chan struct{})
	reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, ctx context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "CreateChangeSet":
			createDeadline, _ = ctx.Deadline()
			time.Sleep(apiDelay)
			return map[string]interface{}{"ChangeSetId": "cs-single-budget-id"}, nil
		case "GetChangeSet":
			getDeadline, _ = ctx.Deadline()
			close(getStarted)
			<-ctx.Done()
			return nil, ctx.Err()
		default:
			return nil, fmt.Errorf("unexpected action %s", action)
		}
	})
	defer reqPatch.Reset()
	config := sdkterraform.NewResourceConfigRaw(attrs)
	diff, err := r.Diff(context.Background(), nil, config, cli)
	assert.NoError(t, err)
	if !assert.NotNil(t, diff) {
		return
	}
	diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
	timeouts := &schema.ResourceTimeout{Create: &createTimeout}
	assert.NoError(t, timeouts.DiffEncode(diff))
	started := time.Now()
	_, diags := r.Apply(context.Background(), nil, diff, cli)
	elapsed := time.Since(started)
	assert.True(t, diags.HasError())
	select {
	case <-getStarted:
	default:
		t.Fatal("GetChangeSet was not called")
	}
	assert.False(t, createDeadline.IsZero())
	assert.Equal(t, createDeadline, getDeadline)
	assert.Less(t, elapsed, 1200*time.Millisecond)
}

func TestUnitAlicloudROSChangeSetCreateWaitPropagatesParentCancellation(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attrs := map[string]interface{}{
		"change_set_name": "cs-cancel-wait",
		"stack_name":      "stack-cancel-wait",
		"change_set_type": "CREATE",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
	}
	getStarted := make(chan struct{})
	reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, ctx context.Context, _ string, _ string, action string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
		switch action {
		case "CreateChangeSet":
			return map[string]interface{}{"ChangeSetId": "cs-cancel-wait-id"}, nil
		case "GetChangeSet":
			close(getStarted)
			<-ctx.Done()
			return nil, ctx.Err()
		default:
			return nil, fmt.Errorf("unexpected action %s", action)
		}
	})
	defer reqPatch.Reset()
	config := sdkterraform.NewResourceConfigRaw(attrs)
	diff, err := r.Diff(context.Background(), nil, config, cli)
	assert.NoError(t, err)
	if !assert.NotNil(t, diff) {
		return
	}
	diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
	rosChangeSetUnitSetCreateTimeout(t, diff)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-getStarted:
			cancel()
		case <-ctx.Done():
		}
	}()
	started := time.Now()
	_, diags := r.Apply(ctx, nil, diff, cli)
	assert.True(t, diags.HasError())
	assert.Less(t, time.Since(started), 4*time.Second)
}

func TestUnitAlicloudROSChangeSetWaitDelayBudget(t *testing.T) {
	for _, tc := range []struct {
		remaining time.Duration
		want      time.Duration
	}{
		{remaining: 120 * time.Second, want: 60 * time.Second},
		{remaining: 60 * time.Second, want: 30 * time.Second},
		{remaining: 20 * time.Second, want: 10 * time.Second},
		{remaining: time.Second, want: 500 * time.Millisecond},
		{remaining: 0, want: 0},
		{remaining: -time.Second, want: 0},
	} {
		assert.Equal(t, tc.want, rosChangeSetWaitDelay(tc.remaining, 60*time.Second), "remaining=%s", tc.remaining)
	}

	// A remaining budget below the default 60s delay still executes at least
	// one status poll instead of timing out with zero polls.
	remaining := 600 * time.Millisecond
	var polls int32
	refresh := func() (interface{}, string, error) {
		atomic.AddInt32(&polls, 1)
		return "cs", "CREATE_COMPLETE", nil
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"CREATE_COMPLETE"}, remaining, rosChangeSetWaitDelay(remaining, 60*time.Second), refresh)
	ctx, cancel := context.WithTimeout(context.Background(), remaining)
	defer cancel()
	_, err := stateConf.WaitForStateContext(ctx)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, atomic.LoadInt32(&polls), int32(1))
}

func TestUnitAlicloudROSChangeSetTagsRoundTrip(t *testing.T) {
	responseTags := []interface{}{
		map[string]interface{}{"Key": "Created", "Value": "TF"},
		map[string]interface{}{"Key": "sae.do.not.delete.keep", "Value": "1"},
		map[string]interface{}{"Key": "Count", "Value": float64(2)},
		map[string]interface{}{"Key": "aliyun:reserved", "Value": "x"},
		map[string]interface{}{"Key": "acs:reserved", "Value": "y"},
		map[string]interface{}{"Key": "http://reserved", "Value": "z"},
		map[string]interface{}{"Key": "https://reserved", "Value": "w"},
	}
	got := rosChangeSetTagsToMap(responseTags)
	assert.Equal(t, map[string]interface{}{
		"Created":                "TF",
		"sae.do.not.delete.keep": "1",
		"Count":                  "2",
		"aliyun:reserved":        "x",
		"acs:reserved":           "y",
		"http://reserved":        "z",
		"https://reserved":       "w",
	}, got)

	tagsValue := func(entries map[string]string) cty.Value {
		values := make(map[string]cty.Value, len(entries))
		for key, value := range entries {
			values[key] = cty.StringVal(value)
		}
		return cty.ObjectVal(map[string]cty.Value{"tags": cty.MapVal(values)})
	}
	assert.NoError(t, rosChangeSetValidateTags(cty.ObjectVal(map[string]cty.Value{
		"tags": cty.NullVal(cty.Map(cty.String)),
	})))
	assert.NoError(t, rosChangeSetValidateTags(tagsValue(map[string]string{
		"Created":                "TF",
		"sae.do.not.delete.keep": "1",
	})))
	for _, key := range []string{"aliyun:tag", "aliyuncs-custom", "acs:tag", "http://example.com/key", "https://example.com/key"} {
		assert.NoError(t, rosChangeSetValidateTags(tagsValue(map[string]string{key: "value"})), key)
	}
	tooMany := make(map[string]string, 21)
	for i := 0; i < 21; i++ {
		tooMany[fmt.Sprintf("Key%02d", i)] = "value"
	}
	err := rosChangeSetValidateTags(tagsValue(tooMany))
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "tags supports at most 20 entries")
	}
}

func TestUnitAlicloudROSChangeSetUnknownTagsReplacement(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attrs := map[string]interface{}{
		"change_set_name": "cs-tags-unknown",
		"stack_name":      "stack-tags-unknown",
		"change_set_type": "CREATE",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"tags":            map[string]interface{}{"Created": "TF"},
	}
	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.NoError(t, err)
	d.SetId("cs-tags-unknown")
	assert.NoError(t, d.Set("change_set_name", "cs-tags-unknown"))
	assert.NoError(t, d.Set("stack_name", "stack-tags-unknown"))
	assert.NoError(t, d.Set("change_set_type", "CREATE"))
	assert.NoError(t, d.Set("template_body", `{"ROSTemplateFormatVersion":"2015-09-01"}`))
	assert.NoError(t, d.Set("parameters", []interface{}{}))
	assert.NoError(t, d.Set("tags", map[string]interface{}{}))
	assert.NoError(t, d.Set("resource_group_id", ""))
	assert.NoError(t, d.Set("stack_id", "stack-1"))
	assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
	assert.NoError(t, d.Set("timeout_in_minutes", 60))
	state := d.State()
	rawValues := rosChangeSetUnitRawConfig(r, attrs).AsValueMap()
	rawValues["tags"] = cty.UnknownVal(cty.Map(cty.String))
	state.RawConfig = cty.ObjectVal(rawValues)
	diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(attrs), cli)
	if assert.Error(t, err, "unknown replacement tags must fail before apply deletes the old object") {
		assert.Contains(t, err.Error(), "tags must be known at plan time")
	}
	assert.Nil(t, diff)

	initialState := &sdkterraform.InstanceState{RawConfig: cty.ObjectVal(rawValues)}
	diff, err = r.Diff(context.Background(), initialState, sdkterraform.NewResourceConfigRaw(attrs), cli)
	assert.NoError(t, err)
	assert.NotNil(t, diff)
}

func TestUnitAlicloudROSChangeSetImportConfigOnlyAttributesLifecycle(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	original := map[string]interface{}{
		"change_set_name":   "cs-import-lifecycle",
		"stack_name":        "stack-import-lifecycle",
		"change_set_type":   "UPDATE",
		"stack_id":          "stack-1",
		"template_body":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"parallelism":       10,
		"notification_urls": []interface{}{"http://example.com/hook"},
	}
	buildState := func() *sdkterraform.InstanceState {
		d, err := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, err)
		d.SetId("cs-import-lifecycle")
		assert.NoError(t, d.Set("change_set_name", "cs-import-lifecycle"))
		assert.NoError(t, d.Set("stack_name", "stack-import-lifecycle"))
		assert.NoError(t, d.Set("change_set_type", "UPDATE"))
		assert.NoError(t, d.Set("stack_id", "stack-1"))
		assert.NoError(t, d.Set("template_body", `{"ROSTemplateFormatVersion":"2015-09-01"}`))
		assert.NoError(t, d.Set("parameters", []interface{}{}))
		assert.NoError(t, d.Set("tags", map[string]interface{}{}))
		assert.NoError(t, d.Set("resource_group_id", ""))
		assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
		assert.NoError(t, d.Set("timeout_in_minutes", 60))
		return d.State()
	}

	state := buildState()
	state.RawConfig = rosChangeSetUnitRawConfig(r, original)
	diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(original), cli)
	assert.NoError(t, err)
	if !assert.NotNil(t, diff, "configuration-only values after import must plan a replacement") {
		return
	}
	assert.True(t, diff.RequiresNew())
	diff.RawConfig = rosChangeSetUnitRawConfig(r, original)
	createCalls := 0
	createPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
		createCalls++
		return map[string]interface{}{"ChangeSetId": "cs-import-recreated"}, nil
	})
	defer createPatch.Reset()
	deletePatch := rosChangeSetPatchRpcPostLegacy(func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		return map[string]interface{}{}, nil
	})
	defer deletePatch.Reset()
	readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSetWithContext", func(_ *RosService, _ context.Context, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetName":    "cs-import-lifecycle",
			"ChangeSetType":    "UPDATE",
			"StackId":          "stack-1",
			"Status":           "CREATE_COMPLETE",
			"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			"TimeoutInMinutes": 60,
		}, nil
	})
	defer readPatch.Reset()
	rosChangeSetUnitSetCreateTimeout(t, diff)
	newState, diags := r.Apply(context.Background(), state, diff, cli)
	assert.False(t, diags.HasError(), "%v", diags)
	assert.Equal(t, 1, createCalls)
	if assert.NotNil(t, newState) {
		assert.Equal(t, "cs-import-recreated", newState.ID)
	}

	zeroConfig := make(map[string]interface{}, len(original)+1)
	for key, value := range original {
		zeroConfig[key] = value
	}
	zeroConfig["parallelism"] = 0
	zeroConfig["use_previous_parameters"] = false
	zeroState := buildState()
	zeroState.RawConfig = rosChangeSetUnitRawConfig(r, zeroConfig)
	diff, err = r.Diff(context.Background(), zeroState, sdkterraform.NewResourceConfigRaw(zeroConfig), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, diff.RequiresNew(), "explicit zero/false after import must not be swallowed")
		assert.Equal(t, "false", diff.Attributes["recreate_config_only_state"].New)
	}

	appliedState := buildState()
	appliedData, err := schema.InternalMap(r.Schema).Data(appliedState, nil)
	assert.NoError(t, err)
	assert.NoError(t, appliedData.Set("parallelism", 10))
	assert.NoError(t, appliedData.Set("notification_urls", []interface{}{"http://example.com/hook"}))
	appliedState = appliedData.State()
	appliedState.RawConfig = rosChangeSetUnitRawConfig(r, original)
	diff, err = r.Diff(context.Background(), appliedState, sdkterraform.NewResourceConfigRaw(original), cli)
	assert.NoError(t, err)
	if diff != nil {
		assert.False(t, diff.RequiresNew(), "created values must remain stable")
	}

	changed := make(map[string]interface{}, len(original))
	for key, value := range original {
		changed[key] = value
	}
	changed["parallelism"] = 20
	appliedState.RawConfig = rosChangeSetUnitRawConfig(r, changed)
	diff, err = r.Diff(context.Background(), appliedState, sdkterraform.NewResourceConfigRaw(changed), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, diff.RequiresNew(), "changing a scalar after create must replace")
	}

	addedSet := make(map[string]interface{}, len(original)+1)
	for key, value := range original {
		addedSet[key] = value
	}
	addedSet["taint_resources"] = []interface{}{"Vpc"}
	appliedState.RawConfig = rosChangeSetUnitRawConfig(r, addedSet)
	diff, err = r.Diff(context.Background(), appliedState, sdkterraform.NewResourceConfigRaw(addedSet), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, diff.RequiresNew(), "adding a set after create must replace")
	}
}

func TestUnitAlicloudROSChangeSetJsonTemplateEquivalenceDomain(t *testing.T) {
	for _, tc := range []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{name: "json_whitespace", old: `{"A":1,"B":true}`, new: `{ "B" : true, "A" : 1 }`, want: true},
		{name: "changed_value", old: `{"A":1}`, new: `{"A":2}`, want: false},
		{name: "numeric_equivalence", old: `{"A":1}`, new: `{"A":1.0}`, want: true},
		{name: "string_and_bool_differ", old: `{"A":"true"}`, new: `{"A":true}`, want: false},
		{name: "nested_array_order_differs", old: `{"A":[1,2]}`, new: `{"A":[2,1]}`, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := helper.CompareJsonTemplateAreEquivalent(tc.old, tc.new)
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}

	var captured bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&captured)
	defer log.SetOutput(previous)
	sentinel := "fake-sensitive-template-sentinel"
	equal, err := helper.CompareJsonTemplateAreEquivalent(`{"Secret":"`+sentinel+`"}`, `{"Secret":"changed"}`)
	assert.NoError(t, err)
	assert.False(t, equal)
	assert.NotContains(t, captured.String(), sentinel)
	assert.NotContains(t, captured.String(), "changed")
	_, err = helper.CompareJsonTemplateAreEquivalent("{", "A: 1\n")
	assert.Error(t, err)

	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.NoError(t, err)
	d.SetId("cs-template-log")
	assert.NoError(t, d.Set("change_set_name", "cs-template-log"))
	assert.NoError(t, d.Set("stack_name", "stack-template-log"))
	assert.NoError(t, d.Set("change_set_type", "CREATE"))
	assert.NoError(t, d.Set("template_body", `{"Secret":"`+sentinel+`"}`))
	assert.NoError(t, d.Set("parameters", []interface{}{}))
	assert.NoError(t, d.Set("tags", map[string]interface{}{}))
	assert.NoError(t, d.Set("resource_group_id", ""))
	assert.NoError(t, d.Set("stack_id", "stack-1"))
	assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
	assert.NoError(t, d.Set("timeout_in_minutes", 60))
	state := d.State()
	config := map[string]interface{}{
		"change_set_name": "cs-template-log",
		"stack_name":      "stack-template-log",
		"change_set_type": "CREATE",
		"template_body":   `{"Secret":"changed"}`,
	}
	state.RawConfig = rosChangeSetUnitRawConfig(r, config)
	captured.Reset()
	_, err = r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(config), cli)
	assert.NoError(t, err)
	assert.NotContains(t, captured.String(), sentinel)
	assert.NotContains(t, captured.String(), "changed")
}

func TestUnitAlicloudROSChangeSetJsonFormatDefaultMerge(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.NoError(t, err)
	d.SetId("cs-cross-format")
	assert.NoError(t, d.Set("change_set_name", "cs-cross-format"))
	assert.NoError(t, d.Set("stack_name", "stack-cross-format"))
	assert.NoError(t, d.Set("change_set_type", "UPDATE"))
	assert.NoError(t, d.Set("stack_id", "stack-1"))
	assert.NoError(t, d.Set("template_body", `{"Parameters":{"P":{"Type":"String","Default":"v"}}}`))
	assert.NoError(t, d.Set("parameters", []interface{}{map[string]interface{}{"parameter_key": "P", "parameter_value": "v"}, map[string]interface{}{"parameter_key": "Q", "parameter_value": "q5"}}))
	assert.NoError(t, d.Set("tags", map[string]interface{}{}))
	assert.NoError(t, d.Set("resource_group_id", ""))
	assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
	assert.NoError(t, d.Set("timeout_in_minutes", 60))
	state := d.State()
	baseConfig := map[string]interface{}{
		"change_set_name": "cs-cross-format",
		"stack_name":      "stack-cross-format",
		"change_set_type": "UPDATE",
		"stack_id":        "stack-1",
		"parameters":      []interface{}{map[string]interface{}{"parameter_key": "Q", "parameter_value": "q5"}},
	}
	equivalent := make(map[string]interface{}, len(baseConfig)+1)
	for key, value := range baseConfig {
		equivalent[key] = value
	}
	equivalent["template_body"] = `{ "Parameters" : { "P" : { "Type" : "String", "Default" : "v" } } }`
	state.RawConfig = rosChangeSetUnitRawConfig(r, equivalent)
	diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(equivalent), cli)
	assert.NoError(t, err)
	if diff != nil {
		assert.False(t, diff.RequiresNew(), "equivalent cross-format defaults must merge without replacement: %+v", diff.Attributes)
	}

	changed := make(map[string]interface{}, len(baseConfig)+1)
	for key, value := range baseConfig {
		changed[key] = value
	}
	changed["template_body"] = `{"Parameters":{"P":{"Type":"String","Default":"changed"}}}`
	state.RawConfig = rosChangeSetUnitRawConfig(r, changed)
	diff, err = r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(changed), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, diff.RequiresNew(), "changed defaults must replace")
	}
}

func TestUnitAlicloudROSChangeSetInternalMarkerValidation(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attrs := map[string]interface{}{
		"change_set_name":            "cs-marker",
		"stack_name":                 "stack-marker",
		"change_set_type":            "CREATE",
		"template_body":              `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"recreate_config_only_state": true,
	}
	initialState := &sdkterraform.InstanceState{RawConfig: rosChangeSetUnitRawConfig(r, attrs)}
	diff, err := r.Diff(context.Background(), initialState, sdkterraform.NewResourceConfigRaw(attrs), cli)
	if assert.Error(t, err, "user-configured internal marker must be rejected before Create") {
		assert.Contains(t, err.Error(), "provider-internal and cannot be configured")
	}
	assert.Nil(t, diff)

	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.NoError(t, err)
	d.SetId("cs-marker")
	assert.NoError(t, d.Set("change_set_name", "cs-marker"))
	assert.NoError(t, d.Set("stack_name", "stack-marker"))
	assert.NoError(t, d.Set("change_set_type", "CREATE"))
	assert.NoError(t, d.Set("template_body", `{"ROSTemplateFormatVersion":"2015-09-01"}`))
	assert.NoError(t, d.Set("recreate_config_only_state", true))
	assert.NoError(t, d.Set("parameters", []interface{}{}))
	assert.NoError(t, d.Set("tags", map[string]interface{}{}))
	assert.NoError(t, d.Set("resource_group_id", ""))
	assert.NoError(t, d.Set("stack_id", "stack-1"))
	assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
	assert.NoError(t, d.Set("timeout_in_minutes", 60))
	state := d.State()
	state.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
	diff, err = r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(attrs), cli)
	if assert.Error(t, err, "user-configured internal marker must be rejected before Delete") {
		assert.Contains(t, err.Error(), "provider-internal and cannot be configured")
	}
	assert.Nil(t, diff)

	delete(attrs, "recreate_config_only_state")
	attrs["parallelism"] = 0
	state.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
	diff, err = r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(attrs), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, diff.RequiresNew())
		assert.Equal(t, "false", diff.Attributes["recreate_config_only_state"].New)
	}
}

func TestUnitAlicloudROSChangeSetParameterEffectiveMerge(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	templateBody := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"P":{"Type":"String","Default":"v"},"Q":{"Type":"String"}}}`
	buildState := func(usePrevious bool, changeSetType string, params []interface{}) *sdkterraform.InstanceState {
		d, err := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, err)
		d.SetId("cs-params")
		assert.NoError(t, d.Set("change_set_name", "cs-params"))
		assert.NoError(t, d.Set("change_set_type", changeSetType))
		assert.NoError(t, d.Set("stack_id", "stack-1"))
		assert.NoError(t, d.Set("stack_name", ""))
		assert.NoError(t, d.Set("resource_group_id", ""))
		assert.NoError(t, d.Set("disable_rollback", false))
		assert.NoError(t, d.Set("template_body", templateBody))
		assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
		assert.NoError(t, d.Set("tags", map[string]interface{}{}))
		assert.NoError(t, d.Set("timeout_in_minutes", 60))
		if usePrevious {
			assert.NoError(t, d.Set("use_previous_parameters", true))
		}
		assert.NoError(t, d.Set("parameters", params))
		return d.State()
	}
	configWith := func(usePrevious bool, changeSetType string, params []interface{}) *sdkterraform.ResourceConfig {
		attrs := map[string]interface{}{
			"change_set_name": "cs-params",
			"change_set_type": changeSetType,
			"stack_id":        "stack-1",
			"template_body":   templateBody,
			"parameters":      params,
		}
		if usePrevious {
			attrs["use_previous_parameters"] = true
		}
		return sdkterraform.NewResourceConfigRaw(attrs)
	}
	p := func(key, value string) map[string]interface{} {
		return map[string]interface{}{"parameter_key": key, "parameter_value": value}
	}
	oldInherited := []interface{}{p("P", "x"), p("Q", "q5")}
	configuredQ := []interface{}{p("Q", "q5")}
	rawConfigFor := func(usePrevious bool, changeSetType string, params []interface{}) cty.Value {
		elements := make([]cty.Value, 0, len(params))
		for _, item := range params {
			pm := item.(map[string]interface{})
			elements = append(elements, cty.ObjectVal(map[string]cty.Value{
				"parameter_key":   cty.StringVal(fmt.Sprint(pm["parameter_key"])),
				"parameter_value": cty.StringVal(fmt.Sprint(pm["parameter_value"])),
			}))
		}
		values := map[string]cty.Value{
			"change_set_type": cty.StringVal(changeSetType),
			"template_body":   cty.StringVal(templateBody),
			"parameters":      cty.SetVal(elements),
		}
		if usePrevious {
			values["use_previous_parameters"] = cty.BoolVal(true)
		} else {
			values["use_previous_parameters"] = cty.NullVal(cty.Bool)
		}
		return cty.ObjectVal(values)
	}
	hasParametersDiff := func(diff *sdkterraform.InstanceDiff) bool {
		if diff == nil {
			return false
		}
		for k := range diff.Attributes {
			if k == "parameters" || strings.HasPrefix(k, "parameters.") {
				return true
			}
		}
		return false
	}

	// use_previous_parameters=true: the service inherits P=x from the previous
	// stack even though the template default is v. The unconfigured effective
	// entry must stay in the planned set instead of planning a replacement.
	stateTrue := buildState(true, "UPDATE", oldInherited)
	stateTrue.RawConfig = rawConfigFor(true, "UPDATE", configuredQ)
	diff, err := r.Diff(context.Background(), stateTrue, configWith(true, "UPDATE", configuredQ), cli)
	assert.NoError(t, err)
	if diff != nil {
		assert.False(t, hasParametersDiff(diff), "unconfigured inherited effective parameter must not produce a diff: %+v", diff.Attributes)
		assert.False(t, diff.RequiresNew(), "inherited effective parameter must not force replacement: %+v", diff.Attributes)
	}

	// use_previous_parameters=false: an unconfigured non-default parameter was
	// previously configured; removing it must still plan a replacement.
	stateFalse := buildState(false, "UPDATE", oldInherited)
	stateFalse.RawConfig = rawConfigFor(false, "UPDATE", configuredQ)
	diff, err = r.Diff(context.Background(), stateFalse, configWith(false, "UPDATE", configuredQ), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, hasParametersDiff(diff), "removing an explicitly configured non-default parameter must stay in the diff: %+v", diff.Attributes)
		assert.True(t, diff.RequiresNew(), "removing an explicitly configured parameter must force replacement")
	}

	// Configured values always win: changing P=x to P=y in configuration must
	// still plan a replacement even with use_previous_parameters=true.
	changedP := []interface{}{p("P", "y"), p("Q", "q5")}
	stateChanged := buildState(true, "UPDATE", oldInherited)
	stateChanged.RawConfig = rawConfigFor(true, "UPDATE", changedP)
	diff, err = r.Diff(context.Background(), stateChanged, configWith(true, "UPDATE", changedP), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, hasParametersDiff(diff), "changing a configured parameter must stay in the diff: %+v", diff.Attributes)
		assert.True(t, diff.RequiresNew(), "changing a configured parameter must force replacement")
	}

	// use_previous_parameters only applies to UPDATE/IMPORT: for a CREATE
	// change set the flag is ignored, so removing an unconfigured non-default
	// effective parameter must still plan a replacement.
	stateCreate := buildState(true, "CREATE", oldInherited)
	stateCreate.RawConfig = rawConfigFor(true, "CREATE", configuredQ)
	diff, err = r.Diff(context.Background(), stateCreate, configWith(true, "CREATE", configuredQ), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, hasParametersDiff(diff), "CREATE change set must not inherit previous parameters: %+v", diff.Attributes)
		assert.True(t, diff.RequiresNew(), "removing a non-default parameter on a CREATE change set must force replacement")
	}
}

func TestUnitAlicloudROSChangeSetParameterMergeWithoutLocalDefaults(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	p := func(key, value string) map[string]interface{} {
		return map[string]interface{}{"parameter_key": key, "parameter_value": value}
	}
	templateUrl := "oss://ros/template/demo"
	defaultTemplate := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"P":{"Type":"String","Default":"v"},"Q":{"Type":"String"}}}`
	yamlTemplate := "ROSTemplateFormatVersion: '2015-09-01'\nParameters:\n  P:\n    Type: String\n    Default: v\n"
	normalizedTemplate := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"N":{"Type":"Number","Default":10},"B":{"Type":"Boolean","Default":true},"O":{"Type":"Json","Default":{"a":1}},"Q":{"Type":"String"}}}`
	stringDefaultTemplate := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"P":{"Type":"String","Default":"true"},"Q":{"Type":"String"}}}`
	buildState := func(changeSetType, templateBody, templateUrlValue string, params []interface{}) *sdkterraform.InstanceState {
		d, err := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, err)
		d.SetId("cs-params")
		assert.NoError(t, d.Set("change_set_name", "cs-params"))
		assert.NoError(t, d.Set("change_set_type", changeSetType))
		assert.NoError(t, d.Set("stack_id", "stack-1"))
		assert.NoError(t, d.Set("stack_name", ""))
		assert.NoError(t, d.Set("resource_group_id", ""))
		assert.NoError(t, d.Set("disable_rollback", false))
		assert.NoError(t, d.Set("template_body", templateBody))
		if templateUrlValue != "" {
			assert.NoError(t, d.Set("template_url", templateUrlValue))
		}
		assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
		assert.NoError(t, d.Set("tags", map[string]interface{}{}))
		assert.NoError(t, d.Set("timeout_in_minutes", 60))
		assert.NoError(t, d.Set("parameters", params))
		return d.State()
	}
	configWith := func(changeSetType, templateBody, templateUrlValue string, params []interface{}) *sdkterraform.ResourceConfig {
		attrs := map[string]interface{}{
			"change_set_name": "cs-params",
			"change_set_type": changeSetType,
			"stack_id":        "stack-1",
		}
		if params != nil {
			attrs["parameters"] = params
		}
		if templateBody != "" {
			attrs["template_body"] = templateBody
		}
		if templateUrlValue != "" {
			attrs["template_url"] = templateUrlValue
		}
		return sdkterraform.NewResourceConfigRaw(attrs)
	}
	rawConfigWith := func(changeSetType, templateBody, templateUrlValue string, params []interface{}, usePrevious cty.Value) cty.Value {
		elements := make([]cty.Value, 0, len(params))
		for _, item := range params {
			pm := item.(map[string]interface{})
			elements = append(elements, cty.ObjectVal(map[string]cty.Value{
				"parameter_key":   cty.StringVal(fmt.Sprint(pm["parameter_key"])),
				"parameter_value": cty.StringVal(fmt.Sprint(pm["parameter_value"])),
			}))
		}
		parameterType := cty.Object(map[string]cty.Type{
			"parameter_key":   cty.String,
			"parameter_value": cty.String,
		})
		parametersValue := cty.SetValEmpty(parameterType)
		if params == nil {
			parametersValue = cty.NullVal(cty.Set(parameterType))
		} else if len(elements) > 0 {
			parametersValue = cty.SetVal(elements)
		}
		values := map[string]cty.Value{
			"change_set_type":         cty.StringVal(changeSetType),
			"parameters":              parametersValue,
			"use_previous_parameters": usePrevious,
			"template_body":           cty.NullVal(cty.String),
			"template_url":            cty.NullVal(cty.String),
		}
		if templateBody != "" {
			values["template_body"] = cty.StringVal(templateBody)
		}
		if templateUrlValue != "" {
			values["template_url"] = cty.StringVal(templateUrlValue)
		}
		return cty.ObjectVal(values)
	}
	hasParametersDiff := func(diff *sdkterraform.InstanceDiff) bool {
		if diff == nil {
			return false
		}
		for k := range diff.Attributes {
			if k == "parameters" || strings.HasPrefix(k, "parameters.") {
				return true
			}
		}
		return false
	}
	configuredQ := []interface{}{p("Q", "q5")}
	effectiveDefault := []interface{}{p("P", "v"), p("Q", "q5")}
	effectiveNonDefault := []interface{}{p("P", "x"), p("Q", "q5")}
	noDiff := func(t *testing.T, state *sdkterraform.InstanceState, rawConfig cty.Value, config *sdkterraform.ResourceConfig) {
		t.Helper()
		state.RawConfig = rawConfig
		diff, err := r.Diff(context.Background(), state, config, cli)
		assert.NoError(t, err)
		if diff != nil {
			assert.False(t, hasParametersDiff(diff), "unconfigured effective parameters must not produce a diff: %+v", diff.Attributes)
			assert.False(t, diff.RequiresNew(), "unconfigured effective parameters must not force replacement: %+v", diff.Attributes)
		}
	}
	replacementRequired := func(t *testing.T, state *sdkterraform.InstanceState, rawConfig cty.Value, config *sdkterraform.ResourceConfig) {
		t.Helper()
		state.RawConfig = rawConfig
		diff, err := r.Diff(context.Background(), state, config, cli)
		assert.NoError(t, err)
		if assert.NotNil(t, diff, "removing a non-default or non-inherited parameter must produce a diff") {
			assert.True(t, hasParametersDiff(diff), "%+v", diff.Attributes)
			assert.True(t, diff.RequiresNew())
		}
	}

	// A readable remote template still supplies defaults. A previously explicit
	// non-default entry is not revived when its configuration is removed.
	noDiff(t, buildState("UPDATE", defaultTemplate, templateUrl, effectiveDefault), rawConfigWith("UPDATE", "", templateUrl, configuredQ, cty.NullVal(cty.Bool)), configWith("UPDATE", "", templateUrl, configuredQ))
	replacementRequired(t, buildState("UPDATE", "", templateUrl, effectiveNonDefault), rawConfigWith("UPDATE", "", templateUrl, configuredQ, cty.NullVal(cty.Bool)), configWith("UPDATE", "", templateUrl, configuredQ))

	// YAML defaults are derivable from the actual template body; a non-default
	// removal still replaces instead of being hidden by an unknown-default branch.
	noDiff(t, buildState("UPDATE", yamlTemplate, templateUrl, effectiveDefault), rawConfigWith("UPDATE", "", templateUrl, configuredQ, cty.NullVal(cty.Bool)), configWith("UPDATE", "", templateUrl, configuredQ))
	replacementRequired(t, buildState("UPDATE", yamlTemplate, templateUrl, effectiveNonDefault), rawConfigWith("UPDATE", "", templateUrl, configuredQ, cty.NullVal(cty.Bool)), configWith("UPDATE", "", templateUrl, configuredQ))

	jsonNull := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"P":{"Type":"String","Default":null},"Q":{"Type":"String"}}}`
	yamlNull := "ROSTemplateFormatVersion: '2015-09-01'\nParameters:\n  P:\n    Type: String\n    Default: null\n  Q:\n    Type: String\n"
	jsonNoDefault := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"P":{"Type":"String"},"Q":{"Type":"String"}}}`
	yamlNoDefault := "ROSTemplateFormatVersion: '2015-09-01'\nParameters:\n  P:\n    Type: String\n  Q:\n    Type: String\n"
	for _, tc := range []struct {
		name       string
		template   string
		value      string
		wantNoDiff bool
	}{
		{name: "json_null_absent_value", template: jsonNull, value: "", wantNoDiff: true},
		{name: "yaml_null_absent_value", template: yamlNull, value: "", wantNoDiff: true},
		{name: "json_null_whitespace_value", template: jsonNull, value: " ", wantNoDiff: false},
		{name: "yaml_null_whitespace_value", template: yamlNull, value: " ", wantNoDiff: false},
		{name: "json_no_default_empty_value", template: jsonNoDefault, value: "", wantNoDiff: false},
		{name: "yaml_no_default_empty_value", template: yamlNoDefault, value: "", wantNoDiff: false},
		{name: "json_no_default_whitespace_value", template: jsonNoDefault, value: " ", wantNoDiff: false},
		{name: "yaml_no_default_whitespace_value", template: yamlNoDefault, value: " ", wantNoDiff: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := buildState("UPDATE", tc.template, "", []interface{}{p("P", tc.value), p("Q", "q5")})
			raw := rawConfigWith("UPDATE", tc.template, "", configuredQ, cty.NullVal(cty.Bool))
			config := configWith("UPDATE", tc.template, "", configuredQ)
			if tc.wantNoDiff {
				noDiff(t, state, raw, config)
			} else {
				replacementRequired(t, state, raw, config)
			}
		})
	}

	// Default values compare after normalization: 10 vs 10.0, true vs True and
	// JSON object formatting with different whitespace.
	normalizedEffective := []interface{}{p("N", "10.0"), p("B", "True"), p("O", `{ "a" : 1 }`), p("Q", "q5")}
	noDiff(t, buildState("UPDATE", normalizedTemplate, "", normalizedEffective), rawConfigWith("UPDATE", normalizedTemplate, "", configuredQ, cty.NullVal(cty.Bool)), configWith("UPDATE", normalizedTemplate, "", configuredQ))
	typedMismatch := []interface{}{p("N", "10.0"), p("B", "True"), p("O", `{"a":"1"}`), p("Q", "q5")}
	replacementRequired(t, buildState("UPDATE", normalizedTemplate, "", typedMismatch), rawConfigWith("UPDATE", normalizedTemplate, "", configuredQ, cty.NullVal(cty.Bool)), configWith("UPDATE", normalizedTemplate, "", configuredQ))

	// Only a known true inheritance flag retains old effective entries. Unknown
	// and known false both allow the removal diff to proceed to replacement.
	noDiff(t, buildState("UPDATE", defaultTemplate, "", effectiveNonDefault), rawConfigWith("UPDATE", defaultTemplate, "", configuredQ, cty.BoolVal(true)), configWith("UPDATE", defaultTemplate, "", configuredQ))
	replacementRequired(t, buildState("UPDATE", defaultTemplate, "", effectiveNonDefault), rawConfigWith("UPDATE", defaultTemplate, "", configuredQ, cty.BoolVal(false)), configWith("UPDATE", defaultTemplate, "", configuredQ))
	replacementRequired(t, buildState("UPDATE", defaultTemplate, "", effectiveNonDefault), rawConfigWith("UPDATE", defaultTemplate, "", configuredQ, cty.UnknownVal(cty.Bool)), configWith("UPDATE", defaultTemplate, "", configuredQ))

	// Removing the entire parameters block follows the same rule.
	replacementRequired(t, buildState("UPDATE", defaultTemplate, "", effectiveNonDefault), rawConfigWith("UPDATE", defaultTemplate, "", nil, cty.BoolVal(false)), configWith("UPDATE", defaultTemplate, "", nil))

	// use_previous_parameters unknown must not suppress the removal diff on a
	// CREATE change set, where the flag has no effect.
	stateCreateUnknown := buildState("CREATE", defaultTemplate, "", effectiveNonDefault)
	stateCreateUnknown.RawConfig = rawConfigWith("CREATE", defaultTemplate, "", configuredQ, cty.UnknownVal(cty.Bool))
	diff, err := r.Diff(context.Background(), stateCreateUnknown, configWith("CREATE", defaultTemplate, "", configuredQ), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, hasParametersDiff(diff), "unknown use_previous_parameters must not retain parameters on CREATE: %+v", diff.Attributes)
		assert.True(t, diff.RequiresNew(), "removing a non-default parameter on CREATE must force replacement")
	}

	// String template defaults compare exactly after trimming: a case variant
	// such as "True" must not match the string default "true".
	stateStringDefault := buildState("UPDATE", stringDefaultTemplate, "", []interface{}{p("P", "True"), p("Q", "q5")})
	stateStringDefault.RawConfig = rawConfigWith("UPDATE", stringDefaultTemplate, "", configuredQ, cty.NullVal(cty.Bool))
	diff, err = r.Diff(context.Background(), stateStringDefault, configWith("UPDATE", stringDefaultTemplate, "", configuredQ), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, hasParametersDiff(diff), "string default must compare exactly: %+v", diff.Attributes)
		assert.True(t, diff.RequiresNew(), "removing a parameter differing from the string default must force replacement")
	}

	// Configured values still win: changing a configured parameter must plan a
	// replacement even when the template source has no local defaults.
	changedP := []interface{}{p("P", "y"), p("Q", "q5")}
	stateChanged := buildState("UPDATE", "", templateUrl, effectiveDefault)
	stateChanged.RawConfig = rawConfigWith("UPDATE", "", templateUrl, changedP, cty.NullVal(cty.Bool))
	diff, err = r.Diff(context.Background(), stateChanged, configWith("UPDATE", "", templateUrl, changedP), cli)
	assert.NoError(t, err)
	if assert.NotNil(t, diff) {
		assert.True(t, hasParametersDiff(diff), "changing a configured parameter must stay in the diff: %+v", diff.Attributes)
		assert.True(t, diff.RequiresNew(), "changing a configured parameter must force replacement")
	}

	// Default value normalization used by the merge preserves the JSON type of
	// the template default.
	for _, tc := range []struct {
		value, defaultValue string
		kind                string
		want                bool
	}{
		{"v", "v", "string", true},
		{"10.0", "10", "number", true},
		{" 10 ", "10", "number", true},
		{"True", "true", "boolean", true},
		{`{ "a" : 1 }`, `{"a":1}`, "json", true},
		{`[1, 2]`, `[1,2]`, "json", true},
		{`{"a":"1"}`, `{"a":1}`, "json", false},
		{`{"a":"true"}`, `{"a":true}`, "json", false},
		{`{"a":"null"}`, `{"a":null}`, "json", false},
		{`{"a":["1",true,null]}`, `{"a":[1,"true","null"]}`, "json", false},
		{`"v"`, "v", "string", false},
		{"v", "x", "string", false},
		{" v ", "v", "string", false},
		{"v", " v ", "string", false},
		{"1", "true", "boolean", false},
		{"10", "10.5", "number", false},
		{"True", "true", "string", false},
		{"10.0", "10", "string", false},
	} {
		assert.Equal(t, tc.want, rosChangeSetParameterValueMatchesDefault(tc.value, rosChangeSetTemplateDefault{value: tc.defaultValue, jsonKind: tc.kind}), "value=%q default=%q kind=%s", tc.value, tc.defaultValue, tc.kind)
	}
}

func TestUnitAlicloudROSChangeSetNullTemplateDefault(t *testing.T) {
	for name, body := range map[string]string{
		"json": `{"Parameters":{"Nullable":{"Type":"String","Default":null},"NoDefault":{"Type":"String"}}}`,
		"yaml": "Parameters:\n  Nullable:\n    Type: String\n    Default: null\n  NoDefault:\n    Type: String\n",
	} {
		t.Run(name, func(t *testing.T) {
			defaults, ok := rosChangeSetTemplateDefaultParameters(body)
			assert.True(t, ok)
			defaultValue := defaults["Nullable"]
			assert.Equal(t, rosChangeSetTemplateDefault{jsonKind: "null"}, defaultValue)
			_, noDefaultPresent := defaults["NoDefault"]
			assert.False(t, noDefaultPresent)
			assert.True(t, rosChangeSetParameterValueMatchesDefault("", defaultValue))
			assert.False(t, rosChangeSetParameterValueMatchesDefault(" ", defaultValue))
			assert.False(t, rosChangeSetParameterValueMatchesDefault("\t", defaultValue))
			assert.False(t, rosChangeSetParameterValueMatchesDefault("\n", defaultValue))
			assert.False(t, rosChangeSetParameterValueMatchesDefault("null", defaultValue))
			assert.False(t, rosChangeSetParameterValueMatchesDefault("None", defaultValue))
			assert.False(t, rosChangeSetParameterValueMatchesDefault("0", defaultValue))
		})
	}
}

func TestUnitAlicloudROSChangeSetNullDefaultInitialPlan(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	for name, body := range map[string]string{
		"json": `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"Nullable":{"Type":"String","Default":null},"VpcName":{"Type":"String"}}}`,
		"yaml": "ROSTemplateFormatVersion: 2015-09-01\nParameters:\n  Nullable:\n    Type: String\n    Default: null\n  VpcName:\n    Type: String\n",
	} {
		t.Run(name, func(t *testing.T) {
			attrs := map[string]interface{}{
				"change_set_name": "cs-null-plan",
				"stack_name":      "stack-null-plan",
				"change_set_type": "CREATE",
				"template_body":   body,
				"parameters": []interface{}{
					map[string]interface{}{"parameter_key": "VpcName", "parameter_value": "vpc-name"},
				},
			}
			state := &sdkterraform.InstanceState{RawConfig: rosChangeSetUnitRawConfig(r, attrs)}
			diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(attrs), &tfclient.AliyunClient{})
			assert.NoError(t, err)
			if !assert.NotNil(t, diff) {
				return
			}
			found := false
			for key, attribute := range diff.Attributes {
				if !strings.HasSuffix(key, ".parameter_key") || attribute.New != "Nullable" {
					continue
				}
				found = true
				valueKey := strings.TrimSuffix(key, ".parameter_key") + ".parameter_value"
				if assert.NotNil(t, diff.Attributes[valueKey]) {
					assert.Equal(t, "", diff.Attributes[valueKey].New)
				}
			}
			assert.True(t, found, "null default must be present in the initial planned set: %+v", diff.Attributes)
		})
	}
}

func TestUnitAlicloudROSChangeSetTemplateBodyYAMLValidation(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	jsonBody := `{"ROSTemplateFormatVersion":"2015-09-01","Parameters":{"Nullable":{"Type":"String","Default":null}}}`
	yamlBody := "ROSTemplateFormatVersion: 2015-09-01\nParameters:\n  Nullable:\n    Type: String\n    Default: null\n"
	for name, body := range map[string]string{"json": jsonBody, "yaml": yamlBody} {
		t.Run(name, func(t *testing.T) {
			diags := r.Validate(sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"change_set_name": "cs-yaml",
				"stack_name":      "stack-yaml",
				"change_set_type": "CREATE",
				"template_body":   body,
			}))
			assert.False(t, diags.HasError(), "%v", diags)
		})
	}
	assert.True(t, rosChangeSetTemplateBodiesEquivalent(jsonBody, yamlBody))
	assert.True(t, rosChangeSetTemplateBodiesEquivalent(`{"Value":1}`, "Value: 1.0\n"))
	assert.False(t, rosChangeSetTemplateBodiesEquivalent(`{"Value":1}`, "Value: 2\n"))
	assert.False(t, rosChangeSetTemplateBodiesEquivalent(`{"Value":"null"}`, "Value: null\n"))
	assert.False(t, rosChangeSetTemplateBodiesEquivalent(jsonBody, yamlBody+"Changed: true\n"))
	diags := r.Validate(sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"change_set_name": "cs-yaml",
		"stack_name":      "stack-yaml",
		"change_set_type": "CREATE",
		"template_body":   "Parameters:\n  Nullable:\n    Default: [\n",
	}))
	assert.True(t, diags.HasError())
}

func TestUnitAlicloudROSChangeSetReplacementParametersUseCurrentConfigOnly(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	for _, scenario := range []string{"template_switch", "type_switch", "version_switch", "stack_switch", "scratch_switch", "import_id"} {
		t.Run(scenario, func(t *testing.T) {
			cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
			d, err := schema.InternalMap(r.Schema).Data(nil, nil)
			assert.NoError(t, err)
			d.SetId("cs-replacement-params")
			assert.NoError(t, d.Set("change_set_name", "cs-replacement-params"))
			assert.NoError(t, d.Set("change_set_type", "UPDATE"))
			assert.NoError(t, d.Set("stack_id", "stack-1"))
			assert.NoError(t, d.Set("template_body", `{"Parameters":{"P":{"Type":"String","Default":"old"}}}`))
			assert.NoError(t, d.Set("parameters", []interface{}{map[string]interface{}{"parameter_key": "P", "parameter_value": "old"}, map[string]interface{}{"parameter_key": "Q", "parameter_value": "q5"}}))
			assert.NoError(t, d.Set("tags", map[string]interface{}{}))
			assert.NoError(t, d.Set("resource_group_id", ""))
			assert.NoError(t, d.Set("status", "CREATE_COMPLETE"))
			assert.NoError(t, d.Set("timeout_in_minutes", 60))
			if scenario == "type_switch" || scenario == "stack_switch" {
				assert.NoError(t, d.Set("use_previous_parameters", true))
			}
			if scenario == "version_switch" {
				assert.NoError(t, d.Set("template_id", "tpl-1"))
				assert.NoError(t, d.Set("template_version", "v1"))
			}
			state := d.State()
			newType := "UPDATE"
			if scenario == "type_switch" {
				newType = "CREATE"
			}
			newStackId := "stack-1"
			if scenario == "stack_switch" {
				newStackId = "stack-2"
			}
			configAttrs := map[string]interface{}{
				"change_set_name": "cs-replacement-params",
				"change_set_type": newType,
				"stack_id":        newStackId,
				"parameters":      []interface{}{map[string]interface{}{"parameter_key": "Q", "parameter_value": "q5"}},
			}
			switch scenario {
			case "template_switch":
				configAttrs["template_url"] = "oss://ros/template/new"
			case "version_switch":
				configAttrs["template_id"] = "tpl-1"
				configAttrs["template_version"] = "v2"
			case "scratch_switch":
				configAttrs["template_scratch_id"] = "scratch-2"
			case "import_id":
				configAttrs["template_id"] = "tpl-import"
			default:
				configAttrs["template_body"] = `{"Parameters":{"P":{"Type":"String","Default":"old"}}}`
				configAttrs["use_previous_parameters"] = true
			}
			rawValues := rosChangeSetUnitRawConfig(r, configAttrs).AsValueMap()
			if scenario == "type_switch" {
				rawValues["change_set_type"] = cty.UnknownVal(cty.String)
			}
			state.RawConfig = cty.ObjectVal(rawValues)
			diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(configAttrs), cli)
			assert.NoError(t, err)
			if !assert.NotNil(t, diff) {
				return
			}
			assert.True(t, diff.RequiresNew())
			if scenario == "type_switch" {
				rawValues["change_set_type"] = cty.StringVal("CREATE")
			}
			diff.RawConfig = cty.ObjectVal(rawValues)
			var createRequest map[string]interface{}
			createPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
				createRequest = body
				return map[string]interface{}{"ChangeSetId": "cs-replacement-new"}, nil
			})
			defer createPatch.Reset()
			deletePatch := rosChangeSetPatchRpcPostLegacy(func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				return map[string]interface{}{}, nil
			})
			defer deletePatch.Reset()
			readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSetWithContext", func(_ *RosService, _ context.Context, _ string) (map[string]interface{}, error) {
				return map[string]interface{}{
					"ChangeSetName": "cs-replacement-params",
					"ChangeSetType": newType,
					"StackId":       newStackId,
					"Status":        "CREATE_COMPLETE",
					"Parameters": []interface{}{
						map[string]interface{}{"ParameterKey": "P", "ParameterValue": "new-effective"},
						map[string]interface{}{"ParameterKey": "Q", "ParameterValue": "q5"},
					},
					"TemplateBody":     `{"Parameters":{"P":{"Type":"String","Default":"new-effective"}}}`,
					"TimeoutInMinutes": 60,
				}, nil
			})
			defer readPatch.Reset()
			rosChangeSetUnitSetCreateTimeout(t, diff)
			newState, diags := r.Apply(context.Background(), state, diff, cli)
			assert.False(t, diags.HasError(), "%v", diags)
			if !assert.NotNil(t, createRequest) {
				return
			}
			parameters, ok := createRequest["Parameters"].([]map[string]interface{})
			if assert.True(t, ok) && assert.Len(t, parameters, 1) {
				assert.Equal(t, "Q", parameters[0]["ParameterKey"])
				assert.Equal(t, "q5", parameters[0]["ParameterValue"])
			}
			assert.Equal(t, newType, createRequest["ChangeSetType"])
			expectedSource := "TemplateBody"
			expectedValue := `{"Parameters":{"P":{"Type":"String","Default":"old"}}}`
			switch scenario {
			case "template_switch":
				expectedSource, expectedValue = "TemplateURL", "oss://ros/template/new"
			case "version_switch":
				expectedSource, expectedValue = "TemplateId", "tpl-1"
			case "scratch_switch":
				expectedSource, expectedValue = "TemplateScratchId", "scratch-2"
			case "import_id":
				expectedSource, expectedValue = "TemplateId", "tpl-import"
			}
			actualSources := make([]string, 0, 4)
			for _, source := range []string{"TemplateBody", "TemplateId", "TemplateScratchId", "TemplateURL"} {
				if value, ok := createRequest[source]; ok && fmt.Sprint(value) != "" {
					actualSources = append(actualSources, source)
				}
			}
			assert.Equal(t, []string{expectedSource}, actualSources)
			assert.Equal(t, expectedValue, createRequest[expectedSource])
			finalData, err := schema.InternalMap(r.Schema).Data(newState, nil)
			assert.NoError(t, err)
			finalParameters := finalData.Get("parameters").(*schema.Set).List()
			values := make(map[string]string, len(finalParameters))
			for _, item := range finalParameters {
				parameter := item.(map[string]interface{})
				values[fmt.Sprint(parameter["parameter_key"])] = fmt.Sprint(parameter["parameter_value"])
			}
			assert.Equal(t, "new-effective", values["P"])
			assert.Equal(t, "q5", values["Q"])
		})
	}
}

func TestUnitAlicloudROSChangeSetTagsWriteReadRoundTrip(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	attrs := map[string]interface{}{
		"change_set_name": "cs-tags",
		"stack_name":      "stack-tags",
		"change_set_type": "CREATE",
		"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"tags": map[string]interface{}{
			"Created":                "TF",
			"sae.do.not.delete.keep": "1",
		},
	}
	stateConfPatch := gomonkey.ApplyFunc(helper.BuildStateConf, func(pending, target []string, timeout, delay time.Duration, f retry.StateRefreshFunc) *retry.StateChangeConf {
		return &retry.StateChangeConf{
			Pending:    pending,
			Target:     target,
			Refresh:    f,
			Timeout:    timeout,
			Delay:      0,
			MinTimeout: 0,
		}
	})
	defer stateConfPatch.Reset()
	readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSetWithContext", func(_ *RosService, _ context.Context, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetName":    "cs-tags",
			"ChangeSetType":    "CREATE",
			"Status":           "CREATE_COMPLETE",
			"TimeoutInMinutes": 60,
			"Tags": []interface{}{
				map[string]interface{}{"Key": "Created", "Value": "TF"},
				map[string]interface{}{"Key": "sae.do.not.delete.keep", "Value": "1"},
				map[string]interface{}{"Key": "aliyun:reserved", "Value": "x"},
			},
		}, nil
	})
	defer readPatch.Reset()
	var createRequest map[string]interface{}
	reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
		createRequest = body
		return map[string]interface{}{"ChangeSetId": "cs-tags-id"}, nil
	})
	defer reqPatch.Reset()
	config := sdkterraform.NewResourceConfigRaw(attrs)
	diff, err := r.Diff(context.Background(), nil, config, cli)
	assert.NoError(t, err)
	if !assert.NotNil(t, diff) {
		return
	}
	diff.RawConfig = rosChangeSetUnitRawConfig(r, attrs)
	rosChangeSetUnitSetCreateTimeout(t, diff)
	st, diags := r.Apply(context.Background(), nil, diff, cli)
	assert.False(t, diags.HasError(), "%v", diags)
	if !assert.NotNil(t, createRequest) {
		return
	}
	sentTags, ok := createRequest["Tags"].([]map[string]interface{})
	if assert.True(t, ok, "Tags must be sent as a Key/Value list") {
		sent := make(map[string]string, len(sentTags))
		for _, tag := range sentTags {
			sent[fmt.Sprint(tag["Key"])] = fmt.Sprint(tag["Value"])
		}
		assert.Equal(t, map[string]string{
			"Created":                "TF",
			"sae.do.not.delete.keep": "1",
		}, sent)
	}
	d, err := schema.InternalMap(r.Schema).Data(st, nil)
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{
		"Created":                "TF",
		"sae.do.not.delete.keep": "1",
		"aliyun:reserved":        "x",
	}, d.Get("tags").(map[string]interface{}))
}

func TestUnitAlicloudROSChangeSetRemovedForceNewAttributesPlanReplacement(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	templateBody := `{"ROSTemplateFormatVersion":"2015-09-01"}`
	baseState := map[string]interface{}{
		"change_set_name":            "cs-remove",
		"change_set_type":            "CREATE",
		"stack_name":                 "stack-remove",
		"stack_id":                   "stack-recorded",
		"disable_rollback":           true,
		"template_body":              templateBody,
		"resource_group_id":          "rg-recorded",
		"recreate_config_only_state": false,
		"tags":                       map[string]interface{}{},
		"parameters":                 []interface{}{},
		"status":                     "CREATE_COMPLETE",
		"timeout_in_minutes":         60,
	}
	buildState := func() *sdkterraform.InstanceState {
		d, err := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, err)
		d.SetId("cs-remove")
		for key, value := range baseState {
			err := d.Set(key, value)
			assert.NoError(t, err)
		}
		return d.State()
	}
	configAttrs := func(overrides map[string]interface{}) map[string]interface{} {
		attrs := map[string]interface{}{
			"change_set_name":  "cs-remove",
			"change_set_type":  "CREATE",
			"stack_name":       "stack-remove",
			"disable_rollback": true,
			"template_body":    templateBody,
		}
		for key, value := range overrides {
			if value == nil {
				delete(attrs, key)
				continue
			}
			attrs[key] = value
		}
		return attrs
	}
	diffWith := func(overrides map[string]interface{}) (*sdkterraform.InstanceDiff, error) {
		state := buildState()
		cfg := configAttrs(overrides)
		state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
		state.RawState = rosChangeSetUnitRawConfig(r, baseState)
		return r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
	}
	assertRemoved := func(overrides map[string]interface{}, key, wantOld, wantNew string) {
		t.Helper()
		diff, err := diffWith(overrides)
		assert.NoError(t, err)
		if !assert.NotNil(t, diff, "removing %s must produce a diff", key) {
			return
		}
		assert.True(t, diff.RequiresNew(), "removing %s must plan a replacement: %+v", key, diff.Attributes)
		if attrDiff, ok := diff.Attributes[key]; assert.True(t, ok, "removing %s must stay in the diff: %+v", key, diff.Attributes) {
			assert.Equal(t, wantOld, attrDiff.Old)
			assert.Equal(t, wantNew, attrDiff.New)
		}
	}

	baseline, err := diffWith(nil)
	assert.NoError(t, err)
	if baseline != nil {
		assert.False(t, baseline.RequiresNew(), "unchanged configuration must not plan a replacement: %+v", baseline.Attributes)
		for _, key := range []string{"disable_rollback", "stack_name", "template_body"} {
			_, ok := baseline.Attributes[key]
			assert.False(t, ok, "unchanged %s must not produce a diff: %+v", key, baseline.Attributes)
		}
	}

	assertRemoved(map[string]interface{}{"disable_rollback": nil}, "disable_rollback", "true", "false")

	t.Run("computed_stack_name_removal_keeps_state", func(t *testing.T) {
		diff, err := diffWith(map[string]interface{}{"stack_name": nil})
		assert.NoError(t, err)
		if diff != nil {
			_, ok := diff.Attributes["stack_name"]
			assert.False(t, ok, "removing computed stack_name must not produce a diff: %+v", diff.Attributes)
			assert.False(t, diff.RequiresNew(), "removing computed stack_name must not plan a replacement: %+v", diff.Attributes)
		}
	})

	// Removing template_body with no other template source cannot create a
	// replacement, so plan must fail before Terraform destroys the existing
	// change set.
	for _, tc := range []struct {
		name      string
		overrides map[string]interface{}
	}{
		{name: "template_body_removed", overrides: map[string]interface{}{"template_body": nil}},
		{name: "template_body_empty", overrides: map[string]interface{}{"template_body": ""}},
		{name: "all_removed", overrides: map[string]interface{}{"disable_rollback": nil, "stack_name": nil, "template_body": nil}},
	} {
		t.Run(tc.name+"_requires_template_source", func(t *testing.T) {
			diff, err := diffWith(tc.overrides)
			if assert.Error(t, err, "removing the only template source must fail at plan time") {
				assert.Contains(t, err.Error(), "must be specified to replace an existing change set")
			}
			assert.Nil(t, diff)
		})
	}

	t.Run("legacy_body_only_removal_keeps_state_without_replacement", func(t *testing.T) {
		d, err := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, err)
		d.SetId("cs-legacy-body")
		for key, value := range map[string]interface{}{
			"change_set_name":     "cs-legacy-body",
			"change_set_type":     "CREATE",
			"stack_id":            "stack-legacy-body",
			"stack_name":          "",
			"disable_rollback":    false,
			"template_body":       templateBody,
			"resource_group_id":   "",
			"resources_to_import": []interface{}{},
			"tags":                map[string]interface{}{},
			"parameters":          []interface{}{},
			"status":              "CREATE_COMPLETE",
			"timeout_in_minutes":  60,
		} {
			assert.NoError(t, d.Set(key, value))
		}
		state := d.State()
		cfg := map[string]interface{}{
			"change_set_name": "cs-legacy-body",
			"change_set_type": "CREATE",
			"stack_id":        "stack-legacy-body",
		}
		state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
		state.RawState = rosChangeSetUnitRawConfig(r, map[string]interface{}{
			"template_body":       templateBody,
			"resources_to_import": []interface{}{},
		})
		diff, diffErr := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		assert.NoError(t, diffErr, "legacy state without a recorded configuration-only marker must stay planable without a template source")
		if diff != nil {
			assert.False(t, diff.RequiresNew(), "legacy body-only removal must not plan a replacement: %+v", diff.Attributes)
			_, hasTemplateBody := diff.Attributes["template_body"]
			assert.False(t, hasTemplateBody, "legacy body-only removal must keep the recorded body without a diff: %+v", diff.Attributes)
		}
	})

	t.Run("conflicting_template_sources_rejected", func(t *testing.T) {
		diff, err := diffWith(map[string]interface{}{"template_url": "oss://ros/template/demo"})
		if assert.Error(t, err, "two template sources must fail at plan time") {
			assert.Contains(t, err.Error(), "only one of `template_body,template_id,template_scratch_id,template_url` can be specified")
		}
		assert.Nil(t, diff)
	})

	t.Run("unknown_second_template_source_rejected_before_delete", func(t *testing.T) {
		state := buildState()
		cfg := configAttrs(map[string]interface{}{"template_url": "oss://ros/template/demo"})
		rawValues := rosChangeSetUnitRawConfig(r, cfg).AsValueMap()
		rawValues["template_url"] = cty.UnknownVal(cty.String)
		state.RawConfig = cty.ObjectVal(rawValues)
		diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		if assert.Error(t, err, "ambiguous replacement sources must fail before apply can delete the old object") {
			assert.Contains(t, err.Error(), "template source values must be known at plan time")
		}
		assert.Nil(t, diff)
	})

	t.Run("unknown_template_version_without_id_rejected_before_delete", func(t *testing.T) {
		state := buildState()
		cfg := configAttrs(map[string]interface{}{
			"template_body":    nil,
			"template_url":     "oss://ros/template/demo",
			"template_version": "v2",
		})
		rawValues := rosChangeSetUnitRawConfig(r, cfg).AsValueMap()
		rawValues["template_version"] = cty.UnknownVal(cty.String)
		state.RawConfig = cty.ObjectVal(rawValues)
		diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		if assert.Error(t, err, "unknown template_version without template_id must fail before apply deletes the old object") {
			assert.Contains(t, err.Error(), "template_version requires a known non-empty template_id")
		}
		assert.Nil(t, diff)

		initialState := &sdkterraform.InstanceState{RawConfig: cty.ObjectVal(rawValues)}
		diff, err = r.Diff(context.Background(), initialState, sdkterraform.NewResourceConfigRaw(cfg), cli)
		assert.NoError(t, err)
		assert.NotNil(t, diff)
	})

	t.Run("unknown_template_version_with_known_id_allows_replacement", func(t *testing.T) {
		state := buildState()
		cfg := configAttrs(map[string]interface{}{
			"template_body":    nil,
			"template_id":      "tpl-1",
			"template_version": "v2",
		})
		rawValues := rosChangeSetUnitRawConfig(r, cfg).AsValueMap()
		rawValues["template_version"] = cty.UnknownVal(cty.String)
		state.RawConfig = cty.ObjectVal(rawValues)
		diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		assert.NoError(t, err)
		if assert.NotNil(t, diff) {
			assert.True(t, diff.RequiresNew())
		}
	})

	t.Run("single_resolved_template_source_allows_replacement", func(t *testing.T) {
		diff, err := diffWith(map[string]interface{}{
			"template_body": nil,
			"template_url":  "oss://ros/template/demo",
			"description":   "replacement-with-one-source",
		})
		assert.NoError(t, err)
		if assert.NotNil(t, diff) {
			assert.True(t, diff.RequiresNew())
		}
	})

	t.Run("imported_minimal_config_without_source_stays_planable", func(t *testing.T) {
		d, dataErr := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, dataErr)
		d.SetId("cs-imported-minimal")
		for key, value := range map[string]interface{}{
			"change_set_name":     "cs-imported-minimal",
			"change_set_type":     "UPDATE",
			"stack_id":            "stack-imported-minimal",
			"stack_name":          "",
			"disable_rollback":    false,
			"template_body":       templateBody,
			"resource_group_id":   "",
			"resources_to_import": []interface{}{},
			"tags":                map[string]interface{}{},
			"parameters":          []interface{}{},
			"status":              "CREATE_COMPLETE",
			"timeout_in_minutes":  60,
		} {
			err := d.Set(key, value)
			assert.NoError(t, err)
		}
		state := d.State()
		cfg := map[string]interface{}{
			"change_set_name": "cs-imported-minimal",
			"change_set_type": "UPDATE",
			"stack_id":        "stack-imported-minimal",
		}
		state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
		state.RawState = rosChangeSetUnitRawConfig(r, map[string]interface{}{
			"template_body":       templateBody,
			"resources_to_import": []interface{}{},
		})
		diff, diffErr := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		assert.NoError(t, diffErr, "imported minimal configuration without a template source must stay planable")
		if diff != nil {
			assert.False(t, diff.RequiresNew(), "imported minimal configuration must not plan a replacement: %+v", diff.Attributes)
		}
	})

	importedMinimal := func(t *testing.T, params []interface{}) *sdkterraform.InstanceState {
		t.Helper()
		d, dataErr := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, dataErr)
		d.SetId("cs-imported-param")
		for key, value := range map[string]interface{}{
			"change_set_name":     "cs-imported-param",
			"change_set_type":     "CREATE",
			"stack_id":            "stack-imported-param",
			"stack_name":          "stack-imported-param",
			"disable_rollback":    false,
			"template_body":       templateBody,
			"resource_group_id":   "",
			"resources_to_import": []interface{}{},
			"tags":                map[string]interface{}{},
			"parameters":          params,
			"status":              "CREATE_COMPLETE",
			"timeout_in_minutes":  60,
		} {
			assert.NoError(t, d.Set(key, value))
		}
		state := d.State()
		state.RawState = rosChangeSetUnitRawConfig(r, map[string]interface{}{
			"stack_name":          "stack-imported-param",
			"template_body":       templateBody,
			"resources_to_import": []interface{}{},
			"parameters":          params,
		})
		return state
	}

	t.Run("imported_minimal_config_parameter_change_requires_template_source", func(t *testing.T) {
		state := importedMinimal(t, []interface{}{})
		cfg := map[string]interface{}{
			"change_set_name": "cs-imported-param",
			"change_set_type": "CREATE",
			"stack_name":      "stack-imported-param",
			"parameters": []interface{}{
				map[string]interface{}{"parameter_key": "K", "parameter_value": "V"},
			},
		}
		state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
		diff, diffErr := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		if assert.Error(t, diffErr, "adding a parameter without any template source must fail at plan time before replacement") {
			assert.Contains(t, diffErr.Error(), "must be specified to replace an existing change set")
		}
		assert.Nil(t, diff)
	})

	t.Run("imported_minimal_config_parameters_block_removal_requires_template_source", func(t *testing.T) {
		state := importedMinimal(t, []interface{}{
			map[string]interface{}{"parameter_key": "K", "parameter_value": "V"},
			map[string]interface{}{"parameter_key": "L", "parameter_value": "W"},
		})
		cfg := map[string]interface{}{
			"change_set_name": "cs-imported-param",
			"change_set_type": "CREATE",
			"stack_name":      "stack-imported-param",
		}
		state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
		diff, diffErr := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		if assert.Error(t, diffErr, "removing the whole parameters block without any template source must fail at plan time before replacement") {
			assert.Contains(t, diffErr.Error(), "must be specified to replace an existing change set")
		}
		assert.Nil(t, diff)
	})

	t.Run("imported_minimal_config_parameter_change_with_source_allows_replacement", func(t *testing.T) {
		state := importedMinimal(t, []interface{}{})
		cfg := map[string]interface{}{
			"change_set_name": "cs-imported-param",
			"change_set_type": "CREATE",
			"stack_name":      "stack-imported-param",
			"template_body":   templateBody,
			"parameters": []interface{}{
				map[string]interface{}{"parameter_key": "K", "parameter_value": "V"},
			},
		}
		state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
		diff, diffErr := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		assert.NoError(t, diffErr)
		if assert.NotNil(t, diff) {
			assert.True(t, diff.RequiresNew(), "a parameter change with a configured template source plans replacement: %+v", diff.Attributes)
		}
	})

	t.Run("optional_computed_read_back_removal_keeps_state", func(t *testing.T) {
		d, dataErr := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, dataErr)
		d.SetId("cs-read-back")
		for key, value := range map[string]interface{}{
			"change_set_name":    "cs-read-back",
			"change_set_type":    "CREATE",
			"stack_name":         "stack-read-back",
			"stack_id":           "stack-recorded",
			"disable_rollback":   true,
			"template_body":      templateBody,
			"tags":               map[string]interface{}{"Created": "TF"},
			"resource_group_id":  "rg-read-back",
			"parameters":         []interface{}{},
			"status":             "CREATE_COMPLETE",
			"timeout_in_minutes": 60,
		} {
			err := d.Set(key, value)
			assert.NoError(t, err)
		}
		state := d.State()
		cfg := map[string]interface{}{
			"change_set_name":  "cs-read-back",
			"change_set_type":  "CREATE",
			"stack_name":       "stack-read-back",
			"disable_rollback": true,
			"template_body":    templateBody,
		}
		state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
		diff, diffErr := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		assert.NoError(t, diffErr)
		if diff != nil {
			for _, key := range []string{"tags", "resource_group_id"} {
				_, ok := diff.Attributes[key]
				assert.False(t, ok, "removing read-back Optional+Computed %s must not produce a diff: %+v", key, diff.Attributes)
			}
			assert.False(t, diff.RequiresNew(), "removing read-back Optional+Computed attributes must not plan a replacement: %+v", diff.Attributes)
		}
	})

	for _, tc := range []struct {
		name  string
		attr  string
		value string
	}{
		{name: "template_url", attr: "template_url", value: "oss://ros/template/demo"},
		{name: "template_id", attr: "template_id", value: "tpl-123456"},
		{name: "template_scratch_id", attr: "template_scratch_id", value: "ts-123456"},
	} {
		t.Run(tc.name+"_keeps_read_back_template_body", func(t *testing.T) {
			cfg := map[string]interface{}{
				"change_set_name":  "cs-remove",
				"change_set_type":  "CREATE",
				"stack_name":       "stack-remove",
				"disable_rollback": true,
				tc.attr:            tc.value,
			}
			d, err := schema.InternalMap(r.Schema).Data(nil, nil)
			assert.NoError(t, err)
			d.SetId("cs-remove")
			for key, value := range baseState {
				err := d.Set(key, value)
				assert.NoError(t, err)
			}
			extraAttrs := map[string]interface{}{tc.attr: tc.value}
			for key, value := range extraAttrs {
				err := d.Set(key, value)
				assert.NoError(t, err)
			}
			state := d.State()
			state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
			diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
			assert.NoError(t, err)
			if diff != nil {
				_, ok := diff.Attributes["template_body"]
				assert.False(t, ok, "template_body read back for %s must not produce a diff: %+v", tc.attr, diff.Attributes)
				assert.False(t, diff.RequiresNew(), "%s configuration with read-back template_body must not plan a replacement: %+v", tc.attr, diff.Attributes)
			}
		})
	}

	t.Run("update_without_stack_name_stays_stable", func(t *testing.T) {
		d, err := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, err)
		d.SetId("cs-update-stable")
		for key, value := range map[string]interface{}{
			"change_set_name":    "cs-update-stable",
			"change_set_type":    "UPDATE",
			"stack_id":           "stack-update-1",
			"disable_rollback":   false,
			"template_body":      templateBody,
			"resource_group_id":  "rg-recorded",
			"tags":               map[string]interface{}{},
			"parameters":         []interface{}{},
			"status":             "CREATE_COMPLETE",
			"timeout_in_minutes": 60,
		} {
			err := d.Set(key, value)
			assert.NoError(t, err)
		}
		state := d.State()
		cfg := map[string]interface{}{
			"change_set_name":  "cs-update-stable",
			"change_set_type":  "UPDATE",
			"stack_id":         "stack-update-1",
			"disable_rollback": false,
			"template_body":    templateBody,
		}
		state.RawConfig = rosChangeSetUnitRawConfig(r, cfg)
		diff, err := r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(cfg), cli)
		assert.NoError(t, err)
		if diff != nil {
			_, ok := diff.Attributes["stack_name"]
			assert.False(t, ok, "UPDATE change set without stack_name must not produce a stack_name diff: %+v", diff.Attributes)
			assert.False(t, diff.RequiresNew(), "UPDATE change set without stack_name must not plan a replacement: %+v", diff.Attributes)
		}
	})
}

func TestUnitAlicloudROSChangeSetReadStackName(t *testing.T) {
	p := unitTestProviderResources()
	for _, tc := range []struct {
		name          string
		changeSetType string
		configured    string
		wantStackName string
	}{
		{name: "create_records_stack_name", changeSetType: "CREATE", wantStackName: "stack-from-api"},
		{name: "import_records_stack_name", changeSetType: "IMPORT", wantStackName: "stack-from-api"},
		{name: "update_unconfigured_records_computed_stack_name", changeSetType: "UPDATE", wantStackName: "stack-from-api"},
		{name: "update_configured_keeps_configured_stack_name", changeSetType: "UPDATE", configured: "configured-stack-name", wantStackName: "configured-stack-name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
			assert.NoError(t, err)
			d.SetId("cs-stack-name")
			assert.NoError(t, d.Set("change_set_name", "cs-stack-name"))
			assert.NoError(t, d.Set("change_set_type", tc.changeSetType))
			if tc.configured != "" {
				assert.NoError(t, d.Set("stack_name", tc.configured))
			}
			patch := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
				return map[string]interface{}{
					"ChangeSetName":    "cs-stack-name",
					"ChangeSetType":    tc.changeSetType,
					"Status":           "CREATE_COMPLETE",
					"StackName":        "stack-from-api",
					"DisableRollback":  false,
					"TemplateBody":     `{"ROSTemplateFormatVersion":"2015-09-01"}`,
					"TimeoutInMinutes": 60,
				}, nil
			})
			readErr := resourceAlicloudRosChangeSetRead(d, &tfclient.AliyunClient{})
			patch.Reset()
			assert.NoError(t, readErr)
			assert.Equal(t, tc.wantStackName, d.Get("stack_name"))
		})
	}
}

func TestUnitAlicloudROSChangeSetPolicyUrlRequest(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	stateConfPatch := gomonkey.ApplyFunc(helper.BuildStateConf, func(pending, target []string, timeout, delay time.Duration, f retry.StateRefreshFunc) *retry.StateChangeConf {
		return &retry.StateChangeConf{
			Pending:    pending,
			Target:     target,
			Refresh:    f,
			Timeout:    timeout,
			Delay:      0,
			MinTimeout: 0,
		}
	})
	defer stateConfPatch.Reset()
	readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSetWithContext", func(_ *RosService, _ context.Context, _ string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"ChangeSetName":    "cs-policy-url",
			"ChangeSetType":    "UPDATE",
			"Status":           "CREATE_COMPLETE",
			"TimeoutInMinutes": 60,
		}, nil
	})
	defer readPatch.Reset()

	for _, tc := range []struct {
		name      string
		attrs     map[string]interface{}
		wantKey   string
		wantValue string
	}{
		{
			name: "create_stack_policy_url",
			attrs: map[string]interface{}{
				"change_set_name":  "cs-policy-url",
				"stack_name":       "stack-policy-url",
				"change_set_type":  "CREATE",
				"template_body":    `{"ROSTemplateFormatVersion":"2015-09-01"}`,
				"stack_policy_url": "oss://policy-bucket/policy.json",
			},
			wantKey:   "StackPolicyURL",
			wantValue: "oss://policy-bucket/policy.json",
		},
		{
			name: "update_stack_policy_during_update_url",
			attrs: map[string]interface{}{
				"change_set_name":                "cs-policy-url",
				"change_set_type":                "UPDATE",
				"stack_id":                       "stack-1",
				"template_body":                  `{"ROSTemplateFormatVersion":"2015-09-01"}`,
				"stack_policy_during_update_url": "oss://policy-bucket/policy-update.json",
			},
			wantKey:   "StackPolicyDuringUpdateURL",
			wantValue: "oss://policy-bucket/policy-update.json",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createRequest map[string]interface{}
			reqPatch := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
				createRequest = body
				return map[string]interface{}{"ChangeSetId": "cs-policy-url-id"}, nil
			})
			defer reqPatch.Reset()
			config := sdkterraform.NewResourceConfigRaw(tc.attrs)
			diff, err := r.Diff(context.Background(), nil, config, cli)
			assert.NoError(t, err)
			if !assert.NotNil(t, diff) {
				return
			}
			diff.RawConfig = rosChangeSetUnitRawConfig(r, tc.attrs)
			rosChangeSetUnitSetCreateTimeout(t, diff)
			_, diags := r.Apply(context.Background(), nil, diff, cli)
			assert.False(t, diags.HasError(), "%v", diags)
			if !assert.NotNil(t, createRequest) {
				return
			}
			assert.Equal(t, tc.wantValue, createRequest[tc.wantKey])
		})
	}
}

func TestUnitAlicloudROSChangeSetStateUpgradeV0(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	assert.Equal(t, 1, r.SchemaVersion)
	if assert.Len(t, r.StateUpgraders, 1) {
		assert.Equal(t, 0, r.StateUpgraders[0].Version)
	}

	for _, tc := range []struct {
		name          string
		changeSetType interface{}
		wantStackName string
	}{
		{name: "update_clears_derived_stack_name", changeSetType: "UPDATE", wantStackName: ""},
		{name: "lowercase_update_clears_derived_stack_name", changeSetType: "update", wantStackName: ""},
		{name: "create_keeps_stack_name", changeSetType: "CREATE", wantStackName: "stack-legacy"},
		{name: "import_keeps_stack_name", changeSetType: "IMPORT", wantStackName: "stack-legacy"},
		{name: "missing_type_keeps_stack_name", changeSetType: nil, wantStackName: "stack-legacy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rawState := map[string]interface{}{"stack_name": "stack-legacy"}
			if tc.changeSetType != nil {
				rawState["change_set_type"] = tc.changeSetType
			}
			upgraded, err := r.StateUpgraders[0].Upgrade(context.Background(), rawState, nil)
			assert.NoError(t, err)
			assert.Equal(t, tc.wantStackName, upgraded["stack_name"])
		})
	}

	cli := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	templateBody := `{"ROSTemplateFormatVersion":"2015-09-01"}`
	configAttrs := map[string]interface{}{
		"change_set_name":  "cs-update-legacy",
		"change_set_type":  "UPDATE",
		"stack_id":         "stack-update-1",
		"disable_rollback": false,
		"template_body":    templateBody,
	}
	legacyStateAttrs := func(stackName string) map[string]interface{} {
		return map[string]interface{}{
			"change_set_name":    "cs-update-legacy",
			"change_set_type":    "UPDATE",
			"stack_id":           "stack-update-1",
			"stack_name":         stackName,
			"disable_rollback":   false,
			"template_body":      templateBody,
			"resource_group_id":  "rg-recorded",
			"tags":               map[string]interface{}{},
			"parameters":         []interface{}{},
			"status":             "CREATE_COMPLETE",
			"timeout_in_minutes": 60,
		}
	}
	diffFor := func(attrs map[string]interface{}) (*sdkterraform.InstanceDiff, error) {
		d, err := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.NoError(t, err)
		d.SetId("cs-update-legacy")
		for key, value := range attrs {
			assert.NoError(t, d.Set(key, value))
		}
		state := d.State()
		state.RawConfig = rosChangeSetUnitRawConfig(r, configAttrs)
		return r.Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(configAttrs), cli)
	}

	t.Run("legacy_update_state_before_upgrade_stays_stable", func(t *testing.T) {
		diff, err := diffFor(legacyStateAttrs("acube-b1-stack"))
		assert.NoError(t, err)
		if diff != nil {
			assert.False(t, diff.RequiresNew(), "computed stack_name keeps legacy UPDATE state stable before upgrade: %+v", diff.Attributes)
		}
	})

	t.Run("upgraded_update_state_plans_no_changes", func(t *testing.T) {
		legacy := legacyStateAttrs("acube-b1-stack")
		legacy["id"] = "cs-update-legacy"
		upgraded, err := r.StateUpgraders[0].Upgrade(context.Background(), legacy, nil)
		assert.NoError(t, err)
		assert.Equal(t, "", upgraded["stack_name"])
		delete(upgraded, "id")
		diff, err := diffFor(upgraded)
		assert.NoError(t, err)
		if diff != nil {
			_, ok := diff.Attributes["stack_name"]
			assert.False(t, ok, "upgraded UPDATE state must not produce a stack_name diff: %+v", diff.Attributes)
			assert.False(t, diff.RequiresNew(), "upgraded UPDATE state must not plan a replacement: %+v", diff.Attributes)
			assert.Empty(t, diff.Attributes, "upgraded UPDATE state must plan no changes: %+v", diff.Attributes)
		}
	})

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

	for _, tc := range []struct {
		name string
		set  func(*schema.ResourceData) error
	}{
		{name: "template_id", set: func(d *schema.ResourceData) error { return d.Set("template_id", "source-value") }},
		{name: "template_scratch_id", set: func(d *schema.ResourceData) error { return d.Set("template_scratch_id", "source-value") }},
	} {
		rd, dataErr := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
		assert.Nil(t, dataErr)
		assert.Nil(t, tc.set(rd))
		assert.True(t, templateBodySchema.DiffSuppressFunc("template_body", body, "", rd), "empty template_body with %s must be suppressed", tc.name)
	}
}

func TestUnitAlicloudROSChangeSetExistingTemplateSourceExclusivity(t *testing.T) {
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	existingWithTwoSources := rosChangeSetUnitRawConfig(r, map[string]interface{}{
		"template_body": `{"ROSTemplateFormatVersion":"2015-09-01"}`,
		"template_url":  "oss://ros/template/demo",
	})
	err := rosChangeSetValidateTemplateSource(existingWithTwoSources, false)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "only one of `template_body,template_id,template_scratch_id,template_url` can be specified")
	}
	existingWithoutSource := rosChangeSetUnitRawConfig(r, map[string]interface{}{})
	assert.NoError(t, rosChangeSetValidateTemplateSource(existingWithoutSource, false))
	creatingWithoutSource := rosChangeSetUnitRawConfig(r, map[string]interface{}{})
	err = rosChangeSetValidateTemplateSource(creatingWithoutSource, true)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "must be specified")
	}
}

func TestUnitAlicloudROSChangeSetReadKeepsConfiguredAliyunParameter(t *testing.T) {
	p := unitTestProviderResources()
	d, err := schema.InternalMap(p["alicloud_ros_change_set"].Schema).Data(nil, nil)
	assert.Nil(t, err)
	d.SetId("change-set-id")
	assert.Nil(t, d.Set("parameters", []map[string]interface{}{
		{"parameter_key": "ALIYUN::Foo", "parameter_value": "user-value"},
		{"parameter_key": "VpcName", "parameter_value": "demo"},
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

func TestUnitAlicloudROSChangeSetImportUpdateStackNamePlan(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	r := unitTestProviderResources()["alicloud_ros_change_set"]
	describe := gomonkey.ApplyMethod(reflect.TypeOf(&RosService{}), "DescribeRosChangeSet", func(_ *RosService, _ string) (map[string]interface{}, error) {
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
	defer describe.Reset()

	for _, tc := range []struct {
		name          string
		configured    string
		wantStackName string
	}{
		{name: "without_stack_name", wantStackName: "referenced-stack-name"},
		{name: "with_stack_name", configured: "referenced-stack-name", wantStackName: "referenced-stack-name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := schema.InternalMap(r.Schema).Data(nil, nil)
			assert.Nil(t, err)
			d.SetId("change-set-id")
			imported, err := r.Importer.State(d, nil)
			assert.Nil(t, err)
			assert.Len(t, imported, 1)
			assert.Nil(t, resourceAlicloudRosChangeSetRead(imported[0], rawClient))
			assert.Equal(t, tc.wantStackName, imported[0].Get("stack_name"))

			cfg := map[string]interface{}{
				"change_set_name": "change-set-name",
				"change_set_type": "UPDATE",
				"stack_id":        "stack-id",
				"template_body":   `{"ROSTemplateFormatVersion":"2015-09-01"}`,
			}
			if tc.configured != "" {
				cfg["stack_name"] = tc.configured
			}
			diff, err := r.Diff(context.Background(), imported[0].State(), sdkterraform.NewResourceConfigRaw(cfg), nil)
			assert.Nil(t, err)
			if diff != nil && diff.RequiresNew() {
				t.Fatalf("import plan must not require replacement: %v", diff.Attributes)
			}
			if diff != nil && !diff.Empty() {
				t.Fatalf("import plan must have no changes: %v", diff.Attributes)
			}
		})
	}
}

func TestUnitAlicloudROSChangeSetCreateRetryBudgetBoundsRequestContext(t *testing.T) {
	var once sync.Once
	requestCanceled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	cfg := &tfconfig.Config{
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

func TestUnitAlicloudROSChangeSetCreateAttemptBounds(t *testing.T) {
	t.Run("action_in_progress_canceled", func(t *testing.T) {
		rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
		d := newChangeSetCreateTestData(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var attempts int32
		var cancelOnce sync.Once
		rpcPatches := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			atomic.AddInt32(&attempts, 1)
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
		assert.GreaterOrEqual(t, int(atomic.LoadInt32(&attempts)), 1)
	})

	t.Run("action_in_progress_then_in_flight_deadline", func(t *testing.T) {
		rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
		d := newChangeSetCreateTestData(t)
		actionInProgress := &tea.SDKError{
			Code:       helper.String("ActionInProgress"),
			Message:    helper.String("Stack change-set-name already has an action in progress"),
			StatusCode: tea.Int(409),
		}
		var attempts int32
		rpcPatches := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, callCtx context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			if atomic.AddInt32(&attempts, 1) == 1 {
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
		assert.GreaterOrEqual(t, int(atomic.LoadInt32(&attempts)), 2)
		assert.Less(t, time.Since(start), 15*time.Second)

		cause := rosChangeSetCreateAttemptCause(actionInProgress, nil, context.DeadlineExceeded)
		if !errors.Is(cause, context.DeadlineExceeded) {
			t.Fatalf("attempt cause lost the deadline error: %v", cause)
		}
		if !errors.Is(cause, actionInProgress) {
			t.Fatalf("attempt cause lost the service error: %v", cause)
		}
	})

	t.Run("non_transient_fails_fast", func(t *testing.T) {
		rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
		d := newChangeSetCreateTestData(t)
		var attempts int32
		rpcPatches := rosChangeSetPatchRpcPostContext(func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			atomic.AddInt32(&attempts, 1)
			return nil, &tea.SDKError{
				Code:       helper.String("ChangeSetExists"),
				Message:    helper.String("The ChangeSet already exists"),
				StatusCode: tea.Int(409),
			}
		})
		defer rpcPatches.Reset()
		start := time.Now()
		diags := resourceAlicloudRosChangeSetCreate(context.Background(), d, rawClient)
		assert.True(t, diags.HasError())
		assert.Equal(t, int32(1), atomic.LoadInt32(&attempts))
		var msg strings.Builder
		for _, dg := range diags {
			msg.WriteString(dg.Summary)
			msg.WriteString(dg.Detail)
		}
		assert.Contains(t, msg.String(), "ChangeSetExists")
		assert.Less(t, time.Since(start), 5*time.Second)
	})
}
