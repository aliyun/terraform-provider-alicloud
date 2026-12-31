package ecs

import (
	"reflect"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/responses"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/stretchr/testify/assert"
)

func TestUnitInstanceModifyInstanceSecurityGroups(t *testing.T) {
	svc := Service{client: &tfclient.AliyunClient{}}

	t.Run("RejectsEmptyTargetSet", func(t *testing.T) {
		err := svc.ModifyInstanceSecurityGroups("i-test", nil, time.Minute)
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "must join at least one security group")
	})

	t.Run("ZeroTimeoutStillPerformsTheWrite", func(t *testing.T) {
		called := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost",
			func(_ *tfclient.AliyunClient, product, version, action string, query, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
				called = true
				assert.Equal(t, "ModifyInstanceAttribute", action)
				assert.Equal(t, []string{"sg-new"}, body["SecurityGroupIds"])
				return map[string]interface{}{"RequestId": "mock-request-id"}, nil
			})
		err := svc.ModifyInstanceSecurityGroups("i-test", []string{"sg-new"}, 0)
		patches.Reset()
		assert.Nil(t, err)
		assert.True(t, called)
	})

	t.Run("ZeroTimeoutFailsFastOnNonRetryableError", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost",
			func(_ *tfclient.AliyunClient, product, version, action string, query, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
				return nil, &tea.SDKError{
					Code:       tea.String("InvalidSecurityGroupId.NotFound"),
					Message:    tea.String("mock not found"),
					StatusCode: tea.Int(400),
				}
			})
		err := svc.ModifyInstanceSecurityGroups("i-test", []string{"sg-new"}, 0)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("FailsImmediatelyOnStatusConflictError", func(t *testing.T) {
		calls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost",
			func(_ *tfclient.AliyunClient, product, version, action string, query, body map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
				calls++
				return nil, &tea.SDKError{
					Code:       tea.String("IncorrectInstanceStatus"),
					Message:    tea.String("mock status conflict"),
					StatusCode: tea.Int(403),
				}
			})
		err := svc.ModifyInstanceSecurityGroups("i-test", []string{"sg-new"}, 0)
		patches.Reset()
		assert.NotNil(t, err)
		assert.Equal(t, 1, calls)
	})
}

func TestUnitInstanceSecurityGroupsSchemaLimit(t *testing.T) {
	schema := resourceAliCloudInstance().Schema["security_groups"]
	assert.Equal(t, 51, schema.MaxItems)
}

func TestUnitInstanceJoinSecurityGroups(t *testing.T) {
	svc := Service{client: &tfclient.AliyunClient{}}

	t.Run("TreatsAlreadyJoinedAsSuccess", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "EcsSdkRpc",
			func(_ *tfclient.AliyunClient, req requests.AcsRequest, resp responses.AcsResponse) (interface{}, error) {
				return nil, &tea.SDKError{
					Code:       tea.String("InvalidInstanceId.AlreadyExists"),
					Message:    tea.String("mock already joined"),
					StatusCode: tea.Int(400),
				}
			})
		err := svc.JoinSecurityGroups("i-test", []string{"sg-a"})
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("FailsOnRealError", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "EcsSdkRpc",
			func(_ *tfclient.AliyunClient, req requests.AcsRequest, resp responses.AcsResponse) (interface{}, error) {
				return nil, &tea.SDKError{
					Code:       tea.String("InvalidSecurityGroupId.NotFound"),
					Message:    tea.String("mock group not found"),
					StatusCode: tea.Int(400),
				}
			})
		err := svc.JoinSecurityGroups("i-test", []string{"sg-a"})
		patches.Reset()
		assert.NotNil(t, err)
	})
}

func TestUnitInstanceLeaveSecurityGroups(t *testing.T) {
	svc := Service{client: &tfclient.AliyunClient{}}

	t.Run("TreatsGroupNotFoundAsSuccess", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "EcsSdkRpc",
			func(_ *tfclient.AliyunClient, req requests.AcsRequest, resp responses.AcsResponse) (interface{}, error) {
				return nil, &tea.SDKError{
					Code:       tea.String("InvalidSecurityGroupId.NotFound"),
					Message:    tea.String("mock group not found"),
					StatusCode: tea.Int(400),
				}
			})
		err := svc.LeaveSecurityGroups("i-test", []string{"sg-a"})
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("FailsOnLastGroupError", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "EcsSdkRpc",
			func(_ *tfclient.AliyunClient, req requests.AcsRequest, resp responses.AcsResponse) (interface{}, error) {
				return nil, &tea.SDKError{
					Code:       tea.String("InvalidOperation.AtLeastInOneGroup"),
					Message:    tea.String("mock last group"),
					StatusCode: tea.Int(400),
				}
			})
		err := svc.LeaveSecurityGroups("i-test", []string{"sg-a"})
		patches.Reset()
		assert.NotNil(t, err)
	})
}
