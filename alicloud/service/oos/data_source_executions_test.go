package oos_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudOOSExecutionsDataSource(t *testing.T) {
	resourceId := "data.alicloud_oos_executions.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccOosTemplate-%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourceOosExecutionsDependence)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alicloud_oos_execution.default.id}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alicloud_oos_execution.default.id}-fake"},
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids":    []string{"${alicloud_oos_execution.default.id}"},
			"status": "Success",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids":    []string{"${alicloud_oos_execution.default.id}"},
			"status": "Cancelled",
		}),
	}
	templateNameConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids":           []string{"${alicloud_oos_execution.default.id}"},
			"template_name": "${alicloud_oos_template.default.template_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids":           []string{"${alicloud_oos_execution.default.id}"},
			"template_name": "${alicloud_oos_template.default.template_name}-fake",
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids":           []string{"${alicloud_oos_execution.default.id}"},
			"status":        "Success",
			"template_name": "${alicloud_oos_template.default.template_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids":           []string{"${alicloud_oos_execution.default.id}"},
			"status":        "Cancelled",
			"template_name": "${alicloud_oos_template.default.template_name}",
		}),
	}
	var existOosExecutionMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                            "1",
			"ids.0":                            acctest.CHECKSET,
			"executions.#":                     "1",
			"executions.0.category":            "Other",
			"executions.0.counters":            acctest.CHECKSET,
			"executions.0.create_date":         acctest.CHECKSET,
			"executions.0.end_date":            acctest.CHECKSET,
			"executions.0.executed_by":         acctest.CHECKSET,
			"executions.0.id":                  acctest.CHECKSET,
			"executions.0.execution_id":        acctest.CHECKSET,
			"executions.0.is_parent":           "false",
			"executions.0.mode":                "Automatic",
			"executions.0.outputs":             acctest.CHECKSET,
			"executions.0.parameters":          acctest.CHECKSET,
			"executions.0.parent_execution_id": "",
			"executions.0.ram_role":            "",
			"executions.0.start_date":          acctest.CHECKSET,
			"executions.0.status":              "Success",
			"executions.0.status_message":      "",
			"executions.0.status_reason":       "",
			"executions.0.template_id":         acctest.CHECKSET,
			"executions.0.template_name":       name,
			"executions.0.template_version":    acctest.CHECKSET,
			"executions.0.update_date":         acctest.CHECKSET,
		}
	}

	var fakeOosExecutionMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":        "0",
			"executions.#": "0",
		}
	}

	var oosExecutionsInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existOosExecutionMapFunc,
		FakeMapFunc:  fakeOosExecutionMapFunc,
	}

	oosExecutionsInfo.DataSourceTestCheck(t, 0, statusConf, idsConf, templateNameConf, allConf)
}

