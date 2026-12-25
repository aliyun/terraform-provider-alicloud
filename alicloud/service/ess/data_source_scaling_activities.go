package ess

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	scalingActivitiesTypeName          = "alicloud_ess_scaling_activities"
	scalingActivitiesAction            = "DescribeScalingActivities"
	scalingActivitiesProduct           = "Ess"
	scalingActivitiesVersion           = "2014-08-28"
	scalingActivitiesDefaultPageSize   = int64(50)
	scalingActivitiesMaxIDs            = 20
	scalingActivitiesMaxRecords        = int64(50000)
	scalingActivitiesMaxWalkAttempts   = 5
	scalingActivitiesDefaultReadBudget = 5 * time.Minute
)

// scalingActivityStatuses lists the StatusCode values accepted and returned by
// DescribeScalingActivities.
var scalingActivityStatuses = []string{"Successful", "Warning", "Failed", "InProgress", "Rejected"}

var (
	_ datasource.DataSource                     = (*scalingActivitiesDataSource)(nil)
	_ datasource.DataSourceWithConfigure        = (*scalingActivitiesDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*scalingActivitiesDataSource)(nil)
)

func NewScalingActivitiesDataSource() datasource.DataSource {
	return &scalingActivitiesDataSource{}
}

type scalingActivitiesDataSource struct {
	fwadapt.DataSourceBase
}

type scalingActivitiesModel struct {
	Id             types.String   `tfsdk:"id"`
	ScalingGroupId types.String   `tfsdk:"scaling_group_id"`
	Ids            types.List     `tfsdk:"ids"`
	Status         types.String   `tfsdk:"status"`
	PageSize       types.Int64    `tfsdk:"page_size"`
	TotalCount     types.Int64    `tfsdk:"total_count"`
	Activities     types.List     `tfsdk:"activities"`
	Timeouts       timeouts.Value `tfsdk:"timeouts"`
}

var scalingActivityLifecycleHookContextAttrTypes = map[string]attr.Type{
	"disable_lifecycle_hook":     types.BoolType,
	"ignored_lifecycle_hook_ids": types.ListType{ElemType: types.StringType},
}

var scalingActivityLifecycleHookContextType = types.ObjectType{AttrTypes: scalingActivityLifecycleHookContextAttrTypes}

var scalingActivityErrorMessageAttrTypes = map[string]attr.Type{
	"code":                types.StringType,
	"message":             types.StringType,
	"description":         types.StringType,
	"failed_instance_ids": types.ListType{ElemType: types.StringType},
}

var scalingActivityErrorMessageType = types.ObjectType{AttrTypes: scalingActivityErrorMessageAttrTypes}

var scalingActivityObjectAttrTypes = map[string]attr.Type{
	"scaling_activity_id":      types.StringType,
	"scaling_group_id":         types.StringType,
	"scaling_instance_number":  types.Int64Type,
	"progress":                 types.Int64Type,
	"status":                   types.StringType,
	"status_message":           types.StringType,
	"description":              types.StringType,
	"cause":                    types.StringType,
	"start_time":               types.StringType,
	"end_time":                 types.StringType,
	"total_capacity":           types.StringType,
	"attached_capacity":        types.StringType,
	"auto_created_capacity":    types.StringType,
	"created_capacity":         types.Int64Type,
	"destroyed_capacity":       types.Int64Type,
	"started_capacity":         types.Int64Type,
	"stopped_capacity":         types.Int64Type,
	"created_instances":        types.ListType{ElemType: types.StringType},
	"destroyed_instances":      types.ListType{ElemType: types.StringType},
	"started_instances":        types.ListType{ElemType: types.StringType},
	"stopped_instances":        types.ListType{ElemType: types.StringType},
	"error_code":               types.StringType,
	"error_message":            types.StringType,
	"detail":                   types.StringType,
	"trigger_source_type":      types.StringType,
	"trigger_source_id":        types.StringType,
	"lifecycle_hook_context":   scalingActivityLifecycleHookContextType,
	"activity_metadata":        types.StringType,
	"instance_refresh_task_id": types.StringType,
	"error_messages":           types.ListType{ElemType: scalingActivityErrorMessageType},
}

