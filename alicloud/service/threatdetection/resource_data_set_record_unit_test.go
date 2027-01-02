package threatdetection

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	testresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitDataSetRecordListPagination(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		calls++
		switch page {
		case 1:
			return dataSetRecordPage(100, 150), nil
		case 2:
			response := dataSetRecordPage(50, 150)
			for i, row := range response["DataSetRecords"].([]interface{}) {
				row.(map[string]interface{})["DataSetRecordId"] = fmt.Sprintf("record-%d", i+100)
			}
			return response, nil
		default:
			return nil, fmt.Errorf("unexpected page %d", page)
		}
	}

	items, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, fetch)
	assert.NoError(t, err)
	assert.Len(t, items, 150)
	assert.Equal(t, 2, calls)
}

func TestUnitDataSetRecordListRejectsCrossPageTotalCountChange(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		calls++
		switch page {
		case 1:
			return dataSetRecordPage(100, 105), nil
		case 2:
			return dataSetRecordPage(4, 104), nil
		default:
			return nil, fmt.Errorf("unexpected page %d", page)
		}
	}

	items, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, fetch)

	assert.ErrorContains(t, err, "changed total count from 105 to 104")
	assert.Nil(t, items)
	assert.Equal(t, 2, calls)
}

func TestUnitDataSetRecordListRejectsUniqueCountMismatch(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		calls++
		switch page {
		case 1:
			return dataSetRecordPage(2, 4), nil
		case 2:
			response := dataSetRecordPage(2, 4)
			rows := response["DataSetRecords"].([]interface{})
			rows[0].(map[string]interface{})["DataSetRecordId"] = "record-1"
			rows[1].(map[string]interface{})["DataSetRecordId"] = "record-2"
			return response, nil
		default:
			return nil, fmt.Errorf("unexpected page %d", page)
		}
	}

	items, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, fetch)

	assert.ErrorContains(t, err, "returned 3 unique entries for total count 4")
	assert.Nil(t, items)
	assert.Equal(t, 2, calls)
}

func TestUnitDataSetRecordListShortPage(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		calls++
		return dataSetRecordPage(2, 2), nil
	}

	items, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, fetch)
	assert.NoError(t, err)
	assert.Len(t, items, 2)
	assert.Equal(t, 1, calls)
}

func TestUnitDataSetRecordListAcceptsMissingOrZeroTotalWithValidShortPage(t *testing.T) {
	for name, response := range map[string]map[string]interface{}{
		"missing": dataSetRecordPage(1, 0),
		"zero":    dataSetRecordPage(0, 0),
	} {
		t.Run(name, func(t *testing.T) {
			if name == "zero" {
				response["TotalCount"] = 0
			}
			items, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, func(context.Context, int, time.Duration) (map[string]interface{}, error) {
				return response, nil
			})
			require.NoError(t, err)
			assert.Len(t, items, len(response["DataSetRecords"].([]interface{})))
		})
	}
}

func TestUnitDataSetRecordListRejectsZeroTotalWithRows(t *testing.T) {
	response := dataSetRecordPage(1, 0)
	response["TotalCount"] = 0
	items, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, func(context.Context, int, time.Duration) (map[string]interface{}, error) {
		return response, nil
	})
	assert.ErrorContains(t, err, "reported total count 0 but page 1 returned 1 entries")
	assert.Nil(t, items)
}

func TestUnitDataSetRecordListRejectsInvalidTotalCounts(t *testing.T) {
	for name, raw := range map[string]interface{}{
		"null":         nil,
		"string":       "1",
		"boolean":      true,
		"fraction":     1.5,
		"negative":     -1,
		"overflow":     1e100,
		"not a number": math.NaN(),
	} {
		t.Run(name, func(t *testing.T) {
			response := dataSetRecordPage(0, 0)
			response["TotalCount"] = raw
			items, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, func(context.Context, int, time.Duration) (map[string]interface{}, error) {
				return response, nil
			})
			assert.ErrorContains(t, err, "invalid TotalCount")
			assert.Nil(t, items)
		})
	}
}

func TestUnitDataSetRecordFindDoesNotTreatMalformedTotalAsNotFound(t *testing.T) {
	client, _ := newDataSetRecordCreateUnitClient(t, nil, `{"DataSetRecords":[{"DataSetId":"dataset-test","DataSetRecordId":"record-a","DataSetRecordValues":"{}"}],"PageSize":100,"TotalCount":0}`)

	item, err := dataSetRecordFind(context.Background(), client, "dataset-test", "record-missing")

	assert.ErrorContains(t, err, "reported total count 0")
	assert.False(t, errs.IsProviderNotFound(err))
	assert.Nil(t, item)
}

func TestUnitDataSetRecordListRejectsEmptyPageBeforeTotal(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		calls++
		return dataSetRecordPage(0, 3), nil
	}

	items, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, fetch)

	assert.ErrorContains(t, err, "made no progress")
	assert.Nil(t, items)
	assert.Equal(t, 1, calls)
}

func TestUnitDataSetRecordListPageGuard(t *testing.T) {
	calls := 0
	fetch := func(ctx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		calls++
		// A full page every time with no TotalCount never terminates on its own.
		return dataSetRecordPage(dataSetRecordPageSize, 0), nil
	}

	_, err := listPages(context.Background(), "dataset-test", dataSetRecordItems, fetch)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "did not complete within 200 pages")
	assert.Equal(t, dataSetRecordMaxPages, calls)
}

func TestUnitDataSetRecordListRejectsExpiredParentDeadline(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	calls := 0
	fetch := func(ctx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		calls++
		return dataSetRecordPage(0, 0), nil
	}

	items, err := listPages(ctx, "dataset-test", dataSetRecordItems, fetch)

	assert.Error(t, err)
	assert.Nil(t, items)
	assert.Zero(t, calls)
}

