// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cloudmonitorservice

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/tidwall/sjson"
)

type CmsServiceV2 struct {
	client *tfclient.AliyunClient
}

// DescribeCmsWorkspace <<< Encapsulated get interface for Cms Workspace.

func (s *CmsServiceV2) DescribeCmsWorkspace(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	workspaceName := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/workspace/%s", workspaceName)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("Cms", "2024-03-30", action, query, nil, nil)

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
		if errs.IsExpectedErrors(err, []string{"WorkspaceNotExist"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Workspace", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

func (s *CmsServiceV2) CmsWorkspaceStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.CmsWorkspaceStateRefreshFuncWithApi(id, field, failStates, s.DescribeCmsWorkspace)
}

func (s *CmsServiceV2) CmsWorkspaceStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeCmsWorkspace >>> Encapsulated.

// DescribeCmsDataset <<< Encapsulated get interface for Cms Dataset.
func (s *CmsServiceV2) DescribeCmsDataset(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
		return nil, err
	}
	workspace := parts[0]
	datasetName := parts[1]
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/workspace/%s/dataset/%s", workspace, datasetName)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("Cms", "2024-03-30", action, query, nil, nil)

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
		if errs.IsExpectedErrors(err, []string{"WorkspaceNotExist", "DatasetNotExist", "WorkspaceNotAvailable"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Cms:Dataset", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

// DescribeCmsWorkspace >>> Encapsulated.

// DescribeCmsIntegrationPolicy <<< Encapsulated get interface for Cms IntegrationPolicy.

func (s *CmsServiceV2) DescribeCmsIntegrationPolicy(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	policyId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/integration-policies/%s", policyId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("Cms", "2024-03-30", action, query, nil, nil)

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
		if errs.IsExpectedErrors(err, []string{"404", "15007"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("IntegrationPolicy", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

func (s *CmsServiceV2) CmsIntegrationPolicyStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.CmsIntegrationPolicyStateRefreshFuncWithApi(id, field, failStates, s.DescribeCmsIntegrationPolicy)
}

func (s *CmsServiceV2) CmsIntegrationPolicyStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeCmsIntegrationPolicy >>> Encapsulated.

// DescribeCmsPrometheusInstance <<< Encapsulated get interface for Cms PrometheusInstance.

func (s *CmsServiceV2) DescribeCmsPrometheusInstance(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	prometheusInstanceId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/prometheus-instances/%s", prometheusInstanceId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("Cms", "2024-03-30", action, query, nil, nil)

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
		if errs.IsExpectedErrors(err, []string{"404"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("PrometheusInstance", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.prometheusInstance", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.prometheusInstance", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *CmsServiceV2) CmsPrometheusInstanceStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.CmsPrometheusInstanceStateRefreshFuncWithApi(id, field, failStates, s.DescribeCmsPrometheusInstance)
}

func (s *CmsServiceV2) CmsPrometheusInstanceStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeCmsPrometheusInstance >>> Encapsulated.

// DescribeCmsPrometheusView <<< Encapsulated get interface for Cms PrometheusView.

func (s *CmsServiceV2) DescribeCmsPrometheusView(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	prometheusViewId := id
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/prometheus-views/%s", prometheusViewId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("Cms", "2024-03-30", action, query, nil, nil)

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
		if errs.IsExpectedErrors(err, []string{"404"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("PrometheusView", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.prometheusView", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.prometheusView", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *CmsServiceV2) CmsPrometheusViewStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.CmsPrometheusViewStateRefreshFuncWithApi(id, field, failStates, s.DescribeCmsPrometheusView)
}

func (s *CmsServiceV2) CmsPrometheusViewStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeCmsPrometheusView >>> Encapsulated.

// DescribeCmsAddonRelease <<< Encapsulated get interface for Cms AddonRelease.

func (s *CmsServiceV2) DescribeCmsAddonRelease(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
		return nil, err
	}
	releaseName := parts[1]
	policyId := parts[0]
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/integration-policies/%s/addon-releases/%s", policyId, releaseName)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("Cms", "2024-03-30", action, query, nil, nil)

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
		if errs.IsExpectedErrors(err, []string{"404", "12002"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("AddonRelease", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.release", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.release", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *CmsServiceV2) CmsAddonReleaseStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.CmsAddonReleaseStateRefreshFuncWithApi(id, field, failStates, s.DescribeCmsAddonRelease)
}

func (s *CmsServiceV2) CmsAddonReleaseStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// CmsAddonReleaseInstallStateRefreshFunc waits for the addon release installation result.
// It inspects all release conditions returned by DescribeCmsAddonRelease, independent of order:
//   - any of Loaded/Installed/Ready with status == "False" -> error carrying the condition type and message (including RequestID)
//   - UnInstalled condition present: status "True" -> error (release is uninstalled), status "False" -> error (uninstall failed with message),
//     status "Unknown" -> pending state "" (uninstall in progress, never an install success)
//   - conditions[type=Ready].status == "True" (no failure and no UnInstalled) -> target state "True"
//   - anything else -> pending state "" (still installing or conditions not reported yet)
func (s *CmsServiceV2) CmsAddonReleaseInstallStateRefreshFunc(id string) retry.StateRefreshFunc {
	return s.CmsAddonReleaseInstallStateRefreshFuncWithApi(id, s.DescribeCmsAddonRelease)
}

func (s *CmsServiceV2) CmsAddonReleaseInstallStateRefreshFuncWithApi(id string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := call(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return object, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		conditions, _ := object["conditions"].([]interface{})

		var failedType, failedMessage string
		unInstalledPresent := false
		unInstalledStatus, unInstalledMessage := "", ""
		readyTrue := false
		for _, raw := range conditions {
			condition, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			conditionType := fmt.Sprint(condition["type"])
			status := fmt.Sprint(condition["status"])
			message, _ := condition["message"].(string)
			switch conditionType {
			case "Loaded", "Installed", "Ready":
				if status == "False" && failedType == "" {
					failedType = conditionType
					failedMessage = message
				}
				if conditionType == "Ready" && status == "True" {
					readyTrue = true
				}
			case "UnInstalled":
				unInstalledPresent = true
				unInstalledStatus = status
				unInstalledMessage = message
			}
		}

		if failedType != "" {
			action := strings.ToLower(failedType)
			switch failedType {
			case "Loaded":
				action = "load"
			case "Installed":
				action = "install"
			case "Ready":
				action = "become ready"
			}
			return object, "", errs.WrapErrorf(errs.Error(errs.FailedToReachTargetStatus, failedType+"=False"), "alicloud_cms_addon_release %s failed to %s (%s=False): %s", id, action, failedType, failedMessage)
		}

		if unInstalledPresent {
			switch unInstalledStatus {
			case "True":
				return object, "", errs.WrapErrorf(errs.Error(errs.FailedToReachTargetStatus, "UnInstalled=True"), "alicloud_cms_addon_release %s is uninstalled: %s", id, unInstalledMessage)
			case "False":
				return object, "", errs.WrapErrorf(errs.Error(errs.FailedToReachTargetStatus, "UnInstalled=False"), "alicloud_cms_addon_release %s failed to uninstall: %s", id, unInstalledMessage)
			default:
				// UnInstalled=Unknown means uninstall is in progress; keep polling and never report success.
				return object, "", nil
			}
		}

		if readyTrue {
			return object, "True", nil
		}
		return object, "", nil
	}
}

// DescribeCmsAddonRelease >>> Encapsulated.

// DescribeCmsAggTaskGroup <<< Encapsulated get interface for Cms AggTaskGroup.

func (s *CmsServiceV2) DescribeCmsAggTaskGroup(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
		return nil, err
	}
	groupId := parts[1]
	instanceId := parts[0]
	request = make(map[string]interface{})
	query = make(map[string]*string)

	action := fmt.Sprintf("/prometheus-instances/%s/agg-task-groups/%s", instanceId, groupId)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("Cms", "2024-03-30", action, query, nil, nil)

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
		if errs.IsExpectedErrors(err, []string{"404"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("AggTaskGroup", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.aggTaskGroup", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.aggTaskGroup", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *CmsServiceV2) CmsAggTaskGroupStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.CmsAggTaskGroupStateRefreshFuncWithApi(id, field, failStates, s.DescribeCmsAggTaskGroup)
}

func (s *CmsServiceV2) CmsAggTaskGroupStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeCmsAggTaskGroup >>> Encapsulated.

// DescribeCmsAlertRuleV2 <<< Encapsulated get interface for Cms AlertRuleV2.

func (s *CmsServiceV2) DescribeCmsAlertRuleV2(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	request = make(map[string]interface{})
	query = make(map[string]*string)
	query["RegionId"] = helper.StringPointer(client.RegionId)
	jsonString := convert.ConvertObjectToJsonString(request)
	jsonString, _ = sjson.Set(jsonString, "filter.uuid.eq", id)
	_ = json.Unmarshal([]byte(jsonString), &request)

	action := fmt.Sprintf("/queryAlertRules")

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaPost("Cms", "2024-03-30", action, query, nil, request, true)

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
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("AlertRuleV2", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.data.alertRules[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data.alertRules[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("AlertRuleV2", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *CmsServiceV2) CmsAlertRuleV2StateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.CmsAlertRuleV2StateRefreshFuncWithApi(id, field, failStates, s.DescribeCmsAlertRuleV2)
}

func (s *CmsServiceV2) CmsAlertRuleV2StateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeCmsAlertRuleV2 >>> Encapsulated.
// DescribeCmsEventNotifyPolicy <<< Encapsulated get interface for Cms EventNotifyPolicy.

// eventNotifyPolicyID splits the composite resource ID <uuid>:<workspace>.
// The uuid is generated by the server and never contains a colon, so the
// first colon separates the two parts; the workspace keeps every colon it
// contains (the service accepts names such as team:prod) instead of being
// cut at the second one.
func eventNotifyPolicyID(id string) (uuid string, workspace string, err error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts))
	}
	return parts[0], parts[1], nil
}

func (s *CmsServiceV2) DescribeCmsEventNotifyPolicy(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	policyUuid, workspace, idErr := eventNotifyPolicyID(id)
	if idErr != nil {
		return nil, errs.WrapError(idErr)
	}
	request = make(map[string]interface{})
	query = make(map[string]*string)
	query["uuid"] = helper.StringPointer(policyUuid)
	query["workspace"] = helper.StringPointer(workspace)
	query["regionId"] = helper.StringPointer(client.RegionId)
	action := fmt.Sprintf("/api/eventbase/notify-policy")

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RoaGet("Cms", "2024-03-30", action, query, nil, nil)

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
		if errs.IsExpectedErrors(err, []string{"NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("EventNotifyPolicy", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.notifyPolicy", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.notifyPolicy", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *CmsServiceV2) CmsEventNotifyPolicyStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.CmsEventNotifyPolicyStateRefreshFuncWithApi(id, field, failStates, s.DescribeCmsEventNotifyPolicy)
}

func (s *CmsServiceV2) CmsEventNotifyPolicyStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeCmsEventNotifyPolicy >>> Encapsulated.

// NewCmsServiceV2 constructs a CmsServiceV2 bound to the provider client.
func NewCmsServiceV2(client *tfclient.AliyunClient) *CmsServiceV2 {
	return &CmsServiceV2{client: client}
}
