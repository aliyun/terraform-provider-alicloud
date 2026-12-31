package ebs

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/stretchr/testify/assert"
)

func TestUnitDiskPoolUpdateWaiterStatus(t *testing.T) {
	cases := []struct {
		name             string
		object           map[string]interface{}
		targetCapacityGb int64
		isShrink         bool
		expected         string
		expectError      bool
	}{
		{
			name: "running with the target capacity settles the wait",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 11264,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "running with the old capacity keeps the wait pending",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "shrink stays pending while running at the old capacity",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 11264,
			},
			targetCapacityGb: 10240,
			isShrink:         true,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "shrink settles at the target capacity",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 10240,
			isShrink:         true,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "shrink stays pending below the target capacity",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 11264,
			isShrink:         true,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "running without CapacityGb keeps the wait pending",
			object: map[string]interface{}{
				"Status": "Running",
			},
			targetCapacityGb: 11264,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "running with a null CapacityGb keeps the wait pending",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": nil,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "running with the target capacity as a json.Number settles the wait",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": json.Number("11264"),
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "running with the old capacity as a json.Number keeps the wait pending",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": json.Number("10240"),
			},
			targetCapacityGb: 11264,
			expected:         diskPoolUpdatePendingCapacity,
		},
		{
			name: "running with the target capacity as a string settles the wait",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": "11264",
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "running with an unparsable CapacityGb is an error instead of pending forever",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": true,
			},
			targetCapacityGb: 11264,
			expectError:      true,
		},
		{
			name: "running with the capacity pushed past the target settles the wait",
			object: map[string]interface{}{
				"Status":     "Running",
				"CapacityGb": 12288,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusRunning,
		},
		{
			name: "creating is passed through regardless of the capacity",
			object: map[string]interface{}{
				"Status":     "Creating",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusCreating,
		},
		{
			name: "deleting is passed through regardless of the capacity",
			object: map[string]interface{}{
				"Status":     "Deleting",
				"CapacityGb": 10240,
			},
			targetCapacityGb: 11264,
			expected:         diskPoolStatusDeleting,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, err := diskPoolUpdateWaiterStatus(c.object, c.targetCapacityGb, c.isShrink)
			if c.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "$.DiskPool.CapacityGb")
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, c.expected, status)
		})
	}
}

func TestUnitDiskPoolUpdateWaiterKeepsWaitingUntilCapacitySettles(t *testing.T) {
	responses := []map[string]interface{}{
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     "Running",
			"CapacityGb": 10240,
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     "Running",
			"CapacityGb": 10240,
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     "Running",
			"CapacityGb": 11264,
		},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			object := responses[calls]
			calls++
			return object, nil
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolUpdateStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou", 11264, false, []string{diskPoolStatusDeleting})

	statuses := []string{}
	for i := 0; i < 2; i++ {
		object, status, err := refresh()
		assert.NoError(t, err)
		assert.NotNil(t, object)
		statuses = append(statuses, status)
		assert.Equal(t, diskPoolUpdatePendingCapacity, status)
	}

	stateConf := &retry.StateChangeConf{
		Pending:    []string{diskPoolUpdatePendingCapacity, diskPoolStatusCreating},
		Target:     []string{diskPoolStatusRunning},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

func TestUnitDiskPoolUpdateRefreshReportsFailState(t *testing.T) {
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"DiskPoolId": "dp-unit-test",
				"Status":     diskPoolStatusDeleting,
			}, nil
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolUpdateStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou", 11264, false, diskPoolWaiterFailStatuses())
	_, _, err := refresh()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), diskPoolStatusDeleting)
}

func TestUnitDiskPoolDeleteRefreshSettlesOnBothTerminalOutcomes(t *testing.T) {
	cases := []struct {
		name           string
		object         map[string]interface{}
		describeError  error
		expectedObject bool
		expectedStatus string
	}{
		{
			name:           "deleting status passes through so the waiter keeps polling",
			object:         map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusDeleting},
			expectedObject: true,
			expectedStatus: diskPoolStatusDeleting,
		},
		{
			name:           "running status passes through",
			object:         map[string]interface{}{"DiskPoolId": "dp-unit-test", "Status": diskPoolStatusRunning},
			expectedObject: true,
			expectedStatus: diskPoolStatusRunning,
		},
		{
			name:           "not found reports the deleted waiter sentinel on a non-nil object",
			describeError:  errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil),
			expectedObject: true,
			expectedStatus: diskPoolDeletedWaiterStatus,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
				func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
					if c.describeError != nil {
						return nil, c.describeError
					}
					return c.object, nil
				})
			defer patches.Reset()

			service := &EbsService{}
			refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
			object, status, err := refresh()
			assert.NoError(t, err)
			assert.Equal(t, c.expectedStatus, status)
			if c.expectedObject {
				assert.NotNil(t, object)
			} else {
				assert.Nil(t, object)
			}
		})
	}
}

