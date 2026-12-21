package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	playbookTypeName = "alicloud_threat_detection_playbook"

	playbookProduct                         = "Sophonsoar"
	playbookAPIVersion                      = "2025-09-03"
	playbookPublishAPIVersion               = "2022-07-28"
	playbookNotFoundErrorCode               = "Playbook.External.NoPlaybookExist"
	playbookDeleteInvalidParameterErrorCode = "Playbook.External.InvalidParameter"
	playbookRequestLang                     = "zh"
	playbookReadTimeout                     = 5 * time.Minute
	playbookWriteTimeout                    = 10 * time.Minute
	playbookListPageSize                    = 100
	playbookListMaxPages                    = 100

	// PublishPlaybook carries the release note in Description, which the API
	// limits to 128 characters; the resource description itself may be longer.
	playbookPublishDescriptionMaxLength = 128
	playbookInputConfigsName            = "PlaybookInputConfigs"
	playbookOutputConfigsName           = "PlaybookOutputConfigs"
	playbookTaskFlowName                = "PlaybookTaskFlow"
	playbookParamTypeName               = "PlaybookParamType"
	playbookDescriptionName             = "PlaybookDescription"
	playbookNameName                    = "PlaybookName"
	playbookUuidName                    = "PlaybookUuid"
	playbookStatusName                  = "PlaybookStatus"

	// The Sophonsoar service is reachable only through its site endpoint and is
	// not registered in the Location service, so the endpoint cannot be
	// discovered from the request region.
	playbookEndpointChina = "sophonsoar.cn-shanghai.aliyuncs.com"
	playbookEndpointIntl  = "sophonsoar.ap-southeast-1.aliyuncs.com"
)

func playbookEndpoint(client *tfclient.AliyunClient) string {
	if client.IsInternationalAccount() {
		return playbookEndpointIntl
	}
	return playbookEndpointChina
}

// playbookRpc performs one Sophonsoar action through the shared retrying write
// and read path. Business parameters always travel in the body slot and the
// SDK-level automatic retry is disabled so the single retry policy owns the
// attempt budget.
func playbookRpc(ctx context.Context, client *tfclient.AliyunClient, apiVersion, action string, request map[string]interface{}, timeout time.Duration, policy helper.RetryPolicy) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(timeout), policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContextAndEndpoint(ctx, playbookProduct, apiVersion, action, nil, request, playbookEndpoint(client))
	})
	logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(request))
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, playbookTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

type playbookRpcRunner func(context.Context, *tfclient.AliyunClient, string, string, map[string]interface{}, time.Duration, helper.RetryPolicy) (map[string]interface{}, error)

type playbookGetRunner func(context.Context, string, string, time.Duration) (map[string]interface{}, error)

// DescribePlaybook reads one playbook by UUID. The parameter configuration is
// version scoped: GetPlaybook only returns the stored input and output
// configurations for the requested version, so the first read resolves the
// publishing status and the second read selects Draft or Online.
// Only the documented absence code is folded into the shared NotFound error.
func (s *Service) DescribePlaybook(ctx context.Context, id string, deadline time.Time) (map[string]interface{}, error) {
	return describePlaybook(ctx, id, deadline, s.getPlaybook)
}

func describePlaybook(ctx context.Context, id string, deadline time.Time, get playbookGetRunner) (map[string]interface{}, error) {
	base, err := get(ctx, id, "", time.Until(deadline))
	if err != nil {
		return nil, err
	}
	versionType := "Draft"
	if status, ok := playbookRawInt64(base[playbookStatusName]); ok && status == 1 {
		versionType = "Online"
	}
	versioned, err := get(ctx, id, versionType, time.Until(deadline))
	if err != nil {
		if errs.IsProviderNotFound(err) {
			return base, nil
		}
		return nil, err
	}
	mergePlaybookVersionConfigs(versioned, base)
	return versioned, nil
}

func (s *Service) getPlaybook(ctx context.Context, id, versionType string, timeout time.Duration) (map[string]interface{}, error) {
	action := "GetPlaybook"
	request := map[string]interface{}{
		playbookUuidName: id,
		"Lang":           playbookRequestLang,
	}
	if versionType != "" {
		request["PlaybookVersionType"] = versionType
	}
	response, err := playbookRpc(ctx, s.client, playbookAPIVersion, action, request, timeout, helper.DefaultReadPolicy())
	if err != nil {
		if isPlaybookNotFoundError(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("ThreatDetectionPlaybook", id), errs.NotFoundMsg, "ThreatDetectionPlaybook")
		}
		return nil, err
	}
	return playbookResponseObject(response, id)
}

func playbookResponseObject(response map[string]interface{}, id string) (map[string]interface{}, error) {
	object, ok := response["Playbook"].(map[string]interface{})
	if !ok || len(object) == 0 {
		return nil, fmt.Errorf("GetPlaybook returned no Playbook object for %s; the response is not proof of absence", id)
	}
	return object, nil
}

