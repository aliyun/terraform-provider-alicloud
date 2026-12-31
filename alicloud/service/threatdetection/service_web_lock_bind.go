package threatdetection

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	webLockBindStatusOn  = "on"
	webLockBindStatusOff = "off"

	webLockBindWaitRetrying = "retrying"
	webLockBindWaitExists   = "exists"

	webLockBindReadBudget   = 5 * time.Minute
	webLockBindPollInterval = 3 * time.Second

	webLockBindConfigMaxPages = 100
)

// webLockBindConfigSelector carries the configuration recorded in state so a
// delete can identify its own configuration even when another configuration
// with the same directory exists (for example during a create_before_destroy
// replacement).
type webLockBindConfigSelector struct {
	Dir               string
	Mode              string
	DefenceMode       string
	LocalBackupDir    string
	ExclusiveDir      string
	ExclusiveFile     string
	ExclusiveFileType string
	InclusiveFileType string
	Status            string
}

// DescribeWebLockBind returns the binding state and protection configuration
// of the server identified by uuid. When the server has more than one Web Lock
// configuration this method cannot select one and returns an error; callers
// that know the protected directory use DescribeWebLockBindContext instead.
func (s *SasService) DescribeWebLockBind(id string, dirs ...string) (object map[string]interface{}, err error) {
	dir := ""
	if len(dirs) > 0 {
		dir = dirs[0]
	}
	ctx, cancel := context.WithTimeout(context.Background(), webLockBindReadBudget)
	defer cancel()
	deadline, _ := ctx.Deadline()
	return s.DescribeWebLockBindContext(ctx, id, dir, deadline)
}

// DescribeWebLockBindContext reads the binding state and the protection
// configuration selected by dir. DescribeWebLockBindList reports only the
// binding state (Uuid, Status, ...), so the configuration fields (Dir, Mode,
// DefenceMode, LocalBackupDir, Exclusive*, Inclusive*) are read from
// DescribeWebLockConfigList and matched by the protected directory instead of
// taking an arbitrary first entry of the same Uuid.
func (s *SasService) DescribeWebLockBindContext(ctx context.Context, id, dir string, deadline time.Time) (map[string]interface{}, error) {
	bind, err := s.describeWebLockBindStatusWithin(ctx, id, deadline)
	if err != nil {
		return nil, err
	}
	config, err := s.describeWebLockBindConfigWithin(ctx, id, dir, deadline)
	if err != nil {
		// A missing configuration entry means the resource no longer exists,
		// even while the server-level binding is still reported.
		return nil, err
	}
	object := make(map[string]interface{}, len(bind)+len(config)+1)
	for k, v := range config {
		object[k] = v
	}
	// The binding response is authoritative for the fields it reports
	// (especially Status), so it is applied over the configuration.
	for k, v := range bind {
		object[k] = v
	}
	object["Uuid"] = id
	return object, nil
}

func (s *SasService) describeWebLockBindStatusWithin(ctx context.Context, id string, deadline time.Time) (map[string]interface{}, error) {
	action := "DescribeWebLockBindList"
	const pageSize = 50
	var lastResponse map[string]interface{}
	total := 0
	scanned := 0
	for page := 1; page <= webLockBindConfigMaxPages; page++ {
		request := map[string]interface{}{
			"Uuid":        id,
			"CurrentPage": page,
			"PageSize":    pageSize,
		}
		response, err := s.webLockBindRpcPost(ctx, action, request, helper.DefaultReadPolicy(), deadline)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
		lastResponse = response
		if pageTotal := webLockBindTotalCount(response); pageTotal > total {
			total = pageTotal
		}
		items, _ := response["BindList"].([]interface{})
		scanned += len(items)
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if fmt.Sprint(item["Uuid"]) == id {
				return item, nil
			}
		}
		if len(items) == 0 || len(items) < pageSize {
			break
		}
		if total > 0 && page*pageSize >= total {
			break
		}
	}
	if total > scanned {
		return nil, fmt.Errorf("DescribeWebLockBindList reported TotalCount=%d but only %d bindings could be read; refusing to judge binding presence from an incomplete list", total, scanned)
	}
	return nil, errs.WrapErrorf(errs.NotFoundErr("WebLockBind", id), errs.NotFoundMsg, lastResponse)
}

