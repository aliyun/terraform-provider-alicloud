package ecs

// White-box unit test for alicloud_ecs_invocation, split out of the external
// ecs_test file. This test calls unexported CRUD funcs (resourceEcsInvocation
// Create/Read/Delete), newInstanceDiff and the mapMerge/String aliases, so it
// must live in the internal package ecs test binary (mirroring disk_unit_test.go).
// Provider().ResourcesMap / sharedClientForRegion are replaced with the
// package-internal unitTestProviderResources / unitTestSharedClientForRegion
// copies to avoid importing acctest (import cycle: alicloud -> service/ecs).

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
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
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAliCloudECSInvocation(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_ecs_invocation"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_ecs_invocation"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"instance_id": []string{"CreateECSInvocationValue"},
		"command_id":  "CreateECSInvocationValue",
		"repeat_mode": "CreateECSInvocationValue",
		"timed":       true,
		"frequency":   "CreateECSInvocationValue",
		"parameters": map[string]string{
			"name": "CreateECSInvocationValue",
		},
		"username":              "CreateECSInvocationValue",
		"windows_password_name": "CreateECSInvocationValue",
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
		"TotalCount": 1,
		"PageSize":   10,
		"PageNumber": 1,
		"Invocations": map[string]interface{}{
			"Invocation": []interface{}{
				map[string]interface{}{
					"InvocationStatus": "Scheduled",
					"Parameters":       "{\"name\":\"CreateECSInvocationValue\"}",
					"Timed":            true,
					"InvokeInstances": map[string]interface{}{
						"InvokeInstance": []interface{}{
							map[string]interface{}{
								"Dropped":              0,
								"InvocationStatus":     "Scheduled",
								"InstanceId":           "CreateECSInvocationValue",
								"Timed":                true,
								"InstanceInvokeStatus": "Running",
								"ErrorInfo":            "",
								"StartTime":            "",
								"Repeats":              0,
								"FinishTime":           "",
								"Output":               "",
								"CreationTime":         "2022-05-17T10:28:05Z",
								"UpdateTime":           "2022-05-17T10:28:05Z",
								"ErrorCode":            "",
								"StopTime":             "",
							},
						},
					},
					"CommandContent": "CreateECSInvocationValue",
					"RepeatMode":     "CreateECSInvocationValue",
					"InvokeStatus":   "Running",
					"CommandType":    "RunShellScript",
					"Username":       "CreateECSInvocationValue",
					"CreationTime":   "2022-05-17T10:28:05Z",
					"Frequency":      "CreateECSInvocationValue",
					"CommandId":      "CreateECSInvocationValue",
					"InvokeId":       "CreateECSInvocationValue",
				},
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		"InvokeId": "CreateECSInvocationValue",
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ecs_invocation", errorCode))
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
	err = resourceEcsInvocationCreateWithContext(context.Background(), dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "InvokeCommand" {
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
		err := resourceEcsInvocationCreateWithContext(context.Background(), dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_ecs_invocation"].Schema).Data(dInit.State(), nil)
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
	diff, err := newInstanceDiff("alicloud_ecs_invocation", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_ecs_invocation"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeInvocations" {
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
		err := resourceEcsInvocationRead(dExisted, rawClient)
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
	err = resourceEcsInvocationDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "StopInvocation" {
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
		err := resourceEcsInvocationDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "nil":
			assert.Nil(t, err)
		}
	}
}

func TestUnitEcsInvocationReorderInstancesByReference(t *testing.T) {
	testCases := []struct {
		name      string
		reference []string
		target    []string
		want      []string
	}{
		{
			name:      "api order is normalized to the configured order",
			reference: []string{"i-b", "i-a"},
			target:    []string{"i-a", "i-b"},
			want:      []string{"i-b", "i-a"},
		},
		{
			name:      "members missing from the reference keep target order",
			reference: []string{"i-b"},
			target:    []string{"i-a", "i-c", "i-b"},
			want:      []string{"i-b", "i-a", "i-c"},
		},
		{
			name:      "empty reference keeps the target order",
			reference: nil,
			target:    []string{"i-a"},
			want:      []string{"i-a"},
		},
		{
			name:      "empty target stays empty",
			reference: []string{"i-a"},
			target:    nil,
			want:      nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := reorderInstancesByReference(testCase.reference, testCase.target)
			if len(got) != len(testCase.want) {
				t.Fatalf("reorderInstancesByReference(%v, %v) = %v, want %v", testCase.reference, testCase.target, got, testCase.want)
			}
			for index := range got {
				if got[index] != testCase.want[index] {
					t.Fatalf("reorderInstancesByReference(%v, %v) = %v, want %v", testCase.reference, testCase.target, got, testCase.want)
				}
			}
		})
	}
}

func TestUnitEcsInvocationSchema(t *testing.T) {
	resources := unitTestProviderResources()
	invocation, ok := resources["alicloud_ecs_invocation"]
	if !ok {
		t.Fatal("alicloud_ecs_invocation is not registered")
	}

	instanceID, ok := invocation.Schema["instance_id"]
	if !ok {
		t.Fatal("instance_id is missing")
	}
	if instanceID.Type != schema.TypeList || !instanceID.Optional || !instanceID.Computed || !instanceID.ForceNew {
		t.Fatalf("instance_id must be Optional+Computed+ForceNew TypeList, got %+v", instanceID)
	}
	if len(instanceID.ConflictsWith) != 1 || instanceID.ConflictsWith[0] != "resource_tag" {
		t.Fatalf("instance_id ConflictsWith = %v, want [resource_tag]", instanceID.ConflictsWith)
	}
	if len(instanceID.AtLeastOneOf) != 2 {
		t.Fatalf("instance_id AtLeastOneOf = %v, want two entries", instanceID.AtLeastOneOf)
	}

	resourceTag, ok := invocation.Schema["resource_tag"]
	if !ok {
		t.Fatal("resource_tag is missing")
	}
	if resourceTag.Type != schema.TypeSet || !resourceTag.Optional || !resourceTag.ForceNew {
		t.Fatalf("resource_tag must be Optional+ForceNew TypeSet, got %+v", resourceTag)
	}
	tagElement, ok := resourceTag.Elem.(*schema.Resource)
	if !ok {
		t.Fatalf("resource_tag Elem = %T, want *schema.Resource", resourceTag.Elem)
	}
	for _, name := range []string{"key", "value"} {
		field, ok := tagElement.Schema[name]
		if !ok {
			t.Fatalf("resource_tag.%s is missing", name)
		}
		if field.Type != schema.TypeString || !field.Optional || field.Required || !field.ForceNew {
			t.Fatalf("resource_tag.%s must be Optional+ForceNew string, got %+v", name, field)
		}
	}
	if invocation.CustomizeDiff == nil {
		t.Fatal("alicloud_ecs_invocation must validate resource_tag in CustomizeDiff")
	}

	resourceGroupID, ok := invocation.Schema["resource_group_id"]
	if !ok {
		t.Fatal("resource_group_id is missing")
	}
	if resourceGroupID.Type != schema.TypeString || !resourceGroupID.Optional || !resourceGroupID.ForceNew || resourceGroupID.Computed {
		t.Fatalf("resource_group_id must be Optional+ForceNew, not Computed, got %+v", resourceGroupID)
	}

	ossOutputDelivery, ok := invocation.Schema["oss_output_delivery"]
	if !ok {
		t.Fatal("oss_output_delivery is missing")
	}
	if ossOutputDelivery.Type != schema.TypeString || !ossOutputDelivery.Optional || !ossOutputDelivery.Computed || !ossOutputDelivery.ForceNew {
		t.Fatalf("oss_output_delivery must be Optional+Computed+ForceNew, got %+v", ossOutputDelivery)
	}

	workingDir, ok := invocation.Schema["working_dir"]
	if !ok {
		t.Fatal("working_dir is missing")
	}
	if workingDir.Type != schema.TypeString || !workingDir.Optional || !workingDir.Computed || !workingDir.ForceNew {
		t.Fatalf("working_dir must be Optional+Computed+ForceNew, got %+v", workingDir)
	}

	if _, ok := invocation.Schema["content_encoding"]; ok {
		t.Fatal("content_encoding must not be part of the InvokeCommand resource schema")
	}
}

func TestUnitEcsInvocationResourceTagValidation(t *testing.T) {
	invocation := unitTestProviderResources()["alicloud_ecs_invocation"]
	tagElement := invocation.Schema["resource_tag"].Elem.(*schema.Resource)
	hash := schema.HashResource(tagElement)

	t.Run("configured tag with non-empty key passes", func(t *testing.T) {
		tags := schema.NewSet(hash, []interface{}{map[string]interface{}{"key": "env", "value": "test"}})
		if err := validateEcsInvocationResourceTag(tags); err != nil {
			t.Fatalf("unexpected validation error: %v", err)
		}
	})
	t.Run("configured tag with empty key fails", func(t *testing.T) {
		tags := schema.NewSet(hash, []interface{}{map[string]interface{}{"key": "", "value": "test"}})
		if err := validateEcsInvocationResourceTag(tags); err == nil {
			t.Fatal("empty resource_tag.key must be rejected")
		}
	})
	t.Run("absent tags pass", func(t *testing.T) {
		if err := validateEcsInvocationResourceTag(nil); err != nil {
			t.Fatalf("unexpected validation error: %v", err)
		}
	})
}

func TestUnitEcsInvocationCustomizeDiff(t *testing.T) {
	t.Run("empty resource_tag key is rejected during diff", func(t *testing.T) {
		invocation := resourceEcsInvocation()
		config := sdktf.NewResourceConfigRaw(map[string]interface{}{
			"command_id": "c-mock",
			"resource_tag": []interface{}{
				map[string]interface{}{"key": "", "value": "test"},
			},
		})
		if _, err := invocation.Diff(context.Background(), nil, config, nil); err == nil || !strings.Contains(err.Error(), "resource_tag.key") {
			t.Fatalf("empty resource_tag.key must fail diff with a resource_tag.key error, got %v", err)
		}
	})
	t.Run("configured resource_tag passes diff", func(t *testing.T) {
		invocation := resourceEcsInvocation()
		config := sdktf.NewResourceConfigRaw(map[string]interface{}{
			"command_id": "c-mock",
			"resource_tag": []interface{}{
				map[string]interface{}{"key": "env", "value": "test"},
			},
		})
		if _, err := invocation.Diff(context.Background(), nil, config, nil); err != nil {
			t.Fatalf("unexpected diff error: %v", err)
		}
	})
}

func TestUnitEcsInvocationConfigValidation(t *testing.T) {
	testCases := []struct {
		name          string
		config        map[string]interface{}
		wantError     bool
		errorContains string
	}{
		{
			name: "empty instance_id is rejected during diff",
			config: map[string]interface{}{
				"command_id":  "c-mock",
				"instance_id": []interface{}{},
			},
			wantError:     true,
			errorContains: "non-empty instance_id",
		},
		{
			name: "empty resource_tag is rejected during diff",
			config: map[string]interface{}{
				"command_id":   "c-mock",
				"resource_tag": []interface{}{},
			},
			wantError:     true,
			errorContains: "non-empty instance_id",
		},
		{
			name: "missing selectors are rejected",
			config: map[string]interface{}{
				"command_id": "c-mock",
			},
			wantError: true,
		},
		{
			name: "instance_id alone passes diff",
			config: map[string]interface{}{
				"command_id":  "c-mock",
				"instance_id": []interface{}{"i-mock"},
			},
		},
		{
			name: "resource_tag alone passes diff",
			config: map[string]interface{}{
				"command_id": "c-mock",
				"resource_tag": []interface{}{
					map[string]interface{}{"key": "env", "value": "test"},
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			invocation := resourceEcsInvocation()
			_, err := invocation.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(testCase.config), nil)
			if testCase.wantError && err == nil {
				t.Fatal("expected config to be rejected")
			}
			if !testCase.wantError && err != nil {
				t.Fatalf("unexpected diff error: %v", err)
			}
			if testCase.errorContains != "" && (err == nil || !strings.Contains(err.Error(), testCase.errorContains)) {
				t.Fatalf("diff error = %v, want it to contain %q", err, testCase.errorContains)
			}
		})
	}
	t.Run("instance_id and resource_tag conflict", func(t *testing.T) {
		invocation := resourceEcsInvocation()
		config := sdktf.NewResourceConfigRaw(map[string]interface{}{
			"command_id":  "c-mock",
			"instance_id": []interface{}{"i-mock"},
			"resource_tag": []interface{}{
				map[string]interface{}{"key": "env", "value": "test"},
			},
		})
		if diags := invocation.Validate(config); !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "conflict") {
			t.Fatalf("instance_id together with resource_tag must return a conflict diagnostic, got %v", diags)
		}
	})
	for _, name := range []string{"instance_id", "resource_tag"} {
		t.Run("unknown "+name+" is deferred", func(t *testing.T) {
			invocation := resourceEcsInvocation()
			attributeType := invocation.CoreConfigSchema().ImpliedType().AttributeTypes()[name]
			raw, config := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
				"command_id": cty.StringVal("c-mock"),
				name:         cty.UnknownVal(attributeType),
			})
			diff, err := invocation.Diff(context.Background(), &sdktf.InstanceState{RawConfig: raw}, config, nil)
			if err != nil {
				t.Fatalf("unknown %s must be deferred until apply, got %v", name, err)
			}
			if diff == nil {
				t.Fatalf("unknown %s must retain a create diff", name)
			}
		})
		t.Run("raw empty "+name+" is rejected", func(t *testing.T) {
			invocation := resourceEcsInvocation()
			attributeType := invocation.CoreConfigSchema().ImpliedType().AttributeTypes()[name]
			var emptyValue cty.Value
			if name == "instance_id" {
				emptyValue = cty.ListValEmpty(attributeType.ElementType())
			} else {
				emptyValue = cty.SetValEmpty(attributeType.ElementType())
			}
			raw, config := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
				"command_id": cty.StringVal("c-mock"),
				name:         emptyValue,
			})
			_, err := invocation.Diff(context.Background(), &sdktf.InstanceState{RawConfig: raw}, config, nil)
			if err == nil || !strings.Contains(err.Error(), "non-empty instance_id") {
				t.Fatalf("raw empty %s must be rejected, got %v", name, err)
			}
		})
	}
}

