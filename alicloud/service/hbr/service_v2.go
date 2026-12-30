package hbr

import (
	"context"
	"fmt"
	"strconv"
	"strings"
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

type HbrServiceV2 struct {
	client *tfclient.AliyunClient
}

// DescribeHbrPolicy <<< Encapsulated get interface for Hbr Policy.

func (s *HbrServiceV2) DescribeHbrPolicy(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PolicyId"] = id

	action := "DescribePoliciesV2"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)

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

	v, err := jsonpath.Get("$.Policies[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Policies[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Policy", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *HbrServiceV2) HbrPolicyStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.HbrPolicyStateRefreshFuncWithApi(id, field, failStates, s.DescribeHbrPolicy)
}

func (s *HbrServiceV2) HbrPolicyStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeHbrPolicy >>> Encapsulated.

// DescribeHbrPolicyBinding <<< Encapsulated get interface for Hbr PolicyBinding.

func (s *HbrServiceV2) DescribeHbrPolicyBinding(id string) (object map[string]interface{}, err error) {
	return s.DescribeHbrPolicyBindingWithContext(context.Background(), id, s.client.GetRetryTimeout(1*time.Minute))
}

// DescribeHbrPolicyBindingWithContext reads a policy binding within a single
// read budget shared across every result page and bound to ctx cancellation.
func (s *HbrServiceV2) DescribeHbrPolicyBindingWithContext(ctx context.Context, id string, timeout time.Duration) (object map[string]interface{}, err error) {
	client := s.client
	policyId, sourceType, dataSourceId, parseErr := parsePolicyBindingId(id)
	if parseErr != nil {
		return nil, errs.WrapError(parseErr)
	}
	readCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := readCtx.Deadline()

	request := make(map[string]interface{})
	query := make(map[string]interface{})
	request["PolicyId"] = policyId
	request["SourceType"] = sourceType
	request["MaxResults"] = helper.PageSizeLarge

	action := "DescribePolicyBindings"
	var response map[string]interface{}
	for {
		var callErr error
		response, callErr = helper.RetryWithPolicy(readCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if ctxErr := readCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPostWithContextUseNumber(readCtx, "hbr", "2017-09-08", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if callErr != nil {
			return object, errs.WrapErrorf(callErr, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}

		v, jerr := jsonpath.Get("$.PolicyBindings[*]", response)
		if jerr != nil {
			return object, errs.WrapErrorf(jerr, errs.FailedGetAttributeMsg, id, "$.PolicyBindings[*]", response)
		}

		if len(v.([]interface{})) == 0 {
			return object, errs.WrapErrorf(errs.NotFoundErr("PolicyBinding", id), errs.NotFoundMsg, response)
		}

		result, _ := v.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			if fmt.Sprint(item["DataSourceId"]) != dataSourceId {
				continue
			}
			if fmt.Sprint(item["PolicyId"]) != policyId {
				continue
			}
			if fmt.Sprint(item["SourceType"]) != sourceType {
				continue
			}
			return item, nil
		}

		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("PolicyBinding", id), errs.NotFoundMsg, response)
}

func (s *HbrServiceV2) HbrPolicyBindingStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return s.HbrPolicyBindingStateRefreshFuncWithApi(id, field, failStates, s.DescribeHbrPolicyBinding)
}

func (s *HbrServiceV2) HbrPolicyBindingStateRefreshFuncWithApi(id string, field string, failStates []string, call func(id string) (map[string]interface{}, error)) retry.StateRefreshFunc {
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

// DescribeHbrPolicyBinding >>> Encapsulated.
// DescribeHbrCrossAccount <<< Encapsulated get interface for Hbr CrossAccount.

func hbrCrossAccountUserId(value interface{}) string {
	if text, ok := value.(string); ok {
		return text
	}
	if number, err := convert.FormatInt(value); err == nil {
		return fmt.Sprint(number)
	}
	return fmt.Sprint(value)
}

func (s *HbrServiceV2) DescribeHbrCrossAccount(id string) (object map[string]interface{}, err error) {
	client := s.client
	var response map[string]interface{}
	parts := strings.Split(id, ":")
	if len(parts) != 2 {
		return nil, errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	action := "DescribeCrossAccounts"
	request := map[string]interface{}{
		"PageNumber": 1,
		"PageSize":   99,
	}
	query := make(map[string]interface{})
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()
	deadline, _ := ctx.Deadline()
	fetched := 0

	for {
		response, err = helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContextUseNumber(ctx, "hbr", "2017-09-08", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}

		v, err := jsonpath.Get("$.CrossAccounts.CrossAccount[*]", response)
		if err != nil {
			return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.CrossAccounts.CrossAccount[*]", response)
		}

		result, ok := v.([]interface{})
		if !ok {
			return object, errs.WrapError(fmt.Errorf("invalid CrossAccount list response for %s", id))
		}
		for _, raw := range result {
			item, ok := raw.(map[string]interface{})
			if !ok {
				return object, errs.WrapError(fmt.Errorf("invalid CrossAccount list element for %s: %T", id, raw))
			}
			if hbrCrossAccountUserId(item["CrossAccountUserId"]) != parts[0] {
				continue
			}
			if parts[1] != "" {
				if fmt.Sprint(item["CrossAccountRoleName"]) != parts[1] {
					continue
				}
			} else if fmt.Sprint(item["CrossAccountType"]) != "CROSS_ACCOUNT_BY_RD" {
				continue
			}
			return item, nil
		}

		pageNumber := request["PageNumber"].(int)
		totalCount, err := strconv.Atoi(fmt.Sprint(response["TotalCount"]))
		if err != nil {
			return object, errs.WrapError(fmt.Errorf("invalid TotalCount in %s response for %s: %w", action, id, err))
		}
		fetched += len(result)
		if len(result) == 0 || fetched >= totalCount {
			break
		}
		request["PageNumber"] = pageNumber + 1
	}
	return object, errs.WrapErrorf(errs.NotFoundErr("CrossAccount", id), errs.NotFoundMsg, response)
}

func (s *HbrServiceV2) HbrCrossAccountStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeHbrCrossAccount(id)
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

// DescribeHbrCrossAccount >>> Encapsulated.

// DescribeHbrVault <<< Encapsulated get interface for Hbr Vault.

func (s *HbrServiceV2) DescribeHbrVault(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["VaultId"] = id
	request["VaultRegionId"] = client.RegionId
	action := "DescribeVaults"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)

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
		if errs.IsExpectedErrors(err, []string{"InvalidResourceId.NotFound"}) {
			return object, errs.WrapErrorf(errs.NotFoundErr("Vault", id), errs.NotFoundMsg, response)
		}
		return object, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	v, err := jsonpath.Get("$.Vaults.Vault[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Vaults.Vault[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("Vault", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *HbrServiceV2) HbrVaultStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeHbrVault(id)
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

// DescribeHbrVault >>> Encapsulated.

// SetResourceTags <<< Encapsulated tag function for Hbr.
func (s *HbrServiceV2) SetResourceTags(d *schema.ResourceData, resourceType string) error {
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

			for i, key := range removedTagKeys {
				request[fmt.Sprintf("TagKey.%d", i+1)] = key
			}

			request["ResourceType"] = resourceType
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)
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

			count := 1
			for key, value := range added {
				request[fmt.Sprintf("Tag.%d.Key", count)] = key
				request[fmt.Sprintf("Tag.%d.Value", count)] = value
				count++
			}

			request["ResourceType"] = resourceType
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)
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

// DescribeHbrReplicationVault <<< Encapsulated get interface for Hbr ReplicationVault.

func (s *HbrServiceV2) DescribeHbrReplicationVault(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["VaultId"] = id
	request["VaultRegionId"] = client.RegionId
	action := "DescribeVaults"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)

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

	v, err := jsonpath.Get("$.Vaults.Vault[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Vaults.Vault[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ReplicationVault", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *HbrServiceV2) HbrReplicationVaultStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeHbrReplicationVault(id)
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

// DescribeHbrReplicationVault >>> Encapsulated.

// DescribeHbrUdmSnapshot <<< Encapsulated get interface for Hbr UdmSnapshot.

func (s *HbrServiceV2) DescribeHbrUdmSnapshot(id string) (object map[string]interface{}, err error) {
	client := s.client
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["SnapshotIds"] = id
	request["UdmRegionId"] = client.RegionId
	action := "DescribeUdmSnapshots"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(1*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)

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

	v, err := jsonpath.Get("$.Snapshots[*]", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Snapshots[*]", response)
	}

	if len(v.([]interface{})) == 0 {
		return object, errs.WrapErrorf(errs.NotFoundErr("UdmSnapshot", id), errs.NotFoundMsg, response)
	}

	return v.([]interface{})[0].(map[string]interface{}), nil
}

func (s *HbrServiceV2) HbrUdmSnapshotStateRefreshFunc(id string, field string, failStates []string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeHbrUdmSnapshot(id)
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

// DescribeHbrUdmSnapshot >>> Encapsulated.

// NewHbrServiceV2 constructs an HbrServiceV2 with the given client.
func NewHbrServiceV2(client *tfclient.AliyunClient) *HbrServiceV2 {
	return &HbrServiceV2{client: client}
}
