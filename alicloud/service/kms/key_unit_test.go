package kms

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAliCloudKmsKey(t *testing.T) {
	p := unitTestProviderResources()
	d, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"description":            "description",
		"key_spec":               "Aliyun_AES_256",
		"protection_level":       "HSM",
		"pending_window_in_days": 7,
		"key_usage":              "key_usage",
		"origin":                 "origin",
		"rotation_interval":      "rotation_interval",
		"automatic_rotation":     "Disabled",
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"KeyMetadata": map[string]interface{}{
			"Arn":                "arn",
			"AutomaticRotation":  "automatic_rotation",
			"Creator":            "creator",
			"CreationDate":       "creation_date",
			"DeleteDate":         "delete_date",
			"Description":        "description",
			"KeySpec":            "key_spec",
			"KeyUsage":           "key_usage",
			"LastRotationDate":   "last_rotation_date",
			"MaterialExpireTime": "material_expire_time",
			"NextRotationDate":   "next_rotation_date",
			"Origin":             "origin",
			"PrimaryKeyVersion":  "primary_key_version",
			"ProtectionLevel":    "protection_level",
			"RotationInterval":   "rotation_interval",
			"KeyState":           "status",
			"KeyId":              "MockKeyId",
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_kms_key", "MockKeyId"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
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
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"UpdateDisableKey": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"KeyState": "Disable",
				"KeyId":    "MockKeyId",
			}
			return result, nil
		},
		"UpdateEnableKey": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"KeyState": "Enable",
				"KeyId":    "MockKeyId",
			}
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewKmsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudKmsKeyCreate(d, rawClient)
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
		err := resourceAliCloudKmsKeyCreate(d, rawClient)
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
		err := resourceAliCloudKmsKeyCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("MockKeyId")
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewKmsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceAliCloudKmsKeyUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateKeyDescriptionAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description"} {
			switch p["alicloud_kms_key"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, diff)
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
		err := resourceAliCloudKmsKeyUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateKeyDescriptionNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"description"} {
			switch p["alicloud_kms_key"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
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
			return responseMock["UpdateNormal"]("")
		})
		err := resourceAliCloudKmsKeyUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("UpdateRotationPolicyAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"automatic_rotation", "rotation_interval"} {
			switch p["alicloud_kms_key"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, diff)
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
		err := resourceAliCloudKmsKeyUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateRotationPolicyNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"automatic_rotation", "rotation_interval"} {
			switch p["alicloud_kms_key"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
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
			return responseMock["UpdateNormal"]("")
		})
		err := resourceAliCloudKmsKeyUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("UpdateDisableKeyAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p["alicloud_kms_key"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Enabled"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: "false"}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, diff)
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
		patcheDescribeKmsKey := gomonkey.ApplyMethod(reflect.TypeOf(&KmsServiceV2{}), "DescribeKmsKey", func(*KmsService, string) (map[string]interface{}, error) {
			return responseMock["UpdateDisableKey"]("")
		})
		err := resourceAliCloudKmsKeyUpdate(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeKmsKey.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateDisableKeyNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p["alicloud_kms_key"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Enabled"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: "false"}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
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
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeKmsKey := gomonkey.ApplyMethod(reflect.TypeOf(&KmsServiceV2{}), "DescribeKmsKey", func(*KmsService, string) (map[string]interface{}, error) {
			return responseMock["UpdateDisableKey"]("")
		})
		err := resourceAliCloudKmsKeyUpdate(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeKmsKey.Reset()
		assert.Nil(t, err)
	})

	t.Run("UpdateEnableKeyAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p["alicloud_kms_key"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Disabled"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: "true"}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, diff)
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
		patcheDescribeKmsKey := gomonkey.ApplyMethod(reflect.TypeOf(&KmsServiceV2{}), "DescribeKmsKey", func(*KmsService, string) (map[string]interface{}, error) {
			return responseMock["UpdateEnableKey"]("")
		})
		err := resourceAliCloudKmsKeyUpdate(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeKmsKey.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateEnableKeyNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"status"} {
			switch p["alicloud_kms_key"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: "Disabled"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: "true"}
			case schema.TypeInt:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.Itoa(d.Get(key).(int)), New: strconv.Itoa(3)}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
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
			return responseMock["UpdateNormal"]("")
		})
		patcheDescribeKmsKey := gomonkey.ApplyMethod(reflect.TypeOf(&KmsServiceV2{}), "DescribeKmsKey", func(*KmsService, string) (map[string]interface{}, error) {
			return responseMock["UpdateEnableKey"]("")
		})
		err := resourceAliCloudKmsKeyUpdate(resourceData1, rawClient)
		patches.Reset()
		patcheDescribeKmsKey.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewKmsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudKmsKeyDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		resourceData, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, nil)
		resourceData.SetId(d.Id())
		_ = resourceData.Set("pending_window_in_days", 7)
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
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAliCloudKmsKeyDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		resourceData, _ := schema.InternalMap(p["alicloud_kms_key"].Schema).Data(nil, nil)
		resourceData.SetId(d.Id())
		_ = resourceData.Set("deletion_window_in_days", 7)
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
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAliCloudKmsKeyDelete(resourceData, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadDescribeKmsKeyNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAliCloudKmsKeyRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeKmsKeyAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAliCloudKmsKeyRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

type kmsKeyRequestCapture struct {
	action            string
	form              url.Values
	deferred          bool
	keyState          string
	automaticRotation string
	rotationInterval  string
	rotationCalls     int
	calls             int
}

func (c *kmsKeyRequestCapture) client(t *testing.T) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
		}
		if c.deferred {
			c.serveDeferred(w, r)
			return
		}
		if action := r.Form.Get("Action"); action != c.action {
			t.Errorf("expected action %s, got %s", c.action, action)
		} else {
			c.calls++
		}
		c.form = r.Form
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": "SyntheticStop", "Message": "stop after request capture"}); err != nil {
			t.Errorf("write synthetic response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	rawClient, err := tfclient.NewClient(&tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("kms", endpoint)
	return rawClient
}

