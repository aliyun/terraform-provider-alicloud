package threatdetection

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// The CTDR ingestion product APIs live on the cloud-siem 2024-12-12 product. The
// data management center region (cn-hangzhou for mainland China and Hong Kong,
// ap-southeast-1 for overseas assets) is a request parameter, not the provider
// region, so it is derived from client.RegionId.
const (
	threatDetectionProductAPICode     = "cloud-siem"
	threatDetectionProductAPIVersion  = "2024-12-12"
	threatDetectionProductDefaultLang = "zh"

	// threatDetectionProductDefaultTimeout is the operation budget used when the
	// resource does not configure the framework timeouts block. Every CRUD entry
	// derives one deadline from it and shares the remaining budget across the API
	// call and the state waits.
	threatDetectionProductDefaultTimeout = 10 * time.Minute
	threatDetectionProductPollInterval   = 3 * time.Second
	// threatDetectionProductAbsenceConfirmations is how many consecutive listings
	// must miss a product before its absence is treated as proof. Listing visibility
	// lags behind writes, so a single miss is not authoritative.
	threatDetectionProductAbsenceConfirmations   = 2
	threatDetectionProductAbsenceConfirmInterval = 3 * time.Second
)

// threatDetectionProductRegionId returns the data management center region the
// Product APIs expect. Mainland China and Hong Kong assets use cn-hangzhou;
// overseas assets use ap-southeast-1.
func threatDetectionProductRegionId(client *tfclient.AliyunClient) string {
	if !strings.HasPrefix(client.RegionId, "cn-") {
		return "ap-southeast-1"
	}
	return "cn-hangzhou"
}

// threatDetectionProductEndpoint returns the fixed OpenAPI endpoint of the CTDR
// product. The product is not registered with the Location service, so the client
// cannot discover the host through DescribeEndpoints; the cloud-siem CLI endpoint
// list publishes `cloud-siem.cn-shanghai.aliyuncs.com` for the mainland site and
// `cloud-siem.ap-southeast-1.aliyuncs.com` for the overseas site. The gateway host
// is fixed, while the request carries the data management center region.
var threatDetectionProductEndpoint = func(client *tfclient.AliyunClient) string {
	if !strings.HasPrefix(client.RegionId, "cn-") {
		return "cloud-siem.ap-southeast-1.aliyuncs.com"
	}
	return "cloud-siem.cn-shanghai.aliyuncs.com"
}

// threatDetectionProductBusinessRejection reports whether an SDK error proves the
// request was rejected without being applied. Determinate 4xx responses except 408
// and business rejection codes carried on a 2xx response are known rejections;
// server-side failures and timeouts stay unknown so the caller reconciles them.
func threatDetectionProductBusinessRejection(sdkErr *tea.SDKError) bool {
	if sdkErr == nil {
		return false
	}
	status := tea.IntValue(sdkErr.StatusCode)
	if status == http.StatusRequestTimeout {
		return false
	}
	if status >= 400 && status < 500 {
		return true
	}
	if status < 200 || status >= 300 {
		return false
	}
	code := strings.ToLower(strings.TrimSpace(tea.StringValue(sdkErr.Code)))
	if code == "" || code == "success" || code == "ok" || code == "200" || code == "0" {
		return false
	}
	switch helper.ClassifyRetryError(sdkErr, nil) {
	case helper.RetryClassThrottling, helper.RetryClassNonRetryable:
		return true
	default:
		return false
	}
}