var scalingActivityObjectType = types.ObjectType{AttrTypes: scalingActivityObjectAttrTypes}

func (d *scalingActivitiesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = scalingActivitiesTypeName
}

func (d *scalingActivitiesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the scaling activities of Auto Scaling (ESS) that match the configured filters.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the matched scaling activity IDs so that it stays stable across refreshes.",
			},
			"scaling_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the scaling group whose scaling activities are queried. At least one of `scaling_group_id` and a non-empty `ids` must be set.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of scaling activity IDs to query. Up to 20 IDs are accepted. When set, the list is used as the filter and the configured list stays unchanged in state; an empty list is treated as no ID filter and therefore requires `scaling_group_id`. When omitted, the attribute holds the IDs of all matched scaling activities in the same order as `activities`. At least one of `scaling_group_id` and a non-empty `ids` must be set.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(scalingActivitiesMaxIDs),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "The status of the scaling activities to query. Valid values: `Successful`, `Warning`, `Failed`, `InProgress` and `Rejected`.",
				Validators: []validator.String{
					stringvalidator.OneOf(scalingActivityStatuses...),
				},
			},
			"page_size": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The number of scaling activities requested per page. Defaults to `50`. Valid values: `1` to `50`. Every page is read until all matching scaling activities are collected; when the listing changes between pages the read restarts from the first page within the read timeout.",
				Validators: []validator.Int64{
					int64validator.Between(1, scalingActivitiesDefaultPageSize),
				},
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of scaling activities returned after the configured filters, equal to the number of elements in `activities`.",
			},
			"activities": schema.ListAttribute{
				Computed:    true,
				ElementType: scalingActivityObjectType,
				Description: "A list of scaling activities that match the configured filters, sorted by `scaling_activity_id`.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx),
		},
	}
}

func (d *scalingActivitiesDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.AtLeastOneOf(
			path.MatchRoot("scaling_group_id"),
			path.MatchRoot("ids"),
		),
	}
}

