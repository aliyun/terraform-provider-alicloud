package nlb

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/blues/jsonata-go"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Service wraps the Nlb API calls used by the resources and data
// sources of this package.
type Service struct {
	client *tfclient.AliyunClient
}

// NewService is the exported constructor: the client field stays
// unexported, so callers outside the package (including the flat
// layout's acceptance tests) build values with it.
func NewService(client *tfclient.AliyunClient) *Service {
	return &Service{client: client}
}

// DescribeNlbLoadbalancerCommonBandwidthPackageAttachment <<< Encapsulated get interface for Nlb LoadbalancerCommonBandwidthPackageAttachment.

func (s *Service) DescribeNlbLoadbalancerCommonBandwidthPackageAttachment(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	action := "GetLoadBalancerAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["LoadBalancerId"] = parts[0]
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	currentStatus := response["BandwidthPackageId"]
	if currentStatus == "" {
		return object, errs.WrapErrorf(errs.NotFoundErr("LoadbalancerCommonBandwidthPackageAttachment", id), errs.NotFoundMsg, errs.ProviderERROR, fmt.Sprint(response["RequestId"]))
	}

	return response, nil
}

func (s *Service) NlbLoadbalancerCommonBandwidthPackageAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbLoadbalancerCommonBandwidthPackageAttachment(id)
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

// DescribeNlbLoadbalancerCommonBandwidthPackageAttachment >>> Encapsulated.

// DescribeNlbListenerAdditionalCertificateAttachment <<< Encapsulated get interface for Nlb ListenerAdditionalCertificateAttachment.

func (s *Service) DescribeNlbListenerAdditionalCertificateAttachment(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	action := "ListListenerCertificates"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ListenerId"] = parts[0]
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)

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

	v, err := jsonpath.Get("$.Certificates[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Certificates[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ListenerAdditionalCertificateAttachment", id), errs.NotFoundMsg, response)
	}

	result, _ := v.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})
		if fmt.Sprint(item["CertificateId"]) != parts[1] {
			continue
		}
		return item, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("ListenerAdditionalCertificateAttachment", id), errs.NotFoundMsg, response)
}

func (s *Service) NlbListenerAdditionalCertificateAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbListenerAdditionalCertificateAttachment(id)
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