func (s *SasService) listWebLockConfigsWithin(ctx context.Context, uuid string, deadline time.Time) ([]map[string]interface{}, error) {
	call := func(action string, request map[string]interface{}) (map[string]interface{}, error) {
		return s.webLockBindRpcPost(ctx, action, request, helper.DefaultReadPolicy(), deadline)
	}
	return listWebLockConfigs(uuid, call)
}

type webLockBindConfigCall func(action string, request map[string]interface{}) (map[string]interface{}, error)

var webLockBindRpcPostOverride func(context.Context, string, map[string]interface{}, helper.RetryPolicy, time.Time) (map[string]interface{}, error)

// listWebLockConfigs reads the configurations of a server in a single request
// and reconciles the response against the service-reported TotalCount. The
// public DescribeWebLockConfigList contract does not declare pagination
// parameters, so no CurrentPage/PageSize is sent; a response reporting more
// configurations than it returned is an error rather than a silently
// truncated set (absence is never judged from a partial list).
func listWebLockConfigs(uuid string, call webLockBindConfigCall) ([]map[string]interface{}, error) {
	response, err := call("DescribeWebLockConfigList", map[string]interface{}{"Uuid": uuid})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, uuid, "DescribeWebLockConfigList", errs.AlibabaCloudSdkGoERROR)
	}
	configs := webLockBindConfigListFromResponse(response, uuid)
	if total := webLockBindTotalCount(response); total > len(configs) {
		return nil, fmt.Errorf("DescribeWebLockConfigList reported TotalCount=%d for server %s but only %d configurations were returned; refusing to judge configuration presence from an incomplete list", total, uuid, len(configs))
	}
	return configs, nil
}

func webLockBindConfigListFromResponse(response map[string]interface{}, uuid string) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	if items, ok := response["ConfigList"].([]interface{}); ok {
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if uuid == "" || fmt.Sprint(item["Uuid"]) == uuid {
				result = append(result, item)
			}
		}
	}
	return result
}

func webLockBindTotalCount(response map[string]interface{}) int {
	raw, ok := response["TotalCount"]
	if !ok || raw == nil {
		return 0
	}
	switch value := raw.(type) {
	case int:
		if value >= 0 {
			return value
		}
	case int64:
		if value >= 0 {
			return int(value)
		}
	case float64:
		if value >= 0 && value == math.Trunc(value) {
			return int(value)
		}
	case json.Number:
		if n, err := value.Int64(); err == nil && n >= 0 {
			return int(n)
		}
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && n >= 0 {
			return n
		}
	}
	return 0
}

func (s *SasService) FindWebLockBindConfig(ctx context.Context, uuid, dir string, deadline time.Time) (map[string]interface{}, error) {
	configs, err := s.listWebLockConfigsWithin(ctx, uuid, deadline)
	if err != nil {
		return nil, err
	}
	wanted := webLockBindNormalizeDir(dir)
	for _, item := range configs {
		if webLockBindNormalizeDir(fmt.Sprint(item["Dir"])) == wanted {
			return item, nil
		}
	}
	return nil, nil
}

func (s *SasService) describeWebLockBindConfigWithin(ctx context.Context, uuid, dir string, deadline time.Time) (map[string]interface{}, error) {
	configs, err := s.listWebLockConfigsWithin(ctx, uuid, deadline)
	if err != nil {
		return nil, err
	}
	if len(configs) == 0 {
		return nil, webLockBindConfigNotFound(uuid)
	}
	if dir != "" {
		wanted := webLockBindNormalizeDir(dir)
		for _, item := range configs {
			if webLockBindNormalizeDir(fmt.Sprint(item["Dir"])) == wanted {
				return item, nil
			}
		}
		return nil, webLockBindConfigNotFound(uuid)
	}
	if len(configs) == 1 {
		return configs[0], nil
	}
	return nil, fmt.Errorf("server %s has %d Web Lock configurations; import the resource as <uuid>:<dir> to select one", uuid, len(configs))
}

func webLockBindConfigNotFound(uuid string) error {
	return errs.WrapErrorf(errs.NotFoundErr("WebLockConfig", uuid), errs.NotFoundMsg, uuid)
}

// webLockBindNormalizeDir canonicalizes a directory list for comparison: the
// service appends a trailing slash to every stored directory, so "/data" and
// "/data/" name the same configuration.
func webLockBindNormalizeDir(raw string) string {
	parts := strings.Split(raw, ",")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		for len(part) > 1 && strings.HasSuffix(part, "/") {
			part = strings.TrimSuffix(part, "/")
		}
		parts[i] = part
	}
	return strings.Join(parts, ",")
}