func isPlaybookNotFoundError(err error) bool {
	return errs.IsExpectedErrors(err, []string{playbookNotFoundErrorCode})
}

// mergePlaybookVersionConfigs keeps parameter configuration that the version
// scoped read does not return when the unscoped read did return it. The
// versioned object stays authoritative for every other field.
func mergePlaybookVersionConfigs(versioned, base map[string]interface{}) {
	if output, ok := versioned[playbookOutputConfigsName].([]interface{}); !ok || len(output) == 0 {
		if baseOutput, ok := base[playbookOutputConfigsName].([]interface{}); ok && len(baseOutput) > 0 {
			versioned[playbookOutputConfigsName] = baseOutput
		}
	}
	versionedInput, _ := versioned[playbookInputConfigsName].([]interface{})
	baseInput, _ := base[playbookInputConfigsName].([]interface{})
	if len(versionedInput) == 0 && len(baseInput) > 0 {
		versioned[playbookInputConfigsName] = baseInput
		return
	}
	usedBaseItems := make([]bool, len(baseInput))
	for _, raw := range versionedInput {
		versionedItem, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		baseIndex := playbookUniqueBaseInput(baseInput, usedBaseItems, versionedItem)
		if baseIndex < 0 {
			continue
		}
		baseItem := baseInput[baseIndex].(map[string]interface{})
		usedBaseItems[baseIndex] = true
		for _, key := range []string{"FieldPath", "FieldCheckRegex"} {
			if value, _ := versionedItem[key].(string); value == "" {
				if baseValue, _ := baseItem[key].(string); baseValue != "" {
					versionedItem[key] = baseValue
				}
			}
		}
	}
}

// playbookUniqueBaseInput returns the unique base member matching the
// versioned member's complete identity, or its unique name as a fallback.
func playbookUniqueBaseInput(baseInput []interface{}, used []bool, versionedItem map[string]interface{}) int {
	matchingName := -1
	matchingIdentity := -1
	nameMatches := 0
	identityMatches := 0
	for i, raw := range baseInput {
		if used[i] {
			continue
		}
		baseItem, ok := raw.(map[string]interface{})
		if !ok || baseItem["FieldName"] != versionedItem["FieldName"] {
			continue
		}
		matchingName = i
		nameMatches++
		identityEqual := true
		for _, key := range []string{"FieldName", "FieldType", "DefaultValue", "Required", "Arrayed", "FieldExample", "FieldClass", "FieldDescription"} {
			if !reflect.DeepEqual(baseItem[key], versionedItem[key]) {
				identityEqual = false
				break
			}
		}
		if identityEqual {
			matchingIdentity = i
			identityMatches++
		}
	}
	if identityMatches == 1 {
		return matchingIdentity
	}
	if identityMatches > 1 || nameMatches != 1 {
		return -1
	}
	return matchingName
}

// ListPlaybooks reads every page with the given server-side filters and
// returns the items together with the server-reported TotalCount.
func (s *Service) ListPlaybooks(ctx context.Context, baseRequest map[string]interface{}) ([]map[string]interface{}, int64, error) {
	readCtx, cancel := context.WithTimeout(ctx, playbookReadTimeout)
	defer cancel()
	deadline, _ := readCtx.Deadline()
	return listPlaybooks(readCtx, baseRequest, func(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
		return playbookRpc(ctx, s.client, playbookAPIVersion, "ListPlaybooks", request, time.Until(deadline), helper.DefaultReadPolicy())
	})
}