// threatDetectionProductRequestNotSentTransport reports whether a transport error
// happened before the HTTP request could be written: a dial or DNS failure, a TLS
// handshake failure, or a TLS handshake timeout. The service never received the
// request, so the write has a known outcome.
func threatDetectionProductRequestNotSentTransport(err error) bool {
	var dnsErr *net.DNSError
	if stderrors.As(err, &dnsErr) {
		return true
	}
	var opErr *net.OpError
	if stderrors.As(err, &opErr) && opErr.Op == "dial" {
		return true
	}
	var certErr *tls.CertificateVerificationError
	if stderrors.As(err, &certErr) {
		return true
	}
	var recordErr tls.RecordHeaderError
	if stderrors.As(err, &recordErr) && strings.Contains(recordErr.Msg, "first record does not look like a TLS handshake") {
		return true
	}
	var alertErr tls.AlertError
	if stderrors.As(err, &alertErr) {
		return true
	}
	var hostErr x509.HostnameError
	if stderrors.As(err, &hostErr) {
		return true
	}
	var authorityErr x509.UnknownAuthorityError
	if stderrors.As(err, &authorityErr) {
		return true
	}
	var invalidErr x509.CertificateInvalidError
	if stderrors.As(err, &invalidErr) {
		return true
	}
	return strings.Contains(err.Error(), "TLS handshake timeout")
}

// threatDetectionProductRequestKnownNotApplied reports whether an attempt error
// proves that the service did not apply the request: the lifecycle context ended
// before transport began, the gateway returned a determinate rejection other than
// 408, or the response carried a business rejection code. Any other error may have
// committed the write and must be reconciled instead.
func threatDetectionProductRequestKnownNotApplied(err error) bool {
	for err != nil {
		if stderrors.Is(err, tfclient.ErrRpcRequestNotSent) || stderrors.Is(err, tfclient.ErrRpcRejectedResponse) || threatDetectionProductRequestNotSentTransport(err) {
			return true
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return threatDetectionProductBusinessRejection(sdkErr)
		}
		if e, ok := err.(*errs.ComplexError); ok && e.Cause != nil {
			err = e.Cause
			continue
		}
		return false
	}
	return false
}

// threatDetectionProductRpcPost sends one cloud-siem Product request to the fixed
// endpoint through the context aware transport, so the lifecycle deadline bounds the
// whole HTTP round trip, cancellation aborts an in-flight write, and transport errors
// are sanitized before they reach diagnostics or logs. The caller owns the retry
// policy and the transport issues one attempt per call, so no SDK level retry is
// layered underneath.
func threatDetectionProductRpcPost(ctx context.Context, client *tfclient.AliyunClient, typeName, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("%s: %s was not sent: %w: %w", typeName, action, tfclient.ErrRpcRequestNotSent, ctxErr)
	}
	endpoint := threatDetectionProductEndpoint(client)
	budget := client.GetRetryTimeout(threatDetectionProductRemainingBudget(ctx))
	retryCtx, cancelRetry := context.WithTimeout(ctx, budget)
	defer cancelRetry()

	var (
		mu       sync.Mutex
		attempts int
		lastErr  error
		inFlight bool
	)
	call := func() (map[string]interface{}, error) {
		mu.Lock()
		attempts++
		inFlight = true
		mu.Unlock()
		response, err := client.RpcPostWithContextAndEndpoint(retryCtx, threatDetectionProductAPICode, threatDetectionProductAPIVersion, action, nil, request, endpoint)
		mu.Lock()
		inFlight = false
		if err != nil {
			lastErr = err
		}
		mu.Unlock()
		if err != nil {
			return nil, err
		}
		return response, nil
	}
	response, err := helper.RetryWithPolicy(retryCtx, budget, policy, call)
	if err != nil {
		mu.Lock()
		attempted := attempts
		last := lastErr
		pending := inFlight
		mu.Unlock()
		if attempted == 0 {
			// The retry loop ended before any attempt was sent, so nothing reached
			// the service and the caller must not reconcile it as an unknown write.
			return nil, fmt.Errorf("%s: calling %s: %w: %w", typeName, action, tfclient.ErrRpcRequestNotSent, err)
		}
		if !pending && last != nil && threatDetectionProductRequestKnownNotApplied(last) {
			// The retry loop stopped on its context after a definite rejection, which
			// discards the rejection classification. Restore the rejection so a
			// failed create is not reconciled as an unknown write.
			return nil, fmt.Errorf("%s: calling %s: %w (the retry stopped before another attempt: %w)", typeName, action, last, err)
		}
		return nil, fmt.Errorf("%s: calling %s: %w", typeName, action, err)
	}
	logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(request))
	return response, nil
}

