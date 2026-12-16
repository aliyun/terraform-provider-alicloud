package rkvstore

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type RedisServiceV2 struct {
	client *connectivity.AliyunClient
}

func NewRedisServiceV2(client *connectivity.AliyunClient) *RedisServiceV2 {
	return &RedisServiceV2{client: client}
}

// DescribeRedisTairInstance <<< Encapsulated get interface for Redis TairInstance.

func (s *RedisServiceV2) DescribeRedisTairInstance(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeInstanceAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Instances.DBInstanceAttribute[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Instances.DBInstanceAttribute[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}
func (s *RedisServiceV2) DescribeTairInstanceDescribeInstanceConfig(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeInstanceConfig"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}
func (s *RedisServiceV2) DescribeDescribeSecurityIps(id, securityIpGroupName string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeSecurityIps"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.SecurityIpGroups.SecurityIpGroup[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.SecurityIpGroups.SecurityIpGroup[*]", response)
	}

	if securityIpGroupName == "" {
		securityIpGroupName = "default"
	}

	for _, item := range v.([]interface{}) {
		securityIpGroup := item.(map[string]interface{})
		if securityIpGroup["SecurityIpGroupName"] == securityIpGroupName {
			return securityIpGroup, nil
		}
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}
func (s *RedisServiceV2) DescribeTairInstanceDescribeSecurityGroupConfiguration(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeSecurityGroupConfiguration"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"IncorrectDBInstanceState", "InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Items.EcsSecurityGroupRelation[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Items.EcsSecurityGroupRelation[*]", response)
	}

	relations, ok := v.([]interface{})
	if !ok || len(relations) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
	}

	// Join every EcsSecurityGroupRelation[*].SecurityGroupId in sorted order so state is
	// stable across API return-order fluctuations. Build a fresh map (never alias into
	// relations[0]) so we do not mutate the RPC response; the caller only reads RegionId
	// and SecurityGroupId, so those are the only fields we carry over.
	securityGroupIds := make([]string, 0, len(relations))
	for _, relation := range relations {
		rel, ok := relation.(map[string]interface{})
		if !ok {
			continue
		}
		securityGroupIds = append(securityGroupIds, fmt.Sprint(rel["SecurityGroupId"]))
	}
	sort.Strings(securityGroupIds)

	object = map[string]interface{}{
		"SecurityGroupId": strings.Join(securityGroupIds, ","),
	}
	if first, ok := relations[0].(map[string]interface{}); ok {
		if regionId, ok := first["RegionId"]; ok {
			object["RegionId"] = regionId
		}
	}

	return object, nil
}
func (s *RedisServiceV2) DescribeTairInstanceDescribeInstanceTDEStatus(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId
	action := "DescribeInstanceTDEStatus"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
		}
		// Defense in depth: instances that do not support TDE reject DescribeInstanceTDEStatus
		// with a 400 InstanceType.NotSupport. Treat it as "TDE not supported" by returning an
		// empty object without error, so the read is not aborted.
		if errs.IsExpectedErrors(err, []string{"InstanceType.NotSupport"}) {
			return object, nil
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}
func (s *RedisServiceV2) DescribeTairInstanceDescribeInstanceSSL(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeInstanceSSL"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}
func (s *RedisServiceV2) DescribeTairInstanceDescribeIntranetAttribute(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeIntranetAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

func (s *RedisServiceV2) RedisTairInstanceStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeRedisTairInstance(id)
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

// DescribeRedisTairInstance >>> Encapsulated.

// SetResourceTags <<< Encapsulated tag function for Redis.
func (s *RedisServiceV2) SetResourceTags(d *schema.ResourceData, resourceType string) error {
	if d.HasChange("tags") {
		var err error
		var action string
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
			request["ResourceType"] = resourceType
			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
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
				response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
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

// DescribeRedisAccount <<< Encapsulated get interface for Redis Account.

func (s *RedisServiceV2) DescribeRedisAccount(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["AccountName"] = parts[1]
	request["InstanceId"] = parts[0]
	request["RegionId"] = client.RegionId
	action := "DescribeAccounts"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Account", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Accounts.Account[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Accounts.Account[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Account", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *RedisServiceV2) RedisAccountStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeRedisAccount(id)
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

// DescribeRedisAccount >>> Encapsulated.
// DescribeRedisBackup <<< Encapsulated get interface for Redis Backup.

func (s *RedisServiceV2) DescribeRedisBackup(id string) (object map[string]interface{}, err error) {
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
	request["BackupId"] = parts[1]
	request["InstanceId"] = parts[0]
	request["RegionId"] = client.RegionId
	request["EndTime"] = "2050-01-01T10:00Z"
	request["StartTime"] = "2010-01-01T10:00Z"
	action := "DescribeBackups"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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

	v, err := jsonpath.Get("$.Backups.Backup[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Backup", id), errs.NotFoundMsg, response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Backup", id), errs.NotFoundMsg, response)
	}

	backup := v.([]interface{})[0].(map[string]interface{})

	// Check if BackupId exists (it's the actual backup identifier)
	if backupID, ok := backup["BackupId"]; !ok || backupID == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Backup", id), errs.NotFoundMsg, response)
	}

	return backup, nil
}

func (s *RedisServiceV2) RedisBackupStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.RedisBackupStateRefreshFuncWithApi(id, field, failStates, s.DescribeRedisBackup)
}

func (s *RedisServiceV2) RedisBackupStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

func (s *RedisServiceV2) DescribeAsyncRedisBackupStateRefreshFunc(d *schema.ResourceData, res map[string]interface{}, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAsyncDescribeBackups(d, res)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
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
				if _err, ok := object["error"]; ok {
					return _err, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
				}
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeRedisBackup >>> Encapsulated.
// DescribeAsyncDescribeBackups <<< Encapsulated for Redis.
func (s *RedisServiceV2) DescribeAsyncDescribeBackups(d *schema.ResourceData, res map[string]interface{}) (object map[string]interface{}, err error) {
	client := s.client
	id := d.Id()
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
	request["InstanceId"] = parts[0]
	request["RegionId"] = client.RegionId
	request["StartTime"] = "2010-01-01T10:00Z"
	request["EndTime"] = "2050-01-01T10:00Z"
	request["PageSize"] = helper.PageSizeLarge
	action := "DescribeBackups"

	// Get BackupJobID from create response
	backupJobID := ""
	if res != nil {
		if jobID, ok := res["BackupJobID"]; ok {
			backupJobID = fmt.Sprint(jobID)
		}
	}

	// If we don't have JobID from response, it might be in the ID (during waiting period)
	if backupJobID == "" {
		backupJobID = parts[1]
	}

	// Iterate through all pages to find the backup with matching JobID
	pageNumber := 1
	for {
		request["PageNumber"] = pageNumber

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
			return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}

		// Filter backups by BackupJobID to find the one created by this job
		if backupJobID != "" {
			v, err := jsonpath.Get("$.Backups.Backup[*]", response)
			if err == nil && v != nil {
				if backups, ok := v.([]interface{}); ok {
					for _, item := range backups {
						if backup, ok := item.(map[string]interface{}); ok {
							if jobID, ok := backup["BackupJobID"]; ok {
								if fmt.Sprint(jobID) == backupJobID {
									// Found the backup with matching JobID
									// Check if BackupId is available (backup completed)
									if backupID, ok := backup["BackupId"]; ok && backupID != nil && fmt.Sprint(backupID) != "" {
										// Return a response structure that contains this backup
										filteredResponse := make(map[string]interface{})
										filteredResponse["Backups"] = map[string]interface{}{
											"Backup": []interface{}{backup},
										}
										return filteredResponse, nil
									}
									// Found the job but BackupId not ready yet, return not found error to continue waiting
									return object, errs.WrapErrorf(errs.NotFoundErr("Backup", id), errs.NotFoundMsg, response)
								}
							}
						}
					}
				}
			}
		}

		// Check if there are more pages
		totalCount := 0
		if tc, ok := response["TotalCount"]; ok {
			if tcInt, ok := tc.(float64); ok {
				totalCount = int(tcInt)
			} else if tcInt, ok := tc.(int); ok {
				totalCount = tcInt
			}
		}

		// If we've checked all pages and haven't found it, break
		if pageNumber*30 >= totalCount {
			break
		}

		pageNumber++
	}

	// Backup job not found in any page, return not found error to continue waiting
	return object, errs.WrapErrorf(errs.NotFoundErr("Backup", id), errs.NotFoundMsg, response)
}

// DescribeAsyncDescribeBackups >>> Encapsulated.
// DescribeRedisGlobalSecurityIpGroup <<< Encapsulated get interface for Redis GlobalSecurityIpGroup.

func (s *RedisServiceV2) DescribeRedisGlobalSecurityIpGroup(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["GlobalSecurityGroupId"] = id
	request["RegionId"] = client.RegionId
	action := "DescribeGlobalSecurityIPGroup"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"RequiredParam.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("GlobalSecurityIpGroup", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.GlobalSecurityIPGroup[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.GlobalSecurityIPGroup[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("GlobalSecurityIpGroup", id), errs.NotFoundMsg, response)
	}

	// DescribeGlobalSecurityIPGroup is a list query that returns all global
	// security IP groups under the account, so the matching item must be
	// located by GlobalSecurityGroupId. Blindly taking the first element causes
	// a persistent diff when multiple groups exist (e.g. count > 1).
	result, _ := v.([]interface{})
	for _, item := range result {
		group := item.(map[string]interface{})
		if fmt.Sprint(group["GlobalSecurityGroupId"]) != id {
			continue
		}
		return group, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("GlobalSecurityIpGroup", id), errs.NotFoundMsg, response)
}

func (s *RedisServiceV2) RedisGlobalSecurityIpGroupStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.RedisGlobalSecurityIpGroupStateRefreshFuncWithApi(id, field, failStates, s.DescribeRedisGlobalSecurityIpGroup)
}

