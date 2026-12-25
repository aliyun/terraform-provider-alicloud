package paiworkspace

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	datasetJobConfigReadTimeout  = 2 * time.Minute
	datasetJobConfigWriteTimeout = 5 * time.Minute

	datasetJobConfigListPageSize = 20
	datasetJobConfigListMaxPages = 100
)

// datasetJobConfigCallTimeout returns the remaining budget of the operation
// context so successive stages of one CRUD call share a single deadline. The
// fallback only applies to callers that pass no deadline.
func datasetJobConfigCallTimeout(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 {
			return remaining
		}
		return time.Millisecond
	}
	return fallback
}

// datasetJobConfigWorkspaceGoneCodes are the verified AIWorkSpace codes that
// prove the workspace no longer exists (and therefore its configs are gone).
// 100700008 ("No permission.") is deliberately excluded: permission and
// membership errors can also surface as 404 and do not prove absence.
var datasetJobConfigWorkspaceGoneCodes = []string{"100400027"}

func datasetJobConfigWorkspaceGone(err error) bool {
	return err != nil && errs.IsExpectedErrors(err, datasetJobConfigWorkspaceGoneCodes)
}

// datasetJobConfigAbsenceCandidateCodes are error signals that may accompany a
// deleted config. They are only a trigger for independent absence proof (a
// verified workspace-not-found code or a complete dataset/config listing); the
// error alone never removes state or turns a refused delete into success.
var datasetJobConfigAbsenceCandidateCodes = []string{
	"NoPermissionError", "DatasetJobNoPerm", "201300002", "201300003", "100400027", "100700008",
}

func datasetJobConfigAbsenceCandidate(err error) bool {
	if err == nil {
		return false
	}
	if errs.NotFoundError(err) {
		return true
	}
	return errs.IsExpectedErrors(err, datasetJobConfigAbsenceCandidateCodes)
}

// DescribeDatasetJobConfig keeps the id-only signature expected by
// the shared acceptance-test CheckDestroy reflect lookup; the resource
// lifecycle uses the context-aware variant below.
func (s *Service) DescribeDatasetJobConfig(id string) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), datasetJobConfigReadTimeout)
	defer cancel()
	return s.DescribeDatasetJobConfigContext(ctx, id)
}

// DescribeDatasetJobConfigContext reads one config. A Get failure
// is not by itself proof of deletion: GetDatasetJobConfig answers a deleted
// config and a caller without access with the same permission-shaped error.
// Only absence-shaped Get errors are settled with independent evidence (a
// verified workspace-not-found code, a verified parent-dataset absence, or a
// complete dataset-scoped listing that omits the config); every other error
// class propagates unchanged.
func (s *Service) DescribeDatasetJobConfigContext(ctx context.Context, id string) (map[string]interface{}, error) {
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	query := map[string]*string{
		"WorkspaceId": helper.StringPointer(parts[0]),
	}
	action := datasetJobConfigItemPath(parts[1], parts[2])
	response, err := helper.RetryWithPolicy(ctx, datasetJobConfigCallTimeout(ctx, datasetJobConfigReadTimeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaGetNoRetry("AIWorkSpace", "2021-02-04", action, query, nil, nil)
	})
	logs.AddDebug(action, datasetJobConfigRedactResponse(response), query)
	if err == nil {
		return response, nil
	}
	if !datasetJobConfigAbsenceCandidate(err) {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	if gone, workspaceErr := s.workspaceGoneContext(ctx, parts[0]); workspaceErr == nil && gone {
		return nil, errs.WrapErrorf(errs.NotFoundErr("DatasetJobConfig", id), errs.NotFoundMsg, response)
	}

	object, found, lookupErr := s.lookupDatasetJobConfigContext(ctx, parts[0], parts[1], parts[2])
	if lookupErr != nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%v; proving absence via dataset/config listings failed: %v", err, lookupErr), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if !found {
		return nil, errs.WrapErrorf(errs.NotFoundErr("DatasetJobConfig", id), errs.NotFoundMsg, response)
	}
	return object, nil
}

