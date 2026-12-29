package privatelink

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type PrivateLinkServiceV2 struct {
	client *tfclient.AliyunClient
}

// NewPrivateLinkServiceV2 is the exported constructor: the client field stays
// unexported, so callers outside the package (including the acceptance tests)
// build values with it.
func NewPrivateLinkServiceV2(client *tfclient.AliyunClient) *PrivateLinkServiceV2 {
	return &PrivateLinkServiceV2{client: client}
}

// DescribePrivateLinkVpcEndpointService <<< Encapsulated get interface for PrivateLink VpcEndpointService.

func (s *PrivateLinkServiceV2) DescribePrivateLinkVpcEndpointService(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ServiceId"] = id
	request["RegionId"] = client.RegionId
	action := "GetVpcEndpointServiceAttribute"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"EndpointServiceNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointService", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

// ListPrivateLinkVpcEndpointServiceResources lists all service resources attached to a VpcEndpointService, following pagination.
func (s *PrivateLinkServiceV2) ListPrivateLinkVpcEndpointServiceResources(serviceId string) (resources []interface{}, err error) {
	client := s.client
	action := "ListVpcEndpointServiceResources"
	resources = make([]interface{}, 0)
	nextToken := ""
	// One deadline for the whole traversal: giving every page its own retry
	// budget would let a throttled multi-page lookup run for pages × budget.
	deadline := time.Now().Add(5 * time.Minute)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return resources, errs.WrapErrorf(fmt.Errorf("ListVpcEndpointServiceResources for %s exceeded the pagination deadline", serviceId), errs.DefaultErrorMsg, serviceId, action, errs.AlibabaCloudSdkGoERROR)
		}
		request := map[string]interface{}{
			"ServiceId":  serviceId,
			"RegionId":   client.RegionId,
			"MaxResults": helper.PageSizeLarge,
		}
		if nextToken != "" {
			request["NextToken"] = nextToken
		}
		var response map[string]interface{}
		pageTimeout := remaining
		if pageTimeout > time.Minute {
			pageTimeout = time.Minute
		}
		response, err = helper.RetryWithPolicy(context.Background(), pageTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Privatelink", "2020-04-15", action, nil, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"EndpointServiceNotFound"}) {
				return resources, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointService", serviceId), errs.NotFoundMsg, response)
			}
			return resources, errs.WrapErrorf(err, errs.DefaultErrorMsg, serviceId, action, errs.AlibabaCloudSdkGoERROR)
		}

		// Surface a genuine jsonpath/SDK failure instead of silently returning an
		// empty list (which would make Terraform think attached resources were
		// removed and trigger detach/attach churn). A missing or null Resources
		// key means the service has no attachments and is not an error.
		if raw, ok := response["Resources"]; ok && raw != nil {
			v, err := jsonpath.Get("$.Resources[*]", response)
			if err != nil {
				return resources, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, serviceId, "$.Resources[*]", response)
			}
			if v != nil {
				resources = append(resources, v.([]interface{})...)
			}
		}

		token := ""
		if v := response["NextToken"]; v != nil {
			token = fmt.Sprint(v)
		}
		if token == "" {
			break
		}
		// A stuck cursor means the traversal did not finish; reporting an error
		// keeps the caller from treating unread pages as "no match".
		if token == nextToken {
			return resources, errs.WrapErrorf(fmt.Errorf("ListVpcEndpointServiceResources returned a repeated NextToken %q for %s", token, serviceId), errs.DefaultErrorMsg, serviceId, action, errs.AlibabaCloudSdkGoERROR)
		}
		nextToken = token
	}

	return resources, nil
}

func (s *PrivateLinkServiceV2) DescribeVpcEndpointServiceListTagResources(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId.1"] = id
	request["RegionId"] = client.RegionId
	request["ResourceType"] = "VpcEndpointService"
	action := "ListTagResources"
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}

func (s *PrivateLinkServiceV2) PrivateLinkVpcEndpointServiceStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribePrivateLinkVpcEndpointService(id)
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

// DescribePrivateLinkVpcEndpointService >>> Encapsulated.

// SetResourceTags <<< Encapsulated tag function for PrivateLink.
func (s *PrivateLinkServiceV2) SetResourceTags(d *schema.ResourceData, resourceType string) error {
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
			request["ClientToken"] = helper.BuildClientToken(action)
			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}

			if v, ok := d.GetOkExists("dry_run"); ok {
				request["DryRun"] = v
			}
			request["ResourceType"] = resourceType
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)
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
			request["ClientToken"] = helper.BuildClientToken(action)
			count := 1
			for key, value := range added {
				request[fmt.Sprintf("Tag.%d.Key", count)] = key
				request[fmt.Sprintf("Tag.%d.Value", count)] = value
				count++
			}

			if v, ok := d.GetOkExists("dry_run"); ok {
				request["DryRun"] = v
			}
			request["ResourceType"] = resourceType
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)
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

// DescribePrivateLinkVpcEndpointServiceUser <<< Encapsulated get interface for PrivateLink VpcEndpointServiceUser.

