// Package sandbox implements the Framework resources and data sources for the
// Alibaba Cloud Sandbox (Agent Sandbox) product. The Sandbox API is ROA/RESTful
// (path-style), version 2026-08-20, and returns a {code,message,requestId,<payload>}
// envelope where a successful response carries code "200".
package sandbox

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Sandbox API identity. The product code is lower-cased by the ROA client before
// the endpoint map lookup, so the irregularProductEndpoint key must be "sandbox".
const (
	sandboxProduct = "sandbox"
	sandboxVersion = "2026-08-20"
	// pathPrefix is the common REST path prefix shared by every Sandbox operation.
	pathPrefix = "/pop/2026-08-20/"
)

// Resource-level timeouts. terraform-plugin-framework has no user-configurable
// resource timeouts yet, so these mirror the SDKv2 defaults the rest of the
// provider uses for create/update/delete.
const (
	sandboxCreateTimeout = 5 * time.Minute
	sandboxUpdateTimeout = 5 * time.Minute
	sandboxDeleteTimeout = 5 * time.Minute
	sandboxReadTimeout   = 5 * time.Minute
)

// Lifecycle status values surfaced by the Sandbox API. Waiters compare against
// these to decide whether a transition is still in progress or has failed.
const (
	// Team: active -> deleting -> delete_failed
	teamStatusActive       = "active"
	teamStatusDeleting     = "deleting"
	teamStatusDeleteFailed = "delete_failed"
)

// notFoundErrorCodes are the Sandbox error identifiers that mean a resource no
// longer exists. The exact codes are confirmed empirically during ACC; until a
// dedicated code is observed, message-based detection in errs.NotFoundError is
// the fallback. New observed codes are appended here.
var notFoundErrorCodes = []string{
	"TeamNotFound",
	"TemplateNotFound",
	"TemplateCacheNotFound",
	"VolumeNotFound",
	"ApiKeyNotFound",
	"QuotaNotFound",
	"ResourceNotFound",
	"NotFound",
}

// Service is the Sandbox service handle. Every resource and data source in this
// package obtains it via NewService(r.Meta()) / NewService(d.Meta()) where the
// embedded fwadapt base exposes the *connectivity.AliyunClient.
type Service struct {
	client *connectivity.AliyunClient
}

func NewService(client *connectivity.AliyunClient) *Service {
	return &Service{client: client}
}

// notFound reports whether err represents a Sandbox "resource not found"
// condition. The API returns a non-200 code/message envelope that formatError
// converts into a tea SDK error; both the dedicated not-found codes and the
// shared message-based detector are accepted so behaviour stays correct even
// before the exact upstream code is empirically pinned.
func notFound(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsExpectedErrors(err, notFoundErrorCodes) {
		return true
	}
	return errs.NotFoundError(err)
}

// extractObject returns the named object payload from a Sandbox response.
// On a successful call the envelope has already been validated by formatError,
// so the only remaining task is to assert the payload's shape.
func extractObject(resp map[string]interface{}, key string) map[string]interface{} {
	if v, ok := resp[key].(map[string]interface{}); ok {
		return v
	}
	return map[string]interface{}{}
}

// extractList returns the named array payload from a Sandbox response.
func extractList(resp map[string]interface{}, key string) []interface{} {
	if v, ok := resp[key].([]interface{}); ok {
		return v
	}
	return nil
}

// strPtr returns a pointer to v; the ROA query map is map[string]*string.
func strPtr(v string) *string { return &v }

// Framework state mappers. Each reads a field from a Sandbox response object
// and returns the corresponding framework typed value, mapping every transport
// encoding (string/float64/json.Number/int/int64/bool) and nulling absent
// fields so planned values do not collapse to zero on refresh.

func strType(object map[string]interface{}, key string) types.String {
	v := stringValue(object, key)
	if v == "" {
		return types.StringNull()
	}
	return types.StringValue(v)
}

func boolType(object map[string]interface{}, key string) types.Bool {
	if object == nil {
		return types.BoolNull()
	}
	switch v := object[key].(type) {
	case bool:
		return types.BoolValue(v)
	case string:
		return types.BoolValue(v == "true" || v == "True")
	}
	return types.BoolNull()
}

// stringValue reads a string field from a Sandbox response object. The tea-rpc
// client decodes numbers as float64/json.Number and is occasionally absent, so
// every numeric-looking value that is semantically a string is coerced.
func stringValue(object map[string]interface{}, key string) string {
	if object == nil {
		return ""
	}
	switch v := object[key].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case json.Number:
		return v.String()
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

// respStr reads a string field from a Sandbox response object and falls back to
// the prior (plan/state) value when the response omits or empties the field.
// Sandbox Create/Update responses are not guaranteed to echo every input
// field even though the OpenAPI schema declares it; without this fallback the
// provider would set a Required attribute to null after apply while the plan
// held a known value, triggering "Provider produced inconsistent result after
// apply". An empty value is treated like an omitted field here; description,
// where a present empty string is meaningful (a cleared value), is mapped by
// teamDescriptionState instead.
func respStr(object map[string]interface{}, key string, prior types.String) types.String {
	v := strType(object, key)
	if v.IsNull() && !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return v
}

// respBool reads a boolean field from a Sandbox response object, falling back to
// the prior value when the response omits it. See respStr for the rationale.
func respBool(object map[string]interface{}, key string, prior types.Bool) types.Bool {
	v := boolType(object, key)
	if v.IsNull() && !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return v
}

// intValue reads an integer field from a Sandbox response object. The transport
// may encode numbers as float64, json.Number, int, int64 or a numeric string.
func intValue(object map[string]interface{}, key string) int64 {
	if object == nil {
		return 0
	}
	switch v := object[key].(type) {
	case float64:
		return int64(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
	case int:
		return int64(v)
	case int64:
		return v
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return 0
}