func TestUnitEcsInvocationImportCompat(t *testing.T) {
	resourceSchema := unitTestProviderResources()["alicloud_ecs_invocation"].Schema

	t.Run("continuous read keeps configured instance order", func(t *testing.T) {
		rawClient := newInvocationUnitTestClient(t, invocationDescribeHandler(t, "t-mock", []string{"i-a", "i-b"}, "/root"))
		d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
			"command_id":  "c-mock",
			"instance_id": []interface{}{"i-b", "i-a"},
		})
		d.SetId("t-mock")
		for attempt := 0; attempt < 2; attempt++ {
			if err := resourceEcsInvocationRead(d, rawClient); err != nil {
				t.Fatalf("read attempt %d failed: %v", attempt+1, err)
			}
			got := convert.ExpandStringList(d.Get("instance_id").([]interface{}))
			want := []string{"i-b", "i-a"}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("instance_id after read attempt %d = %v, want %v", attempt+1, got, want)
			}
		}
		if got := d.Get("working_dir").(string); got != "/root" {
			t.Fatalf("working_dir = %q, want %q", got, "/root")
		}
	})

	t.Run("read keeps resource_group_id when the API omits it", func(t *testing.T) {
		rawClient := newInvocationUnitTestClient(t, invocationDescribeHandler(t, "t-mock", []string{"i-a"}, ""))
		d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
			"command_id":        "c-mock",
			"instance_id":       []interface{}{"i-a"},
			"resource_group_id": "rg-mock",
		})
		d.SetId("t-mock")
		if err := resourceEcsInvocationRead(d, rawClient); err != nil {
			t.Fatalf("read failed: %v", err)
		}
		if got := d.Get("resource_group_id").(string); got != "rg-mock" {
			t.Fatalf("resource_group_id = %q, want %q", got, "rg-mock")
		}
	})

	t.Run("read backfills oss_output_delivery from the API", func(t *testing.T) {
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"RequestId":"mock","Invocations":{"Invocation":[{"InvokeId":"t-mock","InvocationStatus":"Success","Parameters":"{}","RepeatMode":"Once","Timed":false,"Username":"root","CommandId":"c-mock","WorkingDir":"/root","OssOutputDelivery":"oss://bucket/prefix","InvokeInstances":{"InvokeInstance":[{"InstanceId":"i-a","InvocationStatus":"Success"}]}}]}}`)
		})
		d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
			"command_id":          "c-mock",
			"instance_id":         []interface{}{"i-a"},
			"oss_output_delivery": "oss://bucket/prefix",
		})
		d.SetId("t-mock")
		if err := resourceEcsInvocationRead(d, rawClient); err != nil {
			t.Fatalf("read failed: %v", err)
		}
		if got := d.Get("oss_output_delivery").(string); got != "oss://bucket/prefix" {
			t.Fatalf("oss_output_delivery = %q, want %q", got, "oss://bucket/prefix")
		}
	})

	t.Run("read clears the id when the invocation no longer exists", func(t *testing.T) {
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"RequestId":"mock","Invocations":{"Invocation":[]}}`)
		})
		d := schema.TestResourceDataRaw(t, resourceSchema, map[string]interface{}{
			"command_id":  "c-mock",
			"instance_id": []interface{}{"i-a"},
		})
		d.SetId("t-mock")
		if err := resourceEcsInvocationRead(d, rawClient); err != nil {
			t.Fatalf("read failed: %v", err)
		}
		if d.Id() != "" {
			t.Fatalf("id = %q, want it to be cleared", d.Id())
		}
	})

	t.Run("create sends tag, resource group, oss delivery and working directory", func(t *testing.T) {
		var mu sync.Mutex
		capturedInvokeCommand := map[string][]string{}
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form failed: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.FormValue("Action") {
			case "InvokeCommand":
				mu.Lock()
				for key, values := range r.Form {
					capturedInvokeCommand[key] = append([]string(nil), values...)
				}
				mu.Unlock()
				fmt.Fprint(w, `{"RequestId":"mock","InvokeId":"t-mock"}`)
			case "DescribeInvocations":
				writeInvocationDescribe(w, "t-mock", []string{"i-matched"}, "/root")
			default:
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			}
		})

		invocation := resourceEcsInvocation()
		raw, config := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
			"command_id": cty.StringVal("c-mock"),
			"resource_tag": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{"key": cty.StringVal("k1"), "value": cty.StringVal("v1")}),
				cty.ObjectVal(map[string]cty.Value{"key": cty.StringVal("k2"), "value": cty.StringVal("v2")}),
			}),
			"resource_group_id":   cty.StringVal("rg-mock"),
			"oss_output_delivery": cty.StringVal("oss://bucket/prefix"),
			"working_dir":         cty.StringVal("/root"),
		})
		diff, err := invocation.Diff(context.Background(), nil, config, nil)
		if err != nil {
			t.Fatalf("create diff failed: %v", err)
		}
		diff.RawConfig = raw
		state, diags := invocation.Apply(context.Background(), nil, diff, rawClient)
		if diags.HasError() {
			t.Fatalf("create apply failed: %+v", diags)
		}
		if state == nil || state.ID != "t-mock" {
			t.Fatalf("create state = %+v, want t-mock", state)
		}

		mu.Lock()
		captured := capturedInvokeCommand
		mu.Unlock()
		if got := firstValue(captured, "CommandId"); got != "c-mock" {
			t.Errorf("CommandId = %q, want %q", got, "c-mock")
		}
		if got := firstValue(captured, "ResourceGroupId"); got != "rg-mock" {
			t.Errorf("ResourceGroupId = %q, want %q", got, "rg-mock")
		}
		if got := firstValue(captured, "OssOutputDelivery"); got != "oss://bucket/prefix" {
			t.Errorf("OssOutputDelivery = %q, want %q", got, "oss://bucket/prefix")
		}
		if got := firstValue(captured, "WorkingDir"); got != "/root" {
			t.Errorf("WorkingDir = %q, want %q", got, "/root")
		}
		if values := captured["InstanceId"]; len(values) != 0 {
			t.Errorf("InstanceId should be absent when resource_tag is configured, got %v", values)
		}
		if _, ok := captured["InstanceId.1"]; ok {
			t.Errorf("InstanceId.1 should be absent when resource_tag is configured")
		}
		tags := map[string]string{}
		for index := 1; index <= 2; index++ {
			tags[firstValue(captured, fmt.Sprintf("ResourceTag.%d.Key", index))] = firstValue(captured, fmt.Sprintf("ResourceTag.%d.Value", index))
		}
		if len(tags) != 2 || tags["k1"] != "v1" || tags["k2"] != "v2" {
			t.Errorf("ResourceTag pairs = %v, want k1=v1 and k2=v2", tags)
		}
		if got := state.Attributes["instance_id.#"]; got != "1" {
			t.Errorf("instance_id count = %q, want 1", got)
		}
		if got := state.Attributes["instance_id.0"]; got != "i-matched" {
			t.Errorf("instance_id.0 = %q, want i-matched", got)
		}
	})
}

