package threatdetection

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitDataSetRecordInt64PreservesMilliseconds(t *testing.T) {
	const timestamp = int64(1767225600123)
	for name, raw := range map[string]interface{}{
		"int64":       timestamp,
		"float64":     float64(timestamp),
		"json.Number": json.Number("1767225600123"),
		"string":      "1767225600123",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := dataSetRecordInt64(map[string]interface{}{"CreateTime": raw}, "CreateTime")
			assert.NoError(t, err)
			assert.Equal(t, timestamp, got.ValueInt64())
		})
	}
}

func TestUnitDataSetRecordInt64AllowsNullableOptionalFields(t *testing.T) {
	for _, raw := range []map[string]interface{}{{}, {"CreateTime": nil}} {
		got, err := dataSetRecordInt64(raw, "CreateTime")
		assert.NoError(t, err)
		assert.True(t, got.IsNull())
	}
	for _, raw := range []interface{}{"", "not-a-number", 1.5, json.Number("1.5"), true} {
		got, err := dataSetRecordInt64(map[string]interface{}{"CreateTime": raw}, "CreateTime")
		assert.Error(t, err)
		assert.True(t, got.IsNull())
	}
}

func TestUnitDataSetRecordRequiredInt64RejectsMissingAndNull(t *testing.T) {
	for name, object := range map[string]map[string]interface{}{
		"missing": {},
		"null":    {"CreateTime": nil},
	} {
		t.Run(name, func(t *testing.T) {
			value, err := dataSetRecordRequiredInt64(object, "CreateTime")
			assert.Error(t, err)
			assert.True(t, value.IsNull())
		})
	}
	value, err := dataSetRecordRequiredInt64(map[string]interface{}{"CreateTime": 0}, "CreateTime")
	require.NoError(t, err)
	assert.Equal(t, int64(0), value.ValueInt64())
}

func TestUnitDataSetRecordItemsRejectMalformedResponses(t *testing.T) {
	for name, response := range map[string]map[string]interface{}{
		"missing array": {},
		"null array":    {"DataSetRecords": nil},
		"wrong array":   {"DataSetRecords": "not-an-array"},
		"wrong row":     {"DataSetRecords": []interface{}{"not-an-object"}},
	} {
		t.Run(name, func(t *testing.T) {
			items, err := dataSetRecordItems(response)
			assert.Error(t, err)
			assert.Nil(t, items)
		})
	}
}

func TestUnitDataSetRecordRequiredStringRejectsMissingWrongAndEmpty(t *testing.T) {
	for name, object := range map[string]map[string]interface{}{
		"missing": {},
		"null":    {"DataSetName": nil},
		"wrong":   {"DataSetName": 42},
		"empty":   {"DataSetName": ""},
	} {
		t.Run(name, func(t *testing.T) {
			value, err := dataSetRecordRequiredString(object, "DataSetName")
			assert.Error(t, err)
			assert.Empty(t, value)
		})
	}
}

func TestUnitDataSetRecordIDSchemaRejectsExplicitEmptyString(t *testing.T) {
	d := &dataSetRecordsDataSource{}
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), schemaResp.Diagnostics)
	attribute, ok := schemaResp.Schema.Attributes["data_set_record_id"].(schema.StringAttribute)
	require.True(t, ok)

	for name, test := range map[string]struct {
		value     types.String
		wantError bool
	}{
		"empty":   {value: types.StringValue(""), wantError: true},
		"null":    {value: types.StringNull(), wantError: false},
		"unknown": {value: types.StringUnknown(), wantError: false},
		"present": {value: types.StringValue("record-a"), wantError: false},
	} {
		t.Run(name, func(t *testing.T) {
			response := validator.StringResponse{}
			request := validator.StringRequest{
				Path:           path.Root("data_set_record_id"),
				PathExpression: path.MatchRoot("data_set_record_id"),
				ConfigValue:    test.value,
			}
			for _, attributeValidator := range attribute.Validators {
				attributeValidator.ValidateString(context.Background(), request, &response)
			}
			assert.Equal(t, test.wantError, response.Diagnostics.HasError(), response.Diagnostics)
			if test.wantError {
				errors := response.Diagnostics.Errors()
				require.Len(t, errors, 1)
				withPath, ok := errors[0].(diag.DiagnosticWithPath)
				require.True(t, ok)
				assert.True(t, withPath.Path().Equal(path.Root("data_set_record_id")))
			}
		})
	}
}

