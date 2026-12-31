package oos_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	sdkconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/oos"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers("alicloud_oos_template", &resource.Sweeper{
		Name: "alicloud_oos_template",
		F:    testSweepOosTemplate,
	})
}

func testSweepOosTemplate(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return errs.WrapErrorf(err, "Error getting Alicloud client.")
	}
	client := rawClient.(*tfclient.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf-testacc",
	}
	request := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
	}
	var response map[string]interface{}
	action := "ListTemplates"
	for {
		response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_oos_template", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.Templates", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Templates", response)
		}
		sweeped := false
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(item["TemplateName"].(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping OOS Template: %s", item["TemplateName"].(string))
				continue
			}
			sweeped = true
			action = "DeleteTemplate"
			request := map[string]interface{}{
				"TemplateName": item["TemplateName"],
			}
			_, err = client.RpcPost("oos", "2019-06-01", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete OOS Template (%s): %s", item["TemplateName"].(string), err)
			}
			if sweeped {
				// Waiting 5 seconds to ensure OOS Template have been deleted.
				time.Sleep(5 * time.Second)
			}
			log.Printf("[INFO] Delete OOS Template success: %s ", item["TemplateName"].(string))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil
}

func TestAccAliCloudOOSTemplate_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_template.default"
	ra := acctest.ResourceAttrInit(resourceId, OosTemplateMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccOosTemplate%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, OosTemplateBasicdependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"content":                `{\"FormatVersion\":\"OOS-2019-06-01\",\"Description\":\"Describe instances of given status\",\"Parameters\":{\"Status\":{\"Type\":\"String\",\"Description\":\"(Required) The status of the Ecs instance.\"}},\"Tasks\":[{\"Properties\":{\"Parameters\":{\"Status\":\"{{ Status }}\"},\"API\":\"DescribeInstances\",\"Service\":\"Ecs\"},\"Name\":\"foo\",\"Action\":\"ACS::ExecuteApi\"}]}`,
					"template_name":          name,
					"version_name":           "test1",
					"auto_delete_executions": true,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content":                acctest.CHECKSET,
						"version_name":           "test1",
						"auto_delete_executions": "true",
						"tags.%":                 "2",
						"tags.Created":           "TF",
						"tags.For":               "acceptance Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content": `{\"FormatVersion\":\"OOS-2019-06-01\",\"Description\":\"Update Describe instances of given status\",\"Parameters\":{\"Status\":{\"Type\":\"String\",\"Description\":\"(Required) The status of the Ecs instance.\"}},\"Tasks\":[{\"Properties\":{\"Parameters\":{\"Status\":\"{{ Status }}\"},\"API\":\"DescribeInstances\",\"Service\":\"Ecs\"},\"Name\":\"foo\",\"Action\":\"ACS::ExecuteApi\"}]}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content":      `{\"FormatVersion\":\"OOS-2019-06-01\",\"Description\":\"Update Describe instances of given status\",\"Parameters\":{\"Status\":{\"Type\":\"String\",\"Description\":\"(Required) The status of the Ecs instance.\"}},\"Tasks\":[{\"Properties\":{\"Parameters\":{\"Status\":\"{{ Status }}\"},\"API\":\"DescribeInstances\",\"Service\":\"Ecs\"},\"Name\":\"foo\",\"Action\":\"ACS::ExecuteApi\"}]}`,
					"version_name": "test2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content":      acctest.CHECKSET,
						"version_name": "test2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content": `FormatVersion: OOS-2019-06-01\nDescription: Update Describe instances of given status\nParameters:\n  Status:\n    Type: String\n    Description: (Required) The status of the Ecs instance.\nTasks:\n  - Properties:\n      Parameters:\n        Status: '{{ Status }}'\n      API: DescribeInstances\n      Service: Ecs\n    Name: foo\n    Action: 'ACS::ExecuteApi'`,
					"tags": map[string]string{
						"Created": "TF-Test",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content":      acctest.CHECKSET,
						"tags.%":       "2",
						"tags.Created": "TF-Test",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content": `FormatVersion: OOS-2019-06-01\nDescription: Describe instances of given status\nParameters:\n  Status:\n    Type: String\n    Description: (Required) The status of the Ecs instance.\nTasks:\n  - Properties:\n      Parameters:\n        Status: '{{ Status }}'\n      API: DescribeInstances\n      Service: Ecs\n    Name: foo\n    Action: 'ACS::ExecuteApi'`,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
					},
					"version_name": "test3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content":      acctest.CHECKSET,
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance Test",
						"version_name": "test3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_delete_executions", "version_name"},
			},
		},
	})
}

