package paiworkspace

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	configProduct = "AIWorkSpace"
	configVersion = "2021-02-04"
	configIDSep   = ":"
)

// configLabel is one element of the API Labels array (Key/Value).
type configLabel struct {
	Key   string
	Value string
}

// configID joins the three identity parts of a workspace config. CategoryName
// and ConfigKey are validated to exclude the separator, so the joined ID parses
// back losslessly.
func configID(workspaceId, categoryName, configKey string) string {
	return strings.Join([]string{workspaceId, categoryName, configKey}, configIDSep)
}

// parseConfigID splits a composite ID back into its three identity parts.
func parseConfigID(id string) (workspaceId, categoryName, configKey string, ok bool) {
	parts := strings.Split(id, configIDSep)
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", false
	}
	return parts[0], parts[1], parts[2], true
}

// DescribeConfig reads a workspace configuration by its composite ID. A
// configuration that no longer exists is reported as a NotFound error so Read
// and CheckDestroy can both recognize the absence; every other error is
// returned as-is.
func DescribeConfig(ctx context.Context, client *tfclient.AliyunClient, id string, timeout time.Duration) (map[string]interface{}, error) {
	workspaceId, categoryName, configKey, ok := parseConfigID(id)
	if !ok {
		return nil, fmt.Errorf("invalid PAI Workspace Config id %q: expected <workspace_id>:<category_name>:<config_key>", id)
	}

	action := fmt.Sprintf("/api/v1/workspaces/%s/config", url.PathEscape(workspaceId))
	query := map[string]*string{
		"CategoryName": helper.StringPointer(categoryName),
		"ConfigKey":    helper.StringPointer(configKey),
		// Verbose makes GetConfig return the Labels array; without it the
		// response omits the user-managed labels.
		"Verbose": helper.StringPointer("true"),
	}

	// Bind the HTTP exchange to the effective read budget so a blocking GET is
	// aborted at the operation deadline or on cancellation, while one request
	// per attempt keeps RetryWithPolicy the single owner of retries. A zero or
	// negative configured timeout follows the official accessor value and
	// expires immediately, matching the Create/Update/Delete context budgets.
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(requestCtx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RoaWithContext(requestCtx, "GET", configProduct, configVersion, action, query, nil, nil)
	})
	if logs.DebugOn() {
		logs.AddDebug(action, response, query)
	}
	if err != nil {
		if isConfigNotExist(err) {
			return nil, notFoundConfig(id, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if response == nil {
		return nil, notFoundConfig(id, response)
	}
	// DeleteConfig is a soft delete: GetConfig keeps returning the record with
	// IsDeleted=true after the entry is removed. Treat it as absent so Read
	// drops the resource and Create can recreate the key.
	if configResponseDeleted(response) {
		return nil, notFoundConfig(id, response)
	}
	// A configuration that exists always echoes its identity key. GetConfig
	// returns the object directly, so an absent configuration that the gateway
	// still answers 200 with surfaces as an empty ConfigKey.
	if key, _ := response["ConfigKey"].(string); key == "" {
		return nil, notFoundConfig(id, response)
	}
	return response, nil
}

// configResponseDeleted reports whether a GetConfig response carries the soft
// delete marker PAI keeps after DeleteConfig.
func configResponseDeleted(response map[string]interface{}) bool {
	switch value := response["IsDeleted"].(type) {
	case bool:
		return value
	case string:
		return strings.EqualFold(value, "true")
	}
	return false
}

// PutConfig creates or updates a workspace configuration through UpdateConfig,
// which is an upsert: the API has no separate create operation. The full
// configuration is always sent; UpdateConfig updates the addressed entry and
// merges Labels instead of removing labels absent from the request.
func PutConfig(ctx context.Context, client *tfclient.AliyunClient, id, workspaceId, categoryName, configKey, configValue string, labels []configLabel, timeout time.Duration) error {
	action := fmt.Sprintf("/api/v1/workspaces/%s/config", url.PathEscape(workspaceId))
	body := map[string]interface{}{
		"ConfigKey":    configKey,
		"ConfigValue":  configValue,
		"CategoryName": categoryName,
		"Labels":       expandConfigLabels(labels),
	}

	// Do not send a write on a context that is already cancelled.
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %w", err, errConfigWriteNotSent)
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, configWritePolicy(), func() (map[string]interface{}, error) {
		// RoaWithContext binds the HTTP exchange to the operation context, so
		// the deadline or a cancellation aborts a request that is still in
		// flight instead of leaving it running under the SDK HTTP timeout. One
		// request per attempt keeps RetryWithPolicy the single retry owner.
		return client.RoaWithContext(ctx, "PUT", configProduct, configVersion, action, nil, nil, body)
	})
	if logs.DebugOn() {
		logs.AddDebug(action, response, body)
	}
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// DeleteConfig removes a workspace configuration. DeleteConfig path carries
// WorkspaceId and ConfigKey, while CategoryName travels in the query. An entry
// that is already gone counts as a successful delete.
func DeleteConfig(ctx context.Context, client *tfclient.AliyunClient, id, workspaceId, categoryName, configKey string, timeout time.Duration) error {
	// Escape the key so a reserved character cannot change the request route.
	action := fmt.Sprintf("/api/v1/workspaces/%s/configs/%s", url.PathEscape(workspaceId), url.PathEscape(configKey))
	query := map[string]*string{
		"CategoryName": helper.StringPointer(categoryName),
	}

	// Do not send a write on a context that is already cancelled.
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %w", err, errConfigWriteNotSent)
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, configWritePolicy(), func() (map[string]interface{}, error) {
		// RoaWithContext binds the HTTP exchange to the operation context so an
		// abandoned delete cannot keep running after the deadline.
		return client.RoaWithContext(ctx, "DELETE", configProduct, configVersion, action, query, nil, nil)
	})
	if logs.DebugOn() {
		logs.AddDebug(action, response, query)
	}
	if err != nil {
		if isConfigNotExist(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// errConfigWriteNotSent marks a write refused before any request was sent
// because the operation context had already ended. No server-side write can
// exist, so the caller must not reconcile an outcome.
var errConfigWriteNotSent = stderrors.New("config write not sent: context already done")

// configWriteTransportRetries caps how often one write repeats a ROA transport
// failure, matching the transient infrastructure retry budget of the standard
// write policy.
const configWriteTransportRetries = 3

// configWritePolicy extends the standard write policy with a bounded retry for
// ROA transport failures, which the shared classifier does not recognize by
// type. Transport errors the shared classifier already routes to the transient
// infrastructure budget are left there, so one persistent transport error
// spends exactly one budget instead of a custom budget followed by a transient
// one. Context cancellation and the deadline still stop the retry loop.
func configWritePolicy() helper.RetryPolicy {
	transportRetries := 0
	return helper.DefaultWritePolicy().WithExtraRetryable(func(err error) bool {
		var transportErr *tfclient.RoaTransportError
		if !stderrors.As(err, &transportErr) {
			return false
		}
		if stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded) {
			return false
		}
		if helper.ClassifyRetryError(err, nil) == helper.RetryClassTransientInfra {
			return false
		}
		if transportRetries >= configWriteTransportRetries {
			return false
		}
		transportRetries++
		return true
	})
}

func notFoundConfig(id string, response map[string]interface{}) error {
	return errs.WrapErrorf(errs.NotFoundErr("PaiWorkspaceConfig", id), errs.NotFoundMsg, response)
}

// configNotExistCodes are the AIWorkSpace codes that signal the workspace, and
// therefore its configuration, no longer exists. 100400027 ("Workspace not
// exists") was observed on GetConfig and GetWorkspace for a missing workspace.
// 100700008 ("No permission.") is deliberately excluded: it means the caller
// lacks permission in the workspace, not that the configuration is absent, and
// treating it as absence would remove a live configuration from state and turn
// a refused delete into a false success. Config absence in an existing
// workspace is reported as an empty ConfigKey on a 200 response.
var configNotExistCodes = []string{"100400027"}

// isConfigNotExist reports whether err means the configuration is gone: one of
// the verified AIWorkSpace not-found codes. A bare HTTP 404 or "not found"
// message is not enough because permission and member errors can also surface
// as 404.
func isConfigNotExist(err error) bool {
	if err == nil {
		return false
	}
	return errs.IsExpectedErrors(err, configNotExistCodes)
}