func TestUnitDataSetRecordValuesObjectRejectsEmptyAndNonObject(t *testing.T) {
	for _, raw := range []string{"", "null", "[]", `"text"`, "not-json"} {
		assert.Error(t, validateDataSetRecordValuesObject(raw), raw)
	}
	assert.NoError(t, validateDataSetRecordValuesObject(`{"tf_key":"record-a"}`))
}

func newDataSetRecordsReadUnitFixture(t *testing.T, listBody, recordFilter string) (*dataSetRecordsDataSource, datasource.ReadRequest, *datasource.ReadResponse) {
	t.Helper()
	client, _ := newDataSetRecordCreateUnitClient(t, nil, listBody)
	d := &dataSetRecordsDataSource{}
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, configureResp)
	require.False(t, configureResp.Diagnostics.HasError(), configureResp.Diagnostics)
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), schemaResp.Diagnostics)
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	require.True(t, ok)
	fields := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		fields[name] = tftypes.NewValue(attrType, nil)
	}
	fields["data_set_id"] = tftypes.NewValue(tftypes.String, "dataset-test")
	if recordFilter != "" {
		fields["data_set_record_id"] = tftypes.NewValue(tftypes.String, recordFilter)
	}
	raw := tftypes.NewValue(objType, fields)
	return d, datasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: raw}}, &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
}

