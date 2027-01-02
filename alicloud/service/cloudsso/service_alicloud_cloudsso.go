package cloudsso

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

type CloudssoService struct {
	client *tfclient.AliyunClient
}

func (s *CloudssoService) GetDirectory(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetDirectory"
	request := map[string]interface{}{
		"DirectoryId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:Directory", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Directory", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Directory", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}
func (s *CloudssoService) GetMFAAuthenticationStatus(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetMFAAuthenticationStatus"
	request := map[string]interface{}{
		"DirectoryId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:Directory", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}
func (s *CloudssoService) GetSCIMSynchronizationStatus(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetSCIMSynchronizationStatus"
	request := map[string]interface{}{
		"DirectoryId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:Directory", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}
func (s *CloudssoService) GetDirectoryTasks(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListTasks"
	request := map[string]interface{}{
		"DirectoryId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:Directory", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Tasks", response)
	}

	object = v.(map[string]interface{})
	return object, nil
}
func (s *CloudssoService) GetExternalSAMLIdentityProvider(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetExternalSAMLIdentityProvider"
	request := map[string]interface{}{
		"DirectoryId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:Directory", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.SAMLIdentityProviderConfiguration", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.SAMLIdentityProviderConfiguration", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}
func (s *CloudssoService) DescribeCloudSsoDirectory(id string) (object map[string]interface{}, err error) {

	getDirectoryObject, err := s.GetDirectory(id)
	getMFAAuthenticationStatusObject, err := s.GetMFAAuthenticationStatus(id)
	if err != nil {
		return nil, err
	}
	getSCIMSynchronizationStatusObject, err := s.GetSCIMSynchronizationStatus(id)
	if err != nil {
		return nil, err
	}
	getExternalSAMLIdentityProviderObject, err := s.GetExternalSAMLIdentityProvider(id)
	if err != nil {
		return nil, err
	}
	getDirectoryObject["MFAAuthenticationStatus"] = getMFAAuthenticationStatusObject["MFAAuthenticationStatus"]
	getDirectoryObject["SCIMSynchronizationStatus"] = getSCIMSynchronizationStatusObject["SCIMSynchronizationStatus"]
	getDirectoryObject["SAMLIdentityProviderConfiguration"] = getExternalSAMLIdentityProviderObject

	return getDirectoryObject, nil
}

func (s *CloudssoService) DescribeCloudSsoScimServerCredential(id string) (object map[string]interface{}, err error) {
	client := s.client
	var response map[string]interface{}
	action := "ListSCIMServerCredentials"

	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		err = errs.WrapError(err)
		return
	}

	request := map[string]interface{}{
		"DirectoryId": parts[0],
	}

	idExist := false
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:SCIMServerCredential", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	resp, err := jsonpath.Get("$.SCIMServerCredentials", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.SCIMServerCredentials", response)
	}

	if v, ok := resp.([]interface{}); !ok || len(v) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:SCIMServerCredential", id), errs.NotFoundWithResponse, response)
	}

	for _, v := range resp.([]interface{}) {
		if fmt.Sprint(v.(map[string]interface{})["CredentialId"]) == parts[1] {
			idExist = true
			return v.(map[string]interface{}), nil
		}
	}

	if !idExist {
		return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:SCIMServerCredential", id), errs.NotFoundWithResponse, response)
	}

	return object, nil
}

func (s *CloudssoService) DescribeCloudSsoGroup(id string) (object map[string]interface{}, err error) {
	client := s.client
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request := map[string]interface{}{
		"DirectoryId": parts[0],
		"GroupId":     parts[1],
	}

	var response map[string]interface{}
	action := "GetGroup"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		resp, err := client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		response = resp
		logs.AddDebug(action, resp, request)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Group"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:Group", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Group", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Group", response)
	}
	return v.(map[string]interface{}), nil
}

func (s *CloudssoService) DescribeCloudSsoUser(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetUser"
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request := map[string]interface{}{
		"DirectoryId": parts[0],
		"UserId":      parts[1],
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.User"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:User", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.User", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.User", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *CloudssoService) ListMFADevicesForUser(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListMFADevicesForUser"
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request := map[string]interface{}{
		"DirectoryId": parts[0],
		"UserId":      parts[1],
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory", "EntityNotExists.User"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:User", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.MFADevices", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *CloudssoService) DescribeCloudSsoAccessConfiguration(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	action := "GetAccessConfiguration"

	client := s.client

	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return nil, errs.WrapError(err)
	}

	request := map[string]interface{}{
		"DirectoryId":           parts[0],
		"AccessConfigurationId": parts[1],
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.AccessConfiguration"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:AccessConfiguration", id), errs.NotFoundWithResponse, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.AccessConfiguration", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.AccessConfiguration", response)
	}

	object = v.(map[string]interface{})

	return object, nil
}