// threatDetectionProductRemainingBudget returns the time left on the operation
// context created at the CRUD entry, or the default timeout when the caller did not
// set a deadline. Every stage of one operation spends from this single budget.
func threatDetectionProductRemainingBudget(ctx context.Context) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 {
			return remaining
		}
		return 0
	}
	return threatDetectionProductDefaultTimeout
}

func threatDetectionProductObjects(response map[string]interface{}) ([]map[string]interface{}, error) {
	raw, ok := response["Products"]
	if !ok || raw == nil {
		return []map[string]interface{}{}, nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("the Products member of ListProducts is %T, not a list", raw)
	}
	objects := make([]map[string]interface{}, 0, len(items))
	for i, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("ListProducts returned %T at Products[%d], not an object", item, i)
		}
		objects = append(objects, object)
	}
	return objects, nil
}

// threatDetectionProductNextToken reads the pagination token of one listing page.
// An absent or null token ends the listing; any other non-string value is an error
// instead of a silent truncation.
func threatDetectionProductNextToken(response map[string]interface{}) (string, bool, error) {
	raw, ok := response["NextToken"]
	if !ok || raw == nil {
		return "", false, nil
	}
	text, ok := raw.(string)
	if !ok {
		return "", false, fmt.Errorf("the NextToken member of ListProducts is %T, not a string", raw)
	}
	if text == "" {
		return "", false, nil
	}
	return text, true, nil
}

// threatDetectionProductAppendUnique appends listing entries while keeping the first
// occurrence of each ProductId. A product that appears on two pages is the same
// product, so paginated results must not duplicate it in ids, products or hashes.
func threatDetectionProductAppendUnique(all, objects []map[string]interface{}, seenIds map[string]struct{}) []map[string]interface{} {
	for _, object := range objects {
		if id := strings.TrimSpace(threatDetectionProductString(object, "ProductId")); id != "" {
			if _, duplicate := seenIds[id]; duplicate {
				continue
			}
			seenIds[id] = struct{}{}
		}
		all = append(all, object)
	}
	return all
}

// threatDetectionProductListAll follows NextToken until the listing is exhausted.
// A repeated token means the pagination is not making progress, so the caller
// fails instead of looping forever.
func threatDetectionProductListAll(ctx context.Context, client *tfclient.AliyunClient, typeName string, request map[string]interface{}) ([]map[string]interface{}, error) {
	pageRequest := make(map[string]interface{}, len(request)+1)
	for key, value := range request {
		pageRequest[key] = value
	}
	seenTokens := make(map[string]struct{})
	seenIds := make(map[string]struct{})
	var all []map[string]interface{}
	for {
		response, err := threatDetectionProductRpcPost(ctx, client, typeName, "ListProducts", pageRequest, helper.DefaultReadPolicy())
		if err != nil {
			return nil, err
		}
		objects, err := threatDetectionProductObjects(response)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", typeName, err)
		}
		all = threatDetectionProductAppendUnique(all, objects, seenIds)
		nextToken, hasNext, err := threatDetectionProductNextToken(response)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", typeName, err)
		}
		if !hasNext {
			return all, nil
		}
		if _, ok := seenTokens[nextToken]; ok {
			return nil, fmt.Errorf("%s: ListProducts returned the NextToken %q twice, so the listing is not making progress", typeName, nextToken)
		}
		seenTokens[nextToken] = struct{}{}
		pageRequest["NextToken"] = nextToken
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("%s: listing products was cancelled: %w", typeName, ctxErr)
		}
	}
}