func TestUnitEcsInvocationOptionalStringRequests(t *testing.T) {
	resourceGroupID := "rg-mock"
	ossOutputDelivery := "oss://bucket/prefix"
	workingDir := "/custom"
	testCases := []struct {
		name              string
		resourceGroupID   *string
		ossOutputDelivery *string
		workingDir        *string
	}{
		{name: "omitted strings are absent"},
		{name: "non-empty strings are sent", resourceGroupID: &resourceGroupID, ossOutputDelivery: &ossOutputDelivery, workingDir: &workingDir},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var mu sync.Mutex
			var capturedInvokeCommand map[string][]string
			rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form failed: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "InvokeCommand":
					mu.Lock()
					capturedInvokeCommand = make(map[string][]string, len(r.Form))
					for key, values := range r.Form {
						capturedInvokeCommand[key] = append([]string(nil), values...)
					}
					mu.Unlock()
					fmt.Fprint(w, `{"RequestId":"mock","InvokeId":"t-mock"}`)
				case "DescribeInvocations":
					fmt.Fprint(w, `{"RequestId":"mock","Invocations":{"Invocation":[{"InvokeId":"t-mock","InvocationStatus":"Success","Parameters":"{}","RepeatMode":"Once","Timed":false,"Username":"root","CommandId":"c-mock","WorkingDir":"/root","OssOutputDelivery":"oss://bucket/prefix","InvokeInstances":{"InvokeInstance":[{"InstanceId":"i-a","InvocationStatus":"Success"}]}}]}}`)
				default:
					fmt.Fprint(w, `{"RequestId":"mock"}`)
				}
			})

			invocation := resourceEcsInvocation()
			values := map[string]cty.Value{
				"command_id":  cty.StringVal("c-mock"),
				"instance_id": cty.ListVal([]cty.Value{cty.StringVal("i-a")}),
			}
			optionalValues := map[string]*string{
				"resource_group_id":   testCase.resourceGroupID,
				"oss_output_delivery": testCase.ossOutputDelivery,
				"working_dir":         testCase.workingDir,
			}
			for name, value := range optionalValues {
				if value != nil {
					values[name] = cty.StringVal(*value)
				}
			}
			raw, config := invocationUnitTestRawConfig(invocation, values)
			diff, err := invocation.Diff(context.Background(), nil, config, nil)
			if err != nil {
				t.Fatalf("create diff failed: %v", err)
			}
			if diff == nil {
				t.Fatal("expected a create diff")
			}
			for _, name := range []string{"oss_output_delivery", "working_dir"} {
				attribute := diff.Attributes[name]
				if optionalValues[name] == nil && attribute != nil && !attribute.NewComputed {
					t.Fatalf("%s diff = %+v, want omitted Optional+Computed value to remain computed", name, attribute)
				}
			}
			diff.RawConfig = raw
			state, diags := invocation.Apply(context.Background(), nil, diff, rawClient)
			if diags.HasError() {
				t.Fatalf("create apply failed: %+v", diags)
			}
			if state == nil || state.ID != "t-mock" {
				t.Fatalf("create state = %+v, want t-mock", state)
			}

			mu.Lock()
			captured := capturedInvokeCommand
			mu.Unlock()
			if captured == nil {
				t.Fatal("InvokeCommand request was not captured")
			}
			parameters := map[string]string{
				"resource_group_id":   "ResourceGroupId",
				"oss_output_delivery": "OssOutputDelivery",
				"working_dir":         "WorkingDir",
			}
			for name, parameter := range parameters {
				values, present := captured[parameter]
				configuredValue := optionalValues[name]
				if present != (configuredValue != nil) {
					t.Errorf("%s presence = %v, want %v; captured form = %v", parameter, present, configuredValue != nil, captured)
					continue
				}
				if configuredValue != nil && (len(values) != 1 || values[0] != *configuredValue) {
					t.Errorf("%s values = %v, want [%q]", parameter, values, *configuredValue)
				}
			}
			if got := state.Attributes["working_dir"]; got != "/root" {
				t.Errorf("working_dir state = %q, want server read-back /root", got)
			}
			if got := state.Attributes["oss_output_delivery"]; got != "oss://bucket/prefix" {
				t.Errorf("oss_output_delivery state = %q, want server read-back", got)
			}
		})
	}
}

