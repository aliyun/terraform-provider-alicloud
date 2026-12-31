package ecs

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/blues/jsonata-go"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type ServiceV2 struct {
	client *tfclient.AliyunClient
}

func NewServiceV2(client *tfclient.AliyunClient) *ServiceV2 {
	return &ServiceV2{client: client}
}

// DescribeEcsImageComponent <<< Encapsulated get interface for Ecs ImageComponent.

func (s *ServiceV2) DescribeEcsImageComponent(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeImageComponents"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ImageComponentId.1"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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

	v, err := jsonpath.Get("$.ImageComponent.ImageComponentSet[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.ImageComponent.ImageComponentSet[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ImageComponent", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *ServiceV2) EcsImageComponentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsImageComponent(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeEcsImageComponent >>> Encapsulated.

// SetResourceTags <<< Encapsulated tag function for Ecs.
func (s *ServiceV2) SetResourceTags(d *schema.ResourceData, resourceType string) error {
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
			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}

			request["ResourceType"] = resourceType
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, false)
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
				response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, false)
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

// DescribeEcsImage <<< Encapsulated get interface for Ecs Image.

func (s *ServiceV2) DescribeEcsImage(id string) (object map[string]interface{}, err error) {
	return s.describeEcsImage(id, "ALL")
}

func (s *ServiceV2) describeEcsImage(id, status string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeImages"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["ImageId"] = id
	query["RegionId"] = client.RegionId
	if status != "" {
		query["Status"] = status
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidImageId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Image", id), errs.NotFoundMsg, response)
		}
		logs.AddDebug(action, response, request)
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Images.Image[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Images.Image[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Image", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *ServiceV2) EcsImageStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsImage(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeEcsImage >>> Encapsulated.

// DescribeEcsAutoSnapshotPolicy <<< Encapsulated get interface for Ecs AutoSnapshotPolicy.

func (s *ServiceV2) DescribeEcsAutoSnapshotPolicy(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeAutoSnapshotPolicyEx"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["AutoSnapshotPolicyId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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

	v, err := jsonpath.Get("$.AutoSnapshotPolicies.AutoSnapshotPolicy[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("AutoSnapshotPolicy", id), errs.NotFoundMsg, response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("AutoSnapshotPolicy", id), errs.NotFoundMsg, response)
	}

	currentStatus := v.([]interface{})[0].(map[string]interface{})["Status"]
	if currentStatus == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("AutoSnapshotPolicy", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

// DescribeEcsAutoSnapshotPolicy >>> Encapsulated.

// DescribeEcsImagePipelineExecution <<< Encapsulated get interface for Ecs ImagePipelineExecution.

func (s *ServiceV2) DescribeEcsImagePipelineExecution(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeImagePipelineExecutions"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ExecutionId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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

	v, err := jsonpath.Get("$.ImagePipelineExecution.ImagePipelineExecutionSet[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.ImagePipelineExecution.ImagePipelineExecutionSet[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ImagePipelineExecution", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *ServiceV2) EcsImagePipelineExecutionStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsImagePipelineExecution(id)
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

// DescribeEcsImagePipelineExecution >>> Encapsulated.

// DescribeEcsKeyPair <<< Encapsulated get interface for Ecs KeyPair.

func (s *ServiceV2) DescribeEcsKeyPair(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeKeyPairs"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["KeyPairName"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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

	v, err := jsonpath.Get("$.KeyPairs.KeyPair[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.KeyPairs.KeyPair[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("KeyPair", id), errs.NotFoundMsg, response)
	}

	currentStatus := v.([]interface{})[0].(map[string]interface{})["KeyPairName"]
	if currentStatus == "" {
		return object, errs.WrapErrorf(errs.NotFoundErr("KeyPair", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

// DescribeEcsKeyPair >>> Encapsulated.

// DescribeEcsDisk <<< Encapsulated get interface for Ecs Disk.

func (s *ServiceV2) DescribeEcsDisk(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeDisks"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DiskIds"] = convert.ConvertListToJsonString([]interface{}{id})
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) || helper.NeedRetry(err) {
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

	v, err := jsonpath.Get("$.Disks.Disk[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Disk", id), errs.NotFoundMsg, response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Disk", id), errs.NotFoundMsg, response)
	}

	currentStatus := v.([]interface{})[0].(map[string]interface{})["Status"]
	if currentStatus == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Disk", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *ServiceV2) EcsDiskStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsDisk(id)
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

// DescribeEcsDisk >>> Encapsulated.

// DescribeEcsSecurityGroup <<< Encapsulated get interface for Ecs SecurityGroup.

func (s *ServiceV2) DescribeEcsSecurityGroup(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeSecurityGroups"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["SecurityGroupId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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

	v, err := jsonpath.Get("$.SecurityGroups.SecurityGroup[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("SecurityGroup", id), errs.NotFoundMsg, response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("SecurityGroup", id), errs.NotFoundMsg, response)
	}

	currentStatus := v.([]interface{})[0].(map[string]interface{})["SecurityGroupId"]
	if currentStatus == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("SecurityGroup", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *ServiceV2) DescribeSecurityGroupDescribeSecurityGroupAttribute(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeSecurityGroupAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["SecurityGroupId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidSecurityGroupId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("SecurityGroup", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

// DescribeEcsSecurityGroup >>> Encapsulated.

// DescribeEcsSnapshot <<< Encapsulated get interface for Ecs Snapshot.

func (s *ServiceV2) DescribeEcsSnapshot(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeSnapshots"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["SnapshotIds"] = convert.ConvertListToJsonString([]interface{}{id})
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidResource.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Snapshot", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Snapshots.Snapshot[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Snapshots.Snapshot[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Snapshot", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *ServiceV2) EcsSnapshotStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsSnapshot(id)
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

// DescribeEcsSnapshot >>> Encapsulated.

// DescribeEcsRamRoleAttachment <<< Encapsulated get interface for Ecs RamRoleAttachment.

func (s *ServiceV2) DescribeEcsRamRoleAttachment(id string) (object map[string]interface{}, err error) {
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
	request["InstanceIds"] = fmt.Sprintf("[\"%s\"]", parts[0])
	request["RamRoleName"] = parts[1]
	request["RegionId"] = client.RegionId
	action := "DescribeInstanceRamRole"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"unexpected end of JSON input"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidRamRole.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("RamRoleAttachment", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.InstanceRamRoleSets.InstanceRamRoleSet[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("RamRoleAttachment", id), errs.NotFoundMsg, response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("RamRoleAttachment", id), errs.NotFoundMsg, response)
	}

	currentStatus := v.([]interface{})[0].(map[string]interface{})["RamRoleName"]
	if currentStatus == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("RamRoleAttachment", id), errs.NotFoundMsg, response)
	}

	object = v.([]interface{})[0].(map[string]interface{})
	object["RegionId"] = response["RegionId"]

	return object, nil
}

func (s *ServiceV2) EcsRamRoleAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsRamRoleAttachment(id)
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

// DescribeEcsRamRoleAttachment >>> Encapsulated.

// DescribeEcsElasticityAssurance <<< Encapsulated get interface for Ecs ElasticityAssurance.

func (s *ServiceV2) DescribeEcsElasticityAssurance(id string) (object map[string]interface{}, err error) {
	return s.DescribeEcsElasticityAssuranceWithContext(context.Background(), id, s.client.GetRetryTimeout(1*time.Minute))
}

// DescribeEcsElasticityAssuranceWithContext reads the assurance within a single read budget.
func (s *ServiceV2) DescribeEcsElasticityAssuranceWithContext(ctx context.Context, id string, timeout time.Duration) (object map[string]interface{}, err error) {
	readCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// PackageType defaults to ElasticityAssurance on the service side, so a time-division
	// elasticity assurance is invisible unless the type is requested explicitly.
	for _, packageType := range []string{"", "TimeDivisionElasticityAssurance"} {
		object, err = s.describeElasticityAssuranceByPackageType(readCtx, id, packageType)
		if err == nil {
			return object, nil
		}
		if !errs.NotFoundError(err) {
			return object, err
		}
	}
	return object, err
}

func (s *ServiceV2) describeElasticityAssuranceByPackageType(ctx context.Context, id string, packageType string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PrivatePoolOptions.Ids"] = convert.ConvertListToJsonString([]interface{}{id})
	request["RegionId"] = client.RegionId
	if packageType != "" {
		request["PackageType"] = packageType
	}
	action := "DescribeElasticityAssurances"

	deadline, _ := ctx.Deadline()
	response, err = helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", action, query, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.ElasticityAssuranceSet.ElasticityAssuranceItem[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("ElasticityAssurance", id), errs.NotFoundMsg, response)
	}

	for _, item := range v.([]interface{}) {
		assurance, ok := item.(map[string]interface{})
		if !ok || fmt.Sprint(assurance["PrivatePoolOptionsId"]) != id {
			continue
		}
		if fmt.Sprint(assurance["Status"]) == "Released" {
			return object, errs.WrapErrorf(errs.NotFoundErr("ElasticityAssurance", id), errs.NotFoundMsg, response)
		}
		if allocatedResources, ok := assurance["AllocatedResources"].(map[string]interface{}); ok {
			if allocatedResource, ok := allocatedResources["AllocatedResource"].([]interface{}); ok && len(allocatedResource) > 0 {
				if allocatedResourceMap, ok := allocatedResource[0].(map[string]interface{}); ok {
					assurance["InstanceAmount"] = allocatedResourceMap["TotalAmount"]
				}
			}
		}
		return assurance, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("ElasticityAssurance", id), errs.NotFoundMsg, response)
}

func (s *ServiceV2) DescribeElasticityAssuranceDescribeElasticityAssuranceAutoRenewAttribute(id string) (object map[string]interface{}, err error) {
	return s.DescribeElasticityAssuranceAutoRenewAttributeWithContext(context.Background(), id, s.client.GetRetryTimeout(1*time.Minute))
}

// DescribeElasticityAssuranceAutoRenewAttributeWithContext reads the auto-renew attribute within the caller's read budget.
func (s *ServiceV2) DescribeElasticityAssuranceAutoRenewAttributeWithContext(ctx context.Context, id string, timeout time.Duration) (object map[string]interface{}, err error) {
	readCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PrivatePoolOptions.Id.1"] = id
	request["RegionId"] = client.RegionId
	action := "DescribeElasticityAssuranceAutoRenewAttribute"

	deadline, _ := readCtx.Deadline()
	response, err = helper.RetryWithPolicy(readCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if ctxErr := readCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPostWithContext(readCtx, "Ecs", "2014-05-26", action, query, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidParameter"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("ElasticityAssurance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.ElasticityAssuranceRenewAttributes.ElasticityAssuranceRenewAttribute[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.ElasticityAssuranceRenewAttributes.ElasticityAssuranceRenewAttribute[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ElasticityAssurance", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *ServiceV2) EcsElasticityAssuranceStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.EcsElasticityAssuranceStateRefreshFuncWithContext(context.Background(), id, field, failStates)
}

// EcsElasticityAssuranceStateRefreshFuncWithContext polls the assurance within the caller's remaining lifecycle budget.
func (s *ServiceV2) EcsElasticityAssuranceStateRefreshFuncWithContext(ctx context.Context, id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcsElasticityAssuranceWithContext(ctx, id, s.client.GetRetryTimeout(elasticityAssuranceRemainingTimeout(ctx, 1*time.Minute)))
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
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

// DescribeEcsElasticityAssurance >>> Encapsulated.

// DescribeEcsAutoSnapshotPolicyAttachment <<< Encapsulated get interface for Ecs AutoSnapshotPolicyAttachment.

func (s *ServiceV2) DescribeEcsAutoSnapshotPolicyAttachment(id string) (map[string]interface{}, error) {
	// The dedicated API is paginated, so the whole collection Read shares a
	// single deadline. Building the retry budget inside the page loop would
	// restart a fresh one-minute window per page and let a throttled later page
	// extend the total far beyond one read's budget.
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()
	return s.describeEcsAutoSnapshotPolicyAttachment(ctx, id)
}

var ecsAutoSnapshotPolicyAttachmentReadPolicy = helper.DefaultReadPolicy

func (s *ServiceV2) describeEcsAutoSnapshotPolicyAttachment(ctx context.Context, id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
		return nil, err
	}
	// The dedicated DescribeAutoSnapshotPolicyAssociations API replaces the
	// previous DescribeDisks-based lookup. AutoSnapshotPolicyId and DiskId are
	// mutually exclusive request filters, so the policy is queried and the
	// matching DiskId is selected from the paginated association list.
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["AutoSnapshotPolicyId"] = parts[0]
	request["RegionId"] = client.RegionId
	request["MaxResults"] = "100"
	action := "DescribeAutoSnapshotPolicyAssociations"

	policy := ecsAutoSnapshotPolicyAttachmentReadPolicy()
	readDeadline, _ := ctx.Deadline()
	// Malformed entries are skipped for target lookup but forbid a final NotFound.
	malformedAssociation := false
	for {
		response, err = helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(readDeadline)), policy, func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			if ecsAutoSnapshotPolicyAttachmentHasErrorCode(err, "InvalidAutoSnapshotPolicyId.NotFound", "InvalidDiskId.NotFound") {
				return object, errs.WrapErrorf(errs.NotFoundErr("AutoSnapshotPolicyAttachment", id), errs.NotFoundMsg, response)
			}
			return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}

		associations, ok := response["AutoSnapshotPolicyAssociations"].(map[string]interface{})
		if !ok {
			return object, errs.WrapErrorf(fmt.Errorf("AutoSnapshotPolicyAssociations is missing or has an invalid shape"), errs.FailedGetAttributeMsg, id, "$.AutoSnapshotPolicyAssociations", response)
		}
		result, ok := associations["AutoSnapshotPolicyAssociation"].([]interface{})
		if !ok {
			return object, errs.WrapErrorf(fmt.Errorf("AutoSnapshotPolicyAssociation is missing or has an invalid shape"), errs.FailedGetAttributeMsg, id, "$.AutoSnapshotPolicyAssociations.AutoSnapshotPolicyAssociation[*]", response)
		}
		for _, item := range result {
			att, ok := item.(map[string]interface{})
			if !ok {
				malformedAssociation = true
				continue
			}
			rawDiskID, ok := att["DiskId"]
			if !ok || rawDiskID == nil {
				malformedAssociation = true
				continue
			}
			diskID, ok := rawDiskID.(string)
			if !ok || diskID == "" {
				malformedAssociation = true
				continue
			}
			rawPolicyID, hasPolicyID := att["AutoSnapshotPolicyId"]
			if !hasPolicyID || rawPolicyID == nil || rawPolicyID == "" {
				if diskID != parts[1] {
					malformedAssociation = true
					continue
				}
				att["AutoSnapshotPolicyId"] = parts[0]
			} else {
				policyID, ok := rawPolicyID.(string)
				if !ok || policyID == "" || policyID != parts[0] {
					malformedAssociation = true
					continue
				}
			}
			if diskID != parts[1] {
				continue
			}
			att["DiskId"] = parts[1]
			// RegionId is a request-only field on this API; populate it from
			// the queried region so the Read can refresh the computed region_id.
			att["RegionId"] = client.RegionId
			return att, nil
		}

		nextToken, ok := response["NextToken"]
		if !ok || nextToken == nil || fmt.Sprint(nextToken) == "" {
			break
		}
		request["NextToken"] = nextToken
	}
	if malformedAssociation {
		return object, errs.WrapErrorf(fmt.Errorf("association response contains malformed items"), errs.FailedGetAttributeMsg, id, "$.AutoSnapshotPolicyAssociations.AutoSnapshotPolicyAssociation[*]", response)
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("AutoSnapshotPolicyAttachment", id), errs.NotFoundMsg, response)
}

func (s *ServiceV2) EcsAutoSnapshotPolicyAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.EcsAutoSnapshotPolicyAttachmentStateRefreshFuncWithApi(id, field, failStates, s.DescribeEcsAutoSnapshotPolicyAttachment)
}

func (s *ServiceV2) EcsAutoSnapshotPolicyAttachmentStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if ecsAutoSnapshotPolicyAttachmentIsNotFound(err) {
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

// DescribeEcsAutoSnapshotPolicyAttachment >>> Encapsulated.

// DescribeEcsDiskEncryptionByDefault <<< Encapsulated get interface for Ecs DiskEncryptionByDefault.

func (s *ServiceV2) DescribeEcsDiskEncryptionByDefault(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["RegionId"] = id
	action := "DescribeDiskEncryptionByDefaultStatus"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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

func (s *ServiceV2) EcsDiskEncryptionByDefaultStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.EcsDiskEncryptionByDefaultStateRefreshFuncWithApi(id, field, failStates, s.DescribeEcsDiskEncryptionByDefault)
}

func (s *ServiceV2) EcsDiskEncryptionByDefaultStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeEcsDiskEncryptionByDefault >>> Encapsulated.

// DescribeEcsDiskDefaultKmsKey <<< Encapsulated get interface for Ecs DiskDefaultKmsKey.

func (s *ServiceV2) DescribeEcsDiskDefaultKmsKey(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["RegionId"] = id
	request["RegionId"] = client.RegionId
	action := "DescribeDiskDefaultKMSKeyId"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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

func (s *ServiceV2) EcsDiskDefaultKmsKeyStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.EcsDiskDefaultKmsKeyStateRefreshFuncWithApi(id, field, failStates, s.DescribeEcsDiskDefaultKmsKey)
}

func (s *ServiceV2) EcsDiskDefaultKmsKeyStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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
		if field == "$.KMSKeyId" {
			e := jsonata.MustCompile("$contains($.$.KMSKeyId, \"key-\")? null : null")
			v, _ = e.Eval(object)
			currentStatus = fmt.Sprint(v)
		}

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

// DescribeEcsDiskDefaultKmsKey >>> Encapsulated.

// DescribeEcsDataDisksByNodeId queries data disks attached to an ECS instance via node ID.
func (s *ServiceV2) DescribeEcsDataDisksByNodeId(nodeId string) (objects []map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "DescribeDisks"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = nodeId
	request["DiskType"] = "data"
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, nodeId, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Disks.Disk[*]", response)
	if err != nil {
		return nil, nil
	}

	for _, disk := range v.([]interface{}) {
		objects = append(objects, disk.(map[string]interface{}))
	}

	return objects, nil
}
