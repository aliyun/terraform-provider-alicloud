package nas

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func patchNasDataFlowRpcPostWithContext(fn func() (map[string]interface{}, error)) *gomonkey.Patches {
	return gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			return fn()
		})
}

func TestUnitAlicloudNASDataFlow(t *testing.T) {
	p := unitTestProviderResources
	d, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"fset_id":              "fset_id",
		"description":          "description",
		"throughput":           600,
		"source_storage":       "source_storage",
		"source_security_type": "source_security_type",
		"file_system_id":       "file_system_id",
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := nasTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"DataFlowInfo": map[string]interface{}{
			"DataFlow": []interface{}{
				map[string]interface{}{
					"DataFlowId":   "MockDataFlowId",
					"Status":       "Running",
					"FileSystemId": "file_system_id",
					"Throughput":   600,
					"FsetId":       "fset_id",
				},
			},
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
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_nas_data_flow", "file_system_id:MockDataFlowId"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["DataFlowId"] = "MockDataFlowId"
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"UpdateStatusNormal": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"DataFlowInfo": map[string]interface{}{
					"DataFlow": []interface{}{
						map[string]interface{}{
							"DataFlowId":   "MockDataFlowId",
							"Status":       "Stopped",
							"FileSystemId": "file_system_id",
							"Throughput":   600,
							"FsetId":       "fset_id",
						},
					},
				},
			}
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudNasDataFlowCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		err := resourceAlicloudNasDataFlowCreate(d, rawClient)
		patches.Reset()
		readPatch.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return responseMock["CreateNormal"]("")
		})
		readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		err := resourceAlicloudNasDataFlowCreate(dCreate, rawClient)
		patches.Reset()
		readPatch.Reset()
		assert.Nil(t, err)
	})
	t.Run("CreateRetryableError", func(t *testing.T) {
		noRetryFlag := true
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		err := resourceAlicloudNasDataFlowCreate(d, rawClient)
		patches.Reset()
		readPatch.Reset()
		assert.NotNil(t, err)
	})

	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceAlicloudNasDataFlowUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateParseResourceIdAbnormal", func(t *testing.T) {
		d.SetId("file_system_id")
		err := resourceAlicloudNasDataFlowUpdate(d, rawClient)
		assert.NotNil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("file_system_id:MockDataFlowId")

	t.Run("UpdateModifyNasDataFlowAttributeAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description", "throughput"} {
			switch p["alicloud_nas_data_flow"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		err := resourceAlicloudNasDataFlowUpdate(resourceData1, rawClient)
		patches.Reset()
		readPatch.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateModifyNasDataFlowAttributeNoRetryErrorAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description", "throughput"} {
			switch p["alicloud_nas_data_flow"].Schema[key].Type {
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
		resourceData, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, diff)
		resourceData.SetId(d.Id())
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribe := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "DescribeNasDataFlowWithContext", func(*NasService, context.Context, string) (map[string]interface{}, error) {
			return responseMock["NoRetryError"]("NoRetryError")
		})
		err := resourceAlicloudNasDataFlowUpdate(resourceData, rawClient)
		patches.Reset()
		patcheDescribe.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateModifyNasDataFlowAttributeNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description", "throughput"} {
			switch p["alicloud_nas_data_flow"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		err := resourceAlicloudNasDataFlowUpdate(resourceData1, rawClient)
		patches.Reset()
		readPatch.Reset()
		assert.Nil(t, err)
	})
	t.Run("UpdateModifyNasDataFlowStatusStoppedAttributeAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		diff.Attributes["status"] = &terraform.ResourceAttrDiff{Old: "Running", New: "Stopped"}
		diff.Attributes["dry_run"] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(true), New: strconv.FormatBool(false)}
		resourceData1, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patchDescribeNasDataFlow := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "DescribeNasDataFlowWithContext", func(*NasService, context.Context, string) (map[string]interface{}, error) {
			object := map[string]interface{}{
				"DataFlowId":   "MockDataFlowId",
				"Status":       "Running",
				"FileSystemId": "file_system_id",
				"Throughput":   600,
				"FsetId":       "fset_id",
			}
			return object, nil
		})
		err := resourceAlicloudNasDataFlowUpdate(resourceData1, rawClient)
		patches.Reset()
		patchDescribeNasDataFlow.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateModifyNasDataFlowStatusRunningAttributeAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		diff.Attributes["status"] = &terraform.ResourceAttrDiff{Old: "Stopped", New: "Running"}
		diff.Attributes["dry_run"] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(true), New: strconv.FormatBool(false)}

		resourceData1, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		patchDescribeNasDataFlow := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "DescribeNasDataFlowWithContext", func(*NasService, context.Context, string) (map[string]interface{}, error) {
			object := map[string]interface{}{
				"DataFlowId":   "MockDataFlowId",
				"Status":       "Stopped",
				"FileSystemId": "file_system_id",
				"Throughput":   600,
				"FsetId":       "fset_id",
			}
			return object, nil
		})
		err := resourceAlicloudNasDataFlowUpdate(resourceData1, rawClient)
		patches.Reset()
		patchDescribeNasDataFlow.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateModifyNasDataFlowStatusStoppedAttributeNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		diff.Attributes["status"] = &terraform.ResourceAttrDiff{Old: "Running", New: "Stopped"}
		resourceData1, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		patchDescribeNasDataFlow := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "NasDataFlowStateRefreshFuncWithContext", func(*NasService, context.Context, string, []string) retry.StateRefreshFunc {
			return func() (interface{}, string, error) {
				object := map[string]interface{}{
					"DataFlowId":   "MockDataFlowId",
					"Status":       "Stopped",
					"FileSystemId": "file_system_id",
					"Throughput":   600,
					"FsetId":       "fset_id",
				}
				return object, "Stopped", nil
			}
		})
		err := resourceAlicloudNasDataFlowUpdate(resourceData1, rawClient)
		patches.Reset()
		readPatch.Reset()
		patchDescribeNasDataFlow.Reset()
		assert.Nil(t, err)
	})
	t.Run("UpdateModifyNasDataFlowStatusRunningAttributeNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		diff.Attributes["status"] = &terraform.ResourceAttrDiff{Old: "Stopped", New: "Running"}
		resourceData1, _ := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return responseMock["UpdateNormal"]("")
		})
		readPatch := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["UpdateStatusNormal"]("")
		})
		patchDescribeNasDataFlow := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "NasDataFlowStateRefreshFuncWithContext", func(*NasService, context.Context, string, []string) retry.StateRefreshFunc {
			return func() (interface{}, string, error) {
				object := map[string]interface{}{
					"DataFlowId":   "MockDataFlowId",
					"Status":       "Running",
					"FileSystemId": "file_system_id",
					"Throughput":   600,
					"FsetId":       "fset_id",
				}
				return object, "Running", nil
			}
		})
		err := resourceAlicloudNasDataFlowUpdate(resourceData1, rawClient)
		patches.Reset()
		readPatch.Reset()
		patchDescribeNasDataFlow.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudNasDataFlowDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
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
		err := resourceAlicloudNasDataFlowDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			return responseMock["DeleteNormal"]("")
		})
		patchDescribeNasDataFlow := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "DescribeNasDataFlowWithContext", func(*NasService, context.Context, string) (map[string]interface{}, error) {
			return responseMock["NoRetryError"]("NoRetryError")
		})
		err := resourceAlicloudNasDataFlowDelete(d, rawClient)
		patches.Reset()
		patchDescribeNasDataFlow.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		noRetryFlag := true
		patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
			if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAlicloudNasDataFlowDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadDescribeVpcNasDataFlowNotFound", func(t *testing.T) {
		calls := 0
		patchRequest := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{Code: helper.String("InvalidFileSystem.NotFound"), Message: helper.String("not found"), StatusCode: tea.Int(404)}
		})
		err := resourceAlicloudNasDataFlowRead(d, rawClient)
		patchRequest.Reset()
		assert.Nil(t, err)
		assert.Equal(t, 1, calls)
		assert.Empty(t, d.Id())
	})
	t.Run("ReadDescribeNasDataFlowAbnormal", func(t *testing.T) {
		d.SetId("cpfs-1:df-1")
		calls := 0
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{Code: helper.String("OperationDenied.DataFlowNotSupported"), Message: helper.String("not supported"), StatusCode: tea.Int(403)}
		})
		err := resourceAlicloudNasDataFlowRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
		assert.Equal(t, 1, calls)
		assert.Equal(t, "cpfs-1:df-1", d.Id())
	})
}