func TestUnitEcsInvocationExplicitEmptyStringsRejected(t *testing.T) {
	for _, name := range []string{"resource_group_id", "oss_output_delivery", "working_dir"} {
		t.Run(name, func(t *testing.T) {
			invocation := resourceEcsInvocation()
			raw, config := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
				"command_id":  cty.StringVal("c-mock"),
				"instance_id": cty.ListVal([]cty.Value{cty.StringVal("i-a")}),
				name:          cty.StringVal(""),
			})
			prior := &sdktf.InstanceState{
				ID:        "t-old",
				RawConfig: raw,
				Attributes: map[string]string{
					"command_id":          "c-mock",
					"instance_id.#":       "1",
					"instance_id.0":       "i-a",
					"oss_output_delivery": "oss://old/prefix",
					"working_dir":         "/old",
				},
			}
			_, err := invocation.Diff(context.Background(), prior, config, nil)
			if err == nil || !strings.Contains(err.Error(), name+" must not be empty") {
				t.Fatalf("explicit empty %s must be rejected during diff, got %v", name, err)
			}
		})
	}
}

func TestUnitEcsInvocationOmittedStringsRetainRemoteValues(t *testing.T) {
	invocation := resourceEcsInvocation()
	raw, config := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
		"command_id":  cty.StringVal("c-mock"),
		"instance_id": cty.ListVal([]cty.Value{cty.StringVal("i-a")}),
	})
	prior := &sdktf.InstanceState{
		ID:        "t-old",
		RawConfig: raw,
		Attributes: map[string]string{
			"command_id":          "c-mock",
			"instance_id.#":       "1",
			"instance_id.0":       "i-a",
			"oss_output_delivery": "oss://old/prefix",
			"working_dir":         "/old",
		},
	}
	diff, err := invocation.Diff(context.Background(), prior, config, nil)
	if err != nil {
		t.Fatalf("omitted string diff failed: %v", err)
	}
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("omitted values must retain the remote settings without replacement, got %+v", diff)
	}
}