// threatDetectionProductFindByIdRequest builds the ListProducts body for one product
// lookup. ProductIds is a simple-style array parameter: the gateway reads it as one
// comma-separated value, not as a JSON list.
func threatDetectionProductFindByIdRequest(id, regionId, lang string) map[string]interface{} {
	return map[string]interface{}{
		"ProductIds": strings.Join([]string{id}, ","),
		"RegionId":   regionId,
		"Lang":       lang,
	}
}

// threatDetectionProductFindById returns the product whose ProductId is id, or nil
// when the data center holds no such product.
func threatDetectionProductFindById(ctx context.Context, client *tfclient.AliyunClient, typeName, id, regionId, lang string) (map[string]interface{}, error) {
	objects, err := threatDetectionProductListAll(ctx, client, typeName, threatDetectionProductFindByIdRequest(id, regionId, lang))
	if err != nil {
		return nil, err
	}
	for _, object := range objects {
		if productId, ok := object["ProductId"].(string); ok && productId == id {
			return object, nil
		}
	}
	return nil, nil
}

// threatDetectionProductFindByIdConfirmed only reports a product as absent after
// repeated listings agree. Listing visibility can lag behind the authoritative
// state, so a single miss must not drop the resource from state or confirm a delete.
func threatDetectionProductFindByIdConfirmed(ctx context.Context, client *tfclient.AliyunClient, typeName, id, regionId, lang string) (map[string]interface{}, error) {
	object, err := threatDetectionProductFindById(ctx, client, typeName, id, regionId, lang)
	if err != nil {
		return nil, err
	}
	if object != nil {
		return object, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%s: confirming product %s is absent: %w", typeName, id, err)
	}
	if threatDetectionProductRemainingBudget(ctx) <= 0 {
		return nil, fmt.Errorf("%s: confirming product %s is absent: the operation budget is exhausted", typeName, id)
	}
	var misses int
	refresh := func() (interface{}, string, error) {
		object, err := threatDetectionProductFindById(ctx, client, typeName, id, regionId, lang)
		if err != nil {
			return nil, "", err
		}
		if object != nil {
			return object, "present", nil
		}
		misses++
		if misses >= threatDetectionProductAbsenceConfirmations {
			return map[string]interface{}{}, "absent", nil
		}
		// A pending result must be non-nil; see threatDetectionProductWaitFound.
		return map[string]interface{}{}, "confirming", nil
	}
	stateConf := helper.BuildStateConf([]string{"confirming"}, []string{"present", "absent"}, threatDetectionProductRemainingBudget(ctx), 0, refresh)
	stateConf.PollInterval = threatDetectionProductAbsenceConfirmInterval
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: confirming product %s is absent: %w", typeName, id, err)
	}
	if object, ok := result.(map[string]interface{}); ok && len(object) > 0 {
		return object, nil
	}
	return nil, nil
}

func threatDetectionProductCreate(ctx context.Context, client *tfclient.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
	// CreateProduct carries no client idempotency token, so a transport failure or a
	// 5xx must not be replayed: a retry could register the product twice.
	return threatDetectionProductRpcPost(ctx, client, typeName, "CreateProduct", request, helper.NonIdempotentWritePolicy())
}

func threatDetectionProductUpdate(ctx context.Context, client *tfclient.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
	return threatDetectionProductRpcPost(ctx, client, typeName, "UpdateProduct", request, helper.DefaultWritePolicy())
}

func threatDetectionProductDelete(ctx context.Context, client *tfclient.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, error) {
	// DeleteProduct is idempotent: removing an already absent product is reconciled by
	// the caller, so a transient 5xx can be retried under the default write policy.
	return threatDetectionProductRpcPost(ctx, client, typeName, "DeleteProduct", request, helper.DefaultWritePolicy())
}