func TestUnitAlicloudNASDataFlowDryRunGuard(t *testing.T) {
	d, err := schema.InternalMap(unitTestProviderResources["alicloud_nas_data_flow"].Schema).Data(nil, nil)
	assert.Nil(t, err)
	assert.Nil(t, rejectNasDataFlowDryRun(d))

	assert.Nil(t, d.Set("dry_run", false))
	assert.Nil(t, rejectNasDataFlowDryRun(d))

	assert.Nil(t, d.Set("dry_run", true))
	assert.NotNil(t, rejectNasDataFlowDryRun(d))
}

func TestUnitAlicloudNASDataFlowRefreshPathErrors(t *testing.T) {
	notFound := &tea.SDKError{
		Code:       helper.String("InvalidRefreshPath.NotFound"),
		Data:       helper.String("InvalidRefreshPath.NotFound"),
		Message:    helper.String("The specified refresh path does not exist."),
		StatusCode: tea.Int(404),
	}
	alreadyExist := &tea.SDKError{
		Code:       helper.String("InvalidRefreshPath.AlreadyExist"),
		Data:       helper.String("InvalidRefreshPath.AlreadyExist"),
		Message:    helper.String("The refresh path already exists."),
		StatusCode: tea.Int(404),
	}
	assert.True(t, errs.IsExpectedErrors(notFound, []string{"InvalidRefreshPath.NotFound"}))
	assert.False(t, errs.IsExpectedErrors(notFound, []string{"InvalidRefreshPath.AlreadyExist"}))
	assert.True(t, errs.IsExpectedErrors(alreadyExist, []string{"InvalidRefreshPath.AlreadyExist"}))
	assert.False(t, errs.IsExpectedErrors(alreadyExist, []string{"InvalidRefreshPath.NotFound"}))
}

func TestUnitAlicloudNASDataFlowRefreshPathsFromObject(t *testing.T) {
	object := map[string]interface{}{
		"AutoRefresh": map[string]interface{}{
			"AutoRefresh": []interface{}{
				map[string]interface{}{"RefreshPath": "/a/"},
				map[string]interface{}{"RefreshPath": ""},
				map[string]interface{}{"Other": "/b/"},
			},
		},
	}
	assert.Equal(t, []string{"/a/"}, nasDataFlowRefreshPathsFromObject(object))
	assert.Empty(t, nasDataFlowRefreshPathsFromObject(map[string]interface{}{}))
}

func TestUnitAlicloudNASDataFlowWaitFailStates(t *testing.T) {
	assert.Contains(t, nasDataFlowWaitFailStates, "Misconfigured")
}

func TestUnitAlicloudNASDataFlowWritePolicy(t *testing.T) {
	policy := nasDataFlowWritePolicy()
	assert.NotNil(t, policy.ExtraRetryable)
	for _, code := range []string{"OperationDenied.InvalidState", "OperationDenied.ConflictOperation"} {
		err := &tea.SDKError{
			Code:       helper.String(code),
			Message:    helper.String("transient state conflict"),
			StatusCode: tea.Int(403),
		}
		assert.True(t, policy.ExtraRetryable(err), code)
	}
	terminal := &tea.SDKError{
		Code:       helper.String("OperationDenied.DependencyViolation"),
		Message:    helper.String("dependency violation"),
		StatusCode: tea.Int(403),
	}
	assert.False(t, policy.ExtraRetryable(terminal))
}

func TestUnitAlicloudNASDataFlowPathValidators(t *testing.T) {
	_, errs := validateNasDataFlowDirectoryPath("/data/", "file_system_path")
	assert.Empty(t, errs)
	_, errs = validateNasDataFlowDirectoryPath("data/", "file_system_path")
	assert.NotEmpty(t, errs)
	_, errs = validateNasDataFlowDirectoryPath("/data", "file_system_path")
	assert.NotEmpty(t, errs)
	_, errs = validateNasDataFlowDirectoryPath("/"+strings.Repeat("中", 1021)+"/", "file_system_path")
	assert.Empty(t, errs)

	_, errs = validateNasDataFlowRefreshPath("/a/", "refresh_path")
	assert.Empty(t, errs)
	_, errs = validateNasDataFlowRefreshPath("a/", "refresh_path")
	assert.NotEmpty(t, errs)
	_, errs = validateNasDataFlowRefreshPath("/a", "refresh_path")
	assert.NotEmpty(t, errs)
	_, errs = validateNasDataFlowRefreshPath("/", "refresh_path")
	assert.Empty(t, errs)
	_, errs = validateNasDataFlowRefreshPath("/"+strings.Repeat("中", 1021)+"/", "refresh_path")
	assert.Empty(t, errs)
	_, errs = validateNasDataFlowRefreshPath("/"+strings.Repeat("中", 1022)+"/", "refresh_path")
	assert.NotEmpty(t, errs)
}

func TestUnitAlicloudNASDataFlowAutoRefreshOptions(t *testing.T) {
	elementType := cty.Object(map[string]cty.Type{"refresh_path": cty.String})
	build := func(policy cty.Value, interval int, dirs ...string) cty.Value {
		refreshPaths := make([]cty.Value, 0, len(dirs))
		for _, dir := range dirs {
			refreshPaths = append(refreshPaths, cty.ObjectVal(map[string]cty.Value{"refresh_path": cty.StringVal(dir)}))
		}
		refreshSet := cty.SetValEmpty(elementType)
		if len(refreshPaths) > 0 {
			refreshSet = cty.SetVal(refreshPaths)
		}
		return cty.ObjectVal(map[string]cty.Value{
			"auto_refresh_policy":   policy,
			"auto_refresh_interval": cty.NumberIntVal(int64(interval)),
			"auto_refresh":          refreshSet,
		})
	}
	omitted := func(policy string, interval int) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"auto_refresh_policy":   cty.StringVal(policy),
			"auto_refresh_interval": cty.NumberIntVal(int64(interval)),
			"auto_refresh":          cty.NullVal(cty.Set(elementType)),
		})
	}
	nullState := cty.NullVal(cty.EmptyObject)

	assert.NotNil(t, nasDataFlowValidateAutoRefreshOptions(build(cty.StringVal("ImportChanged"), 10), nullState))
	assert.NotNil(t, nasDataFlowValidateAutoRefreshOptions(build(cty.StringVal("None"), 30), nullState))
	assert.Nil(t, nasDataFlowValidateAutoRefreshOptions(build(cty.StringVal("None"), 10), nullState))
	assert.Nil(t, nasDataFlowValidateAutoRefreshOptions(build(cty.StringVal("ImportChanged"), 30, "/a/"), nullState))
	assert.Nil(t, nasDataFlowValidateAutoRefreshOptions(build(cty.UnknownVal(cty.String), 10), nullState), "unknown policy is deferred")
	assert.Nil(t, nasDataFlowValidateAutoRefreshOptions(build(cty.StringVal("None"), 30, "/a/"), nullState))

	// Omitted auto_refresh keeps the directories recorded in state.
	stateWithDirs := build(cty.StringVal("None"), 10, "/a/")
	assert.Nil(t, nasDataFlowValidateAutoRefreshOptions(omitted("ImportChanged", 5), stateWithDirs))
	assert.NotNil(t, nasDataFlowValidateAutoRefreshOptions(omitted("ImportChanged", 5), nullState))
	assert.Nil(t, nasDataFlowValidateAutoRefreshOptions(omitted("None", 10), nullState))
}

func TestUnitAlicloudNASDataFlowSchemaBounds(t *testing.T) {
	s := resourceAlicloudNasDataFlow().Schema
	assert.Equal(t, 10, s["auto_refresh"].MaxItems)
	assert.Equal(t, 5, nasDataFlowAutoRefreshApplyChunkSize)
	_, errs := s["auto_refresh_interval"].ValidateFunc(5, "auto_refresh_interval")
	assert.Empty(t, errs)
	_, errs = s["auto_refresh_interval"].ValidateFunc(4, "auto_refresh_interval")
	assert.NotEmpty(t, errs)

	refreshSchema := s["auto_refresh"].Elem.(*schema.Resource).Schema["refresh_path"]
	_, errs = refreshSchema.ValidateFunc("a/", "refresh_path")
	assert.NotEmpty(t, errs)
	_, errs = refreshSchema.ValidateFunc("/a/", "refresh_path")
	assert.Empty(t, errs)
}

