// Package polardb. This file carries the shared PolarDB Search RPC wrappers and
// response readers used by the framework-native alicloud_polardb_search
// resource and data source. The Search API contract comes from the CloudSpec
// model (polardb 2017-08-01, resource Search): writes post form parameters and
// read operations issue queries, and every response nests its payload under the
// top-level "data" object. All Search APIs are still Private in the API
// gateway and run only after the per-group product approval recorded on the
// source workitem; the call sites therefore keep every error verbatim instead
// of masking it as a not-found.
package polardb

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// SearchTruthy reports whether a Search API flag value means enabled. The model
// declares the field as a string, so both string and bool encodings are
// accepted; anything else keeps the flag off. It is the single verdict every
// enabled-flag consumer uses, including the acceptance destroy check, so the
// resource read and the test evidence cannot disagree on the encoding.
func SearchTruthy(value interface{}) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return typed == "true" || typed == "True" || typed == "TRUE" || typed == "1"
	default:
		return false
	}
}

// searchRpcPost sends one Search write with the package-wide retry classifier.
// ctx carries the lifecycle deadline, so a cancelled operation stops retrying.
// The write toggles are idempotent, and the SDK layer keeps auto-retry off so
// helper.RetryWithPolicy stays the single owner of retry decisions.
func searchRpcPost(ctx context.Context, client *connectivity.AliyunClient, action string, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, timeout, helper.DefaultWritePolicy().WithExtraRetryable(polarDBRpcPostRetryable), func() (map[string]interface{}, error) {
		return client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
	})
}

// searchRpcGet sends one Search read. Read queries answer quickly and are
// retried only on the shared transient classifier within the caller's budget.
// RpcGetNoRetry keeps the SDK layer out of retrying for the same reason.
func searchRpcGet(ctx context.Context, client *connectivity.AliyunClient, action string, query map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy().WithExtraRetryable(polarDBRpcPostRetryable), func() (map[string]interface{}, error) {
		return client.RpcGetNoRetry("polardb", "2017-08-01", action, query, nil)
	})
}

// searchData returns the "data" object of a Search response. A response without
// the object is an error rather than an empty read, because the Search APIs
// always wrap their payload and a missing object means an unexpected answer.
func searchData(action string, response map[string]interface{}) (map[string]interface{}, error) {
	if response == nil {
		return nil, fmt.Errorf("calling %s: the response is empty", action)
	}
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("calling %s: the response carries no data object: %v", action, response)
	}
	return data, nil
}

// searchStatusQueryBudget bounds a single status query when the caller's
// context carries no deadline.
const searchStatusQueryBudget = 1 * time.Minute

// searchAutoETLStatus reads DescribeSearchAutoETLStatus for one cluster
// database. It returns the response data object with the AutoETL status fields
// (enabled, enabledAt, currentCluster, searchCluster, flinkCluster, gdn,
// linkSummary).
func searchAutoETLStatus(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, dbName, linkType string) (map[string]interface{}, error) {
	query := map[string]interface{}{"DBClusterId": dbClusterId}
	if dbName != "" {
		query["DbName"] = dbName
	}
	if linkType != "" {
		query["Type"] = linkType
	}
	response, err := searchRpcGet(ctx, client, "DescribeSearchAutoETLStatus", query, searchStatusQueryBudget)
	if err != nil {
		return nil, err
	}
	return searchData("DescribeSearchAutoETLStatus", response)
}

// searchAutoETLEnabled reports whether the AutoETL status data answers enabled.
func searchAutoETLEnabled(data map[string]interface{}) bool {
	return data != nil && SearchTruthy(data["enabled"])
}

// searchEnableAutoETL issues EnableSearchAutoETL for one cluster database.
func searchEnableAutoETL(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, dbName string, timeout time.Duration) error {
	request := map[string]interface{}{
		"DBClusterId": dbClusterId,
		"DbName":      dbName,
	}
	response, err := searchRpcPost(ctx, client, "EnableSearchAutoETL", request, timeout)
	if err != nil {
		return err
	}
	data, err := searchData("EnableSearchAutoETL", response)
	if err != nil {
		return err
	}
	if !SearchTruthy(data["success"]) {
		return fmt.Errorf("calling EnableSearchAutoETL: the response reports success=%v for cluster %s database %s", data["success"], dbClusterId, dbName)
	}
	return nil
}