func (d *scalingActivitiesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
		} else {
			resp.Diagnostics.AddError("Invalid configuration", "The data source configuration contains unknown values. Apply the configuration after all input values are known.")
		}
		return
	}

	var model scalingActivitiesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, diags := model.Timeouts.Read(ctx, scalingActivitiesDefaultReadBudget)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	scalingGroupId := ""
	if !model.ScalingGroupId.IsNull() && !model.ScalingGroupId.IsUnknown() {
		scalingGroupId = model.ScalingGroupId.ValueString()
	}
	idsConfigured := !model.Ids.IsNull() && !model.Ids.IsUnknown()
	configuredIds := make([]string, 0)
	if idsConfigured {
		var values []types.String
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &values, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, value := range values {
			if value.IsNull() || value.IsUnknown() {
				continue
			}
			configuredIds = append(configuredIds, value.ValueString())
		}
	}
	// The API accepts a unique list of ids; the configured list itself is kept
	// in state so the result stays consistent with the configuration.
	requestIds := make([]string, 0, len(configuredIds))
	seenRequestIds := make(map[string]struct{}, len(configuredIds))
	for _, id := range configuredIds {
		if id == "" {
			continue
		}
		if _, duplicate := seenRequestIds[id]; duplicate {
			continue
		}
		seenRequestIds[id] = struct{}{}
		requestIds = append(requestIds, id)
	}
	// The configuration validator enforces this before Read; the check keeps a
	// direct Read invocation from sending a request the API always rejects.
	if scalingGroupId == "" && len(requestIds) == 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid configuration", scalingActivitiesTypeName),
			"At least one of `scaling_group_id` and `ids` must be set; an empty `ids` list cannot be used without `scaling_group_id` because DescribeScalingActivities requires one of them.",
		)
		return
	}

	status := ""
	if !model.Status.IsNull() && !model.Status.IsUnknown() {
		status = model.Status.ValueString()
	}

	pageSize := scalingActivitiesDefaultPageSize
	if !model.PageSize.IsNull() && !model.PageSize.IsUnknown() {
		pageSize = model.PageSize.ValueInt64()
	}
	model.PageSize = types.Int64Value(pageSize)

	request := map[string]interface{}{
		"RegionId": d.Meta().RegionId,
	}
	if scalingGroupId != "" {
		request["ScalingGroupId"] = scalingGroupId
	}
	if status != "" {
		request["StatusCode"] = status
	}
	if len(requestIds) > 0 {
		convert.ExpandArrayToMap(request, convert.Str2InterfaceSlice(requestIds), "ScalingActivityId")
	}

	records, err := scalingActivitiesDescribeAll(opCtx, d.Meta(), request, pageSize, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", scalingActivitiesTypeName, scalingActivitiesAction),
			err.Error(),
		)
		return
	}

	if idsConfigured {
		filtered, filterErr := scalingActivitiesFilterByIDs(records, requestIds)
		if filterErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing %s", scalingActivitiesTypeName, scalingActivitiesAction),
				filterErr.Error(),
			)
			return
		}
		records = filtered
	}

	sort.SliceStable(records, func(i, j int) bool {
		left, _ := scalingActivityRecordID(records[i])
		right, _ := scalingActivityRecordID(records[j])
		return left < right
	})

	ids := make([]string, 0, len(records))
	elements := make([]attr.Value, 0, len(records))
	for _, record := range records {
		id, idErr := scalingActivityRecordID(record)
		if idErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing %s", scalingActivitiesTypeName, scalingActivitiesAction),
				idErr.Error(),
			)
			return
		}
		object, objectErr := scalingActivityObject(record)
		if objectErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: parsing %s", scalingActivitiesTypeName, scalingActivitiesAction),
				fmt.Sprintf("scaling activity %q: %v", id, objectErr),
			)
			return
		}
		ids = append(ids, id)
		elements = append(elements, object)
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	// A configured ids list is the user's filter and must be returned
	// unchanged; only an omitted ids attribute is filled with the matched IDs.
	if !idsConfigured {
		idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		model.Ids = idsList
	}
	model.TotalCount = types.Int64Value(int64(len(ids)))
	model.Activities = types.ListValueMust(scalingActivityObjectType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// scalingActivitiesFilterByIDs keeps the records whose ScalingActivityId is
// listed in wanted. An empty wanted list means no ID filter was sent, so every
// record returned by the API is kept.
func scalingActivitiesFilterByIDs(records []map[string]interface{}, wanted []string) ([]map[string]interface{}, error) {
	if len(wanted) == 0 {
		return records, nil
	}
	wantedSet := make(map[string]struct{}, len(wanted))
	for _, id := range wanted {
		wantedSet[id] = struct{}{}
	}
	filtered := make([]map[string]interface{}, 0, len(records))
	for _, record := range records {
		id, err := scalingActivityRecordID(record)
		if err != nil {
			return nil, err
		}
		if _, ok := wantedSet[id]; ok {
			filtered = append(filtered, record)
		}
	}
	return filtered, nil
}

// scalingActivitiesDescribeAll follows the PageNumber/PageSize pagination of
// DescribeScalingActivities until every record announced by TotalCount is
// collected. The listing can change between pages (activities are added or
// finished while the walk runs), so an inconsistent walk is restarted from
// page 1 within the read deadline instead of failing the read. Each page
// request goes through helper.RetryWithPolicy with a context bound transport
// (single attempt per call), so throttling and transient errors are budgeted
// by DefaultReadPolicy within the read deadline.
func scalingActivitiesDescribeAll(ctx context.Context, client *tfclient.AliyunClient, baseRequest map[string]interface{}, pageSize int64, deadline time.Time) ([]map[string]interface{}, error) {
	var lastErr error
	for attempt := 1; attempt <= scalingActivitiesMaxWalkAttempts; attempt++ {
		if cerr := ctx.Err(); cerr != nil {
			if lastErr != nil {
				return nil, fmt.Errorf("the %s walk stopped after %d attempts: %v: %w", scalingActivitiesAction, attempt-1, lastErr, cerr)
			}
			return nil, fmt.Errorf("the %s walk stopped before page 1 was requested: %w", scalingActivitiesAction, cerr)
		}
		records, retry, err := scalingActivitiesDescribeAttempt(ctx, client, baseRequest, pageSize, deadline)
		if err == nil {
			return records, nil
		}
		if !retry {
			return nil, err
		}
		lastErr = err
	}
	return nil, fmt.Errorf("reading %s: the listing did not stay consistent across %d attempts: %w", scalingActivitiesAction, scalingActivitiesMaxWalkAttempts, lastErr)
}

// scalingActivitiesPageBudget derives the page budget from the announced
// TotalCount so every page_size accepted by the schema can read the documented
// 50,000 records.
func scalingActivitiesPageBudget(total, pageSize int64) int64 {
	maxPages := (total+pageSize-1)/pageSize + 1
	if maxPages < 1 {
		maxPages = 1
	}
	return maxPages
}

// scalingActivitiesDescribeAttempt performs one walk from page 1. It reports
// retry=true when the collected pages no longer describe one consistent
// listing, so the caller can restart from the first page.
func scalingActivitiesDescribeAttempt(ctx context.Context, client *tfclient.AliyunClient, baseRequest map[string]interface{}, pageSize int64, deadline time.Time) ([]map[string]interface{}, bool, error) {
	collected := make([]map[string]interface{}, 0)
	seen := make(map[string]struct{})
	expectedTotal := int64(-1)
	totalKnown := false
	// Without an announced TotalCount the walk is bounded by the documented
	// 50,000 record window of DescribeScalingActivities; an empty page or a
	// short page ends the listing earlier.
	maxPages := scalingActivitiesPageBudget(scalingActivitiesMaxRecords, pageSize)
	for pageNumber := int64(1); ; pageNumber++ {
		if cerr := ctx.Err(); cerr != nil {
			return nil, false, fmt.Errorf("the %s walk stopped before page %d was requested: %w", scalingActivitiesAction, pageNumber, cerr)
		}
		request := make(map[string]interface{}, len(baseRequest)+2)
		for key, value := range baseRequest {
			request[key] = value
		}
		request["PageNumber"] = int(pageNumber)
		request["PageSize"] = int(pageSize)

		response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, scalingActivitiesProduct, scalingActivitiesVersion, scalingActivitiesAction, nil, request)
		})
		logs.AddDebug(scalingActivitiesAction, response, request)
		if err != nil {
			return nil, false, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, scalingActivitiesTypeName, scalingActivitiesAction, errs.AlibabaCloudSdkGoERROR)
		}

		page, err := scalingActivityPage(response)
		if err != nil {
			return nil, false, fmt.Errorf("reading %s: page %d: %w", scalingActivitiesAction, pageNumber, err)
		}
		if page.totalKnown {
			if !totalKnown {
				totalKnown = true
				expectedTotal = page.total
				maxPages = scalingActivitiesPageBudget(page.total, pageSize)
			} else if expectedTotal != page.total {
				return nil, true, fmt.Errorf("reading %s: TotalCount changed from %d to %d on page %d", scalingActivitiesAction, expectedTotal, page.total, pageNumber)
			}
		}
		if len(page.records) == 0 {
			if totalKnown {
				if int64(len(collected)) > expectedTotal {
					return nil, true, fmt.Errorf("reading %s: page %d returned no records while the announced TotalCount %d is smaller than the %d records already collected", scalingActivitiesAction, pageNumber, expectedTotal, len(collected))
				}
				if int64(len(collected)) < expectedTotal {
					return nil, true, fmt.Errorf("reading %s: page %d returned no records while %d of %d are collected", scalingActivitiesAction, pageNumber, len(collected), expectedTotal)
				}
			}
			return collected, false, nil
		}
		progressed := false
		for _, record := range page.records {
			id, idErr := scalingActivityRecordID(record)
			if idErr != nil {
				return nil, false, idErr
			}
			if _, duplicate := seen[id]; duplicate {
				continue
			}
			seen[id] = struct{}{}
			collected = append(collected, record)
			progressed = true
		}
		if totalKnown {
			// A known TotalCount is an exact bound, not a lower bound: a real
			// zero with records, an overflowing page and an unknown-to-known
			// total smaller than what was already collected are inconsistent
			// listings and restart the walk instead of writing partial state.
			if int64(len(collected)) > expectedTotal {
				return nil, true, fmt.Errorf("reading %s: page %d makes %d collected records exceed TotalCount %d", scalingActivitiesAction, pageNumber, len(collected), expectedTotal)
			}
			if int64(len(collected)) == expectedTotal {
				return collected, false, nil
			}
		}
		if !progressed {
			return nil, true, fmt.Errorf("reading %s: page %d returned only already collected records", scalingActivitiesAction, pageNumber)
		}
		if !totalKnown && len(page.records) < int(pageSize) {
			return collected, false, nil
		}
		if pageNumber >= maxPages {
			if totalKnown {
				return nil, false, fmt.Errorf("reading %s: %d pages were read while %d of %d records are collected; the result was not returned because it would be incomplete", scalingActivitiesAction, pageNumber, len(collected), expectedTotal)
			}
			return nil, false, fmt.Errorf("reading %s: %d pages were read while TotalCount is unknown and %d records are collected; the result was not returned because it would be incomplete", scalingActivitiesAction, pageNumber, len(collected))
		}
	}
}