func (s *RedisServiceV2) RedisGlobalSecurityIpGroupStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeRedisGlobalSecurityIpGroup >>> Encapsulated.

// DescribeTairInstanceDataNodes lists every data node of a Tair instance with its default and
// current bandwidth, so the purchased additional bandwidth can be derived read-only.
func (s *RedisServiceV2) DescribeTairInstanceDataNodes(id string) (nodes []map[string]interface{}, err error) {
	action := "DescribeRoleZoneInfo"
	return collectAdditionalBandwidthNodes(func(pageNumber, pageSize int) ([]map[string]interface{}, int, error) {
		request := map[string]interface{}{
			"InstanceId": id,
			"QueryType":  1,
			"PageNumber": pageNumber,
			"PageSize":   pageSize,
		}

		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = s.client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, true)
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
			return nil, 0, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}

		pageNodeList, _ := jsonpath.Get("$.Node.NodeInfo", response)
		pageNodes, _ := pageNodeList.([]interface{})
		nodes := make([]map[string]interface{}, 0, len(pageNodes))
		for _, v := range pageNodes {
			if node, ok := v.(map[string]interface{}); ok {
				nodes = append(nodes, node)
			}
		}

		totalCount := 0
		if v, ok := response["TotalCount"]; ok {
			totalCount, _ = strconv.Atoi(fmt.Sprint(v))
		}
		return nodes, totalCount, nil
	})
}

