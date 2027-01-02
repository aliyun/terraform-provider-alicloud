package rds

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type RdsServiceV2 struct {
	client *client.AliyunClient
}

var customDeploymentSetRetryWithPolicy = helper.RetryWithPolicy[map[string]interface{}]
var customDeploymentSetWaitForStateContext = (*retry.StateChangeConf).WaitForStateContext
var customDeploymentSetRPCGetWithContext = func(ctx context.Context, client *client.AliyunClient, action string, query map[string]interface{}) (map[string]interface{}, error) {
	return client.RpcGetWithContext(ctx, "Rds", "2014-08-15", action, query, nil)
}

// DescribeRdsCustom <<< Encapsulated get interface for Rds Custom.

func (s *RdsServiceV2) DescribeRdsCustom(id string) (object map[string]interface{}, err error) {
	return s.DescribeRdsCustomContext(context.Background(), time.Minute, id)
}

func isRdsCustomNotFoundError(err error) bool {
	return errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{
		"InvalidDBInstanceName.NotFound",
		"InvalidDBInstanceId.NotFound",
		"InvalidDBInstance.NotFound",
		"InvalidInstanceId.NotFound",
	})
}

func (s *RdsServiceV2) DescribeRdsCustomContext(ctx context.Context, timeout time.Duration, id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId
	action := "DescribeRCInstanceAttribute"

	response, err = helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy().WithExtraCodes("OperationDenied.ClusterNotSupport"), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPost("Rds", "2014-08-15", action, query, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if isRdsCustomNotFoundError(err) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Custom", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}
func (s *RdsServiceV2) DescribeCustomListTagResources(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId.1"] = id
	request["RegionId"] = client.RegionId
	request["ResourceType"] = "Custom"
	action := "ListTagResources"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}
func (s *RdsServiceV2) DescribeCustomDescribeRCDisks(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["InstanceId"] = id
	query["RegionId"] = client.RegionId
	query["DiskType"] = "system"
	action := "DescribeRCDisks"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcGet("Rds", "2014-08-15", action, query, request)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidParameter.InstanceId"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Custom", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Disks[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Disks[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Custom", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *RdsServiceV2) RdsCustomStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.RdsCustomStateRefreshFuncWithApi(id, field, failStates, s.DescribeRdsCustom)
}

func (s *RdsServiceV2) RdsCustomStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

const rdsCustomDeleteNotFoundMarker = "__terraform_deleted"

func (s *RdsServiceV2) RdsCustomDeleteStateRefreshFunc(id string, field string, deletedState string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeRdsCustom(id)
		if err != nil {
			if isRdsCustomNotFoundError(err) {
				return map[string]interface{}{rdsCustomDeleteNotFoundMarker: true}, deletedState, nil
			}
			return nil, "", errs.WrapError(err)
		}
		value, err := jsonpath.Get(field, object)
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		return object, fmt.Sprint(value), nil
	}
}

// DescribeRdsCustom >>> Encapsulated.

// SetResourceTags <<< Encapsulated tag function for Rds.
func (s *RdsServiceV2) SetResourceTags(d *schema.ResourceData, resourceType string) error {
	if d.HasChange("tags") {
		var action string
		var err error
		client := s.client
		var request map[string]interface{}
		var response map[string]interface{}
		query := make(map[string]interface{})

		added, removed := tags.ParsingTags(d)
		removedTagKeys := make([]string, 0)
		for _, v := range removed {
			if !tags.IgnoredTags(v, "") {
				removedTagKeys = append(removedTagKeys, v)
			}
		}
		if len(removedTagKeys) > 0 {
			action = "UntagResources"
			request = make(map[string]interface{})
			query = make(map[string]interface{})
			request["ResourceId.1"] = d.Id()
			request["RegionId"] = client.RegionId
			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}

			request["ResourceType"] = resourceType
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, request)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

		}

		if len(added) > 0 {
			action = "TagResources"
			request = make(map[string]interface{})
			query = make(map[string]interface{})
			request["ResourceId.1"] = d.Id()
			request["RegionId"] = client.RegionId
			count := 1
			for key, value := range added {
				request[fmt.Sprintf("Tag.%d.Key", count)] = key
				request[fmt.Sprintf("Tag.%d.Value", count)] = value
				count++
			}

			request["ResourceType"] = resourceType
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, request)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

		}
	}

	return nil
}