func (s *CloudssoService) ListPermissionPoliciesInAccessConfiguration(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	action := "ListPermissionPoliciesInAccessConfiguration"

	client := s.client

	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return nil, errs.WrapError(err)
	}

	request := map[string]interface{}{
		"DirectoryId":           parts[0],
		"AccessConfigurationId": parts[1],
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.AccessConfiguration"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:AccessConfiguration", id), errs.NotFoundWithResponse, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

func (s *CloudssoService) DescribeCloudSsoUserAttachment(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListGroupMembers"
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request := map[string]interface{}{
		"DirectoryId": parts[0],
		"GroupId":     parts[1],
		"MaxResults":  helper.PageSizeLarge,
	}
	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {

			response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
			if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory", "EntityNotExists.Group"}) {
				return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:UserAttachment", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
			}
			return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		v, err := jsonpath.Get("$.GroupMembers", response)
		if err != nil {
			return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.GroupMembers", response)
		}
		if len(v.([]interface{})) < 1 {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO", id), errs.NotFoundWithResponse, response)
		}
		for _, v := range v.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["UserId"]) == parts[2] {
				idExist = true
				return v.(map[string]interface{}), nil
			}
		}

		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	if !idExist {
		return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO", id), errs.NotFoundWithResponse, response)
	}
	return
}

func (s *CloudssoService) DescribeCloudSsoAccessAssignment(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListAccessAssignments"
	parts, err := helper.ParseResourceId(id, 6)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request := map[string]interface{}{
		"DirectoryId":           parts[0],
		"AccessConfigurationId": parts[1],
		"TargetType":            parts[2],
		"TargetId":              parts[3],
		"PrincipalType":         parts[4],
		"PrincipalId":           parts[5],
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Directory"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:AccessAttachment", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.AccessAssignments", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.AccessAssignments", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO", id), errs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["PrincipalId"]) != parts[5] {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO", id), errs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *CloudssoService) GetTaskStatus(directoryId, taskId string) (object map[string]interface{}, err error) {
	return s.getTaskStatus(directoryId, taskId, 5*time.Minute)
}

// getTaskStatus is the budget-aware core of GetTaskStatus: retryTimeout
// bounds the internal retry window, so callers with their own operation
// budget (e.g. the remaining delete timeout) can keep a single task poll
// from arming the full historical 5-minute window and blocking past that
// budget.
func (s *CloudssoService) getTaskStatus(directoryId, taskId string, retryTimeout time.Duration) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetTaskStatus"
	request := map[string]interface{}{
		"DirectoryId": directoryId,
		"TaskId":      taskId,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(retryTimeout, func() *retry.RetryError { // retry-guard:ignore mechanical parameterization of the pre-existing GetTaskStatus retry loop; retry semantics unchanged, callers may pass the legacy 5-minute window
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.Task"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO", fmt.Sprint(directoryId, ":", taskId)), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, fmt.Sprint(directoryId, ":", taskId), action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.TaskStatus", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, fmt.Sprint(directoryId, ":", taskId), "$.TaskStatus", response)
	}
	object = v.(map[string]interface{})
	return object, nil
}

func (s *CloudssoService) CloudssoServiceAccessAssignmentStateRefreshFunc(directoryId, taskId string, failStates []string) retry.StateRefreshFunc {
	return s.taskStateRefreshFunc(directoryId, taskId, fixedTaskStatusWindow, failStates)
}

// taskStatusWindow returns the internal GetTaskStatus retry window a task
// poll may arm; the window is evaluated per poll so a deadline-aware window
// shrinks as the caller's budget drains.
type taskStatusWindow func() time.Duration

func fixedTaskStatusWindow() time.Duration {
	return 5 * time.Minute
}

// deadlineTaskStatusWindow returns the remaining time until deadline (0 once
// drained) as the GetTaskStatus retry window, so a poll started inside a
// WaitForState loop arms no more than the caller's leftover budget.
func deadlineTaskStatusWindow(deadline time.Time) taskStatusWindow {
	return func() time.Duration {
		if remaining := time.Until(deadline); remaining > 0 {
			return remaining
		}
		return 0
	}
}

// taskFailStateError marks a CloudSSO task that reached one of its fail
// states (a terminal Failed status). Callers that wait on a task can stop
// waiting immediately, but a resource operation retry must not treat it as
// terminal: for deprovision the provisioning entry is removed when the
// request is accepted, so a subsequent delete retry can still succeed and
// remains the source of truth.
type taskFailStateError struct {
	cause error
}

func (e *taskFailStateError) Error() string { return e.cause.Error() }
func (e *taskFailStateError) Unwrap() error { return e.cause }

