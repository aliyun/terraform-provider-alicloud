package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

const (
	dataStorageProduct    = "cloud-siem"
	dataStorageAPIVersion = "2024-12-12"

	dataStorageGetAction    = "GetDataStorage"
	dataStorageUpdateAction = "UpdateDataStorage"

	// Lang is documented as optional but is required in practice: an omitted
	// value makes the service answer 400 "The specified Lang can not be empty".
	dataStorageDefaultLang = "zh"

	// The data management center API is published on a fixed endpoint per site,
	// not on a region-specific resolvable one: the CLI metadata lists only
	// cloud-siem.cn-shanghai.aliyuncs.com for China and
	// cloud-siem.ap-southeast-1.aliyuncs.com for the international site.
	dataStorageEndpointChina = "cloud-siem.cn-shanghai.aliyuncs.com"
	dataStorageEndpointIntl  = "cloud-siem.ap-southeast-1.aliyuncs.com"

	dataStorageReadBudget       = 5 * time.Minute
	dataStorageOperationTimeout = 20 * time.Minute
	dataStorageConvergeDelay    = 10 * time.Second

	// Changing the multi-account delivery switch is rejected when the
	// configuration version read before the write has already changed. The
	// write is retried once with a freshly read version and target.
	dataStorageCentralizedDeliveryConfigChanged        = "OperationDenied.CentralizedDeliveryConfigChanged"
	dataStorageCentralizedDeliveryConfigChangedMessage = "Configuration or target project changed. Reload before saving."
	dataStorageAnotherRequestProcessing                = "Another request is processing. Please try again later."
	dataStorageNotFound                                = "InvalidDataStorage.NotFound"
	dataStorageInvalidParameter                        = "InvalidParameter"
)

func dataStorageWritePolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraRetryable(func(err error) bool {
		return err != nil && strings.Contains(err.Error(), dataStorageAnotherRequestProcessing)
	})
}

func dataStorageDeliveryConfigurationChanged(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsExpectedErrors(err, []string{dataStorageCentralizedDeliveryConfigChanged}) ||
		strings.Contains(err.Error(), dataStorageCentralizedDeliveryConfigChanged) ||
		strings.Contains(err.Error(), dataStorageCentralizedDeliveryConfigChangedMessage) {
		return true
	}
	return errs.IsExpectedErrors(err, []string{dataStorageInvalidParameter}) &&
		(strings.Contains(err.Error(), "ConfigurationVersion") || strings.Contains(err.Error(), "version_current"))
}

func dataStorageIsNotFound(err error) bool {
	return errs.IsExpectedErrors(err, []string{dataStorageNotFound})
}

// dataStorageDeliverySettings is the subset of GetDataStorage DeliverySettings
// managed through the resource.
type dataStorageDeliverySettings struct {
	Enabled                 bool
	HasEnabled              bool
	ConfigurationVersion    int64
	HasConfigurationVersion bool
	TargetProject           string
	HasTargetProject        bool
	TargetRegion            string
	HasTargetRegion         bool
	UnavailableReason       string
}

// dataStorageParseDeliverySettings reads the multi-account delivery settings from
// a GetDataStorage response. A missing DeliverySettings block (for example when
// the API reports DeliverySettingsError) keeps every field absent so callers can
// preserve the prior state instead of writing a zero value.
func dataStorageParseDeliverySettings(object map[string]interface{}) dataStorageDeliverySettings {
	var settings dataStorageDeliverySettings
	data, ok := object["Data"].(map[string]interface{})
	if !ok {
		return settings
	}
	block, ok := data["DeliverySettings"].(map[string]interface{})
	if !ok {
		return settings
	}
	if value, ok := block["Enabled"].(bool); ok {
		settings.Enabled, settings.HasEnabled = value, true
	}
	if value, ok := dataStorageInt64(block["ConfigurationVersion"]); ok {
		settings.ConfigurationVersion, settings.HasConfigurationVersion = value, true
	}
	if value, ok := block["TargetProject"].(string); ok && strings.TrimSpace(value) != "" {
		settings.TargetProject, settings.HasTargetProject = value, true
	}
	if value, ok := block["TargetRegion"].(string); ok && strings.TrimSpace(value) != "" {
		settings.TargetRegion, settings.HasTargetRegion = value, true
	}
	if value, ok := block["UnavailableReason"].(string); ok {
		settings.UnavailableReason = strings.TrimSpace(value)
	}
	return settings
}