// SetResourceTags >>> tag function encapsulated.

// DescribeRdsCustomDeploymentSet <<< Encapsulated get interface for Rds CustomDeploymentSet.

func (s *RdsServiceV2) DescribeRdsCustomDeploymentSet(id string) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return s.DescribeRdsCustomDeploymentSetWithContext(ctx, id, time.Minute)
}

func (s *RdsServiceV2) DescribeRdsCustomDeploymentSetWithContext(ctx context.Context, id string, timeout time.Duration) (object map[string]interface{}, err error) {
	client := s.client
	action := "DescribeRCDeploymentSets"
	query := map[string]interface{}{
		"DeploymentSetIds": convert.ConvertListToJsonString(convert.ExpandSingletonToList(id)),
		"RegionId":         client.RegionId,
	}
	var lastErr deploymentSetLastError
	var attemptMu sync.Mutex
	response, err := customDeploymentSetRetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		attemptMu.Lock()
		defer attemptMu.Unlock()
		resp, callErr := customDeploymentSetRPCGetWithContext(ctx, client, action, query)
		lastErr.record(callErr)
		return resp, callErr
	})
	if err != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
		recorded := loadDeploymentSetErrorAfterCompletion(&attemptMu, &lastErr)
		if recorded != nil && !errors.Is(recorded, context.Canceled) && !errors.Is(recorded, context.DeadlineExceeded) {
			err = recorded
		}
	}
	logs.AddDebug(action, response, query)
	if err != nil {
		if hasDeploymentSetErrorCode(err, "DeploymentSet.NotFound") {
			return object, newDeploymentSetNotFoundError(id)
		}
		return object, fmt.Errorf("DescribeRCDeploymentSets for %s failed: %v", id, err)
	}
	if err := validateDeploymentSetBusinessEnvelope(response, action); err != nil {
		return object, err
	}

	container, ok := response["DeploymentSets"].(map[string]interface{})
	if !ok {
		return object, fmt.Errorf("DescribeRCDeploymentSets for %s returned an invalid DeploymentSets container", id)
	}
	rawDeploymentSets, exists := container["DeploymentSet"]
	if !exists {
		return object, fmt.Errorf("DescribeRCDeploymentSets for %s omitted DeploymentSet", id)
	}
	deploymentSets, ok := rawDeploymentSets.([]interface{})
	if !ok {
		return object, fmt.Errorf("DescribeRCDeploymentSets for %s returned an invalid DeploymentSet list", id)
	}
	for i, entry := range deploymentSets {
		deploymentSet, ok := entry.(map[string]interface{})
		if !ok {
			return object, errs.WrapErrorf(fmt.Errorf("invalid deployment set entry at index %d", i), errs.FailedGetAttributeMsg, id, "$.DeploymentSets.DeploymentSet[*]", response)
		}
		deploymentSetId, ok := deploymentSet["DeploymentSetId"].(string)
		if !ok || deploymentSetId == "" {
			return object, errs.WrapErrorf(fmt.Errorf("deployment set entry at index %d has no valid DeploymentSetId", i), errs.FailedGetAttributeMsg, id, "$.DeploymentSets.DeploymentSet[*]", response)
		}
		if deploymentSetId == id {
			return deploymentSet, nil
		}
	}
	return object, newDeploymentSetNotFoundError(id)
}