// searchDisableAutoETL issues DisableSearchAutoETL for one cluster database.
func searchDisableAutoETL(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, dbName string, timeout time.Duration) error {
	request := map[string]interface{}{
		"DBClusterId": dbClusterId,
		"DbName":      dbName,
	}
	response, err := searchRpcPost(ctx, client, "DisableSearchAutoETL", request, timeout)
	if err != nil {
		return err
	}
	data, err := searchData("DisableSearchAutoETL", response)
	if err != nil {
		return err
	}
	if !SearchTruthy(data["success"]) {
		return fmt.Errorf("calling DisableSearchAutoETL: the response reports success=%v for cluster %s database %s", data["success"], dbClusterId, dbName)
	}
	return nil
}

// searchUpgradeVersion issues UpgradeSearchVersion for one cluster.
func searchUpgradeVersion(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, upgradePolicy string, timeout time.Duration) error {
	request := map[string]interface{}{
		"DBClusterId":   dbClusterId,
		"UpgradePolicy": upgradePolicy,
	}
	response, err := searchRpcPost(ctx, client, "UpgradeSearchVersion", request, timeout)
	if err != nil {
		return err
	}
	if _, err := searchData("UpgradeSearchVersion", response); err != nil {
		return err
	}
	return nil
}

// searchWaitForAutoETLEnabled polls DescribeSearchAutoETLStatus until the
// cluster database answers enabled, the budget expires or the status reports
// the feature off after a settled enable. The last observed object and error
// are returned for the caller's diagnostics.
func searchWaitForAutoETLEnabled(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, dbName, linkType string, timeout time.Duration) (map[string]interface{}, error) {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"false"},
		Target:  []string{"true"},
		Timeout: timeout,
		Delay:   5 * time.Second,
		Refresh: func() (interface{}, string, error) {
			data, err := searchAutoETLStatus(ctx, client, dbClusterId, dbName, linkType)
			if err != nil {
				return nil, "", err
			}
			if searchAutoETLEnabled(data) {
				return data, "true", nil
			}
			return data, "false", nil
		},
	}
	object, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		if data, ok := object.(map[string]interface{}); ok {
			return data, err
		}
		return nil, err
	}
	return object.(map[string]interface{}), nil
}

// searchWaitForAutoETLDisabled polls DescribeSearchAutoETLStatus until the
// cluster database answers disabled, mirroring the enable waiter so a delete
// only returns once the disable settled within the delete timeout. A disable
// that is already synchronous answers disabled on the first poll. A status
// query that reports the cluster gone also settles the wait: a cluster that no
// longer exists cannot stay enabled.
func searchWaitForAutoETLDisabled(ctx context.Context, client *connectivity.AliyunClient, dbClusterId, dbName string, timeout time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"true"},
		Target:  []string{"false"},
		Timeout: timeout,
		Delay:   5 * time.Second,
		Refresh: func() (interface{}, string, error) {
			data, err := searchAutoETLStatus(ctx, client, dbClusterId, dbName, "")
			if err != nil {
				if searchNotFound(err) {
					return nil, "false", nil
				}
				return nil, "", err
			}
			if searchAutoETLEnabled(data) {
				return data, "true", nil
			}
			return data, "false", nil
		},
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// searchNotFound wraps a Search read error that proves the target is gone.
// The CloudSpec contract declares the cluster not-exist semantic as the error
// code InvalidDBClusterId.NotFound, which errs.NotFoundError alone does not
// match (it only checks HTTP 404 and the message text), so the code is matched
// explicitly the way resource_database and resource_account do for the same
// product. Every other error is propagated for the caller to report.
func searchNotFound(err error) bool {
	return err != nil && (errs.IsExpectedErrors(err, []string{"InvalidDBClusterId.NotFound"}) || errs.NotFoundError(err))
}
