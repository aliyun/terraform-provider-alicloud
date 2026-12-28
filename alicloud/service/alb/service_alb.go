package alb

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type AlbService struct {
	client *tfclient.AliyunClient
}

func NewAlbService(client *tfclient.AliyunClient) *AlbService {
	return &AlbService{client: client}
}

func (s *AlbService) ListAclEntries(id string) (objects []map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListAclEntries"
	request := map[string]interface{}{
		"AclId":      id,
		"MaxResults": helper.PageSizeLarge,
	}
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
			if errs.IsExpectedErrors(err, []string{"ResourceNotFound.Acl"}) {
				return objects, errs.WrapErrorf(errs.NotFoundErr("ALB:Acl", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
			}
			return objects, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.AclEntries", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return nil, formatErr
		}
		if totalCount != 0 && err != nil {
			return objects, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.AclEntries", response)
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

func (s *AlbService) ListTagResources(id string, resourceType string) (object interface{}, err error) {
	client := s.client
	action := "ListTagResources"
	request := map[string]interface{}{
		"RegionId":     s.client.RegionId,
		"ResourceType": resourceType,
		"ResourceId.1": id,
	}
	tags := make([]interface{}, 0)
	var response map[string]interface{}

	for {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err := client.RpcPost("Alb", "2020-06-16", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{errs.Throttling}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			v, err := jsonpath.Get("$.TagResources", response)
			if err != nil {
				return retry.NonRetryableError(errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.TagResources", response))
			}
			if v != nil {
				tags = append(tags, v.([]interface{})...)
			}
			return nil
		})
		if err != nil {
			err = errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
			return
		}
		if response["NextToken"] == nil {
			break
		}
		request["NextToken"] = response["NextToken"]
	}

	return tags, nil
}

func (s *AlbService) SetResourceTags(d *schema.ResourceData, resourceType string) error {

	if d.HasChange("tags") {
		added, removed := tags.ParsingTags(d)
		client := s.client

		removedTagKeys := make([]string, 0)
		for _, v := range removed {
			if !tags.IgnoredTags(v, "") {
				removedTagKeys = append(removedTagKeys, v)
			}
		}
		if len(removedTagKeys) > 0 {
			action := "UnTagResources"
			request := map[string]interface{}{
				"RegionId":     s.client.RegionId,
				"ResourceType": resourceType,
				"ResourceId.1": d.Id(),
			}
			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}
			wait := helper.IncrementalWait(2*time.Second, 1*time.Second)
			err := retry.Retry(10*time.Minute, func() *retry.RetryError {
				response, err := client.RpcPost("Alb", "2020-06-16", action, nil, request, false)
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
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
		if len(added) > 0 {
			action := "TagResources"
			request := map[string]interface{}{
				"RegionId":     s.client.RegionId,
				"ResourceType": resourceType,
				"ResourceId.1": d.Id(),
			}
			count := 1
			for key, value := range added {
				request[fmt.Sprintf("Tag.%d.Key", count)] = key
				request[fmt.Sprintf("Tag.%d.Value", count)] = value
				count++
			}

			wait := helper.IncrementalWait(2*time.Second, 1*time.Second)
			err := retry.Retry(10*time.Minute, func() *retry.RetryError {
				response, err := client.RpcPost("Alb", "2020-06-16", action, nil, request, false)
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
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
	}
	return nil
}

func (s *AlbService) DescribeAlbSecurityPolicy(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListSecurityPolicies"
	request := map[string]interface{}{
		"MaxResults": 100,
	}
	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
		v, err := jsonpath.Get("$.SecurityPolicies", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return nil, formatErr
		}
		if totalCount == 0 {
			return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
		}
		if err != nil {
			return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.SecurityPolicies", response)
		}
		if len(v.([]interface{})) < 1 {
			return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
		}
		for _, v := range v.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["SecurityPolicyId"]) == id {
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
		return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
	}
	return
}

func (s *AlbService) ListSystemSecurityPolicies(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListSystemSecurityPolicies"
	request := map[string]interface{}{}
	idExist := false
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
	v, err := jsonpath.Get("$.SecurityPolicies", response)
	totalCount, formatErr := convert.FormatInt(response["TotalCount"])
	if formatErr != nil {
		return nil, formatErr
	}
	if totalCount == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
	}
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.SecurityPolicies", response)
	}
	if len(v.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
	}
	for _, v := range v.([]interface{}) {
		if fmt.Sprint(v.(map[string]interface{})["SecurityPolicyId"]) == id {
			idExist = true
			return v.(map[string]interface{}), nil
		}
	}
	if !idExist {
		return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
	}
	return object, nil
}

func (s *AlbService) AlbSecurityPolicyStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbSecurityPolicy(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["SecurityPolicyStatus"]) == failState {
				return object, fmt.Sprint(object["SecurityPolicyStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(object["SecurityPolicyStatus"])))
			}
		}
		return object, fmt.Sprint(object["SecurityPolicyStatus"]), nil
	}
}

func (s *AlbService) ListServerGroupServers(id string) (object []interface{}, err error) {
	var response map[string]interface{}
	action := "ListServerGroupServers"

	client := s.client

	request := map[string]interface{}{
		"ServerGroupId": id,
	}

	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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

		totalCount, err := convert.FormatInt(response["TotalCount"])
		if err != nil {
			return nil, err
		}
		if totalCount == 0 {
			return object, nil
		}

		resp, err := jsonpath.Get("$.Servers", response)
		if err != nil {
			return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Servers", response)
		}

		if v, ok := resp.([]interface{}); !ok || len(v) < 1 {
			return object, errs.WrapErrorf(errs.NotFoundErr("Alb:ServerGroup", id), errs.NotFoundWithResponse, response)
		}

		for _, v := range resp.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["ServerGroupId"]) == id {
				idExist = true
				return resp.([]interface{}), nil
			}
		}

		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}

	if !idExist {
		return object, errs.WrapErrorf(errs.NotFoundErr("Alb:ServerGroup", id), errs.NotFoundWithResponse, response)
	}

	return object, nil
}

func (s *AlbService) DescribeAlbServerGroup(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	action := "ListServerGroups"

	client := s.client

	request := map[string]interface{}{
		"MaxResults": helper.PageSizeXLarge,
	}

	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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

		resp, err := jsonpath.Get("$.ServerGroups", response)
		if err != nil {
			return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.ServerGroups", response)
		}

		if v, ok := resp.([]interface{}); !ok || len(v) < 1 {
			return object, errs.WrapErrorf(errs.NotFoundErr("Alb:ServerGroup", id), errs.NotFoundWithResponse, response)
		}

		for _, v := range resp.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["ServerGroupId"]) == id {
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
		return object, errs.WrapErrorf(errs.NotFoundErr("Alb:ServerGroup", id), errs.NotFoundWithResponse, response)
	}

	return object, nil
}