func TestUnitDiskPoolDeleteWaiterCompletesOnNotFound(t *testing.T) {
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			calls++
			return nil, errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil)
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolDeletedWaiterStatus},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
}

func TestUnitDiskPoolDeleteWaiterPollsThroughDeletingStatus(t *testing.T) {
	responses := []map[string]interface{}{
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusDeleting,
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusDeleting,
		},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			if calls < len(responses) {
				object := responses[calls]
				calls++
				return object, nil
			}
			calls++
			return nil, errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil)
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolDeletedWaiterStatus},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

func TestUnitDiskPoolDeleteRetriesTransientStatusDenial(t *testing.T) {
	var bodies []map[string]interface{}
	var actions []string
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			calls++
			actions = append(actions, apiName)
			bodies = append(bodies, body)
			if calls == 1 {
				return nil, &tea.SDKError{
					Code:       tea.String("OperationDenied.InvalidStatus"),
					Message:    tea.String("The DiskPool is in a status that does not allow the operation"),
					StatusCode: tea.Int(403),
				}
			}
			return map[string]interface{}{"DiskPoolId": body["DiskPoolId"]}, nil
		})
	defer patches.Reset()

	service := NewEbsService(&tfclient.AliyunClient{})
	err := service.DeleteDiskPool(context.Background(), "dp-unit-test", "cn-hangzhou", 30*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, 2, calls)
	assert.Equal(t, []string{"DeleteDiskPool", "DeleteDiskPool"}, actions)

	assert.Equal(t, "dp-unit-test", bodies[0]["DiskPoolId"])
	assert.Equal(t, "cn-hangzhou", bodies[0]["RegionId"])
	token, ok := bodies[0]["ClientToken"].(string)
	assert.True(t, ok)
	assert.NotEmpty(t, token)
	assert.Equal(t, token, bodies[1]["ClientToken"])
}

func TestUnitDiskPoolDeleteFailsNonTransientDenial(t *testing.T) {
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{
				Code:       tea.String("OperationDenied.NotYourResource"),
				Message:    tea.String("The DiskPool belongs to another account"),
				StatusCode: tea.Int(403),
			}
		})
	defer patches.Reset()

	service := NewEbsService(&tfclient.AliyunClient{})
	err := service.DeleteDiskPool(context.Background(), "dp-unit-test", "cn-hangzhou", 30*time.Second)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "OperationDenied.NotYourResource")
	assert.Equal(t, 1, calls)
}

func TestUnitDiskPoolCreateRetriesTransientStatusDenial(t *testing.T) {
	var bodies []map[string]interface{}
	var actions []string
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			calls++
			actions = append(actions, apiName)
			bodies = append(bodies, body)
			if calls == 1 {
				return nil, &tea.SDKError{
					Code:       tea.String("OperationDenied.InvalidStatus"),
					Message:    tea.String("The DiskPool is in a status that does not allow the operation"),
					StatusCode: tea.Int(403),
				}
			}
			return map[string]interface{}{"DiskPoolId": "dp-unit-test"}, nil
		})
	defer patches.Reset()

	service := NewEbsService(&tfclient.AliyunClient{})
	request := map[string]interface{}{
		"RegionId":    "cn-hangzhou",
		"ClientToken": "create-diskpool-unit-test-token",
	}
	object, err := service.CreateDiskPool(context.Background(), request, 30*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, 2, calls)
	assert.Equal(t, []string{"CreateDiskPool", "CreateDiskPool"}, actions)
	assert.Equal(t, "dp-unit-test", object["DiskPoolId"])

	assert.Equal(t, "cn-hangzhou", bodies[0]["RegionId"])
	assert.Equal(t, "create-diskpool-unit-test-token", bodies[0]["ClientToken"])
	assert.Equal(t, bodies[0]["ClientToken"], bodies[1]["ClientToken"])
}