func TestAccAliCloudOOSTemplate_yamlContent(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_template.default"
	ra := acctest.ResourceAttrInit(resourceId, OosTemplateMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosTemplate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccOosTemplate%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, OosTemplateBasicdependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"content":                `FormatVersion: OOS-2019-06-01\nDescription: Update Describe instances of given status\nParameters:\n  Status:\n    Type: String\n    Description: (Required) The status of the Ecs instance.\nTasks:\n  - Properties:\n      Parameters:\n        Status: '{{ Status }}'\n      API: DescribeInstances\n      Service: Ecs\n    Name: foo\n    Action: 'ACS::ExecuteApi'`,
					"template_name":          name,
					"version_name":           "test1",
					"auto_delete_executions": true,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content":                acctest.CHECKSET,
						"version_name":           "test1",
						"auto_delete_executions": "true",
						"tags.%":                 "2",
						"tags.Created":           "TF",
						"tags.For":               "acceptance Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content": `{\"FormatVersion\":\"OOS-2019-06-01\",\"Description\":\"Update Describe instances of given status\",\"Parameters\":{\"Status\":{\"Type\":\"String\",\"Description\":\"(Required) The status of the Ecs instance.\"}},\"Tasks\":[{\"Properties\":{\"Parameters\":{\"Status\":\"{{ Status }}\"},\"API\":\"DescribeInstances\",\"Service\":\"Ecs\"},\"Name\":\"foo\",\"Action\":\"ACS::ExecuteApi\"}]}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content":      `{\"FormatVersion\":\"OOS-2019-06-01\",\"Description\":\"Update Describe instances of given status\",\"Parameters\":{\"Status\":{\"Type\":\"String\",\"Description\":\"(Required) The status of the Ecs instance.\"}},\"Tasks\":[{\"Properties\":{\"Parameters\":{\"Status\":\"{{ Status }}\"},\"API\":\"DescribeInstances\",\"Service\":\"Ecs\"},\"Name\":\"foo\",\"Action\":\"ACS::ExecuteApi\"}]}`,
					"version_name": "test2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content":      acctest.CHECKSET,
						"version_name": "test2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content": `{\"FormatVersion\":\"OOS-2019-06-01\",\"Description\":\"Update Describe instances of given status\",\"Parameters\":{\"Status\":{\"Type\":\"String\",\"Description\":\"(Required) The status of the Ecs instance.\"}},\"Tasks\":[{\"Properties\":{\"Parameters\":{\"Status\":\"{{ Status }}\"},\"API\":\"DescribeInstances\",\"Service\":\"Ecs\"},\"Name\":\"foo\",\"Action\":\"ACS::ExecuteApi\"}]}`,
					"tags": map[string]string{
						"Created": "TF-Test",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content":      acctest.CHECKSET,
						"tags.%":       "2",
						"tags.Created": "TF-Test",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content": `{\"FormatVersion\":\"OOS-2019-06-01\",\"Description\":\"Describe instances of given status\",\"Parameters\":{\"Status\":{\"Type\":\"String\",\"Description\":\"(Required) The status of the Ecs instance.\"}},\"Tasks\":[{\"Properties\":{\"Parameters\":{\"Status\":\"{{ Status }}\"},\"API\":\"DescribeInstances\",\"Service\":\"Ecs\"},\"Name\":\"foo\",\"Action\":\"ACS::ExecuteApi\"}]}`,
					"tags": map[string]string{
						"Created": "TF",
						"For":     "acceptance Test",
					},
					"version_name": "test3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"content":      acctest.CHECKSET,
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "acceptance Test",
						"version_name": "test3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_delete_executions", "version_name"},
			},
		},
	})
}

var OosTemplateMap = map[string]string{
	"created_by":      acctest.CHECKSET,
	"created_date":    acctest.CHECKSET,
	"description":     acctest.CHECKSET,
	"has_trigger":     acctest.CHECKSET,
	"share_type":      acctest.CHECKSET,
	"template_format": acctest.CHECKSET,
	"template_id":     acctest.CHECKSET,
	"template_type":   acctest.CHECKSET,
	"updated_by":      acctest.CHECKSET,
	"updated_date":    acctest.CHECKSET,
}

func OosTemplateBasicdependence(name string) string {
	return fmt.Sprintf(`
	data "alicloud_resource_manager_resource_groups" "default" {
		status = "OK"
	}
`)
}

