package bailian

import (
	"fmt"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
)

// ModelStudio is the OpenAPI product code for 百炼 (Bailian). The service
// package is named after the brand "bailian" per the frozen route plan, while
// the RPC/ROA product string and endpoint key stay on the API product code.
const (
	bailianProduct = "ModelStudio"
	bailianVersion = "2026-02-10"
)

// Service wraps the ModelStudio API calls used by the bailian resources and
// data sources. The root alicloud package cannot be imported from a service
// package, so the encapsulated calls live here with the resource and data
// source files.
type Service struct {
	client *connectivity.AliyunClient
}

// bailianRoaGetFunc / bailianRoaPostFunc mirror the connectivity.AliyunClient
// RoaGet / RoaPost signatures. The testable cores of the service calls accept
// them so unit tests can inject request-level responses (the maxcompute
// WithRoaGet pattern) — notably for the P1 403 permission-denial regressions
// — without a live AliyunClient.
type (
	bailianRoaGetFunc  func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}) (map[string]interface{}, error)
	bailianRoaPostFunc func(apiProductCode string, apiVersion string, pathName string, query map[string]*string, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error)
)

// NewService is the exported constructor: the client field stays unexported,
// so callers outside the package build values with it.
func NewService(client *connectivity.AliyunClient) *Service {
	return &Service{client: client}
}

// bailianFlatten serializes a nested value into indexed dot-notation keys, e.g.
// "models.1.model" or "auth.modelAccessScope.allowAllModels". ModelStudio ROA
// APIs declare array/object formData parameters with style "flat", so POP
// rejects a JSON array/object ("Illegal parameter serialization format. Flat
// format is required.") and instead expects the flattened 1-indexed keys.
// Arrays use 1-based indices (models.1, models.2); nested objects use dotted
// field names; scalars are written verbatim. nil scalars are skipped so that
// optional fields are not sent.
func bailianFlatten(request map[string]interface{}, key string, raw interface{}) {
	switch v := raw.(type) {
	case []interface{}:
		for i, item := range v {
			bailianFlatten(request, fmt.Sprintf("%s.%d", key, i+1), item)
		}
	case []map[string]interface{}:
		for i, item := range v {
			bailianFlatten(request, fmt.Sprintf("%s.%d", key, i+1), item)
		}
	case map[string]interface{}:
		for name, item := range v {
			bailianFlatten(request, key+"."+name, item)
		}
	default:
		if v != nil {
			request[key] = v
		}
	}
}
