package nas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	agenticSpaceProduct = "NAS"
	agenticSpaceVersion = "2017-06-26"

	agenticSpaceStatusCreating     = "Creating"
	agenticSpaceStatusRunning      = "Running"
	agenticSpaceStatusDeleting     = "Deleting"
	agenticSpaceStatusDeleted      = "Deleted"
	agenticSpaceStatusCreateFailed = "CreateFailed"
)

var errAgenticSpaceObjectMissing = errors.New("the GetAgenticSpace response is missing the AgenticSpace object")

var agenticSpaceNotFoundCodes = []string{
	"InvalidAgenticSpace.NotFound",
	"InvalidFileSystem.NotFound",
	"InvalidFsetId.NotFound",
	"InvalidFilesetId.NotFound",
}

func agenticSpaceCallRPC(ctx context.Context, client *tfclient.AliyunClient, policy helper.RetryPolicy, timeout time.Duration, action string, request map[string]interface{}) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContextUseNumber(ctx, agenticSpaceProduct, agenticSpaceVersion, action, nil, request)
	})
	logs.AddDebug(action, response, request)
	return response, err
}

func agenticSpaceHasErrorCode(err error, codes []string) bool {
	for err != nil {
		switch e := err.(type) {
		case *tea.SDKError:
			return errs.IsExpectedErrorCodes(tea.StringValue(e.Code), codes)
		case *errs.ProviderError:
			return errs.IsExpectedErrorCodes(e.ErrorCode(), codes)
		case *errs.ComplexError:
			err = e.Cause
		default:
			return false
		}
	}
	return false
}

// Exact NotFound codes from the API error tables or a typed HTTP 404 only:
// prefix, substring and payload matches must not mark a live space as absent.
func agenticSpaceIsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	if agenticSpaceHasErrorCode(err, agenticSpaceNotFoundCodes) {
		return true
	}
	for err != nil {
		if errs.IsTypedNotFound(err) {
			return true
		}
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		return false
	}
	return false
}

func describeAgenticSpace(ctx context.Context, client *tfclient.AliyunClient, fileSystemId, agenticSpaceId string, deadline time.Time) (map[string]interface{}, error) {
	id := agenticSpaceCompositeId(fileSystemId, agenticSpaceId)
	action := "GetAgenticSpace"
	request := map[string]interface{}{
		"FileSystemId":   fileSystemId,
		"AgenticSpaceId": agenticSpaceId,
	}
	response, err := agenticSpaceCallRPC(ctx, client, helper.DefaultReadPolicy(), client.GetRetryTimeout(time.Until(deadline)), action, request)
	if err != nil {
		if agenticSpaceIsNotFoundError(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("AgenticSpace", id), errs.NotFoundMsg, errs.ProviderERROR)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return agenticSpaceGetObject(response, id)
}

func agenticSpaceGetObject(response map[string]interface{}, id string) (map[string]interface{}, error) {
	if response == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("the GetAgenticSpace response for %s is empty, so the space is not confirmed to be absent", id), errs.DefaultErrorMsg, id, "GetAgenticSpace", errs.AlibabaCloudSdkGoERROR)
	}
	raw, ok := response["AgenticSpace"]
	if !ok || raw == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%w for %s, so the space is not confirmed to be absent", errAgenticSpaceObjectMissing, id), errs.DefaultErrorMsg, id, "GetAgenticSpace", errs.AlibabaCloudSdkGoERROR)
	}
	object, ok := raw.(map[string]interface{})
	if !ok || object == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("the GetAgenticSpace AgenticSpace for %s is %T, want an object", id, raw), errs.DefaultErrorMsg, id, "GetAgenticSpace", errs.AlibabaCloudSdkGoERROR)
	}
	if status, _ := object["Status"].(string); status == agenticSpaceStatusDeleted {
		return nil, errs.WrapErrorf(errs.NotFoundErr("AgenticSpace", id), errs.NotFoundMsg, errs.ProviderERROR)
	}
	return object, nil
}

func agenticSpaceObjectMissing(err error) bool {
	for err != nil {
		if errors.Is(err, errAgenticSpaceObjectMissing) {
			return true
		}
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		return false
	}
	return false
}

func agenticSpaceCompositeId(fileSystemId, agenticSpaceId string) string {
	return fmt.Sprintf("%s:%s", fileSystemId, agenticSpaceId)
}

func agenticSpaceParseId(id string) (string, string, error) {
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return "", "", err
	}
	if parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid AgenticSpace resource id %q: expected <file_system_id>:<agentic_space_id> with non-empty parts", id)
	}
	return parts[0], parts[1], nil
}

func agenticSpaceQuotaLimits(object map[string]interface{}) (int64, int64, error) {
	raw, ok := object["Quota"]
	if !ok || raw == nil {
		return 0, 0, fmt.Errorf("Quota is required in the response, got null")
	}
	quota, ok := raw.(map[string]interface{})
	if !ok {
		return 0, 0, fmt.Errorf("Quota is %T, want an object", raw)
	}
	fileCountLimit, err := agenticSpaceRequiredInt64(quota["FileCountLimit"], "Quota.FileCountLimit")
	if err != nil {
		return 0, 0, err
	}
	sizeLimit, err := agenticSpaceRequiredInt64(quota["SizeLimit"], "Quota.SizeLimit")
	if err != nil {
		return 0, 0, err
	}
	return fileCountLimit, sizeLimit, nil
}

func agenticSpaceRequiredInt64(raw interface{}, field string) (int64, error) {
	if raw == nil {
		return 0, fmt.Errorf("%s is required in the response, got null", field)
	}
	value, err := agenticSpaceInt64Value(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", field, err)
	}
	return value, nil
}

func agenticSpaceInt64Value(raw interface{}) (int64, error) {
	switch v := raw.(type) {
	case nil:
		return 0, nil
	case json.Number:
		value, err := v.Int64()
		if err != nil {
			return 0, fmt.Errorf("value %q is not an integer", v.String())
		}
		return value, nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) {
			return 0, fmt.Errorf("value %v is not an integer", v)
		}
		return int64(v), nil
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	default:
		return 0, fmt.Errorf("value %v has unexpected type %T", raw, raw)
	}
}

func agenticSpaceStringValue(raw interface{}) types.String {
	if v, ok := raw.(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func agenticSpaceRequiredString(raw interface{}, field string) (types.String, error) {
	v, ok := raw.(string)
	if !ok || strings.TrimSpace(v) == "" {
		return types.StringNull(), fmt.Errorf("%s is required in the response, got %T %v", field, raw, raw)
	}
	return types.StringValue(v), nil
}