// scalingActivityPageResult is the parsed content of one
// DescribeScalingActivities page. totalKnown is false when the response omits
// TotalCount or carries a null or blank value.
type scalingActivityPageResult struct {
	records    []map[string]interface{}
	total      int64
	totalKnown bool
}

// scalingActivityPage reads the TotalCount and the ScalingActivity array of
// one response. A missing, null or blank TotalCount is an unknown total: the
// walk keeps reading bounded by page size, short pages and empty pages instead
// of treating the field as zero or failing on page 1. A malformed or negative
// total is still an error. A real zero ends the walk as an empty result only
// when no activity record is returned; a zero total combined with records is
// an inconsistent listing that restarts the walk and ultimately fails.
func scalingActivityPage(response map[string]interface{}) (scalingActivityPageResult, error) {
	page := scalingActivityPageResult{}
	rawTotal, ok := response["TotalCount"]
	if ok && rawTotal != nil {
		if value, isString := rawTotal.(string); isString && strings.TrimSpace(value) == "" {
			rawTotal = nil
		}
	}
	if rawTotal != nil {
		total, err := scalingActivityStrictInt64(rawTotal)
		if err != nil {
			return page, fmt.Errorf("the TotalCount %v is not a valid count: %w", rawTotal, err)
		}
		if total < 0 {
			return page, fmt.Errorf("the TotalCount %d is negative", total)
		}
		page.total = total
		page.totalKnown = true
	}

	rawContainer, ok := response["ScalingActivities"]
	if !ok || rawContainer == nil {
		if page.totalKnown && page.total > 0 {
			return page, fmt.Errorf("the response carries no ScalingActivities while TotalCount is %d", page.total)
		}
		return page, nil
	}
	container, ok := rawContainer.(map[string]interface{})
	if !ok {
		return page, fmt.Errorf("the ScalingActivities field is %T, not an object", rawContainer)
	}
	rawItems, ok := container["ScalingActivity"]
	if !ok || rawItems == nil {
		if page.totalKnown && page.total > 0 {
			return page, fmt.Errorf("the response carries no ScalingActivity array while TotalCount is %d", page.total)
		}
		return page, nil
	}
	items, ok := rawItems.([]interface{})
	if !ok {
		return page, fmt.Errorf("the ScalingActivity field is %T, not an array", rawItems)
	}
	records := make([]map[string]interface{}, 0, len(items))
	for index, item := range items {
		record, ok := item.(map[string]interface{})
		if !ok {
			return page, fmt.Errorf("the ScalingActivity item %d is %T, not an object", index, item)
		}
		records = append(records, record)
	}
	page.records = records
	return page, nil
}