func TestUnitAlicloudOOSTemplate(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	contentDiffSuppress := p["alicloud_oos_template"].Schema["content"].DiffSuppressFunc
	assert.True(t, contentDiffSuppress("content", `{"FormatVersion":"OOS-2019-06-01"}`, "{\n  \"FormatVersion\": \"OOS-2019-06-01\"\n}", nil))
	assert.False(t, contentDiffSuppress("content", `{"FormatVersion":"OOS-2019-06-01"}`, `{"FormatVersion":"OOS-2020-01-01"}`, nil))
	d, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"content":       `{\"FormatVersion\":\"OOS-2019-06-01\",\"Description\":\"Describe instances of given status\",\"Parameters\":{\"Status\":{\"Type\":\"String\",\"Description\":\"(Required) The status of the Ecs instance.\"}},\"Tasks\":[{\"Properties\":{\"Parameters\":{\"Status\":\"{{ Status }}\"},\"API\":\"DescribeInstances\",\"Service\":\"Ecs\"},\"Name\":\"foo\",\"Action\":\"ACS::ExecuteApi\"}]}`,
		"template_name": "template_name",
		"version_name":  "test1",
		"tags": map[string]string{
			"Created": "TF1",
			"For":     "test1",
		},
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	// Explicit test account fields keep the mocked lifecycle hermetic.
	t.Setenv("ALICLOUD_ACCESS_KEY", "test-access")
	t.Setenv("ALICLOUD_SECRET_KEY", "test-secret")
	t.Setenv("ALICLOUD_SECURITY_TOKEN", "")
	t.Setenv("ALICLOUD_ACCOUNT_ID", "1234567890123456")
	t.Setenv("ALICLOUD_ACCOUNT_TYPE", "Domestic")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_OOS", "oos.test.local")
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-hangzhou"
	}
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"Template": map[string]interface{}{
			"TemplateName": "MockTemplateName",
			"CreatedBy":    "created_by",
			"CreatedDate":  "created_date",
			"Description":  "description",
			"Tags": map[string]interface{}{
				"Created": "TF1",
				"For":     "test1",
			},
			"HasTrigger":      "has_trigger",
			"ShareType":       "share_type",
			"TemplateFormat":  "template_format",
			"TemplateId":      "template_id",
			"TemplateType":    "template_type",
			"TemplateVersion": "template_version",
			"UpdatedBy":       "updated_by",
			"UpdatedDate":     "updated_date",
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
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_oos_template", "MockTemplateName"))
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
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := oos.ResourceAlicloudOosTemplateCreate(d, rawClient)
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
		err := oos.ResourceAlicloudOosTemplateCreate(d, rawClient)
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
		readPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		err := oos.ResourceAlicloudOosTemplateCreate(dCreate, rawClient)
		readPatches.Reset()
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("MockTemplateName")
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		loadEndpointErr := func() error {
			return &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		}
		postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return nil, loadEndpointErr()
		})
		readPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			return nil, loadEndpointErr()
		})

		err := oos.ResourceAlicloudOosTemplateUpdate(d, rawClient)
		readPatches.Reset()
		postPatches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateTemplateAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"content", "tags", "version_name"} {
			switch p["alicloud_oos_template"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, diff)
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
		err := oos.ResourceAlicloudOosTemplateUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("UpdateTemplateNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"content", "tags", "version_name"} {
			switch p["alicloud_oos_template"].Schema[key].Type {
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
		resourceData1, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := false
		noRetryFlag := false
		updated := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			if tea.StringValue(action) == "UpdateTemplate" {
				updated = true
				return responseMock["UpdateNormal"]("")
			}
			if updated && tea.StringValue(action) == "GetTemplate" {
				template := map[string]interface{}{}
				for key, value := range ReadMockResponse["Template"].(map[string]interface{}) {
					template[key] = value
				}
				template["Tags"] = map[string]interface{}{"Created": "TF", "For": "Test"}
				return map[string]interface{}{"Template": template}, nil
			}
			return responseMock["UpdateNormal"]("")
		})
		readPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			return responseMock["ReadNormal"]("")
		})
		err := oos.ResourceAlicloudOosTemplateUpdate(resourceData1, rawClient)
		readPatches.Reset()
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := oos.ResourceAlicloudOosTemplateDelete(d, rawClient)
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
		err := oos.ResourceAlicloudOosTemplateDelete(d, rawClient)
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
		err := oos.ResourceAlicloudOosTemplateDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadDescribeOosTemplateNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			return responseMock["NotFoundError"]("ResourceNotfound")
		})
		err := oos.ResourceAlicloudOosTemplateRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeOosTemplateAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			return responseMock["NoRetryError"]("NonRetryableError")
		})
		err := oos.ResourceAlicloudOosTemplateRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

const oosTemplateRetryUnitTestID = "MockTemplateName"

func oosTemplateRetryUnitTestClient(t *testing.T) *tfclient.AliyunClient {
	t.Helper()
	t.Setenv("ALICLOUD_ACCESS_KEY", "test-access")
	t.Setenv("ALICLOUD_SECRET_KEY", "test-secret")
	t.Setenv("ALICLOUD_SECURITY_TOKEN", "")
	t.Setenv("ALICLOUD_ACCOUNT_ID", "1234567890123456")
	t.Setenv("ALICLOUD_ACCOUNT_TYPE", "Domestic")
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-hangzhou"
	}
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
	}
	return rawClient.(*tfclient.AliyunClient)
}

func oosTemplateRetryUnitTestReadResponse() map[string]interface{} {
	return map[string]interface{}{
		"Template": map[string]interface{}{
			"TemplateName":    oosTemplateRetryUnitTestID,
			"CreatedBy":       "test-user",
			"CreatedDate":     "2026-01-01T00:00:00Z",
			"Description":     "mock template",
			"HasTrigger":      false,
			"ShareType":       "Private",
			"TemplateFormat":  "YAML",
			"TemplateId":      "mock-template-id",
			"TemplateType":    "Private",
			"TemplateVersion": "v1",
			"UpdatedBy":       "test-user",
			"UpdatedDate":     "2026-01-01T00:00:00Z",
			"ResourceGroupId": "rg-mock",
		},
	}
}

func oosTemplateRetryUnitTestThrottlingError(code string) error {
	return &tea.SDKError{
		Code:       tea.String(code),
		Message:    tea.String("Request was throttled."),
		StatusCode: tea.Int(400),
	}
}

