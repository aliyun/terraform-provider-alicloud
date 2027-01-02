// Package threatdetection internal tests. The mock-based TestUnit* tests live here
// (package threatdetection, not threatdetection_test) because they exercise the
// unexported CRUD functions and the resource factories directly.
package threatdetection

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	gomonkey "github.com/agiledragon/gomonkey/v2"
	client "github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	tea "github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	terraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	assert "github.com/stretchr/testify/assert"
)

// Provider builds a partial *schema.Provider from the threatdetection
// ServicePackage factories, mirroring the root sdkv2.Provider() test entrypoint
// for the mock-based TestUnit tests. Defined in the internal test package so the
// tests can reach the unexported CRUD functions directly.
func Provider() *schema.Provider {
	p := &schema.Provider{
		ResourcesMap:   map[string]*schema.Resource{},
		DataSourcesMap: map[string]*schema.Resource{},
	}
	sp := ServicePackage()
	for _, r := range sp.SDKResources {
		p.ResourcesMap[r.TypeName] = r.Factory()
	}
	for _, d := range sp.SDKDataSources {
		p.DataSourcesMap[d.TypeName] = d.Factory()
	}
	return p
}

var threatdetectionUnitTestEndpoints sync.Map
var threatdetectionUnitTestSignVersion sync.Map

