package cloudsso

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	sweep "github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// TestUnitAliCloudCloudSSOAccessConfigurationDeleteFailedTask covers the
// leftover-provisioning cleanup sweep of the delete path with a deprovision
// task that ends in its Failed terminal status. The provisioning entry can
// already be gone when the task fails, so the delete must retry and succeed
// on the next DeleteAccessConfiguration call instead of aborting the destroy.
func TestUnitAliCloudCloudSSOAccessConfigurationDeleteFailedTask(t *testing.T) {
	p := unitTestProviderResources()
	state := &terraform.InstanceState{
		ID:         "d-unit-test:ac-unit-test",
		Attributes: map[string]string{},
	}
	d, _ := schema.InternalMap(p["alicloud_cloud_sso_access_configuration"].Schema).Data(state, nil)

	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)

	deprovisionCalls := 0
	deleteCalls := 0
	deleteConflict := &tea.SDKError{
		Code:       helper.String("DeletionConflict.AccessConfiguration.Provisioning"),
		Data:       helper.String("DeletionConflict.AccessConfiguration.Provisioning"),
		Message:    helper.String("DeletionConflict.AccessConfiguration.Provisioning"),
		StatusCode: tea.Int(400),
	}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
		switch *action {
		case "DeleteAccessConfiguration":
			deleteCalls++
			if deleteCalls == 1 {
				return nil, deleteConflict
			}
			return map[string]interface{}{"RequestId": "test-request-id"}, nil
		case "ListAccessConfigurationProvisionings":
			return map[string]interface{}{
				"AccessConfigurationProvisionings": []interface{}{
					map[string]interface{}{
						"DirectoryId":           "d-unit-test",
						"AccessConfigurationId": "ac-unit-test",
						"TargetType":            "RD-Account",
						"TargetId":              "12345",
					},
				},
			}, nil
		case "DeprovisionAccessConfiguration":
			deprovisionCalls++
			return map[string]interface{}{
				"Tasks": []interface{}{
					map[string]interface{}{"TaskId": "t-failed"},
				},
			}, nil
		case "GetTaskStatus":
			return map[string]interface{}{
				"TaskStatus": map[string]interface{}{"Status": "Failed"},
			}, nil
		}
		return nil, nil
	})
	defer patches.Reset()

	err = resourceAliCloudCloudSsoAccessConfigurationDelete(d, rawClient)

	assert.NoError(t, err)
	assert.Equal(t, 2, deleteCalls)
	assert.Equal(t, 1, deprovisionCalls)
}

// TestUnitCloudssoIsTaskFailStateError pins the error-chain classification
// the delete sweep relies on: the task-fail-state marker survives the
// errs.ComplexError layers the service helpers wrap it in.
func TestUnitCloudssoIsTaskFailStateError(t *testing.T) {
	leaf := &taskFailStateError{cause: errs.Error("task failed")}
	assert.True(t, isTaskFailStateError(leaf))
	assert.True(t, isTaskFailStateError(errs.WrapError(errs.WrapErrorf(leaf, errs.IdMsg, "d-1:ac-1"))))
	assert.False(t, sweepErrorTerminal(errs.WrapError(leaf)))
	assert.False(t, isTaskFailStateError(errs.WrapError(errs.Error("plain failure"))))
	assert.False(t, isTaskFailStateError(nil))
	assert.True(t, strings.Contains(leaf.Error(), "task failed"))
}
