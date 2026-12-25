package polardb

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	licenseOrdersTypeName        = "alicloud_polardb_license_orders"
	licenseOrdersAction          = "DescribeLicenseOrders"
	licenseOrdersDefaultPageSize = 30
	// licenseOrdersMaxPages bounds the page sweep so a server that keeps
	// answering full pages forever cannot loop the read.
	licenseOrdersMaxPages = 1000
	// licenseOrdersMaxSweepAttempts bounds how often a sweep that saw the
	// result change between pages is retried for a consistent snapshot.
	licenseOrdersMaxSweepAttempts = 2
)

var (
	_ datasource.DataSource              = &licenseOrdersDataSource{}
	_ datasource.DataSourceWithConfigure = &licenseOrdersDataSource{}
)

func NewLicenseOrdersDataSource() datasource.DataSource {
	return &licenseOrdersDataSource{}
}

type licenseOrdersDataSource struct {
	fwadapt.DataSourceBase
}

type licenseOrdersModel struct {
	Id               types.String `tfsdk:"id"`
	AliyunOrderId    types.String `tfsdk:"aliyun_order_id"`
	PurchaseChannel  types.String `tfsdk:"purchase_channel"`
	PackageType      types.String `tfsdk:"package_type"`
	VirtualOrder     types.Bool   `tfsdk:"virtual_order"`
	PageNumber       types.Int64  `tfsdk:"page_number"`
	PageSize         types.Int64  `tfsdk:"page_size"`
	Ids              types.List   `tfsdk:"ids"`
	TotalRecordCount types.Int64  `tfsdk:"total_record_count"`
	Orders           types.List   `tfsdk:"orders"`
}

var licenseOrdersAttrTypes = map[string]attr.Type{
	"aliyun_order_id":               types.StringType,
	"virtual_order_id":              types.StringType,
	"engine":                        types.StringType,
	"package_type":                  types.StringType,
	"package_validity":              types.StringType,
	"purchase_channel":              types.StringType,
	"activated_code_count":          types.Int64Type,
	"activation_code_quota":         types.Int64Type,
	"allow_empty_system_identifier": types.BoolType,
	"is_virtual_order":              types.BoolType,
	"is_virtual_order_frozen":       types.BoolType,
	"gmt_created":                   types.StringType,
	"gmt_modified":                  types.StringType,
}

var licenseOrdersObjectType = types.ObjectType{AttrTypes: licenseOrdersAttrTypes}

func (d *licenseOrdersDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = licenseOrdersTypeName
}

func (d *licenseOrdersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	// The order list is a ListAttribute of ObjectType rather than a
	// NestedAttribute: protocol version 5 rejects nested attributes.
	resp.Schema = schema.Schema{
		Description: "Provides the list of PolarDB license orders that match the filters. The service currently answers an unfiltered query with an empty list even when orders exist, so query by `aliyun_order_id` to list a specific order.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the matched order IDs.",
			},
			"aliyun_order_id": schema.StringAttribute{
				Optional:    true,
				Description: "The Aliyun order ID to filter by. Because the service returns an empty list for an unfiltered query, set this filter to list a specific order.",
			},
			"purchase_channel": schema.StringAttribute{
				Optional:    true,
				Description: "The purchase channel to filter by. Valid values: `aliyun_market` and `aliyun_public`.",
				Validators: []validator.String{
					stringvalidator.OneOf("aliyun_market", "aliyun_public"),
				},
			},
			"package_type": schema.StringAttribute{
				Optional:    true,
				Description: "The license package type to filter by. Valid values: `single_node_subscribe`, `single_node_long_term`, `primary_backup_subscribe`, `primary_backup_long_term` and `pre_generation_long_term`.",
				Validators: []validator.String{
					stringvalidator.OneOf("single_node_subscribe", "single_node_long_term", "primary_backup_subscribe", "primary_backup_long_term", "pre_generation_long_term"),
				},
			},
			"virtual_order": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to query only virtual orders. Set `true` to return only virtual orders, set `false` to exclude virtual orders, or leave it unset to return every order.",
			},
			"page_number": schema.Int64Attribute{
				Optional:    true,
				Description: "The number of the page the read starts from. Valid values: `1` to `2147483647`, because the service PageNumber is an int32. The data source reads from this page to the end of the result. Defaults to `1`.",
				Validators: []validator.Int64{
					int64validator.Between(1, math.MaxInt32),
				},
			},
			"page_size": schema.Int64Attribute{
				Optional:    true,
				Description: "The number of entries per page. Valid values: `1` to `100`. Defaults to `30`.",
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of the Aliyun order IDs of the matched orders, sorted in ascending order.",
			},
			"total_record_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of records the service reports for the filters, independent of the pages this read returns.",
			},
			"orders": schema.ListAttribute{
				Computed:    true,
				ElementType: licenseOrdersObjectType,
				Description: "A list of license orders that match the filters. Every element carries the fields of the DescribeLicenseOrders entry.",
			},
		},
	}
}