// threatdetectionTestClientForRegion mirrors the external sweeper client builder
// (helpers_test.go) for the internal TestUnit mock tests; the external one is not
// reachable from this internal test package. Returns interface{} to match the
// root sharedClientForRegion signature so existing test bodies compile unchanged.
func threatdetectionTestClientForRegion(region string) (interface{}, error) {
	var accessKey, secretKey string
	if accessKey = os.Getenv("ALICLOUD_ACCESS_KEY"); accessKey == "" {
		return nil, fmt.Errorf("empty ALICLOUD_ACCESS_KEY")
	}
	if secretKey = os.Getenv("ALICLOUD_SECRET_KEY"); secretKey == "" {
		return nil, fmt.Errorf("empty ALICLOUD_SECRET_KEY")
	}
	securityToken := os.Getenv("ALICLOUD_SECURITY_TOKEN")
	conf := config.Config{
		Region:      config.Region(region),
		RegionId:    region,
		AccessKey:   accessKey,
		SecretKey:   secretKey,
		Protocol:    "HTTPS",
		Endpoints:   &threatdetectionUnitTestEndpoints,
		SignVersion: &threatdetectionUnitTestSignVersion,
	}
	if securityToken != "" {
		conf.SecurityToken = securityToken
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
	return tfclient.NewClient(&conf)
}

func TestUnitAlicloudSASGroup(t *testing.T) {
	p := Provider().ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_security_center_group"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_security_center_group"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	err := dCreate.Set("group_name", "group_name")
	assert.Nil(t, err)
	err = d.Set("group_name", "group_name")
	assert.Nil(t, err)
	err = dCreate.Set("group_id", "group_id")
	assert.Nil(t, err)
	err = d.Set("group_id", "group_id")
	assert.Nil(t, err)
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := threatdetectionTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"Groups": []interface{}{
			map[string]interface{}{
				"GroupName": "group_name",
				"GroupId":   "MockGroupId",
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
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_security_center_group", "MockGroupId"))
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
			result["GroupId"] = "MockGroupId"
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
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewSasClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudSecurityCenterGroupCreate(d, rawClient)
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
		err := resourceAlicloudSecurityCenterGroupCreate(d, rawClient)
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
		err := resourceAlicloudSecurityCenterGroupCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("MockGroupId")
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewSasClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceAlicloudSecurityCenterGroupUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateCreateOrUpdateAssetGroupAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"group_name"} {
			switch p["alicloud_security_center_group"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_security_center_group"].Schema).Data(nil, diff)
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
		err := resourceAlicloudSecurityCenterGroupUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateCreateOrUpdateAssetGroupNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"group_name"} {
			switch p["alicloud_security_center_group"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_security_center_group"].Schema).Data(nil, diff)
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
		err := resourceAlicloudSecurityCenterGroupUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewSasClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudSecurityCenterGroupDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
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
		err := resourceAlicloudSecurityCenterGroupDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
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
		err := resourceAlicloudSecurityCenterGroupDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadDescribeAllGroupsNotFound", func(t *testing.T) {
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
		err := resourceAlicloudSecurityCenterGroupRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})

	t.Run("ReadDescribeAllGroupsAbnormal", func(t *testing.T) {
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
		err := resourceAlicloudSecurityCenterGroupRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

func TestUnitAlicloudSASServiceLinkedRole(t *testing.T) {
	p := Provider().ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_security_center_service_linked_role"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_security_center_service_linked_role"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	err := dCreate.Set("status", true)
	assert.Nil(t, err)
	err = d.Set("status", true)
	assert.Nil(t, err)
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := threatdetectionTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"RoleStatus": map[string]interface{}{
			"Status":      true,
			"ProductName": "product_name",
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
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_security_center_service_linked_role", "AliyunServiceRolePolicyForSas"))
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
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewSasClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudSecurityCenterServiceLinkedRoleCreate(d, rawClient)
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
		err := resourceAlicloudSecurityCenterServiceLinkedRoleCreate(d, rawClient)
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
		err := resourceAlicloudSecurityCenterServiceLinkedRoleCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("AliyunServiceRolePolicyForSas")

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewResourcemanagerClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAlicloudSecurityCenterServiceLinkedRoleDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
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
		err := resourceAlicloudSecurityCenterServiceLinkedRoleDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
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
		err := resourceAlicloudSecurityCenterServiceLinkedRoleDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadDescribeSecurityCenterServiceLinkedRoleNotFound", func(t *testing.T) {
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
		err := resourceAlicloudSecurityCenterServiceLinkedRoleRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeSecurityCenterServiceLinkedRoleAbnormal", func(t *testing.T) {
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
		err := resourceAlicloudSecurityCenterServiceLinkedRoleRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

func TestUnitThreatDetectionCheckConfigSelectedChecksDiff(t *testing.T) {
	pair := func(check, section interface{}) interface{} {
		return map[string]interface{}{"check_id": check, "section_id": section}
	}
	a, b, c := pair(848, 62), pair(648, 68), pair(848, 68)
	cases := []struct {
		name     string
		old, new interface{}
		changed  bool
	}{
		{"configured order change", []interface{}{a, b}, []interface{}{b, a}, true},
		{"same check different section", []interface{}{a, c}, []interface{}{c, a}, true},
		{"duplicate pairs", []interface{}{a, a, b}, []interface{}{b, a, a}, true},
		{"duplicate count changed", []interface{}{a, a, b}, []interface{}{a, b, b}, true},
		{"addition", []interface{}{a}, []interface{}{a, b}, true},
		{"removal", []interface{}{a, b}, []interface{}{b}, true},
		{"value change", []interface{}{a, b}, []interface{}{a, c}, true},
		{"clear", []interface{}{a, b}, []interface{}{}, true},
		{"empty", []interface{}{}, []interface{}{}, false},
		{"whole list unknown", []interface{}{a, b}, "74D93920-ED26-11E3-AC10-0800200C9A66", true},
		{"unknown reordered members", []interface{}{pair(0, 62), b}, []interface{}{b, pair("74D93920-ED26-11E3-AC10-0800200C9A66", 62)}, true},
		// The SDK returns no diff when an unknown integer normalizes to the
		// existing zero before comparing the list. Preserve that SDK baseline.
		{"unknown zero", []interface{}{pair(0, 62), b}, []interface{}{pair("74D93920-ED26-11E3-AC10-0800200C9A66", 62), b}, false},
		{"unknown section zero", []interface{}{pair(848, 0), b}, []interface{}{pair(848, "74D93920-ED26-11E3-AC10-0800200C9A66"), b}, false},
		{"unknown check", []interface{}{a, b}, []interface{}{pair("74D93920-ED26-11E3-AC10-0800200C9A66", 62), b}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := resourceAliCloudThreatDetectionCheckConfig()
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"selected_checks":   tc.old,
				"cycle_days":        []interface{}{7, 1, 2},
				"start_time":        12,
				"end_time":          18,
				"enable_auto_check": true,
				"enable_add_check":  true,
			})
			d.SetId("check-config")
			diff, err := r.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(map[string]interface{}{"selected_checks": tc.new}), nil)
			if err != nil {
				t.Fatal(err)
			}
			changed := diff != nil && !diff.Empty()
			if changed != tc.changed {
				t.Fatalf("changed=%v want=%v diff=%#v", changed, tc.changed, diff)
			}
			if tc.name == "unknown reordered members" {
				for key, want := range map[string]string{"selected_checks.0.section_id": "68", "selected_checks.1.section_id": "62"} {
					if diff == nil || diff.Attributes[key] == nil || diff.Attributes[key].New != want {
						t.Fatalf("known section diff suppressed: %s want %s diff=%#v", key, want, diff)
					}
				}
			}
		})
	}
}

func TestUnitThreatDetectionCheckConfigReadOrder(t *testing.T) {
	pair := func(check, section interface{}) map[string]interface{} {
		return map[string]interface{}{"check_id": check, "section_id": section}
	}
	a, b, c := pair(848, 62), pair(648, 68), pair(848, 68)
	remote := []map[string]interface{}{b, c, a, a}
	got := threatDetectionCheckConfigOrder(remote, []interface{}{a, a, b, pair(999, 62)})
	want := []map[string]interface{}{a, a, b, c}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got=%v want=%v", got, want)
	}
	// API numbers arrive as float64, whereas persisted schema integers are ints.
	got = threatDetectionCheckConfigOrder([]map[string]interface{}{pair(float64(648), float64(68)), pair(float64(848), float64(62))}, []interface{}{a, b})
	if got[0]["check_id"] != float64(848) {
		t.Fatalf("API numeric values were not matched: %v", got)
	}
	if got := threatDetectionCheckConfigOrder(nil, []interface{}{a}); len(got) != 0 {
		t.Fatalf("removed member retained: %v", got)
	}
}

type checkConfigCall struct {
	action string
	form   map[string]string
	keys   []string
}

// checkConfigMock is an isolated HTTP fixture for the ThreatDetection
// CheckConfig singleton: it serves GetCallerIdentity, GetCheckConfig and
// ChangeCheckConfig and tracks the remote selection and schedule so tests can
// assert request payloads, write counts and failure states.
type checkConfigMock struct {
	mu                        sync.Mutex
	checks                    []string
	allChecks                 []string
	cycleDays                 []int
	startTime                 int
	endTime                   int
	enableAutoCheck           bool
	enableAddCheck            bool
	calls                     []checkConfigCall
	getFailuresLeft           int
	getFailCode               string
	getFailAt                 int
	getCalls                  int
	changeFailuresLeft        int
	changeFailAt              int
	changeFailFrom            int
	changeFailAfterApplyAt    int
	changeFailAfterApplyUntil int
	changeFailStatus          int
	changeFailCode            string
	changeFailMessage         string
	stsFailuresLeft           int
	stsCalls                  int
	changeCalls               int
	configureAllCalls         int
	systemConfigCalls         int
}

func newCheckConfigMock() *checkConfigMock {
	return &checkConfigMock{
		checks:          []string{"848:62", "648:68"},
		allChecks:       []string{"848:62", "648:68", "370:515"},
		cycleDays:       []int{7, 1, 2},
		startTime:       12,
		endTime:         18,
		enableAutoCheck: true,
		enableAddCheck:  true,
	}
}

func (m *checkConfigMock) parseCall(r *http.Request) checkConfigCall {
	call := checkConfigCall{action: r.Form.Get("Action"), form: map[string]string{}}
	for key, values := range r.Form {
		call.keys = append(call.keys, key)
		if len(values) > 0 {
			call.form[key] = values[0]
		}
	}
	sort.Strings(call.keys)
	return call
}

func (m *checkConfigMock) failResponse(w http.ResponseWriter, code string) {
	w.WriteHeader(http.StatusBadRequest)
	_, _ = w.Write([]byte(fmt.Sprintf(`{"Code":%q,"Message":"mock failure"}`, code)))
}

func (m *checkConfigMock) handler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
			return
		}
		call := m.parseCall(r)
		w.Header().Set("Content-Type", "application/json")
		switch call.action {
		case "GetCallerIdentity":
			m.mu.Lock()
			m.stsCalls++
			m.calls = append(m.calls, call)
			fail := m.stsFailuresLeft != 0
			if m.stsFailuresLeft > 0 {
				m.stsFailuresLeft--
			}
			m.mu.Unlock()
			if fail {
				m.failResponse(w, "InvalidAccessKeyId.NotFound")
				return
			}
			_, _ = w.Write([]byte(`{"AccountId":"1000000000000000","RequestId":"mock-request-id"}`))
		case "GetCheckConfig":
			m.mu.Lock()
			m.calls = append(m.calls, call)
			m.getCalls++
			fail := m.getFailuresLeft != 0 || m.getFailAt > 0 && m.getCalls == m.getFailAt
			if m.getFailuresLeft > 0 {
				m.getFailuresLeft--
			}
			code := m.getFailCode
			checks := append([]string(nil), m.checks...)
			cycleDays := append([]int(nil), m.cycleDays...)
			startTime, endTime := m.startTime, m.endTime
			autoCheck, addCheck := m.enableAutoCheck, m.enableAddCheck
			m.mu.Unlock()
			if fail {
				if code == "" {
					code = "IllegalParam"
				}
				m.failResponse(w, code)
				return
			}
			selections := make([]string, 0, len(checks))
			for _, pair := range checks {
				parts := strings.SplitN(pair, ":", 2)
				selections = append(selections, fmt.Sprintf(`{"CheckId":%s,"SectionId":%s}`, parts[0], parts[1]))
			}
			days := make([]string, 0, len(cycleDays))
			for _, day := range cycleDays {
				days = append(days, strconv.Itoa(day))
			}
			_, _ = w.Write([]byte(fmt.Sprintf(`{"Exists":true,"IsDefault":true,"EnableAddCheck":%t,"EnableAutoCheck":%t,"EndTime":%d,"StartTime":%d,"CycleDays":[%s],"SelectedChecks":[%s]}`,
				addCheck, autoCheck, endTime, startTime, strings.Join(days, ","), strings.Join(selections, ","))))
		case "ChangeCheckConfig":
			m.mu.Lock()
			m.calls = append(m.calls, call)
			m.changeCalls++
			fail := m.changeFailuresLeft != 0 || m.changeFailAt > 0 && m.changeCalls == m.changeFailAt || m.changeFailFrom > 0 && m.changeCalls >= m.changeFailFrom
			failAfterApply := m.changeFailAfterApplyAt > 0 && m.changeCalls == m.changeFailAfterApplyAt || m.changeFailAfterApplyUntil > 0 && m.changeCalls <= m.changeFailAfterApplyUntil
			if m.changeFailuresLeft > 0 {
				m.changeFailuresLeft--
			}
			failStatus, failCode, failMessage := m.changeFailStatus, m.changeFailCode, m.changeFailMessage
			if !fail {
				if call.form["Configure"] == "all" {
					m.configureAllCalls++
					m.checks = append([]string(nil), m.allChecks...)
				}
				if call.form["SystemConfig"] == "true" {
					m.systemConfigCalls++
					m.checks = append([]string(nil), m.allChecks...)
				}
				if value, ok := call.form["StartTime"]; ok {
					m.startTime, _ = strconv.Atoi(value)
				}
				if value, ok := call.form["EndTime"]; ok {
					m.endTime, _ = strconv.Atoi(value)
				}
				if value, ok := call.form["EnableAutoCheck"]; ok {
					m.enableAutoCheck, _ = strconv.ParseBool(value)
				}
				if value, ok := call.form["EnableAddCheck"]; ok {
					m.enableAddCheck, _ = strconv.ParseBool(value)
				}
				if _, ok := call.form["CycleDays.1"]; ok {
					days := make([]int, 0)
					for i := 1; ; i++ {
						value, ok := call.form[fmt.Sprintf("CycleDays.%d", i)]
						if !ok {
							break
						}
						day, _ := strconv.Atoi(value)
						days = append(days, day)
					}
					m.cycleDays = days
				}
				removed := map[string]bool{}
				for i := 1; ; i++ {
					checkId, ok := call.form[fmt.Sprintf("RemovedCheck.%d.CheckId", i)]
					if !ok {
						break
					}
					removed[fmt.Sprintf("%s:%s", checkId, call.form[fmt.Sprintf("RemovedCheck.%d.SectionId", i)])] = true
				}
				kept := make([]string, 0, len(m.checks))
				for _, pair := range m.checks {
					if !removed[pair] {
						kept = append(kept, pair)
					}
				}
				for i := 1; ; i++ {
					checkId, ok := call.form[fmt.Sprintf("AddedCheck.%d.CheckId", i)]
					if !ok {
						break
					}
					pair := fmt.Sprintf("%s:%s", checkId, call.form[fmt.Sprintf("AddedCheck.%d.SectionId", i)])
					found := false
					for _, existing := range kept {
						if existing == pair {
							found = true
							break
						}
					}
					if !found {
						kept = append(kept, pair)
					}
				}
				m.checks = kept
			}
			m.mu.Unlock()
			if fail || failAfterApply {
				if failStatus != 0 {
					if failCode == "" {
						failCode = "InternalError"
					}
					w.WriteHeader(failStatus)
					_, _ = w.Write([]byte(fmt.Sprintf(`{"Code":%q,"Message":%q}`, failCode, failMessage)))
					return
				}
				m.failResponse(w, "IllegalParam")
				return
			}
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected action %q", call.action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}
}

func (m *checkConfigMock) resetCalls() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = nil
	m.changeCalls = 0
	m.getCalls = 0
	m.stsCalls = 0
	m.configureAllCalls = 0
	m.systemConfigCalls = 0
}

func (m *checkConfigMock) snapshotCalls() []checkConfigCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]checkConfigCall(nil), m.calls...)
}

