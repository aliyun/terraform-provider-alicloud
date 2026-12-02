package starrocks

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// starRocksListMaxPages bounds the PageNumber walk so a gateway that keeps
// returning full pages cannot loop forever; reaching it with a remainder
// left is reported instead of silently truncated.
const starRocksListMaxPages = 100

// starRocksListTotal reads the authoritative Total count DescribeInstances
// reports for the current filters; the collected items are reconciled
// against it so a successful return can never be silently incomplete.
func starRocksListTotal(response map[string]interface{}) (int64, error) {
	v, err := jsonpath.Get("$.Total", response)
	if err != nil {
		return 0, fmt.Errorf("the DescribeInstances response carries no Total count")
	}
	switch t := v.(type) {
	case json.Number:
		if n, e := t.Int64(); e == nil && n >= 0 {
			return n, nil
		}
	case float64:
		if t >= 0 && t == math.Trunc(t) {
			return int64(t), nil
		}
	case string:
		if n, e := strconv.ParseInt(t, 10, 64); e == nil && n >= 0 {
			return n, nil
		}
	case int:
		if t >= 0 {
			return int64(t), nil
		}
	case int64:
		if t >= 0 {
			return t, nil
		}
	}
	return 0, fmt.Errorf("the DescribeInstances Total %v is not a valid count", v)
}

// starRocksPageFetcher fetches one DescribeInstances page. It exists as a
// named type so the reconciliation walk can be exercised by unit tests
// without a live client.
type starRocksPageFetcher func(ctx context.Context, pageNumber int) (map[string]interface{}, error)

// ListInstances reads every page of /webapi/starrocks/describeInstances with
// the passed query filters. Each page request goes through
// helper.RetryWithPolicy with the SDK autoRetry disabled, so the retry
// budgets for throttling, transient infrastructure and 5xx errors come from
// the DefaultReadPolicy instead of a double SDK retry layer; the caller's
// ctx bounds the per-page retry budget, and starRocksListPages re-checks it
// before every page so a cancelled Read stops at the next page boundary
// instead of fetching the remaining pages. The endpoint is page based (PageNumber/PageSize
// with an authoritative Total count), so after every page the collected
// items are reconciled against Total: a short page that leaves a remainder,
// a missing or non-array Data field or the page cap with instances left all
// return a locatable error instead of an incomplete listing.
func (s *Service) ListInstances(ctx context.Context, query map[string]*string) (items []interface{}, err error) {
	client := s.client
	action := "/webapi/starrocks/describeInstances"
	request := make(map[string]interface{})
	body := request
	query["RegionId"] = helper.StringPointer(client.RegionId)
	fetchPage := func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		query["PageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber))
		query["PageSize"] = helper.StringPointer(strconv.Itoa(helper.PageSizeLarge))
		response, err := helper.RetryWithPolicy(ctx, 1*time.Minute, helper.DefaultReadPolicy(),
			func() (map[string]interface{}, error) {
				return client.RoaPost("starrocks", "2022-10-19", action, query, nil, body, false)
			})
		logs.AddDebug(action, response, request)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_star_rocks_instances", action, errs.AlibabaCloudSdkGoERROR)
		}
		return response, nil
	}
	return starRocksListPages(ctx, fetchPage)
}

// starRocksListPages walks every DescribeInstances page through fetchPage
// and reconciles the collected items against the authoritative Total count
// each response carries: a short page that leaves a remainder, a missing or
// non-array Data field while instances are still outstanding or the page cap
// with instances left all return a locatable error instead of an incomplete
// listing. The caller's ctx is checked before every page request so a
// cancelled walk stops at the next page boundary.
func starRocksListPages(ctx context.Context, fetchPage starRocksPageFetcher) (items []interface{}, err error) {
	items = make([]interface{}, 0)
	pageNumber := 1
	for {
		if cerr := ctx.Err(); cerr != nil {
			return items, fmt.Errorf("reading alicloud_star_rocks_instances: the DescribeInstances walk stopped before page %d with %d instances collected: %w", pageNumber, len(items), cerr)
		}
		response, err := fetchPage(ctx, pageNumber)
		if err != nil {
			return items, err
		}
		total, terr := starRocksListTotal(response)
		if terr != nil {
			return items, terr
		}
		v, derr := jsonpath.Get("$.Data[*]", response)
		data, ok := v.([]interface{})
		if derr != nil || !ok {
			if int64(len(items)) < total {
				return items, fmt.Errorf("reading alicloud_star_rocks_instances: DescribeInstances page %d carries no Data array while %d of %d instances are collected", pageNumber, len(items), total)
			}
			break
		}
		items = append(items, data...)
		if int64(len(items)) >= total {
			break
		}
		if int64(len(data)) < helper.PageSizeLarge {
			return items, fmt.Errorf("reading alicloud_star_rocks_instances: DescribeInstances page %d returned a short page of %d items while %d of %d instances are collected", pageNumber, len(data), len(items), total)
		}
		if pageNumber >= starRocksListMaxPages {
			return items, fmt.Errorf("reading alicloud_star_rocks_instances: the DescribeInstances walk reached the %d page cap with %d of %d instances collected", starRocksListMaxPages, len(items), total)
		}
		pageNumber++
	}
	return items, nil
}