func TestUnitDataSetRecordListPassesRemainingParentBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	calls := 0
	fetch := func(pageCtx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		calls++
		deadline, ok := pageCtx.Deadline()
		require.True(t, ok)
		assert.LessOrEqual(t, time.Until(deadline), time.Second)
		assert.Positive(t, time.Until(deadline))
		assert.LessOrEqual(t, timeout, time.Second)
		assert.Positive(t, timeout)
		return dataSetRecordPage(0, 0), nil
	}

	items, err := listPages(ctx, "dataset-test", dataSetRecordItems, fetch)

	require.NoError(t, err)
	assert.Empty(t, items)
	assert.Equal(t, 1, calls)
}

func TestUnitDataSetRecordListUsesFullParentBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	fetch := func(pageCtx context.Context, page int, timeout time.Duration) (map[string]interface{}, error) {
		assert.Greater(t, timeout, 25*time.Minute)
		deadline, ok := pageCtx.Deadline()
		require.True(t, ok)
		assert.Greater(t, time.Until(deadline), 25*time.Minute)
		return dataSetRecordPage(0, 0), nil
	}

	items, err := listPages(ctx, "dataset-test", dataSetRecordItems, fetch)

	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestUnitDataSetRecordSortItemsByStringField(t *testing.T) {
	items := []map[string]interface{}{{"DataSetRecordId": "record-b"}, {"DataSetRecordId": "record-a"}, {"DataSetRecordId": "record-c"}}
	sortDataSetItemsByStringField(items, "DataSetRecordId")
	assert.Equal(t, "record-a", items[0]["DataSetRecordId"])
	assert.Equal(t, "record-b", items[1]["DataSetRecordId"])
	assert.Equal(t, "record-c", items[2]["DataSetRecordId"])
}

func TestUnitDataSetRecordValuesEquivalentPreservesNumbers(t *testing.T) {
	assert.False(t, dataSetRecordValuesEquivalent(
		`{"key":"record-a","n":9007199254740992}`,
		`{"n":9007199254740993,"key":"record-a"}`,
	))
	assert.False(t, dataSetRecordValuesEquivalent(
		`{"key":"record-a","nested":[9007199254740992]}`,
		`{"nested":[9007199254740993],"key":"record-a"}`,
	))
	assert.True(t, dataSetRecordValuesEquivalent(
		`{"key":"record-a","n":1}`,
		`{"n":1.0,"key":"record-a"}`,
	))
	assert.True(t, dataSetRecordValuesEquivalent(
		`{"key":"record-a","nested":[null,{},[]]}`,
		`{ "nested": [null, {}, []], "key": "record-a" }`,
	))
}

func TestUnitDataSetRecordStringSemanticEqualsDistinguishesLargeNumbers(t *testing.T) {
	prior := newDataSetRecordValuesValue(`{"key":"record-a","n":9007199254740992}`)
	changed := newDataSetRecordValuesValue(`{"n":9007199254740993,"key":"record-a"}`)
	equal, diags := prior.StringSemanticEquals(context.Background(), changed)
	assert.False(t, diags.HasError(), diags)
	assert.False(t, equal)

	reordered := newDataSetRecordValuesValue(`{ "n": 9007199254740992, "key": "record-a" }`)
	equal, diags = prior.StringSemanticEquals(context.Background(), reordered)
	assert.False(t, diags.HasError(), diags)
	assert.True(t, equal)
}

func TestUnitDataSetRecordValuesRequiresReplace(t *testing.T) {
	r := &dataSetRecordResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), schemaResp.Diagnostics)
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	require.True(t, ok)

	known := func(value string) tftypes.Value { return tftypes.NewValue(tftypes.String, value) }
	object := func(value tftypes.Value) tftypes.Value {
		raw := dataSetRecordCreateUnitValue(t, objType, false, "1m")
		var fields map[string]tftypes.Value
		require.NoError(t, raw.As(&fields))
		fields["data_set_record_values"] = value
		return tftypes.NewValue(objType, fields)
	}
	nullObject := tftypes.NewValue(objType, nil)
	original := `{"tf_key":"record-a","tf_value":"value-a"}`
	reordered := `{ "tf_value": "value-a", "tf_key": "record-a" }`

	tests := []struct {
		name        string
		state       tftypes.Value
		plan        tftypes.Value
		stateValue  types.String
		planValue   types.String
		wantReplace bool
		wantPrior   bool
	}{
		{name: "create", state: nullObject, plan: object(known(original)), stateValue: types.StringNull(), planValue: types.StringValue(original)},
		{name: "destroy", state: object(known(original)), plan: nullObject, stateValue: types.StringValue(original), planValue: types.StringNull()},
		{name: "equivalent object keeps prior text", state: object(known(original)), plan: object(known(reordered)), stateValue: types.StringValue(original), planValue: types.StringValue(reordered), wantPrior: true},
		{name: "equivalent number keeps prior text", state: object(known(`{"n":1}`)), plan: object(known(`{"n":1.0}`)), stateValue: types.StringValue(`{"n":1}`), planValue: types.StringValue(`{"n":1.0}`), wantPrior: true},
		{name: "different document replaces", state: object(known(original)), plan: object(known(`{"tf_key":"record-b","tf_value":"value-b"}`)), stateValue: types.StringValue(original), planValue: types.StringValue(`{"tf_key":"record-b","tf_value":"value-b"}`), wantReplace: true},
		{name: "different large number replaces", state: object(known(`{"n":9007199254740992}`)), plan: object(known(`{"n":9007199254740993}`)), stateValue: types.StringValue(`{"n":9007199254740992}`), planValue: types.StringValue(`{"n":9007199254740993}`), wantReplace: true},
		{name: "unknown update replaces", state: object(known(original)), plan: object(tftypes.NewValue(tftypes.String, tftypes.UnknownValue)), stateValue: types.StringValue(original), planValue: types.StringUnknown(), wantReplace: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := planmodifier.StringResponse{PlanValue: tt.planValue}
			dataSetRecordValuesRequiresReplace{}.PlanModifyString(context.Background(), planmodifier.StringRequest{
				State:      tfsdk.State{Schema: schemaResp.Schema, Raw: tt.state},
				Plan:       tfsdk.Plan{Schema: schemaResp.Schema, Raw: tt.plan},
				StateValue: tt.stateValue,
				PlanValue:  tt.planValue,
			}, &resp)
			require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
			assert.Equal(t, tt.wantReplace, resp.RequiresReplace)
			if tt.wantPrior {
				assert.True(t, resp.PlanValue.Equal(tt.stateValue))
			} else {
				assert.True(t, resp.PlanValue.Equal(tt.planValue))
			}
		})
	}
}