// dataStorageInt64 converts the numeric representations produced by the JSON
// decoders used by the client (float64 and json.Number) and by fixtures (int64,
// int, string) into an int64.
func dataStorageInt64(value interface{}) (int64, bool) {
	switch typed := value.(type) {
	case float64:
		if typed != math.Trunc(typed) || math.Abs(typed) > 1<<53 {
			return 0, false
		}
		return int64(typed), true
	case int64:
		return typed, true
	case int:
		return int64(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(typed), 10, 64)
		return parsed, err == nil
	}
	return 0, false
}

// dataStorageDeliverySettingsError returns the reason GetDataStorage reports for
// an unreadable DeliverySettings block, or an empty string.
func dataStorageDeliverySettingsError(object map[string]interface{}) string {
	data, ok := object["Data"].(map[string]interface{})
	if !ok {
		return ""
	}
	message, _ := data["DeliverySettingsError"].(string)
	return strings.TrimSpace(message)
}

// dataStorageUpdateMultiAccount switches the centralized multi-account delivery
// total switch. The API requires the configuration version and target project
// read before the write, and rejects mixing the switch with a storage region
// change, so the region is not sent here.
func dataStorageUpdateMultiAccount(ctx context.Context, client *tfclient.AliyunClient, region string, enabled bool, configurationVersion int64, targetProject string, deadline time.Time) error {
	return dataStorageUpdateMultiAccountWithEndpoint(ctx, client, dataStorageEndpoint(client), region, enabled, configurationVersion, targetProject, deadline)
}

func dataStorageUpdateMultiAccountWithEndpoint(ctx context.Context, client *tfclient.AliyunClient, endpoint, region string, enabled bool, configurationVersion int64, targetProject string, deadline time.Time) error {
	request := map[string]interface{}{
		"RegionId":                    region,
		"Lang":                        dataStorageDefaultLang,
		"MultiAccountDeliveryEnabled": enabled,
		"ConfigurationVersion":        configurationVersion,
		"TargetProject":               targetProject,
	}
	remaining := time.Until(deadline)
	opCtx, cancel := context.WithTimeout(ctx, remaining)
	defer cancel()
	_, err := helper.RetryWithPolicy(opCtx, remaining, dataStorageWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContextAndEndpoint(opCtx, dataStorageProduct, dataStorageAPIVersion, dataStorageUpdateAction, nil, request, endpoint)
	})
	return err
}

// dataStorageSetMultiAccount updates the switch with a freshly read
// configuration version and target project, and retries once when the service
// reports that the version changed between the read and the write.
func dataStorageSetMultiAccount(ctx context.Context, client *tfclient.AliyunClient, region string, enabled bool, deadline time.Time) (map[string]interface{}, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		object, err := dataStorageGetWithin(ctx, client, region, time.Until(deadline))
		if dataStorageIsNotFound(err) {
			return nil, errDataStorageNotConfigured
		}
		if err != nil {
			return nil, err
		}
		settings := dataStorageParseDeliverySettings(object)
		if !settings.HasConfigurationVersion || !settings.HasTargetProject {
			reason := dataStorageDeliverySettingsError(object)
			if reason == "" {
				reason = settings.UnavailableReason
			}
			if reason == "" {
				reason = "the settings are not readable"
			}
			return nil, fmt.Errorf("GetDataStorage did not return the multi-account delivery configuration version and target project required to update the switch (%s)", reason)
		}
		err = dataStorageUpdateMultiAccount(ctx, client, region, enabled, settings.ConfigurationVersion, settings.TargetProject, deadline)
		if err == nil {
			return dataStorageWaitForMultiAccount(ctx, client, region, enabled, deadline)
		}
		lastErr = err
		if !dataStorageDeliveryConfigurationChanged(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

// dataStorageWaitForMultiAccount polls GetDataStorage until the multi-account
// delivery switch equals want. The write is applied asynchronously, so an
// immediate read could otherwise report a stale value.
func dataStorageWaitForMultiAccount(ctx context.Context, client *tfclient.AliyunClient, region string, want bool, deadline time.Time) (map[string]interface{}, error) {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return nil, context.DeadlineExceeded
	}
	opCtx, cancel := context.WithTimeout(ctx, remaining)
	defer cancel()
	target := strconv.FormatBool(want)
	stateConf := helper.BuildStateConf([]string{"unreadable", strconv.FormatBool(!want)}, []string{target}, remaining, 0, func() (interface{}, string, error) {
		object, err := dataStorageGetWithin(opCtx, client, region, time.Until(deadline))
		if dataStorageIsNotFound(err) {
			return nil, "", err
		}
		if err != nil {
			return nil, "", err
		}
		settings := dataStorageParseDeliverySettings(object)
		if !settings.HasEnabled {
			return object, "unreadable", nil
		}
		return object, strconv.FormatBool(settings.Enabled), nil
	})
	stateConf.PollInterval = dataStorageConvergeDelay
	stateConf.ContinuousTargetOccurence = 1
	result, err := stateConf.WaitForStateContext(opCtx)
	if err != nil {
		return nil, err
	}
	object, ok := result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected multi-account delivery wait result %T", result)
	}
	return object, nil
}