// threatDetectionProductWaitFound polls the listing until the product is visible or
// the remaining operation budget elapses. A create returns before the product is
// listable, so the resource waits for the authoritative listing before it records
// the computed attributes.
func threatDetectionProductWaitFound(ctx context.Context, client *tfclient.AliyunClient, typeName, id, regionId, lang string) (map[string]interface{}, error) {
	refresh := func() (interface{}, string, error) {
		object, err := threatDetectionProductFindById(ctx, client, typeName, id, regionId, lang)
		if err != nil {
			return nil, "", err
		}
		if object == nil {
			// A pending result must be non-nil: StateChangeConf counts nil results as
			// not-found and gives up after its NotFoundChecks budget, long before the
			// operation timeout.
			return map[string]interface{}{}, "pending", nil
		}
		return object, "found", nil
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"found"}, threatDetectionProductRemainingBudget(ctx), 0, refresh)
	stateConf.PollInterval = threatDetectionProductPollInterval
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: product %s was not visible in ListProducts: %w", typeName, id, err)
	}
	object, ok := result.(map[string]interface{})
	if !ok || object == nil {
		return nil, fmt.Errorf("%s: product %s returned no usable object after it became visible", typeName, id)
	}
	return object, nil
}

// threatDetectionProductUpdateConverged reports whether a listed product already
// reflects the update. A changed target name is sufficient only when vendor is
// unchanged or also visibly correct; otherwise update_time must strictly advance from
// state or a pre-update baseline. An arbitrary timestamp from the old object is never
// convergence evidence.
func threatDetectionProductUpdateConverged(object map[string]interface{}, wantName, wantVendor, priorName, priorVendor string, priorUpdateTime int64, priorUpdateKnown bool) bool {
	wantName = strings.TrimSpace(wantName)
	wantVendor = strings.TrimSpace(wantVendor)
	priorName = strings.TrimSpace(priorName)
	priorVendor = strings.TrimSpace(priorVendor)
	name := threatDetectionProductNameFromObject(object)
	nameChanged := wantName != "" && wantName != priorName
	vendorChanged := wantVendor != "" && wantVendor != priorVendor
	if nameChanged && wantName != "" && name != "" && name != wantName {
		return false
	}
	vendor := strings.TrimSpace(threatDetectionProductString(object, "VendorName"))
	if vendorChanged && wantVendor != "" && vendor != "" && vendor != wantVendor {
		return false
	}
	if nameChanged && name == wantName && (!vendorChanged || vendor == wantVendor) {
		// A target name proves the whole update only when vendor is unchanged or the
		// response also confirms the target vendor. An omitted vendor needs timestamp evidence.
		return true
	}
	if vendorChanged && vendor == wantVendor && (!nameChanged || name == wantName) {
		return true
	}
	newTime, hasUpdateTime := threatDetectionProductObjectInt64(object, "UpdateTime")
	if priorUpdateKnown {
		// Name did not change, so the only positive evidence is a strictly advancing
		// update_time; an omitted, unparsable, unchanged or regressing value is not
		// convergence and keeps the waiter polling.
		return hasUpdateTime && newTime > priorUpdateTime
	}
	// A same-name update without a comparable pre-update baseline cannot distinguish
	// this object from the old one, even if it carries a parsable update_time.
	return false
}

// threatDetectionProductWaitUpdated polls until the target name is visible or a
// same-name update advances update_time from a known pre-update baseline. An accepted
// update without comparable evidence times out and the resource keeps its old state.
func threatDetectionProductWaitUpdated(ctx context.Context, client *tfclient.AliyunClient, typeName, id, regionId, lang, wantName, wantVendor, priorName, priorVendor string, priorUpdateTime int64, priorUpdateKnown bool) (map[string]interface{}, error) {
	refresh := func() (interface{}, string, error) {
		object, err := threatDetectionProductFindById(ctx, client, typeName, id, regionId, lang)
		if err != nil {
			return nil, "", err
		}
		if object == nil {
			return map[string]interface{}{}, "pending", nil
		}
		if !threatDetectionProductUpdateConverged(object, wantName, wantVendor, priorName, priorVendor, priorUpdateTime, priorUpdateKnown) {
			return map[string]interface{}{}, "pending", nil
		}
		return object, "updated", nil
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"updated"}, threatDetectionProductRemainingBudget(ctx), 0, refresh)
	stateConf.PollInterval = threatDetectionProductPollInterval
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: product %s update was not visible in ListProducts: %w", typeName, id, err)
	}
	object, ok := result.(map[string]interface{})
	if !ok || object == nil {
		return nil, fmt.Errorf("%s: product %s returned no usable object after the update became visible", typeName, id)
	}
	return object, nil
}