// StartWebLockBind creates the protection binding. ModifyWebLockStart carries
// no idempotency token, so it is sent under the non-idempotent policy: only
// throttling rejections are retried, a transport failure is not replayed to
// avoid creating a duplicate binding.
func (s *SasService) StartWebLockBind(ctx context.Context, request map[string]interface{}, deadline time.Time) error {
	action := "ModifyWebLockStart"
	if _, err := s.webLockBindRpcPost(ctx, action, request, helper.NonIdempotentWritePolicy(), deadline); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, fmt.Sprint(request["Uuid"]), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func (s *SasService) CreateWebLockConfig(ctx context.Context, request map[string]interface{}, deadline time.Time) error {
	action := "ModifyWebLockCreateConfig"
	if _, err := s.webLockBindRpcPost(ctx, action, request, helper.NonIdempotentWritePolicy(), deadline); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, fmt.Sprint(request["Uuid"]), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// webLockBindStartOutcomeUnknown reports whether a failed ModifyWebLockStart
// may still have taken effect. Only proven non-executions (request never sent,
// explicit rejection, or a decoded 4xx business rejection) are definite; 5xx
// responses, server-error business codes carried by a 2xx body, unreadable
// responses and transport/deadline failures leave the outcome unknown and
// justify a remote lookup.
func webLockBindStartOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	for err != nil {
		if stderrors.Is(err, tfclient.ErrRpcRequestNotSent) || stderrors.Is(err, tfclient.ErrRpcRejectedResponse) {
			return false
		}
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		break
	}
	if stderrors.Is(err, tfclient.ErrUnreadableResponse) || stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled) || stderrors.Is(err, io.EOF) {
		return true
	}
	var urlErr *url.Error
	if stderrors.As(err, &urlErr) {
		return true
	}
	var opErr *net.OpError
	if stderrors.As(err, &opErr) {
		return true
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		// NeedBuy has a demonstrated side effect: ModifyWebLockStart can
		// reject with 400 NeedBuy while the configuration was created, so this
		// business code is ambiguous and must be reconciled by lookup, unlike
		// other decoded 4xx business rejections.
		if tea.StringValue(sdkErr.Code) == "NeedBuy" {
			return true
		}
		status := tea.IntValue(sdkErr.StatusCode)
		if status >= 400 && status < 500 {
			return false
		}
	}
	class := helper.ClassifyRetryError(err, nil)
	return class == helper.RetryClassTransientInfra || class == helper.RetryClassServer5xx
}

// FindWebLockBindConfigForAdopt looks for the configuration of the protected
// directory after an ambiguous ModifyWebLockStart failure. Only callers that
// proved the outcome unknown may adopt, and the caller still verifies that the
// remote configuration matches the planned one.
func (s *SasService) FindWebLockBindConfigForAdopt(ctx context.Context, uuid, dir string, deadline time.Time) (map[string]interface{}, error) {
	budget := time.Until(deadline)
	if budget <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, context.DeadlineExceeded
	}
	policy := helper.DefaultReadPolicy().WithExtraRetryable(errs.IsProviderNotFound)
	policy.InitialBackoff = 2 * time.Second
	policy.BackoffStep = 2 * time.Second
	policy.MaxBackoff = 5 * time.Second
	wanted := webLockBindNormalizeDir(dir)
	call := func(action string, request map[string]interface{}) (map[string]interface{}, error) {
		return s.webLockBindRpcPostAttempt(ctx, action, request)
	}
	return helper.RetryWithPolicy(ctx, budget, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		configs, err := listWebLockConfigs(uuid, call)
		if err != nil {
			return nil, err
		}
		for _, item := range configs {
			if webLockBindNormalizeDir(fmt.Sprint(item["Dir"])) == wanted {
				return item, nil
			}
		}
		return nil, webLockBindConfigNotFound(uuid)
	})
}

// webLockBindRpcPostAttempt performs one RPC attempt; callers that already run
// inside helper.RetryWithPolicy use it to avoid stacking retry layers.
func (s *SasService) webLockBindRpcPostAttempt(ctx context.Context, action string, request map[string]interface{}) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	response, err := s.client.RpcPostWithContext(ctx, "Sas", "2018-12-03", action, map[string]interface{}{}, request)
	logs.AddDebug(action, response, request)
	return response, err
}