func listPlaybooks(ctx context.Context, baseRequest map[string]interface{}, call func(context.Context, map[string]interface{}) (map[string]interface{}, error)) ([]map[string]interface{}, int64, error) {
	items := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	totalCount := int64(0)
	for pageNumber := 1; pageNumber <= playbookListMaxPages; pageNumber++ {
		request := map[string]interface{}{
			"PageNumber": pageNumber,
			"PageSize":   playbookListPageSize,
			"Lang":       playbookRequestLang,
		}
		for key, value := range baseRequest {
			request[key] = value
		}
		response, err := call(ctx, request)
		if err != nil {
			return nil, 0, err
		}
		pageItems, pageTotal, err := playbookListItems(response)
		if err != nil {
			return nil, 0, err
		}
		if pageTotal > totalCount {
			totalCount = pageTotal
		}
		added := 0
		for _, item := range pageItems {
			id, ok := item[playbookUuidName].(string)
			if !ok || id == "" {
				return nil, 0, fmt.Errorf("ListPlaybooks returned an item without PlaybookUuid, so the result cannot be identified or completed safely")
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			items = append(items, item)
			added++
		}
		if totalCount > 0 {
			if added == 0 && len(pageItems) > 0 {
				return nil, 0, fmt.Errorf("ListPlaybooks returned a page without new playbooks although TotalCount is %d and only %d unique playbooks were read; the server did not advance the pagination", totalCount, len(items))
			}
			if int64(len(items)) >= totalCount {
				return items, totalCount, nil
			}
			continue
		}
		if len(pageItems) < playbookListPageSize {
			return items, totalCount, nil
		}
	}
	return nil, 0, fmt.Errorf("ListPlaybooks returned a full page for %d consecutive requests (PageSize=%d), so pagination did not terminate; the result was not returned because it would be incomplete", playbookListMaxPages, playbookListPageSize)
}

// PublishPlaybook publishes the playbook so it is executed by the service with
// the new logic. The release note (Description) is the playbook description
// truncated to the API limit; an empty description is not sent. The API has no
// reverse operation, so callers must not use it to unpublish.
func (s *Service) PublishPlaybook(ctx context.Context, id, description string, deadline time.Time) error {
	return publishPlaybook(ctx, s.client, id, description, deadline, playbookRpc)
}

func publishPlaybook(ctx context.Context, client *tfclient.AliyunClient, id, description string, deadline time.Time, rpc playbookRpcRunner) error {
	request := map[string]interface{}{
		playbookUuidName: id,
	}
	if note := truncatePlaybookPublishDescription(description); note != "" {
		request["Description"] = note
	}
	// The API provides no idempotency token or repeat-publish semantics, so an ambiguous result must not be replayed.
	_, err := rpc(ctx, client, playbookPublishAPIVersion, "PublishPlaybook", request, time.Until(deadline), helper.NonIdempotentWritePolicy())
	return err
}

// truncatePlaybookPublishDescription keeps the publish note within the
// PublishPlaybook Description limit. The resource description can be up to 512
// characters, but the publish note is a shorter informational value, so it is
// truncated instead of failing the publish.
func truncatePlaybookPublishDescription(description string) string {
	runes := []rune(description)
	if len(runes) <= playbookPublishDescriptionMaxLength {
		return description
	}
	return string(runes[:playbookPublishDescriptionMaxLength])
}

// DeletePlaybook deletes one playbook by UUID. InvalidParameter is ambiguous,
// so absence must be confirmed by a following GetPlaybook.
func (s *Service) DeletePlaybook(ctx context.Context, id string, deadline time.Time) error {
	return deletePlaybook(ctx, s.client, id, deadline, playbookRpc, s.getPlaybook)
}

func deletePlaybook(ctx context.Context, client *tfclient.AliyunClient, id string, deadline time.Time, rpc playbookRpcRunner, get playbookGetRunner) error {
	request := map[string]interface{}{
		playbookUuidName: id,
		"Lang":           playbookRequestLang,
	}
	_, err := rpc(ctx, client, playbookAPIVersion, "DeletePlaybook", request, time.Until(deadline), helper.DefaultWritePolicy())
	if err == nil || errs.IsExpectedErrors(err, []string{playbookNotFoundErrorCode}) {
		return nil
	}
	if !errs.IsExpectedErrors(err, []string{playbookDeleteInvalidParameterErrorCode}) {
		return err
	}
	_, readErr := get(ctx, id, "", time.Until(deadline))
	if errs.IsProviderNotFound(readErr) || isPlaybookNotFoundError(readErr) {
		return nil
	}
	if readErr != nil {
		return fmt.Errorf("DeletePlaybook returned %s and confirming absence failed: %v; original delete error: %w", playbookDeleteInvalidParameterErrorCode, readErr, err)
	}
	return err
}

func playbookListItems(response map[string]interface{}) ([]map[string]interface{}, int64, error) {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return items, 0, fmt.Errorf("ListPlaybooks returned an empty response")
	}
	if raw, ok := response["Playbooks"].([]interface{}); ok {
		for _, value := range raw {
			if item, ok := value.(map[string]interface{}); ok {
				items = append(items, item)
			}
		}
	}
	value, ok := response["TotalCount"]
	if !ok {
		return nil, 0, fmt.Errorf("ListPlaybooks response does not contain TotalCount")
	}
	totalCount, err := playbookTotalCount(value)
	if err != nil {
		return nil, 0, err
	}
	return items, totalCount, nil
}

func playbookTotalCount(value interface{}) (int64, error) {
	switch v := value.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || v < 0 || v >= float64(1<<63) {
			return 0, fmt.Errorf("ListPlaybooks returned invalid TotalCount %v", v)
		}
		return int64(v), nil
	case json.Number:
		n, err := v.Int64()
		if err != nil || n < 0 {
			return 0, fmt.Errorf("ListPlaybooks returned invalid TotalCount %q", v)
		}
		return n, nil
	case int:
		if v < 0 {
			return 0, fmt.Errorf("ListPlaybooks returned invalid TotalCount %d", v)
		}
		return int64(v), nil
	case int32:
		if v < 0 {
			return 0, fmt.Errorf("ListPlaybooks returned invalid TotalCount %d", v)
		}
		return int64(v), nil
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("ListPlaybooks returned invalid TotalCount %d", v)
		}
		return v, nil
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("ListPlaybooks returned invalid TotalCount %q", v)
		}
		return n, nil
	default:
		return 0, fmt.Errorf("ListPlaybooks returned TotalCount with unsupported type %T", value)
	}
}