// scalingActivityRecordID returns the non-empty ScalingActivityId that
// identifies one activity record.
func scalingActivityRecordID(record map[string]interface{}) (string, error) {
	raw, ok := record["ScalingActivityId"]
	if !ok || raw == nil {
		return "", fmt.Errorf("a scaling activity record carries no ScalingActivityId")
	}
	id, ok := raw.(string)
	if !ok || id == "" {
		return "", fmt.Errorf("the ScalingActivityId %v is not a non-empty string", raw)
	}
	return id, nil
}

func scalingActivityObject(record map[string]interface{}) (types.Object, error) {
	attributes := make(map[string]attr.Value, len(scalingActivityObjectAttrTypes))
	stringFields := []struct {
		attribute string
		member    string
	}{
		{"scaling_activity_id", "ScalingActivityId"},
		{"scaling_group_id", "ScalingGroupId"},
		{"status", "StatusCode"},
		{"status_message", "StatusMessage"},
		{"description", "Description"},
		{"cause", "Cause"},
		{"start_time", "StartTime"},
		{"end_time", "EndTime"},
		{"total_capacity", "TotalCapacity"},
		{"attached_capacity", "AttachedCapacity"},
		{"auto_created_capacity", "AutoCreatedCapacity"},
		{"error_code", "ErrorCode"},
		{"error_message", "ErrorMessage"},
		{"detail", "Detail"},
		{"trigger_source_type", "TriggerSourceType"},
		{"trigger_source_id", "TriggerSourceId"},
		{"activity_metadata", "ActivityMetadata"},
		{"instance_refresh_task_id", "InstanceRefreshTaskId"},
	}
	for _, field := range stringFields {
		value, err := scalingActivityDecodeString(record, field.member)
		if err != nil {
			return types.ObjectNull(scalingActivityObjectAttrTypes), err
		}
		attributes[field.attribute] = value
	}
	intFields := []struct {
		attribute string
		member    string
	}{
		{"scaling_instance_number", "ScalingInstanceNumber"},
		{"progress", "Progress"},
		{"created_capacity", "CreatedCapacity"},
		{"destroyed_capacity", "DestroyedCapacity"},
		{"started_capacity", "StartedCapacity"},
		{"stopped_capacity", "StoppedCapacity"},
	}
	for _, field := range intFields {
		value, err := scalingActivityDecodeInt64(record, field.member)
		if err != nil {
			return types.ObjectNull(scalingActivityObjectAttrTypes), err
		}
		attributes[field.attribute] = value
	}
	instanceFields := []struct {
		attribute    string
		member       string
		nestedMember string
	}{
		{"created_instances", "CreatedInstances", "CreatedInstance"},
		{"destroyed_instances", "DestroyedInstances", "DestroyedInstance"},
		{"started_instances", "StartedInstances", "StartedInstance"},
		{"stopped_instances", "StoppedInstances", "StoppedInstance"},
	}
	for _, field := range instanceFields {
		value, err := scalingActivityDecodeNestedStringList(record, field.member, field.nestedMember)
		if err != nil {
			return types.ObjectNull(scalingActivityObjectAttrTypes), err
		}
		attributes[field.attribute] = value
	}
	lifecycleHookContext, err := scalingActivityDecodeLifecycleHookContext(record)
	if err != nil {
		return types.ObjectNull(scalingActivityObjectAttrTypes), err
	}
	attributes["lifecycle_hook_context"] = lifecycleHookContext
	errorMessages, err := scalingActivityDecodeErrorMessages(record)
	if err != nil {
		return types.ObjectNull(scalingActivityObjectAttrTypes), err
	}
	attributes["error_messages"] = errorMessages
	return types.ObjectValueMust(scalingActivityObjectAttrTypes, attributes), nil
}