// SetWebLockBindStatus turns protection on or off in place. lang, when not
// empty, is the request/response language of ModifyWebLockStatus.
func (s *SasService) SetWebLockBindStatus(ctx context.Context, id, status, lang string, deadline time.Time) error {
	action := "ModifyWebLockStatus"
	request := map[string]interface{}{
		"Uuid":   id,
		"Status": status,
	}
	if lang != "" {
		request["Lang"] = lang
	}
	if _, err := s.webLockBindRpcPost(ctx, action, request, helper.DefaultWritePolicy(), deadline); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// DeleteWebLockConfig removes one protected directory configuration by its
// configuration Id instead of unbinding the whole server, so other Web Lock
// configurations on the same server are preserved.
func (s *SasService) DeleteWebLockConfig(ctx context.Context, uuid string, configID interface{}, deadline time.Time) error {
	action := "ModifyWebLockDeleteConfig"
	request := map[string]interface{}{
		"Uuid": uuid,
		"Id":   configID,
	}
	if _, err := s.webLockBindRpcPost(ctx, action, request, helper.DefaultWritePolicy(), deadline); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, uuid, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// UnbindWebLockBind removes the server-level binding. A protection that is
// still on is rejected by the service, so callers turn it off first.
func (s *SasService) UnbindWebLockBind(ctx context.Context, id string, deadline time.Time) error {
	action := "ModifyWebLockUnbind"
	request := map[string]interface{}{
		"Uuid": id,
	}
	if _, err := s.webLockBindRpcPost(ctx, action, request, helper.DefaultWritePolicy(), deadline); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// DeleteWebLockBind removes the configuration selected by selector and, only
// when no other configuration remains on the server, the server-level binding.
// When the service requires protection to be off to delete a directory while
// other configurations remain, the original server-level status is restored
// afterwards so the shared switch is left as it was.
func (s *SasService) DeleteWebLockBind(ctx context.Context, uuid string, selector webLockBindConfigSelector, lang string, deadline time.Time) error {
	configs, err := s.listWebLockConfigsWithin(ctx, uuid, deadline)
	if err != nil {
		return err
	}
	target, err := webLockBindSelectConfig(configs, uuid, selector)
	if err != nil {
		return err
	}
	if target == nil {
		if len(configs) == 0 {
			return s.cleanupWebLockBindIfEmpty(ctx, uuid, lang, deadline)
		}
		// A previous destroy removed the configuration but failed to restore
		// the shared protection status; finish that restore when the recorded
		// status was on.
		if selector.Status == webLockBindStatusOn {
			return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
		}
		return nil
	}
	configID, err := webLockBindConfigID(target)
	if err != nil {
		return err
	}
	deleteErr := s.DeleteWebLockConfig(ctx, uuid, configID, deadline)
	if deleteErr != nil {
		if remaining, listErr := s.listWebLockConfigsWithin(ctx, uuid, deadline); listErr == nil && !webLockBindConfigPresent(remaining, target) {
			deleteErr = nil
		}
	}
	if deleteErr != nil && webLockBindIsProtectionOnError(deleteErr) {
		wasOn, offErr := s.disableWebLockProtectionForDelete(ctx, uuid, lang, deadline)
		if offErr != nil {
			return webLockBindRestoreProtectionAfterDeleteFailure(wasOn, offErr, func() error {
				return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
			})
		}
		deleteErr = s.DeleteWebLockConfig(ctx, uuid, configID, deadline)
		if deleteErr != nil {
			if remaining, listErr := s.listWebLockConfigsWithin(ctx, uuid, deadline); listErr == nil && !webLockBindConfigPresent(remaining, target) {
				deleteErr = nil
			}
		}
		// Restore the shared status only when a configuration still needs
		// protection (other configurations remain, or the delete failed and
		// the target still exists). Restoring on when the last configuration
		// was removed would hit DefenceEmptyConfig and fail a successful
		// destroy; that path continues to cleanup/unbind instead.
		if wasOn {
			remaining, listErr := s.listWebLockConfigsWithin(ctx, uuid, deadline)
			if listErr != nil {
				cause := listErr
				if deleteErr != nil {
					cause = fmt.Errorf("%v; listing configurations to restore protection failed: %w", deleteErr, listErr)
				}
				return webLockBindRestoreProtectionAfterDeleteFailure(wasOn, cause, func() error {
					return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
				})
			}
			if webLockBindShouldRestoreProtection(remaining) {
				if restoreErr := s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline); restoreErr != nil {
					if deleteErr != nil {
						return fmt.Errorf("%v; restoring the server-level protection status failed: %w", deleteErr, restoreErr)
					}
					return restoreErr
				}
			}
		}
	}
	if deleteErr != nil && webLockBindIsLastConfigError(deleteErr) {
		remaining, listErr := s.listWebLockConfigsWithin(ctx, uuid, deadline)
		if listErr != nil {
			return listErr
		}
		if !webLockBindConfigPresent(remaining, target) {
			deleteErr = nil
		} else if len(remaining) > 1 {
			// Another configuration appeared after the first list: retry the
			// targeted delete instead of unbinding the whole server.
			deleteErr = s.DeleteWebLockConfig(ctx, uuid, configID, deadline)
			if deleteErr != nil {
				if after, afterErr := s.listWebLockConfigsWithin(ctx, uuid, deadline); afterErr == nil && !webLockBindConfigPresent(after, target) {
					deleteErr = nil
				}
			}
			if deleteErr != nil {
				return deleteErr
			}
		} else {
			wasOn, offErr := s.disableWebLockProtectionForDelete(ctx, uuid, lang, deadline)
			if offErr != nil {
				return webLockBindRestoreProtectionAfterDeleteFailure(wasOn, offErr, func() error {
					return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
				})
			}
			if unbindErr := s.UnbindWebLockBind(ctx, uuid, deadline); unbindErr != nil {
				if webLockBindIsInvalidBindError(unbindErr) || errs.IsProviderNotFound(unbindErr) {
					return s.confirmWebLockConfigRemoved(ctx, uuid, configID, target, selector, deadline)
				}
				if _, readErr := s.describeWebLockBindStatusWithin(ctx, uuid, deadline); readErr != nil && errs.IsProviderNotFound(readErr) {
					return s.confirmWebLockConfigRemoved(ctx, uuid, configID, target, selector, deadline)
				}
				return webLockBindRestoreProtectionAfterDeleteFailure(wasOn, unbindErr, func() error {
					return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
				})
			}
			if err := s.WaitWebLockBindGone(ctx, uuid, deadline); err != nil {
				return err
			}
			return s.WaitWebLockBindConfigGone(ctx, uuid, target, selector, deadline)
		}
	}
	if deleteErr != nil {
		return deleteErr
	}
	if err := s.WaitWebLockBindConfigGone(ctx, uuid, target, selector, deadline); err != nil {
		return err
	}
	remaining, err := s.listWebLockConfigsWithin(ctx, uuid, deadline)
	if err != nil {
		return err
	}
	if len(remaining) == 0 {
		return s.cleanupWebLockBindIfEmpty(ctx, uuid, lang, deadline)
	}
	return nil
}

// confirmWebLockConfigRemoved verifies that the targeted configuration is gone
// after a tolerated unbind result (binding already absent); a residual
// configuration is removed by its own Id or reported as an error, so a delete
// never succeeds while the configuration it owns still exists remotely.
func (s *SasService) confirmWebLockConfigRemoved(ctx context.Context, uuid string, configID interface{}, target map[string]interface{}, selector webLockBindConfigSelector, deadline time.Time) error {
	remaining, err := s.listWebLockConfigsWithin(ctx, uuid, deadline)
	if err != nil {
		return err
	}
	if !webLockBindConfigPresent(remaining, target) {
		return nil
	}
	if err := s.DeleteWebLockConfig(ctx, uuid, configID, deadline); err != nil {
		if after, listErr := s.listWebLockConfigsWithin(ctx, uuid, deadline); listErr == nil && !webLockBindConfigPresent(after, target) {
			return nil
		}
		return err
	}
	return s.WaitWebLockBindConfigGone(ctx, uuid, target, selector, deadline)
}

func webLockBindSelectConfig(configs []map[string]interface{}, uuid string, selector webLockBindConfigSelector) (map[string]interface{}, error) {
	if len(configs) == 0 {
		return nil, nil
	}
	dir := selector.Dir
	if dir == "" {
		if len(configs) == 1 {
			return configs[0], nil
		}
		return nil, fmt.Errorf("server %s has %d Web Lock configurations; cannot determine which one to remove without the protected directory", uuid, len(configs))
	}
	wanted := webLockBindNormalizeDir(dir)
	candidates := make([]map[string]interface{}, 0, len(configs))
	for _, item := range configs {
		if webLockBindNormalizeDir(fmt.Sprint(item["Dir"])) == wanted {
			candidates = append(candidates, item)
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	matched := make([]map[string]interface{}, 0, len(candidates))
	for _, item := range candidates {
		if webLockBindConfigMatchesSelector(item, selector) {
			matched = append(matched, item)
		}
	}
	if len(matched) == 1 {
		return matched[0], nil
	}
	if len(matched) == 0 {
		return nil, fmt.Errorf("server %s has %d Web Lock configurations for directory %q and none matches the configuration recorded in state; refusing to remove an ambiguous configuration", uuid, len(candidates), dir)
	}
	return nil, fmt.Errorf("server %s has %d Web Lock configurations matching the configuration recorded in state for directory %q; refusing to remove an ambiguous configuration", uuid, len(matched), dir)
}

func webLockBindConfigMatchesSelector(item map[string]interface{}, selector webLockBindConfigSelector) bool {
	if selector.Dir == "" || webLockBindNormalizeDir(fmt.Sprint(item["Dir"])) != webLockBindNormalizeDir(selector.Dir) {
		return false
	}
	return webLockBindValueString(item["Mode"]) == selector.Mode &&
		webLockBindValueString(item["DefenceMode"]) == selector.DefenceMode &&
		webLockBindValueString(item["LocalBackupDir"]) == selector.LocalBackupDir &&
		webLockBindDecodedString(item["ExclusiveDir"]) == selector.ExclusiveDir &&
		webLockBindDecodedString(item["ExclusiveFile"]) == selector.ExclusiveFile &&
		webLockBindValueString(item["ExclusiveFileType"]) == selector.ExclusiveFileType &&
		webLockBindValueString(item["InclusiveFileType"]) == selector.InclusiveFileType
}

func webLockBindConfigPresent(configs []map[string]interface{}, target map[string]interface{}) bool {
	targetID := webLockBindValueString(target["Id"])
	targetDir := webLockBindNormalizeDir(fmt.Sprint(target["Dir"]))
	for _, item := range configs {
		if targetID != "" {
			if webLockBindValueString(item["Id"]) == targetID {
				return true
			}
			continue
		}
		if targetDir != "" && webLockBindNormalizeDir(fmt.Sprint(item["Dir"])) == targetDir {
			return true
		}
	}
	return false
}

func webLockBindTargetGone(configs []map[string]interface{}, target map[string]interface{}, selector webLockBindConfigSelector) bool {
	if targetID := webLockBindValueString(target["Id"]); targetID != "" {
		for _, item := range configs {
			if webLockBindValueString(item["Id"]) == targetID {
				return false
			}
		}
		return true
	}
	for _, item := range configs {
		if webLockBindConfigMatchesSelector(item, selector) {
			return false
		}
	}
	return true
}

// webLockBindShouldRestoreProtection reports whether the shared server-level
// protection should be turned back on after a temporary disable for a delete:
// only while at least one configuration remains on the server. Removing the
// last configuration skips restoring (the server has no configuration to
// protect and cleanup unbinds it).
func webLockBindShouldRestoreProtection(remaining []map[string]interface{}) bool {
	return len(remaining) > 0
}

func webLockBindConfigID(item map[string]interface{}) (interface{}, error) {
	raw := item["Id"]
	if raw == nil {
		return nil, fmt.Errorf("the Web Lock configuration response has no Id")
	}
	text := strings.TrimSpace(fmt.Sprint(raw))
	if text == "" || text == "<nil>" {
		return nil, fmt.Errorf("the Web Lock configuration response has an empty Id")
	}
	if n, err := strconv.ParseInt(text, 10, 64); err == nil {
		return n, nil
	}
	if f, err := strconv.ParseFloat(text, 64); err == nil && f == math.Trunc(f) {
		return int64(f), nil
	}
	return nil, fmt.Errorf("unexpected Web Lock configuration Id %q", text)
}

func webLockBindValueString(raw interface{}) string {
	if raw == nil {
		return ""
	}
	text := strings.TrimSpace(fmt.Sprint(raw))
	if text == "<nil>" {
		return ""
	}
	return text
}

func webLockBindDecodedString(raw interface{}) string {
	value := webLockBindDecodeListParam(raw)
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

// webLockBindErrorCode returns the exact business error code of an API error,
// unwrapping the provider error wrappers. Substring and prefix matching are
// deliberately avoided: a different code that merely contains these words must
// not send the delete flow into a destructive branch.
func webLockBindErrorCode(err error) string {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return strings.TrimSpace(tea.StringValue(sdkErr.Code))
		}
		var coded interface{ ErrorCode() string }
		if stderrors.As(err, &coded) {
			return strings.TrimSpace(coded.ErrorCode())
		}
		return ""
	}
	return ""
}

func webLockBindHasErrorCode(err error, codes ...string) bool {
	return errs.IsExpectedErrorCodes(webLockBindErrorCode(err), codes)
}

func webLockBindIsProtectionOnError(err error) bool {
	return webLockBindHasErrorCode(err, "StillOn")
}

func webLockBindIsLastConfigError(err error) bool {
	return webLockBindHasErrorCode(err, "DefenceAtLeastOneConfig")
}

func webLockBindIsBindingExistsError(err error) bool {
	return webLockBindHasErrorCode(err, "BindDataExist")
}

func webLockBindIsInvalidBindError(err error) bool {
	return webLockBindHasErrorCode(err, "InvalidBind")
}

func webLockBindRestoreProtectionAfterDeleteFailure(wasOn bool, cause error, restore func() error) error {
	if wasOn {
		if restoreErr := restore(); restoreErr != nil {
			return fmt.Errorf("%v; restoring the server-level protection status failed: %w", cause, restoreErr)
		}
	}
	return cause
}

// disableWebLockProtectionForDelete turns the shared server-level protection
// off before a directory delete when the service requires it, reporting
// whether it was on so the caller can restore it afterwards.
func (s *SasService) disableWebLockProtectionForDelete(ctx context.Context, uuid, lang string, deadline time.Time) (bool, error) {
	bind, err := s.describeWebLockBindStatusWithin(ctx, uuid, deadline)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			return false, nil
		}
		return false, err
	}
	if webLockBindValueString(bind["Status"]) != webLockBindStatusOn {
		return false, nil
	}
	if err := s.SetWebLockBindStatus(ctx, uuid, webLockBindStatusOff, lang, deadline); err != nil {
		if webLockBindHasErrorCode(err, "DefenceEmptyConfig", "DefenceAtLeastOneConfig") {
			if configs, listErr := s.listWebLockConfigsWithin(ctx, uuid, deadline); listErr == nil && len(configs) == 0 {
				return false, nil
			}
		}
		return true, err
	}
	if err := s.WaitWebLockBindStatus(ctx, uuid, webLockBindStatusOff, deadline); err != nil {
		return true, err
	}
	return true, nil
}

// ensureWebLockProtectionOn restores the shared server-level protection to on
// when it is not already on, and is idempotent so a retried destroy can finish
// a restore that previously failed.
func (s *SasService) ensureWebLockProtectionOn(ctx context.Context, uuid, lang string, deadline time.Time) error {
	bind, err := s.describeWebLockBindStatusWithin(ctx, uuid, deadline)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			return nil
		}
		return err
	}
	if webLockBindValueString(bind["Status"]) == webLockBindStatusOn {
		return nil
	}
	if err := s.SetWebLockBindStatus(ctx, uuid, webLockBindStatusOn, lang, deadline); err != nil {
		return err
	}
	return s.WaitWebLockBindStatus(ctx, uuid, webLockBindStatusOn, deadline)
}

