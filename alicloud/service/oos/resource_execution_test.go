package oos_test

import (
	"encoding/json"
	"fmt"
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

	"github.com/PaesslerAG/jsonpath"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/oos"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func init() {
	resource.AddTestSweepers("alicloud_oos_execution", &resource.Sweeper{
		Name: "alicloud_oos_execution",
		F:    testSweepOosExecution,
	})
}

func testSweepOosExecution(region string) error {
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
	action := "ListExecutions"
	for {
		response, err = client.RpcPost("oos", "2019-06-01", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "testSweepOosExecution", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.Executions", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.Executions", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			skip := true
			name := item["TemplateName"]
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name.(string)), strings.ToLower(prefix)) {
					skip = false
				}
			}
			if skip {
				log.Printf("[INFO] Skipping OOS Execution: %s", item["ExecutionId"].(string))
				continue
			}
			action = "DeleteExecutions"
			request := map[string]interface{}{
				"ExecutionIds": convert.ConvertListToJsonString(convert.ConvertListStringToListInterface([]string{item["ExecutionId"].(string)})),
				// Waiting executions, e.g. from timer trigger tests, are rejected
				// by DeleteExecutions without force.
				"Force": true,
			}
			_, err = client.RpcPost("oos", "2019-06-01", action, nil, request, false)
			if err != nil {
				log.Printf("[ERROR] Failed to delete OOS Execution (%s): %s", item["ExecutionId"].(string), err)
			}
			// Waiting 5 seconds to ensure OOS Execution have been deleted.
			time.Sleep(5 * time.Second)
			log.Printf("[INFO] Delete OOS Execution success: %s ", item["ExecutionId"].(string))
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil
}