func TestUnitAlicloudOOSTemplateReadRetriesThrottling(t *testing.T) {
	for _, throttleCode := range []string{"Throttling", "Throttling.User"} {
		t.Run(throttleCode, func(t *testing.T) {
			aliyunClient := oosTemplateRetryUnitTestClient(t)
			p := acctest.Provider.ResourcesMap
			d, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
			d.SetId(oosTemplateRetryUnitTestID)

			var mu sync.Mutex
			getCalls := 0
			rpcPostCalls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				mu.Lock()
				defer mu.Unlock()
				assert.Equal(t, "GetTemplate", action)
				getCalls++
				if getCalls == 1 {
					return nil, oosTemplateRetryUnitTestThrottlingError(throttleCode)
				}
				return oosTemplateRetryUnitTestReadResponse(), nil
			})
			defer patches.Reset()
			postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				mu.Lock()
				defer mu.Unlock()
				rpcPostCalls++
				return nil, &tea.SDKError{
					Code:       tea.String("UnexpectedRpcPost"),
					Message:    tea.String("RpcPost must not be used by the template read retry path"),
					StatusCode: tea.Int(400),
				}
			})
			defer postPatches.Reset()

			err := oos.ResourceAlicloudOosTemplateRead(d, aliyunClient)

			assert.Nil(t, err)
			assert.Equal(t, 2, getCalls)
			assert.Equal(t, 0, rpcPostCalls)
			assert.Equal(t, "mock-template-id", d.Get("template_id"))
		})
	}
}

func TestUnitAlicloudOOSTemplateReadThrottlingBoundedByBudget(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	var mu sync.Mutex
	attempts := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "GetTemplate", action)
		attempts++
		return nil, oosTemplateRetryUnitTestThrottlingError("Throttling")
	})
	defer patches.Reset()

	svc := oos.NewOosService(aliyunClient)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := svc.DescribeOosTemplateWithContext(ctx, oosTemplateRetryUnitTestID)
	elapsed := time.Since(start)

	mu.Lock()
	totalAttempts := attempts
	mu.Unlock()
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "GetTemplate")
	assert.Less(t, elapsed, 3*time.Second)
	assert.GreaterOrEqual(t, totalAttempts, 1)
	assert.LessOrEqual(t, totalAttempts, 10)
}

func TestUnitAlicloudOOSTemplateReadNotFoundNoRetry(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
	d.SetId(oosTemplateRetryUnitTestID)

	var mu sync.Mutex
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		return nil, &tea.SDKError{
			Code:       tea.String("EntityNotExists.Template"),
			Message:    tea.String("The template does not exist."),
			StatusCode: tea.Int(400),
		}
	})
	defer patches.Reset()

	svc := oos.NewOosService(aliyunClient)
	_, svcErr := svc.DescribeOosTemplate(oosTemplateRetryUnitTestID)
	assert.NotNil(t, svcErr)
	assert.True(t, errs.NotFoundError(svcErr))
	mu.Lock()
	assert.Equal(t, 1, calls)
	calls = 0
	mu.Unlock()

	err := oos.ResourceAlicloudOosTemplateRead(d, aliyunClient)
	assert.Nil(t, err)
	assert.Equal(t, "", d.Id())
	mu.Lock()
	assert.Equal(t, 1, calls)
	mu.Unlock()
}

func TestUnitAlicloudOOSTemplateReadNonRetryableFailsFast(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	var mu sync.Mutex
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		return nil, &tea.SDKError{
			Code:       tea.String("InvalidParameter"),
			Message:    tea.String("The parameter is invalid."),
			StatusCode: tea.Int(400),
		}
	})
	defer patches.Reset()

	svc := oos.NewOosService(aliyunClient)
	start := time.Now()
	_, err := svc.DescribeOosTemplate(oosTemplateRetryUnitTestID)
	elapsed := time.Since(start)

	mu.Lock()
	totalCalls := calls
	mu.Unlock()
	assert.NotNil(t, err)
	assert.False(t, errs.NotFoundError(err))
	assert.Contains(t, err.Error(), "GetTemplate")
	assert.Less(t, elapsed, time.Second)
	assert.Equal(t, 1, totalCalls)
}

func TestUnitAlicloudOOSTemplateCreateTailReadRetriesThrottling(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
	assert.Nil(t, d.Set("content", "Version: v1"))
	assert.Nil(t, d.Set("template_name", oosTemplateRetryUnitTestID))

	var mu sync.Mutex
	createCalls := 0
	getCalls := 0
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "CreateTemplate", action)
		createCalls++
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "GetTemplate", action)
		getCalls++
		if getCalls == 1 {
			return nil, oosTemplateRetryUnitTestThrottlingError("Throttling")
		}
		return oosTemplateRetryUnitTestReadResponse(), nil
	})
	defer getPatches.Reset()

	err := oos.ResourceAlicloudOosTemplateCreate(d, aliyunClient)

	assert.Nil(t, err)
	assert.Equal(t, 1, createCalls)
	assert.Equal(t, 2, getCalls)
	assert.Equal(t, oosTemplateRetryUnitTestID, d.Id())
	assert.Equal(t, oosTemplateRetryUnitTestID, d.State().ID)
	assert.Equal(t, "mock-template-id", d.Get("template_id"))
	assert.Equal(t, "mock-template-id", d.State().Attributes["template_id"])
}