// threatDetectionProductWaitGone polls the listing until the product's absence is
// confirmed or the remaining operation budget elapses, so a delete is only reported
// complete once the product is actually gone from the data center.
func threatDetectionProductWaitGone(ctx context.Context, client *tfclient.AliyunClient, typeName, id, regionId, lang string) error {
	refresh := func() (interface{}, string, error) {
		object, err := threatDetectionProductFindByIdConfirmed(ctx, client, typeName, id, regionId, lang)
		if err != nil {
			return nil, "", err
		}
		if object == nil {
			// With an empty Target list the waiter treats a nil result as the success
			// condition; a still-present product returns non-nil so the wait keeps
			// polling until the operation budget elapses.
			return nil, "", nil
		}
		return object, "present", nil
	}
	stateConf := helper.BuildStateConf([]string{"present"}, []string{}, threatDetectionProductRemainingBudget(ctx), 0, refresh)
	stateConf.PollInterval = threatDetectionProductPollInterval
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("%s: product %s still exists after the delete wait: %w", typeName, id, err)
	}
	return nil
}

// threatDetectionProductCreateOutcomeUnknown reports whether a failed CreateProduct
// may still have registered the product remotely. CreateProduct carries no client
// idempotency token, so the caller returns an explicit import instruction and never
// adopts a merely matching product. Provably unsent or rejected calls are not unknown.
func threatDetectionProductCreateOutcomeUnknown(err error) bool {
	for err != nil {
		if stderrors.Is(err, tfclient.ErrRpcRequestNotSent) || stderrors.Is(err, tfclient.ErrRpcRejectedResponse) || threatDetectionProductRequestNotSentTransport(err) {
			return false
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			if threatDetectionProductBusinessRejection(sdkErr) {
				return false
			}
			status := tea.IntValue(sdkErr.StatusCode)
			if status == http.StatusRequestTimeout {
				return true
			}
			return (status >= 500 && status < 600) || (status >= 200 && status < 300)
		}
		if stderrors.Is(err, tfclient.ErrUnreadableResponse) {
			return true
		}
		if stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled) || stderrors.Is(err, io.EOF) || stderrors.Is(err, io.ErrUnexpectedEOF) {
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
		if e, ok := err.(*errs.ComplexError); ok && e.Cause != nil {
			err = e.Cause
			continue
		}
		return false
	}
	return false
}

func threatDetectionProductString(object map[string]interface{}, key string) string {
	if value, ok := object[key].(string); ok {
		return value
	}
	return ""
}

func threatDetectionProductObjectInt64(object map[string]interface{}, key string) (int64, bool) {
	value, ok := object[key]
	if !ok || value == nil {
		return 0, false
	}
	return threatDetectionProductInt64(value)
}

func threatDetectionProductObjectBool(object map[string]interface{}, key string) (bool, bool) {
	if value, ok := object[key].(bool); ok {
		return value, true
	}
	return false, false
}

// threatDetectionProductInt64 reads an integer from a decoded RPC response. The
// RPC client decodes JSON into interface{} values, so integer members such as the
// millisecond timestamps and ingestion counts arrive as float64; json.Number is
// accepted as well in case the decoder keeps the digits exact.
func threatDetectionProductInt64(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return n, true
	case float64:
		// Above 2^53 a float64 no longer represents every integer, so a decoded
		// identifier could already be rounded. Rejecting it makes the caller keep the
		// prior value instead of persisting a corrupted number.
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || math.Abs(v) >= float64(int64(1)<<53) {
			return 0, false
		}
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}
