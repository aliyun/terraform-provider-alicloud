package threatdetection

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// errVendorCreateMissingID reports a successful CreateVendor response that
// carried no VendorId. The server may still have created the vendor, so the
// caller treats it as an uncertain create result.
var errVendorCreateMissingID = errors.New("CreateVendor returned no VendorId")

// cloud-siem (Threat Analysis) is a separate POP API from Sas: it has its own
// product code, its own regional endpoints (cn-shanghai and ap-southeast-1
// only) and no typed Go SDK in this module, so the vendor lifecycle calls the
// shared RPC client instead of a generated SDK client.
const (
	threatDetectionVendorProduct      = "cloud-siem"
	threatDetectionVendorAPIVersion   = "2024-12-12"
	threatDetectionVendorLanguage     = "en"
	threatDetectionVendorPageSize     = 100
	threatDetectionVendorMaxListPages = 100
)

var (
	threatDetectionVendorReadPolicy   = helper.DefaultReadPolicy()
	threatDetectionVendorWritePolicy  = helper.DefaultWritePolicy()
	threatDetectionVendorCreatePolicy = helper.NonIdempotentWritePolicy()
)

// retryThreatDetectionVendorRpcPost runs one vendor API call through the shared
// context-aware retry path. The operation budget is turned into a deadline on
// the request context itself, so an individual RPC cannot outlive the remaining
// Terraform operation budget and an already-exhausted budget fails before any
// call is launched. RpcPostWithContext issues exactly one HTTP attempt, so this
// wrapper stays the only retry owner.
func retryThreatDetectionVendorRpcPost(ctx context.Context, client *tfclient.AliyunClient, policy helper.RetryPolicy, action string, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		return nil, context.DeadlineExceeded
	}
	// The provider-level max_retry_timeout caps the retry window of one call;
	// it never extends the remaining operation budget.
	if retryTimeout := client.GetRetryTimeout(timeout); retryTimeout > 0 && retryTimeout < timeout {
		timeout = retryTimeout
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var attemptStateMu sync.Mutex
	var lastAttemptErr error
	inFlight := false
	response, err := helper.RetryWithPolicy(callCtx, 0, policy, func() (map[string]interface{}, error) {
		attemptStateMu.Lock()
		inFlight = true
		attemptStateMu.Unlock()
		result, callErr := client.RpcPostWithContext(callCtx, threatDetectionVendorProduct, threatDetectionVendorAPIVersion, action, nil, request)
		attemptStateMu.Lock()
		inFlight = false
		lastAttemptErr = callErr
		attemptStateMu.Unlock()
		return result, callErr
	})
	attemptStateMu.Lock()
	observed, stillInFlight := lastAttemptErr, inFlight
	attemptStateMu.Unlock()
	return response, threatDetectionVendorRetryOutcome(err, observed, stillInFlight)
}

// threatDetectionVendorRetryOutcome keeps the last completed attempt's explicit
// error when the retry window ends between attempts; an attempt still in flight
// when the window ends remains an unknown outcome.
func threatDetectionVendorRetryOutcome(err, observed error, stillInFlight bool) error {
	if err != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) && observed != nil && !stillInFlight {
		return observed
	}
	return err
}

// threatDetectionVendorBaseRequest carries the parameters every cloud-siem
// vendor action needs. RegionId is the threat analysis data center, which the
// API documents as cn-hangzhou for mainland assets and ap-southeast-1 for
// overseas assets; the provider region only selects that data center, it is not
// sent verbatim. Lang is mandatory in practice (omitting it returns HTTP 400).
// role_for, when configured, selects the member view on every call because
// ListVendors scopes its result the same way as the write actions.
func threatDetectionVendorBaseRequest(client *tfclient.AliyunClient, roleFor *int64) map[string]interface{} {
	request := map[string]interface{}{
		"RegionId": threatDetectionVendorDataCenter(client.RegionId),
		"Lang":     threatDetectionVendorLanguage,
	}
	if roleFor != nil {
		request["RoleFor"] = *roleFor
	}
	return request
}

// threatDetectionVendorDataCenter maps the provider region onto the two data
// centers the cloud-siem vendor API documents.
func threatDetectionVendorDataCenter(regionID string) string {
	if regionID == "cn-hongkong" || !strings.HasPrefix(regionID, "cn-") {
		return "ap-southeast-1"
	}
	return "cn-hangzhou"
}