func (s *PrivateLinkServiceV2) DescribePrivateLinkVpcEndpointServiceUser(id string) (object map[string]interface{}, err error) {
	// The id is <service_id>:<user_id> or <service_id>:<user_id>:<user_arn>;
	// the middle segment is empty for pure ARN entries such as "*".
	parts := strings.SplitN(id, ":", 3)
	if len(parts) < 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length >= %d, got %d", id, 2, len(parts)))
		return object, err
	}
	serviceId, userId, userArn := parts[0], parts[1], ""
	if len(parts) == 3 {
		userArn = parts[2]
	}
	if userId == "" && userArn == "" {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected a user_id or user_arn segment", id))
		return object, err
	}
	if userId != "" {
		object, err = s.listVpcEndpointServiceUserByUserId(id, serviceId, userId)
		if err == nil || userArn == "" || !errs.NotFoundError(err) {
			return object, err
		}
		// Account-level ARNs are normalized to UserId entries, but pure ARN
		// entries (e.g. "*") only exist in the UserARNs view: fall back to it
		// before reporting NotFound.
	}
	return s.listVpcEndpointServiceUserByUserARN(id, serviceId, userArn)
}

func (s *PrivateLinkServiceV2) listVpcEndpointServiceUserByUserId(id, serviceId, userId string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "ListVpcEndpointServiceUsers"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["ServiceId"] = serviceId
	// The request UserId may carry leading zeros (a legacy or hand-written
	// resource id); the service and the Users view entries spell it in
	// canonical decimal, so the query and the per-entry comparison both use
	// the canonical form. A non-numeric request never matches and stays
	// NotFound, the same as before.
	queryUserId := userId
	if uid, ok := privateLinkEndpointServiceUserUid(userId); ok {
		queryUserId = strconv.FormatInt(uid, 10)
	}
	query["UserId"] = queryUserId
	query["UserListType"] = "Users"
	query["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"EndpointServiceNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointServiceUser", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	rawUsers, exists := response["Users"]
	if !exists {
		return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointServiceUser", id), errs.NotFoundMsg, response)
	}
	users, ok := rawUsers.([]interface{})
	if !ok {
		return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned Users as %T, want an array", rawUsers))
	}
	for _, raw := range users {
		item, ok := raw.(map[string]interface{})
		if !ok {
			return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned a Users entry as %T, want an object", raw))
		}
		value, exists := item["UserId"]
		if !exists || value == nil {
			return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned a Users entry without UserId"))
		}
		currentId, ok := privateLinkEndpointServiceUserUid(value)
		if !ok {
			return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned an invalid UserId %v", value))
		}
		if strconv.FormatInt(currentId, 10) == queryUserId {
			return item, nil
		}
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointServiceUser", id), errs.NotFoundMsg, response)
}

func (s *PrivateLinkServiceV2) listVpcEndpointServiceUserByUserARN(id, serviceId, userArn string) (object map[string]interface{}, err error) {
	client := s.client
	var response map[string]interface{}
	action := "ListVpcEndpointServiceUsers"
	request := make(map[string]interface{})
	// A requested user_arn the normalizer cannot interpret (the raw third
	// segment of a legacy id) is queried as-is, the same fallback the remove
	// request uses; the service and the per-entry comparison decide whether
	// the entry exists, instead of the provider failing the refresh locally.
	normalizedArn := userArn
	if n, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(userArn); normalizeErr == nil {
		normalizedArn = n
	}
	query := map[string]interface{}{
		"ServiceId":    serviceId,
		"RegionId":     client.RegionId,
		"UserListType": "UserARNs",
		"UserARN":      normalizedArn,
		"MaxResults":   helper.PageSizeLarge,
	}
	seenTokens := map[string]bool{}

	for {
		response, err = helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.DefaultReadPolicy(),
			func() (map[string]interface{}, error) {
				return client.RpcPost("Privatelink", "2020-04-15", action, query, request, false)
			})
		logs.AddDebug(action, response, request)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"EndpointServiceNotFound"}) {
				return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointServiceUser", id), errs.NotFoundMsg, response)
			}
			return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}

		rawArns, exists := response["UserARNs"]
		if !exists {
			return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointServiceUser", id), errs.NotFoundMsg, response)
		}
		arns, ok := rawArns.([]interface{})
		if !ok {
			return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned UserARNs as %T, want an array", rawArns))
		}
		for _, raw := range arns {
			item, ok := raw.(map[string]interface{})
			if !ok {
				return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned a UserARNs entry as %T, want an object", raw))
			}
			value, exists := item["UserARN"]
			if !exists || value == nil {
				return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned a UserARNs entry without UserARN"))
			}
			valueArn, ok := value.(string)
			if !ok {
				return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned UserARN as %T, want a string", value))
			}
			currentArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(valueArn)
			if normalizeErr != nil {
				// An ARN-shaped value the normalizer rejects (a grammar the
				// provider does not know yet) still matches the target
				// verbatim; only values without the acs: prefix are treated
				// as malformed and fail the page.
				if !strings.HasPrefix(valueArn, "acs:") {
					return object, errs.WrapError(normalizeErr)
				}
				if valueArn == normalizedArn {
					return item, nil
				}
				continue
			}
			if currentArn == normalizedArn {
				return item, nil
			}
		}
		nextTokenRaw, exists := response["NextToken"]
		if !exists || nextTokenRaw == nil || nextTokenRaw == "" {
			break
		}
		nextToken, ok := nextTokenRaw.(string)
		if !ok {
			return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned NextToken as %T, want a string", nextTokenRaw))
		}
		if seenTokens[nextToken] {
			return object, errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned repeated NextToken %q", nextToken))
		}
		seenTokens[nextToken] = true
		query["NextToken"] = nextToken
	}

	return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointServiceUser", id), errs.NotFoundWithResponse, response)
}

