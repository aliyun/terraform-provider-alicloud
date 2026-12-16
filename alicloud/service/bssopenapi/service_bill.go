package bssopenapi

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// The bill query APIs (QueryAccountBill and DescribeInstanceBill) live on the
// 2017-12-14 version of BssOpenApi, unlike the report definition APIs that
// arrived with 2023-09-30.
const (
	bssBillAPIVersion = "2017-12-14"
	bssBillCallBudget = 5 * time.Minute
	// Both query APIs accept at most 300 records per call; asking for the
	// maximum keeps the number of throttling-limited round trips low.
	bssBillMaxRecordsPerPage = 300
)

// bssBillRpcPost sends one read-only bill query under the standard read retry
// policy. The bill APIs throttle at 10 requests per second, so throttling and
// transient failures are retried inside the caller's budget.
func bssBillRpcPost(ctx context.Context, client *connectivity.AliyunClient, typeName, action string, request map[string]interface{}) (map[string]interface{}, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%s was not sent: %v", action, ctxErr), errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	opCtx, cancel := context.WithTimeout(ctx, bssBillCallBudget)
	defer cancel()
	call := func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(opCtx, "BssOpenApi", bssBillAPIVersion, action, nil, request)
	}
	response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultReadPolicy(), call)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, typeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}

// bssBillDataObject returns the Data member of a bill query response.
func bssBillDataObject(response map[string]interface{}, typeName, action string) (map[string]interface{}, error) {
	raw, ok := response["Data"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("%s: the %s response has no Data member: %v", typeName, action, response)
	}
	data, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("%s: the Data member of the %s response is %T, not an object", typeName, action, raw)
	}
	return data, nil
}

// bssBillDataObjectList returns one page of bill records. QueryAccountBill
// nests the records under Data.Items.Item while DescribeInstanceBill returns
// them directly as Data.Items, so the member chain is passed by the caller.
func bssBillDataObjectList(data map[string]interface{}, typeName, action, member string, chain []string) ([]map[string]interface{}, error) {
	raw := data[member]
	for _, key := range chain {
		if raw == nil {
			break
		}
		object, ok := raw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s: the %s member of the %s response is %T, not an object", typeName, member, action, raw)
		}
		raw = object[key]
	}
	if raw == nil {
		return make([]map[string]interface{}, 0), nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s: the %s member of the %s response is %T, not a list", typeName, member, action, raw)
	}
	objects := make([]map[string]interface{}, 0, len(items))
	for i, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s: the %s response returned %T at %s[%d], not an object", typeName, action, item, member, i)
		}
		objects = append(objects, object)
	}
	return objects, nil
}

// bssBillPageReader reads one page of a bill query under the request the
// pagination loop shaped for it. The loops below take it as an argument so a
// unit test can drive them with scripted pages instead of a live service.
type bssBillPageReader func(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error)

// queryBssOpenApiAccountBill runs QueryAccountBill and follows its page-based
// pagination until every record of the query is collected. The last page's Data
// member is returned with it, because the account identity fields it carries
// are the same on every page.
func queryBssOpenApiAccountBill(ctx context.Context, client *connectivity.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, []map[string]interface{}, error) {
	readPage := func(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
		return bssBillRpcPost(ctx, client, typeName, "QueryAccountBill", request)
	}
	return bssQueryAccountBillPages(ctx, typeName, request, readPage)
}

// bssQueryAccountBillPages walks the page-based pagination of QueryAccountBill
// until every record of the query is collected. The last page's Data member is
// returned with it, because the account identity fields it carries are the
// same on every page.
func bssQueryAccountBillPages(ctx context.Context, typeName string, request map[string]interface{}, readPage bssBillPageReader) (map[string]interface{}, []map[string]interface{}, error) {
	request["PageSize"] = bssBillMaxRecordsPerPage
	items := make([]map[string]interface{}, 0)
	var data map[string]interface{}
	var totalCount int64 = -1
	for pageNum := int64(1); ; pageNum++ {
		request["PageNum"] = pageNum
		response, err := readPage(ctx, request)
		if err != nil {
			// A product filter no product can match is a query that matches
			// nothing, not a failed read: answer with the empty bill the
			// service should have returned. The service evaluates the filter
			// before any record is returned, so this can only surface on a
			// first page; a later page erroring this way is propagated.
			if len(items) == 0 && bssBillIsProductNotFind(err) {
				return map[string]interface{}{}, items, nil
			}
			return nil, nil, err
		}
		data, err = bssBillDataObject(response, typeName, "QueryAccountBill")
		if err != nil {
			return nil, nil, err
		}
		pageItems, err := bssBillDataObjectList(data, typeName, "QueryAccountBill", "Items", []string{"Item"})
		if err != nil {
			return nil, nil, err
		}
		items = append(items, pageItems...)
		if count, ok := bssReportDefinitionInt64(data["TotalCount"]); ok && count > totalCount {
			totalCount = count
		}
		// A page shorter than the size asked for is the last page, so the
		// loop also ends when TotalCount is absent or carries a type the
		// decoder does not recognize, instead of walking page numbers until
		// the read budget expires.
		if len(pageItems) < bssBillMaxRecordsPerPage || (totalCount >= 0 && int64(len(items)) >= totalCount) {
			return data, items, nil
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, nil, ctxErr
		}
	}
}