func scalingActivityDecodeLifecycleHookContext(record map[string]interface{}) (types.Object, error) {
	raw, ok := record["LifecycleHookContext"]
	if !ok || raw == nil {
		return types.ObjectNull(scalingActivityLifecycleHookContextAttrTypes), nil
	}
	container, ok := raw.(map[string]interface{})
	if !ok {
		return types.ObjectNull(scalingActivityLifecycleHookContextAttrTypes), fmt.Errorf("the LifecycleHookContext field is %T, not an object", raw)
	}
	disableLifecycleHook, err := scalingActivityDecodeBool(container, "DisableLifecycleHook")
	if err != nil {
		return types.ObjectNull(scalingActivityLifecycleHookContextAttrTypes), err
	}
	ignoredLifecycleHookIds, err := scalingActivityDecodeNestedStringList(container, "IgnoredLifecycleHookIds", "IgnoredLifecycleHookId")
	if err != nil {
		return types.ObjectNull(scalingActivityLifecycleHookContextAttrTypes), err
	}
	return types.ObjectValueMust(scalingActivityLifecycleHookContextAttrTypes, map[string]attr.Value{
		"disable_lifecycle_hook":     disableLifecycleHook,
		"ignored_lifecycle_hook_ids": ignoredLifecycleHookIds,
	}), nil
}