func TestUnitDataSetRecordsReadWarnsAndReturnsEmptyAfterVisibilityBudget(t *testing.T) {
	d, req, resp := newDataSetRecordsReadUnitFixture(t, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`, "record-missing")

	d.read(context.Background(), req, resp, 20*time.Millisecond)

	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	assert.Len(t, resp.Diagnostics.Warnings(), 1)
	var model dataSetRecordsModel
	diags := resp.State.Get(context.Background(), &model)
	require.False(t, diags.HasError(), diags)
	assert.Empty(t, model.Records)
	assert.Empty(t, model.Ids.Elements())
}

func TestUnitDataSetRecordsReadRejectsMalformedRows(t *testing.T) {
	newRow := func() map[string]interface{} {
		return map[string]interface{}{
			"DataSetId":           "dataset-test",
			"DataSetRecordId":     "record-a",
			"DataSetName":         "dataset-name",
			"DataSetRecordValues": `{"tf_key":"record-a"}`,
			"CreateTime":          0,
			"UpdateTime":          0,
		}
	}
	for name, test := range map[string]struct {
		mutate      func(map[string]interface{})
		wantError   string
		wantSuccess bool
	}{
		"missing dataset name":   {mutate: func(row map[string]interface{}) { delete(row, "DataSetName") }, wantError: "invalid DataSetName"},
		"wrong dataset name":     {mutate: func(row map[string]interface{}) { row["DataSetName"] = 42 }, wantError: "invalid DataSetName"},
		"empty dataset name":     {mutate: func(row map[string]interface{}) { row["DataSetName"] = "" }, wantError: "invalid DataSetName"},
		"missing record values":  {mutate: func(row map[string]interface{}) { delete(row, "DataSetRecordValues") }, wantError: "invalid DataSetRecordValues"},
		"wrong record values":    {mutate: func(row map[string]interface{}) { row["DataSetRecordValues"] = 42 }, wantError: "invalid DataSetRecordValues"},
		"empty record values":    {mutate: func(row map[string]interface{}) { row["DataSetRecordValues"] = "" }, wantError: "invalid DataSetRecordValues"},
		"non-object record data": {mutate: func(row map[string]interface{}) { row["DataSetRecordValues"] = `[]` }, wantError: "invalid DataSetRecordValues"},
		"missing create time":    {mutate: func(row map[string]interface{}) { delete(row, "CreateTime") }, wantError: "invalid CreateTime"},
		"null create time":       {mutate: func(row map[string]interface{}) { row["CreateTime"] = nil }, wantError: "invalid CreateTime"},
		"missing update time":    {mutate: func(row map[string]interface{}) { delete(row, "UpdateTime") }, wantError: "invalid UpdateTime"},
		"null update time":       {mutate: func(row map[string]interface{}) { row["UpdateTime"] = nil }, wantError: "invalid UpdateTime"},
		"zero timestamps":        {mutate: func(row map[string]interface{}) {}, wantSuccess: true},
	} {
		t.Run(name, func(t *testing.T) {
			row := newRow()
			test.mutate(row)
			body, err := json.Marshal(map[string]interface{}{"DataSetRecords": []interface{}{row}, "TotalCount": 1})
			require.NoError(t, err)
			d, req, resp := newDataSetRecordsReadUnitFixture(t, string(body), "record-a")

			d.read(context.Background(), req, resp, time.Second)

			if test.wantSuccess {
				require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
				var model dataSetRecordsModel
				diags := resp.State.Get(context.Background(), &model)
				require.False(t, diags.HasError(), diags)
				require.Len(t, model.Records, 1)
				assert.Equal(t, int64(0), model.Records[0].CreateTime.ValueInt64())
				assert.Equal(t, int64(0), model.Records[0].UpdateTime.ValueInt64())
				return
			}
			require.True(t, resp.Diagnostics.HasError(), resp.Diagnostics)
			assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), test.wantError)
		})
	}
}

func TestUnitDataSetRecordsReadCountsAPIRowsBeforeDeduplication(t *testing.T) {
	row := `{"DataSetId":"dataset-test","DataSetRecordId":"record-a","DataSetName":"dataset-name","DataSetRecordValues":"{\"tf_key\":\"record-a\"}","CreateTime":0,"UpdateTime":0}`
	d, req, resp := newDataSetRecordsReadUnitFixture(t, `{"DataSetRecords":[`+row+`,`+row+`],"TotalCount":1}`, "")

	d.read(context.Background(), req, resp, time.Second)

	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	var model dataSetRecordsModel
	diags := resp.State.Get(context.Background(), &model)
	require.False(t, diags.HasError(), diags)
	assert.Equal(t, int64(2), model.TotalCount.ValueInt64())
	require.Len(t, model.Records, 1)
}

func TestUnitDataSetRecordReadItemsRetriesUntilExactRecordVisible(t *testing.T) {
	calls := 0
	fetch := func(context.Context) ([]map[string]interface{}, error) {
		calls++
		if calls < 3 {
			return []map[string]interface{}{}, nil
		}
		return []map[string]interface{}{{"DataSetId": "dataset-test", "DataSetRecordId": "record-a"}}, nil
	}
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "record-a", time.Second, policy, fetch)

	require.NoError(t, err)
	assert.True(t, visible)
	assert.Len(t, items, 1)
	assert.Equal(t, 3, calls)
}

func TestUnitDataSetRecordReadItemsReturnsEmptyAfterVisibilityBudget(t *testing.T) {
	calls := 0
	fetch := func(context.Context) ([]map[string]interface{}, error) {
		calls++
		return []map[string]interface{}{}, nil
	}
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "record-missing", 20*time.Millisecond, policy, fetch)

	require.NoError(t, err)
	assert.False(t, visible)
	assert.Empty(t, items)
	assert.GreaterOrEqual(t, calls, 1)
}

func TestUnitDataSetRecordReadItemsPropagatesEarlierParentDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	fetch := func(context.Context) ([]map[string]interface{}, error) {
		return []map[string]interface{}{}, nil
	}
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	items, visible, err := dataSetRecordReadItems(ctx, "dataset-test", "record-missing", time.Second, policy, fetch)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.False(t, visible)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordReadItemsPropagatesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	fetch := func(context.Context) ([]map[string]interface{}, error) {
		calls++
		return []map[string]interface{}{}, nil
	}

	items, visible, err := dataSetRecordReadItems(ctx, "dataset-test", "record-missing", time.Second, helper.DefaultReadPolicy(), fetch)

	assert.ErrorIs(t, err, context.Canceled)
	assert.False(t, visible)
	assert.Empty(t, items)
	assert.Zero(t, calls)
}

func TestUnitDataSetRecordReadItemsPropagatesAPIErrors(t *testing.T) {
	apiErr := assert.AnError
	fetch := func(context.Context) ([]map[string]interface{}, error) {
		return nil, apiErr
	}

	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "record-missing", time.Second, helper.DefaultReadPolicy(), fetch)

	assert.ErrorIs(t, err, apiErr)
	assert.False(t, visible)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordReadItemsPropagatesCancellationAfterMiss(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	fetch := func(context.Context) ([]map[string]interface{}, error) {
		cancel()
		return []map[string]interface{}{}, nil
	}

	items, visible, err := dataSetRecordReadItems(ctx, "dataset-test", "record-missing", time.Second, helper.DefaultReadPolicy(), fetch)

	assert.ErrorIs(t, err, context.Canceled)
	assert.False(t, visible)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordReadItemsReturnsEmptyAfterObservedMissAndBudgetExpiry(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context) ([]map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return []map[string]interface{}{}, nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "record-missing", 20*time.Millisecond, policy, fetch)

	require.NoError(t, err)
	assert.False(t, visible)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordReadItemsExactQueryPropagatesBudgetExpiryWithoutSuccessfulFetch(t *testing.T) {
	fetch := func(ctx context.Context) ([]map[string]interface{}, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "record-missing", 20*time.Millisecond, policy, fetch)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.False(t, visible)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordReadItemsExactQueryPropagatesSustainedThrottling(t *testing.T) {
	throttleErr := &tea.SDKError{
		Code:       tea.String("Throttling"),
		Message:    tea.String("rate limited"),
		StatusCode: tea.Int(429),
	}
	fetch := func(context.Context) ([]map[string]interface{}, error) {
		return nil, throttleErr
	}
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "record-missing", 20*time.Millisecond, policy, fetch)

	require.Error(t, err)
	assert.False(t, visible)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordReadItemsNonExactQueryPropagatesBudgetExpiry(t *testing.T) {
	fetch := func(ctx context.Context) ([]map[string]interface{}, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "", 20*time.Millisecond, policy, fetch)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.False(t, visible)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordReadItemsExactQueryAllowsWrappedBudgetExpiryAfterObservedMiss(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context) ([]map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return []map[string]interface{}{}, nil
		}
		<-ctx.Done()
		return nil, errs.WrapErrorf(ctx.Err(), "listing records")
	}
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond

	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "record-missing", 20*time.Millisecond, policy, fetch)

	require.NoError(t, err)
	assert.False(t, visible)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordReadItemsPublishesLateObservedMissAtomically(t *testing.T) {
	policy := helper.DefaultReadPolicy()
	policy.InitialBackoff = time.Nanosecond
	policy.BackoffStep = time.Nanosecond
	policy.MaxBackoff = time.Nanosecond
	lateItems := []map[string]interface{}{{
		"DataSetId":       "dataset-test",
		"DataSetRecordId": "record-other",
	}}
	var calls atomic.Int64
	published := make(chan struct{})
	release := make(chan struct{})
	callbackDone := make(chan struct{})
	fetch := func(context.Context) ([]map[string]interface{}, error) {
		if calls.Add(1) == 1 {
			return []map[string]interface{}{}, nil
		}
		return lateItems, nil
	}
	afterMissPublish := func() {
		if calls.Load() == 2 {
			close(published)
			<-release
			close(callbackDone)
		}
	}

	defer func() {
		close(release)
		if calls.Load() == 2 {
			<-callbackDone
		}
	}()
	items, visible, err := dataSetRecordReadItems(context.Background(), "dataset-test", "record-missing", 20*time.Millisecond, policy, fetch, afterMissPublish)

	require.NoError(t, err)
	assert.False(t, visible)
	assert.Equal(t, int64(2), calls.Load())
	assert.Equal(t, lateItems, items)
	select {
	case <-published:
	default:
		t.Fatal("the late callback did not publish the latest observed miss")
	}
}