func (m *checkConfigMock) selection() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.checks...)
}

func checkConfigCallsByAction(calls []checkConfigCall, action string) []checkConfigCall {
	matched := make([]checkConfigCall, 0)
	for _, call := range calls {
		if call.action == action {
			matched = append(matched, call)
		}
	}
	return matched
}

func checkConfigCallHasPrefix(call checkConfigCall, prefix string) bool {
	for _, key := range call.keys {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

func newCheckConfigClient(t *testing.T, mock *checkConfigMock, accountId string) *tfclient.AliyunClient {
	t.Helper()
	for _, proxy := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(proxy, "")
	}
	server := httptest.NewServer(mock.handler(t))
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	c, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", AccountId: accountId,
		Protocol: "http", Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		StsEndpoint: endpoint,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("sas", endpoint)
	return c
}

func checkConfigBaseConfig(extra map[string]interface{}) map[string]interface{} {
	cfg := map[string]interface{}{
		"enable_auto_check": true,
		"enable_add_check":  true,
		"start_time":        12,
		"end_time":          18,
		"cycle_days":        []interface{}{7, 1, 2},
	}
	for key, value := range extra {
		cfg[key] = value
	}
	return cfg
}

func checkConfigSelection(pairs ...[2]int) []interface{} {
	result := make([]interface{}, 0, len(pairs))
	for _, pair := range pairs {
		result = append(result, map[string]interface{}{"check_id": pair[0], "section_id": pair[1]})
	}
	return result
}

func checkConfigRawConfig(t *testing.T, r *schema.Resource, cfg map[string]interface{}) cty.Value {
	t.Helper()
	ty := r.CoreConfigSchema().ImpliedType()
	attrs := make(map[string]cty.Value, len(ty.AttributeTypes()))
	for name, attrType := range ty.AttributeTypes() {
		raw, ok := cfg[name]
		if !ok || raw == nil {
			// Terraform encodes a nested block with zero blocks as an empty list,
			// while an omitted plain attribute is null.
			if attrType.IsListType() && attrType.ElementType().IsObjectType() {
				attrs[name] = cty.ListValEmpty(attrType.ElementType())
				continue
			}
			attrs[name] = cty.NullVal(attrType)
			continue
		}
		attrs[name] = checkConfigCtyValue(t, name, raw, attrType)
	}
	return cty.ObjectVal(attrs)
}

func checkConfigCtyValue(t *testing.T, name string, raw interface{}, ty cty.Type) cty.Value {
	t.Helper()
	switch {
	case ty.Equals(cty.String):
		value, ok := raw.(string)
		if !ok {
			t.Fatalf("attribute %s: want string, got %T", name, raw)
		}
		return cty.StringVal(value)
	case ty.Equals(cty.Bool):
		value, ok := raw.(bool)
		if !ok {
			t.Fatalf("attribute %s: want bool, got %T", name, raw)
		}
		return cty.BoolVal(value)
	case ty.Equals(cty.Number):
		switch value := raw.(type) {
		case int:
			return cty.NumberIntVal(int64(value))
		case int64:
			return cty.NumberIntVal(value)
		case float64:
			return cty.NumberFloatVal(value)
		default:
			t.Fatalf("attribute %s: want number, got %T", name, raw)
			return cty.NullVal(ty)
		}
	case ty.IsListType():
		slice := reflect.ValueOf(raw)
		if slice.Kind() != reflect.Slice {
			t.Fatalf("attribute %s: want slice, got %T", name, raw)
		}
		if slice.Len() == 0 {
			return cty.ListValEmpty(ty.ElementType())
		}
		values := make([]cty.Value, 0, slice.Len())
		for i := 0; i < slice.Len(); i++ {
			values = append(values, checkConfigCtyValue(t, name, slice.Index(i).Interface(), ty.ElementType()))
		}
		return cty.ListVal(values)
	case ty.IsObjectType():
		object, ok := raw.(map[string]interface{})
		if !ok {
			t.Fatalf("attribute %s: want object, got %T", name, raw)
		}
		attrs := make(map[string]cty.Value, len(ty.AttributeTypes()))
		for attrName, attrType := range ty.AttributeTypes() {
			value, ok := object[attrName]
			if !ok || value == nil {
				attrs[attrName] = cty.NullVal(attrType)
				continue
			}
			attrs[attrName] = checkConfigCtyValue(t, name+"."+attrName, value, attrType)
		}
		return cty.ObjectVal(attrs)
	default:
		t.Fatalf("attribute %s: unsupported cty type %s", name, ty.FriendlyName())
		return cty.NullVal(ty)
	}
}

func checkConfigDiff(t *testing.T, r *schema.Resource, c *tfclient.AliyunClient, state *terraform.InstanceState, cfg map[string]interface{}) (*terraform.InstanceDiff, error) {
	t.Helper()
	// Terraform always supplies the prior state together with the raw config in
	// PlanResourceChange; mirror that so CustomizeDiff reads RawConfig.
	planState := &terraform.InstanceState{Attributes: map[string]string{}}
	if state != nil {
		planState = state.DeepCopy()
	}
	planState.RawConfig = checkConfigRawConfig(t, r, cfg)
	return r.Diff(context.Background(), planState, terraform.NewResourceConfigRaw(cfg), c)
}

func checkConfigApplyDiags(t *testing.T, r *schema.Resource, c *tfclient.AliyunClient, state *terraform.InstanceState, cfg map[string]interface{}) (*terraform.InstanceState, diag.Diagnostics) {
	t.Helper()
	diff, err := checkConfigDiff(t, r, c, state, cfg)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	if diff == nil {
		diff = terraform.NewInstanceDiff()
		diff.Attributes = map[string]*terraform.ResourceAttrDiff{}
	}
	diff.RawConfig = checkConfigRawConfig(t, r, cfg)
	return r.Apply(context.Background(), state, diff, c)
}

func checkConfigApply(t *testing.T, r *schema.Resource, c *tfclient.AliyunClient, state *terraform.InstanceState, cfg map[string]interface{}) (*terraform.InstanceState, bool) {
	t.Helper()
	newState, diags := checkConfigApplyDiags(t, r, c, state, cfg)
	return newState, diags.HasError()
}

func checkConfigMustDiff(t *testing.T, r *schema.Resource, c *tfclient.AliyunClient, state *terraform.InstanceState, cfg map[string]interface{}) *terraform.InstanceDiff {
	t.Helper()
	diff, err := checkConfigDiff(t, r, c, state, cfg)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatalf("expected a non-empty diff for %v", cfg)
	}
	diff.RawConfig = checkConfigRawConfig(t, r, cfg)
	return diff
}

func TestUnitThreatDetectionCheckConfigSelectionDelta(t *testing.T) {
	remotePair := func(check, section interface{}) interface{} {
		return map[string]interface{}{"CheckId": check, "SectionId": section}
	}
	desiredPair := func(check, section interface{}) interface{} {
		return map[string]interface{}{"check_id": check, "section_id": section}
	}
	cases := []struct {
		name            string
		remote, desired []interface{}
		removed, added  []interface{}
	}{
		{
			name:    "clear all",
			remote:  []interface{}{remotePair(float64(648), float64(68)), remotePair(float64(848), float64(62))},
			desired: []interface{}{},
			removed: []interface{}{remotePair(float64(648), float64(68)), remotePair(float64(848), float64(62))},
			added:   []interface{}{},
		},
		{
			name:    "replace keeps both lists",
			remote:  []interface{}{remotePair(float64(648), float64(68))},
			desired: []interface{}{desiredPair(370, 515)},
			removed: []interface{}{remotePair(float64(648), float64(68))},
			added:   []interface{}{remotePair(370, 515)},
		},
		{
			name:    "identical selection",
			remote:  []interface{}{remotePair(float64(648), float64(68))},
			desired: []interface{}{desiredPair(648, 68)},
			removed: []interface{}{},
			added:   []interface{}{},
		},
		{
			name:    "same check different section",
			remote:  []interface{}{remotePair(float64(648), float64(68)), remotePair(float64(648), float64(515))},
			desired: []interface{}{desiredPair(648, 68)},
			removed: []interface{}{remotePair(float64(648), float64(515))},
			added:   []interface{}{},
		},
		{
			name:    "duplicate remote member removed once",
			remote:  []interface{}{remotePair(float64(648), float64(68)), remotePair(float64(648), float64(68))},
			desired: []interface{}{desiredPair(648, 68)},
			removed: []interface{}{remotePair(float64(648), float64(68))},
			added:   []interface{}{},
		},
		{
			name:    "duplicate desired member added once",
			remote:  []interface{}{remotePair(float64(648), float64(68))},
			desired: []interface{}{desiredPair(648, 68), desiredPair(648, 68)},
			removed: []interface{}{},
			added:   []interface{}{remotePair(648, 68)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			removed, added := threatDetectionCheckConfigSelectionDelta(tc.remote, tc.desired)
			if !reflect.DeepEqual(removed, tc.removed) {
				t.Fatalf("removed = %v, want %v", removed, tc.removed)
			}
			if !reflect.DeepEqual(added, tc.added) {
				t.Fatalf("added = %v, want %v", added, tc.added)
			}
		})
	}
}