// listThreatDetectionVendors returns every vendor in the current data center.
// ListVendors documents MaxResults/NextToken pagination but the service ignores
// MaxResults and answers with the full list, so the loop tolerates both shapes:
// it follows NextToken until it is empty or repeats, and de-duplicates by
// VendorId. One deadline covers every page instead of granting each page a
// fresh budget.
func listThreatDetectionVendors(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}, timeout time.Duration) ([]map[string]interface{}, error) {
	deadline := time.Now().Add(timeout)
	vendors := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	token := ""
	previousToken := ""
	for page := 0; page < threatDetectionVendorMaxListPages; page++ {
		pageRequest := make(map[string]interface{}, len(request)+2)
		for key, value := range request {
			pageRequest[key] = value
		}
		pageRequest["MaxResults"] = threatDetectionVendorPageSize
		if token != "" {
			pageRequest["NextToken"] = token
		}
		response, err := retryThreatDetectionVendorRpcPost(ctx, client, threatDetectionVendorReadPolicy, "ListVendors", pageRequest, remainingUntil(deadline))
		if err != nil {
			return nil, err
		}
		logs.AddDebug("ListVendors", response, pageRequest)
		// A missing Vendors field means an empty page. A field of another type is
		// a contract violation, not emptiness, and so is a malformed entry: silently
		// skipping either would make Read drop live state and Delete skip the remote
		// object.
		if rawField, present := response["Vendors"]; present && rawField != nil {
			if _, ok := rawField.([]interface{}); !ok {
				return nil, fmt.Errorf("ListVendors returned Vendors with unexpected type %T", rawField)
			}
		}
		rawVendors, _ := response["Vendors"].([]interface{})
		for _, raw := range rawVendors {
			vendor, ok := raw.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("ListVendors returned a vendor entry with unexpected type %T", raw)
			}
			rawID := vendor["VendorId"]
			if rawID == nil {
				return nil, fmt.Errorf("ListVendors returned a vendor entry without VendorId")
			}
			id, isString := rawID.(string)
			if !isString {
				return nil, fmt.Errorf("ListVendors returned a vendor entry with invalid VendorId of type %T", rawID)
			}
			if id == "" {
				return nil, fmt.Errorf("ListVendors returned a vendor entry without VendorId")
			}
			if _, duplicate := seen[id]; duplicate {
				continue
			}
			seen[id] = struct{}{}
			vendors = append(vendors, vendor)
		}
		token = threatDetectionVendorString(response["NextToken"])
		if token == "" {
			return vendors, nil
		}
		if token == previousToken {
			return nil, fmt.Errorf("listing cloud-siem vendors: pagination did not converge: repeated NextToken %q", token)
		}
		previousToken = token
	}
	return nil, fmt.Errorf("listing cloud-siem vendors: pagination did not converge after %d pages", threatDetectionVendorMaxListPages)
}

// DescribeThreatDetectionVendor returns the vendor with the requested VendorId,
// or (nil, nil) when ListVendors no longer reports it. There is no GetVendor
// action in cloud-siem 2024-12-12, so the read is a list followed by an exact
// client-side identity match.
func DescribeThreatDetectionVendor(ctx context.Context, client *tfclient.AliyunClient, id string, roleFor *int64, timeout time.Duration) (map[string]interface{}, error) {
	if id == "" {
		return nil, fmt.Errorf("reading cloud-siem vendor: empty VendorId")
	}
	vendors, err := listThreatDetectionVendors(ctx, client, threatDetectionVendorBaseRequest(client, roleFor), timeout)
	if err != nil {
		return nil, err
	}
	for _, vendor := range vendors {
		if threatDetectionVendorString(vendor["VendorId"]) == id {
			return vendor, nil
		}
	}
	return nil, nil
}

// createThreatDetectionVendor creates one vendor and returns its VendorId. The
// action has no idempotency token, so it runs under the non-idempotent policy
// and is never replayed after a 5xx or transport error.
func createThreatDetectionVendor(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}, timeout time.Duration) (string, error) {
	response, err := retryThreatDetectionVendorRpcPost(ctx, client, threatDetectionVendorCreatePolicy, "CreateVendor", request, timeout)
	if err != nil {
		return "", err
	}
	logs.AddDebug("CreateVendor", response, request)
	id := threatDetectionVendorString(response["VendorId"])
	if id == "" {
		return "", fmt.Errorf("%w", errVendorCreateMissingID)
	}
	return id, nil
}

// updateThreatDetectionVendor renames an existing vendor.
func updateThreatDetectionVendor(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}, timeout time.Duration) error {
	response, err := retryThreatDetectionVendorRpcPost(ctx, client, threatDetectionVendorWritePolicy, "UpdateVendor", request, timeout)
	if err != nil {
		return err
	}
	logs.AddDebug("UpdateVendor", response, request)
	return nil
}

// deleteThreatDetectionVendor deletes one vendor.
func deleteThreatDetectionVendor(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}, timeout time.Duration) error {
	response, err := retryThreatDetectionVendorRpcPost(ctx, client, threatDetectionVendorWritePolicy, "DeleteVendor", request, timeout)
	if err != nil {
		return err
	}
	logs.AddDebug("DeleteVendor", response, request)
	return nil
}

func remainingUntil(deadline time.Time) time.Duration {
	remaining := time.Until(deadline)
	if remaining < 0 {
		return 0
	}
	return remaining
}

func threatDetectionVendorString(value interface{}) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case []byte:
		return string(typed)
	default:
		return fmt.Sprint(typed)
	}
}

// threatDetectionVendorInt64 tolerates the JSON number decodings the shared RPC
// client can produce for the millisecond timestamps.
func threatDetectionVendorInt64(value interface{}) int64 {
	switch typed := value.(type) {
	case nil:
		return 0
	case int:
		return int64(typed)
	case int32:
		return int64(typed)
	case int64:
		return typed
	case uint64:
		return int64(typed)
	case float64:
		return int64(typed)
	case string:
		parsed, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0
		}
		return parsed
	default:
		parsed, err := strconv.ParseInt(fmt.Sprint(typed), 10, 64)
		if err != nil {
			return 0
		}
		return parsed
	}
}