func TestUnitDataSetRecordUpdateTimeoutUsesPriorStateIdentity(t *testing.T) {
	listBody := `{"DataSetRecords":[{"DataSetId":"dataset-test","DataSetRecordId":"record-a","DataSetRecordValues":"{\"tf_key\":\"record-a\",\"tf_value\":\"value-a\"}"}],"PageSize":100,"TotalCount":1}`
	client, requests := newDataSetRecordCreateUnitClient(t, nil, listBody)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
	plan := dataSetRecordCreateUnitValue(t, objType, true, "15m")
	state := dataSetRecordCreateUnitValue(t, objType, false, "10m")
	var fields map[string]tftypes.Value
	require.NoError(t, state.As(&fields))
	fields["id"] = tftypes.NewValue(tftypes.String, "dataset-test:record-a")
	fields["data_set_record_id"] = tftypes.NewValue(tftypes.String, "record-a")
	state = tftypes.NewValue(objType, fields)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: state}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schema, Raw: plan},
		State: tfsdk.State{Schema: schema, Raw: state},
	}, resp)

	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	assert.Equal(t, 1, requests.listCount())
	var model dataSetRecordResourceModel
	diags := resp.State.Get(context.Background(), &model)
	require.False(t, diags.HasError(), diags)
	assert.Equal(t, "dataset-test:record-a", model.Id.ValueString())
	assert.Equal(t, "record-a", model.DataSetRecordId.ValueString())
	timeout, timeoutDiags := model.Timeouts.Create(context.Background(), 0)
	require.False(t, timeoutDiags.HasError(), timeoutDiags)
	assert.Equal(t, 15*time.Minute, timeout)
}

func TestUnitDataSetRecordUpdateAbsentReportsError(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, nil, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
	plan := dataSetRecordCreateUnitValue(t, objType, true, "15m")
	state := dataSetRecordCreateUnitValue(t, objType, false, "10m")
	var fields map[string]tftypes.Value
	require.NoError(t, state.As(&fields))
	fields["id"] = tftypes.NewValue(tftypes.String, "dataset-test:record-a")
	fields["data_set_record_id"] = tftypes.NewValue(tftypes.String, "record-a")
	state = tftypes.NewValue(objType, fields)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: state}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schema, Raw: plan},
		State: tfsdk.State{Schema: schema, Raw: state},
	}, resp)

	require.True(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	assert.Contains(t, fmt.Sprint(resp.Diagnostics), "the record is gone")
	assert.Contains(t, fmt.Sprint(resp.Diagnostics), "Refresh the state and apply again")
	assert.False(t, resp.State.Raw.IsNull(), "Update must preserve prior state instead of triggering Missing Resource State After Update")
	var model dataSetRecordResourceModel
	diags := resp.State.Get(context.Background(), &model)
	require.False(t, diags.HasError(), diags)
	assert.Equal(t, "dataset-test:record-a", model.Id.ValueString())
	timeout, timeoutDiags := model.Timeouts.Create(context.Background(), 0)
	require.False(t, timeoutDiags.HasError(), timeoutDiags)
	assert.Equal(t, 10*time.Minute, timeout)
	assert.Equal(t, 1, requests.listCount())
}

func TestUnitDataSetRecordOnlyProviderNotFoundProvesAbsence(t *testing.T) {
	for _, err := range []error{
		&tea.SDKError{StatusCode: tea.Int(404), Message: tea.String("route NotFound")},
		&tea.SDKError{StatusCode: tea.Int(403), Message: tea.String("NotFound in permission metadata")},
		&tea.SDKError{StatusCode: tea.Int(500), Message: tea.String("NotFound in upstream metadata")},
	} {
		assert.False(t, errs.IsProviderNotFound(err))
	}
	providerNotFound := errs.WrapErrorf(errs.NotFoundErr("DataSetRecord", "record-a"), errs.NotFoundMsg, "record-a")
	assert.True(t, errs.IsProviderNotFound(providerNotFound))
}

func TestUnitDataSetRecordDeleteAbsentSucceeds(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, nil, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
	state := dataSetRecordCreateUnitValue(t, objType, false, "10m")
	var fields map[string]tftypes.Value
	require.NoError(t, state.As(&fields))
	fields["id"] = tftypes.NewValue(tftypes.String, "dataset-test:record-a")
	fields["data_set_record_id"] = tftypes.NewValue(tftypes.String, "record-a")
	state = tftypes.NewValue(objType, fields)
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schema, Raw: state}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: schema, Raw: state}}, resp)

	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	assert.Equal(t, 2, requests.listCount())
}

func TestUnitDataSetRecordModifyPlanPreservesIdentityOnlyWithoutReplacement(t *testing.T) {
	client, _ := newDataSetRecordCreateUnitClient(t, nil, `{"DataSetRecords":[]}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
	state := dataSetRecordCreateUnitValue(t, objType, false, "10m")
	var stateFields map[string]tftypes.Value
	require.NoError(t, state.As(&stateFields))
	stateFields["id"] = tftypes.NewValue(tftypes.String, "dataset-test:record-a")
	stateFields["data_set_record_id"] = tftypes.NewValue(tftypes.String, "record-a")
	state = tftypes.NewValue(objType, stateFields)

	for _, tt := range []struct {
		name        string
		values      string
		wantKnownId bool
	}{
		{name: "equivalent values preserve identity", values: `{ "tf_value": "value-a", "tf_key": "record-a" }`, wantKnownId: true},
		{name: "different values keep identity unknown", values: `{"tf_key":"record-b","tf_value":"value-b"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			plan := dataSetRecordCreateUnitValue(t, objType, true, "15m")
			var planFields map[string]tftypes.Value
			require.NoError(t, plan.As(&planFields))
			planFields["data_set_record_values"] = tftypes.NewValue(tftypes.String, tt.values)
			plan = tftypes.NewValue(objType, planFields)
			resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schema, Raw: plan}}
			r.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
				Plan:  tfsdk.Plan{Schema: schema, Raw: plan},
				State: tfsdk.State{Schema: schema, Raw: state},
			}, resp)
			require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
			var model dataSetRecordResourceModel
			diags := resp.Plan.Get(context.Background(), &model)
			require.False(t, diags.HasError(), diags)
			if tt.wantKnownId {
				assert.Equal(t, "dataset-test:record-a", model.Id.ValueString())
				assert.Equal(t, "record-a", model.DataSetRecordId.ValueString())
			} else {
				assert.True(t, model.Id.IsUnknown())
				assert.True(t, model.DataSetRecordId.IsUnknown())
			}
		})
	}
}