// workspaceGoneContext reports whether the parent workspace no longer
// exists. Only the verified workspace-not-found code is definitive; bare 404s
// and permission errors leave the answer unknown.
func (s *Service) workspaceGoneContext(ctx context.Context, workspaceId string) (bool, error) {
	action := fmt.Sprintf("/api/v1/workspaces/%s", url.PathEscape(workspaceId))
	response, err := helper.RetryWithPolicy(ctx, datasetJobConfigCallTimeout(ctx, datasetJobConfigReadTimeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return s.client.RoaGetNoRetry("AIWorkSpace", "2021-02-04", action, nil, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if datasetJobConfigWorkspaceGone(err) {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

// paiDatasetGoneContext proves the parent dataset no longer exists by
// searching the workspace's dataset list. Absence is only concluded from a
// complete, internally consistent listing; list errors (including permission
// denials) and contradictory pages leave the answer unknown.
func (s *Service) paiDatasetGoneContext(ctx context.Context, workspaceId, datasetId string) (bool, error) {
	action := "/api/v1/datasets"
	pageSignatures := map[string]struct{}{}
	seenIds := map[string]struct{}{}
	for page := 1; page <= datasetJobConfigListMaxPages; page++ {
		query := map[string]*string{
			"WorkspaceId": helper.StringPointer(workspaceId),
			"DatasetIds":  helper.StringPointer(datasetId),
			"PageNumber":  helper.StringPointer(strconv.Itoa(page)),
			"PageSize":    helper.StringPointer(strconv.Itoa(datasetJobConfigListPageSize)),
		}
		response, err := helper.RetryWithPolicy(ctx, datasetJobConfigCallTimeout(ctx, datasetJobConfigReadTimeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RoaGetNoRetry("AIWorkSpace", "2021-02-04", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			if datasetJobConfigWorkspaceGone(err) {
				return true, nil
			}
			return false, errs.WrapErrorf(err, errs.DefaultErrorMsg, datasetId, action, errs.AlibabaCloudSdkGoERROR)
		}

		total, totalKnown := datasetJobConfigTotalCount(response["TotalCount"])
		if rawTotal, present := response["TotalCount"]; present && rawTotal != nil {
			if !totalKnown {
				return false, fmt.Errorf("ListDatasets returned an unparsable TotalCount %T %v while checking dataset %q", rawTotal, rawTotal, datasetId)
			}
			if total < 0 {
				return false, fmt.Errorf("ListDatasets returned a negative TotalCount %d while checking dataset %q", total, datasetId)
			}
		}
		rawItems, itemsOK := response["Datasets"].([]interface{})
		if !itemsOK {
			if totalKnown && total > 0 {
				return false, fmt.Errorf("ListDatasets returned no Datasets array while TotalCount=%d", total)
			}
			if rawValue, present := response["Datasets"]; present && rawValue != nil {
				return false, fmt.Errorf("ListDatasets returned Datasets as %T, not an array", rawValue)
			}
			// A response without the array and without a trustworthy total is
			// degraded, not a completed empty listing.
			if !totalKnown {
				return false, fmt.Errorf("ListDatasets returned no Datasets array and no usable TotalCount")
			}
			return true, nil
		}
		if totalKnown && total < len(rawItems) {
			return false, fmt.Errorf("ListDatasets reported TotalCount=%d but yielded %d datasets on page %d", total, len(rawItems), page)
		}
		for _, rawItem := range rawItems {
			item, ok := rawItem.(map[string]interface{})
			if !ok {
				return false, fmt.Errorf("ListDatasets returned a non-object element %T", rawItem)
			}
			itemId, _ := item["DatasetId"].(string)
			if itemId == "" {
				return false, fmt.Errorf("ListDatasets returned an element without DatasetId")
			}
			if itemId == datasetId {
				return false, nil
			}
			seenIds[itemId] = struct{}{}
		}
		if len(rawItems) == 0 {
			// Only a page beyond the data proves the listing is complete;
			// TotalCount is a cross-check, never an early-stop proof.
			if totalKnown && total > len(seenIds) {
				return false, fmt.Errorf("ListDatasets returned an empty page while TotalCount=%d exceeds %d yielded datasets", total, len(seenIds))
			}
			return true, nil
		}
		var signatureBuilder strings.Builder
		signatureBuilder.WriteString(strconv.Itoa(len(rawItems)))
		for _, rawItem := range rawItems {
			if item, ok := rawItem.(map[string]interface{}); ok {
				id, _ := item["DatasetId"].(string)
				signatureBuilder.WriteString("|")
				signatureBuilder.WriteString(id)
			}
		}
		signature := signatureBuilder.String()
		if _, repeated := pageSignatures[signature]; repeated {
			return false, fmt.Errorf("ListDatasets returned the same page again at page %d", page)
		}
		pageSignatures[signature] = struct{}{}
	}
	return false, fmt.Errorf("ListDatasets did not terminate within %d pages while checking dataset %q", datasetJobConfigListMaxPages, datasetId)
}

// walkDatasetJobConfigContext lists every config in the dataset, calling visit
// for each one. A true result without an error means the parent workspace is
// gone; a nil error otherwise means the listing completed consistently.
func (s *Service) walkDatasetJobConfigContext(ctx context.Context, workspaceId, datasetId string, visit func(map[string]interface{}) (bool, error)) (bool, error) {
	action := fmt.Sprintf("/api/v1/datasets/%s/datasetjobconfigs/", url.PathEscape(datasetId))
	seenIds := map[string]struct{}{}
	pageSignatures := map[string]struct{}{}
	for page := 1; page <= datasetJobConfigListMaxPages; page++ {
		query := map[string]*string{
			"WorkspaceId": helper.StringPointer(workspaceId),
			"PageNumber":  helper.StringPointer(strconv.Itoa(page)),
			"PageSize":    helper.StringPointer(strconv.Itoa(datasetJobConfigListPageSize)),
		}
		response, err := helper.RetryWithPolicy(ctx, datasetJobConfigCallTimeout(ctx, datasetJobConfigReadTimeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RoaGetNoRetry("AIWorkSpace", "2021-02-04", action, query, nil, nil)
		})
		logs.AddDebug(action, datasetJobConfigRedactResponse(response), query)
		if err != nil {
			if datasetJobConfigWorkspaceGone(err) {
				return true, nil
			}
			if errs.IsExpectedErrors(err, []string{"201300002", "201300003"}) {
				if gone, datasetErr := s.paiDatasetGoneContext(ctx, workspaceId, datasetId); datasetErr == nil && gone {
					return true, nil
				}
			}
			return false, errs.WrapErrorf(err, errs.DefaultErrorMsg, datasetId, action, errs.AlibabaCloudSdkGoERROR)
		}

		total, totalKnown := datasetJobConfigTotalCount(response["TotalCount"])
		if rawTotal, present := response["TotalCount"]; present && rawTotal != nil {
			if !totalKnown {
				return false, fmt.Errorf("ListDatasetJobConfigs returned an unparsable TotalCount %T %v for dataset %q", rawTotal, rawTotal, datasetId)
			}
			if total < 0 {
				return false, fmt.Errorf("ListDatasetJobConfigs returned a negative TotalCount %d for dataset %q", total, datasetId)
			}
		}
		rawItems, itemsOK := response["DatasetJobConfigs"].([]interface{})
		if !itemsOK {
			if totalKnown && total > 0 {
				return false, fmt.Errorf("ListDatasetJobConfigs returned no DatasetJobConfigs array while TotalCount=%d for dataset %q", total, datasetId)
			}
			if rawValue, present := response["DatasetJobConfigs"]; present && rawValue != nil {
				return false, fmt.Errorf("ListDatasetJobConfigs returned DatasetJobConfigs as %T, not an array, for dataset %q", rawValue, datasetId)
			}
			if !totalKnown {
				// The API omits both DatasetJobConfigs and TotalCount for an
				// empty dataset and answers with just RequestId; a body without
				// even a RequestId is degraded, not a completed empty listing.
				if requestId, ok := response["RequestId"].(string); !ok || requestId == "" {
					return false, fmt.Errorf("ListDatasetJobConfigs returned no DatasetJobConfigs array, no usable TotalCount and no RequestId for dataset %q", datasetId)
				}
			}
			return false, nil
		}
		if totalKnown && total < len(rawItems) {
			return false, fmt.Errorf("ListDatasetJobConfigs reported TotalCount=%d but yielded %d objects on page %d for dataset %q", total, len(rawItems), page, datasetId)
		}

		for _, rawItem := range rawItems {
			item, ok := rawItem.(map[string]interface{})
			if !ok {
				return false, fmt.Errorf("ListDatasetJobConfigs returned a non-object element %T for dataset %q", rawItem, datasetId)
			}
			itemId, _ := item["DatasetJobConfigId"].(string)
			if itemId == "" {
				return false, fmt.Errorf("ListDatasetJobConfigs returned an element without DatasetJobConfigId for dataset %q", datasetId)
			}
			stop, visitErr := visit(item)
			if visitErr != nil {
				return false, visitErr
			}
			if stop {
				return false, nil
			}
			seenIds[itemId] = struct{}{}
		}

		// Absence (a negative lookup or a settled delete) may only be concluded
		// from a complete enumeration: continue until an empty page. TotalCount
		// may under-report (the service answers with the current page count once
		// the dataset exceeds one page), so it is a cross-check and never an
		// early-stop proof. A short page is not proof of the end either.
		if len(rawItems) == 0 {
			if totalKnown && total > len(seenIds) {
				return false, fmt.Errorf("ListDatasetJobConfigs returned an empty page while TotalCount=%d exceeds %d yielded objects for dataset %q", total, len(seenIds), datasetId)
			}
			return false, nil
		}

		// A repeated page means the service ignored PageNumber; continuing
		// would never reach later objects.
		signature := datasetJobConfigPageSignature(rawItems)
		if _, repeated := pageSignatures[signature]; repeated {
			return false, fmt.Errorf("ListDatasetJobConfigs returned the same page again at page %d for dataset %q", page, datasetId)
		}
		pageSignatures[signature] = struct{}{}
	}
	return false, fmt.Errorf("ListDatasetJobConfigs for dataset %q did not terminate within %d pages", datasetId, datasetJobConfigListMaxPages)
}

// lookupDatasetJobConfigContext searches the dataset's config list for the
// target id. found=false with a nil error is a complete negative result; a
// non-nil error means existence could not be determined.
func (s *Service) lookupDatasetJobConfigContext(ctx context.Context, workspaceId, datasetId, configId string) (map[string]interface{}, bool, error) {
	var found map[string]interface{}
	parentGone, err := s.walkDatasetJobConfigContext(ctx, workspaceId, datasetId, func(item map[string]interface{}) (bool, error) {
		if itemId, _ := item["DatasetJobConfigId"].(string); itemId == configId {
			found = item
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return nil, false, err
	}
	if parentGone {
		return nil, false, nil
	}
	if found != nil {
		return found, true, nil
	}
	return nil, false, nil
}

// listDatasetJobConfigContext returns the dataset's configs keyed by id.
func (s *Service) listDatasetJobConfigContext(ctx context.Context, workspaceId, datasetId string) (map[string]map[string]interface{}, error) {
	configs := map[string]map[string]interface{}{}
	parentGone, err := s.walkDatasetJobConfigContext(ctx, workspaceId, datasetId, func(item map[string]interface{}) (bool, error) {
		id, _ := item["DatasetJobConfigId"].(string)
		configs[id] = item
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	if parentGone {
		return nil, fmt.Errorf("workspace %q does not exist while listing dataset %q configs", workspaceId, datasetId)
	}
	return configs, nil
}

// datasetJobConfigCreateOutcomeUnknown reports whether a failed Create call
// leaves it unknown whether the service persisted the config. An explicit
// rejection (3xx/4xx answer or a decodable business error envelope) proves the
// request was refused; a timeout, cancellation, transport failure, 5xx answer
// or undecodable response may have reached the service after it committed.
func datasetJobConfigCreateOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		status := tea.IntValue(sdkErr.StatusCode)
		// A decodable 2xx envelope or 4xx answer is an explicit service
		// refusal (throttling included); a 5xx or missing status may have
		// hidden a committed write.
		return status >= 500 || status == 0
	}
	var decodeErr *tfclient.RoaResponseDecodeError
	if errors.As(err, &decodeErr) {
		return decodeErr.StatusCode < 400 || decodeErr.StatusCode >= 500
	}
	var configErr *tfclient.RoaRequestConfigError
	if errors.As(err, &configErr) {
		// The request was never sent, so nothing was created.
		return false
	}
	// A transport failure may have reached the service after it committed.
	return true
}

// datasetJobConfigRecoveryContext derives a context decoupled from the caller's
// operation deadline so post-write reads (unknown create outcome inspection and
// the read-back after a committed update) are not killed by an exhausted CRUD
// budget.
func datasetJobConfigRecoveryContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), datasetJobConfigReadTimeout)
}

// inspectNewDatasetJobConfigIdsContext lists the dataset's configs with an
// independent recovery budget and returns the ids that appeared after the
// pre-create snapshot. The ids are reported for manual inspection only: field
// equality does not prove that this call created an object, so they are never
// adopted as the resource identity.
func (s *Service) inspectNewDatasetJobConfigIdsContext(ctx context.Context, workspaceId, datasetId string, known map[string]map[string]interface{}, knownErr error) ([]string, error) {
	if knownErr != nil {
		return nil, fmt.Errorf("the pre-create config set could not be read (%v)", knownErr)
	}
	recoveryCtx, cancel := datasetJobConfigRecoveryContext(ctx)
	defer cancel()
	latest, err := s.listDatasetJobConfigContext(recoveryCtx, workspaceId, datasetId)
	if err != nil {
		return nil, err
	}
	newIds := make([]string, 0, len(latest))
	for id := range latest {
		if _, exists := known[id]; !exists {
			newIds = append(newIds, id)
		}
	}
	sort.Strings(newIds)
	return newIds, nil
}

func (s *Service) CreateDatasetJobConfigContext(ctx context.Context, datasetId string, body map[string]interface{}) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	action := fmt.Sprintf("/api/v1/datasets/%s/datasetjobconfigs", url.PathEscape(datasetId))
	workspaceId, _ := body["WorkspaceId"].(string)
	knownConfigs, knownErr := s.listDatasetJobConfigContext(ctx, workspaceId, datasetId)
	// CreateDatasetJobConfig has no ClientToken, so a replay could create a
	// second config: only throttling is retried. The write is bound to the
	// caller's context so cancellation and deadline abort the in-flight HTTP
	// exchange instead of leaving an untracked request running past the budget.
	response, err := helper.RetryWithPolicy(ctx, datasetJobConfigCallTimeout(ctx, datasetJobConfigWriteTimeout), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RoaWithContext(ctx, "POST", "AIWorkSpace", "2021-02-04", action, nil, nil, body)
	})
	logs.AddDebug(action, datasetJobConfigRedactResponse(response), datasetJobConfigRedactBody(body))
	if err != nil {
		if !datasetJobConfigCreateOutcomeUnknown(err) {
			return "", errs.WrapErrorf(err, errs.DefaultErrorMsg, datasetId, action, errs.AlibabaCloudSdkGoERROR)
		}
		// The server may have persisted the create before the response was
		// lost. Only the id echoed by a successful response proves ownership;
		// for an unknown outcome, report any config that appeared after the
		// snapshot for manual import or cleanup rather than adopting one.
		newIds, inspectErr := s.inspectNewDatasetJobConfigIdsContext(ctx, workspaceId, datasetId, knownConfigs, knownErr)
		if inspectErr != nil {
			return "", errs.WrapErrorf(fmt.Errorf("%v; the create outcome is unknown and listing the dataset for new configs failed: %v", err, inspectErr), errs.DefaultErrorMsg, datasetId, action, errs.AlibabaCloudSdkGoERROR)
		}
		if len(newIds) == 0 {
			return "", errs.WrapErrorf(fmt.Errorf("%v; the create outcome is unknown and no new config was visible in the inspection listing, but the server may still complete the request; inspect the dataset before retrying to avoid duplicate creation", err), errs.DefaultErrorMsg, datasetId, action, errs.AlibabaCloudSdkGoERROR)
		}
		return "", errs.WrapErrorf(fmt.Errorf("%v; the create outcome is unknown and new config(s) %v appeared after the pre-create snapshot; inspect them and import the one this create made or delete it before retrying", err, newIds), errs.DefaultErrorMsg, datasetId, action, errs.AlibabaCloudSdkGoERROR)
	}
	if rawId, ok := response["DatasetJobConfigId"].(string); ok && rawId != "" {
		return rawId, nil
	}
	// A success response without an id cannot be attributed to an object
	// either; report new ids for manual inspection instead of guessing.
	newIds, inspectErr := s.inspectNewDatasetJobConfigIdsContext(ctx, workspaceId, datasetId, knownConfigs, knownErr)
	if inspectErr != nil {
		return "", errs.WrapErrorf(fmt.Errorf("the create response had no DatasetJobConfigId and listing the dataset for new configs failed: %v", inspectErr), errs.DefaultErrorMsg, datasetId, action, errs.ProviderERROR)
	}
	if len(newIds) == 0 {
		return "", errs.WrapErrorf(fmt.Errorf("the create response had no DatasetJobConfigId and no config appeared after the pre-create snapshot, so the created id is unknown"), errs.DefaultErrorMsg, datasetId, action, errs.ProviderERROR)
	}
	return "", errs.WrapErrorf(fmt.Errorf("the create response had no DatasetJobConfigId; new config(s) %v appeared after the pre-create snapshot, inspect them and import the one this create made instead of guessing its identity", newIds), errs.DefaultErrorMsg, datasetId, action, errs.ProviderERROR)
}

func (s *Service) UpdateDatasetJobConfigContext(ctx context.Context, id string, body map[string]interface{}) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return errs.WrapError(err)
	}
	action := datasetJobConfigItemPath(parts[1], parts[2])
	// UpdateDatasetJobConfig replaces the stored configuration with the full
	// body it receives, so every mutable field is sent on each call.
	response, err := helper.RetryWithPolicy(ctx, datasetJobConfigCallTimeout(ctx, datasetJobConfigWriteTimeout), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RoaPut("AIWorkSpace", "2021-02-04", action, nil, nil, body, false)
	})
	logs.AddDebug(action, datasetJobConfigRedactResponse(response), datasetJobConfigRedactBody(body))
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func (s *Service) DeleteDatasetJobConfigContext(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	parts, err := helper.ParseResourceId(id, 3)
	if err != nil {
		return errs.WrapError(err)
	}
	query := map[string]*string{
		"WorkspaceId": helper.StringPointer(parts[0]),
	}
	action := datasetJobConfigItemPath(parts[1], parts[2])
	response, err := helper.RetryWithPolicy(ctx, datasetJobConfigCallTimeout(ctx, datasetJobConfigWriteTimeout), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RoaDelete("AIWorkSpace", "2021-02-04", action, query, nil, nil, false)
	})
	logs.AddDebug(action, datasetJobConfigRedactResponse(response), query)
	if err == nil {
		return nil
	}
	// A refused delete and a completed delete can carry the same error code;
	// settle the outcome with independent evidence instead of the error alone.
	if gone, workspaceErr := s.workspaceGoneContext(ctx, parts[0]); workspaceErr == nil && gone {
		return nil
	}
	if errs.IsExpectedErrors(err, []string{"201300002", "201300003"}) {
		if gone, datasetErr := s.paiDatasetGoneContext(ctx, parts[0], parts[1]); datasetErr == nil && gone {
			return nil
		}
	}
	_, found, lookupErr := s.lookupDatasetJobConfigContext(ctx, parts[0], parts[1], parts[2])
	if lookupErr != nil {
		return errs.WrapErrorf(fmt.Errorf("%v; proving deletion via dataset/config listings failed: %v", err, lookupErr), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if !found {
		return nil
	}
	return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
}

// DatasetJobConfigStateRefreshFuncContext converges a destroy to
// the "gone" empty status; a config that is still listed keeps the refresh
// pending until the caller's budget expires.
func (s *Service) DatasetJobConfigStateRefreshFuncContext(ctx context.Context, id string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.DescribeDatasetJobConfigContext(ctx, id)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				// A nil interface (not a typed nil map) is what lets the
				// empty-target wait treat this refresh as the gone terminal.
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		return object, "Available", nil
	}
}