func TestUnitAlicloudOOSTemplateUpdateTailReadRetriesThrottling(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
	assert.Nil(t, dInit.Set("content", "Version: v1"))
	assert.Nil(t, dInit.Set("template_name", oosTemplateRetryUnitTestID))
	dInit.SetId(oosTemplateRetryUnitTestID)

	attributes := map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	}
	attributesDiff := map[string]interface{}{
		"content": "Version: v1\nUpdated: true",
	}
	diff, diffErr := acctest.NewInstanceDiff("alicloud_oos_template", attributes, attributesDiff, dInit.State())
	assert.Nil(t, diffErr)
	dUpdate, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(dInit.State(), diff)

	var mu sync.Mutex
	updateCalls := 0
	getCalls := 0
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "UpdateTemplate", action)
		updateCalls++
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "GetTemplate", action)
		getCalls++
		if getCalls == 1 {
			return nil, oosTemplateRetryUnitTestThrottlingError("Throttling")
		}
		return oosTemplateRetryUnitTestReadResponse(), nil
	})
	defer getPatches.Reset()

	err := oos.ResourceAlicloudOosTemplateUpdate(dUpdate, aliyunClient)

	assert.Nil(t, err)
	assert.Equal(t, 1, updateCalls)
	assert.Equal(t, 2, getCalls)
	assert.Equal(t, oosTemplateRetryUnitTestID, dUpdate.Id())
	assert.Equal(t, oosTemplateRetryUnitTestID, dUpdate.State().ID)
	assert.Equal(t, "mock-template-id", dUpdate.Get("template_id"))
	assert.Equal(t, "mock-template-id", dUpdate.State().Attributes["template_id"])
}

func TestUnitAlicloudOOSTemplateTailReadSharesOperationBudget(t *testing.T) {
	const defaultLifecycleTimeout = 20 * time.Minute

	t.Run("Create", func(t *testing.T) {
		aliyunClient := oosTemplateRetryUnitTestClient(t)
		p := acctest.Provider.ResourcesMap
		d, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
		assert.Nil(t, d.Set("content", "Version: v1"))
		assert.Nil(t, d.Set("template_name", oosTemplateRetryUnitTestID))

		var mu sync.Mutex
		var readRemaining time.Duration
		var readDeadlineSeen bool
		postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			assert.Equal(t, "CreateTemplate", action)
			time.Sleep(250 * time.Millisecond)
			return map[string]interface{}{
				"Template": map[string]interface{}{
					"TemplateName": oosTemplateRetryUnitTestID,
				},
			}, nil
		})
		defer postPatches.Reset()
		getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			mu.Lock()
			if dl, ok := ctx.Deadline(); ok {
				readDeadlineSeen = true
				readRemaining = time.Until(dl)
			}
			mu.Unlock()
			assert.Equal(t, "GetTemplate", action)
			return oosTemplateRetryUnitTestReadResponse(), nil
		})
		defer getPatches.Reset()

		err := oos.ResourceAlicloudOosTemplateCreate(d, aliyunClient)
		assert.Nil(t, err)
		mu.Lock()
		seen, remaining := readDeadlineSeen, readRemaining
		mu.Unlock()
		assert.True(t, seen)
		// The tail read must reuse the Create operation deadline, so the time
		// consumed by the write is deducted instead of granting a fresh read window.
		assert.Less(t, remaining, defaultLifecycleTimeout-200*time.Millisecond)
		assert.Greater(t, remaining, defaultLifecycleTimeout-5*time.Second)
	})

	t.Run("Update", func(t *testing.T) {
		aliyunClient := oosTemplateRetryUnitTestClient(t)
		p := acctest.Provider.ResourcesMap
		dInit, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
		assert.Nil(t, dInit.Set("content", "Version: v1"))
		assert.Nil(t, dInit.Set("template_name", oosTemplateRetryUnitTestID))
		dInit.SetId(oosTemplateRetryUnitTestID)
		attributes := map[string]interface{}{
			"content":       "Version: v1",
			"template_name": oosTemplateRetryUnitTestID,
		}
		attributesDiff := map[string]interface{}{
			"content": "Version: v1\nUpdated: true",
		}
		diff, diffErr := acctest.NewInstanceDiff("alicloud_oos_template", attributes, attributesDiff, dInit.State())
		assert.Nil(t, diffErr)
		dUpdate, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(dInit.State(), diff)

		var mu sync.Mutex
		var readRemaining time.Duration
		var readDeadlineSeen bool
		postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			assert.Equal(t, "UpdateTemplate", action)
			time.Sleep(250 * time.Millisecond)
			return map[string]interface{}{
				"Template": map[string]interface{}{
					"TemplateName": oosTemplateRetryUnitTestID,
				},
			}, nil
		})
		defer postPatches.Reset()
		getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
			mu.Lock()
			if dl, ok := ctx.Deadline(); ok {
				readDeadlineSeen = true
				readRemaining = time.Until(dl)
			}
			mu.Unlock()
			assert.Equal(t, "GetTemplate", action)
			return oosTemplateRetryUnitTestReadResponse(), nil
		})
		defer getPatches.Reset()

		err := oos.ResourceAlicloudOosTemplateUpdate(dUpdate, aliyunClient)
		assert.Nil(t, err)
		mu.Lock()
		seen, remaining := readDeadlineSeen, readRemaining
		mu.Unlock()
		assert.True(t, seen)
		assert.Less(t, remaining, defaultLifecycleTimeout-200*time.Millisecond)
		assert.Greater(t, remaining, defaultLifecycleTimeout-5*time.Second)
	})
}