func TestUnitThreatDetectionCheckConfigSingleWrite(t *testing.T) {
	r := resourceAliCloudThreatDetectionCheckConfig()

	t.Run("create and update send the selection delta in one request", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68}, [2]int{370, 515})})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil || state.ID != "1000000000000000" {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("create ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if changes[0].form["RemovedCheck.1.CheckId"] != "848" || changes[0].form["RemovedCheck.1.SectionId"] != "62" {
			t.Fatalf("create RemovedCheck payload = %v", changes[0].form)
		}
		if changes[0].form["AddedCheck.1.CheckId"] != "370" || changes[0].form["AddedCheck.1.SectionId"] != "515" {
			t.Fatalf("create AddedCheck payload = %v", changes[0].form)
		}
		if checkConfigCallHasPrefix(changes[0], "AddedCheck.2") || checkConfigCallHasPrefix(changes[0], "RemovedCheck.2") {
			t.Fatalf("unexpected extra selection items: %v", changes[0].keys)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68", "370:515"}) {
			t.Fatalf("remote selection after create = %v", got)
		}
		if got := state.Attributes["selected_checks.#"]; got != "2" {
			t.Fatalf("state selected_checks.# = %q, want 2", got)
		}

		mock.resetCalls()
		cfgRemove := checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{370, 515})})
		updatedState, failed := checkConfigApply(t, r, c, state, cfgRemove)
		if failed || updatedState == nil {
			t.Fatalf("update failed: state=%v failed=%v", updatedState, failed)
		}
		changes = checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("update ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if changes[0].form["RemovedCheck.1.CheckId"] != "648" || changes[0].form["RemovedCheck.1.SectionId"] != "68" {
			t.Fatalf("update RemovedCheck payload = %v", changes[0].form)
		}
		if checkConfigCallHasPrefix(changes[0], "AddedCheck") || checkConfigCallHasPrefix(changes[0], "RemovedCheck.2") {
			t.Fatalf("removal-only update sent unexpected selection fields: %v", changes[0].keys)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"370:515"}) {
			t.Fatalf("remote selection after update = %v", got)
		}

		mock.resetCalls()
		cfgReplace := checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})})
		replacedState, failed := checkConfigApply(t, r, c, updatedState, cfgReplace)
		if failed || replacedState == nil {
			t.Fatalf("replace update failed: state=%v failed=%v", replacedState, failed)
		}
		changes = checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("replace ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if changes[0].form["RemovedCheck.1.CheckId"] != "370" || changes[0].form["RemovedCheck.1.SectionId"] != "515" {
			t.Fatalf("replace RemovedCheck payload = %v", changes[0].form)
		}
		if changes[0].form["AddedCheck.1.CheckId"] != "648" || changes[0].form["AddedCheck.1.SectionId"] != "68" {
			t.Fatalf("replace AddedCheck payload = %v", changes[0].form)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("remote selection after replace = %v", got)
		}
		secondDiff, err := checkConfigDiff(t, r, c, replacedState, cfgReplace)
		if err != nil {
			t.Fatalf("second diff failed: %v", err)
		}
		if secondDiff != nil && !secondDiff.Empty() {
			t.Fatalf("second plan is not empty: %#v", secondDiff)
		}
	})

	t.Run("clear_selected_checks clears the remote selection", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.checks = []string{"648:68"}
		c := newCheckConfigClient(t, mock, "1000000000000000")
		state, failed := checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		mock.resetCalls()
		cfgClear := checkConfigBaseConfig(map[string]interface{}{"clear_selected_checks": true})
		clearedState, failed := checkConfigApply(t, r, c, state, cfgClear)
		if failed || clearedState == nil {
			t.Fatalf("clear failed: state=%v failed=%v", clearedState, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("clear ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if changes[0].form["RemovedCheck.1.CheckId"] != "648" || changes[0].form["RemovedCheck.1.SectionId"] != "68" {
			t.Fatalf("clear RemovedCheck payload = %v", changes[0].form)
		}
		for _, absent := range []string{"AddedCheck", "Configure", "SystemConfig"} {
			if checkConfigCallHasPrefix(changes[0], absent) {
				t.Fatalf("clear request carried %s: %v", absent, changes[0].keys)
			}
		}
		if checkConfigCallHasPrefix(changes[0], "RemovedCheck.2") {
			t.Fatalf("unexpected extra selection fields: %v", changes[0].keys)
		}
		if got := mock.selection(); len(got) != 0 {
			t.Fatalf("remote selection after clear = %v", got)
		}
		if got := clearedState.Attributes["selected_checks.#"]; got != "0" && got != "" {
			t.Fatalf("state selected_checks.# = %q, want empty", got)
		}
		secondDiff, err := checkConfigDiff(t, r, c, clearedState, cfgClear)
		if err != nil {
			t.Fatalf("second diff failed: %v", err)
		}
		if secondDiff != nil && !secondDiff.Empty() {
			t.Fatalf("plan after clear is not empty: %#v", secondDiff)
		}

		mock.resetCalls()
		cfgUpdate := checkConfigBaseConfig(map[string]interface{}{"clear_selected_checks": true, "enable_add_check": false})
		updatedState, failed := checkConfigApply(t, r, c, clearedState, cfgUpdate)
		if failed || updatedState == nil {
			t.Fatalf("unrelated update failed: state=%v failed=%v", updatedState, failed)
		}
		changes = checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("unrelated update calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if checkConfigCallHasPrefix(changes[0], "RemovedCheck") || checkConfigCallHasPrefix(changes[0], "AddedCheck") {
			t.Fatalf("unchanged clear flag resent selection write: %v", changes[0].keys)
		}
		if got := changes[0].form["EnableAddCheck"]; got != "false" {
			t.Fatalf("unrelated update EnableAddCheck = %q", got)
		}
	})

	t.Run("clear_selected_checks clears on create", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{"clear_selected_checks": true})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("create ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if changes[0].form["RemovedCheck.1.CheckId"] != "848" || changes[0].form["RemovedCheck.1.SectionId"] != "62" {
			t.Fatalf("create clear RemovedCheck payload = %v", changes[0].form)
		}
		if changes[0].form["RemovedCheck.2.CheckId"] != "648" || changes[0].form["RemovedCheck.2.SectionId"] != "68" {
			t.Fatalf("create clear RemovedCheck payload = %v", changes[0].form)
		}
		if checkConfigCallHasPrefix(changes[0], "AddedCheck") {
			t.Fatalf("create clear sent AddedCheck: %v", changes[0].keys)
		}
		if got := mock.selection(); len(got) != 0 {
			t.Fatalf("remote selection after create clear = %v", got)
		}
	})

	t.Run("clear with system_config aborts before writing", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.checks = []string{"648:68"}
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfgCreate := checkConfigBaseConfig(map[string]interface{}{
			"system_config":   true,
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, failed := checkConfigApply(t, r, c, nil, cfgCreate)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		mock.resetCalls()

		withoutPlanGuard := *r
		withoutPlanGuard.CustomizeDiff = nil
		cfgClear := checkConfigBaseConfig(map[string]interface{}{
			"clear_selected_checks": true,
			"system_config":         true,
		})
		diff := checkConfigMustDiff(t, &withoutPlanGuard, c, state, cfgClear)
		_, diags := r.Apply(context.Background(), state, diff, c)
		if !diags.HasError() {
			t.Fatal("expected clear with system_config = true to fail")
		}
		if calls := mock.snapshotCalls(); len(calls) != 0 {
			t.Fatalf("unsafe clear issued remote calls: %v", calls)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("remote selection changed on rejected clear: %v", got)
		}
	})

	t.Run("selection read failure aborts before writing", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		state, failed := checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		mock.resetCalls()
		mock.mu.Lock()
		mock.getFailuresLeft = 1
		mock.mu.Unlock()
		cfgNext := checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{370, 515})})
		_, failed = checkConfigApply(t, r, c, state, cfgNext)
		if !failed {
			t.Fatal("expected apply error when GetCheckConfig fails before the selection write")
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 0 {
			t.Fatalf("write was sent despite selection read failure: %v", changes)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("remote selection changed on failed read: %v", got)
		}
	})

	t.Run("write failure reports error without partial selection and preserves the management id", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		mock.mu.Lock()
		mock.changeFailuresLeft = 1
		mock.mu.Unlock()
		state, failed := checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		if !failed {
			t.Fatal("expected create error when ChangeCheckConfig fails")
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"848:62", "648:68"}) {
			t.Fatalf("failed create changed remote selection: %v", got)
		}

		state, failed = checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		mock.resetCalls()
		mock.mu.Lock()
		mock.changeFailuresLeft = 1
		mock.mu.Unlock()
		_, failed = checkConfigApply(t, r, c, state, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{370, 515})}))
		if !failed {
			t.Fatal("expected update error when ChangeCheckConfig fails")
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 1 {
			t.Fatalf("failed update write calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if got := mock.selection(); len(got) == 0 {
			t.Fatal("failed update left an empty remote selection")
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("failed update changed remote selection: %v", got)
		}
	})
}