func TestUnitDataSetRecordRegionMatchesEndpoint(t *testing.T) {
	for _, tt := range []struct {
		region string
		want   string
	}{
		{region: "cn-hangzhou", want: "cn-hangzhou"},
		{region: "cn-beijing", want: "cn-hangzhou"},
		{region: "cn-hongkong", want: "ap-southeast-1"},
		{region: "eu-west-1", want: "ap-southeast-1"},
		{region: "ap-southeast-1", want: "ap-southeast-1"},
	} {
		assert.Equal(t, tt.want, dataSetRecordRegion(tt.region), tt.region)
	}
}

type dataSetRecordCreateUnitExchange struct {
	status     int
	body       string
	delay      time.Duration
	repeatLast bool
}

type dataSetRecordCreateUnitRequests struct {
	mu           sync.Mutex
	createTokens []string
	listCalls    int
}

func (r *dataSetRecordCreateUnitRequests) createCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.createTokens)
}

func (r *dataSetRecordCreateUnitRequests) listCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.listCalls
}

func (r *dataSetRecordCreateUnitRequests) tokens() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.createTokens...)
}

var dataSetRecordCreateUnitTLS struct {
	sync.Once
	certificate tls.Certificate
}

func dataSetRecordCreateUnitStartTLS(server *httptest.Server) {
	dataSetRecordCreateUnitTLS.Do(func() {
		bootstrap := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		dataSetRecordCreateUnitTLS.certificate = bootstrap.TLS.Certificates[0]
		pool := x509.NewCertPool()
		pool.AddCert(bootstrap.Certificate())
		if err := os.Setenv("GODEBUG", "x509usefallbackroots=1"); err != nil {
			panic(err)
		}
		x509.SetFallbackRoots(pool)
		bootstrap.Close()
	})
	server.TLS = &tls.Config{Certificates: []tls.Certificate{dataSetRecordCreateUnitTLS.certificate}}
	server.StartTLS()
}

func newDataSetRecordCreateUnitClient(t *testing.T, exchanges []dataSetRecordCreateUnitExchange, listBody string) (*tfclient.AliyunClient, *dataSetRecordCreateUnitRequests) {
	return newDataSetRecordCreateUnitClientWithDataSets(t, exchanges, listBody, nil)
}