func TestAccAliCloudOOSExecution_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_execution.default"
	ra := acctest.ResourceAttrInit(resourceId, OosExecutionMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosExecution")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccOosExecution%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, OosExecutionBasicdependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name": "${alicloud_oos_template.default.template_name}",
					"parameters":    `{\"Status\":\"Running\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name": acctest.CHECKSET,
						"parameters":    acctest.CHECKSET,
						"mode":          "Automatic",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func TestAccAliCloudOOSExecution_complete(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_execution.default"
	ra := acctest.ResourceAttrInit(resourceId, OosExecutionMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosExecution")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccOosExecution%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, OosExecutionBasicdependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name":       "${alicloud_oos_template.default.template_name}",
					"description":         "From TF Test",
					"parameters":          `{\"Status\":\"Running\"}`,
					"mode":                "Automatic",
					"safety_check":        "Skip",
					"template_version":    "${alicloud_oos_template.default.template_version}",
					"loop_mode":           "",
					"parent_execution_id": "",
					"template_content":    "",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Execution Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name":       acctest.CHECKSET,
						"description":         "From TF Test",
						"parameters":          acctest.CHECKSET,
						"mode":                "Automatic",
						"safety_check":        "Skip",
						"template_version":    acctest.CHECKSET,
						"loop_mode":           "",
						"parent_execution_id": "",
						"template_content":    "",
						"tags.%":              "2",
						"tags.Created":        "TF",
						"tags.For":            "Execution Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func TestAccAliCloudOOSExecution_timerTrigger(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_execution.default"
	ra := acctest.ResourceAttrInit(resourceId, OosExecutionMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosExecution")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccOosExecutionTimer%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, OosExecutionTimerTriggerDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name": "${alicloud_oos_template.default.template_name}",
					"parameters":    `{\"Status\":\"Running\",\"OOSAssumeRole\":\"${alicloud_ram_role.default.name}\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name": acctest.CHECKSET,
						"status":        "Waiting",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudOOSExecution_highRiskWaiting(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_oos_execution.default"
	ra := acctest.ResourceAttrInit(resourceId, OosExecutionMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return oos.NewOosService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeOosExecution")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccOosExecutionHighRisk%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, OosExecutionHighRiskWaitingDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"template_name": "${alicloud_oos_template.default.template_name}",
					"safety_check":  "ConfirmEveryHighRiskAction",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"template_name": acctest.CHECKSET,
						"mode":          "Automatic",
						"safety_check":  "ConfirmEveryHighRiskAction",
						"status":        "Waiting",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var OosExecutionMap = map[string]string{
	"create_date": acctest.CHECKSET,
	"executed_by": acctest.CHECKSET,
	"is_parent":   acctest.CHECKSET,
	"start_date":  acctest.CHECKSET,
	"status":      acctest.CHECKSET,
	"template_id": acctest.CHECKSET,
	"update_date": acctest.CHECKSET,
}

func OosExecutionBasicdependence(name string) string {
	return fmt.Sprintf(`
		resource "alicloud_oos_template" "default" {
		  content= <<EOF
		  {
			"FormatVersion": "OOS-2019-06-01",
			"Description": "Describe instances of given status",
			"Parameters":{
			  "Status":{
				"Type": "String",
				"Description": "(Required) The status of the Ecs instance."
			  }
			},
			"Tasks": [
			  {
				"Properties" :{
				  "Parameters":{
					"Status": "{{ Status }}"
				  },
				  "API": "DescribeInstances",
				  "Service": "Ecs"
				},
				"Name": "foo",
				"Action": "ACS::ExecuteApi"
			  }]
		  }
		  EOF
		  template_name = "%s"
		  version_name = "test"
		  tags = {
			"Created" = "TF",
			"For" = "template Test"
		  }
		}
	`, name)
}

func OosExecutionTimerTriggerDependence(name string) string {
	return fmt.Sprintf(`
		resource "alicloud_ram_role" "default" {
		  role_name = "%s-role"
		  force     = true
		  assume_role_policy_document = <<EOF
		  {
			"Statement": [
			  {
				"Action": "sts:AssumeRole",
				"Effect": "Allow",
				"Principal": {
				  "Service": [
					"oos.aliyuncs.com"
				  ]
				}
			  }
			],
			"Version": "1"
		  }
		  EOF
		}

		resource "alicloud_oos_template" "default" {
		  content= <<EOF
		  {
			"FormatVersion": "OOS-2019-06-01",
			"Description": "Timer trigger test",
			"Parameters":{
			  "Status":{
				"Type": "String",
				"Description": "(Required) The status of the Ecs instance."
			  },
			  "OOSAssumeRole":{
				"Type": "String",
				"Description": "(Required) The RAM role OOS assumes to run trigger executions."
			  }
			},
			"RamRole": "{{ OOSAssumeRole }}",
			"Tasks": [
			  {
				"Properties" :{
				  "Type": "at",
				  "Expression": "2031-01-01T00:00:00Z",
				  "EndDate": "2031-12-31T00:00:00Z"
				},
				"Name": "timer",
				"Action": "ACS::TimerTrigger"
			  },
			  {
				"Properties" :{
				  "Parameters":{
					"Status": "{{ Status }}"
				  },
				  "API": "DescribeInstances",
				  "Service": "Ecs"
				},
				"Name": "foo",
				"Action": "ACS::ExecuteApi"
			  }]
		  }
		  EOF
		  template_name = "%s"
		  version_name = "test"
		}
	`, name, name)
}

func OosExecutionHighRiskWaitingDependence(name string) string {
	return fmt.Sprintf(`
		resource "alicloud_oos_template" "default" {
		  content= <<EOF
		  {
			"FormatVersion": "OOS-2019-06-01",
			"Description": "High risk confirmation waiting test",
			"Tasks": [
			  {
				"Name": "stopInstance",
				"Action": "ACS::ECS::StopInstance",
				"Properties": {
				  "instanceId": "i-notexist12345"
				}
			  }
			]
		  }
		  EOF
		  template_name = "%s"
		  version_name = "test"
		}
	`, name)
}

func TestUnitAlicloudOOSExecution(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_oos_execution"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_oos_execution"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"description":         "From TF Test",
		"parameters":          `{\"Status\":\"Running\"}`,
		"loop_mode":           "loop_mode",
		"mode":                "mode",
		"parent_execution_id": "parent_execution_id",
		"safety_check":        "safety_check",
		"template_content":    "template_content",
		"template_name":       "template_name",
		"template_version":    "template_version",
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
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"Executions": []interface{}{
			map[string]interface{}{
				"Counters":   "counters",
				"CreateDate": "create_date",
				"EndDate":    "end_date",
				"ExecutedBy": "executed_by",
				"IsParent":   "is_parent",
				"Mode":       "mode",
				"Outputs":    "outputs",
				"Parameters": map[string]interface{}{"Status": "Running"},
				"Tags": map[string]interface{}{
					"Created": "TF",
					"For":     "Test",
				},
				"ParentExecutionId": "parent_execution_id",
				"RamRole":           "ram_role",
				"StartDate":         "start_date",
				"Status":            "Success",
				"StatusMessage":     "status_message",
				"TemplateId":        "template_id",
				"TemplateName":      "template_name",
				"TemplateVersion":   "template_version",
				"UpdateDate":        "update_date",
				"ExecutionId":       "MockExecutionId",
			},
		},
		"Execution": map[string]interface{}{
			"ExecutionId": "MockExecutionId",
		},
	}
	// Counters as a map with numeric values exercises the map→JSON conversion
	// branch of Read, unlike the string Counters of the mocks above.
	ReadCountersMapMockResponse := map[string]interface{}{
		"Executions": []interface{}{
			map[string]interface{}{
				"Counters": map[string]interface{}{
					"Success": json.Number("1"),
					"Failed":  json.Number("0"),
					"Total":   3,
					"Ratio":   0.5,
				},
				"CreateDate": "create_date",
				"EndDate":    "end_date",
				"ExecutedBy": "executed_by",
				"IsParent":   "is_parent",
				"Mode":       "mode",
				"Outputs":    "outputs",
				"Parameters": map[string]interface{}{"Status": "Running"},
				"Tags": map[string]interface{}{
					"Created": "TF",
					"For":     "Test",
				},
				"ParentExecutionId": "parent_execution_id",
				"RamRole":           "ram_role",
				"StartDate":         "start_date",
				"Status":            "Success",
				"StatusMessage":     "status_message",
				"TemplateId":        "template_id",
				"TemplateName":      "template_name",
				"TemplateVersion":   "template_version",
				"UpdateDate":        "update_date",
				"ExecutionId":       "MockExecutionId",
			},
		},
		"Execution": map[string]interface{}{
			"ExecutionId": "MockExecutionId",
		},
	}
	TimerTriggerMockResponse := map[string]interface{}{
		"Executions": []interface{}{
			map[string]interface{}{
				"Category":          "TimerTrigger",
				"Counters":          "counters",
				"CreateDate":        "create_date",
				"EndDate":           "end_date",
				"ExecutedBy":        "executed_by",
				"IsParent":          true,
				"Mode":              "mode",
				"Outputs":           "outputs",
				"Parameters":        map[string]interface{}{"Status": "Running"},
				"ParentExecutionId": "parent_execution_id",
				"RamRole":           "ram_role",
				"SafetyCheck":       "Skip",
				"StartDate":         "start_date",
				"Status":            "Waiting",
				"StatusMessage":     "status_message",
				"TemplateId":        "template_id",
				"TemplateName":      "template_name",
				"TemplateVersion":   "template_version",
				"UpdateDate":        "update_date",
				"ExecutionId":       "MockExecutionId",
			},
		},
		"Execution": map[string]interface{}{
			"ExecutionId": "MockExecutionId",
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
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_oos_execution", "MockExecutionId"))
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
		"CreateTimerTriggerNormal": func(errorCode string) (map[string]interface{}, error) {
			result := TimerTriggerMockResponse
			return result, nil
		},
		"ReadCountersMapNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadCountersMapMockResponse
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
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewOosClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := oos.ResourceAlicloudOosExecutionCreate(d, rawClient)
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
		err := oos.ResourceAlicloudOosExecutionCreate(d, rawClient)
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
		err := oos.ResourceAlicloudOosExecutionCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})
	t.Run("CreateTimerTriggerNormal", func(t *testing.T) {
		dTimer, _ := schema.InternalMap(p["alicloud_oos_execution"].Schema).Data(nil, nil)
		dTimer.MarkNewResource()
		for key, value := range map[string]interface{}{
			"parameters":    `{\"Status\":\"Running\"}`,
			"template_name": "template_name",
		} {
			err := dTimer.Set(key, value)
			assert.Nil(t, err)
		}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["CreateTimerTriggerNormal"]("")
		})
		err := oos.ResourceAlicloudOosExecutionCreate(dTimer, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, "MockExecutionId", dTimer.Id())
		assert.Equal(t, "Waiting", dTimer.Get("status"))
	})

	// Set ID for Update and Delete Method
	d.SetId("MockExecutionId")
	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewOosClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := oos.ResourceAlicloudOosExecutionDelete(d, rawClient)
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
		err := oos.ResourceAlicloudOosExecutionDelete(d, rawClient)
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
		err := oos.ResourceAlicloudOosExecutionDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})
	t.Run("DeleteWaitingExecutionForceRetry", func(t *testing.T) {
		deleteRejected := true
		forceRequested := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, request map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if deleteRejected {
				deleteRejected = false
				return nil, &tea.SDKError{
					Code:       tea.String("Execution.DeleteFailed"),
					Data:       tea.String("Current status (Waiting) is not allowed to delete"),
					Message:    tea.String("Current status (Waiting) is not allowed to delete"),
					StatusCode: tea.Int(400),
				}
			}
			if _, ok := request["Force"]; ok {
				forceRequested = true
			}
			return responseMock["DeleteNormal"]("")
		})
		err := oos.ResourceAlicloudOosExecutionDelete(d, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.True(t, forceRequested)
	})

	//Read
	t.Run("ReadCountersMapNormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			return responseMock["ReadCountersMapNormal"]("")
		})
		err := oos.ResourceAlicloudOosExecutionRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
		// json.Number, int and float64 counters all convert to JSON numbers,
		// with keys marshalled in sorted order.
		assert.Equal(t, `{"Failed":0,"Ratio":0.5,"Success":1,"Total":3}`, d.Get("counters"))
	})

	t.Run("ReadDescribeOosExecutionNotFound", func(t *testing.T) {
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
		err := oos.ResourceAlicloudOosExecutionRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeOosExecutionAbnormal", func(t *testing.T) {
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
		err := oos.ResourceAlicloudOosExecutionRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

func TestUnitAlicloudOOSExecutionWaiting(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	var current atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "StartExecution":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "test",
				"Execution": map[string]interface{}{"ExecutionId": "exec-unit-waiting"},
			})
		case "ListExecutions":
			_ = json.NewEncoder(w).Encode(current.Load())
		default:
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidAction", "Message": r.Form.Get("Action")})
		}
	}))
	t.Cleanup(server.Close)
	client := oosHermeticUnitClient(t, server.URL)

	cases := []struct {
		name     string
		category string
		mode     string
		status   string
	}{
		{"ApprovalWaiting", "Other", "Automatic", "Waiting"},
		{"DebugWaiting", "Other", "Debug", "Waiting"},
		{"TriggerWaiting", "TimerTrigger", "Automatic", "Waiting"},
		{"Success", "Other", "Automatic", "Success"},
		{"Failed", "Other", "Automatic", "Failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			current.Store(map[string]interface{}{
				"RequestId": "test",
				"Executions": []interface{}{
					map[string]interface{}{
						"ExecutionId":     "exec-unit-waiting",
						"Status":          tc.status,
						"Category":        tc.category,
						"Mode":            tc.mode,
						"TemplateName":    "template_name",
						"TemplateVersion": "v1",
						"Parameters":      map[string]interface{}{"Status": "Running"},
					},
				},
			})
			d, _ := schema.InternalMap(p["alicloud_oos_execution"].Schema).Data(nil, nil)
			d.MarkNewResource()
			for key, value := range map[string]interface{}{
				"parameters":    "{\"Status\":\"Running\"}",
				"template_name": "template_name",
				"mode":          tc.mode,
			} {
				assert.Nil(t, d.Set(key, value))
			}
			err := oos.ResourceAlicloudOosExecutionCreate(d, client)
			assert.Nil(t, err)
			assert.Equal(t, "exec-unit-waiting", d.Id())
			assert.Equal(t, tc.status, d.Get("status"))
		})
	}
}

func oosHermeticUnitClient(t *testing.T, serverURL string) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	endpoints.Store("oos", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}