func (d *licenseOrdersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", licenseOrdersTypeName),
			"The configuration still contains unknown values, so the filters they define cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model licenseOrdersModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, licenseOrderOperationTimeout)
	defer cancel()

	model, err := d.load(opCtx, d.Meta(), model)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", licenseOrdersTypeName, licenseOrdersAction),
			errs.WrapErrorf(err, errs.DataDefaultErrorMsg, licenseOrdersTypeName, licenseOrdersAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// licenseOrderRow is one collected DescribeLicenseOrders element together with
// its decoded identity.
type licenseOrderRow struct {
	id     string
	object map[string]interface{}
}

// load performs the whole read: it builds the request, follows every page from
// the configured start page to the end of the result, decodes the orders and
// returns the state model. Read only adds the diagnostics and the state write,
// so the same request-to-state path can be exercised directly.
func (d *licenseOrdersDataSource) load(ctx context.Context, client licenseOrderClient, model licenseOrdersModel) (licenseOrdersModel, error) {
	request := licenseOrdersRequest(model)

	// The service contract defines PageNumber and PageSize as int32, so the
	// configured values are validated again here instead of relying on the
	// Schema alone: the offsets below are computed in int64 and must never be
	// derived from a value the API cannot represent.
	pageSize := int64(licenseOrdersDefaultPageSize)
	if !model.PageSize.IsNull() && !model.PageSize.IsUnknown() {
		pageSize = model.PageSize.ValueInt64()
	}
	if pageSize < 1 || pageSize > 100 {
		return model, fmt.Errorf("%s page_size must be between 1 and 100, got %d", licenseOrdersTypeName, pageSize)
	}
	pageNumber := int64(1)
	if !model.PageNumber.IsNull() && !model.PageNumber.IsUnknown() {
		pageNumber = model.PageNumber.ValueInt64()
	}
	if pageNumber < 1 || pageNumber > math.MaxInt32 {
		return model, fmt.Errorf("%s page_number must be between 1 and %d because %s PageNumber is an int32, got %d", licenseOrdersTypeName, int64(math.MaxInt32), licenseOrdersAction, pageNumber)
	}

	// Pages are answered at different times, so a concurrent change can shift
	// rows between pages. A drifting sweep is not a read failure: retry the
	// sweep for a consistent snapshot and keep the most complete result when
	// the service keeps changing. A result that is still missing rows after the
	// retries is reported incomplete instead of being written to state silently.
	var matched []licenseOrderRow
	var total int64
	var readable int64
	var matchedStable bool
	var matchedIncomplete bool
	haveResult := false
	for attempt := 0; attempt < licenseOrdersMaxSweepAttempts; attempt++ {
		rows, sweepTotal, sweepReadable, stable, incomplete, err := licenseOrdersSweep(ctx, client, request, pageNumber, pageSize)
		if err != nil {
			return model, err
		}
		if !haveResult || stable || len(rows) >= len(matched) {
			matched, total, readable, matchedStable, matchedIncomplete, haveResult = rows, sweepTotal, sweepReadable, stable, incomplete, true
		}
		if stable {
			break
		}
	}

	// An unstable sweep that still misses rows the reported total expects, or
	// that ended without being able to prove the collected rows are complete,
	// cannot be written as a complete result.
	if !matchedStable && (matchedIncomplete || (readable > 0 && int64(len(matched)) < readable)) {
		return model, fmt.Errorf("%s returned %d rows while TotalRecordCount reports %d for a read that started at page %d; the result was not returned because it would be incomplete", licenseOrdersAction, len(matched), total, pageNumber)
	}

	// Sort the objects themselves so ids, orders and every other
	// index-aligned view describe the same element.
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].id < matched[j].id
	})

	ids := make([]string, 0, len(matched))
	elements := make([]attr.Value, 0, len(matched))
	for _, entry := range matched {
		ids = append(ids, entry.id)
		element, err := licenseOrdersObject(entry.object, entry.id)
		if err != nil {
			return model, err
		}
		elements = append(elements, element)
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = types.ListValueMust(types.StringType, licenseOrdersStringValues(ids))
	model.TotalRecordCount = types.Int64Value(total)
	model.Orders = types.ListValueMust(licenseOrdersObjectType, elements)
	return model, nil
}

