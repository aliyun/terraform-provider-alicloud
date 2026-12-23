package ecd

import (
	"context"
	"fmt"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

type EdsUserService struct {
	client *tfclient.AliyunClient
}

// NewEdsUserService is the exported constructor used by tests in this package.
func NewEdsUserService(client *tfclient.AliyunClient) *EdsUserService {
	return &EdsUserService{client: client}
}

func (s *EdsUserService) DescribeEcdUser(id string, businessChannel ...string) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return s.DescribeEcdUserWithContext(ctx, id, businessChannel...)
}

func (s *EdsUserService) DescribeEcdUserWithContext(ctx context.Context, id string, businessChannel ...string) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	channel := ""
	if len(businessChannel) > 0 {
		channel = businessChannel[0]
	}
	return s.describeEcdUser(id, channel, func(request map[string]interface{}) (map[string]interface{}, error) {
		response, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RpcPostWithContext(ctx, "eds-user", "2021-03-08", "DescribeUsers", nil, request)
		})
		logs.AddDebug("DescribeUsers", response, request)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeUsers", errs.AlibabaCloudSdkGoERROR)
		}
		return response, nil
	})
}

func (s *EdsUserService) describeEcdUser(id, businessChannel string, call func(map[string]interface{}) (map[string]interface{}, error)) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"MaxResults": helper.PageSizeLarge,
	}
	if businessChannel != "" {
		request["BusinessChannel"] = businessChannel
	}
	var lastResponse map[string]interface{}
	for {
		response, err := call(request)
		lastResponse = response
		if err != nil {
			return nil, err
		}
		v, err := jsonpath.Get("$.Users", response)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Users", response)
		}
		users, ok := v.([]interface{})
		if !ok {
			return nil, errs.WrapErrorf(fmt.Errorf("unexpected Users response type %T", v), errs.FailedGetAttributeMsg, id, "$.Users", response)
		}
		if len(users) < 1 {
			return nil, errs.WrapErrorf(errs.NotFoundErr("ECD", id), errs.NotFoundWithResponse, response)
		}
		for _, item := range users {
			user, ok := item.(map[string]interface{})
			if !ok {
				return nil, errs.WrapErrorf(fmt.Errorf("unexpected user response type %T", item), errs.FailedGetAttributeMsg, id, "$.Users", response)
			}
			if fmt.Sprint(user["EndUserId"]) == id {
				return user, nil
			}
		}
		if nextToken, ok := response["NextToken"].(string); ok && nextToken != "" {
			request["NextToken"] = nextToken
		} else {
			break
		}
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("ECD", id), errs.NotFoundWithResponse, lastResponse)
}

func (s *EdsUserService) EcdUserStateRefreshFunc(id string, businessChannel ...string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcdUser(id, businessChannel...)
		if err != nil {
			if errs.NotFoundError(err) {
				// Set this to nil as if we didn't find anything.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		status, err := ecdUserRemoteStatus(object)
		if err != nil {
			return nil, "", err
		}
		return object, status, nil
	}
}

func (s *EdsUserService) EcdUserStateRefreshFuncWithContext(ctx context.Context, id string, businessChannel ...string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeEcdUserWithContext(ctx, id, businessChannel...)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		status, err := ecdUserRemoteStatus(object)
		if err != nil {
			return nil, "", err
		}
		return object, status, nil
	}
}

func (s *EdsUserService) DescribeEcdCustomProperty(id string) (object map[string]interface{}, err error) {
	var response map[string]interface{}
	client := s.client
	action := "ListProperty"
	request := map[string]interface{}{}
	idExist := false
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("eds-user", "2021-03-08", action, nil, request, true)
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
	v, err := jsonpath.Get("$", response)
	if err != nil {
		return object, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$", response)
	}

	properties, ok := v.(map[string]interface{})["Properties"]
	if !ok {
		return object, errs.WrapErrorf(errs.NotFoundErr("ECD", id), errs.NotFoundWithResponse, response)
	}

	if len(properties.([]interface{})) < 1 {
		return object, errs.WrapErrorf(errs.NotFoundErr("ECD", id), errs.NotFoundWithResponse, response)
	}
	for _, v := range properties.([]interface{}) {
		if fmt.Sprint(v.(map[string]interface{})["PropertyId"]) == id {
			idExist = true
			return v.(map[string]interface{}), nil
		}
	}
	if !idExist {
		return object, errs.WrapErrorf(errs.NotFoundErr("ECD", id), errs.NotFoundWithResponse, response)
	}
	return object, nil
}