func (s *SasService) cleanupWebLockBindIfEmpty(ctx context.Context, uuid, lang string, deadline time.Time) error {
	if _, err := s.describeWebLockBindStatusWithin(ctx, uuid, deadline); err != nil {
		if errs.IsProviderNotFound(err) {
			return nil
		}
		return err
	}
	wasOn, err := s.disableWebLockProtectionForDelete(ctx, uuid, lang, deadline)
	if err != nil {
		return webLockBindRestoreProtectionAfterDeleteFailure(wasOn, err, func() error {
			return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
		})
	}
	configs, err := s.listWebLockConfigsWithin(ctx, uuid, deadline)
	if err != nil {
		return webLockBindRestoreProtectionAfterDeleteFailure(wasOn, err, func() error {
			return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
		})
	}
	if len(configs) > 0 {
		// Another configuration appeared while protection was being turned
		// off for the unbind; restore the original status and keep the
		// server-level binding.
		if wasOn {
			return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
		}
		return nil
	}
	if err := s.UnbindWebLockBind(ctx, uuid, deadline); err != nil {
		if errs.IsProviderNotFound(err) || webLockBindIsInvalidBindError(err) {
			return nil
		}
		if _, readErr := s.describeWebLockBindStatusWithin(ctx, uuid, deadline); readErr != nil && errs.IsProviderNotFound(readErr) {
			return nil
		}
		return webLockBindRestoreProtectionAfterDeleteFailure(wasOn, err, func() error {
			return s.ensureWebLockProtectionOn(ctx, uuid, lang, deadline)
		})
	}
	return s.WaitWebLockBindGone(ctx, uuid, deadline)
}