func (s *RdsServiceV2) RdsCustomDeploymentSetStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeRdsCustomDeploymentSet(id)
		if err != nil {
			if isDeploymentSetDescribeNotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeRdsCustomDeploymentSet >>> Encapsulated.

// DescribeRdsCustomDisk <<< Encapsulated get interface for Rds CustomDisk.

func (s *RdsServiceV2) DescribeRdsCustomDisk(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["DiskIds"] = convert.ConvertListToJsonString(convert.ExpandSingletonToList(id))
	query["RegionId"] = client.RegionId
	action := "DescribeRCDisks"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcGet("Rds", "2014-08-15", action, query, request)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Disks[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Disks[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("CustomDisk", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *RdsServiceV2) RdsCustomDiskStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.RdsCustomDiskStateRefreshFuncWithApi(id, field, failStates, s.DescribeRdsCustomDisk)
}

func (s *RdsServiceV2) RdsCustomDiskStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeRdsCustomDisk >>> Encapsulated.

// DescribeRdsDatabase <<< Encapsulated get interface for Rds Database.

func (s *RdsServiceV2) DescribeRdsDatabase(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
		return nil, err
	}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DBName"] = parts[1]
	request["DBInstanceId"] = parts[0]
	request["RegionId"] = client.RegionId
	action := "DescribeDatabases"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if rdsErrorHasCode(err, "InvalidDBInstanceId.NotFound", "InvalidDBName.NotFound") {
				return retry.NonRetryableError(errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR))
			}
			if rdsErrorHasCode(err, dbInstanceStatusErrorCodes...) {
				rdsService := RdsService{s.client}
				return retry.NonRetryableError(rdsService.confirmRdsChildError(parts[0], err))
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Databases.Database[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Databases.Database[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Database", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *RdsServiceV2) RdsDatabaseStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.RdsDatabaseStateRefreshFuncWithApi(id, field, failStates, s.DescribeRdsDatabase)
}

func (s *RdsServiceV2) RdsDatabaseStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeRdsDatabase >>> Encapsulated.
// DescribeRdsAccount <<< Encapsulated get interface for Rds Account.

func (s *RdsServiceV2) DescribeRdsAccount(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
		return nil, err
	}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["AccountName"] = parts[1]
	request["DBInstanceId"] = parts[0]
	request["RegionId"] = client.RegionId
	action := "DescribeAccounts"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound", "InvalidResource.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Account", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Accounts.DBInstanceAccount[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Accounts.DBInstanceAccount[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Account", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *RdsServiceV2) RdsAccountStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.RdsAccountStateRefreshFuncWithApi(id, field, failStates, s.DescribeRdsAccount)
}

func (s *RdsServiceV2) RdsAccountStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeRdsAccount >>> Encapsulated.
// DescribeRdsBackup <<< Encapsulated get interface for Rds Backup.

func (s *RdsServiceV2) DescribeRdsBackup(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request["DBInstanceId"] = parts[0]
	request["BackupId"] = parts[1]
	request["RegionId"] = client.RegionId
	action := "DescribeBackups"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Items.Backup[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Items.Backup[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Backup", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *RdsServiceV2) RdsBackupStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.RdsBackupStateRefreshFuncWithApi(id, field, failStates, s.DescribeRdsBackup)
}

func (s *RdsServiceV2) RdsBackupStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeRdsBackup >>> Encapsulated.

// DescribeRdsCustomDiskAttachment <<< Encapsulated get interface for Rds CustomDiskAttachment.

func (s *RdsServiceV2) DescribeRdsCustomDiskAttachment(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
		return nil, err
	}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["DiskIds"] = convert.ConvertListToJsonString(convert.ExpandSingletonToList(parts[0]))
	query["InstanceId"] = parts[1]
	query["RegionId"] = client.RegionId
	action := "DescribeRCDisks"

	wait := helper.IncrementalWait(5*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcGet("Rds", "2014-08-15", action, query, request)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidUserAccount.NotSupported"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CustomDiskAttachment", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Disks[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Disks[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("CustomDiskAttachment", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *RdsServiceV2) RdsCustomDiskAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.RdsCustomDiskAttachmentStateRefreshFuncWithApi(id, field, failStates, s.DescribeRdsCustomDiskAttachment)
}

func (s *RdsServiceV2) RdsCustomDiskAttachmentStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		if strings.HasPrefix(field, "#") {
			v, _ := jsonpath.Get(strings.TrimPrefix(field, "#"), object)
			if v != nil {
				currentStatus = "#CHECKSET"
			}
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeRdsCustomDiskAttachment >>> Encapsulated.