func TestUnitDiskPoolWriteRetriesLastTokenProcessing(t *testing.T) {
	cases := []struct {
		name string
		call func(service *EbsService) error
	}{
		{
			name: "CreateDiskPool",
			call: func(service *EbsService) error {
				_, err := service.CreateDiskPool(context.Background(), map[string]interface{}{
					"RegionId":    "cn-hangzhou",
					"ClientToken": "create-token",
				}, 30*time.Second)
				return err
			},
		},
		{
			name: "UpdateDiskPool",
			call: func(service *EbsService) error {
				_, err := service.UpdateDiskPool(context.Background(), map[string]interface{}{
					"DiskPoolId":  "dp-unit-test",
					"RegionId":    "cn-hangzhou",
					"ClientToken": "update-token",
				}, 30*time.Second)
				return err
			},
		},
		{
			name: "ModifyDiskPoolAttribute",
			call: func(service *EbsService) error {
				_, err := service.ModifyDiskPoolAttribute(context.Background(), map[string]interface{}{
					"DiskPoolId":       "dp-unit-test",
					"RegionId":         "cn-hangzhou",
					"ClientToken":      "modify-attribute-token",
					"EnableAutoExpand": false,
				}, 30*time.Second)
				return err
			},
		},
		{
			name: "DeleteDiskPool",
			call: func(service *EbsService) error {
				return service.DeleteDiskPool(context.Background(), "dp-unit-test", "cn-hangzhou", 30*time.Second)
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			var tokens []interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
				func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
					calls++
					tokens = append(tokens, body["ClientToken"])
					if calls == 1 {
						return nil, &tea.SDKError{
							Code:       tea.String("LastTokenProcessing"),
							Message:    tea.String("The last token request is processing"),
							StatusCode: tea.Int(403),
						}
					}
					return map[string]interface{}{"DiskPoolId": "dp-unit-test"}, nil
				})
			defer patches.Reset()

			service := NewEbsService(&tfclient.AliyunClient{})
			err := c.call(service)
			assert.NoError(t, err)
			assert.Equal(t, 2, calls)
			if assert.Len(t, tokens, 2) {
				assert.Equal(t, tokens[0], tokens[1])
				token, ok := tokens[0].(string)
				assert.True(t, ok)
				assert.NotEmpty(t, token)
			}
		})
	}
}

func TestUnitDiskPoolCreateAndUpdateFailOnUnrelatedForbidden(t *testing.T) {
	cases := []struct {
		name string
		call func(service *EbsService) error
	}{
		{
			name: "CreateDiskPool",
			call: func(service *EbsService) error {
				_, err := service.CreateDiskPool(context.Background(), map[string]interface{}{
					"RegionId":    "cn-hangzhou",
					"ClientToken": "create-token",
				}, 30*time.Second)
				return err
			},
		},
		{
			name: "UpdateDiskPool",
			call: func(service *EbsService) error {
				_, err := service.UpdateDiskPool(context.Background(), map[string]interface{}{
					"DiskPoolId":  "dp-unit-test",
					"RegionId":    "cn-hangzhou",
					"ClientToken": "update-token",
				}, 30*time.Second)
				return err
			},
		},
		{
			name: "ModifyDiskPoolAttribute",
			call: func(service *EbsService) error {
				_, err := service.ModifyDiskPoolAttribute(context.Background(), map[string]interface{}{
					"DiskPoolId":       "dp-unit-test",
					"RegionId":         "cn-hangzhou",
					"ClientToken":      "modify-attribute-token",
					"EnableAutoExpand": false,
				}, 30*time.Second)
				return err
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
				func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
					calls++
					return nil, &tea.SDKError{
						Code:       tea.String("Forbidden"),
						Message:    tea.String("The user has no permission"),
						StatusCode: tea.Int(403),
					}
				})
			defer patches.Reset()

			service := NewEbsService(&tfclient.AliyunClient{})
			err := c.call(service)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "Forbidden")
			assert.Equal(t, 1, calls)
		})
	}
}

func TestUnitDiskPoolCreateDoesNotRetryServer5xx(t *testing.T) {
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return nil, &tea.SDKError{
				Code:       tea.String("InternalError"),
				Message:    tea.String("Internal error"),
				StatusCode: tea.Int(500),
			}
		})
	defer patches.Reset()

	service := NewEbsService(&tfclient.AliyunClient{})
	_, err := service.CreateDiskPool(context.Background(), map[string]interface{}{
		"RegionId":    "cn-hangzhou",
		"ClientToken": "create-5xx-token",
	}, 30*time.Second)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "InternalError")
	assert.Equal(t, 1, calls)
}