func (s *Service) DescribeAsyncNlbListenerAdditionalCertificateAttachmentStateRefreshFunc(d *schema.ResourceData, res map[string]interface{}, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAsyncGetJobStatus(d, res)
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

// DescribeNlbListenerAdditionalCertificateAttachment >>> Encapsulated.
// DescribeNlbLoadBalancerSecurityGroupAttachment <<< Encapsulated get interface for Nlb LoadBalancerSecurityGroupAttachment.

func (s *Service) DescribeNlbLoadBalancerSecurityGroupAttachment(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	action := "GetLoadBalancerAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["LoadBalancerId"] = parts[0]
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	result, _ := response["SecurityGroupIds"].([]interface{})
	for _, v := range result {
		if v != parts[1] {
			continue
		}
		return response, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("LoadBalancerSecurityGroupAttachment", id), errs.NotFoundMsg, response)
}

func (s *Service) NlbLoadBalancerSecurityGroupAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbLoadBalancerSecurityGroupAttachment(id)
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

func (s *Service) DescribeAsyncNlbLoadBalancerSecurityGroupAttachmentStateRefreshFunc(d *schema.ResourceData, res map[string]interface{}, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAsyncGetJobStatus(d, res)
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

// DescribeNlbLoadBalancerSecurityGroupAttachment >>> Encapsulated.
// DescribeNlbSecurityPolicy <<< Encapsulated get interface for Nlb SecurityPolicy.

func (s *Service) DescribeNlbSecurityPolicy(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "ListSecurityPolicy"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["SecurityPolicyIds.1"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)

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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.SecurityPolicies[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.SecurityPolicies[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("SecurityPolicy", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *Service) NlbSecurityPolicyStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbSecurityPolicy(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}

		v, err := jsonpath.Get(field, object)
		currentStatus := fmt.Sprint(v)
		if field == "$.Ciphers" {
			e := jsonata.MustCompile("$split($.Ciphers, \",\")")
			v, _ = e.Eval(object)
			currentStatus = fmt.Sprint(v)
		}
		if field == "$.TlsVersion" {
			e := jsonata.MustCompile("$split($.TlsVersion, \",\")")
			v, _ = e.Eval(object)
			currentStatus = fmt.Sprint(v)
		}

		for _, failState := range failStates {
			if currentStatus == failState {
				return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
			}
		}
		return object, currentStatus, nil
	}
}

// DescribeNlbSecurityPolicy >>> Encapsulated.

// SetResourceTags <<< Encapsulated tag function for Nlb.
func (s *Service) SetResourceTags(d *schema.ResourceData, resourceType string) error {
	return s.setResourceTags(context.Background(), d, resourceType, false)
}

func (s *Service) SetResourceTagsWithContext(ctx context.Context, d *schema.ResourceData, resourceType string) error {
	return s.setResourceTags(ctx, d, resourceType, true)
}

func (s *Service) setResourceTags(ctx context.Context, d *schema.ResourceData, resourceType string, useOperationContext bool) error {
	if d.HasChange("tags") {
		var action string
		var err error
		client := s.client
		var request map[string]interface{}
		var response map[string]interface{}
		query := make(map[string]interface{})
		write := func(action string, query, request map[string]interface{}) error {
			if useOperationContext {
				deadline, _ := ctx.Deadline()
				response, err = retryNlbListenerWriteAndJoin(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func(callCtx context.Context) (map[string]interface{}, error) {
					if err := callCtx.Err(); err != nil {
						return nil, err
					}
					return client.RpcPostWithContext(callCtx, "Nlb", "2022-04-30", action, query, request)
				})
				return err
			}
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError { // retry-guard:ignore preserved legacy path for existing non-Listener callers
				response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true) // retry-guard:ignore preserved legacy transport for existing non-Listener callers
				if err != nil {
					if helper.NeedRetry(err) { // retry-guard:ignore preserved legacy predicate for existing non-Listener callers
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			return err
		}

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
			request["ClientToken"] = helper.BuildClientToken(action)
			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}

			request["ResourceType"] = resourceType
			err = write(action, query, request)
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
			request["ClientToken"] = helper.BuildClientToken(action)
			count := 1
			for key, value := range added {
				request[fmt.Sprintf("Tag.%d.Key", count)] = key
				request[fmt.Sprintf("Tag.%d.Value", count)] = value
				count++
			}

			request["ResourceType"] = resourceType
			err = write(action, query, request)
			logs.AddDebug(action, response, request)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

		}
	}

	return nil
}

// SetResourceTags >>> tag function encapsulated.

// DescribeNlbServerGroup <<< Encapsulated get interface for Nlb ServerGroup.

func (s *Service) DescribeNlbServerGroup(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ServerGroupIds.1"] = id
	request["RegionId"] = client.RegionId
	action := "ListServerGroups"

	// SystemBusy is a 400-family transient NLB code the generic retry
	// classes do not cover, so it is retried as a custom code on top of
	// the read policy: the server-group state refreshes poll this read
	// and would otherwise abort on it.
	response, err = helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.DefaultReadPolicy().WithExtraCodes("SystemBusy"), func() (map[string]interface{}, error) {
		return client.RpcPost("Nlb", "2022-04-30", action, query, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.ServerGroups[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.ServerGroups[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ServerGroup", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *Service) NlbServerGroupStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbServerGroup(id)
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

func (s *Service) DescribeAsyncNlbServerGroupStateRefreshFunc(d *schema.ResourceData, res map[string]interface{}, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAsyncGetJobStatus(d, res)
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

// DescribeNlbServerGroupServers lists all backend servers of a server group
// with NextToken pagination. MaxResults is pinned to the API maximum of 100
// (the API default is only 20). The API keeps returning a non-empty
// NextToken when the total is an exact multiple of MaxResults (issue
// 55967769), so the loop terminates on an empty Servers page instead of on
// the NextToken value. A repeated NextToken is also treated as the end so a
// server-side pagination loop cannot spin this read forever. An empty page
// or a terminal NextToken only ends the loop when it is consistent with the
// TotalCount of the response (nlbServerGroupServersTruncatedError): a
// mid-pagination error response whose Servers array is missing or malformed
// must fail the read instead of silently returning a truncated list, which
// a refresh would then write into the state and a plan would treat as the
// backends being removed. A response that carries no TotalCount cannot be
// cross-checked this way and keeps the plain termination, because the
// issue-55967769 tail page of an exact-multiple total is also an empty page.
// Each entry is returned as the raw API map so callers get a fixed contract
// instead of re-asserting the element type.
func (s *Service) DescribeNlbServerGroupServers(id string) (objects []map[string]interface{}, err error) {
	client := s.client
	action := "ListServerGroupServers"
	request := make(map[string]interface{})
	query := make(map[string]interface{})
	request["ServerGroupId"] = id
	request["MaxResults"] = 100
	query["RegionId"] = client.RegionId

	// The read retries the same transient server-group codes as the
	// servers write calls: a reconfiguring or throttled ListServerGroupServers
	// response must not fail the refresh of an otherwise healthy group.
	policy := helper.DefaultReadPolicy().WithExtraCodes(nlbServerGroupRetryableCodes...)
	lastToken := ""
	for {
		response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, policy, func() (map[string]interface{}, error) {
			return client.RpcPost("Nlb", "2022-04-30", action, query, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return objects, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}

		// A Servers value that is neither an array nor null is never a
		// valid page: treating it as the end of the pagination would
		// silently truncate the list.
		if raw, present := response["Servers"]; present && raw != nil {
			if _, isArray := raw.([]interface{}); !isArray {
				return objects, errs.WrapErrorf(fmt.Errorf("malformed Servers in %s response, expect an array, got %T", action, raw), "malformed Servers in %s response for server group %s", action, id)
			}
		}
		serverList, _ := response["Servers"].([]interface{})
		if len(serverList) == 0 {
			// An empty page is the issue-55967769 end of an exact-multiple
			// total, or a normal group without backends — unless the
			// response itself says more entries exist.
			if err := nlbServerGroupServersTruncatedError(action, id, response, len(objects)); err != nil {
				return objects, err
			}
			break
		}
		for _, raw := range serverList {
			server, ok := raw.(map[string]interface{})
			if !ok {
				return objects, errs.WrapErrorf(fmt.Errorf("malformed backend server entry in %s response", action), "malformed backend server entry in %s response for server group %s", action, id)
			}
			objects = append(objects, server)
		}

		nextToken := ""
		if v, ok := response["NextToken"]; ok && v != nil {
			nextToken = fmt.Sprint(v)
		}
		if nextToken == "" || nextToken == lastToken {
			if err := nlbServerGroupServersTruncatedError(action, id, response, len(objects)); err != nil {
				return objects, err
			}
			break
		}
		request["NextToken"] = nextToken
		lastToken = nextToken
	}
	return objects, nil
}

// nlbServerGroupServersTotalCount reads the TotalCount of a
// ListServerGroupServers response; ok is false when the response carries
// no usable count, in which case the collected size cannot be
// cross-checked against it. The Tea/RPC decoding path configures
// decoder.UseNumber, so a numeric TotalCount arrives as json.Number
// rather than float64.
func nlbServerGroupServersTotalCount(response map[string]interface{}) (count int, ok bool) {
	switch v := response["TotalCount"].(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return int(i), true
		}
		return 0, false
	}
	return 0, false
}

// nlbServerGroupServersTruncatedError reports an inconsistency between the
// entries collected so far and the TotalCount of the response that ended
// the pagination: a terminating page of a list whose declared total exceeds
// the collected size means entries were dropped mid-pagination, and a
// silent truncation would be read as the backends being removed. A response
// without a usable TotalCount ends the pagination unchecked.
func nlbServerGroupServersTruncatedError(action, id string, response map[string]interface{}, collected int) error {
	if total, ok := nlbServerGroupServersTotalCount(response); ok && collected < total {
		return errs.WrapErrorf(fmt.Errorf("truncated %s response, got %d servers of %d", action, collected, total), "truncated %s response for server group %s", action, id)
	}
	return nil
}

// DescribeNlbServerGroup >>> Encapsulated.

// DescribeNlbServerGroupServerAttachment <<< Encapsulated get interface for Nlb ServerGroupServerAttachment.

func (s *Service) DescribeNlbServerGroupServerAttachment(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, "_")
	if len(parts) != 5 {
		objectRaw, _err := GetNlbServerGroupServerAttachment(client, id)
		return objectRaw, _err
	}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ServerGroupId"] = parts[0]
	request["ServerIds.1"] = parts[1]
	if parts[2] != "" {
		request["ServerIps.1"] = parts[2]
	}
	request["RegionId"] = client.RegionId
	action := "ListServerGroupServers"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)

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

	v, err := jsonpath.Get("$.Servers[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Servers[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ServerGroupServerAttachment", id), errs.NotFoundMsg, response)
	}

	result, _ := v.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})
		if fmt.Sprint(item["Port"]) != parts[4] {
			continue
		}
		if fmt.Sprint(item["ServerType"]) != parts[3] {
			continue
		}
		return item, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("ServerGroupServerAttachment", id), errs.NotFoundMsg, response)
}

func (s *Service) NlbServerGroupServerAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbServerGroupServerAttachment(id)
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

// DescribeNlbServerGroupServerAttachment >>> Encapsulated.

// DescribeNlbListener <<< Encapsulated get interface for Nlb Listener.

func (s *Service) DescribeNlbListener(id string) (object map[string]interface{}, err error) {
	return s.DescribeNlbListenerWithContext(context.Background(), id)
}

func nlbListenerReadAttemptRequest(base map[string]interface{}) map[string]interface{} {
	request := make(map[string]interface{}, len(base)+1)
	for key, value := range base {
		request[key] = value
	}
	return request
}

func (s *Service) DescribeNlbListenerWithContext(ctx context.Context, id string) (object map[string]interface{}, err error) {
	client := s.client
	request := map[string]interface{}{
		"ListenerId":  id,
		"RegionId":    client.RegionId,
		"ClientToken": helper.BuildClientToken("GetListenerAttribute"),
	}
	query := make(map[string]interface{})
	action := "GetListenerAttribute"
	timeout := time.Minute
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}
	response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(timeout), helper.DefaultReadPolicy().WithExtraCodes("SystemBusy"), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		attemptRequest := nlbListenerReadAttemptRequest(request)
		attemptRequest["ClientToken"] = helper.BuildClientToken(action)
		return client.RpcPostWithContext(ctx, "Nlb", "2022-04-30", action, query, attemptRequest)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.listener"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Listener", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

func (s *Service) NlbListenerStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.NlbListenerStateRefreshFuncWithContext(context.Background(), id, field, failStates)
}

func (s *Service) NlbListenerStateRefreshFuncWithContext(ctx context.Context, id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbListenerWithContext(ctx, id)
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

func (s *Service) DescribeAsyncNlbListenerStateRefreshFunc(d *schema.ResourceData, res map[string]interface{}, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAsyncGetJobStatus(d, res)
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

// DescribeNlbListener >>> Encapsulated.

// DescribeNlbLoadBalancer <<< Encapsulated get interface for Nlb LoadBalancer.

func (s *Service) DescribeNlbLoadBalancer(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["LoadBalancerId"] = id
	request["RegionId"] = client.RegionId
	action := "GetLoadBalancerAttribute"
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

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
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.loadBalancer"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("LoadBalancer", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

func (s *Service) NlbLoadBalancerStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbLoadBalancer(id)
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

func (s *Service) DescribeAsyncNlbLoadBalancerStateRefreshFunc(d *schema.ResourceData, res map[string]interface{}, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAsyncGetJobStatus(d, res)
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

// DescribeNlbLoadBalancer >>> Encapsulated.

// DescribeAsyncGetJobStatus <<< Encapsulated for Nlb.
func (s *Service) DescribeAsyncGetJobStatus(d *schema.ResourceData, res map[string]interface{}) (object map[string]interface{}, err error) {
	client := s.client
	id := d.Id()
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["JobId"], err = jsonpath.Get("$.JobId", res)

	action := "GetJobStatus"
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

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

	return response, nil
}

func (s *Service) DescribeAsyncGetJobStatusWithContext(ctx context.Context, timeout time.Duration, res map[string]interface{}) (map[string]interface{}, error) {
	jobId, err := jsonpath.Get("$.JobId", res)
	if err != nil || jobId == nil || fmt.Sprint(jobId) == "" {
		return nil, errs.WrapError(fmt.Errorf("GetJobStatus requires a non-empty JobId"))
	}
	request := map[string]interface{}{
		"ClientToken": helper.BuildClientToken("GetJobStatus"),
		"JobId":       jobId,
	}
	response, err := helper.RetryWithPolicy(ctx, s.client.GetRetryTimeout(timeout), helper.DefaultReadPolicy().WithExtraCodes("SystemBusy"), func() (map[string]interface{}, error) {
		return s.client.RpcPostWithContext(ctx, "Nlb", "2022-04-30", "GetJobStatus", nil, request)
	})
	logs.AddDebug("GetJobStatus", response, request)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return response, ctxErr
		}
		return response, errs.WrapErrorf(err, errs.DefaultErrorMsg, jobId, "GetJobStatus", errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

func (s *Service) NlbListenerJobStatusRefreshFunc(ctx context.Context, timeout time.Duration, res map[string]interface{}) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeAsyncGetJobStatusWithContext(ctx, timeout, res)
		if err != nil {
			return object, "", err
		}
		status, err := jsonpath.Get("$.Status", object)
		if err != nil {
			return object, "", err
		}
		currentStatus := fmt.Sprint(status)
		if currentStatus == "Failed" {
			return object, currentStatus, errs.WrapError(errs.Error(errs.FailedToReachTargetStatus, currentStatus))
		}
		return object, currentStatus, nil
	}
}

// DescribeAsyncGetJobStatus >>> Encapsulated.

// DescribeNlbLoadBalancerZoneShiftedAttachment <<< Encapsulated get interface for Nlb LoadBalancerZoneShiftedAttachment.

func (s *Service) DescribeNlbLoadBalancerZoneShiftedAttachment(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 3, len(parts)))
	}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["LoadBalancerIds.1"] = parts[0]
	request["ZoneId"] = parts[1]
	request["RegionId"] = client.RegionId
	action := "ListLoadBalancers"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)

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

	v, err := jsonpath.Get("$.LoadBalancers[*].ZoneMappings[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.LoadBalancers[*].ZoneMappings[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("LoadBalancerZoneShiftedAttachment", id), errs.NotFoundMsg, response)
	}

	result, _ := v.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})
		if fmt.Sprint(item["VSwitchId"]) != parts[2] {
			continue
		}
		return item, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("LoadBalancerZoneShiftedAttachment", id), errs.NotFoundMsg, response)
}

func (s *Service) NlbLoadBalancerZoneShiftedAttachmentStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeNlbLoadBalancerZoneShiftedAttachment(id)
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

// DescribeNlbLoadBalancerZoneShiftedAttachment >>> Encapsulated.
// DescribeNlbHdMonitorRegionConfig <<< Encapsulated get interface for Nlb HdMonitorRegionConfig.

func (s *Service) DescribeNlbHdMonitorRegionConfig(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["RegionId"] = id
	request["RegionId"] = client.RegionId
	action := "DescribeHdMonitorRegionConfig"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Nlb", "2022-04-30", action, query, request, true)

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

	currentStatus := response["LogProject"]
	if fmt.Sprint(currentStatus) == "" {
		return object, errs.WrapErrorf(errs.NotFoundErr("HdMonitorRegionConfig", id), errs.NotFoundMsg, response)
	}

	return response, nil
}

func (s *Service) NlbHdMonitorRegionConfigStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.NlbHdMonitorRegionConfigStateRefreshFuncWithApi(id, field, failStates, s.DescribeNlbHdMonitorRegionConfig)
}

func (s *Service) NlbHdMonitorRegionConfigStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeNlbHdMonitorRegionConfig >>> Encapsulated.