func newDataSetRecordCreateUnitClientWithDataSets(t *testing.T, exchanges []dataSetRecordCreateUnitExchange, listBody string, dataSetsHandler http.HandlerFunc) (*tfclient.AliyunClient, *dataSetRecordCreateUnitRequests) {
	t.Helper()
	requests := &dataSetRecordCreateUnitRequests{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing RPC form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateDataSetRecord":
			requests.mu.Lock()
			requests.createTokens = append(requests.createTokens, r.Form.Get("ClientToken"))
			index := len(requests.createTokens) - 1
			requests.mu.Unlock()
			if index >= len(exchanges) {
				if len(exchanges) > 0 && exchanges[len(exchanges)-1].repeatLast {
					index = len(exchanges) - 1
				} else {
					t.Errorf("unexpected CreateDataSetRecord request %d", index+1)
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"Code":"UnexpectedCreate","Message":"unexpected create"}`))
					return
				}
			}
			exchange := exchanges[index]
			if exchange.delay > 0 {
				time.Sleep(exchange.delay)
			}
			status := exchange.status
			if status == 0 {
				status = http.StatusOK
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(exchange.body))
		case "ListDataSetRecords":
			requests.mu.Lock()
			requests.listCalls++
			requests.mu.Unlock()
			_, _ = w.Write([]byte(listBody))
		case "ListDataSets":
			if dataSetsHandler == nil {
				t.Errorf("unexpected ListDataSets request")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			dataSetsHandler(w, r)
		case "DeleteDataSetRecord":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"DataSet.Not.Exist","Message":"dataset does not exist"}`))
		default:
			t.Errorf("unexpected RPC action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unexpected action"}`))
		}
	}))
	dataSetRecordCreateUnitStartTLS(server)
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "https://")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_CLOUD_SIEM", endpoint)
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("building unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	config := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "https",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatalf("building unit client: %s", err)
	}
	endpoints.Store(dataSetRecordProduct, endpoint)
	return client, requests
}

func newDataSetRecordCreateUnitResource(t *testing.T, client *tfclient.AliyunClient) (*dataSetRecordResource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := &dataSetRecordResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type())
	}
	return r, schemaResp.Schema, objType
}

func dataSetRecordCreateUnitValue(t *testing.T, objType tftypes.Object, plan bool, createTimeout string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["data_set_id"] = tftypes.NewValue(tftypes.String, "dataset-test")
	values["data_set_record_values"] = tftypes.NewValue(tftypes.String, `{"tf_key":"record-a","tf_value":"value-a"}`)
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	values["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, createTimeout),
		"delete": tftypes.NewValue(tftypes.String, "1m"),
	})
	if plan {
		for _, name := range []string{"id", "data_set_record_id"} {
			values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
		}
	}
	return tftypes.NewValue(objType, values)
}

func dataSetRecordCreateUnitRun(t *testing.T, r *dataSetRecordResource, schema fwschema.Schema, objType tftypes.Object, createTimeout string) *fwresource.CreateResponse {
	t.Helper()
	return dataSetRecordCreateUnitRunWithContext(context.Background(), t, r, schema, objType, createTimeout)
}

func dataSetRecordCreateUnitRunWithContext(ctx context.Context, t *testing.T, r *dataSetRecordResource, schema fwschema.Schema, objType tftypes.Object, createTimeout string) *fwresource.CreateResponse {
	t.Helper()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: dataSetRecordCreateUnitValue(t, objType, false, createTimeout)},
		Plan:   tfsdk.Plan{Schema: schema, Raw: dataSetRecordCreateUnitValue(t, objType, true, createTimeout)},
	}, resp)
	return resp
}

func dataSetRecordCreateUnitDetail(resp *fwresource.CreateResponse) string {
	var detail strings.Builder
	for _, diagnostic := range resp.Diagnostics.Errors() {
		detail.WriteString(diagnostic.Detail())
		detail.WriteString("\n")
	}
	return detail.String()
}

func assertDataSetRecordCreateUnitRecovered(t *testing.T, resp *fwresource.CreateResponse, createTimeout string) {
	t.Helper()
	require.True(t, resp.Diagnostics.HasError())
	require.False(t, resp.State.Raw.IsNull(), resp.Diagnostics)
	assert.Contains(t, dataSetRecordCreateUnitDetail(resp), "recovered record ID \"record-a\"")
	var model dataSetRecordResourceModel
	diags := resp.State.Get(context.Background(), &model)
	assert.False(t, diags.HasError(), diags)
	assert.Equal(t, "dataset-test:record-a", model.Id.ValueString())
	assert.Equal(t, "record-a", model.DataSetRecordId.ValueString())
	assert.Equal(t, `{"tf_key":"record-a","tf_value":"value-a"}`, model.DataSetRecordValues.ValueString())
	timeout, timeoutDiags := model.Timeouts.Create(context.Background(), 0)
	assert.False(t, timeoutDiags.HasError(), timeoutDiags)
	expectedTimeout, err := time.ParseDuration(createTimeout)
	assert.NoError(t, err)
	assert.Equal(t, expectedTimeout, timeout)
}

func TestUnitDataSetRecordCreateRecoversLateResponse(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{body: `{"Data":"record-a"}`, delay: 3 * time.Second},
		{body: `{"Data":"record-a"}`},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)

	resp := dataSetRecordCreateUnitRun(t, r, schema, objType, "1s")

	assertDataSetRecordCreateUnitRecovered(t, resp, "1s")
	assert.Equal(t, 2, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
	tokens := requests.tokens()
	require.Len(t, tokens, 2)
	assert.NotEmpty(t, tokens[0])
	assert.Equal(t, tokens[0], tokens[1])
}

func TestUnitDataSetRecordRecoverCreateRetriesUnknownOutcomeWithinBudget(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{status: http.StatusInternalServerError, body: `{"Code":"InternalError","Message":"temporary failure"}`},
		{status: http.StatusInternalServerError, body: `{"Code":"InternalError","Message":"temporary failure"}`},
		{body: `{"Data":"record-a"}`},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	request := map[string]interface{}{
		"DataSetId":           "dataset-test",
		"DataSetRecordValues": `{"tf_key":"record-a"}`,
		"ClientToken":         "stable-token",
	}

	recordId, err := dataSetRecordRecoverCreate(context.Background(), client, "CreateDataSetRecord", request, 12*time.Second)

	require.NoError(t, err)
	assert.Equal(t, "record-a", recordId)
	assert.Equal(t, 3, requests.createCount())
	for _, token := range requests.createTokens {
		assert.Equal(t, "stable-token", token)
	}
}

func TestUnitDataSetRecordCreateUnknownReplayFailureDoesNotAdoptExisting(t *testing.T) {
	listBody := `{"DataSetRecords":[{"DataSetId":"dataset-test","DataSetRecordId":"record-preexisting","DataSetRecordValues":"{\"tf_key\":\"record-a\",\"tf_value\":\"value-a\"}","CreateTime":1}],"PageSize":100,"TotalCount":1}`
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{body: `{"Data":"record-a"}`, delay: 3 * time.Second},
		{status: http.StatusBadRequest, body: `{"Code":"Masterkey.Exist","Message":"record exists"}`},
	}, listBody)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)

	resp := dataSetRecordCreateUnitRun(t, r, schema, objType, "1s")

	require.True(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	assert.True(t, resp.State.Raw.IsNull())
	assert.Contains(t, dataSetRecordCreateUnitDetail(resp), "without authoritative record identity")
	assert.Equal(t, 2, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
	tokens := requests.tokens()
	require.Len(t, tokens, 2)
	assert.Equal(t, tokens[0], tokens[1])
}

func TestUnitDataSetRecordCreateDoesNotAdoptCurrentExistingRecord(t *testing.T) {
	listBody := `{"DataSetRecords":[{"DataSetId":"dataset-test","DataSetRecordId":"record-a","DataSetRecordValues":"{\"tf_key\":\"record-a\",\"tf_value\":\"value-a\"}"}],"PageSize":100,"TotalCount":1}`
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{body: `{"Data":"record-a"}`, delay: 3 * time.Second},
		{status: http.StatusBadRequest, body: `{"Code":"Masterkey.Exist","Message":"record exists"}`},
	}, listBody)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)

	resp := dataSetRecordCreateUnitRun(t, r, schema, objType, "1s")

	require.True(t, resp.Diagnostics.HasError())
	assert.True(t, resp.State.Raw.IsNull())
	assert.Contains(t, dataSetRecordCreateUnitDetail(resp), "without authoritative record identity")
	assert.Equal(t, 2, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
	tokens := requests.tokens()
	require.Len(t, tokens, 2)
	assert.Equal(t, tokens[0], tokens[1])
}

func TestUnitDataSetRecordCreateRecoversMissingResponseID(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{body: `{}`},
		{body: `{"Data":"record-a"}`},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)

	resp := dataSetRecordCreateUnitRun(t, r, schema, objType, "1m")

	assertDataSetRecordCreateUnitRecovered(t, resp, "1m")
	assert.Equal(t, 2, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
	tokens := requests.tokens()
	require.Len(t, tokens, 2)
	assert.Equal(t, tokens[0], tokens[1])
}

func TestUnitDataSetRecordCreateRejectedWriteDoesNotRecover(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{status: http.StatusBadRequest, body: `{"Code":"Dataset.Field.Invalid","Message":"invalid field"}`},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)

	resp := dataSetRecordCreateUnitRun(t, r, schema, objType, "1m")

	assert.True(t, resp.Diagnostics.HasError())
	assert.True(t, resp.State.Raw.IsNull())
	assert.Contains(t, dataSetRecordCreateUnitDetail(resp), "Dataset.Field.Invalid")
	assert.Equal(t, 1, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
}

func TestUnitDataSetRecordCreateStickyUnknownRecoversAfterLaterRejection(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{status: http.StatusInternalServerError, body: `{"Code":"InternalError","Message":"temporary failure"}`},
		{status: http.StatusBadRequest, body: `{"Code":"Dataset.Field.Invalid","Message":"invalid field"}`},
		{body: `{"Data":"record-a"}`},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)

	resp := dataSetRecordCreateUnitRun(t, r, schema, objType, "1m")

	assertDataSetRecordCreateUnitRecovered(t, resp, "1m")
	assert.Equal(t, 3, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
	tokens := requests.tokens()
	require.Len(t, tokens, 3)
	assert.NotEmpty(t, tokens[0])
	assert.Equal(t, tokens[0], tokens[1])
	assert.Equal(t, tokens[0], tokens[2])
}

func TestUnitDataSetRecordCreateThrottlingBackoffTimeoutDoesNotRecover(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{status: http.StatusTooManyRequests, body: `{"Code":"Throttling","Message":"request throttled"}`, repeatLast: true},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)

	resp := dataSetRecordCreateUnitRun(t, r, schema, objType, "8s")

	assert.True(t, resp.Diagnostics.HasError())
	assert.True(t, resp.State.Raw.IsNull())
	assert.GreaterOrEqual(t, requests.createCount(), 2)
	assert.Equal(t, 0, requests.listCount())
}

func TestUnitDataSetRecordCreatePreSendTimeoutDoesNotRecover(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{body: `{"Data":"record-a"}`},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)

	resp := dataSetRecordCreateUnitRun(t, r, schema, objType, "1ns")

	assert.True(t, resp.Diagnostics.HasError())
	assert.True(t, resp.State.Raw.IsNull())
	assert.Equal(t, 0, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
}

func TestUnitDataSetRecordCreateParentCancellationStopsWritesAndRecovery(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{body: `{"Data":"record-a"}`},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	resp := dataSetRecordCreateUnitRunWithContext(ctx, t, r, schema, objType, "1m")

	assert.True(t, resp.Diagnostics.HasError())
	assert.True(t, resp.State.Raw.IsNull())
	assert.Equal(t, 0, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
}

func TestUnitDataSetRecordRecoverCreateUsesParentDeadline(t *testing.T) {
	client, requests := newDataSetRecordCreateUnitClient(t, []dataSetRecordCreateUnitExchange{
		{body: `{"Data":"record-a"}`, delay: 100 * time.Millisecond},
	}, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	request := map[string]interface{}{
		"DataSetId":           "dataset-test",
		"DataSetRecordValues": `{"tf_key":"record-a"}`,
		"ClientToken":         "stable-token",
	}

	started := time.Now()
	recordId, err := dataSetRecordRecoverCreate(ctx, client, "CreateDataSetRecord", request, time.Second)

	assert.Error(t, err)
	assert.Empty(t, recordId)
	assert.Less(t, time.Since(started), 500*time.Millisecond)
	assert.Equal(t, 1, requests.createCount())
	assert.Equal(t, 0, requests.listCount())
}

type dataSetRecordCoreProvider struct {
	client *tfclient.AliyunClient
}

func (p *dataSetRecordCoreProvider) Metadata(_ context.Context, _ fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *dataSetRecordCoreProvider) Schema(_ context.Context, _ fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{Attributes: map[string]providerschema.Attribute{
		"region": providerschema.StringAttribute{Optional: true},
	}}
}

func (p *dataSetRecordCoreProvider) Configure(_ context.Context, _ fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *dataSetRecordCoreProvider) Resources(context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{NewDataSetRecordResource}
}

func (p *dataSetRecordCoreProvider) DataSources(context.Context) []func() fwdatasource.DataSource {
	return nil
}

// ci:terraform-cli
func TestUnitDataSetRecordCreateRecoveryTerraformCoreLifecycle(t *testing.T) {
	var mu sync.Mutex
	exists := false
	createTokens := make([]string, 0, 3)
	deleteCalls := 0
	snapshot := func() (int, int, bool, []string) {
		mu.Lock()
		defer mu.Unlock()
		return len(createTokens), deleteCalls, exists, append([]string(nil), createTokens...)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing Core RPC form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateDataSetRecord":
			mu.Lock()
			exists = true
			createTokens = append(createTokens, r.Form.Get("ClientToken"))
			call := len(createTokens)
			mu.Unlock()
			if call == 1 {
				time.Sleep(1500 * time.Millisecond)
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{"Data": "record-a"}); err != nil && call != 1 {
				t.Errorf("encoding Core Create response: %s", err)
			}
		case "ListDataSetRecords":
			mu.Lock()
			current := exists
			mu.Unlock()
			rows := make([]interface{}, 0, 1)
			total := 0
			if current {
				rows = append(rows, map[string]interface{}{
					"DataSetId":           "dataset-test",
					"DataSetRecordId":     "record-a",
					"DataSetRecordValues": `{"tf_key":"record-a","tf_value":"value-a"}`,
				})
				total = 1
			}
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"DataSetRecords": rows,
				"PageSize":       dataSetRecordPageSize,
				"TotalCount":     total,
			}); err != nil {
				t.Errorf("encoding Core List response: %s", err)
			}
		case "DeleteDataSetRecord":
			if got := r.Form.Get("DataSetRecordIds"); got != `["record-a"]` {
				t.Errorf("Core Delete record IDs = %q", got)
			}
			mu.Lock()
			exists = false
			deleteCalls++
			mu.Unlock()
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Errorf("encoding Core Delete response: %s", err)
			}
		default:
			t.Errorf("unexpected Core RPC action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	dataSetRecordCreateUnitStartTLS(server)
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	endpoint := strings.TrimPrefix(server.URL, "https://")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_CLOUD_SIEM", endpoint)
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	require.NoError(t, err)
	endpoints := new(sync.Map)
	client, err := tfclient.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "https",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	require.NoError(t, err)
	endpoints.Store(dataSetRecordProduct, endpoint)

	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		terraformPath = "/code/terraform-cli/1.17.2/terraform"
	}
	if _, err := os.Stat(terraformPath); err != nil {
		t.Skipf("Terraform CLI is unavailable in this unit-test runner: %v", err)
	}
	t.Setenv("TF_ACC_TERRAFORM_PATH", terraformPath)
	config := `
provider "alicloud" {
  region = "cn-hangzhou"
}
resource "alicloud_threat_detection_data_set_record" "default" {
  data_set_id = "dataset-test"
  data_set_record_values = jsonencode({
    tf_key   = "record-a"
    tf_value = "value-a"
  })
  timeouts {
    create = "2s"
    delete = "2s"
  }
}
`
	address := "alicloud_threat_detection_data_set_record.default"
	provider := &dataSetRecordCoreProvider{client: client}
	testresource.Test(t, testresource.TestCase{
		IsUnitTest: true,
		ProtoV5ProviderFactories: map[string]func() (tfprotov5.ProviderServer, error){
			"alicloud": func() (tfprotov5.ProviderServer, error) {
				return providerserver.NewProtocol5(provider)(), nil
			},
		},
		Steps: []testresource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile("recovered record identity"),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: testresource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: func(state *terraform.State) error {
					rs := state.RootModule().Resources[address]
					if rs == nil || rs.Primary == nil {
						return fmt.Errorf("recovered Create state is absent")
					}
					if rs.Primary.ID != "dataset-test:record-a" || !rs.Primary.Tainted {
						return fmt.Errorf("recovered Create state ID=%q tainted=%t", rs.Primary.ID, rs.Primary.Tainted)
					}
					return nil
				},
			},
			{
				Config: config,
				Check: testresource.ComposeTestCheckFunc(
					testresource.TestCheckResourceAttr(address, "id", "dataset-test:record-a"),
					testresource.TestCheckResourceAttr(address, "data_set_record_id", "record-a"),
					func(state *terraform.State) error {
						rs := state.RootModule().Resources[address]
						if rs == nil || rs.Primary == nil || rs.Primary.Tainted {
							return fmt.Errorf("recovery Apply did not produce untainted state")
						}
						creates, deletes, current, _ := snapshot()
						if creates != 3 || deletes != 1 || !current {
							return fmt.Errorf("recovery Apply creates=%d deletes=%d exists=%t, want 3/1/true", creates, deletes, current)
						}
						return nil
					},
				),
			},
		},
	})

	creates, deletes, current, tokens := snapshot()
	assert.Equal(t, 3, creates)
	assert.Equal(t, 2, deletes)
	assert.False(t, current)
	require.Len(t, tokens, 3)
	assert.NotEmpty(t, tokens[0])
	assert.Equal(t, tokens[0], tokens[1])
	assert.NotEmpty(t, tokens[2])
}

func dataSetRecordPage(count, totalCount int) map[string]interface{} {
	records := make([]interface{}, 0, count)
	for i := 0; i < count; i++ {
		records = append(records, map[string]interface{}{
			"DataSetId":           "dataset-test",
			"DataSetRecordId":     fmt.Sprintf("record-%d", i),
			"DataSetRecordValues": "{}",
		})
	}
	response := map[string]interface{}{
		"DataSetRecords": records,
		"PageSize":       dataSetRecordPageSize,
	}
	if totalCount > 0 {
		response["TotalCount"] = totalCount
	}
	return response
}

type dataSetRecordLangCapture struct {
	mu          sync.Mutex
	createLangs []string
	listLangs   []string
	deleteLangs []string
	createCount int
}

func (c *dataSetRecordLangCapture) createLangValues() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.createLangs...)
}

func (c *dataSetRecordLangCapture) listLangValues() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.listLangs...)
}

func (c *dataSetRecordLangCapture) deleteLangValues() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.deleteLangs...)
}

func (c *dataSetRecordLangCapture) createCalls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.createCount
}

func newDataSetRecordLangCaptureClient(t *testing.T, createBody, listBody string) (*tfclient.AliyunClient, *dataSetRecordLangCapture) {
	t.Helper()
	capture := &dataSetRecordLangCapture{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing RPC form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "CreateDataSetRecord":
			capture.mu.Lock()
			capture.createCount++
			capture.createLangs = append(capture.createLangs, r.Form.Get("Lang"))
			capture.mu.Unlock()
			_, _ = w.Write([]byte(createBody))
		case "ListDataSetRecords":
			capture.mu.Lock()
			capture.listLangs = append(capture.listLangs, r.Form.Get("Lang"))
			capture.mu.Unlock()
			_, _ = w.Write([]byte(listBody))
		case "DeleteDataSetRecord":
			capture.mu.Lock()
			capture.deleteLangs = append(capture.deleteLangs, r.Form.Get("Lang"))
			capture.mu.Unlock()
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"DataSet.Not.Exist","Message":"dataset does not exist"}`))
		default:
			t.Errorf("unexpected RPC action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	dataSetRecordCreateUnitStartTLS(server)
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "https://")
	t.Setenv("ALIBABA_CLOUD_ENDPOINT_CLOUD_SIEM", endpoint)
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	require.NoError(t, err)
	endpoints := new(sync.Map)
	client, err := tfclient.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "https",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	require.NoError(t, err)
	endpoints.Store(dataSetRecordProduct, endpoint)
	return client, capture
}