func (s *PrivateLinkServiceV2) PrivateLinkVpcEndpointServiceUserStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribePrivateLinkVpcEndpointServiceUser(id)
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

// DescribePrivateLinkVpcEndpointServiceUser >>> Encapsulated.

// DescribePrivateLinkVpcEndpointServiceResource <<< Encapsulated get interface for PrivateLink VpcEndpointServiceResource.

func (s *PrivateLinkServiceV2) DescribePrivateLinkVpcEndpointServiceResource(id string) (object map[string]interface{}, err error) {
	parts := strings.Split(id, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return object, errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d or %d, got %d", id, 2, 3, len(parts)))
	}

	resources, err := s.ListPrivateLinkVpcEndpointServiceResources(parts[0])
	if err != nil {
		return object, err
	}

	for _, v := range resources {
		item, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		if fmt.Sprint(item["ResourceId"]) != parts[1] {
			continue
		}
		if len(parts) == 3 && fmt.Sprint(item["ZoneId"]) != parts[2] {
			continue
		}
		return item, nil
	}

	return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointServiceResource", id), errs.NotFoundMsg, id)
}

func (s *PrivateLinkServiceV2) PrivateLinkVpcEndpointServiceResourceStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribePrivateLinkVpcEndpointServiceResource(id)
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

// DescribePrivateLinkVpcEndpointServiceResource >>> Encapsulated.

// DescribePrivateLinkVpcEndpointZone <<< Encapsulated get interface for PrivateLink VpcEndpointZone.

func (s *PrivateLinkServiceV2) DescribePrivateLinkVpcEndpointZone(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	action := "ListVpcEndpointZones"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["EndpointId"] = parts[0]
	query["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"EndpointNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointZone", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Zones[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointZone", id), errs.NotFoundMsg, response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointZone", id), errs.NotFoundMsg, response)
	}

	result, _ := v.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})
		if fmt.Sprint(item["ZoneId"]) != parts[1] {
			continue
		}
		return item, nil
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointZone", id), errs.NotFoundMsg, response)
}

func (s *PrivateLinkServiceV2) PrivateLinkVpcEndpointZoneStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribePrivateLinkVpcEndpointZone(id)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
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

// DescribePrivateLinkVpcEndpointZone >>> Encapsulated.

// DescribePrivateLinkVpcEndpointConnection <<< Encapsulated get interface for PrivateLink VpcEndpointConnection.

func (s *PrivateLinkServiceV2) DescribePrivateLinkVpcEndpointConnection(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		err = errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	action := "ListVpcEndpointConnections"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["EndpointId"] = parts[1]
	request["ServiceId"] = parts[0]
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)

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

	v, err := jsonpath.Get("$.Connections[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Connections[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointConnection", id), errs.NotFoundMsg, response)
	}

	currentStatus := v.([]interface{})[0].(map[string]interface{})["ConnectionStatus"]
	if currentStatus == "" {
		return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpointConnection", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *PrivateLinkServiceV2) PrivateLinkVpcEndpointConnectionStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribePrivateLinkVpcEndpointConnection(id)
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

// DescribePrivateLinkVpcEndpointConnection >>> Encapsulated.

// DescribePrivateLinkVpcEndpoint <<< Encapsulated get interface for PrivateLink VpcEndpoint.

func (s *PrivateLinkServiceV2) DescribePrivateLinkVpcEndpoint(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "GetVpcEndpointAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["EndpointId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"EndpointNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpoint", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}
func (s *PrivateLinkServiceV2) DescribeVpcEndpointListTagResources(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "ListTagResources"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId.1"] = id
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	request["ResourceType"] = "VpcEndpoint"
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)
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
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	return response, nil
}
func (s *PrivateLinkServiceV2) DescribeVpcEndpointListVpcEndpointSecurityGroups(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	action := "ListVpcEndpointSecurityGroups"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["EndpointId"] = id
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"EndpointNotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("VpcEndpoint", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.SecurityGroups[*]", response)
	}

	return v.(map[string]interface{}), nil
}

func (s *PrivateLinkServiceV2) PrivateLinkVpcEndpointStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribePrivateLinkVpcEndpoint(id)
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

// DescribePrivateLinkVpcEndpoint >>> Encapsulated.