func TestUnitThreatDetectionCheckConfigOptionalComputed(t *testing.T) {
	r := resourceAliCloudThreatDetectionCheckConfig()

	t.Run("omitted optional fields keep remote values without drift", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		state, failed := checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		diff, err := checkConfigDiff(t, r, c, state, map[string]interface{}{})
		if err != nil {
			t.Fatalf("diff failed: %v", err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("omitted optional fields produced a diff: %#v", diff)
		}
		explicitDiff, err := checkConfigDiff(t, r, c, state, map[string]interface{}{"start_time": 6})
		if err != nil {
			t.Fatalf("explicit diff failed: %v", err)
		}
		if explicitDiff == nil || explicitDiff.Empty() {
			t.Fatal("explicit start_time change produced no diff")
		}
	})

	t.Run("omitted selected_checks keeps the remote selection on create", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		state, failed := checkConfigApply(t, r, c, nil, map[string]interface{}{"start_time": 12, "end_time": 18})
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if checkConfigCallHasPrefix(changes[0], "RemovedCheck") || checkConfigCallHasPrefix(changes[0], "AddedCheck") {
			t.Fatalf("omitted selected_checks sent a selection write: %v", changes[0].keys)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"848:62", "648:68"}) {
			t.Fatalf("remote selection changed by create without selected_checks: %v", got)
		}
	})

	t.Run("omitted selected_checks is not cleared by an unrelated update", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.checks = []string{"648:68"}
		c := newCheckConfigClient(t, mock, "1000000000000000")
		state, failed := checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		mock.resetCalls()
		updatedState, failed := checkConfigApply(t, r, c, state, map[string]interface{}{"enable_add_check": false})
		if failed || updatedState == nil {
			t.Fatalf("update failed: state=%v failed=%v", updatedState, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("update ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		if checkConfigCallHasPrefix(changes[0], "RemovedCheck") || checkConfigCallHasPrefix(changes[0], "AddedCheck") {
			t.Fatalf("omitted selected_checks sent a selection write: %v", changes[0].keys)
		}
		if got := changes[0].form["EnableAddCheck"]; got != "false" {
			t.Fatalf("explicit EnableAddCheck = %q, want false", got)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("remote selection changed on omission: %v", got)
		}
		if got := updatedState.Attributes["selected_checks.#"]; got != "1" {
			t.Fatalf("state selected_checks.# = %q, want 1", got)
		}
	})
}