func scalingActivityDecodeErrorMessages(record map[string]interface{}) (types.List, error) {
	raw, ok := record["ErrorMessages"]
	if !ok || raw == nil {
		return types.ListNull(scalingActivityErrorMessageType), nil
	}
	container, ok := raw.(map[string]interface{})
	if !ok {
		return types.ListNull(scalingActivityErrorMessageType), fmt.Errorf("the ErrorMessages field is %T, not an object", raw)
	}
	rawList, ok := container["ErrorMessages"]
	if !ok || rawList == nil {
		return types.ListNull(scalingActivityErrorMessageType), nil
	}
	items, ok := rawList.([]interface{})
	if !ok {
		return types.ListNull(scalingActivityErrorMessageType), fmt.Errorf("the ErrorMessages.ErrorMessages field is %T, not an array", rawList)
	}
	values := make([]attr.Value, 0, len(items))
	for index, item := range items {
		entry, ok := item.(map[string]interface{})
		if !ok {
			return types.ListNull(scalingActivityErrorMessageType), fmt.Errorf("the ErrorMessages.ErrorMessages item %d is %T, not an object", index, item)
		}
		code, err := scalingActivityDecodeString(entry, "Code")
		if err != nil {
			return types.ListNull(scalingActivityErrorMessageType), err
		}
		message, err := scalingActivityDecodeString(entry, "Message")
		if err != nil {
			return types.ListNull(scalingActivityErrorMessageType), err
		}
		description, err := scalingActivityDecodeString(entry, "Description")
		if err != nil {
			return types.ListNull(scalingActivityErrorMessageType), err
		}
		failedInstanceIds, err := scalingActivityDecodeNestedStringList(entry, "FailedInstanceIds", "FailedInstanceIds")
		if err != nil {
			return types.ListNull(scalingActivityErrorMessageType), err
		}
		values = append(values, types.ObjectValueMust(scalingActivityErrorMessageAttrTypes, map[string]attr.Value{
			"code":                code,
			"message":             message,
			"description":         description,
			"failed_instance_ids": failedInstanceIds,
		}))
	}
	return types.ListValueMust(scalingActivityErrorMessageType, values), nil
}

func scalingActivityDecodeBool(record map[string]interface{}, member string) (types.Bool, error) {
	raw, ok := record[member]
	if !ok || raw == nil {
		return types.BoolNull(), nil
	}
	switch value := raw.(type) {
	case bool:
		return types.BoolValue(value), nil
	case string:
		if strings.TrimSpace(value) == "" {
			return types.BoolNull(), nil
		}
		parsed, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return types.BoolNull(), fmt.Errorf("the %s field %v is not a boolean: %w", member, raw, err)
		}
		return types.BoolValue(parsed), nil
	default:
		return types.BoolNull(), fmt.Errorf("the %s field is %T, not a boolean", member, raw)
	}
}