// bssBillIsProductNotFind reports whether a bill query failed because its
// product filter matches no product the service bills. The bill query APIs
// answer such a query with SDK error code ProductNotFind over HTTP 200
// instead of an empty bill; the error reaches this layer wrapped by
// errs.WrapErrorf, so the original SDK error is unwrapped first.
func bssBillIsProductNotFind(err error) bool {
	if err == nil {
		return false
	}
	if complexErr, ok := err.(*errs.ComplexError); ok {
		return bssBillIsProductNotFind(complexErr.Cause)
	}
	sdkErr, ok := err.(*tea.SDKError)
	if !ok {
		return false
	}
	return tea.StringValue(sdkErr.Code) == "ProductNotFind"
}

// describeBssOpenApiInstanceBill runs DescribeInstanceBill and follows its
// token-based pagination until the service reports that every record has been
// read. The last page's Data member is returned with it, because the account
// identity fields it carries are the same on every page.
func describeBssOpenApiInstanceBill(ctx context.Context, client *connectivity.AliyunClient, typeName string, request map[string]interface{}) (map[string]interface{}, []map[string]interface{}, error) {
	readPage := func(ctx context.Context, request map[string]interface{}) (map[string]interface{}, error) {
		return bssBillRpcPost(ctx, client, typeName, "DescribeInstanceBill", request)
	}
	return bssDescribeInstanceBillPages(ctx, typeName, request, readPage)
}

// bssDescribeInstanceBillPages walks the token-based pagination of
// DescribeInstanceBill until the service reports that every record has been
// read. The last page's Data member is returned with it, because the account
// identity fields it carries are the same on every page.
func bssDescribeInstanceBillPages(ctx context.Context, typeName string, request map[string]interface{}, readPage bssBillPageReader) (map[string]interface{}, []map[string]interface{}, error) {
	request["MaxResults"] = bssBillMaxRecordsPerPage
	items := make([]map[string]interface{}, 0)
	var data map[string]interface{}
	for token := ""; ; {
		if token != "" {
			request["NextToken"] = token
		}
		response, err := readPage(ctx, request)
		if err != nil {
			// A product filter no product can match is a query that matches
			// nothing, not a failed read: answer with the empty bill the
			// service should have returned. The service evaluates the filter
			// before any record is returned, so this can only surface on a
			// first page; a later page erroring this way is propagated.
			if len(items) == 0 && bssBillIsProductNotFind(err) {
				return map[string]interface{}{}, items, nil
			}
			return nil, nil, err
		}
		data, err = bssBillDataObject(response, typeName, "DescribeInstanceBill")
		if err != nil {
			return nil, nil, err
		}
		pageItems, err := bssBillDataObjectList(data, typeName, "DescribeInstanceBill", "Items", nil)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, pageItems...)
		next, _ := data["NextToken"].(string)
		if next == "" {
			return data, items, nil
		}
		// A page that carries no records but offers a next page contradicts
		// the pagination contract the data source documents, and a repeated
		// token would re-fetch the same page until the read budget expires;
		// both are reported instead of silently ending or looping.
		if len(pageItems) == 0 {
			return nil, nil, fmt.Errorf("%s: the DescribeInstanceBill response returned no records but offered a next page token", typeName)
		}
		if next == token {
			return nil, nil, fmt.Errorf("%s: the DescribeInstanceBill response repeated the next page token %q", typeName, next)
		}
		token = next
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, nil, ctxErr
		}
	}
}

// bssBillFloat64 reads an amount from a decoded RPC response. The RPC client
// decodes JSON into interface{} values, so a number arrives as float64; some
// members of the bill APIs are documented as strings even though they carry
// numeric values, and json.Number is accepted as well because a future decoder
// setting would keep the digits exact.
func bssBillFloat64(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case json.Number:
		f, err := v.Float64()
		if err != nil {
			return 0, false
		}
		return f, true
	case float64:
		return v, true
	case int64:
		return float64(v), true
	case int:
		return float64(v), true
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, false
		}
		return f, true
	default:
		return 0, false
	}
}

// bssBillRecord pairs one bill record with the stable identity the data
// sources derive from it, so the list can be sorted before it is built. The
// tie member orders records that share an identity by their content and is
// serialised only for the identities that repeat; the position member keeps
// the record's place among the collected records for diagnostics.
type bssBillRecord struct {
	id       string
	tie      string
	position int
	object   map[string]interface{}
}

// bssBuildBillRecords pairs every collected bill record with the identity a
// data source derives from it and returns the records sorted by that
// identity. Records that share an identity keep a stable relative order by
// comparing a content key, because the pagination order is not stable for
// them either; the key is serialised only for the identities that repeat, so
// a record whose identity is unique is never serialised and no JSON copy of
// it is held for the whole read. A record whose identity is empty falls back
// to its position among the collected records.
func bssBuildBillRecords(objects []map[string]interface{}, identity func(map[string]interface{}) string) []bssBillRecord {
	records := make([]bssBillRecord, 0, len(objects))
	identities := make(map[string]int, len(objects))
	for i, object := range objects {
		itemId := identity(object)
		if strings.Trim(itemId, "|") == "" {
			itemId = fmt.Sprint(i)
		}
		identities[itemId]++
		records = append(records, bssBillRecord{id: itemId, position: i, object: object})
	}
	for i := range records {
		if identities[records[i].id] < 2 {
			continue
		}
		tie, _ := json.Marshal(records[i].object)
		records[i].tie = string(tie)
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].id != records[j].id {
			return records[i].id < records[j].id
		}
		return records[i].tie < records[j].tie
	})
	return records
}