// licenseOrdersSweep walks the pages from startPage and returns the distinct
// rows collected plus the last reported total. A page that answers fewer rows
// than pageSize is not the end of the result: the sweep keeps requesting pages
// until the collected rows cover the rows expected after the start page, a page
// answers no rows, or the page bound is reached. The first answered page fixes
// the effective page length for the start-page offset because the service may
// cap the page length below the requested pageSize. Rows a concurrent change
// moved onto a later page are skipped instead of failing the read; stable is
// false when the sweep saw the result change between pages so the caller can
// retry for a consistent snapshot. Reaching the page bound while rows are still
// missing reports the read incomplete instead of returning a silent truncation.
// incomplete reports that the sweep ended without proving the collected rows
// are complete, even when the row-count guard alone would not catch it.
// Page numbers stay within the service's int32 PageNumber contract and are
// rejected before a request once they leave it. Offsets are computed in int64:
// with the page number and page size bounds above, the offset multiplication
// cannot wrap on any architecture, and a large offset simply yields an empty
// result instead of an error.
func licenseOrdersSweep(ctx context.Context, client licenseOrderClient, request map[string]interface{}, startPage, pageSize int64) (rows []licenseOrderRow, total int64, readable int64, stable bool, incomplete bool, err error) {
	seen := make(map[string]struct{})
	stable = true
	effectivePageSize := pageSize
	// The page length that defines the start-page offset is known directly for
	// the first page; for a later start page the first answered page has to be
	// interpreted with the next page.
	pageSizeKnown := startPage == 1
	shortFirstPage := false
	shortFirstPageLen := int64(0)
	for page := 0; page < licenseOrdersMaxPages; page++ {
		pageNumber := startPage + int64(page)
		if pageNumber > math.MaxInt32 {
			return nil, total, readable, false, true, fmt.Errorf("%s cannot request page %d because the service PageNumber is an int32; the result was not returned because it would be incomplete", licenseOrdersAction, pageNumber)
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, total, readable, false, incomplete, fmt.Errorf("%s read stopped before page %d was requested: %v; the result was not returned because it would be incomplete", licenseOrdersAction, pageNumber, ctxErr)
		}
		request["PageNumber"] = pageNumber
		request["PageSize"] = pageSize
		response, err := helper.RetryWithPolicy(ctx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "polardb", "2017-08-01", licenseOrdersAction, nil, request)
		})
		logs.AddDebug(licenseOrdersAction, response, request)
		if err != nil {
			return nil, total, readable, false, incomplete, err
		}

		items, err := licenseOrderItems(response, licenseOrdersAction)
		if err != nil {
			return nil, total, readable, false, incomplete, err
		}
		total, err = licenseOrdersTotalRecordCount(response, licenseOrdersAction)
		if err != nil {
			return nil, total, readable, false, incomplete, err
		}
		if !pageSizeKnown && page == 0 {
			switch {
			case len(items) == 0 || int64(len(items)) >= pageSize:
				effectivePageSize = pageSize
				pageSizeKnown = true
			default:
				// A page shorter than pageSize is either a server-capped page
				// length or the last page of the result; the next page tells
				// them apart.
				shortFirstPage = true
				shortFirstPageLen = int64(len(items))
			}
		} else if shortFirstPage {
			shortFirstPage = false
			if len(items) == 0 {
				// The already collected first page was the last page of the
				// result only when the rows from the start page to the end match
				// the requested-page-size offset expectation. Any other count
				// leaves completeness unproven: the short page may have been a
				// capped page whose remaining rows never arrived, so shrinking
				// the expectation to the collected rows would silently accept a
				// partial result. Report the read incomplete after the caller's
				// sweep retries instead.
				expected := total - (startPage-1)*pageSize
				if expected < 0 {
					expected = 0
				}
				readable = expected
				if int64(len(rows)) != expected {
					stable = false
					incomplete = true
				}
				return rows, total, readable, stable, incomplete, nil
			}
			effectivePageSize = shortFirstPageLen
			pageSizeKnown = true
		}
		added := 0
		for _, item := range items {
			id, err := licenseOrderIdentity(item["AliyunOrderId"])
			if err != nil {
				return nil, total, readable, false, incomplete, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, licenseOrdersTypeName, licenseOrdersAction, "$.Items.AliyunOrderId", response)
			}
			if _, duplicate := seen[id]; duplicate {
				// The result changed between pages and shifted an already
				// collected row onto this page; keep the first copy and retry
				// the sweep for a consistent snapshot.
				stable = false
				continue
			}
			seen[id] = struct{}{}
			rows = append(rows, licenseOrderRow{id: id, object: item})
			added++
		}
		if shortFirstPage {
			// The first page is shorter than pageSize and still unresolved; it
			// may be a capped page, so the next page decides whether the sweep
			// continues.
			continue
		}

		// The number of rows still expected after the configured start page.
		// Both operands are int64 and bounded by the int32 page contract, so the
		// offset multiplication cannot wrap on any architecture.
		readable = total - (startPage-1)*effectivePageSize
		if readable < 0 {
			readable = 0
		}
		if int64(len(rows)) > readable {
			// The result shrank between pages: the reported total no longer
			// covers the rows already collected.
			stable = false
		}
		if len(items) == 0 {
			if int64(len(rows)) < readable {
				// An empty page arrived before the reported total, so the
				// sweep cannot advance.
				stable = false
				incomplete = true
			}
			return rows, total, readable, stable, incomplete, nil
		}
		if int64(len(rows)) >= readable {
			return rows, total, readable, stable, incomplete, nil
		}
		if added == 0 {
			// The page only repeated rows that were already collected, so the
			// sweep cannot advance.
			return rows, total, readable, false, incomplete, nil
		}
		if page == licenseOrdersMaxPages-1 {
			// The page bound stopped the sweep before the reported total was
			// covered; return an explicit incomplete error instead of silently
			// truncating the result.
			return nil, total, readable, false, true, fmt.Errorf("%s stopped after %d pages with %d rows while TotalRecordCount reports %d for a read that started at page %d; the result was not returned because it would be incomplete", licenseOrdersAction, licenseOrdersMaxPages, len(rows), total, startPage)
		}
	}
	return rows, total, readable, stable, incomplete, nil
}

