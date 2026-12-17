package wafopenapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const wafv3DefenseResourceAPITimeout = 5 * time.Minute

const wafv3DefenseResourcePageSize = 100

const wafv3DefenseResourcePageLimit = 1000

// errWafv3DefenseResourceIncompleteListing reports a protection object
// listing that ended before TotalCount was reached. Callers must not treat the
// partial set as proof that an object is absent.
var errWafv3DefenseResourceIncompleteListing = fmt.Errorf("incomplete WAF 3.0 protection object listing")

// Wafv3DefenseResourceQuery narrows the protection object listing of an
// instance. Empty fields are not sent, so the service decides their default.
type Wafv3DefenseResourceQuery struct {
	Product      string
	ResourceLike string
}

// DescribeWafv3DefenseResources lists the protection objects of an instance,
// optionally filtered by asset type and a fuzzy resource name. Every page is
// collected until TotalCount is reached; a short page is not proof of the end
// and an empty page before TotalCount fails instead of shrinking the set.
func (s *WafOpenapiService) DescribeWafv3DefenseResources(ctx context.Context, instanceId string, query Wafv3DefenseResourceQuery) ([]map[string]interface{}, error) {
	action := "DescribeDefenseResources"
	// The explicit order makes the listing deterministic, so a caller that
	// selects an entry by position gets the same object across reads.
	filter := map[string]interface{}{
		"orderBy": "resource",
		"desc":    false,
	}
	if query.Product != "" {
		filter["product"] = query.Product
	}
	if query.ResourceLike != "" {
		filter["resourceLike"] = query.ResourceLike
	}
	encodedFilter, err := json.Marshal(filter)
	if err != nil {
		return nil, fmt.Errorf("encoding the %s query filter: %w", action, err)
	}
	filterValue := string(encodedFilter)

	objects := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	seenUnnamed := false
	expectedTotal := 0
	for page := 1; ; page++ {
		request := map[string]interface{}{
			"InstanceId": instanceId,
			"RegionId":   s.client.RegionId,
			"PageNumber": page,
			"PageSize":   wafv3DefenseResourcePageSize,
			"Query":      filterValue,
		}

		opCtx, cancel := context.WithTimeout(ctx, wafv3DefenseResourceAPITimeout)
		response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return s.client.RpcPostWithContext(opCtx, "waf-openapi", "2021-10-01", action, nil, request)
		})
		cancel()
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)

		var items []interface{}
		if raw, ok := response["Resources"]; ok && raw != nil {
			var isArray bool
			items, isArray = raw.([]interface{})
			if !isArray {
				return nil, fmt.Errorf("%s returned Resources of type %T instead of an array", action, raw)
			}
		}
		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok || object == nil {
				continue
			}
			if objectInstance, _ := object["InstanceId"].(string); objectInstance != "" && objectInstance != instanceId {
				return nil, fmt.Errorf("%s returned an object of instance %q while listing instance %q", action, objectInstance, instanceId)
			}
			// Pages can overlap when the listing changes between requests. Count
			// every named object once so a duplicate cannot satisfy TotalCount while
			// a real object is still missing. Unnamed objects have no stable key, so
			// a second one fails closed instead of being counted as another object.
			if name, _ := object["Resource"].(string); name != "" {
				if _, ok := seen[name]; ok {
					continue
				}
				seen[name] = struct{}{}
			} else {
				if seenUnnamed {
					return nil, fmt.Errorf("%w: %s returned duplicate objects without a Resource name", errWafv3DefenseResourceIncompleteListing, action)
				}
				seenUnnamed = true
			}
			objects = append(objects, object)
		}

		if rawTotalCount, ok := response["TotalCount"]; ok {
			totalCount, err := strconv.Atoi(fmt.Sprint(rawTotalCount))
			if err != nil || totalCount < 0 {
				return nil, fmt.Errorf("%s returned invalid TotalCount %v", action, rawTotalCount)
			}
			// A smaller total means earlier pages and the current offset no longer
			// describe one consistent collection, even if a later total recovers.
			if totalCount < expectedTotal {
				return nil, fmt.Errorf("%w: %s TotalCount shrank from %d to %d", errWafv3DefenseResourceIncompleteListing, action, expectedTotal, totalCount)
			}
			expectedTotal = totalCount
		}
		if expectedTotal > 0 {
			if len(objects) >= expectedTotal {
				return objects, nil
			}
			if len(items) == 0 || page >= wafv3DefenseResourcePageLimit {
				return nil, fmt.Errorf("%w: collected %d of %d", errWafv3DefenseResourceIncompleteListing, len(objects), expectedTotal)
			}
			continue
		}
		if len(items) < wafv3DefenseResourcePageSize {
			return objects, nil
		}
		if page >= wafv3DefenseResourcePageLimit {
			return nil, fmt.Errorf("%w: reached the %d page limit without a total count", errWafv3DefenseResourceIncompleteListing, page)
		}
	}
}