// isTaskFailStateError reports whether err - possibly wrapped in
// errs.ComplexError layers - marks a task that reached a fail state.
func isTaskFailStateError(err error) bool {
	for err != nil {
		if _, ok := err.(*taskFailStateError); ok {
			return true
		}
		if ce, ok := err.(*errs.ComplexError); ok && ce.Cause != nil {
			err = ce.Cause
			continue
		}
		err = errors.Unwrap(err)
	}
	return false
}

func (s *CloudssoService) taskStateRefreshFunc(directoryId, taskId string, window taskStatusWindow, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.getTaskStatus(directoryId, taskId, window())
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), errs.WrapError(&taskFailStateError{cause: errs.Error(errs.FailedToReachTargetStatus, fmt.Sprintf(directoryId, ":", taskId))})
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *CloudssoService) DescribeCloudSsoAccessConfigurationProvisioning(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListAccessConfigurationProvisionings"
	parts, err := helper.ParseResourceId(id, 4)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	request := map[string]interface{}{
		"AccessConfigurationId": parts[1],
		"DirectoryId":           parts[0],
		"TargetId":              parts[3],
		"TargetType":            parts[2],
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.AccessConfigurationProvisioning"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO:AccessConfigurationProvisioning", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.AccessConfigurationProvisionings", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.AccessConfigurationProvisionings", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO", id), errs.NotFoundWithResponse, response)
	} else {
		if fmt.Sprint(v.([]interface{})[0].(map[string]interface{})["TargetId"]) != parts[3] {
			return object, errs.WrapErrorf(errs.NotFoundErr("CloudSSO", id), errs.NotFoundWithResponse, response)
		}
	}
	object = v.([]interface{})[0].(map[string]interface{})
	return object, nil
}

func (s *CloudssoService) CloudssoServiceAccessConfigurationProvisioningStateRefreshFunc(directoryId, taskId string, failStates []string) retry.StateRefreshFunc {
	return s.taskStateRefreshFunc(directoryId, taskId, fixedTaskStatusWindow, failStates)
}

func (s *CloudssoService) CloudssoServicAccessConfigurationProvisioning(directoryId, accessConfigurationId, targetType, targetId string, originTargetId ...string) (err error) {
	var response map[string]interface{}
	action := "ProvisionAccessConfiguration"
	request := make(map[string]interface{})
	client := s.client

	request["DirectoryId"] = directoryId
	request["AccessConfigurationId"] = accessConfigurationId
	request["TargetType"] = targetType
	request["TargetId"] = targetId
	if len(originTargetId) > 0 && originTargetId[0] != "" {
		request["OriginTargetId"] = originTargetId[0]
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"OperationConflict.Task"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cloud_sso_access_configuration_provisioning", action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Tasks", response)
	if err != nil || len(v.([]interface{})) < 1 {
		return errs.WrapErrorf(err, errs.IdMsg, fmt.Sprint(directoryId, ":", accessConfigurationId, ":", targetType, ":", targetId))
	}
	response = v.([]interface{})[0].(map[string]interface{})
	_, err = s.GetTaskStatus(fmt.Sprint(request["DirectoryId"]), fmt.Sprint(response["TaskId"]))
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"Success"}, 10*time.Minute, 5*time.Second, s.CloudssoServiceAccessConfigurationProvisioningStateRefreshFunc(fmt.Sprint(request["DirectoryId"]), fmt.Sprint(response["TaskId"]), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, fmt.Sprint(directoryId, ":", accessConfigurationId, ":", targetType, ":", targetId))
	}
	return nil
}