func TestUnitAlicloudOOSExecutionsDataSource(t *testing.T) {
	dataSource := acctest.Provider.DataSourcesMap["alicloud_oos_executions"]
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}

	newExecution := func(id string) map[string]interface{} {
		return map[string]interface{}{
			"Category":          "Other",
			"Counters":          map[string]interface{}{"Success": float64(1), "Failed": float64(0)},
			"CreateDate":        "2026-12-25T00:00:00Z",
			"EndDate":           "",
			"ExecutedBy":        "executed_by",
			"ExecutionId":       id,
			"IsParent":          false,
			"Mode":              "Automatic",
			"Outputs":           `{"Status":"Running"}`,
			"Parameters":        map[string]interface{}{"Status": "Running"},
			"ParentExecutionId": "",
			"RamRole":           "",
			"StartDate":         "2026-12-25T00:00:00Z",
			"Status":            "Success",
			"StatusMessage":     "",
			"StatusReason":      "",
			"TemplateId":        "template-1",
			"TemplateName":      "template_name",
			"TemplateVersion":   "v1",
			"UpdateDate":        "2026-12-25T00:00:00Z",
		}
	}

	readWithResponse := func(t *testing.T, response map[string]interface{}) (*schema.ResourceData, error) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost",
			func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				return response, nil
			})
		defer patches.Reset()

		d, err := schema.InternalMap(dataSource.Schema).Data(nil, nil)
		assert.NoError(t, err)
		var readErr error
		assert.NotPanics(t, func() {
			readErr = dataSource.Read(d, rawClient)
		})
		return d, readErr
	}

	malformedCases := []struct {
		name         string
		response     map[string]interface{}
		errSubstring string
	}{
		{name: "missing executions", response: map[string]interface{}{}, errSubstring: "unknown key Executions"},
		{name: "null executions", response: map[string]interface{}{"Executions": nil}, errSubstring: "unexpected type <nil> for $.Executions, expected array"},
		{name: "string executions", response: map[string]interface{}{"Executions": "exec-1"}, errSubstring: "unexpected type string for $.Executions, expected array"},
		{name: "object executions", response: map[string]interface{}{"Executions": map[string]interface{}{"ExecutionId": "exec-1"}}, errSubstring: "for $.Executions, expected array"},
		{name: "number executions", response: map[string]interface{}{"Executions": float64(1)}, errSubstring: "unexpected type float64 for $.Executions, expected array"},
		{name: "string element", response: map[string]interface{}{"Executions": []interface{}{"exec-1"}}, errSubstring: "unexpected type string for $.Executions[0], expected object"},
		{name: "number element", response: map[string]interface{}{"Executions": []interface{}{float64(1)}}, errSubstring: "unexpected type float64 for $.Executions[0], expected object"},
		{name: "null element", response: map[string]interface{}{"Executions": []interface{}{nil}}, errSubstring: "unexpected type <nil> for $.Executions[0], expected object"},
		{name: "mixed valid and invalid elements", response: map[string]interface{}{"Executions": []interface{}{newExecution("exec-1"), "exec-2"}}, errSubstring: "unexpected type string for $.Executions[1], expected object"},
	}
	for _, tt := range malformedCases {
		t.Run(tt.name, func(t *testing.T) {
			response := make(map[string]interface{}, len(tt.response)+2)
			for k, v := range tt.response {
				response[k] = v
			}
			response["Outputs"] = `{"Password":"secret-output-value"}`
			response["Parameters"] = map[string]interface{}{"AccessToken": "secret-parameter-value"}
			d, err := readWithResponse(t, response)
			if assert.Error(t, err) {
				assert.Contains(t, err.Error(), tt.errSubstring)
				assert.Contains(t, err.Error(), "$.Executions")
				assert.NotContains(t, err.Error(), "secret-output-value")
				assert.NotContains(t, err.Error(), "secret-parameter-value")
			}
			assert.Empty(t, d.Id())
			assert.Empty(t, d.Get("ids"))
			assert.Empty(t, d.Get("executions"))
		})
	}

	t.Run("normal object array", func(t *testing.T) {
		d, err := readWithResponse(t, map[string]interface{}{
			"Executions": []interface{}{newExecution("exec-1")},
		})
		assert.NoError(t, err)
		assert.Equal(t, []interface{}{"exec-1"}, d.Get("ids"))
		executions, ok := d.Get("executions").([]interface{})
		if assert.True(t, ok) && assert.Len(t, executions, 1) {
			mapping, ok := executions[0].(map[string]interface{})
			if assert.True(t, ok) {
				assert.Equal(t, "exec-1", mapping["execution_id"])
				assert.Equal(t, "Success", mapping["status"])
				assert.Equal(t, `{"Status":"Running"}`, mapping["parameters"])
				assert.Equal(t, `{"Failed":0,"Success":1}`, mapping["counters"])
			}
		}
	})

	t.Run("empty object array", func(t *testing.T) {
		d, err := readWithResponse(t, map[string]interface{}{
			"Executions": []interface{}{},
		})
		assert.NoError(t, err)
		assert.Empty(t, d.Get("ids"))
		assert.Empty(t, d.Get("executions"))
		assert.Equal(t, helper.DataResourceIdHash([]string{}), d.Id())
	})

	t.Run("normal object array writes output file", func(t *testing.T) {
		outputFile := filepath.Join(t.TempDir(), "executions.json")
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost",
			func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				return map[string]interface{}{
					"Executions": []interface{}{newExecution("exec-1")},
				}, nil
			})
		defer patches.Reset()

		d, err := schema.InternalMap(dataSource.Schema).Data(nil, nil)
		assert.NoError(t, err)
		assert.NoError(t, d.Set("output_file", outputFile))
		assert.NoError(t, dataSource.Read(d, rawClient))
		assert.Equal(t, []interface{}{"exec-1"}, d.Get("ids"))

		expected := []map[string]interface{}{{
			"category":            "Other",
			"counters":            `{"Failed":0,"Success":1}`,
			"create_date":         "2026-12-25T00:00:00Z",
			"end_date":            "",
			"executed_by":         "executed_by",
			"id":                  "exec-1",
			"execution_id":        "exec-1",
			"is_parent":           false,
			"mode":                "Automatic",
			"outputs":             `{"Status":"Running"}`,
			"parameters":          `{"Status":"Running"}`,
			"parent_execution_id": "",
			"ram_role":            "",
			"start_date":          "2026-12-25T00:00:00Z",
			"status":              "Success",
			"status_message":      "",
			"status_reason":       "",
			"template_id":         "template-1",
			"template_name":       "template_name",
			"template_version":    "v1",
			"update_date":         "2026-12-25T00:00:00Z",
		}}
		expectedContent, err := json.MarshalIndent(expected, "", "\t")
		assert.NoError(t, err)
		content, err := os.ReadFile(outputFile)
		assert.NoError(t, err)
		assert.Equal(t, string(expectedContent), string(content))
	})

	t.Run("ids filter", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost",
			func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				return map[string]interface{}{
					"Executions": []interface{}{newExecution("exec-1"), newExecution("exec-2")},
				}, nil
			})
		defer patches.Reset()

		d, err := schema.InternalMap(dataSource.Schema).Data(nil, nil)
		assert.NoError(t, err)
		assert.NoError(t, d.Set("ids", []interface{}{"exec-2"}))
		assert.NoError(t, dataSource.Read(d, rawClient))
		assert.Equal(t, []interface{}{"exec-2"}, d.Get("ids"))
		executions, ok := d.Get("executions").([]interface{})
		if assert.True(t, ok) && assert.Len(t, executions, 1) {
			mapping, ok := executions[0].(map[string]interface{})
			if assert.True(t, ok) {
				assert.Equal(t, "exec-2", mapping["execution_id"])
			}
		}
	})

	t.Run("next token pagination", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost",
			func(_ *tfclient.AliyunClient, _, _, _ string, _, request map[string]interface{}, _ bool) (map[string]interface{}, error) {
				calls++
				if calls == 1 {
					return map[string]interface{}{
						"Executions": []interface{}{newExecution("exec-1")},
						"NextToken":  "token-1",
					}, nil
				}
				if assert.Equal(t, "token-1", request["NextToken"]) {
					return map[string]interface{}{
						"Executions": []interface{}{newExecution("exec-2")},
					}, nil
				}
				return map[string]interface{}{"Executions": []interface{}{}}, nil
			})
		defer patches.Reset()

		d, err := schema.InternalMap(dataSource.Schema).Data(nil, nil)
		assert.NoError(t, err)
		assert.NoError(t, dataSource.Read(d, rawClient))
		assert.Equal(t, 2, calls)
		assert.Equal(t, []interface{}{"exec-1", "exec-2"}, d.Get("ids"))
	})
}

func dataSourceOosExecutionsDependence(name string) string {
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
		
		resource "alicloud_oos_execution" "default"{
			template_name = alicloud_oos_template.default.template_name
			description = "From TF Test"
			parameters = <<EOF
				{"Status":"Running"}
		  	EOF
		}
	`, name)
}