func TestUnitAlicloudOOSTemplateCreateTailReadNotFound(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
	assert.Nil(t, d.Set("content", "Version: v1"))
	assert.Nil(t, d.Set("template_name", oosTemplateRetryUnitTestID))

	var mu sync.Mutex
	createCalls := 0
	getCalls := 0
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "CreateTemplate", action)
		createCalls++
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "GetTemplate", action)
		getCalls++
		return nil, &tea.SDKError{
			Code:       tea.String("EntityNotExists.Template"),
			Message:    tea.String("The template does not exist."),
			StatusCode: tea.Int(400),
		}
	})
	defer getPatches.Reset()

	err := oos.ResourceAlicloudOosTemplateCreate(d, aliyunClient)

	mu.Lock()
	creates, gets := createCalls, getCalls
	mu.Unlock()
	assert.Nil(t, err)
	assert.Equal(t, 1, creates)
	assert.Equal(t, 1, gets)
	assert.Equal(t, "", d.Id())
	assert.Nil(t, d.State())
}

func TestUnitAlicloudOOSTemplateUpdateTailReadNotFound(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(nil, nil)
	assert.Nil(t, dInit.Set("content", "Version: v1"))
	assert.Nil(t, dInit.Set("template_name", oosTemplateRetryUnitTestID))
	dInit.SetId(oosTemplateRetryUnitTestID)
	attributes := map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	}
	attributesDiff := map[string]interface{}{
		"content": "Version: v1\nUpdated: true",
	}
	diff, diffErr := acctest.NewInstanceDiff("alicloud_oos_template", attributes, attributesDiff, dInit.State())
	assert.Nil(t, diffErr)
	dUpdate, _ := schema.InternalMap(p["alicloud_oos_template"].Schema).Data(dInit.State(), diff)

	var mu sync.Mutex
	updateCalls := 0
	getCalls := 0
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "UpdateTemplate", action)
		updateCalls++
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "GetTemplate", action)
		getCalls++
		return nil, &tea.SDKError{
			Code:       tea.String("EntityNotExists.Template"),
			Message:    tea.String("The template does not exist."),
			StatusCode: tea.Int(400),
		}
	})
	defer getPatches.Reset()

	err := oos.ResourceAlicloudOosTemplateUpdate(dUpdate, aliyunClient)

	mu.Lock()
	updates, gets := updateCalls, getCalls
	mu.Unlock()
	assert.Nil(t, err)
	assert.Equal(t, 1, updates)
	assert.Equal(t, 1, gets)
	assert.Equal(t, "", dUpdate.Id())
	assert.Nil(t, dUpdate.State())
}

func TestUnitAlicloudOOSTemplateCoreApplyTailReadRetriesThrottling(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	r := oos.ResourceTemplate()

	var mu sync.Mutex
	createCalls := 0
	updateCalls := 0
	getCalls := 0
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "CreateTemplate":
			createCalls++
		case "UpdateTemplate":
			updateCalls++
		}
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "GetTemplate", action)
		getCalls++
		if getCalls%2 == 1 {
			return nil, oosTemplateRetryUnitTestThrottlingError("Throttling")
		}
		return oosTemplateRetryUnitTestReadResponse(), nil
	})
	defer getPatches.Reset()

	createConfig := map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	}
	createDiff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(createConfig), aliyunClient)
	assert.Nil(t, err)
	assert.False(t, createDiff == nil || createDiff.Empty())
	created, createDiags := r.Apply(context.Background(), nil, createDiff, aliyunClient)
	assert.False(t, createDiags.HasError())
	if !assert.NotNil(t, created) {
		return
	}
	assert.Equal(t, oosTemplateRetryUnitTestID, created.ID)
	assert.Equal(t, "mock-template-id", created.Attributes["template_id"])

	updateConfig := map[string]interface{}{
		"content":       "Version: v1\nUpdated: true",
		"template_name": oosTemplateRetryUnitTestID,
	}
	updateDiff, err := r.Diff(context.Background(), created, terraform.NewResourceConfigRaw(updateConfig), aliyunClient)
	assert.Nil(t, err)
	assert.False(t, updateDiff == nil || updateDiff.Empty())
	updated, updateDiags := r.Apply(context.Background(), created, updateDiff, aliyunClient)
	assert.False(t, updateDiags.HasError())
	if !assert.NotNil(t, updated) {
		return
	}
	assert.Equal(t, oosTemplateRetryUnitTestID, updated.ID)
	assert.Equal(t, "mock-template-id", updated.Attributes["template_id"])

	mu.Lock()
	creates, updates, gets := createCalls, updateCalls, getCalls
	mu.Unlock()
	assert.Equal(t, 1, creates)
	assert.Equal(t, 1, updates)
	assert.Equal(t, 4, gets)
}