func TestUnitAlicloudNASDataFlowModifyStoppedFlowWaitsForStable(t *testing.T) {
	p := unitTestProviderResources
	diff := terraform.NewInstanceDiff()
	diff.Attributes["description"] = &terraform.ResourceAttrDiff{Old: "old-description", New: "new-description"}
	resourceData, err := schema.InternalMap(p["alicloud_nas_data_flow"].Schema).Data(nil, diff)
	assert.Nil(t, err)
	resourceData.SetId("file_system_id:MockDataFlowId")

	rawClient := &tfclient.AliyunClient{}

	var actions []string
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			actions = append(actions, apiName)
			return map[string]interface{}{"RequestId": "mock"}, nil
		})
	describePatch := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "DescribeNasDataFlowWithContext", func(*NasService, context.Context, string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"DataFlowId":   "MockDataFlowId",
			"FileSystemId": "file_system_id",
			"FsetId":       "fset_id",
			"Status":       "Stopped",
			"Description":  "new-description",
			"Throughput":   600,
		}, nil
	})
	updateErr := resourceAlicloudNasDataFlowUpdate(resourceData, rawClient)
	patches.Reset()
	describePatch.Reset()
	assert.Nil(t, updateErr)
	assert.Equal(t, []string{"ModifyDataFlow"}, actions)
}

func TestUnitAlicloudNASDataFlowRejectsOptionsWithoutDirectories(t *testing.T) {
	resourceSchema := unitTestProviderResources["alicloud_nas_data_flow"].Schema

	// Create: non-default policy without any auto_refresh directory.
	createData, err := schema.InternalMap(resourceSchema).Data(nil, nil)
	assert.Nil(t, err)
	createData.MarkNewResource()
	for key, value := range map[string]interface{}{
		"fset_id":             "fset-0000000000000000",
		"throughput":          600,
		"source_storage":      "oss://example-bucket-example",
		"file_system_id":      "cpfs-0000000000000000",
		"auto_refresh_policy": "ImportChanged",
	} {
		assert.Nil(t, createData.Set(key, value))
	}
	createCalls := 0
	createPatch := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
		createCalls++
		return map[string]interface{}{"DataFlowId": "MockDataFlowId"}, nil
	})
	createErr := resourceAlicloudNasDataFlowCreate(createData, &tfclient.AliyunClient{})
	createPatch.Reset()
	assert.NotNil(t, createErr)
	assert.Contains(t, createErr.Error(), "auto_refresh_policy requires at least one auto_refresh directory")
	assert.Equal(t, 0, createCalls)

	// Update: non-default interval without any auto_refresh directory.
	diff := terraform.NewInstanceDiff()
	diff.Attributes["auto_refresh_interval"] = &terraform.ResourceAttrDiff{Old: "10", New: "30"}
	updateData, err := schema.InternalMap(resourceSchema).Data(nil, diff)
	assert.Nil(t, err)
	updateData.SetId("file_system_id:MockDataFlowId")
	updateCalls := 0
	updatePatch := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
		updateCalls++
		return map[string]interface{}{"RequestId": "mock"}, nil
	})
	updateErr := resourceAlicloudNasDataFlowUpdate(updateData, &tfclient.AliyunClient{})
	updatePatch.Reset()
	assert.NotNil(t, updateErr)
	assert.Contains(t, updateErr.Error(), "auto_refresh_interval requires at least one auto_refresh directory")
	assert.Equal(t, 0, updateCalls)
}

func nasDataFlowUnitTestRawConfig(r *schema.Resource, overrides map[string]cty.Value) cty.Value {
	block := r.CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range overrides {
		attrs[name] = value
	}
	return cty.ObjectVal(attrs)
}

func TestUnitAlicloudNASDataFlowCustomizeDiffUnknownPaths(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	block := r.CoreConfigSchema()
	baseOverrides := func() map[string]cty.Value {
		return map[string]cty.Value{
			"file_system_id":      cty.StringVal("bmcpfs-0000000000000000"),
			"source_storage":      cty.StringVal("oss://example-bucket-example"),
			"auto_refresh":        cty.SetValEmpty(cty.Object(map[string]cty.Type{"refresh_path": cty.String})),
			"file_system_path":    cty.UnknownVal(cty.String),
			"source_storage_path": cty.UnknownVal(cty.String),
		}
	}
	plan := func(overrides map[string]cty.Value) error {
		raw := nasDataFlowUnitTestRawConfig(r, overrides)
		state := &terraform.InstanceState{Attributes: map[string]string{}}
		state.RawConfig = raw
		cfg := terraform.NewResourceConfigShimmed(raw, block)
		_, err := r.Diff(context.Background(), state, cfg, nil)
		return err
	}

	// Unknown bmcpfs path values are deferred to apply instead of failing plan.
	assert.Nil(t, plan(baseOverrides()))

	// Missing literal bmcpfs paths are still rejected at plan time.
	missing := baseOverrides()
	missing["file_system_path"] = cty.NullVal(cty.String)
	missing["source_storage_path"] = cty.NullVal(cty.String)
	err := plan(missing)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "file_system_path is required when file_system_id is a CPFS for LINGJUN")
	}

	// A non-bmcpfs file system with an unknown path is allowed.
	nonBmcpfs := baseOverrides()
	nonBmcpfs["file_system_id"] = cty.StringVal("cpfs-0000000000000000")
	nonBmcpfs["file_system_path"] = cty.NullVal(cty.String)
	nonBmcpfs["fset_id"] = cty.StringVal("fset-0000000000000000")
	nonBmcpfs["throughput"] = cty.NumberIntVal(600)
	assert.Nil(t, plan(nonBmcpfs))

	missingCpfsFields := nonBmcpfs
	missingCpfsFields["fset_id"] = cty.NullVal(cty.String)
	missingCpfsFields["throughput"] = cty.NullVal(cty.Number)
	err = plan(missingCpfsFields)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "fset_id is required when file_system_id is a CPFS file system")
	}
	missingCpfsFields["fset_id"] = cty.StringVal("fset-0000000000000000")
	err = plan(missingCpfsFields)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "throughput is required when file_system_id is a CPFS file system")
	}
}