func (c *kmsKeyRequestCapture) serveDeferred(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Form.Get("Action") {
	case "DescribeKey":
		metadata := map[string]interface{}{
			"KeyId":             "MockKeyId",
			"KeyState":          c.keyState,
			"AutomaticRotation": c.automaticRotation,
		}
		if c.automaticRotation != "Disabled" {
			metadata["RotationInterval"] = c.rotationInterval
		}
		if err := json.NewEncoder(w).Encode(map[string]interface{}{"KeyMetadata": metadata}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case "EnableKey":
		c.keyState = "Enabled"
		if c.automaticRotation == "Suspended" {
			c.automaticRotation = "Enabled"
		}
		if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case "UpdateRotationPolicy":
		enable := r.Form.Get("EnableAutomaticRotation")
		if enable == "" || c.keyState != "Enabled" || enable == "true" && r.Form.Get("RotationInterval") == "" {
			w.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": "Rejected.InvalidRotationPolicy", "Message": "EnableAutomaticRotation is required; rotation requires an enabled key and an interval when enabled"}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		c.rotationCalls++
		c.form = r.Form
		c.rotationInterval = r.Form.Get("RotationInterval")
		c.automaticRotation = "Disabled"
		if r.Form.Get("EnableAutomaticRotation") == "true" {
			c.automaticRotation = "Enabled"
		} else {
			c.rotationInterval = ""
		}
		if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case "ListTagResources":
		if err := json.NewEncoder(w).Encode(map[string]interface{}{"TagResources": map[string]interface{}{"TagResource": []interface{}{}}}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	default:
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{"Code": "UnexpectedAction", "Message": r.Form.Get("Action")}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func kmsKeyRequestConfig(resource *schema.Resource, values map[string]cty.Value) (cty.Value, *terraform.ResourceConfig) {
	block := resource.CoreConfigSchema()
	attributes := map[string]cty.Value{}
	for name, attributeType := range block.ImpliedType().AttributeTypes() {
		attributes[name] = cty.NullVal(attributeType)
	}
	attributes["description"] = cty.StringVal("test")
	for name, value := range values {
		attributes[name] = value
	}
	raw := cty.ObjectVal(attributes)
	return raw, terraform.NewResourceConfigShimmed(raw, block)
}

func kmsKeyRequestDiff(ctx context.Context, resource *schema.Resource, state *terraform.InstanceState, raw cty.Value, config *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
	if state == nil {
		state = &terraform.InstanceState{Attributes: map[string]string{}}
	}
	state.RawConfig = raw
	return resource.Diff(ctx, state, config, nil)
}

func kmsKeyResolvedApplyDiff(t *testing.T, resource *schema.Resource, state *terraform.InstanceState, plannedDiff *terraform.InstanceDiff, raw cty.Value, resolved map[string]cty.Value) *terraform.InstanceDiff {
	t.Helper()
	planned := &terraform.InstanceDiff{Attributes: plannedDiff.CopyAttributes()}
	for key, value := range resolved {
		attribute := planned.Attributes[key]
		if attribute == nil {
			attribute = &terraform.ResourceAttrDiff{Old: state.Attributes[key]}
			planned.Attributes[key] = attribute
		}
		attribute.NewComputed = false
		attribute.NewExtra = nil
		switch value.Type() {
		case cty.Bool:
			attribute.New = strconv.FormatBool(value.True())
		case cty.String:
			attribute.New = value.AsString()
		default:
			t.Fatalf("unsupported resolved attribute %s", key)
		}
	}
	prior, err := schema.StateValueFromInstanceState(state, resource.CoreConfigSchema().ImpliedType())
	if err != nil {
		t.Fatalf("convert prior state: %v", err)
	}
	plannedValue, err := planned.ApplyToValue(prior, resource.CoreConfigSchema())
	if err != nil {
		t.Fatalf("construct resolved planned state: %v", err)
	}
	diff, err := schema.DiffFromValues(context.Background(), prior, plannedValue, raw, resource)
	if err != nil {
		t.Fatalf("reconstruct resolved apply diff: %v", err)
	}
	if diff != nil {
		diff.RawConfig = raw
	}
	return diff
}

func kmsKeyRequestState(attributes map[string]string) *terraform.InstanceState {
	stateAttributes := map[string]string{"description": "test", "protection_level": "SOFTWARE", "status": "Enabled"}
	for name, value := range attributes {
		stateAttributes[name] = value
	}
	state := &terraform.InstanceState{ID: "MockKeyId", Attributes: stateAttributes}
	resource := unitTestProviderResources()["alicloud_kms_key"]
	rawState, err := schema.StateValueFromInstanceState(state, resource.CoreConfigSchema().ImpliedType())
	if err != nil {
		panic(err)
	}
	state.RawState = rawState
	return state
}

func assertKmsKeyWire(t *testing.T, form url.Values, want map[string]string, keys ...string) {
	t.Helper()
	if form == nil {
		t.Fatal("request was not captured")
	}
	for _, key := range keys {
		values, sent := form[key]
		expected, configured := want[key]
		if !configured {
			if sent {
				t.Fatalf("%s must not be sent, got %v", key, values)
			}
			continue
		}
		if !sent || len(values) != 1 || values[0] != expected {
			t.Fatalf("%s must be sent once as %q, got %v", key, expected, values)
		}
	}
}

func TestUnitAliCloudKmsKeyRequestMapping(t *testing.T) {
	resource := unitTestProviderResources()["alicloud_kms_key"]
	createCases := []struct {
		name   string
		values map[string]cty.Value
		want   map[string]string
	}{
		{name: "Defaults", want: map[string]string{}},
		{
			name: "ExplicitFalseAndStorageMechanism",
			values: map[string]cty.Value{
				"enable_automatic_rotation": cty.False,
				"dkms_instance_id":          cty.StringVal("kms-hardware-instance"),
				"key_storage_mechanism":     cty.StringVal("HsmInternal"),
			},
			want: map[string]string{"EnableAutomaticRotation": "false", "DKMSInstanceId": "kms-hardware-instance", "KeyStorageMechanism": "HsmInternal"},
		},
		{
			name: "ExplicitTrue",
			values: map[string]cty.Value{
				"enable_automatic_rotation": cty.True,
				"rotation_interval":         cty.StringVal("7d"),
			},
			want: map[string]string{"EnableAutomaticRotation": "true", "RotationInterval": "7d"},
		},
		{
			name: "ConsistentAliases",
			values: map[string]cty.Value{
				"automatic_rotation":        cty.StringVal("Enabled"),
				"enable_automatic_rotation": cty.True,
				"rotation_interval":         cty.StringVal("7d"),
			},
			want: map[string]string{"EnableAutomaticRotation": "true", "RotationInterval": "7d"},
		},
		{
			name: "LegacyEnabled",
			values: map[string]cty.Value{
				"automatic_rotation": cty.StringVal("Enabled"),
				"rotation_interval":  cty.StringVal("365d"),
			},
			want: map[string]string{"EnableAutomaticRotation": "true", "RotationInterval": "365d"},
		},
		{
			name:   "LegacyDisabled",
			values: map[string]cty.Value{"automatic_rotation": cty.StringVal("Disabled")},
			want:   map[string]string{"EnableAutomaticRotation": "false"},
		},
	}
	for _, testCase := range createCases {
		t.Run("Create"+testCase.name, func(t *testing.T) {
			capture := &kmsKeyRequestCapture{action: "CreateKey"}
			raw, config := kmsKeyRequestConfig(resource, testCase.values)
			diff, err := kmsKeyRequestDiff(context.Background(), resource, nil, raw, config)
			if err != nil || diff == nil {
				t.Fatalf("create diff through public entry failed: %v", err)
			}
			diff.RawConfig = raw
			_, diags := resource.Apply(context.Background(), nil, diff, capture.client(t))
			if !diags.HasError() {
				t.Fatal("synthetic create rejection must be surfaced")
			}
			assertKmsKeyWire(t, capture.form, testCase.want, "EnableAutomaticRotation", "RotationInterval", "DKMSInstanceId", "KeyStorageMechanism")
		})
	}

	for _, testCase := range []struct {
		name      string
		values    map[string]cty.Value
		wantError string
	}{
		{
			name: "EnabledWithoutInterval",
			values: map[string]cty.Value{
				"enable_automatic_rotation": cty.True,
			},
			wantError: "rotation_interval must be configured",
		},
		{
			name: "AsymmetricRSAReplacement",
			values: map[string]cty.Value{
				"enable_automatic_rotation": cty.True,
				"rotation_interval":         cty.StringVal("7d"),
				"key_spec":                  cty.StringVal("RSA_2048"),
			},
			wantError: "asymmetric key_spec RSA_2048",
		},
		{
			name: "AsymmetricRSAUnknownInterval",
			values: map[string]cty.Value{
				"enable_automatic_rotation": cty.True,
				"rotation_interval":         cty.UnknownVal(cty.String),
				"key_spec":                  cty.StringVal("RSA_2048"),
			},
			wantError: "asymmetric key_spec RSA_2048",
		},
		{
			name: "AsymmetricECReplacement",
			values: map[string]cty.Value{
				"enable_automatic_rotation": cty.True,
				"rotation_interval":         cty.StringVal("7d"),
				"key_spec":                  cty.StringVal("EC_P256"),
			},
			wantError: "asymmetric key_spec EC_P256",
		},
		{
			name: "ExternalOrigin",
			values: map[string]cty.Value{
				"enable_automatic_rotation": cty.True,
				"rotation_interval":         cty.StringVal("7d"),
				"origin":                    cty.StringVal("EXTERNAL"),
			},
			wantError: "origin is EXTERNAL",
		},
		{
			name: "HsmInternal",
			values: map[string]cty.Value{
				"enable_automatic_rotation": cty.True,
				"rotation_interval":         cty.StringVal("7d"),
				"key_storage_mechanism":     cty.StringVal("HsmInternal"),
			},
			wantError: "key_storage_mechanism is HsmInternal",
		},
	} {
		t.Run("Reject"+testCase.name, func(t *testing.T) {
			state := kmsKeyRequestState(map[string]string{
				"key_spec":                  "Aliyun_AES_256",
				"automatic_rotation":        "Enabled",
				"enable_automatic_rotation": "true",
				"rotation_interval":         "7d",
			})
			raw, config := kmsKeyRequestConfig(resource, testCase.values)
			_, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
			if err == nil || !strings.Contains(err.Error(), testCase.wantError) {
				t.Fatalf("invalid rotation policy must be rejected before replacement: %v", err)
			}
		})
	}

	t.Run("RejectCreateEnabledWithoutInterval", func(t *testing.T) {
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{"enable_automatic_rotation": cty.True})
		_, err := kmsKeyRequestDiff(context.Background(), resource, nil, raw, config)
		if err == nil || !strings.Contains(err.Error(), "rotation_interval must be configured") {
			t.Fatalf("enabled create without interval must be rejected during planning: %v", err)
		}
	})

	t.Run("RejectCreateDisabledEnabledWithoutInterval", func(t *testing.T) {
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"enable_automatic_rotation": cty.True,
			"status":                    cty.StringVal("Disabled"),
		})
		_, err := kmsKeyRequestDiff(context.Background(), resource, nil, raw, config)
		if err == nil || !strings.Contains(err.Error(), "rotation_interval must be configured") {
			t.Fatalf("disabled create with enabled rotation must still require an interval: %v", err)
		}
	})

	t.Run("AllowDisabledDeferredTrueWithoutInterval", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Disabled",
			"enable_automatic_rotation": "false",
			"status":                    "Disabled",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"enable_automatic_rotation": cty.True,
			"status":                    cty.StringVal("Disabled"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil || diff.Attributes["enable_automatic_rotation"] == nil {
			t.Fatalf("disabled deferred true must remain allowed without an interval: diff=%#v err=%v", diff, err)
		}
	})

	t.Run("AllowDisabledDeferredTrueWithoutIntervalFromStateStatus", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Disabled",
			"enable_automatic_rotation": "false",
			"status":                    "Disabled",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"enable_automatic_rotation": cty.True,
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil || diff.Attributes["enable_automatic_rotation"] == nil {
			t.Fatalf("disabled state without configured status must remain allowed without an interval: diff=%#v err=%v", diff, err)
		}
	})

	t.Run("RejectReplacementDisabledDeferredTrueWithoutInterval", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Disabled",
			"enable_automatic_rotation": "false",
			"status":                    "Disabled",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"enable_automatic_rotation": cty.True,
			"status":                    cty.StringVal("Disabled"),
			"protection_level":          cty.StringVal("HSM"),
		})
		_, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err == nil || !strings.Contains(err.Error(), "rotation_interval must be configured") {
			t.Fatalf("force-new replacement with deferred enabled rotation must require an interval: %v", err)
		}
	})

	t.Run("AllowReplacementDisabledDeferredTrueWithInterval", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Disabled",
			"enable_automatic_rotation": "false",
			"status":                    "Disabled",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"enable_automatic_rotation": cty.True,
			"rotation_interval":         cty.StringVal("7d"),
			"status":                    cty.StringVal("Disabled"),
			"protection_level":          cty.StringVal("HSM"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil || diff.Attributes["protection_level"] == nil {
			t.Fatalf("force-new replacement with configured interval must remain allowed: diff=%#v err=%v", diff, err)
		}
	})

	t.Run("AllowForceNewReplacementWithoutRotationConfig", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Enabled",
			"enable_automatic_rotation": "true",
			"rotation_interval":         "7d",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"protection_level": cty.StringVal("HSM"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil || diff.Attributes["protection_level"] == nil {
			t.Fatalf("force-new replacement without rotation config must remain allowed: diff=%#v err=%v", diff, err)
		}
	})

	t.Run("AllowAsymmetricForceNewReplacementWithoutRotationConfig", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Enabled",
			"enable_automatic_rotation": "true",
			"rotation_interval":         "7d",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"key_spec": cty.StringVal("RSA_2048"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil || diff.Attributes["key_spec"] == nil {
			t.Fatalf("asymmetric force-new replacement without rotation config must remain allowed: diff=%#v err=%v", diff, err)
		}
	})

	t.Run("AllowUpdateWithoutRotationConfig", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Enabled",
			"enable_automatic_rotation": "true",
			"rotation_interval":         "31536000s",
			"status":                    "Enabled",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"description": cty.StringVal("changed"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil || diff.Attributes["description"] == nil {
			t.Fatalf("in-place update without rotation config must plan: diff=%#v err=%v", diff, err)
		}
		state.RawConfig = raw
		if err := validateKmsKeyRotationRequest(resource.Data(state)); err != nil {
			t.Fatalf("update entry must not require a rotation interval without declared rotation config: %v", err)
		}
	})

	t.Run("OmittedRotationConfigPreservesInterval", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Enabled",
			"enable_automatic_rotation": "true",
			"rotation_interval":         "31536000s",
			"status":                    "Enabled",
			"key_state":                 "Enabled",
			"is_enabled":                "true",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"status": cty.StringVal("Enabled"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil {
			t.Fatalf("omitted rotation config diff must be valid: %v", err)
		}
		if diff != nil && len(diff.Attributes) != 0 {
			t.Fatalf("omitted rotation config must preserve the remote interval: %#v", diff.Attributes)
		}
	})

	t.Run("OmittedRotationConfigApplyConverges", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Enabled",
			"enable_automatic_rotation": "true",
			"rotation_interval":         "31536000s",
			"status":                    "Enabled",
			"key_state":                 "Enabled",
			"is_enabled":                "true",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"pending_window_in_days": cty.NumberIntVal(7),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil || diff.Attributes["pending_window_in_days"] == nil {
			t.Fatalf("local-only change with omitted rotation config must plan: diff=%#v err=%v", diff, err)
		}
		if diff.Attributes["rotation_interval"] != nil || diff.Attributes["automatic_rotation"] != nil || diff.Attributes["enable_automatic_rotation"] != nil {
			t.Fatalf("omitted rotation config must not plan rotation changes: %#v", diff.Attributes)
		}
		diff.RawConfig = raw
		capture := &kmsKeyRequestCapture{
			deferred:          true,
			keyState:          "Enabled",
			automaticRotation: "Enabled",
			rotationInterval:  "31536000s",
		}
		newState, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
		if diags.HasError() {
			t.Fatalf("apply with omitted rotation config failed: %v", diags)
		}
		if capture.rotationCalls != 0 {
			t.Fatalf("apply with omitted rotation config must not call UpdateRotationPolicy, got %d", capture.rotationCalls)
		}
		assert.Equal(t, "31536000s", newState.Attributes["rotation_interval"])
		assert.Equal(t, "Enabled", newState.Attributes["automatic_rotation"])
		assert.Equal(t, "true", newState.Attributes["enable_automatic_rotation"])
		diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
		if err != nil || diff != nil && len(diff.Attributes) != 0 {
			t.Fatalf("omitted rotation config must converge after apply: diff=%#v err=%v", diff, err)
		}
	})

	t.Run("UnknownRotationConfigRetainsIntervalDiff", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Enabled",
			"enable_automatic_rotation": "true",
			"rotation_interval":         "7d",
			"status":                    "Enabled",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"enable_automatic_rotation": cty.UnknownVal(cty.Bool),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil {
			t.Fatalf("unknown rotation config diff must be valid: %v", err)
		}
		if diff.Attributes["rotation_interval"] == nil {
			t.Fatal("declared rotation config with unknown value must retain the interval diff")
		}
	})

	t.Run("OmittedRotationConfigReenableSkipsRotationWrite", func(t *testing.T) {
		for _, testCase := range []struct {
			name              string
			automatic         string
			enable            string
			interval          string
			statusField       string
			statusValue       string
			expectedAutomatic string
			expectedEnable    string
			expectedInterval  string
		}{
			{name: "DisabledPriorDeferredTrue", automatic: "Disabled", enable: "true", statusField: "status", statusValue: "Enabled", expectedAutomatic: "Disabled", expectedEnable: "false"},
			{name: "SuspendedPriorTrue", automatic: "Suspended", enable: "true", interval: "605800s", statusField: "status", statusValue: "Enabled", expectedAutomatic: "Enabled", expectedEnable: "true", expectedInterval: "605800s"},
			{name: "SuspendedPriorFalse", automatic: "Suspended", enable: "false", interval: "605800s", statusField: "status", statusValue: "Enabled", expectedAutomatic: "Enabled", expectedEnable: "true", expectedInterval: "605800s"},
			{name: "SuspendedPriorKeyStateAlias", automatic: "Suspended", enable: "true", interval: "605800s", statusField: "key_state", statusValue: "Enabled", expectedAutomatic: "Enabled", expectedEnable: "true", expectedInterval: "605800s"},
			{name: "SuspendedPriorIsEnabledAlias", automatic: "Suspended", enable: "true", interval: "605800s", statusField: "is_enabled", statusValue: "true", expectedAutomatic: "Enabled", expectedEnable: "true", expectedInterval: "605800s"},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				stateAttributes := map[string]string{
					"automatic_rotation":        testCase.automatic,
					"enable_automatic_rotation": testCase.enable,
					"status":                    "Disabled",
					"key_state":                 "Disabled",
					"is_enabled":                "false",
				}
				if testCase.interval != "" {
					stateAttributes["rotation_interval"] = testCase.interval
				}
				state := kmsKeyRequestState(stateAttributes)
				values := map[string]cty.Value{}
				if testCase.statusField == "is_enabled" {
					values[testCase.statusField] = cty.True
				} else {
					values[testCase.statusField] = cty.StringVal(testCase.statusValue)
				}
				raw, config := kmsKeyRequestConfig(resource, values)
				diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
				if err != nil || diff == nil || diff.Attributes[testCase.statusField] == nil {
					t.Fatalf("re-enable diff with omitted rotation config must plan: diff=%#v err=%v", diff, err)
				}
				for _, key := range []string{"enable_automatic_rotation", "automatic_rotation", "rotation_interval"} {
					if diff.Attributes[key] != nil {
						t.Fatalf("omitted rotation config must not plan %s: %#v", key, diff.Attributes)
					}
				}
				diff.RawConfig = raw
				capture := &kmsKeyRequestCapture{
					deferred:          true,
					keyState:          "Disabled",
					automaticRotation: testCase.automatic,
					rotationInterval:  testCase.interval,
				}
				resumeState, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
				if diags.HasError() {
					t.Fatalf("re-enable with omitted rotation config failed: %v", diags)
				}
				if capture.rotationCalls != 0 {
					t.Fatalf("re-enable with omitted rotation config must not call UpdateRotationPolicy, got %d", capture.rotationCalls)
				}
				assert.Equal(t, "Enabled", resumeState.Attributes["status"])
				assert.Equal(t, testCase.expectedAutomatic, resumeState.Attributes["automatic_rotation"])
				assert.Equal(t, testCase.expectedEnable, resumeState.Attributes["enable_automatic_rotation"])
				assert.Equal(t, testCase.expectedInterval, resumeState.Attributes["rotation_interval"])
				diff, err = kmsKeyRequestDiff(context.Background(), resource, resumeState, raw, config)
				if err != nil || diff != nil && len(diff.Attributes) != 0 {
					t.Fatalf("re-enable with omitted rotation config must converge: diff=%#v err=%v", diff, err)
				}
			})
		}
	})

	t.Run("RejectUpdateEnabledIntervalRemoval", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Enabled",
			"enable_automatic_rotation": "true",
			"rotation_interval":         "7d",
			"status":                    "Enabled",
		})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"enable_automatic_rotation": cty.True,
			"status":                    cty.StringVal("Enabled"),
		})
		_, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err == nil || !strings.Contains(err.Error(), "rotation_interval must be configured") {
			t.Fatalf("enabled interval removal must be rejected during planning: %v", err)
		}
	})

	t.Run("CreateConflictingAliases", func(t *testing.T) {
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"automatic_rotation":        cty.StringVal("Enabled"),
			"enable_automatic_rotation": cty.False,
			"rotation_interval":         cty.StringVal("7d"),
		})
		_, err := kmsKeyRequestDiff(context.Background(), resource, nil, raw, config)
		if err == nil || !strings.Contains(err.Error(), "consistent values") {
			t.Fatalf("conflicting rotation aliases must be rejected for inconsistent values: %v", err)
		}
	})

	t.Run("CreateApplyConflictingAliases", func(t *testing.T) {
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"automatic_rotation":        cty.UnknownVal(cty.String),
			"enable_automatic_rotation": cty.False,
			"rotation_interval":         cty.StringVal("7d"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, nil, raw, config)
		if err != nil || diff == nil {
			t.Fatalf("unknown rotation alias must remain deferrable at plan time: %v", err)
		}
		if diff.RawConfig.GetAttr("automatic_rotation").IsKnown() {
			t.Fatal("plan must preserve the unknown automatic_rotation raw value")
		}
		rawResolved, _ := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"automatic_rotation":        cty.StringVal("Enabled"),
			"enable_automatic_rotation": cty.False,
			"rotation_interval":         cty.StringVal("7d"),
		})
		diff.RawConfig = rawResolved
		capture := &kmsKeyRequestCapture{action: "CreateKey"}
		_, diags := resource.Apply(context.Background(), nil, diff, capture.client(t))
		if !diags.HasError() {
			t.Fatal("resolved conflicting aliases must be rejected during apply")
		}
		if capture.form != nil {
			t.Fatal("resolved conflicting aliases must not reach the HTTP endpoint")
		}
	})

	t.Run("UpdateApplyConflictingAliases", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{"automatic_rotation": "Disabled", "enable_automatic_rotation": "false", "status": "Enabled"})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"automatic_rotation":        cty.UnknownVal(cty.String),
			"enable_automatic_rotation": cty.False,
			"description":               cty.StringVal("changed"),
			"status":                    cty.StringVal("Disabled"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil {
			t.Fatalf("multi-field update with an unknown alias must remain deferrable: %v", err)
		}
		rawResolved, _ := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"automatic_rotation":        cty.StringVal("Enabled"),
			"enable_automatic_rotation": cty.False,
			"description":               cty.StringVal("changed"),
			"status":                    cty.StringVal("Disabled"),
		})
		diff.RawConfig = rawResolved
		capture := &kmsKeyRequestCapture{action: "UpdateRotationPolicy"}
		_, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
		if !diags.HasError() {
			t.Fatal("multi-field update with resolved conflicting aliases must be rejected")
		}
		if capture.form != nil {
			t.Fatal("rotation validation must run before status, description, or rotation RPC calls")
		}
	})

	t.Run("ImportEquivalentAliases", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{"automatic_rotation": "Enabled", "enable_automatic_rotation": "true", "rotation_interval": "7d"})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"automatic_rotation":        cty.StringVal("Enabled"),
			"enable_automatic_rotation": cty.True,
			"rotation_interval":         cty.StringVal("7d"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil {
			t.Fatalf("equivalent imported rotation aliases must be accepted: %v", err)
		}
		if diff != nil && len(diff.Attributes) != 0 {
			t.Fatalf("equivalent imported rotation aliases must converge: %#v", diff.Attributes)
		}
	})

	t.Run("SuspendedAliasDiffs", func(t *testing.T) {
		for _, testCase := range []struct {
			name string
			old  string
			new  string
			want bool
		}{
			{name: "SuspendedToEnabled", old: "Suspended", new: "Enabled", want: true},
			{name: "SuspendedToDisabled", old: "Suspended", new: "Disabled", want: true},
			{name: "SuspendedToEmpty", old: "Suspended", new: "", want: false},
			{name: "EnabledToDisabled", old: "Enabled", new: "Disabled", want: false},
			{name: "DisabledToEnabled", old: "Disabled", new: "Enabled", want: false},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				assert.Equal(t, testCase.want, suppressKmsKeyDeferredRotationDiff("", testCase.old, testCase.new, nil))
			})
		}
	})

	for _, testCase := range []struct {
		name              string
		automatic         string
		enable            bool
		interval          string
		previousOn        bool
		previousAutomatic string
	}{
		{name: "EquivalentEnabled", automatic: "Enabled", enable: true, interval: "7d", previousOn: true},
		{name: "EquivalentDisabledIntervalRemoved", automatic: "Disabled", enable: false, previousOn: false},
		{name: "BooleanIntervalChanged", enable: true, interval: "30d", previousOn: true},
		{name: "BooleanDisabledIntervalRemoved", enable: false, previousOn: false},
		{name: "RotationDisabledToEquivalentEnabled", automatic: "Enabled", enable: true, interval: "30d", previousAutomatic: "Disabled"},
		{name: "RotationDisabledToBooleanTrue", enable: true, interval: "30d", previousAutomatic: "Disabled"},
	} {
		t.Run(testCase.name+"ConvergedWhileDisabled", func(t *testing.T) {
			previousAutomatic := testCase.previousAutomatic
			if previousAutomatic == "" {
				previousAutomatic = "Suspended"
			}
			state := kmsKeyRequestState(map[string]string{
				"automatic_rotation":        previousAutomatic,
				"enable_automatic_rotation": strconv.FormatBool(testCase.previousOn),
				"rotation_interval":         "7d",
				"status":                    "Disabled",
			})
			values := map[string]cty.Value{
				"enable_automatic_rotation": cty.BoolVal(testCase.enable),
				"status":                    cty.StringVal("Disabled"),
			}
			if testCase.automatic != "" {
				values["automatic_rotation"] = cty.StringVal(testCase.automatic)
			}
			if testCase.interval != "" {
				values["rotation_interval"] = cty.StringVal(testCase.interval)
			}
			raw, config := kmsKeyRequestConfig(resource, values)
			diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
			if err != nil {
				t.Fatalf("deferred rotation policy must produce a valid diff: %v", err)
			}
			if previousAutomatic == "Disabled" && testCase.previousOn != testCase.enable {
				if diff == nil || diff.Attributes["enable_automatic_rotation"] == nil {
					t.Fatal("deferred Boolean intent must remain visible while disabled")
				}
				if diff.Attributes["automatic_rotation"] != nil || diff.Attributes["rotation_interval"] != nil {
					t.Fatalf("only the Boolean intent may differ while disabled: %#v", diff.Attributes)
				}
				diff.RawConfig = raw
				capture := &kmsKeyRequestCapture{
					deferred:          true,
					keyState:          "Disabled",
					automaticRotation: "Disabled",
					rotationInterval:  "7d",
				}
				newState, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
				if diags.HasError() {
					t.Fatalf("disabled deferred Boolean apply failed: %v", diags)
				}
				if capture.rotationCalls != 0 {
					t.Fatalf("disabled deferred Boolean apply must not write rotation, got %d", capture.rotationCalls)
				}
				assert.Equal(t, strconv.FormatBool(testCase.enable), newState.Attributes["enable_automatic_rotation"])
				diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
				if err != nil || diff != nil && len(diff.Attributes) != 0 {
					t.Fatalf("deferred Boolean intent must converge after apply: diff=%#v err=%v", diff, err)
				}
				return
			}
			if diff != nil && len(diff.Attributes) != 0 {
				t.Fatalf("deferred rotation policy must converge while disabled: %#v", diff.Attributes)
			}
			if !testCase.enable {
				if diff != nil && diff.Attributes["rotation_interval"] != nil {
					t.Fatal("explicit false must not expose an interval removal write")
				}
				return
			}
			if testCase.interval == "7d" {
				return
			}
			resumeValues := make(map[string]cty.Value, len(values))
			for key, value := range values {
				resumeValues[key] = value
			}
			resumeValues["status"] = cty.StringVal("Enabled")
			raw, config = kmsKeyRequestConfig(resource, resumeValues)
			diff, err = kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
			if err != nil {
				t.Fatalf("re-enable diff must be valid: %v", err)
			}
			if diff == nil || diff.Attributes["rotation_interval"] == nil {
				t.Fatal("re-enable must expose the deferred interval change")
			}
		})
	}

	for _, testCase := range []struct {
		name             string
		statusField      string
		previous         bool
		desired          bool
		legacyAlias      bool
		initialAutomatic string
		configureAlias   bool
		laterTrue        bool
		legacyState      bool
		interval         string
		noRotationCall   bool
	}{
		{name: "RemovedBooleanAliasPriorTrue", statusField: "status", previous: true, desired: true},
		{name: "NoAliasesPriorFalse", statusField: "status", previous: false, desired: false, laterTrue: true},
		{name: "KeyStateLegacyAlias", statusField: "key_state", previous: true, desired: true, legacyAlias: true},
		{name: "KeyStateNoAliases", statusField: "key_state", previous: true, desired: true},
		{name: "IsEnabledLegacyAlias", statusField: "is_enabled", previous: true, desired: true, legacyAlias: true},
		{name: "IsEnabledNoAliases", statusField: "is_enabled", previous: true, desired: true},
		{name: "ImportedDisabledRotationDisabled", statusField: "status", previous: false, desired: true, initialAutomatic: "Disabled", configureAlias: true},
		{name: "StatusDisabledRotationDisabledNoAliases", statusField: "status", previous: true, desired: true, initialAutomatic: "Disabled"},
		{name: "KeyStateDisabledRotationDisabled", statusField: "key_state", previous: true, desired: true, legacyAlias: true, initialAutomatic: "Disabled"},
		{name: "KeyStateDisabledRotationDisabledNoAliases", statusField: "key_state", previous: true, desired: true, initialAutomatic: "Disabled"},
		{name: "IsEnabledDisabledRotationDisabled", statusField: "is_enabled", previous: true, desired: true, legacyAlias: true, initialAutomatic: "Disabled"},
		{name: "IsEnabledDisabledRotationDisabledNoAliases", statusField: "is_enabled", previous: true, desired: true, initialAutomatic: "Disabled"},
		{name: "ExplicitFalseDeferredRemoval", statusField: "status", previous: true, desired: false, configureAlias: true},
		{name: "LegacyMissingStateStatusOnly", statusField: "status", desired: true, legacyState: true, interval: "7d", noRotationCall: true},
		{name: "LegacyMissingStateKeyStateOnly", statusField: "key_state", desired: true, legacyState: true, interval: "7d", noRotationCall: true},
		{name: "LegacyMissingStateIsEnabledOnly", statusField: "is_enabled", desired: true, legacyState: true, interval: "7d", noRotationCall: true},
		{name: "LegacyMissingStateDeferredInterval", statusField: "status", desired: true, legacyState: true},
	} {
		t.Run(testCase.name+"ResumeDeferredInterval", func(t *testing.T) {
			initialAutomatic := testCase.initialAutomatic
			if initialAutomatic == "" {
				initialAutomatic = "Suspended"
			}
			stateAttributes := map[string]string{
				"automatic_rotation": initialAutomatic,
				"rotation_interval":  "7d",
				"status":             "Disabled",
				"key_state":          "Disabled",
				"is_enabled":         "false",
			}
			if !testCase.legacyState {
				stateAttributes["enable_automatic_rotation"] = strconv.FormatBool(testCase.previous)
			}
			state := kmsKeyRequestState(stateAttributes)
			capture := &kmsKeyRequestCapture{
				deferred:          true,
				keyState:          "Disabled",
				automaticRotation: initialAutomatic,
				rotationInterval:  "7d",
			}
			interval := testCase.interval
			if interval == "" {
				interval = "30d"
			}
			values := map[string]cty.Value{"rotation_interval": cty.StringVal(interval)}
			if testCase.legacyAlias {
				values["automatic_rotation"] = cty.StringVal("Enabled")
			}
			if testCase.configureAlias {
				values["enable_automatic_rotation"] = cty.BoolVal(testCase.desired)
			}
			if testCase.statusField == "is_enabled" {
				values[testCase.statusField] = cty.False
			} else {
				values[testCase.statusField] = cty.StringVal("Disabled")
			}
			raw, config := kmsKeyRequestConfig(resource, values)
			diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
			if err != nil {
				t.Fatalf("disabled deferred interval diff must be valid: %v", err)
			}
			if testCase.configureAlias {
				if diff == nil || len(diff.Attributes) == 0 {
					t.Fatal("imported disabled key must expose the explicit Boolean change")
				}
				diff.RawConfig = raw
				newState, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
				if diags.HasError() {
					t.Fatalf("disabled apply must preserve intent without a rotation write: %v", diags)
				}
				if capture.rotationCalls != 0 {
					t.Fatalf("disabled apply must not call UpdateRotationPolicy, got %d", capture.rotationCalls)
				}
				assert.Equal(t, strconv.FormatBool(testCase.desired), newState.Attributes["enable_automatic_rotation"])
				state = newState
			} else if diff != nil && len(diff.Attributes) != 0 {
				t.Fatalf("disabled deferred interval must not schedule a write: %#v", diff.Attributes)
			}

			if testCase.statusField == "is_enabled" {
				values[testCase.statusField] = cty.True
			} else {
				values[testCase.statusField] = cty.StringVal("Enabled")
			}
			raw, config = kmsKeyRequestConfig(resource, values)
			diff, err = kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
			if err != nil || diff == nil {
				t.Fatalf("re-enable diff must be valid and non-empty: %v", err)
			}
			diff.RawConfig = raw
			newState, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
			if diags.HasError() {
				t.Fatalf("re-enable apply failed: %v", diags)
			}
			expectedCalls := 1
			if testCase.noRotationCall {
				expectedCalls = 0
			}
			if capture.rotationCalls != expectedCalls {
				t.Fatalf("unexpected deferred rotation request count: got %d want %d", capture.rotationCalls, expectedCalls)
			}
			want := map[string]string{"EnableAutomaticRotation": strconv.FormatBool(testCase.desired)}
			if testCase.desired {
				want["RotationInterval"] = interval
			}
			if !testCase.noRotationCall {
				assertKmsKeyWire(t, capture.form, want, "EnableAutomaticRotation", "RotationInterval")
			}
			if newState == nil {
				t.Fatal("re-enable apply must return state")
			}
			expectedAutomaticRotation := "Disabled"
			expectedInterval := ""
			if testCase.desired {
				expectedAutomaticRotation = "Enabled"
				expectedInterval = interval
			}
			assert.Equal(t, "Enabled", newState.Attributes["status"])
			assert.Equal(t, expectedAutomaticRotation, newState.Attributes["automatic_rotation"])
			assert.Equal(t, strconv.FormatBool(testCase.desired), newState.Attributes["enable_automatic_rotation"])
			assert.Equal(t, expectedInterval, newState.Attributes["rotation_interval"])
			diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
			if err != nil {
				t.Fatalf("post-resume diff must be valid: %v", err)
			}
			if diff != nil && len(diff.Attributes) != 0 {
				t.Fatalf("post-resume policy must converge: %#v", diff.Attributes)
			}
			if !testCase.laterTrue {
				return
			}

			values["enable_automatic_rotation"] = cty.True
			raw, config = kmsKeyRequestConfig(resource, values)
			diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
			if err != nil || diff == nil {
				t.Fatalf("later true diff must be valid and non-empty: %v", err)
			}
			diff.RawConfig = raw
			newState, diags = resource.Apply(context.Background(), newState, diff, capture.client(t))
			if diags.HasError() {
				t.Fatalf("later true apply failed: %v", diags)
			}
			if capture.rotationCalls != 2 {
				t.Fatalf("expected a second rotation request after enabling, got %d", capture.rotationCalls)
			}
			assertKmsKeyWire(t, capture.form, map[string]string{
				"EnableAutomaticRotation": "true",
				"RotationInterval":        "30d",
			}, "EnableAutomaticRotation", "RotationInterval")
			assert.Equal(t, "30d", newState.Attributes["rotation_interval"])
			diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
			if err != nil || diff != nil && len(diff.Attributes) != 0 {
				t.Fatalf("later true policy must converge: diff=%#v err=%v", diff, err)
			}
		})
	}

	t.Run("ExplicitFalseRetainedInterval", func(t *testing.T) {
		state := kmsKeyRequestState(map[string]string{
			"automatic_rotation":        "Enabled",
			"enable_automatic_rotation": "true",
			"rotation_interval":         "7d",
			"status":                    "Enabled",
			"key_state":                 "Enabled",
			"is_enabled":                "true",
		})
		capture := &kmsKeyRequestCapture{
			deferred:          true,
			keyState:          "Enabled",
			automaticRotation: "Enabled",
			rotationInterval:  "7d",
		}
		values := map[string]cty.Value{
			"enable_automatic_rotation": cty.False,
			"rotation_interval":         cty.StringVal("7d"),
			"status":                    cty.StringVal("Enabled"),
		}
		raw, config := kmsKeyRequestConfig(resource, values)
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil {
			t.Fatalf("explicit false diff must be valid and non-empty: %v", err)
		}
		diff.RawConfig = raw
		newState, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
		if diags.HasError() {
			t.Fatalf("explicit false apply failed: %v", diags)
		}
		assertKmsKeyWire(t, capture.form, map[string]string{"EnableAutomaticRotation": "false"}, "EnableAutomaticRotation", "RotationInterval")
		assert.Equal(t, "Disabled", newState.Attributes["automatic_rotation"])
		assert.Equal(t, "", newState.Attributes["rotation_interval"])
		diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
		if err != nil || diff != nil && len(diff.Attributes) != 0 {
			t.Fatalf("explicit false with retained interval must converge: diff=%#v err=%v", diff, err)
		}

		values["enable_automatic_rotation"] = cty.True
		raw, config = kmsKeyRequestConfig(resource, values)
		diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
		if err != nil || diff == nil {
			t.Fatalf("subsequent true diff must be valid and non-empty: %v", err)
		}
		diff.RawConfig = raw
		newState, diags = resource.Apply(context.Background(), newState, diff, capture.client(t))
		if diags.HasError() {
			t.Fatalf("subsequent true apply failed: %v", diags)
		}
		assertKmsKeyWire(t, capture.form, map[string]string{
			"EnableAutomaticRotation": "true",
			"RotationInterval":        "7d",
		}, "EnableAutomaticRotation", "RotationInterval")
		assert.Equal(t, "7d", newState.Attributes["rotation_interval"])
		diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
		if err != nil || diff != nil && len(diff.Attributes) != 0 {
			t.Fatalf("subsequent true with retained interval must converge: diff=%#v err=%v", diff, err)
		}
	})

	for _, testCase := range []struct {
		name             string
		unknownValues    map[string]cty.Value
		resolvedValue    cty.Value
		alias            string
		expected         bool
		expectedCalls    int
		initialAutomatic string
		previous         bool
	}{
		{
			name:          "UnknownBooleanResolvesTrue",
			unknownValues: map[string]cty.Value{"enable_automatic_rotation": cty.UnknownVal(cty.Bool)},
			resolvedValue: cty.True,
			alias:         "enable_automatic_rotation",
			expected:      true,
			expectedCalls: 1,
		},
		{
			name:             "UnknownBooleanResolvesFalse",
			unknownValues:    map[string]cty.Value{"enable_automatic_rotation": cty.UnknownVal(cty.Bool)},
			resolvedValue:    cty.False,
			alias:            "enable_automatic_rotation",
			expected:         false,
			expectedCalls:    1,
			initialAutomatic: "Enabled",
			previous:         true,
		},
		{
			name:          "UnknownLegacyResolvesEnabled",
			unknownValues: map[string]cty.Value{"automatic_rotation": cty.UnknownVal(cty.String)},
			resolvedValue: cty.StringVal("Enabled"),
			alias:         "automatic_rotation",
			expected:      true,
			expectedCalls: 1,
		},
		{
			name:          "UnknownLegacyResolvesDisabled",
			unknownValues: map[string]cty.Value{"automatic_rotation": cty.UnknownVal(cty.String)},
			resolvedValue: cty.StringVal("Disabled"),
			alias:         "automatic_rotation",
			expected:      false,
			expectedCalls: 0,
		},
	} {
		t.Run(testCase.name+"RetainsInterval", func(t *testing.T) {
			initialAutomatic := testCase.initialAutomatic
			if initialAutomatic == "" {
				initialAutomatic = "Disabled"
			}
			state := kmsKeyRequestState(map[string]string{
				"automatic_rotation":        initialAutomatic,
				"enable_automatic_rotation": strconv.FormatBool(testCase.previous),
				"status":                    "Enabled",
			})
			values := map[string]cty.Value{
				"rotation_interval": cty.StringVal("30d"),
				"status":            cty.StringVal("Enabled"),
			}
			for key, value := range testCase.unknownValues {
				values[key] = value
			}
			raw, config := kmsKeyRequestConfig(resource, values)
			diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
			if err != nil || diff == nil {
				t.Fatalf("unknown rotation diff must be valid and non-empty: %v", err)
			}
			if diff.Attributes["rotation_interval"] == nil {
				t.Fatal("unknown rotation alias must retain the interval diff")
			}
			values[testCase.alias] = testCase.resolvedValue
			raw, config = kmsKeyRequestConfig(resource, values)
			diff = kmsKeyResolvedApplyDiff(t, resource, state, diff, raw, map[string]cty.Value{testCase.alias: testCase.resolvedValue})
			capture := &kmsKeyRequestCapture{
				deferred:          true,
				keyState:          "Enabled",
				automaticRotation: initialAutomatic,
			}
			newState := state
			if diff != nil {
				appliedState, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
				if diags.HasError() {
					t.Fatalf("resolved rotation apply failed: %v", diags)
				}
				newState = appliedState
			}
			if capture.rotationCalls != testCase.expectedCalls {
				t.Fatalf("resolved rotation calls: got %d want %d", capture.rotationCalls, testCase.expectedCalls)
			}
			want := map[string]string{"EnableAutomaticRotation": strconv.FormatBool(testCase.expected)}
			if testCase.expected {
				want["RotationInterval"] = "30d"
			}
			if testCase.expectedCalls > 0 {
				assertKmsKeyWire(t, capture.form, want, "EnableAutomaticRotation", "RotationInterval")
			}
			expectedAutomatic := "Disabled"
			expectedInterval := ""
			if testCase.expected {
				expectedAutomatic = "Enabled"
				expectedInterval = "30d"
			}
			assert.Equal(t, expectedAutomatic, newState.Attributes["automatic_rotation"])
			assert.Equal(t, expectedInterval, newState.Attributes["rotation_interval"])
			diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
			if err != nil || diff != nil && len(diff.Attributes) != 0 {
				t.Fatalf("resolved rotation policy must converge: diff=%#v err=%v", diff, err)
			}
		})
	}

	for _, testCase := range []struct {
		name          string
		statusField   string
		resolved      cty.Value
		expectedCalls int
	}{
		{name: "UnknownStatusResolvesEnabled", statusField: "status", resolved: cty.StringVal("Enabled"), expectedCalls: 1},
		{name: "UnknownStatusResolvesDisabled", statusField: "status", resolved: cty.StringVal("Disabled"), expectedCalls: 0},
		{name: "UnknownKeyStateResolvesEnabled", statusField: "key_state", resolved: cty.StringVal("Enabled"), expectedCalls: 1},
		{name: "UnknownKeyStateResolvesDisabled", statusField: "key_state", resolved: cty.StringVal("Disabled"), expectedCalls: 0},
		{name: "UnknownIsEnabledResolvesTrue", statusField: "is_enabled", resolved: cty.True, expectedCalls: 1},
		{name: "UnknownIsEnabledResolvesFalse", statusField: "is_enabled", resolved: cty.False, expectedCalls: 0},
	} {
		t.Run(testCase.name+"RetainsInterval", func(t *testing.T) {
			state := kmsKeyRequestState(map[string]string{
				"automatic_rotation":        "Suspended",
				"enable_automatic_rotation": "true",
				"rotation_interval":         "7d",
				"status":                    "Disabled",
				"key_state":                 "Disabled",
				"is_enabled":                "false",
			})
			unknownType := cty.String
			if testCase.statusField == "is_enabled" {
				unknownType = cty.Bool
			}
			values := map[string]cty.Value{
				"rotation_interval":  cty.StringVal("30d"),
				testCase.statusField: cty.UnknownVal(unknownType),
			}
			raw, config := kmsKeyRequestConfig(resource, values)
			diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
			if err != nil || diff == nil {
				t.Fatalf("unknown status diff must be valid and non-empty: %v", err)
			}
			if diff.Attributes["rotation_interval"] == nil {
				t.Fatal("unknown key status must retain the interval diff")
			}
			values[testCase.statusField] = testCase.resolved
			raw, config = kmsKeyRequestConfig(resource, values)
			diff = kmsKeyResolvedApplyDiff(t, resource, state, diff, raw, map[string]cty.Value{testCase.statusField: testCase.resolved})
			capture := &kmsKeyRequestCapture{
				deferred:          true,
				keyState:          "Disabled",
				automaticRotation: "Suspended",
				rotationInterval:  "7d",
			}
			newState := state
			if diff != nil {
				appliedState, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
				if diags.HasError() {
					t.Fatalf("resolved status apply failed: %v", diags)
				}
				newState = appliedState
			}
			if capture.rotationCalls != testCase.expectedCalls {
				t.Fatalf("unexpected rotation calls: got %d want %d", capture.rotationCalls, testCase.expectedCalls)
			}
			if testCase.expectedCalls == 1 {
				assertKmsKeyWire(t, capture.form, map[string]string{
					"EnableAutomaticRotation": "true",
					"RotationInterval":        "30d",
				}, "EnableAutomaticRotation", "RotationInterval")
			}
			diff, err = kmsKeyRequestDiff(context.Background(), resource, newState, raw, config)
			if err != nil || diff != nil && len(diff.Attributes) != 0 {
				t.Fatalf("resolved status policy must converge: diff=%#v err=%v", diff, err)
			}
		})
	}

	updateCases := []struct {
		name             string
		state            map[string]string
		values           map[string]cty.Value
		expected         string
		expectedInterval string
	}{
		{
			name:     "TrueToFalse",
			state:    map[string]string{"enable_automatic_rotation": "true", "automatic_rotation": "Enabled", "rotation_interval": "7d"},
			values:   map[string]cty.Value{"enable_automatic_rotation": cty.False, "rotation_interval": cty.StringVal("7d")},
			expected: "false",
		},
		{
			name:             "FalseToTrue",
			state:            map[string]string{"enable_automatic_rotation": "false", "automatic_rotation": "Disabled", "rotation_interval": "7d"},
			values:           map[string]cty.Value{"enable_automatic_rotation": cty.True, "rotation_interval": cty.StringVal("7d")},
			expected:         "true",
			expectedInterval: "7d",
		},
		{
			name:             "IntervalOnlyUsesRemoteState",
			state:            map[string]string{"enable_automatic_rotation": "true", "automatic_rotation": "Enabled", "rotation_interval": "7d"},
			values:           map[string]cty.Value{"rotation_interval": cty.StringVal("30d")},
			expected:         "true",
			expectedInterval: "30d",
		},
		{
			name:             "IntervalOnlyLegacyState",
			state:            map[string]string{"automatic_rotation": "Enabled", "rotation_interval": "7d"},
			values:           map[string]cty.Value{"rotation_interval": cty.StringVal("30d")},
			expected:         "true",
			expectedInterval: "30d",
		},
		{
			name:             "LegacyEnabled",
			state:            map[string]string{"enable_automatic_rotation": "false", "automatic_rotation": "Disabled", "rotation_interval": "7d"},
			values:           map[string]cty.Value{"automatic_rotation": cty.StringVal("Enabled"), "rotation_interval": cty.StringVal("7d")},
			expected:         "true",
			expectedInterval: "7d",
		},
	}
	for _, testCase := range updateCases {
		t.Run("Update"+testCase.name, func(t *testing.T) {
			capture := &kmsKeyRequestCapture{action: "UpdateRotationPolicy"}
			state := kmsKeyRequestState(testCase.state)
			raw, config := kmsKeyRequestConfig(resource, testCase.values)
			diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
			if err != nil || diff == nil {
				t.Fatalf("update diff through public entry failed: %v", err)
			}
			diff.RawConfig = raw
			_, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
			if !diags.HasError() {
				t.Fatal("synthetic update rejection must be surfaced")
			}
			if capture.form == nil {
				t.Fatalf("update did not reach the HTTP endpoint: %v", diags)
			}
			if capture.calls != 1 {
				t.Fatalf("expected exactly one UpdateRotationPolicy request, got %d", capture.calls)
			}
			want := map[string]string{"EnableAutomaticRotation": testCase.expected}
			if testCase.expectedInterval != "" {
				want["RotationInterval"] = testCase.expectedInterval
			}
			assertKmsKeyWire(t, capture.form, want, "EnableAutomaticRotation", "RotationInterval")
		})
	}

	t.Run("SetDeletionProtectionKmsInstanceId", func(t *testing.T) {
		capture := &kmsKeyRequestCapture{action: "SetDeletionProtection"}
		state := kmsKeyRequestState(map[string]string{"deletion_protection": "Disabled", "dkms_instance_id": "kms-software-instance"})
		raw, config := kmsKeyRequestConfig(resource, map[string]cty.Value{
			"deletion_protection": cty.StringVal("Enabled"),
			"dkms_instance_id":    cty.StringVal("kms-software-instance"),
		})
		diff, err := kmsKeyRequestDiff(context.Background(), resource, state, raw, config)
		if err != nil || diff == nil {
			t.Fatalf("deletion protection diff through public entry failed: %v", err)
		}
		diff.RawConfig = raw
		_, diags := resource.Apply(context.Background(), state, diff, capture.client(t))
		if !diags.HasError() {
			t.Fatal("synthetic deletion protection rejection must be surfaced")
		}
		if capture.form == nil {
			t.Fatalf("deletion protection update did not reach the HTTP endpoint: %v", diags)
		}
		assertKmsKeyWire(t, capture.form, map[string]string{
			"KeyId": "MockKeyId", "EnableDeletionProtection": "true", "KmsInstanceId": "kms-software-instance",
		}, "KeyId", "EnableDeletionProtection", "KmsInstanceId")
	})
}