func TestUnitAlicloudOOSTemplateCreateTailReadBudgetExhaustedKeepsID(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	createTimeout := 200 * time.Millisecond
	r := oos.ResourceTemplate()
	r.Timeouts = &schema.ResourceTimeout{Create: &createTimeout}

	var mu sync.Mutex
	createCalls := 0
	getCalls := 0
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		createCalls++
		mu.Unlock()
		assert.Equal(t, "CreateTemplate", action)
		time.Sleep(400 * time.Millisecond)
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		getCalls++
		mu.Unlock()
		return oosTemplateRetryUnitTestReadResponse(), nil
	})
	defer getPatches.Reset()

	diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	}), aliyunClient)
	assert.Nil(t, err)
	assert.False(t, diff == nil || diff.Empty())
	created, diags := r.Apply(context.Background(), nil, diff, aliyunClient)
	assert.True(t, diags.HasError())
	if !assert.NotNil(t, created) {
		return
	}
	assert.Equal(t, oosTemplateRetryUnitTestID, created.ID)
	mu.Lock()
	creates, gets := createCalls, getCalls
	mu.Unlock()
	assert.Equal(t, 1, creates)
	assert.Equal(t, 0, gets)
}

func TestUnitAlicloudOOSTemplateUpdateTailReadBudgetExhaustedKeepsID(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	updateTimeout := 200 * time.Millisecond
	r := oos.ResourceTemplate()
	r.Timeouts = &schema.ResourceTimeout{Update: &updateTimeout}
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	})
	priorData.SetId(oosTemplateRetryUnitTestID)
	prior := priorData.State()

	var mu sync.Mutex
	updateCalls := 0
	getCalls := 0
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		updateCalls++
		mu.Unlock()
		assert.Equal(t, "UpdateTemplate", action)
		time.Sleep(400 * time.Millisecond)
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		getCalls++
		mu.Unlock()
		return oosTemplateRetryUnitTestReadResponse(), nil
	})
	defer getPatches.Reset()

	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(map[string]interface{}{
		"content":       "Version: v1\nUpdated: true",
		"template_name": oosTemplateRetryUnitTestID,
	}), aliyunClient)
	assert.Nil(t, err)
	assert.False(t, diff == nil || diff.Empty())
	updated, diags := r.Apply(context.Background(), prior, diff, aliyunClient)
	assert.True(t, diags.HasError())
	if !assert.NotNil(t, updated) {
		return
	}
	assert.Equal(t, oosTemplateRetryUnitTestID, updated.ID)
	mu.Lock()
	updates, gets := updateCalls, getCalls
	mu.Unlock()
	assert.Equal(t, 1, updates)
	assert.Equal(t, 0, gets)
}

func TestUnitAlicloudOOSTemplateCreateTailReadStoppedByBudget(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClient(t)
	createTimeout := 400 * time.Millisecond
	r := oos.ResourceTemplate()
	r.Timeouts = &schema.ResourceTimeout{Create: &createTimeout}

	var mu sync.Mutex
	createCalls := 0
	getCalls := 0
	getStarted := make(chan struct{})
	getFinished := make(chan struct{})
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		createCalls++
		mu.Unlock()
		assert.Equal(t, "CreateTemplate", action)
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		getCalls++
		first := getCalls == 1
		mu.Unlock()
		if first {
			close(getStarted)
		}
		time.Sleep(600 * time.Millisecond)
		if first {
			close(getFinished)
		}
		return oosTemplateRetryUnitTestReadResponse(), nil
	})
	defer getPatches.Reset()

	diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	}), aliyunClient)
	assert.Nil(t, err)
	assert.False(t, diff == nil || diff.Empty())
	created, diags := r.Apply(context.Background(), nil, diff, aliyunClient)
	assert.True(t, diags.HasError())
	if assert.NotNil(t, created) {
		assert.Equal(t, oosTemplateRetryUnitTestID, created.ID)
	}
	select {
	case <-getStarted:
	case <-time.After(2 * time.Second):
		assert.Fail(t, "tail read never started")
	}
	<-getFinished
	mu.Lock()
	creates, gets := createCalls, getCalls
	mu.Unlock()
	assert.Equal(t, 1, creates)
	assert.Equal(t, 1, gets)
}

func oosTemplateRetryUnitTestClientWithMaxRetryTimeout(t *testing.T, seconds int) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &sdkconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "https",
		Endpoints: new(sync.Map), SignVersion: new(sync.Map), SkipRegionValidation: true,
		MaxRetryTimeout: seconds,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestUnitAlicloudOOSTemplateCreateTailReadHonorsMaxRetryTimeoutBudget(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClientWithMaxRetryTimeout(t, 1)
	r := oos.ResourceTemplate()

	var mu sync.Mutex
	createCalls := 0
	getCalls := 0
	getFinished := make(chan struct{})
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		createCalls++
		mu.Unlock()
		assert.Equal(t, "CreateTemplate", action)
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		getCalls++
		first := getCalls == 1
		mu.Unlock()
		time.Sleep(1500 * time.Millisecond)
		if first {
			close(getFinished)
		}
		return oosTemplateRetryUnitTestReadResponse(), nil
	})
	defer getPatches.Reset()

	diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	}), aliyunClient)
	assert.Nil(t, err)
	assert.False(t, diff == nil || diff.Empty())
	created, diags := r.Apply(context.Background(), nil, diff, aliyunClient)
	assert.True(t, diags.HasError())
	if assert.NotNil(t, created) {
		assert.Equal(t, oosTemplateRetryUnitTestID, created.ID)
	}
	<-getFinished
	mu.Lock()
	creates, gets := createCalls, getCalls
	mu.Unlock()
	assert.Equal(t, 1, creates)
	assert.Equal(t, 1, gets)
}