func webLockBindWaitErrorRetryable(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	return helper.ClassifyRetryError(err, nil) != helper.RetryClassNonRetryable
}

// WaitWebLockBindStatus waits until the binding reports the target status.
// Transient refresh failures keep waiting within the shared deadline instead of
// aborting the operation.
func (s *SasService) WaitWebLockBindStatus(ctx context.Context, id, target string, deadline time.Time) error {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		return context.DeadlineExceeded
	}
	pending := []string{webLockBindStatusOff, webLockBindWaitRetrying}
	if target == webLockBindStatusOff {
		pending = []string{webLockBindStatusOn, webLockBindWaitRetrying}
	}
	stateConf := helper.BuildStateConf(pending, []string{target}, remaining, 0, func() (interface{}, string, error) {
		object, err := s.describeWebLockBindStatusWithin(ctx, id, deadline)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			if webLockBindWaitErrorRetryable(ctx, err) {
				return map[string]interface{}{"Status": webLockBindWaitRetrying}, webLockBindWaitRetrying, nil
			}
			return nil, "", err
		}
		return object, fmt.Sprint(object["Status"]), nil
	})
	stateConf.PollInterval = webLockBindPollInterval
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// WaitWebLockBindGone waits until the binding is no longer reported. Unbind is
// asynchronous, so a successful ModifyWebLockUnbind does not mean the binding
// has disappeared.
func (s *SasService) WaitWebLockBindGone(ctx context.Context, id string, deadline time.Time) error {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		return context.DeadlineExceeded
	}
	stateConf := helper.BuildStateConf([]string{webLockBindWaitExists, webLockBindWaitRetrying}, []string{}, remaining, 0, func() (interface{}, string, error) {
		object, err := s.describeWebLockBindStatusWithin(ctx, id, deadline)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			if webLockBindWaitErrorRetryable(ctx, err) {
				return map[string]interface{}{"Status": webLockBindWaitRetrying}, webLockBindWaitRetrying, nil
			}
			return nil, "", err
		}
		return object, webLockBindWaitExists, nil
	})
	stateConf.PollInterval = webLockBindPollInterval
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// WaitWebLockBindConfigGone waits until the configuration removed by delete is
// no longer reported for the server. The removed configuration is identified by
// its own Id (falling back to the state selector), so another configuration
// with the same directory keeps this wait from succeeding or stalling.
func (s *SasService) WaitWebLockBindConfigGone(ctx context.Context, uuid string, target map[string]interface{}, selector webLockBindConfigSelector, deadline time.Time) error {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		return context.DeadlineExceeded
	}
	stateConf := helper.BuildStateConf([]string{webLockBindWaitExists, webLockBindWaitRetrying}, []string{}, remaining, 0, func() (interface{}, string, error) {
		configs, err := s.listWebLockConfigsWithin(ctx, uuid, deadline)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil, "", nil
			}
			if webLockBindWaitErrorRetryable(ctx, err) {
				return map[string]interface{}{"Uuid": uuid}, webLockBindWaitRetrying, nil
			}
			return nil, "", err
		}
		if webLockBindTargetGone(configs, target, selector) {
			return nil, "", nil
		}
		return map[string]interface{}{"Uuid": uuid}, webLockBindWaitExists, nil
	})
	stateConf.PollInterval = webLockBindPollInterval
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func (s *SasService) webLockBindRpcPost(ctx context.Context, action string, request map[string]interface{}, policy helper.RetryPolicy, deadline time.Time) (map[string]interface{}, error) {
	if webLockBindRpcPostOverride != nil {
		return webLockBindRpcPostOverride(ctx, action, request, policy, deadline)
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, context.DeadlineExceeded
	}
	budget := s.client.GetRetryTimeout(remaining)
	response, err := helper.RetryWithPolicy(ctx, budget, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return s.client.RpcPostWithContext(ctx, "Sas", "2018-12-03", action, map[string]interface{}{}, request)
	})
	logs.AddDebug(action, response, request)
	return response, err
}