func licenseOrdersStringValues(ids []string) []attr.Value {
	values := make([]attr.Value, 0, len(ids))
	for _, id := range ids {
		values = append(values, types.StringValue(id))
	}
	return values
}

// licenseOrdersRequest builds the DescribeLicenseOrders request from the
// configuration. None of the filters is mandatory, and the three APIs of the
// license order do not take a RegionId, so the request only carries the
// filters the configuration actually set.
func licenseOrdersRequest(model licenseOrdersModel) map[string]interface{} {
	request := map[string]interface{}{}
	licenseOrdersSetRequestString(request, "AliyunOrderId", model.AliyunOrderId)
	licenseOrdersSetRequestString(request, "PurchaseChannel", model.PurchaseChannel)
	licenseOrdersSetRequestString(request, "PackageType", model.PackageType)
	if !model.VirtualOrder.IsNull() && !model.VirtualOrder.IsUnknown() {
		request["VirtualOrder"] = model.VirtualOrder.ValueBool()
	}
	return request
}

func licenseOrdersSetRequestString(request map[string]interface{}, key string, value types.String) {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		request[key] = value.ValueString()
	}
}

// licenseOrderItems decodes the Items member of a DescribeLicenseOrders
// response. The live service returns Items as a plain array of order objects
// (measured 2026-11-27), so any other shape is contract drift instead of an
// empty result.
func licenseOrderItems(response map[string]interface{}, action string) ([]map[string]interface{}, error) {
	raw, ok := response["Items"]
	if !ok {
		return nil, fmt.Errorf("%s did not return Items", action)
	}
	if raw == nil {
		return nil, fmt.Errorf("%s returned Items as null instead of an array", action)
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("%s returned Items as %T instead of an array", action, raw)
	}
	items := make([]map[string]interface{}, 0, len(list))
	for i, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("%s returned Items[%d] as %T instead of an object", action, i, v)
		}
		items = append(items, item)
	}
	return items, nil
}