func TestUnitAlicloudNASDataFlowCreateBmcpfsPaths(t *testing.T) {
	resourceSchema := unitTestProviderResources["alicloud_nas_data_flow"].Schema
	buildData := func(attrs map[string]interface{}) *schema.ResourceData {
		d, err := schema.InternalMap(resourceSchema).Data(nil, nil)
		assert.Nil(t, err)
		d.MarkNewResource()
		for key, value := range attrs {
			assert.Nil(t, d.Set(key, value))
		}
		return d
	}
	rawClient := &tfclient.AliyunClient{}

	var createRequest map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, apiName string, _ map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			if apiName == "CreateDataFlow" {
				createRequest = body
				return map[string]interface{}{"DataFlowId": "MockDataFlowId"}, nil
			}
			return map[string]interface{}{"RequestId": "mock"}, nil
		})
	describePatch := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "DescribeNasDataFlowWithContext", func(*NasService, context.Context, string) (map[string]interface{}, error) {
		return map[string]interface{}{
			"DataFlowId":        "MockDataFlowId",
			"FileSystemId":      "bmcpfs-0000000000000000",
			"SourceStorage":     "oss://example-bucket-example",
			"SourceStoragePath": "/source/",
			"FileSystemPath":    "/data/",
			"Status":            "Running",
		}, nil
	})
	statePatch := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "NasDataFlowStateRefreshFuncWithContext", func(*NasService, context.Context, string, []string) retry.StateRefreshFunc {
		return func() (interface{}, string, error) {
			return map[string]interface{}{"DataFlowId": "MockDataFlowId", "Status": "Running"}, "Running", nil
		}
	})
	d := buildData(map[string]interface{}{
		"source_storage":      "oss://example-bucket-example",
		"file_system_id":      "bmcpfs-0000000000000000",
		"file_system_path":    "/data/",
		"source_storage_path": "/source/",
	})
	createErr := resourceAlicloudNasDataFlowCreate(d, rawClient)
	patches.Reset()
	describePatch.Reset()
	statePatch.Reset()
	assert.Nil(t, createErr)
	assert.Equal(t, "/source/", createRequest["SourceStoragePath"])
	assert.Equal(t, "/data/", createRequest["FileSystemPath"])
	assert.Equal(t, "/source/", d.Get("source_storage_path"))
	assert.Equal(t, "/data/", d.Get("file_system_path"))
	assert.NotContains(t, createRequest, "FsetId")
	assert.NotContains(t, createRequest, "Throughput")
	assert.Empty(t, d.Get("fset_id"))
	assert.Zero(t, d.Get("throughput"))

	// A bmcpfs data flow without the required source_storage_path fails before any request.
	missingData := buildData(map[string]interface{}{
		"source_storage":   "oss://example-bucket-example",
		"file_system_id":   "bmcpfs-0000000000000000",
		"file_system_path": "/data/",
	})
	createCalls := 0
	missingPatch := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
		createCalls++
		return map[string]interface{}{"DataFlowId": "MockDataFlowId"}, nil
	})
	missingErr := resourceAlicloudNasDataFlowCreate(missingData, rawClient)
	missingPatch.Reset()
	assert.NotNil(t, missingErr)
	assert.Contains(t, missingErr.Error(), "source_storage_path is required when file_system_id is a CPFS for LINGJUN")
	assert.Equal(t, 0, createCalls)

	missingCpfsThroughput := buildData(map[string]interface{}{
		"fset_id":        "fset-0000000000000000",
		"source_storage": "oss://example-bucket-example",
		"file_system_id": "cpfs-0000000000000000",
	})
	cpfsPatch := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
		createCalls++
		return map[string]interface{}{"DataFlowId": "MockDataFlowId"}, nil
	})
	cpfsErr := resourceAlicloudNasDataFlowCreate(missingCpfsThroughput, rawClient)
	cpfsPatch.Reset()
	assert.NotNil(t, cpfsErr)
	assert.Contains(t, cpfsErr.Error(), "throughput is required when file_system_id is a CPFS file system")
	assert.Equal(t, 0, createCalls)
}

func newNasDataFlowUnitTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	endpoints.Store("nas", endpoint)
	testClient, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientReadTimeout: 2000, ClientConnectTimeout: 2000,
	})
	if err != nil {
		t.Fatal(err)
	}
	return testClient
}

func TestUnitAlicloudNASDataFlowThroughputLifecycle(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	autoRefreshType := cty.Object(map[string]cty.Type{"refresh_path": cty.String})
	fileSystemID := "bmcpfs-0000000000000000"
	rawOverrides := func(throughput cty.Value, description string) map[string]cty.Value {
		return map[string]cty.Value{
			"file_system_id":        cty.StringVal(fileSystemID),
			"source_storage":        cty.StringVal("oss://example-bucket-example"),
			"file_system_path":      cty.StringVal("/data/"),
			"source_storage_path":   cty.StringVal("/source/"),
			"description":           cty.StringVal(description),
			"throughput":            throughput,
			"status":                cty.StringVal("Running"),
			"auto_refresh":          cty.SetValEmpty(autoRefreshType),
			"auto_refresh_policy":   cty.StringVal("None"),
			"auto_refresh_interval": cty.NumberIntVal(10),
		}
	}
	stateFor := func(throughput int, description string) *terraform.InstanceState {
		d, err := schema.InternalMap(r.Schema).Data(nil, nil)
		assert.Nil(t, err)
		d.SetId(fileSystemID + ":MockDataFlowId")
		for key, value := range map[string]interface{}{
			"file_system_id":        fileSystemID,
			"source_storage":        "oss://example-bucket-example",
			"file_system_path":      "/data/",
			"source_storage_path":   "/source/",
			"description":           description,
			"throughput":            throughput,
			"status":                "Running",
			"auto_refresh_policy":   "None",
			"auto_refresh_interval": 10,
		} {
			assert.Nil(t, d.Set(key, value))
		}
		return d.State()
	}

	type requestRecord struct {
		action string
		form   url.Values
	}
	var requests []requestRecord
	remoteThroughput := 600
	remoteDescription := "old-description"
	testClient := newNasDataFlowUnitTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch req.Form.Get("Action") {
		case "ModifyDataFlow":
			form := make(url.Values, len(req.Form))
			for key, values := range req.Form {
				form[key] = append([]string(nil), values...)
			}
			requests = append(requests, requestRecord{action: "ModifyDataFlow", form: form})
			if req.Form.Has("Description") {
				remoteDescription = req.Form.Get("Description")
			}
			if req.Form.Has("Throughput") {
				value, err := strconv.Atoi(req.Form.Get("Throughput"))
				if err != nil {
					t.Errorf("parse serialized Throughput: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				remoteThroughput = value
			}
			_, _ = w.Write([]byte(`{"RequestId":"mock"}`))
		case "DescribeDataFlows":
			_, _ = w.Write([]byte(fmt.Sprintf(`{"DataFlowInfo":{"DataFlow":[{"DataFlowId":"MockDataFlowId","FileSystemId":%q,"SourceStorage":"oss://example-bucket-example","SourceStoragePath":"/source/","FileSystemPath":"/data/","Description":%q,"Status":"Running","AutoRefreshPolicy":"None","AutoRefreshInterval":10}]}}`, fileSystemID, remoteDescription)))
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidAction","Message":"unexpected action"}`))
		}
	})

	applyAndRefresh := func(state *terraform.InstanceState, rawConfig, rawState cty.Value) *terraform.InstanceState {
		t.Helper()
		state.RawConfig = rawConfig
		state.RawState = rawState
		cfg := terraform.NewResourceConfigShimmed(rawConfig, r.CoreConfigSchema())
		diff, err := r.Diff(context.Background(), state, cfg, nil)
		assert.Nil(t, err)
		if diff == nil || diff.Empty() {
			refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), state, testClient)
			assert.False(t, diags.HasError(), fmt.Sprint(diags))
			return refreshed
		}
		diff.RawConfig = rawConfig
		applied, diags := r.Apply(context.Background(), state, diff, testClient)
		assert.False(t, diags.HasError(), fmt.Sprint(diags))
		if diags.HasError() {
			return applied
		}
		refreshed, diags := r.RefreshWithoutUpgrade(context.Background(), applied, testClient)
		assert.False(t, diags.HasError(), fmt.Sprint(diags))
		return refreshed
	}
	assertConverged := func(state *terraform.InstanceState, rawConfig, rawState cty.Value) {
		t.Helper()
		state.RawConfig = rawConfig
		state.RawState = rawState
		cfg := terraform.NewResourceConfigShimmed(rawConfig, r.CoreConfigSchema())
		diff, err := r.Diff(context.Background(), state, cfg, nil)
		assert.Nil(t, err)
		assert.True(t, diff == nil || diff.Empty(), "expected an empty whole-resource plan, got %#v", diff)
	}
	assertStateThroughput := func(state *terraform.InstanceState, expected string) {
		t.Helper()
		assert.Equal(t, expected, state.Attributes["throughput"])
	}

	rawA := nasDataFlowUnitTestRawConfig(r, rawOverrides(cty.NumberIntVal(600), "old-description"))
	stateA := stateFor(600, "old-description")
	rawRemoved := nasDataFlowUnitTestRawConfig(r, rawOverrides(cty.NullVal(cty.Number), "old-description"))
	removedState := applyAndRefresh(stateA, rawRemoved, rawA)
	assert.Equal(t, 600, remoteThroughput)
	assertStateThroughput(removedState, "600")
	assert.Empty(t, requests)
	assertConverged(removedState, rawRemoved, rawA)

	rawUnrelated := nasDataFlowUnitTestRawConfig(r, rawOverrides(cty.NullVal(cty.Number), "new-description"))
	unrelatedState := applyAndRefresh(removedState, rawUnrelated, rawA)
	rawAfterUnrelated := nasDataFlowUnitTestRawConfig(r, rawOverrides(cty.NumberIntVal(600), "new-description"))
	assert.Equal(t, 600, remoteThroughput)
	assert.Equal(t, "new-description", remoteDescription)
	assertStateThroughput(unrelatedState, "600")
	assertConverged(unrelatedState, rawUnrelated, rawAfterUnrelated)

	rawB := nasDataFlowUnitTestRawConfig(r, rawOverrides(cty.NumberIntVal(1200), "new-description"))
	updatedState := applyAndRefresh(unrelatedState, rawB, rawAfterUnrelated)
	assert.Equal(t, 1200, remoteThroughput)
	assertStateThroughput(updatedState, "1200")
	assertConverged(updatedState, rawB, rawB)

	if assert.Len(t, requests, 2) {
		assert.Equal(t, "new-description", requests[0].form.Get("Description"))
		assert.False(t, requests[0].form.Has("Throughput"), "unrelated update after removal must omit Throughput")
		assert.Equal(t, "1200", requests[1].form.Get("Throughput"))
	}
}