// DescribeBackupPolicy queries the backup policy of a Tair instance.
func (s *RedisServiceV2) DescribeBackupPolicy(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeBackupPolicy"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId

	policy := helper.DefaultReadPolicy()
	response, err = helper.RetryWithPolicy(context.Background(), 1*time.Minute, policy, func() (map[string]interface{}, error) {
		return client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound", "InvalidDBInstance.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("TairInstance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

// redisTairInstanceBackupPolicyResetObservationTimeout bounds how long the
// wait keeps distrusting an already-populated backup policy after a spec
// change. A spec change re-initializes the policy in three phases: the old
// policy stays readable for a few seconds after the change order completes,
// then the policy momentarily disappears (InvalidInstanceId.NotFound or an
// HTTP success whose body carries no PreferredBackupPeriod yet, observed to
// last 7-11s in ACC 46211), and finally the re-initialized policy appears. A
// populated probe is therefore only trusted once this observation window
// elapses without a disappearance, or once a disappearance has been observed
// and the policy has come back; otherwise the wait would converge on the old
// policy and let the trailing Read land inside the disappearance gap.
// ACC 46283 pushed the slowest observed disappearance onset to 12-19s after
// the order completed, so the window must cover that onset too, with margin:
// the readiness budget (redisTairInstanceBackupPolicyReadyTimeout, 2m) keeps
// at least an equal span for the re-initialized policy to come back.
const redisTairInstanceBackupPolicyResetObservationTimeout = 60 * time.Second

// redisTairInstanceBackupPolicyProbeRetryTimeout bounds how long a single
// readiness probe may keep retrying transient DescribeBackupPolicy errors
// (throttling, 5xx blips, transient transport faults) before the wait
// surfaces the error. The probe runs after the spec change has already been
// submitted, so failing the whole update on a probe blip would leave the
// instance modified with an unreferenced state; the plain read path already
// tolerates the same blips, and this budget (one minute) and policy
// (DefaultReadPolicy) mirror it exactly. NotFound is not transient:
// ClassifyRetryError returns it non-retryable, so the probe still sees the
// reset-gap signal after the first attempt and its semantics are unchanged.
const redisTairInstanceBackupPolicyProbeRetryTimeout = 1 * time.Minute

// WaitForBackupPolicyReady converges the backup-policy readiness window that
// follows a spec change (e.g. STAND_ALONE -> MASTER_SLAVE). The wait runs in
// two phases. First it observes whether the change actually re-initializes
// the policy: while the old policy may still be readable, a populated
// response is only trusted after the observation window passes without a
// reset gap; a NotFound or an empty-body success is the gap itself and moves
// the wait straight to convergence. The second phase polls with the remaining
// budget until the re-initialized policy shows up. Transient probe errors
// (throttling, 5xx) are retried inside each probe with the read path's
// DefaultReadPolicy before propagating; NotFound is never retried and keeps
// its reset-gap meaning. A policy that never shows up within the
// budget returns a nil policy with no error: instance shapes without a backup
// policy legitimately stay empty forever, and the caller must keep the "no
// policy" state semantics instead of failing the mutation.
func (s *RedisServiceV2) WaitForBackupPolicyReady(id string, timeout time.Duration) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeBackupPolicy"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = id
	request["RegionId"] = client.RegionId

	probe := func() (map[string]interface{}, error, bool) {
		// A transient error must not fail the whole update: the spec change
		// has already been submitted, so the probe retries blips with the
		// read path's policy (F-03). NotFound stays single-shot — it is the
		// reset-gap signal, not a transient error.
		response, err = helper.RetryWithPolicy(context.Background(), redisTairInstanceBackupPolicyProbeRetryTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("R-kvstore", "2015-01-01", action, query, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound", "InvalidDBInstance.NotFound"}) {
				return response, nil, false
			}
			return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR), false
		}
		// Readiness requires the policy to actually be present in the body: an
		// HTTP success whose PreferredBackupPeriod is missing or empty is the
		// same transient state as NotFound, not a converged policy.
		if v, ok := response["PreferredBackupPeriod"]; ok && fmt.Sprint(v) != "" {
			return response, nil, true
		}
		return response, nil, false
	}

	// Phase 1: observe whether the spec change re-initializes the policy. The
	// old policy stays readable for a few seconds after the change, so a
	// populated probe alone cannot be trusted yet.
	observation := redisTairInstanceBackupPolicyResetObservationTimeout
	if timeout < observation {
		observation = timeout
	}
	observed := time.Now().Add(observation)
	deadline := time.Now().Add(timeout)
	wait := helper.IncrementalWait(2*time.Second, 5*time.Second)
	for {
		response, probeErr, populated := probe()
		if probeErr != nil {
			return object, probeErr
		}
		if !populated {
			// The policy is momentarily absent: the reset gap the observation
			// window is waiting for. Convergence below re-waits for the
			// re-initialized policy.
			log.Printf("[INFO] The backup policy of Tair instance %s is being re-initialized; waiting for it to come back", id)
			break
		}
		if time.Now().After(observed) {
			// The policy stayed populated through the whole observation window
			// without a reset gap, so this is the converged policy. Log it: this
			// is the only Phase 1 exit besides the reset signal, and the 46283
			// post-mortem depended on distinguishing it from a silently-truncated
			// window.
			log.Printf("[INFO] The backup policy of Tair instance %s stayed populated through the %s observation window; treating it as converged", id, observation)
			return response, nil
		}
		wait()
	}

	// Phase 2: converge on the re-initialized policy with the remaining budget.
	wait = helper.IncrementalWait(2*time.Second, 5*time.Second)
	for {
		response, probeErr, populated := probe()
		if probeErr != nil {
			return object, probeErr
		}
		if populated {
			return response, nil
		}
		if time.Now().After(deadline) {
			log.Printf("[WARN] The backup policy of Tair instance %s is still not present after %s; treating the instance as having no policy", id, timeout)
			return nil, nil
		}
		wait()
	}
}