// scalingActivityDecodeString reads a string member. Some capacity fields are
// declared as strings by the API contract but are returned as JSON numbers in
// practice, so numeric values are rendered in their canonical decimal form.
func scalingActivityDecodeString(record map[string]interface{}, member string) (types.String, error) {
	raw, ok := record[member]
	if !ok || raw == nil {
		return types.StringNull(), nil
	}
	switch value := raw.(type) {
	case string:
		return types.StringValue(value), nil
	case json.Number:
		return types.StringValue(value.String()), nil
	case float64:
		return types.StringValue(strconv.FormatFloat(value, 'f', -1, 64)), nil
	case float32:
		return types.StringValue(strconv.FormatFloat(float64(value), 'f', -1, 32)), nil
	case int:
		return types.StringValue(strconv.Itoa(value)), nil
	case int32:
		return types.StringValue(strconv.FormatInt(int64(value), 10)), nil
	case int64:
		return types.StringValue(strconv.FormatInt(value, 10)), nil
	case bool:
		return types.StringValue(strconv.FormatBool(value)), nil
	default:
		return types.StringNull(), fmt.Errorf("the %s field is %T, not a string or number", member, raw)
	}
}

func scalingActivityDecodeInt64(record map[string]interface{}, member string) (types.Int64, error) {
	raw, ok := record[member]
	if !ok || raw == nil {
		return types.Int64Null(), nil
	}
	// The API omits unset integer members; an empty string is the same kind of
	// "no value" instead of a real zero.
	if value, isString := raw.(string); isString && strings.TrimSpace(value) == "" {
		return types.Int64Null(), nil
	}
	value, err := scalingActivityStrictInt64(raw)
	if err != nil {
		return types.Int64Null(), fmt.Errorf("the %s field %v is not an integer: %w", member, raw, err)
	}
	return types.Int64Value(value), nil
}

// scalingActivityStrictInt64 converts a JSON-decoded numeric value to int64
// without truncation: fractional numbers, values outside the int64 range and
// non-numeric strings are rejected. The shared convert.FormatInt helper keeps
// its historical truncating behaviour for other callers.
func scalingActivityStrictInt64(raw interface{}) (int64, error) {
	switch value := raw.(type) {
	case int:
		return int64(value), nil
	case int32:
		return int64(value), nil
	case int64:
		return value, nil
	case float64:
		return scalingActivityFloatToInt64(value)
	case float32:
		return scalingActivityFloatToInt64(float64(value))
	case json.Number:
		return scalingActivityParseInt64(value.String())
	case string:
		return scalingActivityParseInt64(value)
	default:
		return 0, fmt.Errorf("unsupported value type %T", raw)
	}
}

func scalingActivityParseInt64(value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not an integer: %w", value, err)
	}
	return parsed, nil
}

func scalingActivityFloatToInt64(value float64) (int64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("%v is not a finite number", value)
	}
	if math.Trunc(value) != value {
		return 0, fmt.Errorf("%v has a fractional part", value)
	}
	if value < -9223372036854775808.0 || value >= 9223372036854775808.0 {
		return 0, fmt.Errorf("%v overflows int64", value)
	}
	return int64(value), nil
}

func scalingActivityDecodeNestedStringList(record map[string]interface{}, member, nestedMember string) (types.List, error) {
	raw, ok := record[member]
	if !ok || raw == nil {
		return types.ListNull(types.StringType), nil
	}
	container, ok := raw.(map[string]interface{})
	if !ok {
		return types.ListNull(types.StringType), fmt.Errorf("the %s field is %T, not an object", member, raw)
	}
	rawList, ok := container[nestedMember]
	if !ok || rawList == nil {
		return types.ListNull(types.StringType), nil
	}
	items, ok := rawList.([]interface{})
	if !ok {
		return types.ListNull(types.StringType), fmt.Errorf("the %s.%s field is %T, not an array", member, nestedMember, rawList)
	}
	values := make([]attr.Value, 0, len(items))
	for index, item := range items {
		value, ok := item.(string)
		if !ok {
			return types.ListNull(types.StringType), fmt.Errorf("the %s.%s item %d is %T, not a string", member, nestedMember, index, item)
		}
		values = append(values, types.StringValue(value))
	}
	return types.ListValueMust(types.StringType, values), nil
}