func TestUnitThreatDetectionCheckConfigRequestFieldPresence(t *testing.T) {
	r := resourceAliCloudThreatDetectionCheckConfig()

	t.Run("explicit zero and false values are sent", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"start_time":        0,
			"end_time":          6,
			"enable_auto_check": false,
			"enable_add_check":  false,
			"system_config":     false,
			"configure":         "not",
		})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
		for key, want := range map[string]string{
			"StartTime":       "0",
			"EndTime":         "6",
			"EnableAutoCheck": "false",
			"EnableAddCheck":  "false",
			"SystemConfig":    "false",
			"Configure":       "not",
			"CycleDays.1":     "7",
		} {
			if got := changes[0].form[key]; got != want {
				t.Fatalf("request %s = %q, want %q", key, got, want)
			}
		}
	})

	t.Run("unconfigured optional fields are preserved from the remote policy", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := map[string]interface{}{"start_time": 12, "end_time": 18}
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want 1", len(changes))
		}
		for _, absent := range []string{"Configure", "SystemConfig", "Vendors", "RemovedCheck", "AddedCheck"} {
			if checkConfigCallHasPrefix(changes[0], absent) {
				t.Fatalf("unconfigured field %s was sent: %v", absent, changes[0].keys)
			}
		}
		for key, want := range map[string]string{
			"CycleDays.1":     "7",
			"CycleDays.2":     "1",
			"CycleDays.3":     "2",
			"EnableAutoCheck": "true",
			"EnableAddCheck":  "true",
		} {
			if got := changes[0].form[key]; got != want {
				t.Fatalf("remote schedule field %s = %q, want %q", key, got, want)
			}
		}
	})

	t.Run("update backfills omitted schedule fields from the remote policy", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		state, failed := checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{}))
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		mock.resetCalls()
		updatedState, failed := checkConfigApply(t, r, c, state, map[string]interface{}{"start_time": 6, "end_time": 12})
		if failed || updatedState == nil {
			t.Fatalf("update failed: state=%v failed=%v", updatedState, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("update ChangeCheckConfig calls = %d, want 1", len(changes))
		}
		for key, want := range map[string]string{
			"StartTime":       "6",
			"EndTime":         "12",
			"CycleDays.1":     "7",
			"CycleDays.2":     "1",
			"CycleDays.3":     "2",
			"EnableAutoCheck": "true",
			"EnableAddCheck":  "true",
		} {
			if got := changes[0].form[key]; got != want {
				t.Fatalf("update schedule field %s = %q, want %q", key, got, want)
			}
		}
		if mock.cycleDays == nil || !reflect.DeepEqual(mock.cycleDays, []int{7, 1, 2}) {
			t.Fatalf("remote cycle days changed: %v", mock.cycleDays)
		}
		secondDiff, err := checkConfigDiff(t, r, c, updatedState, map[string]interface{}{"start_time": 6, "end_time": 12})
		if err != nil {
			t.Fatalf("second diff failed: %v", err)
		}
		if secondDiff != nil && !secondDiff.Empty() {
			t.Fatalf("second plan is not empty: %#v", secondDiff)
		}
	})

	t.Run("configure all is sent only when created or changed", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{"configure": "all"})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want 1", len(changes))
		}
		if got := changes[0].form["Configure"]; got != "all" {
			t.Fatalf("Configure = %q, want all", got)
		}
		if checkConfigCallHasPrefix(changes[0], "RemovedCheck") || checkConfigCallHasPrefix(changes[0], "AddedCheck") {
			t.Fatalf("Configure=all request carried selection fields: %v", changes[0].keys)
		}
		if mock.configureAllCalls != 1 {
			t.Fatalf("Configure=all was applied %d times on create, want 1", mock.configureAllCalls)
		}

		mock.resetCalls()
		cfgUpdate := checkConfigBaseConfig(map[string]interface{}{"configure": "all", "enable_add_check": false})
		updatedState, failed := checkConfigApply(t, r, c, state, cfgUpdate)
		if failed || updatedState == nil {
			t.Fatalf("update failed: state=%v failed=%v", updatedState, failed)
		}
		changes = checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("update ChangeCheckConfig calls = %d, want 1", len(changes))
		}
		if checkConfigCallHasPrefix(changes[0], "Configure") {
			t.Fatalf("unchanged Configure was resent: %v", changes[0].keys)
		}
		if mock.configureAllCalls != 0 {
			t.Fatalf("Configure=all was re-applied on unrelated update: %d", mock.configureAllCalls)
		}
		if got := changes[0].form["EnableAddCheck"]; got != "false" {
			t.Fatalf("EnableAddCheck = %q, want false", got)
		}
	})

	t.Run("explicit empty configure is sent", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{"configure": ""})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want 1", len(changes))
		}
		if !checkConfigCallHasPrefix(changes[0], "Configure") {
			t.Fatalf("explicit empty Configure was not sent: %v", changes[0].keys)
		}
		if got := changes[0].form["Configure"]; got != "" {
			t.Fatalf("Configure = %q, want empty", got)
		}
	})

	t.Run("plan accepts configure all with selected checks and empty repeat lists", func(t *testing.T) {
		stateData := schema.TestResourceDataRaw(t, r.Schema, checkConfigBaseConfig(map[string]interface{}{}))
		stateData.SetId("1000000000000000")
		state := stateData.State()

		for _, tc := range []struct {
			name string
			cfg  map[string]interface{}
		}{
			{
				name: "configure all with selected_checks",
				cfg:  map[string]interface{}{"configure": "all", "selected_checks": checkConfigSelection([2]int{648, 68})},
			},
			{
				name: "empty cycle_days",
				cfg:  map[string]interface{}{"cycle_days": []interface{}{}},
			},
			{
				name: "empty vendors",
				cfg:  map[string]interface{}{"vendors": []interface{}{}},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				planState := state.DeepCopy()
				planState.RawConfig = checkConfigRawConfig(t, r, tc.cfg)
				if _, err := checkConfigDiff(t, r, nil, planState, tc.cfg); err != nil {
					t.Fatalf("config %v must remain accepted, got %v", tc.cfg, err)
				}
			})
		}
	})

	t.Run("plan rejects unsafe clear combinations", func(t *testing.T) {
		stateData := schema.TestResourceDataRaw(t, r.Schema, checkConfigBaseConfig(map[string]interface{}{}))
		stateData.SetId("1000000000000000")
		state := stateData.State()

		for _, tc := range []struct {
			name string
			cfg  map[string]interface{}
		}{
			{
				name: "clear_selected_checks with selected_checks",
				cfg:  map[string]interface{}{"clear_selected_checks": true, "selected_checks": checkConfigSelection([2]int{648, 68})},
			},
			{
				name: "clear_selected_checks with configure all",
				cfg:  map[string]interface{}{"clear_selected_checks": true, "configure": "all"},
			},
			{
				name: "clear_selected_checks with system_config",
				cfg:  map[string]interface{}{"clear_selected_checks": true, "system_config": true},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				planState := state.DeepCopy()
				planState.RawConfig = checkConfigRawConfig(t, r, tc.cfg)
				_, err := checkConfigDiff(t, r, nil, planState, tc.cfg)
				if err == nil || !strings.Contains(err.Error(), "clear_selected_checks") {
					t.Fatalf("config %v must be rejected at plan time, got %v", tc.cfg, err)
				}
			})
		}
	})

	t.Run("invalid selection blocks cannot remove the remote selection", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.checks = []string{"648:68"}
		c := newCheckConfigClient(t, mock, "1000000000000000")
		stateData := schema.TestResourceDataRaw(t, r.Schema, checkConfigBaseConfig(map[string]interface{}{
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		}))
		stateData.SetId("1000000000000000")
		state := stateData.State()

		for _, cfg := range []map[string]interface{}{
			{"selected_checks": []interface{}{map[string]interface{}{}}},
			{"selected_checks": []interface{}{map[string]interface{}{"check_id": 0, "section_id": 68}}},
			{"selected_checks": []interface{}{map[string]interface{}{"check_id": 648, "section_id": 0}}},
		} {
			mock.resetCalls()
			diff, err := checkConfigDiff(t, r, c, state, cfg)
			if err == nil {
				if diff == nil {
					t.Fatalf("invalid selection %v produced no diff or error", cfg)
				}
				diff.RawConfig = checkConfigRawConfig(t, r, cfg)
				_, diags := r.Apply(context.Background(), state, diff, c)
				if !diags.HasError() {
					t.Fatalf("invalid selection %v was applied", cfg)
				}
			}
			if calls := mock.snapshotCalls(); len(calls) != 0 {
				t.Fatalf("invalid selection %v issued remote calls: %v", cfg, calls)
			}
			if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
				t.Fatalf("invalid selection %v changed remote state: %v", cfg, got)
			}
		}
	})

	t.Run("empty repeat lists keep the remote schedule without drift", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"cycle_days": []interface{}{},
			"vendors":    []interface{}{},
		})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want 1", len(changes))
		}
		if checkConfigCallHasPrefix(changes[0], "Vendors") {
			t.Fatalf("empty vendors list was sent: %v", changes[0].keys)
		}
		for key, want := range map[string]string{"CycleDays.1": "7", "CycleDays.2": "1", "CycleDays.3": "2"} {
			if got := changes[0].form[key]; got != want {
				t.Fatalf("empty cycle_days did not keep the remote schedule: %s = %q, want %q", key, got, want)
			}
		}
		if got := state.Attributes["cycle_days.#"]; got != "0" && got != "" {
			t.Fatalf("state cycle_days.# = %q, want the explicit empty value", got)
		}
		secondDiff, err := checkConfigDiff(t, r, c, state, cfg)
		if err != nil {
			t.Fatalf("second diff failed: %v", err)
		}
		if secondDiff != nil && !secondDiff.Empty() {
			t.Fatalf("second plan is not empty: %#v", secondDiff)
		}
	})

	t.Run("empty cycle days preserves the remote schedule during selection writes", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"cycle_days":      []interface{}{},
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want 1", len(changes))
		}
		if changes[0].form["CycleDays.1"] != "7" || changes[0].form["CycleDays.2"] != "1" || changes[0].form["CycleDays.3"] != "2" {
			t.Fatalf("selection write did not preserve the remote schedule: %v", changes[0].form)
		}
		if got := state.Attributes["cycle_days.#"]; got != "0" && got != "" {
			t.Fatalf("state cycle_days.# = %q, want the explicit empty value", got)
		}
		secondDiff, err := checkConfigDiff(t, r, c, state, cfg)
		if err != nil {
			t.Fatalf("second diff failed: %v", err)
		}
		if secondDiff != nil && !secondDiff.Empty() {
			t.Fatalf("second plan is not empty: %#v", secondDiff)
		}
	})

	t.Run("configure all converges before the selection delta", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 2 {
			t.Fatalf("ChangeCheckConfig calls = %d, want command then delta", len(changes))
		}
		if got := changes[0].form["Configure"]; got != "all" {
			t.Fatalf("Configure = %q, want all", got)
		}
		if checkConfigCallHasPrefix(changes[0], "RemovedCheck") || checkConfigCallHasPrefix(changes[0], "AddedCheck") {
			t.Fatalf("add-all command carried selection fields: %v", changes[0].keys)
		}
		if checkConfigCallHasPrefix(changes[1], "Configure") || checkConfigCallHasPrefix(changes[1], "SystemConfig") {
			t.Fatalf("selection delta repeated a one-shot command: %v", changes[1].keys)
		}
		if changes[1].form["RemovedCheck.1.CheckId"] != "848" || changes[1].form["RemovedCheck.2.CheckId"] != "370" {
			t.Fatalf("RemovedCheck payload = %v", changes[1].form)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("remote selection = %v, want only the declared item", got)
		}
		secondDiff, err := checkConfigDiff(t, r, c, state, cfg)
		if err != nil {
			t.Fatalf("second diff failed: %v", err)
		}
		if secondDiff != nil && !secondDiff.Empty() {
			t.Fatalf("second plan is not empty: %#v", secondDiff)
		}
	})

	t.Run("selection delta failure after add all reads the live policy back and recovers on re-apply", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.changeFailAt = 2
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, diags := checkConfigApplyDiags(t, r, c, nil, cfg)
		if !diags.HasError() {
			t.Fatal("expected the selection delta to fail")
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{`configure = "all"`, "command-generated state", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, mock.allChecks) {
			t.Fatalf("failed delta changed the command-generated selection: %v", got)
		}
		if got := state.Attributes["selected_checks.#"]; got != "3" {
			t.Fatalf("state selected_checks.# = %q, want the live command-generated selection read back", got)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 2 {
			t.Fatalf("ChangeCheckConfig calls = %d, want command and failed delta only", len(changes))
		}
		if checkConfigCallHasPrefix(changes[1], "Configure") || checkConfigCallHasPrefix(changes[1], "SystemConfig") {
			t.Fatalf("selection delta repeated a one-shot command: %v", changes[1].keys)
		}

		mock.changeFailAt = 0
		mock.resetCalls()
		resourceData, err := schema.InternalMap(r.Schema).Data(state, nil)
		if err != nil {
			t.Fatalf("cannot construct recovery resource data: %v", err)
		}
		if refreshDiags := r.ReadContext(context.Background(), resourceData, c); refreshDiags.HasError() {
			t.Fatalf("refresh with the preserved id failed: %v", refreshDiags)
		}
		recoveredState, failed := checkConfigApply(t, r, c, resourceData.State(), cfg)
		if failed || recoveredState == nil {
			t.Fatalf("recovery apply failed: state=%v failed=%v", recoveredState, failed)
		}
		changes = checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("recovery ChangeCheckConfig calls = %d, want the delta only", len(changes))
		}
		if checkConfigCallHasPrefix(changes[0], "Configure") || checkConfigCallHasPrefix(changes[0], "SystemConfig") {
			t.Fatalf("recovery repeated a one-shot command: %v", changes[0].keys)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("recovery did not converge the remote selection: %v", got)
		}
	})

	t.Run("applied delta failure reads the live policy back without a compensating write", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.changeFailAfterApplyAt = 2
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, diags := checkConfigApplyDiags(t, r, c, nil, cfg)
		if !diags.HasError() {
			t.Fatal("expected the ambiguous delta write to fail")
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{"command-generated state", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("ambiguous delta failure selection = %v, want the declared item", got)
		}
		if got := state.Attributes["selected_checks.#"]; got != "1" {
			t.Fatalf("state selected_checks.# = %q, want the live selection read back", got)
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 2 {
			t.Fatalf("ChangeCheckConfig calls = %d, want command and ambiguous delta only", len(changes))
		}
	})

	t.Run("persistent delta failure reports the command-generated residue without a compensating write", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.changeFailFrom = 2
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, diags := checkConfigApplyDiags(t, r, c, nil, cfg)
		if !diags.HasError() {
			t.Fatal("expected the delta to fail")
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{`configure = "all"`, "command-generated state", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, mock.allChecks) {
			t.Fatalf("persistent failure changed the command-generated selection: %v", got)
		}
		if got := state.Attributes["selected_checks.#"]; got != "3" {
			t.Fatalf("state selected_checks.# = %q, want the command-generated selection read back", got)
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 2 {
			t.Fatalf("ChangeCheckConfig calls = %d, want command and failed delta only", len(changes))
		}
	})

	t.Run("system config delta failure reads the live policy back without a compensating write", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.changeFailAt = 2
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"system_config":   true,
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, diags := checkConfigApplyDiags(t, r, c, nil, cfg)
		if !diags.HasError() {
			t.Fatal("expected the system command delta to fail")
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{"system_config = true", "command-generated state", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, mock.allChecks) {
			t.Fatalf("failed system delta changed the command-generated selection: %v", got)
		}
		if got := state.Attributes["selected_checks.#"]; got != "3" {
			t.Fatalf("state selected_checks.# = %q, want the command-generated selection read back", got)
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 2 {
			t.Fatalf("ChangeCheckConfig calls = %d, want command and failed delta only", len(changes))
		}
	})

	t.Run("read failure after add all reads the live policy back and preserves a recoverable management id", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.getFailAt = 2
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, diags := checkConfigApplyDiags(t, r, c, nil, cfg)
		if !diags.HasError() {
			t.Fatal("expected the post-command read to fail")
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{`configure = "all"`, "command-generated state", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, mock.allChecks) {
			t.Fatalf("failed read changed the command-generated selection: %v", got)
		}
		if got := state.Attributes["selected_checks.#"]; got != "3" {
			t.Fatalf("state selected_checks.# = %q, want the command-generated selection read back", got)
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want only the applied command", len(changes))
		}

		mock.getFailAt = 0
		mock.resetCalls()
		resourceData, err := schema.InternalMap(r.Schema).Data(state, nil)
		if err != nil {
			t.Fatalf("cannot construct recovery resource data: %v", err)
		}
		refreshDiags := r.ReadContext(context.Background(), resourceData, c)
		if refreshDiags.HasError() {
			t.Fatalf("refresh with the preserved id failed: %v", refreshDiags)
		}
		refreshed := resourceData.State()
		diff, err := checkConfigDiff(t, r, c, refreshed, cfg)
		if err != nil {
			t.Fatalf("recovery plan failed: %v", err)
		}
		if diff == nil || diff.Empty() {
			t.Fatal("recovery plan did not retain the declared selection delta")
		}
	})

	t.Run("system config converges before the selection delta and is not resent", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"system_config":   true,
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, failed := checkConfigApply(t, r, c, nil, cfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 2 {
			t.Fatalf("ChangeCheckConfig calls = %d, want command then delta", len(changes))
		}
		if got := changes[0].form["SystemConfig"]; got != "true" {
			t.Fatalf("SystemConfig = %q, want true", got)
		}
		if checkConfigCallHasPrefix(changes[0], "RemovedCheck") || checkConfigCallHasPrefix(changes[0], "AddedCheck") {
			t.Fatalf("system command carried selection fields: %v", changes[0].keys)
		}
		if checkConfigCallHasPrefix(changes[1], "Configure") || checkConfigCallHasPrefix(changes[1], "SystemConfig") {
			t.Fatalf("selection delta repeated a one-shot command: %v", changes[1].keys)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"648:68"}) {
			t.Fatalf("remote selection = %v, want only the declared item", got)
		}
		secondDiff, err := checkConfigDiff(t, r, c, state, cfg)
		if err != nil {
			t.Fatalf("second diff failed: %v", err)
		}
		if secondDiff != nil && !secondDiff.Empty() {
			t.Fatalf("second plan is not empty: %#v", secondDiff)
		}

		mock.resetCalls()
		cfgUpdate := checkConfigBaseConfig(map[string]interface{}{
			"system_config":    true,
			"enable_add_check": false,
			"selected_checks":  checkConfigSelection([2]int{648, 68}),
		})
		if _, failed := checkConfigApply(t, r, c, state, cfgUpdate); failed {
			t.Fatal("unrelated update failed")
		}
		changes = checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("unrelated update calls = %d, want 1", len(changes))
		}
		if checkConfigCallHasPrefix(changes[0], "SystemConfig") || checkConfigCallHasPrefix(changes[0], "RemovedCheck") || checkConfigCallHasPrefix(changes[0], "AddedCheck") {
			t.Fatalf("unchanged system config or selection was resent: %v", changes[0].keys)
		}
		if mock.systemConfigCalls != 0 {
			t.Fatalf("SystemConfig was reapplied %d times", mock.systemConfigCalls)
		}
	})

	t.Run("first command failure after apply reads the live policy back and preserves the management id", func(t *testing.T) {
		t.Setenv(helper.EnvRetryMax5xx, "")
		mock := newCheckConfigMock()
		mock.mu.Lock()
		mock.changeFailAfterApplyUntil = 2
		mock.changeFailStatus = http.StatusInternalServerError
		mock.changeFailCode = "InternalError"
		mock.changeFailMessage = "code: 500, internal error"
		mock.mu.Unlock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, diags := checkConfigApplyDiags(t, r, c, nil, cfg)
		if !diags.HasError() {
			t.Fatal("expected the ambiguous first command write to fail")
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{`configure = "all"`, "may have taken effect", "command-generated state", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, mock.allChecks) {
			t.Fatalf("ambiguous first command failure changed the command-generated selection: %v", got)
		}
		if got := state.Attributes["selected_checks.#"]; got != "3" {
			t.Fatalf("state selected_checks.# = %q, want the command-generated selection read back", got)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 2 {
			t.Fatalf("ChangeCheckConfig calls = %d, want two command attempts and no further write: %v", len(changes), mock.snapshotCalls())
		}
		for i, call := range changes {
			if call.form["Configure"] != "all" {
				t.Fatalf("attempt %d payload = %v, want the one-shot command", i, call.form)
			}
			if checkConfigCallHasPrefix(call, "RemovedCheck") || checkConfigCallHasPrefix(call, "AddedCheck") {
				t.Fatalf("attempt %d carried selection fields: %v", i, call.keys)
			}
		}
	})

	t.Run("rejected first command write leaves the selection unchanged and reports the re-apply path", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.mu.Lock()
		mock.changeFailuresLeft = 1
		mock.mu.Unlock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, diags := checkConfigApplyDiags(t, r, c, nil, cfg)
		if !diags.HasError() {
			t.Fatal("expected the rejected command write to fail")
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{`configure = "all"`, "may have taken effect", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"848:62", "648:68"}) {
			t.Fatalf("rejected command write changed the remote selection: %v", got)
		}
		if got := state.Attributes["selected_checks.#"]; got != "2" {
			t.Fatalf("state selected_checks.# = %q, want the unchanged selection read back", got)
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want only the rejected command attempt: %v", len(changes), mock.snapshotCalls())
		}
	})

	t.Run("persistent first command failure stops after the retry budget without a further write", func(t *testing.T) {
		t.Setenv(helper.EnvRetryMax5xx, "")
		mock := newCheckConfigMock()
		mock.mu.Lock()
		mock.changeFailAfterApplyUntil = 2
		mock.changeFailFrom = 3
		mock.changeFailStatus = http.StatusInternalServerError
		mock.changeFailCode = "InternalError"
		mock.changeFailMessage = "code: 500, internal error"
		mock.mu.Unlock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		cfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		state, diags := checkConfigApplyDiags(t, r, c, nil, cfg)
		if !diags.HasError() {
			t.Fatal("expected the first command write to fail")
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{`configure = "all"`, "may have taken effect", "command-generated state", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if state == nil || state.ID != "1000000000000000" {
			t.Fatalf("failed create did not preserve the management id: %#v", state)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, mock.allChecks) {
			t.Fatalf("residue selection = %v, want the command-generated selection", got)
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 2 {
			t.Fatalf("ChangeCheckConfig calls = %d, want two command attempts and no further write: %v", len(changes), mock.snapshotCalls())
		}
	})

	t.Run("first command failure on update reads the live policy back without a compensating write", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		baseCfg := checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})})
		state, failed := checkConfigApply(t, r, c, nil, baseCfg)
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		mock.resetCalls()
		mock.mu.Lock()
		mock.changeFailAfterApplyUntil = 1
		mock.changeFailStatus = http.StatusBadRequest
		mock.changeFailCode = "IllegalParam"
		mock.mu.Unlock()
		updateCfg := checkConfigBaseConfig(map[string]interface{}{
			"configure":       "all",
			"selected_checks": checkConfigSelection([2]int{648, 68}),
		})
		updatedState, diags := checkConfigApplyDiags(t, r, c, state, updateCfg)
		if !diags.HasError() {
			t.Fatal("expected the ambiguous first command write on update to fail")
		}
		message := fmt.Sprint(diags)
		for _, want := range []string{`configure = "all"`, "may have taken effect", "read back into the state", "terraform apply again"} {
			if !strings.Contains(message, want) {
				t.Fatalf("error message %q does not mention %q", message, want)
			}
		}
		if updatedState == nil || updatedState.ID != "1000000000000000" {
			t.Fatalf("failed update did not preserve the management id: %#v", updatedState)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, mock.allChecks) {
			t.Fatalf("failed update changed the command-generated selection: %v", got)
		}
		if got := updatedState.Attributes["selected_checks.#"]; got != "3" {
			t.Fatalf("state selected_checks.# = %q, want the command-generated selection read back", got)
		}
		changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig")
		if len(changes) != 1 {
			t.Fatalf("ChangeCheckConfig calls = %d, want only the failed command attempt: %v", len(changes), mock.snapshotCalls())
		}
		if changes[0].form["Configure"] != "all" {
			t.Fatalf("command payload = %v, want configure all", changes[0].form)
		}
	})
}