func (s *AlbService) AlbServerGroupStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbServerGroup(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["ServerGroupStatus"]) == failState {
				return object, fmt.Sprint(object["ServerGroupStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(object["ServerGroupStatus"])))
			}
		}

		return object, fmt.Sprint(object["ServerGroupStatus"]), nil
	}
}

func (s *AlbService) DescribeAlbLoadBalancer(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetLoadBalancerAttribute"
	request := map[string]interface{}{
		"LoadBalancerId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.LoadBalancer"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("ALB:LoadBalancer", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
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

func (s *AlbService) GetLoadBalancerAttribute(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetLoadBalancerAttribute"
	request := map[string]interface{}{
		"LoadBalancerId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.LoadBalancer"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("ALB:LoadBalancer", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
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

func (s *AlbService) AlbLoadBalancerStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbLoadBalancer(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["LoadBalancerStatus"]) == failState {
				return object, fmt.Sprint(object["LoadBalancerStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(object["LoadBalancerStatus"])))
			}
		}
		return object, fmt.Sprint(object["LoadBalancerStatus"]), nil
	}
}

func (s *AlbService) AlbLoadBalancerEditionRefreshFunc(d *schema.ResourceData, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbLoadBalancer(d.Id())
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["LoadBalancerEdition"]) == failState {
				return object, fmt.Sprint(object["LoadBalancerEdition"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(object["LoadBalancerEdition"])))
			}
		}
		return object, fmt.Sprint(object["LoadBalancerEdition"]), nil
	}
}

func (s *AlbService) AlbListenerStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbListener(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {

			if fmt.Sprint(object["ListenerStatus"]) == failState {
				return object, fmt.Sprint(object["ListenerStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(object["ListenerStatus"])))
			}
		}
		return object, fmt.Sprint(object["ListenerStatus"]), nil
	}
}

func (s *AlbService) DescribeAlbListener(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "GetListenerAttribute"
	request := map[string]interface{}{
		"ListenerId": id,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.Listener"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("ALB:Listener", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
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

func (s *AlbService) DescribeAlbRule(id, direction string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client

	action := "ListRules"
	request := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
	}

	if direction != "" {
		request["Direction"] = direction
	}

	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
		v, err := jsonpath.Get("$.Rules", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return nil, formatErr
		}
		if totalCount != 0 && err != nil {
			return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Rules", response)
		}
		if val, ok := v.([]interface{}); !ok || len(val) < 1 {
			return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
		}
		for _, v := range v.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["RuleId"]) == id {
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
		return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
	}
	return
}

// AlbRuleNextAvailablePriority returns the next available priority of the
// listener: the max priority of its existing rules plus one, or 1 when the
// listener has no rule yet. Priorities are unique per listener regardless of
// direction (the CreateRule Priority contract states "同一个监听内规则优先级
// 必须唯一"), and ListRules without Direction returns only the Request rules,
// so the scan runs once per direction (Request and Response) and merges the
// two maxima: a single-direction scan would underestimate the max on listeners
// that mix directions and the create would then keep conflicting until the
// retry budget is spent. The Response scan degrades gracefully when the
// listener's ALB instance does not support Response rules (the basic edition)
// so that basic-edition listeners keep allocating normally.
func (s *AlbService) AlbRuleNextAvailablePriority(listenerId string, timeout time.Duration) (priority int, err error) {
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	// The deadline bounds the whole scan, including the per-page retries, so
	// the allocation stays inside the caller's operation budget.
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	maxPriority := 0
	for _, direction := range []string{"Request", "Response"} {
		directionalMax, scanErr := s.albRuleMaxPriority(ctx, listenerId, direction)
		if scanErr != nil {
			// The official contract states the basic ALB edition does not
			// support Response rules: the API then answers an empty rule list,
			// but a gateway path that rejects the direction outright must not
			// block priority allocation on basic-edition listeners. Any other
			// error is a real failure and surfaces as before.
			if direction == "Response" && errs.IsExpectedErrors(scanErr, []string{"IllegalParam.Direction"}) {
				logs.AddDebug("ListRules", fmt.Sprintf("skip the Response rule scan on listener %s: %s", listenerId, scanErr.Error()))
				continue
			}
			return 0, scanErr
		}
		if directionalMax > maxPriority {
			maxPriority = directionalMax
		}
	}

	if maxPriority >= 10000 {
		return 0, errs.Error("no available rule priority on listener %s: the max valid priority is 10000, please specify an explicit `priority`", listenerId)
	}
	return maxPriority + 1, nil
}

// albRuleTransientRetryable matches the domain transient states the create's
// retry policy already retries on CreateRule: a listener that is still
// configuring or busy answers the same codes on ListRules. The
// set mirrors the inline IsExpectedErrors list in resourceRuleCreate's
// ExtraRetryable — the create keeps its codes literal in the resource file
// because the compatibility checker reads them from there, and the two lists
// must stay in sync. The priority scan and the create policy share this set
// so a priority-omitting create fails neither earlier nor harder than an
// explicit-priority create on the same listener state. Message-class
// "code: 5xx" product errors join the set for the same reason they do on
// the create.
func albRuleTransientRetryable(err error) bool {
	return errs.IsExpectedErrors(err, []string{"SystemBusy", "IdempotenceProcessing", "IncorrectStatus.Listener", "ResourceInConfiguring.Listener"}) ||
		helper.MessageClassServer5xx(err)
}

// albRuleMaxPriority scans the rules of one direction of the listener page by
// page and returns the max priority, or 0 when the direction has no rule.
func (s *AlbService) albRuleMaxPriority(ctx context.Context, listenerId, direction string) (maxPriority int, err error) {
	client := s.client

	action := "ListRules"
	request := map[string]interface{}{
		"ListenerIds": []string{listenerId},
		"MaxResults":  helper.PageSizeLarge,
		"Direction":   direction,
	}

	maxPriority = 0
	for {
		// autoRetry=false keeps helper.RetryWithPolicy the single retry owner.
		// The scan retries the same domain transient set the create policy
		// retries on CreateRule: a listener still in configuring
		// answers these codes on ListRules too, and failing the scan on the
		// first answer would fail a priority-omitting create that an
		// explicit-priority create would have retried on the same state.
		response, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultReadPolicy().WithExtraRetryable(albRuleTransientRetryable), func() (map[string]interface{}, error) {
			return client.RpcPost("Alb", "2020-06-16", action, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return 0, errs.WrapErrorf(err, errs.DefaultErrorMsg, listenerId, action, errs.AlibabaCloudSdkGoERROR)
		}
		// The response shape is handled like the read path of the same
		// ListRules call (dataSourceRulesRead): a missing TotalCount counts as
		// 0 instead of failing the scan, and only a non-zero TotalCount
		// requires the $.Rules path. A TotalCount that is present but
		// malformed is still a real error.
		resp, getPathErr := jsonpath.Get("$.Rules", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return 0, formatErr
		}
		if totalCount != 0 && getPathErr != nil {
			return 0, errs.WrapErrorf(getPathErr, errs.FailedGetAttributeMsg, listenerId, "$.Rules", response)
		}
		// Rule entries the read path would not consume either — a non-map
		// entry or one without a Priority — are skipped instead of failing the
		// whole scan, so a write and a read see the same degraded-but-working
		// behaviour on the same anomalous response. Skipping can only
		// underestimate the max, and an underestimated priority lands on
		// Conflict.Priority, which re-enters the create's rescan loop as the
		// safety net; a malformed Priority value is still a real error.
		rules, _ := resp.([]interface{})
		for _, rule := range rules {
			object, ok := rule.(map[string]interface{})
			if !ok {
				logs.AddDebug(action, fmt.Sprintf("skip a rule entry that is not a map in the ListRules response of listener %s: %v", listenerId, rule))
				continue
			}
			if object["Priority"] == nil {
				logs.AddDebug(action, fmt.Sprintf("skip a rule without Priority in the ListRules response of listener %s: %v", listenerId, object["RuleId"]))
				continue
			}
			rulePriority, formatErr := convert.FormatInt(object["Priority"])
			if formatErr != nil {
				return 0, formatErr
			}
			if rulePriority > maxPriority {
				maxPriority = rulePriority
			}
		}

		// Stop paging once no free priority is left: further pages cannot
		// lower the maximum again.
		if maxPriority >= 10000 {
			break
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return maxPriority, nil
}

func (s *AlbService) AlbRuleStateRefreshFunc(id, direction string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbRule(id, direction)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["RuleStatus"]) == failState {
				return object, fmt.Sprint(object["RuleStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(object["RuleStatus"])))
			}
		}
		return object, fmt.Sprint(object["RuleStatus"]), nil
	}
}

func (s *AlbService) DescribeAlbHealthCheckTemplate(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	action := "GetHealthCheckTemplateAttribute"

	client := s.client

	request := map[string]interface{}{
		"HealthCheckTemplateId": id,
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.HealthCheckTemplate"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("ALB:HealthCheckTemplate", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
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

func (s *AlbService) DescribeAlbListenerAdditionalCertificateAttachment(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client

	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return object, errs.WrapError(err)
	}

	action := "ListListenerCertificates"
	request := map[string]interface{}{
		"ListenerId": parts[0],
		"MaxResults": helper.PageSizeLarge,
	}
	idExist := false
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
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
		v, err := jsonpath.Get("$.Certificates", response)
		totalCount, formatErr := convert.FormatInt(response["TotalCount"])
		if formatErr != nil {
			return nil, formatErr
		}
		if totalCount != 0 && err != nil {
			return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Certificates", response)
		}
		if val, ok := v.([]interface{}); !ok || len(val) < 1 {
			return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
		}
		for _, v := range v.([]interface{}) {
			if fmt.Sprint(v.(map[string]interface{})["CertificateId"]) == parts[1] {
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
		return object, errs.WrapErrorf(errs.NotFoundErr("ALB", id), errs.NotFoundWithResponse, response)
	}
	return
}

func (s *AlbService) AlbListenerAdditionalCertificateAttachmentStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbListenerAdditionalCertificateAttachment(id)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		for _, failState := range failStates {
			if fmt.Sprint(object["Status"]) == failState {
				return object, fmt.Sprint(object["Status"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(object["Status"])))
			}
		}
		return object, fmt.Sprint(object["Status"]), nil
	}
}

func (s *AlbService) DescribeAlbAscript(id string) (object map[string]interface{}, err error) {
	client := s.client

	request := map[string]interface{}{
		"AScriptIds.1": id,
	}

	var response map[string]interface{}
	action := "ListAScripts"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		resp, err := client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		response = resp
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InternalError"}) {
			return object, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$.AScripts", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.AScripts", response)
	}
	resp := v.([]interface{})
	if len(resp) < 1 {
		return object, errs.WrapErrorf(err, errs.NotFoundMsg, errs.AlibabaCloudSdkGoERROR)
	}

	return resp[0].(map[string]interface{}), nil
}

func (s *AlbService) AlbAscriptStateRefreshFunc(d *schema.ResourceData, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbAscript(d.Id())
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		for _, failState := range failStates {
			if fmt.Sprint(object["AScriptStatus"]) == failState {
				return object, fmt.Sprint(object["AScriptStatus"]), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(object["AScriptStatus"])))
			}
		}
		return object, fmt.Sprint(object["AScriptStatus"]), nil
	}
}

func (s *AlbService) DescribeAlbLoadBalancerCommonBandwidthPackageAttachment(id string) (object map[string]interface{}, err error) {
	client := s.client
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return object, errs.WrapError(err)
	}

	request := map[string]interface{}{
		"LoadBalancerId": parts[0],
	}

	var response map[string]interface{}
	action := "GetLoadBalancerAttribute"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		resp, err := client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		response = resp
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$", response)
	}
	return v.(map[string]interface{}), nil
}

func (s *AlbService) AlbLoadBalancerCommonBandwidthPackageAttachmentStateRefreshFunc(id string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAlbLoadBalancerCommonBandwidthPackageAttachment(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		loadBalancerStatus82 := object["LoadBalancerStatus"]
		for _, failState := range failStates {
			if fmt.Sprint(loadBalancerStatus82) == failState {
				return object, fmt.Sprint(loadBalancerStatus82), errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, fmt.Sprint(loadBalancerStatus82)))
			}
		}
		return object, fmt.Sprint(loadBalancerStatus82), nil
	}
}