func TestUnitDiskPoolCreateWaiterPollsThroughUnmodeledStatus(t *testing.T) {
	responses := []map[string]interface{}{
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     "Provisioning",
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusCreating,
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusRunning,
		},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			object := responses[calls]
			calls++
			return object, nil
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou", diskPoolWaiterFailStatuses())
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolStatusRunning},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

func TestUnitDiskPoolCreateWaiterFailsFastOnSoftDeletedStatus(t *testing.T) {
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return map[string]interface{}{
				"DiskPoolId": "dp-unit-test",
				"Status":     diskPoolDeletedWaiterStatus,
			}, nil
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou", diskPoolWaiterFailStatuses())
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolStatusRunning},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), diskPoolDeletedWaiterStatus)
}

func TestUnitDiskPoolDeleteWaiterPollsThroughUnmodeledStatus(t *testing.T) {
	responses := []map[string]interface{}{
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     "Provisioning",
		},
		{
			"DiskPoolId": "dp-unit-test",
			"Status":     diskPoolStatusDeleting,
		},
	}
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			if calls < len(responses) {
				object := responses[calls]
				calls++
				return object, nil
			}
			calls++
			return nil, errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil)
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolDeletedWaiterStatus},
		Refresh:    refresh,
		Timeout:    5 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
}

func TestUnitDiskPoolDescribeSkipsRPCWhenContextDone(t *testing.T) {
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
		func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{}, nil
		})
	defer patches.Reset()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	service := NewEbsService(&tfclient.AliyunClient{})
	_, err := service.DescribeDiskPool(ctx, "dp-unit-test", "cn-hangzhou")
	assert.Error(t, err)
	assert.Equal(t, 0, calls)
}

func TestUnitDiskPoolWritesDoNotRetryGenericOperationDenied(t *testing.T) {
	cases := []struct {
		name string
		call func(service *EbsService) error
	}{
		{
			name: "CreateDiskPool",
			call: func(service *EbsService) error {
				_, err := service.CreateDiskPool(context.Background(), map[string]interface{}{
					"RegionId":    "cn-hangzhou",
					"ClientToken": "create-token",
				}, 30*time.Second)
				return err
			},
		},
		{
			name: "UpdateDiskPool",
			call: func(service *EbsService) error {
				_, err := service.UpdateDiskPool(context.Background(), map[string]interface{}{
					"DiskPoolId":  "dp-unit-test",
					"RegionId":    "cn-hangzhou",
					"ClientToken": "update-token",
				}, 30*time.Second)
				return err
			},
		},
		{
			name: "ModifyDiskPoolAttribute",
			call: func(service *EbsService) error {
				_, err := service.ModifyDiskPoolAttribute(context.Background(), map[string]interface{}{
					"DiskPoolId":       "dp-unit-test",
					"RegionId":         "cn-hangzhou",
					"ClientToken":      "modify-attribute-token",
					"EnableAutoExpand": false,
				}, 30*time.Second)
				return err
			},
		},
		{
			name: "DeleteDiskPool",
			call: func(service *EbsService) error {
				return service.DeleteDiskPool(context.Background(), "dp-unit-test", "cn-hangzhou", 30*time.Second)
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
				func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
					calls++
					return nil, &tea.SDKError{
						Code:       tea.String("OperationDenied"),
						Message:    tea.String("The operation is not allowed"),
						StatusCode: tea.Int(403),
					}
				})
			defer patches.Reset()

			service := NewEbsService(&tfclient.AliyunClient{})
			err := c.call(service)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "OperationDenied")
			assert.Equal(t, 1, calls)
		})
	}
}

func TestUnitDiskPoolRetryableErrorMatchesExactCodesOnly(t *testing.T) {
	assert.True(t, diskPoolRetryableError(&tea.SDKError{Code: tea.String("LastTokenProcessing")}))
	assert.True(t, diskPoolRetryableError(&tea.SDKError{Code: tea.String("OperationDenied.InvalidStatus")}))
	assert.False(t, diskPoolRetryableError(&tea.SDKError{Code: tea.String("OperationDenied")}))
	assert.False(t, diskPoolRetryableError(&tea.SDKError{Code: tea.String("OperationDenied.InvalidStatus.Extra")}))
	assert.False(t, diskPoolRetryableError(&tea.SDKError{Code: tea.String("Forbidden")}))
	assert.False(t, diskPoolRetryableError(nil))
}
