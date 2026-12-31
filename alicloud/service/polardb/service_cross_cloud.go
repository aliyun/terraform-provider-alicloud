package polardb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

const crossCloudAPIVersion = "2017-08-01"

// crossCloudRetryRPC runs one PolarDB cross-cloud RPC through the context-aware
// transport so an expired operation context aborts the in-flight request, with
// helper.RetryWithPolicy as the single owner of retry decisions. The caller
// supplies a context that already carries the operation deadline.
func crossCloudRetryRPC(ctx context.Context, c *client.AliyunClient, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, 0, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		response, err := c.RpcPostWithContext(ctx, "polardb", crossCloudAPIVersion, action, nil, request)
		if err != nil {
			return nil, sanitizeCrossCloudError(err)
		}
		return response, nil
	})
}

// sanitizeCrossCloudError strips response payloads from SDK errors before they
// reach RetryWithPolicy logs or Terraform diagnostics, keeping only the code,
// message and RequestId. Payload data may carry Sensitive values such as
// ProxyData, and transport errors may carry signed request URLs.
func sanitizeCrossCloudError(err error) error {
	if err == nil {
		return nil
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		return &tea.SDKError{
			Code:        sdkErr.Code,
			StatusCode:  sdkErr.StatusCode,
			Message:     tea.String(crossCloudSDKErrorMessage(sdkErr)),
			Description: sdkErr.Description,
		}
	}
	return err
}

func crossCloudSDKErrorMessage(sdkErr *tea.SDKError) string {
	message := tea.StringValue(sdkErr.Message)
	if sdkErr.Data == nil {
		return message
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(*sdkErr.Data), &payload); err != nil {
		return message
	}
	requestID, ok := payload["RequestId"].(string)
	if !ok || requestID == "" {
		return message
	}
	if message == "" {
		return fmt.Sprintf("RequestId: %s", requestID)
	}
	return fmt.Sprintf("%s (RequestId: %s)", message, requestID)
}

// crossCloudObjectList extracts a list of JSON objects from a response key and
// rejects a missing key, a non-list value or a non-object entry instead of
// silently returning a truncated or empty result.
func crossCloudObjectList(response map[string]interface{}, key string) ([]map[string]interface{}, error) {
	raw := response[key]
	if raw == nil {
		return nil, fmt.Errorf("response is missing %s", key)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("response field %s must be a list, got %T", key, raw)
	}
	items := make([]map[string]interface{}, 0, len(list))
	for i, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("response field %s[%d] must be an object, got %T", key, i, v)
		}
		items = append(items, item)
	}
	return items, nil
}

// crossCloudOptionalObjectList behaves like crossCloudObjectList but treats a
// missing or null nested list as empty, while still rejecting malformed entries.
func crossCloudOptionalObjectList(item map[string]interface{}, key, context string) ([]map[string]interface{}, error) {
	raw, ok := item[key]
	if !ok || raw == nil {
		return nil, nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s: field %s must be a list, got %T", context, key, raw)
	}
	items := make([]map[string]interface{}, 0, len(list))
	for i, v := range list {
		entry, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s: field %s[%d] must be an object, got %T", context, key, i, v)
		}
		items = append(items, entry)
	}
	return items, nil
}

func crossCloudString(item map[string]interface{}, key, context string) (string, error) {
	raw, ok := item[key]
	if !ok || raw == nil {
		return "", fmt.Errorf("%s: missing field %s", context, key)
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("%s: field %s must be a string, got %T", context, key, raw)
	}
	return value, nil
}