// dataStorageEndpoint returns the documented central endpoint for the account
// site: the China site and the international site use different domains.
var dataStorageEndpoint = func(client *tfclient.AliyunClient) string {
	if client.IsInternationalAccount() {
		return dataStorageEndpointIntl
	}
	return dataStorageEndpointChina
}

// dataStorageGet reads the account log storage configuration. region names the
// data management center, which is the provider region.
func dataStorageGet(ctx context.Context, client *tfclient.AliyunClient, region string) (map[string]interface{}, error) {
	return dataStorageGetWithin(ctx, client, region, dataStorageReadBudget)
}

// dataStorageGetWithin reads the log storage configuration with the read budget
// capped to budget, so a convergence poll can pass the time left before its
// overall deadline and never start a fresh full read budget after it expires.
func dataStorageGetWithin(ctx context.Context, client *tfclient.AliyunClient, region string, budget time.Duration) (map[string]interface{}, error) {
	if budget <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, context.DeadlineExceeded
	}
	if budget > dataStorageReadBudget {
		budget = dataStorageReadBudget
	}
	request := map[string]interface{}{
		"RegionId": region,
		"Lang":     dataStorageDefaultLang,
	}
	endpoint := dataStorageEndpoint(client)
	opCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	return helper.RetryWithPolicy(opCtx, budget, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		// The lifecycle context cancels both new attempts and the in-flight round trip.
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContextAndEndpoint(opCtx, dataStorageProduct, dataStorageAPIVersion, dataStorageGetAction, nil, request, endpoint)
	})
}

// dataStorageWaitForRegion polls GetDataStorage until the storage region equals
// want. UpdateDataStorage reports success before the asynchronous region move
// is reflected in the read, so an immediate read would otherwise surface a
// false "not applied" result.
func dataStorageWaitForRegion(ctx context.Context, client *tfclient.AliyunClient, region, want string, deadline time.Time) (map[string]interface{}, error) {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return nil, context.DeadlineExceeded
	}
	opCtx, cancel := context.WithTimeout(ctx, remaining)
	defer cancel()
	stateConf := helper.BuildStateConf([]string{}, []string{want}, remaining, 0, func() (interface{}, string, error) {
		object, err := dataStorageGetWithin(opCtx, client, region, time.Until(deadline))
		if dataStorageIsNotFound(err) {
			return nil, "", err
		}
		if err != nil {
			return nil, "", err
		}
		return object, dataStorageCurrentRegion(object), nil
	})
	stateConf.PollInterval = dataStorageConvergeDelay
	stateConf.ContinuousTargetOccurence = 1
	result, err := stateConf.WaitForStateContext(opCtx)
	if err != nil {
		return nil, err
	}
	object, ok := result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected storage region wait result %T", result)
	}
	return object, nil
}

// dataStorageUnknownWriteError preserves an earlier unknown outcome across later retry errors.
type dataStorageUnknownWriteError struct{ error }

// dataStorageUpdate writes the storage region. Setting the same region again is
// idempotent, so the write policy is used instead of the non-idempotent one.
func dataStorageUpdate(ctx context.Context, client *tfclient.AliyunClient, region, storageRegionId string, deadline time.Time) error {
	request := map[string]interface{}{
		"RegionId":            region,
		"Lang":                dataStorageDefaultLang,
		"DataStorageRegionId": storageRegionId,
	}
	endpoint := dataStorageEndpoint(client)
	remaining := time.Until(deadline)
	opCtx, cancel := context.WithTimeout(ctx, remaining)
	defer cancel()
	var unknownOutcome atomic.Bool
	_, err := helper.RetryWithPolicy(opCtx, remaining, dataStorageWritePolicy(), func() (map[string]interface{}, error) {
		// The lifecycle context cancels both new attempts and the in-flight round trip.
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		response, err := client.RpcPostWithContextAndEndpoint(opCtx, dataStorageProduct, dataStorageAPIVersion, dataStorageUpdateAction, nil, request, endpoint)
		if err != nil && !dataStorageDefinitiveWriteRejection(err) {
			unknownOutcome.Store(true)
		}
		return response, err
	})
	if err != nil && unknownOutcome.Load() && dataStorageDefinitiveWriteRejection(err) {
		return &dataStorageUnknownWriteError{error: err}
	}
	return err
}