func TestUnitAlicloudOOSTemplateUpdateTailReadHonorsMaxRetryTimeoutBudget(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClientWithMaxRetryTimeout(t, 1)
	r := oos.ResourceTemplate()
	priorData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	})
	priorData.SetId(oosTemplateRetryUnitTestID)
	prior := priorData.State()

	var mu sync.Mutex
	updateCalls := 0
	getCalls := 0
	getFinished := make(chan struct{})
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		updateCalls++
		mu.Unlock()
		assert.Equal(t, "UpdateTemplate", action)
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, _ string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		getCalls++
		first := getCalls == 1
		mu.Unlock()
		time.Sleep(1500 * time.Millisecond)
		if first {
			close(getFinished)
		}
		return oosTemplateRetryUnitTestReadResponse(), nil
	})
	defer getPatches.Reset()

	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(map[string]interface{}{
		"content":       "Version: v1\nUpdated: true",
		"template_name": oosTemplateRetryUnitTestID,
	}), aliyunClient)
	assert.Nil(t, err)
	assert.False(t, diff == nil || diff.Empty())
	updated, diags := r.Apply(context.Background(), prior, diff, aliyunClient)
	assert.True(t, diags.HasError())
	if assert.NotNil(t, updated) {
		assert.Equal(t, oosTemplateRetryUnitTestID, updated.ID)
	}
	<-getFinished
	mu.Lock()
	updates, gets := updateCalls, getCalls
	mu.Unlock()
	assert.Equal(t, 1, updates)
	assert.Equal(t, 1, gets)
}

func TestUnitAlicloudOOSTemplateCreateTailReadSubBudgetThrottlingKeepsID(t *testing.T) {
	aliyunClient := oosTemplateRetryUnitTestClientWithMaxRetryTimeout(t, 1)
	r := oos.ResourceTemplate()

	var mu sync.Mutex
	createCalls := 0
	getCalls := 0
	postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		mu.Lock()
		createCalls++
		mu.Unlock()
		assert.Equal(t, "CreateTemplate", action)
		return map[string]interface{}{
			"Template": map[string]interface{}{
				"TemplateName": oosTemplateRetryUnitTestID,
			},
		}, nil
	})
	defer postPatches.Reset()
	getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		mu.Lock()
		getCalls++
		mu.Unlock()
		assert.Equal(t, "GetTemplate", action)
		return nil, oosTemplateRetryUnitTestThrottlingError("Throttling")
	})
	defer getPatches.Reset()

	diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"content":       "Version: v1",
		"template_name": oosTemplateRetryUnitTestID,
	}), aliyunClient)
	assert.Nil(t, err)
	assert.False(t, diff == nil || diff.Empty())
	start := time.Now()
	created, diags := r.Apply(context.Background(), nil, diff, aliyunClient)
	elapsed := time.Since(start)
	assert.True(t, diags.HasError())
	if assert.NotNil(t, created) {
		assert.Equal(t, oosTemplateRetryUnitTestID, created.ID)
	}
	assert.Less(t, elapsed, 4*time.Second)
	mu.Lock()
	creates, gets := createCalls, getCalls
	mu.Unlock()
	assert.Equal(t, 1, creates)
	assert.GreaterOrEqual(t, gets, 1)
}

func TestUnitAlicloudOOSTemplateCreateTailReadRetryClassBudgetExhaustedFails(t *testing.T) {
	cases := []struct {
		name     string
		readErr  func() error
		wantGets int
	}{
		{
			name: "Server5xx",
			readErr: func() error {
				return &tea.SDKError{
					Code:       tea.String("InternalError"),
					Message:    tea.String("InternalError"),
					StatusCode: tea.Int(500),
				}
			},
			wantGets: 3,
		},
		{
			name:     "TransientInfra",
			readErr:  func() error { return io.EOF },
			wantGets: 4,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			aliyunClient := oosTemplateRetryUnitTestClient(t)
			r := oos.ResourceTemplate()
			var mu sync.Mutex
			createCalls := 0
			getCalls := 0
			postPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, action string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				mu.Lock()
				createCalls++
				mu.Unlock()
				assert.Equal(t, "CreateTemplate", action)
				return map[string]interface{}{
					"Template": map[string]interface{}{
						"TemplateName": oosTemplateRetryUnitTestID,
					},
				}, nil
			})
			defer postPatches.Reset()
			getPatches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				mu.Lock()
				getCalls++
				mu.Unlock()
				assert.Equal(t, "GetTemplate", action)
				return nil, tc.readErr()
			})
			defer getPatches.Reset()

			diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(map[string]interface{}{
				"content":       "Version: v1",
				"template_name": oosTemplateRetryUnitTestID,
			}), aliyunClient)
			assert.Nil(t, err)
			assert.False(t, diff == nil || diff.Empty())
			created, diags := r.Apply(context.Background(), nil, diff, aliyunClient)
			assert.True(t, diags.HasError())
			if assert.NotNil(t, created) {
				assert.Equal(t, oosTemplateRetryUnitTestID, created.ID)
			}
			mu.Lock()
			creates, gets := createCalls, getCalls
			mu.Unlock()
			assert.Equal(t, 1, creates)
			assert.Equal(t, tc.wantGets, gets)
		})
	}
}