// CloudssoServiceAccessConfigurationDeprovisioning removes the access
// configuration provisioning from a single target and waits for the
// deprovision task to succeed. It is the counterpart of
// CloudssoServicAccessConfigurationProvisioning and is used to clear leftover
// provisionings before an access configuration is deleted. timeout is the
// caller's operation budget (e.g. the remaining delete timeout); it is turned
// into a single deadline here and bounds the API retry window, the task
// lookup and the state wait, so the method cannot block past that budget.
func (s *CloudssoService) CloudssoServiceAccessConfigurationDeprovisioning(directoryId, accessConfigurationId, targetType, targetId string, timeout time.Duration) error {
	var response map[string]interface{}
	action := "DeprovisionAccessConfiguration"
	request := map[string]interface{}{
		"DirectoryId":           directoryId,
		"AccessConfigurationId": accessConfigurationId,
		"TargetType":            targetType,
		"TargetId":              targetId,
	}

	// The deprovision budget is a single deadline computed once, outside
	// every retry or wait below: each stage spends the remaining time to
	// this deadline instead of arming its own full window.
	deadline := time.Now().Add(timeout)

	// DeprovisionAccessConfiguration is idempotent: a target without the
	// provisioning reports EntityNotExists below and is treated as success,
	// so the default write policy applies. The two conflict errors are
	// retried until the task slot frees up; autoRetry=false keeps
	// helper.RetryWithPolicy the single retry owner.
	response, err := helper.RetryWithPolicy(context.Background(), time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("OperationConflict.Task", "DeletionConflict.AccessConfigurationProvisioning.AccessAssignment"), func() (map[string]interface{}, error) {
		return s.client.RpcPost("cloudsso", "2021-05-15", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"EntityNotExists.AccessConfigurationProvisioning"}) {
			// The provisioning is already gone on this target.
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cloud_sso_access_configuration", action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.Tasks", response)
	if err != nil {
		return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, fmt.Sprint(directoryId, ":", accessConfigurationId, ":", targetType, ":", targetId), "$.Tasks", response)
	}
	// jsonpath.Get returns (nil, nil) for a null or missing path, so the
	// assertions below must be guarded instead of panicking the plugin.
	tasks, ok := v.([]interface{})
	if !ok || len(tasks) < 1 {
		return errs.WrapErrorf(errs.Error("no deprovision task returned"), errs.IdMsg, fmt.Sprint(directoryId, ":", accessConfigurationId, ":", targetType, ":", targetId))
	}
	task, ok := tasks[0].(map[string]interface{})
	if !ok {
		return errs.WrapErrorf(errs.Error("unexpected deprovision task format"), errs.IdMsg, fmt.Sprint(directoryId, ":", accessConfigurationId, ":", targetType, ":", targetId))
	}
	taskId := fmt.Sprint(task["TaskId"])
	_, err = s.getTaskStatus(directoryId, taskId, time.Until(deadline))
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		// The budget is drained before the task reached a terminal status;
		// surface that instead of arming a fresh wait window.
		return errs.WrapErrorf(errs.Error("deprovision budget exhausted before the task reached a terminal status"), errs.IdMsg, fmt.Sprint(directoryId, ":", accessConfigurationId, ":", targetType, ":", targetId))
	}
	// A Failed task ends the task wait immediately instead of draining the
	// whole window; the caller decides whether the resource operation should
	// retry. The state wait and each of its task polls are bounded by the
	// same deadline.
	stateConf := helper.BuildStateConf([]string{}, []string{"Success"}, remaining, 5*time.Second, s.taskStateRefreshFunc(directoryId, taskId, deadlineTaskStatusWindow(deadline), []string{"Failed"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, fmt.Sprint(directoryId, ":", accessConfigurationId, ":", targetType, ":", targetId))
	}
	return nil
}

func (s *CloudssoService) DescribeCloudSsoAccessConfigurationProvisionings(directoryId, accessConfigurationId string) (objects []map[string]interface{}, err error) {
	// Legacy callers keep the historical per-page 5-minute retry window.
	return s.describeCloudSsoAccessConfigurationProvisionings(directoryId, accessConfigurationId, time.Time{})
}

// describeCloudSsoAccessConfigurationProvisionings enumerates the access
// configuration provisionings. Each page's retry window is bounded by the
// remaining time until deadline, so the sweep cannot block past the caller's
// operation budget (e.g. the remaining delete timeout); a zero deadline keeps
// the historical 5-minute per-page window.
func (s *CloudssoService) describeCloudSsoAccessConfigurationProvisionings(directoryId, accessConfigurationId string, deadline time.Time) (objects []map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client

	action := "ListAccessConfigurationProvisionings"
	request := map[string]interface{}{
		"AccessConfigurationId": accessConfigurationId,
		"DirectoryId":           directoryId,
		"MaxResults":            helper.PageSizeMedium,
	}

	for {
		pageTimeout := 5 * time.Minute
		if !deadline.IsZero() {
			pageTimeout = time.Until(deadline)
			if pageTimeout <= 0 {
				// The caller's budget is drained; stop instead of arming a
				// fresh 5-minute window for this page.
				return objects, errs.WrapErrorf(errs.Error("operation budget exhausted before listing access configuration provisionings"), errs.IdMsg, fmt.Sprint(directoryId, ":", accessConfigurationId))
			}
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(pageTimeout, func() *retry.RetryError { // retry-guard:ignore mechanical parameterization of the pre-existing per-page list retry loop; retry semantics unchanged, legacy callers keep the 5-minute window
			response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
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
			return objects, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_cloud_sso_access_configuration", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.AccessConfigurationProvisionings", response)
		if err != nil {
			return objects, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.AccessConfigurationProvisionings", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			objects = append(objects, item)
		}

		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}

	return objects, nil
}

// NewCloudssoService constructs the CloudssoService (cloudsso 2021-05-15 v1
// helpers) from a connectivity client. Used by the SDKv2 factories in this
// package and by the external test package.
func NewCloudssoService(client *tfclient.AliyunClient) *CloudssoService {
	return &CloudssoService{client: client}
}