func TestUnitAlicloudNASDataFlowRejectsResolvedCpfsThroughputUpdate(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	autoRefreshType := cty.Object(map[string]cty.Type{"refresh_path": cty.String})
	fileSystemID := "cpfs-0000000000000000"
	rawOverrides := func(throughput cty.Value) map[string]cty.Value {
		return map[string]cty.Value{
			"file_system_id":        cty.StringVal(fileSystemID),
			"fset_id":               cty.StringVal("fset-0000000000000000"),
			"source_storage":        cty.StringVal("oss://example-bucket-example"),
			"description":           cty.StringVal("new-description"),
			"throughput":            throughput,
			"status":                cty.StringVal("Running"),
			"auto_refresh":          cty.SetValEmpty(autoRefreshType),
			"auto_refresh_policy":   cty.StringVal("None"),
			"auto_refresh_interval": cty.NumberIntVal(10),
		}
	}
	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.Nil(t, err)
	d.SetId(fileSystemID + ":MockDataFlowId")
	for key, value := range map[string]interface{}{
		"file_system_id":        fileSystemID,
		"fset_id":               "fset-0000000000000000",
		"source_storage":        "oss://example-bucket-example",
		"description":           "old-description",
		"throughput":            600,
		"status":                "Running",
		"auto_refresh_policy":   "None",
		"auto_refresh_interval": 10,
	} {
		assert.Nil(t, d.Set(key, value))
	}
	state := d.State()
	rawState := nasDataFlowUnitTestRawConfig(r, rawOverrides(cty.NumberIntVal(600)))
	rawPlan := nasDataFlowUnitTestRawConfig(r, rawOverrides(cty.UnknownVal(cty.Number)))
	state.RawState = rawState
	state.RawConfig = rawPlan
	planConfig := terraform.NewResourceConfigShimmed(rawPlan, r.CoreConfigSchema())
	_, err = r.Diff(context.Background(), state, planConfig, nil)
	assert.Nil(t, err, "unknown CPFS throughput must defer plan validation")

	requestCount := 0
	testClient := newNasDataFlowUnitTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		requestCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"Code":"UnexpectedRequest","Message":"resolved validation must run before cloud writes"}`))
	})
	for _, tc := range []struct {
		name       string
		throughput cty.Value
	}{
		{"resolved null", cty.NullVal(cty.Number)},
		{"resolved zero", cty.NumberIntVal(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolvedRaw := nasDataFlowUnitTestRawConfig(r, rawOverrides(tc.throughput))
			diff := terraform.NewInstanceDiff()
			diff.Attributes["description"] = &terraform.ResourceAttrDiff{Old: "old-description", New: "new-description"}
			diff.Attributes["throughput"] = &terraform.ResourceAttrDiff{Old: "600", New: "0"}
			diff.RawConfig = resolvedRaw
			_, diags := r.Apply(context.Background(), state, diff, testClient)
			assert.True(t, diags.HasError())
			assert.Contains(t, fmt.Sprint(diags), "throughput is required when file_system_id is a CPFS file system")
		})
	}
	assert.Zero(t, requestCount, "resolved CPFS validation must run before any cloud request")
}

func TestUnitAlicloudNASDataFlowDescribePaginationAndGuards(t *testing.T) {
	service := &NasService{client: &tfclient.AliyunClient{}}

	t.Run("target on second page", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				if _, ok := request["NextToken"]; !ok {
					return map[string]interface{}{
						"DataFlowInfo": map[string]interface{}{
							"DataFlow": []interface{}{map[string]interface{}{"DataFlowId": "other"}},
						},
						"NextToken": "page-2",
					}, nil
				}
				return map[string]interface{}{
					"DataFlowInfo": map[string]interface{}{
						"DataFlow": []interface{}{map[string]interface{}{"DataFlowId": "target"}},
					},
				}, nil
			})
		object, err := service.DescribeNasDataFlow("cpfs-1:target")
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "target", object["DataFlowId"])
		assert.Equal(t, 2, calls)
	})

	t.Run("not found without next token", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{}, nil
			})
		_, err := service.DescribeNasDataFlow("cpfs-1:missing")
		patches.Reset()
		assert.NotNil(t, err)
		assert.True(t, errs.NotFoundError(err))
	})

	t.Run("repeated next token", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{
					"DataFlowInfo": map[string]interface{}{
						"DataFlow": []interface{}{map[string]interface{}{"DataFlowId": "other"}},
					},
					"NextToken": "same-token",
				}, nil
			})
		_, err := service.DescribeNasDataFlow("cpfs-1:target")
		patches.Reset()
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "repeated NextToken")
	})

	t.Run("unexpected data flow info type", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{"DataFlowInfo": "unexpected"}, nil
			})
		_, err := service.DescribeNasDataFlow("cpfs-1:target")
		patches.Reset()
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "unexpected DataFlowInfo type")
	})

	t.Run("data flow missing without next token", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{"DataFlowInfo": map[string]interface{}{}}, nil
			})
		_, err := service.DescribeNasDataFlow("cpfs-1:missing")
		patches.Reset()
		assert.NotNil(t, err)
		assert.True(t, errs.NotFoundError(err))
	})

	t.Run("missing data flow info with next token continues", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				if _, ok := request["NextToken"]; !ok {
					return map[string]interface{}{"NextToken": "page-2"}, nil
				}
				return map[string]interface{}{
					"DataFlowInfo": map[string]interface{}{
						"DataFlow": []interface{}{map[string]interface{}{"DataFlowId": "target"}},
					},
				}, nil
			})
		object, err := service.DescribeNasDataFlow("cpfs-1:target")
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "target", object["DataFlowId"])
		assert.Equal(t, 2, calls)
	})

	t.Run("missing data flow with next token continues", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				if _, ok := request["NextToken"]; !ok {
					return map[string]interface{}{"DataFlowInfo": map[string]interface{}{}, "NextToken": "page-2"}, nil
				}
				return map[string]interface{}{
					"DataFlowInfo": map[string]interface{}{
						"DataFlow": []interface{}{map[string]interface{}{"DataFlowId": "target"}},
					},
				}, nil
			})
		object, err := service.DescribeNasDataFlow("cpfs-1:target")
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "target", object["DataFlowId"])
		assert.Equal(t, 2, calls)
	})

	t.Run("target absent on last page", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{
					"DataFlowInfo": map[string]interface{}{
						"DataFlow": []interface{}{map[string]interface{}{"DataFlowId": "other"}},
					},
				}, nil
			})
		_, err := service.DescribeNasDataFlow("cpfs-1:target")
		patches.Reset()
		assert.NotNil(t, err)
		assert.True(t, errs.NotFoundError(err))
	})

	t.Run("data flow not a list", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{"DataFlowInfo": map[string]interface{}{"DataFlow": "bad"}}, nil
			})
		_, err := service.DescribeNasDataFlow("cpfs-1:target")
		patches.Reset()
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "unexpected DataFlow type")
	})

	t.Run("data flow element not an object", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				return map[string]interface{}{"DataFlowInfo": map[string]interface{}{"DataFlow": []interface{}{"bad"}}}, nil
			})
		_, err := service.DescribeNasDataFlow("cpfs-1:target")
		patches.Reset()
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "unexpected DataFlow item type")
	})
}

func TestUnitAlicloudNASDataFlowDescribeContextCancellation(t *testing.T) {
	service := &NasService{client: &tfclient.AliyunClient{}}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, ctx context.Context, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
			calls++
			if calls == 1 {
				return map[string]interface{}{"NextToken": "next", "DataFlowInfo": map[string]interface{}{"DataFlow": []interface{}{}}}, nil
			}
			<-ctx.Done()
			return nil, ctx.Err()
		})
	_, err := service.DescribeNasDataFlowWithContext(ctx, "cpfs-1:target")
	patches.Reset()
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "context deadline exceeded")
	assert.Equal(t, 2, calls)
}

func TestUnitAlicloudNASDataFlowAutoRefreshChanges(t *testing.T) {
	removed, added := nasDataFlowAutoRefreshChanges([]string{"/a/", "/b/"}, []string{"/b/", "/c/"})
	assert.Equal(t, []string{"/a/"}, removed)
	assert.Equal(t, []string{"/c/"}, added)
	removed, added = nasDataFlowAutoRefreshChanges([]string{"/a/"}, []string{})
	assert.Equal(t, []string{"/a/"}, removed)
	assert.Empty(t, added)
}

func TestUnitAlicloudNASDataFlowApplyChunks(t *testing.T) {
	paths := []string{"/1/", "/2/", "/3/", "/4/", "/5/", "/6/"}
	chunks := nasDataFlowApplyChunks(paths)
	assert.Len(t, chunks, 2)
	assert.Equal(t, []string{"/1/", "/2/", "/3/", "/4/", "/5/"}, chunks[0])
	assert.Equal(t, []string{"/6/"}, chunks[1])
	assert.Len(t, nasDataFlowApplyChunks([]string{"/1/", "/2/", "/3/", "/4/", "/5/"}), 1)
	assert.Empty(t, nasDataFlowApplyChunks(nil))
}

func TestUnitAlicloudNASDataFlowStatusPlan(t *testing.T) {
	cases := []struct {
		name       string
		current    string
		target     string
		needsApply bool
		start      bool
		restore    bool
	}{
		{"stopped change without status", "Stopped", "", true, true, true},
		{"stopped change targeting stopped", "Stopped", "Stopped", true, true, true},
		{"stopped change targeting running", "Stopped", "Running", true, true, false},
		{"running change", "Running", "", true, false, false},
		{"running change targeting stopped", "Running", "Stopped", true, false, false},
		{"stopped status running only", "Stopped", "Running", false, true, false},
		{"stopped status stopped only", "Stopped", "Stopped", false, false, false},
		{"stopped no change", "Stopped", "", false, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start, restore := nasDataFlowStatusPlan(c.current, c.target, c.needsApply)
			assert.Equal(t, c.start, start)
			assert.Equal(t, c.restore, restore)
		})
	}
}

func TestUnitAlicloudNASDataFlowValidateOptionsApplyRawConfig(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	build := func(overrides map[string]cty.Value) *schema.ResourceData {
		diff := terraform.NewInstanceDiff()
		diff.RawConfig = nasDataFlowUnitTestRawConfig(r, overrides)
		d, err := schema.InternalMap(r.Schema).Data(nil, diff)
		assert.Nil(t, err)
		d.SetId("cpfs-1:df-1")
		return d
	}
	base := func() map[string]cty.Value {
		return map[string]cty.Value{
			"file_system_id":        cty.StringVal("cpfs-1"),
			"fset_id":               cty.StringVal("fset-1"),
			"source_storage":        cty.StringVal("oss://bucket"),
			"throughput":            cty.NumberIntVal(600),
			"auto_refresh":          cty.SetValEmpty(cty.Object(map[string]cty.Type{"refresh_path": cty.String})),
			"auto_refresh_policy":   cty.NullVal(cty.String),
			"auto_refresh_interval": cty.NullVal(cty.Number),
		}
	}

	// Omitted options without directories are accepted.
	assert.Nil(t, nasDataFlowValidateAutoRefreshOptionsApply(build(base()), 0))

	// Explicit default values without directories are accepted.
	defaults := base()
	defaults["auto_refresh_policy"] = cty.StringVal("None")
	defaults["auto_refresh_interval"] = cty.NumberIntVal(10)
	assert.Nil(t, nasDataFlowValidateAutoRefreshOptionsApply(build(defaults), 0))

	// A non-default policy without directories is rejected at apply time even
	// when it was unknown at plan time.
	policy := base()
	policy["auto_refresh_policy"] = cty.StringVal("ImportChanged")
	err := nasDataFlowValidateAutoRefreshOptionsApply(build(policy), 0)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "auto_refresh_policy requires at least one auto_refresh directory")
	}

	// A non-default interval without directories is rejected at apply time.
	interval := base()
	interval["auto_refresh_interval"] = cty.NumberIntVal(30)
	err = nasDataFlowValidateAutoRefreshOptionsApply(build(interval), 0)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "auto_refresh_interval requires at least one auto_refresh directory")
	}
}

func TestUnitAlicloudNASDataFlowValidateResolvedPaths(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	diff := terraform.NewInstanceDiff()
	diff.RawConfig = nasDataFlowUnitTestRawConfig(r, map[string]cty.Value{
		"file_system_id": cty.StringVal("cpfs-1"),
		"fset_id":        cty.StringVal("fset-1"),
		"source_storage": cty.StringVal("oss://bucket"),
		"throughput":     cty.NumberIntVal(600),
		"auto_refresh": cty.SetVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
			"refresh_path": cty.StringVal(""),
		})}),
	})
	d, err := schema.InternalMap(r.Schema).Data(nil, diff)
	assert.Nil(t, err)
	err = nasDataFlowValidateResolvedAutoRefreshPaths(d)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "auto_refresh.refresh_path must be set for each auto_refresh block")
	}
}

func TestUnitAlicloudNASDataFlowCustomizeDiffPlansDefaultsWhenDirectoriesRemoved(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	block := r.CoreConfigSchema()
	elementType := cty.Object(map[string]cty.Type{"refresh_path": cty.String})
	baseOverrides := func() map[string]cty.Value {
		return map[string]cty.Value{
			"file_system_id": cty.StringVal("cpfs-1"),
			"fset_id":        cty.StringVal("fset-1"),
			"source_storage": cty.StringVal("oss://bucket"),
			"throughput":     cty.NumberIntVal(600),
		}
	}
	stateOverrides := baseOverrides()
	stateOverrides["auto_refresh"] = cty.SetVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"refresh_path": cty.StringVal("/a/")})})
	stateOverrides["auto_refresh_policy"] = cty.StringVal("ImportChanged")
	stateOverrides["auto_refresh_interval"] = cty.NumberIntVal(5)
	stateVal := nasDataFlowUnitTestRawConfig(r, stateOverrides)

	configOverrides := baseOverrides()
	configOverrides["auto_refresh"] = cty.SetValEmpty(elementType)
	configVal := nasDataFlowUnitTestRawConfig(r, configOverrides)

	state := &terraform.InstanceState{ID: "cpfs-1:df-1", Attributes: map[string]string{}}
	state.RawConfig = configVal
	state.RawState = stateVal
	cfg := terraform.NewResourceConfigShimmed(configVal, block)
	diff, err := r.Diff(context.Background(), state, cfg, nil)
	assert.Nil(t, err)
	if diff == nil {
		t.Fatal("expected a diff")
		return
	}
	if attr := diff.Attributes["auto_refresh_policy"]; assert.NotNil(t, attr) {
		assert.Equal(t, "None", attr.New)
	}
	if attr := diff.Attributes["auto_refresh_interval"]; assert.NotNil(t, attr) {
		assert.Equal(t, "10", attr.New)
	}
}

func TestUnitAlicloudNASDataFlowValidateOptionsApplyInheritedValues(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	diff := terraform.NewInstanceDiff()
	diff.Attributes["auto_refresh_policy"] = &terraform.ResourceAttrDiff{Old: "ImportChanged", New: "ImportChanged"}
	diff.Attributes["auto_refresh_interval"] = &terraform.ResourceAttrDiff{Old: "5", New: "5"}
	diff.RawConfig = nasDataFlowUnitTestRawConfig(r, map[string]cty.Value{
		"file_system_id":        cty.StringVal("cpfs-1"),
		"fset_id":               cty.StringVal("fset-1"),
		"source_storage":        cty.StringVal("oss://bucket"),
		"throughput":            cty.NumberIntVal(600),
		"auto_refresh":          cty.SetValEmpty(cty.Object(map[string]cty.Type{"refresh_path": cty.String})),
		"auto_refresh_policy":   cty.NullVal(cty.String),
		"auto_refresh_interval": cty.NullVal(cty.Number),
	})
	d, err := schema.InternalMap(r.Schema).Data(nil, diff)
	assert.Nil(t, err)
	d.SetId("cpfs-1:df-1")
	err = nasDataFlowValidateAutoRefreshOptionsApply(d, 0)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "auto_refresh_policy")
		assert.Contains(t, err.Error(), "auto_refresh_interval")
	}
}

func TestUnitAlicloudNASDataFlowValidateResolvedPathsFallback(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	d, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.Nil(t, err)
	assert.Nil(t, d.Set("auto_refresh", []interface{}{
		map[string]interface{}{"refresh_path": ""},
	}))
	err = nasDataFlowValidateResolvedAutoRefreshPaths(d)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "auto_refresh.refresh_path must be set for each auto_refresh block")
	}
}

func TestUnitAlicloudNASDataFlowUpdateValidatesBeforeModify(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	diff := terraform.NewInstanceDiff()
	diff.Attributes["description"] = &terraform.ResourceAttrDiff{Old: "old-description", New: "new-description"}
	diff.Attributes["auto_refresh_policy"] = &terraform.ResourceAttrDiff{Old: "None", New: "ImportChanged"}
	diff.RawConfig = nasDataFlowUnitTestRawConfig(r, map[string]cty.Value{
		"file_system_id":        cty.StringVal("cpfs-1"),
		"fset_id":               cty.StringVal("fset-1"),
		"source_storage":        cty.StringVal("oss://bucket"),
		"throughput":            cty.NumberIntVal(600),
		"auto_refresh":          cty.SetValEmpty(cty.Object(map[string]cty.Type{"refresh_path": cty.String})),
		"auto_refresh_policy":   cty.StringVal("ImportChanged"),
		"auto_refresh_interval": cty.NullVal(cty.Number),
	})
	d, err := schema.InternalMap(r.Schema).Data(nil, diff)
	assert.Nil(t, err)
	d.SetId("cpfs-1:df-1")

	actions := 0
	patches := patchNasDataFlowRpcPostWithContext(func() (map[string]interface{}, error) {
		actions++
		return map[string]interface{}{"RequestId": "mock"}, nil
	})
	updateErr := resourceAlicloudNasDataFlowUpdate(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NotNil(t, updateErr)
	assert.Contains(t, updateErr.Error(), "auto_refresh_policy requires at least one auto_refresh directory")
	assert.Equal(t, 0, actions)
}

func nasDataFlowRawOverrides(dirPath string, policy *string, interval *int) map[string]cty.Value {
	paths := []string{}
	if dirPath != "" {
		paths = append(paths, dirPath)
	}
	return nasDataFlowRawOverridesPaths(paths, policy, interval)
}

func nasDataFlowRawOverridesPaths(paths []string, policy *string, interval *int) map[string]cty.Value {
	elementType := cty.Object(map[string]cty.Type{"refresh_path": cty.String})
	refreshValues := make([]cty.Value, 0, len(paths))
	for _, path := range paths {
		refreshValues = append(refreshValues, cty.ObjectVal(map[string]cty.Value{"refresh_path": cty.StringVal(path)}))
	}
	refreshSet := cty.SetValEmpty(elementType)
	if len(refreshValues) > 0 {
		refreshSet = cty.SetVal(refreshValues)
	}
	m := map[string]cty.Value{
		"file_system_id":        cty.StringVal("cpfs-1"),
		"fset_id":               cty.StringVal("fset-1"),
		"source_storage":        cty.StringVal("oss://bucket"),
		"throughput":            cty.NumberIntVal(600),
		"auto_refresh":          refreshSet,
		"auto_refresh_policy":   cty.NullVal(cty.String),
		"auto_refresh_interval": cty.NullVal(cty.Number),
	}
	if policy != nil {
		m["auto_refresh_policy"] = cty.StringVal(*policy)
	}
	if interval != nil {
		m["auto_refresh_interval"] = cty.NumberIntVal(int64(*interval))
	}
	return m
}

func nasDataFlowUnitTestUpdateData(t *testing.T, r *schema.Resource, stateAttrs map[string]interface{}, stateRawOverrides, configRawOverrides map[string]cty.Value) *schema.ResourceData {
	t.Helper()
	stateData, err := schema.InternalMap(r.Schema).Data(nil, nil)
	assert.Nil(t, err)
	stateData.SetId("cpfs-1:df-1")
	for k, v := range stateAttrs {
		assert.Nil(t, stateData.Set(k, v))
	}
	state := stateData.State()

	state.RawConfig = nasDataFlowUnitTestRawConfig(r, configRawOverrides)
	state.RawState = nasDataFlowUnitTestRawConfig(r, stateRawOverrides)
	cfg := terraform.NewResourceConfigShimmed(state.RawConfig, r.CoreConfigSchema())
	diff, err := r.Diff(context.Background(), state, cfg, nil)
	assert.Nil(t, err)
	if diff != nil {
		diff.RawConfig = state.RawConfig
	}
	d, err := schema.InternalMap(r.Schema).Data(state, diff)
	assert.Nil(t, err)
	d.SetId("cpfs-1:df-1")
	return d
}

func TestUnitAlicloudNASDataFlowUpdateStoppedFlowActionSequences(t *testing.T) {
	r := resourceAlicloudNasDataFlow()
	nonePolicy := "None"
	changedPolicy := "ImportChanged"
	defaultInterval := 10

	baseStateAttrs := func() map[string]interface{} {
		return map[string]interface{}{
			"file_system_id":        "cpfs-1",
			"fset_id":               "fset-1",
			"source_storage":        "oss://bucket",
			"throughput":            600,
			"status":                "Stopped",
			"auto_refresh_policy":   "None",
			"auto_refresh_interval": 10,
		}
	}
	runWithFailures := func(t *testing.T, stateAttrs map[string]interface{}, stateRaw, configRaw map[string]cty.Value, failApply, failStartWait, failStartRequest bool) ([]string, error) {
		t.Helper()
		d := nasDataFlowUnitTestUpdateData(t, r, stateAttrs, stateRaw, configRaw)
		var actions []string
		current := "Stopped"
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}) (map[string]interface{}, error) {
				actions = append(actions, apiName)
				if failStartRequest && apiName == "StartDataFlow" {
					return nil, &tea.SDKError{
						Code:       helper.String("OperationDenied.NoStock"),
						Message:    helper.String("no stock"),
						StatusCode: tea.Int(403),
					}
				}
				if apiName == "StartDataFlow" {
					current = "Running"
				}
				if apiName == "StopDataFlow" {
					current = "Stopped"
				}
				if failApply && apiName == "ApplyDataFlowAutoRefresh" {
					return nil, &tea.SDKError{
						Code:       helper.String("InvalidRefreshPath.InvalidParameter"),
						Message:    helper.String("invalid refresh path"),
						StatusCode: tea.Int(400),
					}
				}
				return map[string]interface{}{"RequestId": "mock"}, nil
			})
		describePatch := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "DescribeNasDataFlowWithContext", func(*NasService, context.Context, string) (map[string]interface{}, error) {
			if failStartWait && current == "Running" {
				return nil, &tea.SDKError{
					Code:       helper.String("InternalError"),
					Message:    helper.String("status wait failed"),
					StatusCode: tea.Int(400),
				}
			}
			return map[string]interface{}{
				"DataFlowId": "df-1", "FileSystemId": "cpfs-1", "FsetId": "fset-1", "Status": current, "Throughput": 600,
			}, nil
		})
		updateErr := resourceAlicloudNasDataFlowUpdate(d, &tfclient.AliyunClient{})
		patches.Reset()
		describePatch.Reset()
		return actions, updateErr
	}
	run := func(t *testing.T, stateAttrs map[string]interface{}, stateRaw, configRaw map[string]cty.Value, failApply bool) ([]string, error) {
		return runWithFailures(t, stateAttrs, stateRaw, configRaw, failApply, false, false)
	}

	t.Run("stopped flow adding directory starts applies and stops", func(t *testing.T) {
		actions, err := run(t, baseStateAttrs(),
			nasDataFlowRawOverrides("", &nonePolicy, &defaultInterval),
			nasDataFlowRawOverrides("/a/", nil, nil),
			false,
		)
		assert.Nil(t, err)
		assert.Equal(t, []string{"StartDataFlow", "ApplyDataFlowAutoRefresh", "StopDataFlow"}, actions)
	})

	t.Run("stopped flow removing directory starts and stops", func(t *testing.T) {
		stateAttrs := baseStateAttrs()
		stateAttrs["auto_refresh"] = []interface{}{map[string]interface{}{"refresh_path": "/a/"}}
		actions, err := run(t, stateAttrs,
			nasDataFlowRawOverrides("/a/", &nonePolicy, &defaultInterval),
			nasDataFlowRawOverrides("", &nonePolicy, &defaultInterval),
			false,
		)
		assert.Nil(t, err)
		assert.Equal(t, []string{"StartDataFlow", "CancelDataFlowAutoRefresh", "StopDataFlow"}, actions)
	})

	t.Run("stopped flow changing policy starts modifies and stops", func(t *testing.T) {
		stateAttrs := baseStateAttrs()
		stateAttrs["auto_refresh"] = []interface{}{map[string]interface{}{"refresh_path": "/a/"}}
		actions, err := run(t, stateAttrs,
			nasDataFlowRawOverrides("/a/", &nonePolicy, &defaultInterval),
			nasDataFlowRawOverrides("/a/", &changedPolicy, &defaultInterval),
			false,
		)
		assert.Nil(t, err)
		assert.Equal(t, []string{"StartDataFlow", "ModifyDataFlowAutoRefresh", "StopDataFlow"}, actions)
	})

	t.Run("stopped options update surfaces start no stock failure", func(t *testing.T) {
		stateAttrs := baseStateAttrs()
		stateAttrs["auto_refresh"] = []interface{}{map[string]interface{}{"refresh_path": "/a/"}}
		actions, err := runWithFailures(t, stateAttrs,
			nasDataFlowRawOverrides("/a/", &nonePolicy, &defaultInterval),
			nasDataFlowRawOverrides("/a/", &changedPolicy, &defaultInterval),
			false, false, true,
		)
		assert.NotNil(t, err)
		assert.Equal(t, []string{"StartDataFlow"}, actions)
	})

	t.Run("apply failure restores stopped flow", func(t *testing.T) {
		actions, err := run(t, baseStateAttrs(),
			nasDataFlowRawOverrides("", &nonePolicy, &defaultInterval),
			nasDataFlowRawOverrides("/a/", nil, nil),
			true,
		)
		assert.NotNil(t, err)
		assert.Equal(t, []string{"StartDataFlow", "ApplyDataFlowAutoRefresh", "StopDataFlow"}, actions)
	})

	t.Run("start wait failure restores stopped flow", func(t *testing.T) {
		actions, err := runWithFailures(t, baseStateAttrs(),
			nasDataFlowRawOverrides("", &nonePolicy, &defaultInterval),
			nasDataFlowRawOverrides("/a/", nil, nil),
			false, true, false,
		)
		assert.NotNil(t, err)
		assert.Equal(t, []string{"StartDataFlow", "StopDataFlow"}, actions)
	})

	t.Run("start request failure does not stop stopped flow", func(t *testing.T) {
		actions, err := runWithFailures(t, baseStateAttrs(),
			nasDataFlowRawOverrides("", &nonePolicy, &defaultInterval),
			nasDataFlowRawOverrides("/a/", nil, nil),
			false, false, true,
		)
		assert.NotNil(t, err)
		assert.Equal(t, []string{"StartDataFlow"}, actions)
	})
}

func TestUnitAlicloudNASDataFlowAutoRefreshMultiMemberRequests(t *testing.T) {
	type requestRecord struct {
		action  string
		request map[string]interface{}
	}
	orderedPaths := func(paths []string) []string {
		autoRefreshSchema := resourceAlicloudNasDataFlow().Schema["auto_refresh"]
		values := make([]interface{}, 0, len(paths))
		for _, path := range paths {
			values = append(values, map[string]interface{}{"refresh_path": path})
		}
		return nasDataFlowAutoRefreshPaths(schema.NewSet(schema.HashResource(autoRefreshSchema.Elem.(*schema.Resource)), values))
	}
	run := func(t *testing.T, oldPaths, newPaths []string) ([]requestRecord, []string, error) {
		t.Helper()
		r := resourceAlicloudNasDataFlow()
		stateRefresh := make([]interface{}, 0, len(oldPaths))
		for _, path := range oldPaths {
			stateRefresh = append(stateRefresh, map[string]interface{}{"refresh_path": path})
		}
		stateAttrs := map[string]interface{}{
			"file_system_id":        "cpfs-1",
			"fset_id":               "fset-1",
			"source_storage":        "oss://bucket",
			"throughput":            600,
			"status":                "Running",
			"auto_refresh":          stateRefresh,
			"auto_refresh_policy":   "None",
			"auto_refresh_interval": 10,
		}
		d := nasDataFlowUnitTestUpdateData(t, r, stateAttrs,
			nasDataFlowRawOverridesPaths(oldPaths, nil, nil),
			nasDataFlowRawOverridesPaths(newPaths, nil, nil),
		)
		var requests []requestRecord
		var events []string
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
			func(_ *tfclient.AliyunClient, _ context.Context, _ string, _ string, apiName string, _ map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
				requests = append(requests, requestRecord{action: apiName, request: body})
				events = append(events, apiName)
				return map[string]interface{}{"RequestId": "mock"}, nil
			})
		describePatch := gomonkey.ApplyMethod(reflect.TypeOf(&NasService{}), "DescribeNasDataFlowWithContext", func(*NasService, context.Context, string) (map[string]interface{}, error) {
			events = append(events, "wait:Running")
			return map[string]interface{}{"DataFlowId": "df-1", "FileSystemId": "cpfs-1", "Status": "Running"}, nil
		})
		err := updateNasDataFlowAutoRefresh(context.Background(), time.Now().Add(time.Minute), d, &tfclient.AliyunClient{}, "cpfs-1", "df-1")
		patches.Reset()
		describePatch.Reset()
		return requests, events, err
	}

	t.Run("six additions use two apply requests with an intermediate wait", func(t *testing.T) {
		newPaths := []string{"/1/", "/2/", "/3/", "/4/", "/5/", "/6/"}
		requests, events, err := run(t, nil, newPaths)
		assert.Nil(t, err)
		if !assert.Len(t, requests, 2) {
			return
		}
		expectedPaths := orderedPaths(newPaths)
		for i, expected := range []struct {
			action string
			paths  []string
		}{
			{"ApplyDataFlowAutoRefresh", expectedPaths[:5]},
			{"ApplyDataFlowAutoRefresh", expectedPaths[5:]},
		} {
			assert.Equal(t, expected.action, requests[i].action)
			assert.Equal(t, "cpfs-1", requests[i].request["FileSystemId"])
			assert.Equal(t, "df-1", requests[i].request["DataFlowId"])
			assert.Equal(t, "None", requests[i].request["AutoRefreshPolicy"])
			assert.Equal(t, 10, requests[i].request["AutoRefreshInterval"])
			entries := make([]map[string]interface{}, 0, len(expected.paths))
			for _, path := range expected.paths {
				entries = append(entries, map[string]interface{}{"RefreshPath": path})
			}
			assert.Equal(t, entries, requests[i].request["AutoRefreshs"])
		}
		assert.Equal(t, []string{"ApplyDataFlowAutoRefresh", "wait:Running", "ApplyDataFlowAutoRefresh", "wait:Running"}, events)
	})

	t.Run("multiple removals cancel each path and wait after every request", func(t *testing.T) {
		oldPaths := []string{"/a/", "/b/", "/keep/"}
		newPaths := []string{"/keep/"}
		requests, events, err := run(t, oldPaths, newPaths)
		assert.Nil(t, err)
		if !assert.Len(t, requests, 2) {
			return
		}
		removed := nasDataFlowStringSliceDiff(orderedPaths(oldPaths), orderedPaths(newPaths))
		for i, expectedPath := range removed {
			assert.Equal(t, "CancelDataFlowAutoRefresh", requests[i].action)
			assert.Equal(t, "cpfs-1", requests[i].request["FileSystemId"])
			assert.Equal(t, "df-1", requests[i].request["DataFlowId"])
			assert.Equal(t, expectedPath, requests[i].request["RefreshPath"])
			assert.NotContains(t, requests[i].request, "AutoRefreshs")
		}
		assert.Equal(t, []string{"CancelDataFlowAutoRefresh", "wait:Running", "CancelDataFlowAutoRefresh", "wait:Running", "wait:Running"}, events)
	})
}