func TestUnitEcsInvocationCreateRetry(t *testing.T) {
	t.Run("retries ResourceBusy.SlrCreation and succeeds", func(t *testing.T) {
		var mu sync.Mutex
		attempts := 0
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form failed: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.FormValue("Action") {
			case "InvokeCommand":
				mu.Lock()
				attempts++
				current := attempts
				mu.Unlock()
				if current == 1 {
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprint(w, `{"RequestId":"mock","Code":"ResourceBusy.SlrCreation","Message":"The ServiceLinkedRole is still being created or has not taken effect yet. Please try again later."}`)
					return
				}
				fmt.Fprint(w, `{"RequestId":"mock","InvokeId":"t-mock"}`)
			case "DescribeInvocations":
				writeInvocationDescribe(w, "t-mock", []string{"i-a"}, "/root")
			default:
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			}
		})
		d := schema.TestResourceDataRaw(t, unitTestProviderResources()["alicloud_ecs_invocation"].Schema, map[string]interface{}{
			"command_id":  "c-mock",
			"instance_id": []interface{}{"i-a"},
		})
		d.MarkNewResource()
		if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err != nil {
			t.Fatalf("create failed: %v", err)
		}
		mu.Lock()
		got := attempts
		mu.Unlock()
		if got != 2 {
			t.Fatalf("InvokeCommand attempts = %d, want 2", got)
		}
		if d.Id() != "t-mock" {
			t.Fatalf("id = %q, want %q", d.Id(), "t-mock")
		}
	})

	for _, name := range []string{"resource_group_id", "oss_output_delivery", "working_dir"} {
		t.Run("resolved empty "+name+" fails before InvokeCommand", func(t *testing.T) {
			invokeAttempts := 0
			rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form failed: %v", err)
				}
				if r.FormValue("Action") == "InvokeCommand" {
					invokeAttempts++
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			})
			invocation := resourceEcsInvocation()
			_, config := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
				"command_id":  cty.StringVal("c-mock"),
				"instance_id": cty.ListVal([]cty.Value{cty.StringVal("i-a")}),
			})
			diff, err := invocation.Diff(context.Background(), nil, config, nil)
			if err != nil {
				t.Fatalf("baseline diff failed: %v", err)
			}
			resolvedRaw, _ := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
				"command_id":  cty.StringVal("c-mock"),
				"instance_id": cty.ListVal([]cty.Value{cty.StringVal("i-a")}),
				name:          cty.StringVal(""),
			})
			diff.RawConfig = resolvedRaw
			_, diags := invocation.Apply(context.Background(), nil, diff, rawClient)
			if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), name+" must not be empty") {
				t.Fatalf("explicit empty %s must fail before InvokeCommand, got %v", name, diags)
			}
			if invokeAttempts != 0 {
				t.Fatalf("InvokeCommand attempts = %d, want 0", invokeAttempts)
			}
		})
	}

	for _, testCase := range []struct {
		name          string
		config        map[string]interface{}
		errorContains string
	}{
		{
			name: "resolved empty selector",
			config: map[string]interface{}{
				"command_id":  "c-mock",
				"instance_id": []interface{}{},
			},
			errorContains: "non-empty instance_id",
		},
		{
			name: "resolved two non-empty selectors",
			config: map[string]interface{}{
				"command_id":  "c-mock",
				"instance_id": []interface{}{"i-a"},
				"resource_tag": []interface{}{
					map[string]interface{}{"key": "env", "value": "test"},
				},
			},
			errorContains: "cannot both be non-empty",
		},
		{
			name: "resolved empty resource tag key",
			config: map[string]interface{}{
				"command_id": "c-mock",
				"resource_tag": []interface{}{
					map[string]interface{}{"key": "", "value": "test"},
				},
			},
			errorContains: "resource_tag.key",
		},
	} {
		t.Run(testCase.name+" fails before InvokeCommand", func(t *testing.T) {
			invokeAttempts := 0
			rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form failed: %v", err)
				}
				if r.FormValue("Action") == "InvokeCommand" {
					invokeAttempts++
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			})
			d := schema.TestResourceDataRaw(t, unitTestProviderResources()["alicloud_ecs_invocation"].Schema, testCase.config)
			d.MarkNewResource()
			if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err == nil || !strings.Contains(err.Error(), testCase.errorContains) {
				t.Fatalf("resolved invalid selector must fail before InvokeCommand with %q, got %v", testCase.errorContains, err)
			}
			if invokeAttempts != 0 {
				t.Fatalf("InvokeCommand attempts = %d, want 0", invokeAttempts)
			}
		})
	}

	for _, testCase := range []struct {
		code   string
		status int
	}{
		{code: "InternalError.Dispatch", status: http.StatusInternalServerError},
		{code: "ServiceUnavailable", status: http.StatusServiceUnavailable},
		{code: "IdempotentProcessing", status: http.StatusForbidden},
	} {
		t.Run("retries "+testCase.code+" with the same client token", func(t *testing.T) {
			attempts := 0
			tokens := make([]string, 0, 2)
			rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form failed: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.FormValue("Action") {
				case "InvokeCommand":
					attempts++
					tokens = append(tokens, r.FormValue("ClientToken"))
					if attempts == 1 {
						w.WriteHeader(testCase.status)
						fmt.Fprintf(w, `{"RequestId":"mock","Code":%q,"Message":"transient"}`, testCase.code)
						return
					}
					fmt.Fprint(w, `{"RequestId":"mock","InvokeId":"t-mock"}`)
				case "DescribeInvocations":
					writeInvocationDescribe(w, "t-mock", []string{"i-a"}, "/root")
				default:
					fmt.Fprint(w, `{"RequestId":"mock"}`)
				}
			})
			d := schema.TestResourceDataRaw(t, unitTestProviderResources()["alicloud_ecs_invocation"].Schema, map[string]interface{}{
				"command_id":  "c-mock",
				"instance_id": []interface{}{"i-a"},
			})
			d.MarkNewResource()
			if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err != nil {
				t.Fatalf("create failed after transient %s: %v", testCase.code, err)
			}
			if attempts != 2 || len(tokens) != 2 || tokens[0] == "" || tokens[0] != tokens[1] {
				t.Fatalf("attempts/tokens = %d/%v, want two attempts with one non-empty token", attempts, tokens)
			}
		})
	}

	for _, code := range []string{"InternalError.Dispatch", "InternalError"} {
		t.Run("persistent "+code+" is bounded to two attempts", func(t *testing.T) {
			attempts := 0
			rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form failed: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				attempts++
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprintf(w, `{"RequestId":"mock","Code":%q,"Message":"persistent"}`, code)
			})
			d := schema.TestResourceDataRaw(t, unitTestProviderResources()["alicloud_ecs_invocation"].Schema, map[string]interface{}{
				"command_id":  "c-mock",
				"instance_id": []interface{}{"i-a"},
			})
			d.MarkNewResource()
			if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err == nil {
				t.Fatalf("persistent %s must fail", code)
			}
			if attempts != 2 {
				t.Fatalf("persistent %s attempts = %d, want one bounded retry", code, attempts)
			}
		})
	}

	t.Run("persistent IdempotentProcessing stops at the operation deadline", func(t *testing.T) {
		attempts := 0
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form failed: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			attempts++
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"RequestId":"mock","Code":"IdempotentProcessing","Message":"The previous idempotent request is still processing. Please try again later."}`)
		})
		invocation := resourceEcsInvocation()
		invocation.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(50 * time.Millisecond)}
		d := invocation.Data(nil)
		if err := d.Set("command_id", "c-mock"); err != nil {
			t.Fatal(err)
		}
		if err := d.Set("instance_id", []interface{}{"i-a"}); err != nil {
			t.Fatal(err)
		}
		d.MarkNewResource()
		started := time.Now()
		if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err == nil {
			t.Fatal("persistent IdempotentProcessing must fail when the create budget expires")
		}
		if attempts != 1 {
			t.Fatalf("attempts = %d, want the retry backoff to stop at the operation deadline", attempts)
		}
		if elapsed := time.Since(started); elapsed > time.Second {
			t.Fatalf("persistent IdempotentProcessing exceeded the operation budget: %s", elapsed)
		}
	})

	for _, code := range []string{"InvalidParameter.WorkingDir", "IdempotentParameterMismatch"} {
		t.Run("does not retry "+code, func(t *testing.T) {
			var mu sync.Mutex
			attempts := 0
			rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form failed: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				if r.FormValue("Action") == "InvokeCommand" {
					mu.Lock()
					attempts++
					mu.Unlock()
					status := http.StatusBadRequest
					if code == "IdempotentParameterMismatch" {
						status = http.StatusForbidden
					}
					w.WriteHeader(status)
					fmt.Fprintf(w, `{"RequestId":"mock","Code":%q,"Message":"terminal parameter error"}`, code)
					return
				}
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			})
			d := schema.TestResourceDataRaw(t, unitTestProviderResources()["alicloud_ecs_invocation"].Schema, map[string]interface{}{
				"command_id":  "c-mock",
				"instance_id": []interface{}{"i-a"},
			})
			d.MarkNewResource()
			if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err == nil {
				t.Fatal("create must fail on a non-retryable InvokeCommand error")
			}
			mu.Lock()
			got := attempts
			mu.Unlock()
			if got != 1 {
				t.Fatalf("InvokeCommand attempts = %d, want 1", got)
			}
		})
	}

	t.Run("state wait shares the remaining create budget", func(t *testing.T) {
		describeAttempts := 0
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form failed: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.FormValue("Action") {
			case "InvokeCommand":
				time.Sleep(5500 * time.Millisecond)
				fmt.Fprint(w, `{"RequestId":"mock","InvokeId":"t-mock"}`)
			case "DescribeInvocations":
				describeAttempts++
				writeInvocationDescribe(w, "t-mock", []string{"i-a"}, "/root")
			default:
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			}
		})
		invocation := resourceEcsInvocation()
		invocation.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(6 * time.Second)}
		d := invocation.Data(nil)
		if err := d.Set("command_id", "c-mock"); err != nil {
			t.Fatal(err)
		}
		if err := d.Set("instance_id", []interface{}{"i-a"}); err != nil {
			t.Fatal(err)
		}
		d.MarkNewResource()
		if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err != nil {
			t.Fatalf("create must poll immediately within the remaining budget after InvokeCommand succeeds: %v", err)
		}
		if describeAttempts == 0 {
			t.Fatal("DescribeInvocations must run at least once within the remaining create budget")
		}
	})

	t.Run("state wait does not receive a second full create budget", func(t *testing.T) {
		describeAttempts := 0
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form failed: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.FormValue("Action") {
			case "InvokeCommand":
				time.Sleep(5500 * time.Millisecond)
				fmt.Fprint(w, `{"RequestId":"mock","InvokeId":"t-mock"}`)
			case "DescribeInvocations":
				describeAttempts++
				time.Sleep(time.Second)
				writeInvocationDescribe(w, "t-mock", []string{"i-a"}, "/root")
			default:
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			}
		})
		invocation := resourceEcsInvocation()
		invocation.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(6 * time.Second)}
		d := invocation.Data(nil)
		if err := d.Set("command_id", "c-mock"); err != nil {
			t.Fatal(err)
		}
		if err := d.Set("instance_id", []interface{}{"i-a"}); err != nil {
			t.Fatal(err)
		}
		d.MarkNewResource()
		if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err == nil {
			t.Fatal("the remaining 500ms must not allow a one-second Describe; a second full create budget would incorrectly succeed")
		}
		if d.Id() != "t-mock" {
			t.Fatalf("accepted invocation identity = %q, want t-mock to remain in partial state", d.Id())
		}
		if describeAttempts != 1 {
			t.Fatalf("DescribeInvocations attempts = %d, want 1", describeAttempts)
		}
	})
}

func TestUnitEcsInvocationOperationIdentity(t *testing.T) {
	t.Run("independent identical creates use different tokens and invocation IDs", func(t *testing.T) {
		tokens, invokeIDs := make([]string, 0, 2), make([]string, 0, 2)
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form failed: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.FormValue("Action") {
			case "InvokeCommand":
				tokens = append(tokens, r.FormValue("ClientToken"))
				invokeID := fmt.Sprintf("t-%d", len(tokens))
				invokeIDs = append(invokeIDs, invokeID)
				fmt.Fprintf(w, `{"RequestId":"mock","InvokeId":%q}`, invokeID)
			case "DescribeInvocations":
				writeInvocationDescribe(w, invokeIDs[len(invokeIDs)-1], []string{"i-a"}, "/root")
			default:
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			}
		})
		for index := 0; index < 2; index++ {
			d := schema.TestResourceDataRaw(t, unitTestProviderResources()["alicloud_ecs_invocation"].Schema, map[string]interface{}{
				"command_id":  "c-mock",
				"instance_id": []interface{}{"i-a"},
			})
			d.MarkNewResource()
			if err := resourceEcsInvocationCreateWithContext(context.Background(), d, rawClient); err != nil {
				t.Fatalf("independent create %d failed: %v", index+1, err)
			}
		}
		assertOperationIdentitiesDiffer(t, tokens, invokeIDs)
	})

	t.Run("force replacement uses a fresh token and invocation ID", func(t *testing.T) {
		tokens, invokeIDs := make([]string, 0, 2), make([]string, 0, 2)
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form failed: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.FormValue("Action") {
			case "InvokeCommand":
				tokens = append(tokens, r.FormValue("ClientToken"))
				invokeID := fmt.Sprintf("t-%d", len(tokens))
				invokeIDs = append(invokeIDs, invokeID)
				fmt.Fprintf(w, `{"RequestId":"mock","InvokeId":%q}`, invokeID)
			case "DescribeInvocations":
				writeInvocationDescribe(w, invokeIDs[len(invokeIDs)-1], []string{"i-a"}, "/root")
			case "StopInvocation":
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			default:
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			}
		})
		invocation := resourceEcsInvocation()
		raw, config := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
			"command_id":  cty.StringVal("c-mock"),
			"instance_id": cty.ListVal([]cty.Value{cty.StringVal("i-a")}),
		})
		diff, err := invocation.Diff(context.Background(), nil, config, nil)
		if err != nil {
			t.Fatal(err)
		}
		diff.RawConfig = raw
		state, diags := invocation.Apply(context.Background(), nil, diff, rawClient)
		if diags.HasError() {
			t.Fatalf("initial create failed: %+v", diags)
		}
		_, changedConfig := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
			"command_id":  cty.StringVal("c-other"),
			"instance_id": cty.ListVal([]cty.Value{cty.StringVal("i-a")}),
		})
		replacementDiff, err := invocation.Diff(context.Background(), state, changedConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if replacementDiff == nil || !replacementDiff.RequiresNew() {
			t.Fatal("changed command must require replacement")
		}
		replacementDiff.RawConfig = changedConfig.CtyValue
		if _, diags := invocation.Apply(context.Background(), state, replacementDiff, rawClient); diags.HasError() {
			t.Fatalf("replacement create failed: %+v", diags)
		}
		assertOperationIdentitiesDiffer(t, tokens, invokeIDs)
	})

	t.Run("destroy and recreate uses a fresh token and invocation ID", func(t *testing.T) {
		tokens, invokeIDs := make([]string, 0, 2), make([]string, 0, 2)
		rawClient := newInvocationUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form failed: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.FormValue("Action") {
			case "InvokeCommand":
				tokens = append(tokens, r.FormValue("ClientToken"))
				invokeID := fmt.Sprintf("t-%d", len(tokens))
				invokeIDs = append(invokeIDs, invokeID)
				fmt.Fprintf(w, `{"RequestId":"mock","InvokeId":%q}`, invokeID)
			case "DescribeInvocations":
				writeInvocationDescribe(w, invokeIDs[len(invokeIDs)-1], []string{"i-a"}, "/root")
			case "StopInvocation":
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			default:
				fmt.Fprint(w, `{"RequestId":"mock"}`)
			}
		})
		invocation := resourceEcsInvocation()
		raw, config := invocationUnitTestRawConfig(invocation, map[string]cty.Value{
			"command_id":  cty.StringVal("c-mock"),
			"instance_id": cty.ListVal([]cty.Value{cty.StringVal("i-a")}),
		})
		diff, err := invocation.Diff(context.Background(), nil, config, nil)
		if err != nil {
			t.Fatal(err)
		}
		diff.RawConfig = raw
		state, diags := invocation.Apply(context.Background(), nil, diff, rawClient)
		if diags.HasError() {
			t.Fatalf("initial create failed: %+v", diags)
		}
		if _, diags := invocation.Apply(context.Background(), state, &sdktf.InstanceDiff{Destroy: true}, rawClient); diags.HasError() {
			t.Fatalf("destroy failed: %+v", diags)
		}
		recreateDiff, err := invocation.Diff(context.Background(), nil, config, nil)
		if err != nil {
			t.Fatal(err)
		}
		recreateDiff.RawConfig = raw
		if _, diags := invocation.Apply(context.Background(), nil, recreateDiff, rawClient); diags.HasError() {
			t.Fatalf("recreate failed: %+v", diags)
		}
		assertOperationIdentitiesDiffer(t, tokens, invokeIDs)
	})
}

func assertOperationIdentitiesDiffer(t *testing.T, tokens, invokeIDs []string) {
	t.Helper()
	if len(tokens) != 2 || len(invokeIDs) != 2 {
		t.Fatalf("operation count = %d/%d, want two InvokeCommand calls", len(tokens), len(invokeIDs))
	}
	if tokens[0] == "" || tokens[1] == "" || tokens[0] == tokens[1] {
		t.Fatalf("operation tokens must be non-empty and different: %v", tokens)
	}
	if invokeIDs[0] == "" || invokeIDs[1] == "" || invokeIDs[0] == invokeIDs[1] {
		t.Fatalf("operation invocation IDs must be non-empty and different: %v", invokeIDs)
	}
}

func newInvocationUnitTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")

	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	config := config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	rawClient, err := tfclient.NewClient(&config)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ecs", strings.TrimPrefix(server.URL, "http://"))
	return rawClient
}

func invocationDescribeHandler(t *testing.T, invokeId string, instanceIds []string, workingDir string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form failed: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("Action") != "DescribeInvocations" {
			fmt.Fprint(w, `{"RequestId":"mock"}`)
			return
		}
		writeInvocationDescribe(w, invokeId, instanceIds, workingDir)
	}
}

func writeInvocationDescribe(w http.ResponseWriter, invokeId string, instanceIds []string, workingDir string) {
	instances := make([]string, 0, len(instanceIds))
	for _, instanceId := range instanceIds {
		instances = append(instances, fmt.Sprintf(`{"InstanceId":%q,"InvocationStatus":"Success"}`, instanceId))
	}
	fmt.Fprintf(w, `{"RequestId":"mock","Invocations":{"Invocation":[{"InvokeId":%q,"InvocationStatus":"Success","Parameters":"{}","RepeatMode":"Once","Timed":false,"Username":"root","CommandId":"c-mock","WorkingDir":%q,"InvokeInstances":{"InvokeInstance":[%s]}}]}}`, invokeId, workingDir, strings.Join(instances, ","))
}

func invocationUnitTestRawConfig(r *schema.Resource, values map[string]cty.Value) (cty.Value, *sdktf.ResourceConfig) {
	block := r.CoreConfigSchema()
	attributes := map[string]cty.Value{}
	for name, attributeType := range block.ImpliedType().AttributeTypes() {
		attributes[name] = cty.NullVal(attributeType)
	}
	for name, value := range values {
		attributes[name] = value
	}
	raw := cty.ObjectVal(attributes)
	config := sdktf.NewResourceConfigShimmed(raw, block)
	config.CtyValue = raw
	return raw, config
}

func firstValue(values map[string][]string, key string) string {
	if items := values[key]; len(items) > 0 {
		return items[0]
	}
	return ""
}