func dataSetRecordCreateUnitValueWithLang(t *testing.T, objType tftypes.Object, plan bool, createTimeout, lang string) tftypes.Value {
	t.Helper()
	value := dataSetRecordCreateUnitValue(t, objType, plan, createTimeout)
	if lang == "" {
		return value
	}
	var fields map[string]tftypes.Value
	require.NoError(t, value.As(&fields))
	fields["lang"] = tftypes.NewValue(tftypes.String, lang)
	return tftypes.NewValue(objType, fields)
}

func TestUnitDataSetRecordLangPassesToCreateReadUpdateAndDelete(t *testing.T) {
	listBody := `{"DataSetRecords":[{"DataSetId":"dataset-test","DataSetRecordId":"record-a","DataSetRecordValues":"{\"tf_key\":\"record-a\",\"tf_value\":\"value-a\"}"}],"PageSize":100,"TotalCount":1}`
	t.Run("create and read use configured lang", func(t *testing.T) {
		client, capture := newDataSetRecordLangCaptureClient(t, `{"Data":"record-a"}`, listBody)
		r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
		createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
		r.Create(context.Background(), fwresource.CreateRequest{
			Config: tfsdk.Config{Schema: schema, Raw: dataSetRecordCreateUnitValue(t, objType, false, "10m")},
			Plan:   tfsdk.Plan{Schema: schema, Raw: dataSetRecordCreateUnitValueWithLang(t, objType, true, "10m", "en")},
		}, createResp)
		require.False(t, createResp.Diagnostics.HasError(), createResp.Diagnostics)
		var model dataSetRecordResourceModel
		require.False(t, createResp.State.Get(context.Background(), &model).HasError())
		assert.Equal(t, "en", model.Lang.ValueString())
		assert.Equal(t, []string{"en"}, capture.createLangValues())
		assert.Equal(t, []string{"en"}, capture.listLangValues())

		state := createResp.State.Raw
		readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schema, Raw: state}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: schema, Raw: state}}, readResp)
		require.False(t, readResp.Diagnostics.HasError(), readResp.Diagnostics)
		var readModel dataSetRecordResourceModel
		require.False(t, readResp.State.Get(context.Background(), &readModel).HasError())
		assert.Equal(t, "en", readModel.Lang.ValueString())
		assert.Equal(t, []string{"en", "en"}, capture.listLangValues())
	})

	t.Run("update uses plan lang and keeps identity", func(t *testing.T) {
		client, capture := newDataSetRecordLangCaptureClient(t, `{"Data":"record-a"}`, listBody)
		r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
		state := dataSetRecordCreateUnitValueWithLang(t, objType, false, "10m", "zh")
		var stateFields map[string]tftypes.Value
		require.NoError(t, state.As(&stateFields))
		stateFields["id"] = tftypes.NewValue(tftypes.String, "dataset-test:record-a")
		stateFields["data_set_record_id"] = tftypes.NewValue(tftypes.String, "record-a")
		state = tftypes.NewValue(objType, stateFields)
		plan := dataSetRecordCreateUnitValueWithLang(t, objType, true, "10m", "en")
		var planFields map[string]tftypes.Value
		require.NoError(t, plan.As(&planFields))
		planFields["id"] = tftypes.NewValue(tftypes.String, "dataset-test:record-a")
		planFields["data_set_record_id"] = tftypes.NewValue(tftypes.String, "record-a")
		plan = tftypes.NewValue(objType, planFields)
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: state}}
		r.Update(context.Background(), fwresource.UpdateRequest{
			Plan:  tfsdk.Plan{Schema: schema, Raw: plan},
			State: tfsdk.State{Schema: schema, Raw: state},
		}, resp)
		require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
		var model dataSetRecordResourceModel
		require.False(t, resp.State.Get(context.Background(), &model).HasError())
		assert.Equal(t, "en", model.Lang.ValueString())
		assert.Equal(t, "dataset-test:record-a", model.Id.ValueString())
		assert.Equal(t, []string{"en"}, capture.listLangValues())
		assert.Equal(t, 0, capture.createCalls())
	})

	t.Run("delete uses state lang", func(t *testing.T) {
		client, capture := newDataSetRecordLangCaptureClient(t, `{"Data":"record-a"}`, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
		r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
		state := dataSetRecordCreateUnitValueWithLang(t, objType, false, "10m", "en")
		var fields map[string]tftypes.Value
		require.NoError(t, state.As(&fields))
		fields["id"] = tftypes.NewValue(tftypes.String, "dataset-test:record-a")
		fields["data_set_record_id"] = tftypes.NewValue(tftypes.String, "record-a")
		state = tftypes.NewValue(objType, fields)
		resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schema, Raw: state}}
		r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: schema, Raw: state}}, resp)
		require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
		assert.Equal(t, []string{"en"}, capture.deleteLangValues())
		assert.Equal(t, []string{"en", "en"}, capture.listLangValues())
	})
}

func TestUnitDataSetRecordLangDefaultsToZh(t *testing.T) {
	client, capture := newDataSetRecordLangCaptureClient(t, `{"Data":"record-a"}`, `{"DataSetRecords":[],"PageSize":100,"TotalCount":0}`)
	r, schema, objType := newDataSetRecordCreateUnitResource(t, client)
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schema, Raw: dataSetRecordCreateUnitValue(t, objType, false, "10m")},
		Plan:   tfsdk.Plan{Schema: schema, Raw: dataSetRecordCreateUnitValue(t, objType, true, "10m")},
	}, resp)
	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	var model dataSetRecordResourceModel
	require.False(t, resp.State.Get(context.Background(), &model).HasError())
	assert.Equal(t, "zh", model.Lang.ValueString())
	assert.Equal(t, []string{"zh"}, capture.createLangValues())
	assert.Equal(t, []string{"zh"}, capture.listLangValues())
}