func TestUnitAliCloudKmsKeyRotationRead(t *testing.T) {
	p := unitTestProviderResources()
	resource := p["alicloud_kms_key"]
	rawClient, err := sweep.SharedClientForRegion(os.Getenv("ALICLOUD_REGION"))
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
	}
	rawClient = rawClient.(*tfclient.AliyunClient)

	for _, testCase := range []struct {
		name              string
		automaticRotation string
		keyState          string
		configured        bool
		hasConfig         bool
		previous          bool
		expected          bool
		missingState      bool
	}{
		{name: "Enabled", automaticRotation: "Enabled", configured: true, hasConfig: true, expected: true},
		{name: "Disabled", automaticRotation: "Disabled", configured: false, hasConfig: true, previous: true, expected: false},
		{name: "SuspendedConfiguredTrue", automaticRotation: "Suspended", configured: true, hasConfig: true, previous: false, expected: true},
		{name: "SuspendedConfiguredFalse", automaticRotation: "Suspended", configured: false, hasConfig: true, previous: true, expected: false},
		{name: "SuspendedPreviousTrue", automaticRotation: "Suspended", previous: true, expected: true},
		{name: "SuspendedPreviousFalse", automaticRotation: "Suspended", previous: false, expected: false},
		{name: "SuspendedMissingBooleanState", automaticRotation: "Suspended", missingState: true, expected: true},
		{name: "DisabledKeyRotationDisabledConfiguredTrue", automaticRotation: "Disabled", keyState: "Disabled", configured: true, hasConfig: true, previous: false, expected: true},
		{name: "DisabledKeyRotationDisabledPreviousTrue", automaticRotation: "Disabled", keyState: "Disabled", previous: true, expected: true},
		{name: "DisabledKeyRotationDisabledPreviousFalse", automaticRotation: "Disabled", keyState: "Disabled", previous: false, expected: false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			stateAttributes := map[string]string{"automatic_rotation": testCase.automaticRotation}
			if !testCase.missingState {
				stateAttributes["enable_automatic_rotation"] = strconv.FormatBool(testCase.previous)
			}
			state := kmsKeyRequestState(stateAttributes)
			if testCase.hasConfig {
				raw, _ := kmsKeyRequestConfig(resource, map[string]cty.Value{"enable_automatic_rotation": cty.BoolVal(testCase.configured)})
				state.RawConfig = raw
			}
			d, _ := schema.InternalMap(resource.Schema).Data(state, nil)
			d.SetId("MockKeyId")
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				switch tea.StringValue(action) {
				case "DescribeKey":
					keyState := testCase.keyState
					if keyState == "" {
						keyState = "Enabled"
						if testCase.automaticRotation == "Suspended" {
							keyState = "Disabled"
						}
					}
					return map[string]interface{}{"KeyMetadata": map[string]interface{}{
						"KeyId":             "MockKeyId",
						"KeyState":          keyState,
						"AutomaticRotation": testCase.automaticRotation,
					}}, nil
				case "ListTagResources":
					return map[string]interface{}{"TagResources": map[string]interface{}{"TagResource": []interface{}{}}}, nil
				default:
					return nil, &tea.SDKError{Code: tea.String("UnexpectedAction"), Message: action, StatusCode: tea.Int(400)}
				}
			})
			err := resourceAliCloudKmsKeyRead(d, rawClient)
			patches.Reset()
			assert.NoError(t, err)
			assert.Equal(t, testCase.automaticRotation, d.Get("automatic_rotation"))
			assert.Equal(t, testCase.expected, d.Get("enable_automatic_rotation"))
			assert.Equal(t, "PayAsYouGo", d.Get("payment_type"))
		})
	}
}
