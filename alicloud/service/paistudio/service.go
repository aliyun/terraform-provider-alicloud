// Package paistudio implements the Terraform Plugin Framework resource for the
// PAI Studio (PaiStudio) product. The Resource Group API is ROA/RESTful under
// /api/v1/resources with API version 2022-01-12.
package paistudio

import (
	"encoding/json"
	stderrors "errors"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// PAI Studio API identity. The POP product code is PaiStudio; the ROA client
// lower-cases it before resolving the regional pai.<region>.aliyuncs.com
// endpoint (see alicloud/client/config/endpoint_rules.go).
const (
	paiStudioProduct = "PaiStudio"
	paiStudioVersion = "2022-01-12"

	resourceGroupPath                  = "/api/v1/resources"
	resourceGroupTagPath               = "/api/v1/tags"
	resourceGroupTypeName              = "alicloud_pai_resource_group"
	resourceGroupTagResourceType       = "ResourceGroup"
	resourceGroupConstResourceTypeName = "ResourceGroup"
)

// Operation budgets. The Resource Group APIs are single synchronous calls; the
// delete operation polls GetResourceGroup until the group disappears within the
// same delete budget.
const (
	resourceGroupCreateTimeout = 5 * time.Minute
	resourceGroupReadTimeout   = 5 * time.Minute
	resourceGroupUpdateTimeout = 5 * time.Minute
	resourceGroupDeleteTimeout = 5 * time.Minute
)

// Service is the PaiStudio service handle shared by the product package.
type Service struct {
	client *tfclient.AliyunClient
}

func NewService(client *tfclient.AliyunClient) *Service {
	return &Service{client: client}
}

// isResourceGroupMissing reports whether err proves the addressed resource
// group is gone. Only errors synthesized by this package and API responses that
// explicitly report a missing group qualify: GetResourceGroup answers a missing
// group with HTTP 400 BadRequest and a "not existed" / "record not found"
// message (verified against the live API), and HTTP 404 is accepted too. Any
// other error (403, throttling, validation 400, 5xx) is never treated as
// absence.
func isResourceGroupMissing(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsProviderNotFound(err) {
		return true
	}
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		return false
	}
	status := tea.IntValue(sdkErr.StatusCode)
	if status == 404 {
		return true
	}
	if status != 400 || !strings.EqualFold(tea.StringValue(sdkErr.Code), "BadRequest") {
		return false
	}
	message := strings.ToLower(tea.StringValue(sdkErr.Message))
	return strings.Contains(message, "not existed") || strings.Contains(message, "record not found")
}

// stringValue reads the first non-empty textual field among keys. The ROA
// transport decodes JSON numbers as json.Number and may return numbers where
// the API declares strings, so every scalar encoding is coerced.
func stringValue(object map[string]interface{}, keys ...string) string {
	if object == nil {
		return ""
	}
	for _, key := range keys {
		switch v := object[key].(type) {
		case string:
			if v != "" {
				return v
			}
		case json.Number:
			if v.String() != "" {
				return v.String()
			}
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		case int:
			return strconv.Itoa(v)
		case int64:
			return strconv.FormatInt(v, 10)
		case bool:
			return strconv.FormatBool(v)
		}
	}
	return ""
}

// boolValue reads the first present boolean field among keys and reports
// whether a usable value was found.
func boolValue(object map[string]interface{}, keys ...string) (bool, bool) {
	if object == nil {
		return false, false
	}
	for _, key := range keys {
		switch v := object[key].(type) {
		case bool:
			return v, true
		case string:
			if v == "true" || v == "True" {
				return true, true
			}
			if v == "false" || v == "False" {
				return false, true
			}
		}
	}
	return false, false
}

// stringListValue reads a list of strings from the first present list field
// among keys.
func stringListValue(object map[string]interface{}, keys ...string) []string {
	if object == nil {
		return nil
	}
	for _, key := range keys {
		raw, ok := object[key]
		if !ok || raw == nil {
			continue
		}
		array, ok := raw.([]interface{})
		if !ok {
			continue
		}
		out := make([]string, 0, len(array))
		for _, item := range array {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