func TestUnitThreatDetectionCheckConfigIdentityAndBudget(t *testing.T) {
	r := resourceAliCloudThreatDetectionCheckConfig()

	t.Run("create resolves account id before any write", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.mu.Lock()
		mock.stsFailuresLeft = -1
		mock.mu.Unlock()
		c := newCheckConfigClient(t, mock, "")
		_, failed := checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		if !failed {
			t.Fatal("expected create error when account id resolution fails")
		}
		if mock.stsCalls == 0 {
			t.Fatal("expected a GetCallerIdentity call during create")
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 0 {
			t.Fatalf("write was sent before account id resolved: %v", changes)
		}
		if got := mock.selection(); !reflect.DeepEqual(got, []string{"848:62", "648:68"}) {
			t.Fatalf("remote selection changed on failed identity resolution: %v", got)
		}
	})

	t.Run("update reuses the existing id without calling STS", func(t *testing.T) {
		mock := newCheckConfigMock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		state, failed := checkConfigApply(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		if failed || state == nil {
			t.Fatalf("create failed: state=%v failed=%v", state, failed)
		}
		mock.resetCalls()
		mock.mu.Lock()
		mock.stsFailuresLeft = -1
		mock.mu.Unlock()
		updateClient := newCheckConfigClient(t, mock, "")
		cfg := checkConfigBaseConfig(map[string]interface{}{"start_time": 6, "end_time": 12, "selected_checks": checkConfigSelection([2]int{648, 68})})
		updatedState, failed := checkConfigApply(t, r, updateClient, state, cfg)
		if failed || updatedState == nil || updatedState.ID != "1000000000000000" {
			t.Fatalf("update failed: state=%v failed=%v", updatedState, failed)
		}
		if mock.stsCalls != 0 {
			t.Fatalf("update called STS %d times, want 0", mock.stsCalls)
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 1 {
			t.Fatalf("update ChangeCheckConfig calls = %d, want 1: %v", len(changes), mock.snapshotCalls())
		}
	})

	t.Run("read retry is bound to the caller timeout", func(t *testing.T) {
		if threatDetectionCheckConfigReadTimeout != 5*time.Minute {
			t.Fatalf("standalone read budget = %v, want 5m", threatDetectionCheckConfigReadTimeout)
		}
		mock := newCheckConfigMock()
		mock.mu.Lock()
		mock.getFailuresLeft = -1
		mock.getFailCode = "Throttling"
		mock.mu.Unlock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		service := NewServiceV2(c)
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		start := time.Now()
		_, err := service.DescribeThreatDetectionCheckConfigWithContext(ctx, "", 4*time.Second)
		elapsed := time.Since(start)
		if err == nil {
			t.Fatal("expected error for persistent throttling")
		}
		attempts := len(checkConfigCallsByAction(mock.snapshotCalls(), "GetCheckConfig"))
		if attempts < 2 {
			t.Fatalf("read retry did not retry within the lifecycle budget: attempts=%d", attempts)
		}
		if elapsed < 3*time.Second || elapsed > 15*time.Second {
			t.Fatalf("read retry duration does not match the caller budget: elapsed=%v", elapsed)
		}
	})

	t.Run("write retry uses the bounded default write policy", func(t *testing.T) {
		policy := threatDetectionCheckConfigWritePolicy()
		want := helper.DefaultWritePolicy()
		if policy.MaxThrottlingRetries != want.MaxThrottlingRetries || policy.MaxTransientInfraRetries != want.MaxTransientInfraRetries || policy.MaxServer5xxRetries != want.MaxServer5xxRetries {
			t.Fatalf("write policy budgets = %+v, want the bounded default write policy %+v", policy, want)
		}
		if policy.MaxTransientInfraRetries < 0 || policy.MaxServer5xxRetries < 0 {
			t.Fatalf("write policy budgets must be bounded: %+v", policy)
		}
		if policy.ExtraRetryable != nil || policy.MaxCustomRetries != 0 {
			t.Fatalf("write policy must not route extra error classes around the 5xx budget: %+v", policy)
		}
		message5xx := &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}
		if got := helper.ClassifyRetryError(message5xx, policy.ExtraRetryable); got != helper.RetryClassServer5xx {
			t.Fatalf("message-class 5xx class = %v, want server_5xx", got)
		}
		structured5xx := &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}
		if got := helper.ClassifyRetryError(structured5xx, policy.ExtraRetryable); got != helper.RetryClassServer5xx {
			t.Fatalf("structured 5xx class = %v, want server_5xx", got)
		}
		transient := &tea.SDKError{Code: tea.String("ServiceUnavailable"), StatusCode: tea.Int(503)}
		if got := helper.ClassifyRetryError(transient, policy.ExtraRetryable); got != helper.RetryClassTransientInfra {
			t.Fatalf("transient infra class = %v, want transient_infra", got)
		}
	})

	t.Run("write retry exhausts the bounded 5xx budget and returns the error", func(t *testing.T) {
		t.Setenv(helper.EnvRetryMax5xx, "")
		mock := newCheckConfigMock()
		mock.mu.Lock()
		mock.changeFailuresLeft = -1
		mock.changeFailStatus = http.StatusInternalServerError
		mock.changeFailCode = "InternalError"
		mock.changeFailMessage = "code: 500, internal error"
		mock.mu.Unlock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		diff := checkConfigMustDiff(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, diags := r.Apply(ctx, nil, diff, c)
		if !diags.HasError() {
			t.Fatal("persistent message-class 5xx write must fail once the bounded retry budget is exhausted")
		}
		message := fmt.Sprint(diags)
		if !strings.Contains(message, "InternalError") && !strings.Contains(message, "code: 500") {
			t.Fatalf("exhausted write error does not surface the API failure: %s", message)
		}
		attempts := len(checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"))
		if attempts != 2 {
			t.Fatalf("ChangeCheckConfig attempts = %d, want 2 (initial attempt plus one bounded 5xx retry)", attempts)
		}
	})

	t.Run("write retry recovers a single 5xx within the bounded budget", func(t *testing.T) {
		t.Setenv(helper.EnvRetryMax5xx, "")
		mock := newCheckConfigMock()
		mock.mu.Lock()
		mock.changeFailuresLeft = 1
		mock.changeFailStatus = http.StatusInternalServerError
		mock.changeFailCode = "InternalError"
		mock.changeFailMessage = "code: 500, internal error"
		mock.mu.Unlock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		diff := checkConfigMustDiff(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, diags := r.Apply(ctx, nil, diff, c)
		if diags.HasError() {
			t.Fatalf("single 5xx write should recover within the bounded retry budget: %v", diags)
		}
		attempts := len(checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"))
		if attempts != 2 {
			t.Fatalf("ChangeCheckConfig attempts = %d, want 2", attempts)
		}
	})

	t.Run("create inner read follows the create timeout instead of one minute", func(t *testing.T) {
		mock := newCheckConfigMock()
		mock.mu.Lock()
		mock.getFailuresLeft = -1
		mock.getFailCode = "Throttling"
		mock.mu.Unlock()
		c := newCheckConfigClient(t, mock, "1000000000000000")
		diff := checkConfigMustDiff(t, r, c, nil, checkConfigBaseConfig(map[string]interface{}{"selected_checks": checkConfigSelection([2]int{648, 68})}))
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, diags := r.Apply(ctx, nil, diff, c)
		elapsed := time.Since(start)
		if !diags.HasError() {
			t.Fatal("expected create error for persistent throttling")
		}
		if elapsed >= 5*time.Second {
			t.Fatalf("create read ignored the operation timeout: elapsed=%v", elapsed)
		}
		if changes := checkConfigCallsByAction(mock.snapshotCalls(), "ChangeCheckConfig"); len(changes) != 0 {
			t.Fatalf("write was sent after selection read failed: %v", changes)
		}
	})
}

func TestUnitThreatDetectionCheckConfigSelectionKeyNormalization(t *testing.T) {
	if got := threatDetectionCheckConfigSelectionKey(float64(1000001), float64(515)); got != "1000001:515" {
		t.Fatalf("float64 key = %q, want 1000001:515", got)
	}
	if got := threatDetectionCheckConfigSelectionKey(int(1000001), 515); got != "1000001:515" {
		t.Fatalf("int key = %q, want 1000001:515", got)
	}
	remote := []interface{}{map[string]interface{}{"CheckId": float64(1000001), "SectionId": float64(515)}}
	desired := []interface{}{map[string]interface{}{"check_id": 1000001, "section_id": 515}}
	removed, added := threatDetectionCheckConfigSelectionDelta(remote, desired)
	if len(removed) != 0 || len(added) != 0 {
		t.Fatalf("large numeric ids did not match: removed=%v added=%v", removed, added)
	}
}