// licenseOrdersTotalRecordCount decodes the TotalRecordCount member, which the
// live service always reports, so a missing or malformed member is contract
// drift instead of a total of zero.
func licenseOrdersTotalRecordCount(response map[string]interface{}, action string) (int64, error) {
	raw, ok := response["TotalRecordCount"]
	if !ok || raw == nil {
		return 0, fmt.Errorf("%s returned TotalRecordCount as %T instead of a non-negative integer", action, raw)
	}
	switch v := raw.(type) {
	case float64:
		if v < 0 || v >= float64(math.MaxInt64) || v != math.Trunc(v) {
			return 0, fmt.Errorf("%s returned TotalRecordCount as %v, which is not a non-negative integer", action, v)
		}
		return int64(v), nil
	case int:
		if v < 0 {
			return 0, fmt.Errorf("%s returned TotalRecordCount as %d, which is not a non-negative integer", action, v)
		}
		return int64(v), nil
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("%s returned TotalRecordCount as %d, which is not a non-negative integer", action, v)
		}
		return v, nil
	case json.Number:
		parsed, err := v.Int64()
		if err != nil || parsed < 0 {
			return 0, fmt.Errorf("%s returned TotalRecordCount as %q, which is not a non-negative integer", action, v.String())
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("%s returned TotalRecordCount as %T instead of a non-negative integer", action, raw)
	}
}

// licenseOrdersObject maps one DescribeLicenseOrders element to its state
// object. The identity is strict; every other member is optional with a type
// check, so an absent member stays null instead of failing the read.
func licenseOrdersObject(item map[string]interface{}, id string) (types.Object, error) {
	attributes := make(map[string]attr.Value, len(licenseOrdersAttrTypes))
	attributes["aliyun_order_id"] = types.StringValue(id)
	for attribute, member := range map[string]string{
		"virtual_order_id": "VirtualAliyunOrderId",
		"engine":           "Engine",
		"package_type":     "PackageType",
		"package_validity": "PackageValidity",
		"purchase_channel": "PurchaseChannel",
		"gmt_created":      "GmtCreated",
		"gmt_modified":     "GmtModified",
	} {
		value, err := licenseOrderMemberString(item[member])
		if err != nil {
			return types.ObjectNull(licenseOrdersAttrTypes), fmt.Errorf("%s $.Items.%s: %w", licenseOrdersAction, member, err)
		}
		attributes[attribute] = value
	}
	for attribute, member := range map[string]string{
		"activated_code_count":  "ActivatedCodeCount",
		"activation_code_quota": "ActivationCodeQuota",
	} {
		value, err := licenseOrderMemberInt64(item[member])
		if err != nil {
			return types.ObjectNull(licenseOrdersAttrTypes), fmt.Errorf("%s $.Items.%s: %w", licenseOrdersAction, member, err)
		}
		attributes[attribute] = value
	}
	for attribute, member := range map[string]string{
		"allow_empty_system_identifier": "AllowEmptySystemIdentifier",
		"is_virtual_order":              "IsVirtualOrder",
		"is_virtual_order_frozen":       "IsVirtualOrderFrozen",
	} {
		value, err := licenseOrderMemberBool(item[member])
		if err != nil {
			return types.ObjectNull(licenseOrdersAttrTypes), fmt.Errorf("%s $.Items.%s: %w", licenseOrdersAction, member, err)
		}
		attributes[attribute] = value
	}
	return types.ObjectValueMust(licenseOrdersAttrTypes, attributes), nil
}
