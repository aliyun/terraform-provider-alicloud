package threatdetection

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitDataSetSchemaRejectsExplicitEmptyString(t *testing.T) {
	d := &dataSetsDataSource{}
	var schemaResp datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), schemaResp.Diagnostics)

	for _, name := range []string{"data_set_id", "data_set_name"} {
		attribute, ok := schemaResp.Schema.Attributes[name].(schema.StringAttribute)
		require.True(t, ok)
		for _, test := range []struct {
			value     types.String
			wantError bool
		}{
			{value: types.StringValue(""), wantError: true},
			{value: types.StringNull()},
			{value: types.StringUnknown()},
			{value: types.StringValue("dataset-a")},
		} {
			response := validator.StringResponse{}
			request := validator.StringRequest{Path: path.Root(name), ConfigValue: test.value}
			for _, attributeValidator := range attribute.Validators {
				attributeValidator.ValidateString(context.Background(), request, &response)
			}
			assert.Equal(t, test.wantError, response.Diagnostics.HasError(), name)
		}
	}
}

func TestUnitDataSetsReadDeduplicatesAndSortsAcrossPages(t *testing.T) {
	calls := 0
	client, _ := newDataSetRecordCreateUnitClientWithDataSets(t, nil, "", func(w http.ResponseWriter, r *http.Request) {
		calls++
		assert.Equal(t, "GmtCreate", r.Form.Get("OrderFieldName"))
		assert.Equal(t, "asc", r.Form.Get("OrderDirection"))
		w.Header().Set("Content-Type", "application/json")
		rows := []map[string]interface{}{}
		switch r.Form.Get("PageNumber") {
		case "1":
			rows = []map[string]interface{}{{"DataSetId": "ds-001"}, {"DataSetId": "ds-000"}}
		case "2":
			rows = []map[string]interface{}{{"DataSetId": "ds-002"}, {"DataSetId": "ds-001"}}
		default:
			t.Errorf("unexpected page %s", r.Form.Get("PageNumber"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		require.NoError(t, json.NewEncoder(w).Encode(map[string]interface{}{"DataSets": rows, "TotalCount": 3}))
	})
	d := &dataSetsDataSource{}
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
	req := datasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, fields)}}
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}

	d.Read(context.Background(), req, resp)

	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	assert.Equal(t, 2, calls)
	var model dataSetsModel
	diags := resp.State.Get(context.Background(), &model)
	require.False(t, diags.HasError(), diags)
	var ids []string
	require.False(t, model.Ids.ElementsAs(context.Background(), &ids, false).HasError())
	assert.Equal(t, []string{"ds-000", "ds-001", "ds-002"}, ids)
	require.Len(t, model.Sets, 3)
	assert.Equal(t, "ds-000", model.Sets[0].DataSetId.ValueString())
	assert.Equal(t, "ds-002", model.Sets[2].DataSetId.ValueString())
	assert.Equal(t, int64(3), model.TotalCount.ValueInt64(), "unique datasets are counted after DataSetId deduplication")
}

func TestUnitDataSetsReadRejectsInvalidDataSetId(t *testing.T) {
	for name, row := range map[string]map[string]interface{}{
		"missing": {},
		"null":    {"DataSetId": nil},
		"wrong":   {"DataSetId": 42},
		"empty":   {"DataSetId": ""},
	} {
		t.Run(name, func(t *testing.T) {
			body, err := json.Marshal(map[string]interface{}{"DataSets": []interface{}{row}, "TotalCount": 1})
			require.NoError(t, err)
			client, _ := newDataSetRecordCreateUnitClientWithDataSets(t, nil, "", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(body)
			})
			d := &dataSetsDataSource{}
			configureResp := &datasource.ConfigureResponse{}
			d.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, configureResp)
			require.False(t, configureResp.Diagnostics.HasError(), configureResp.Diagnostics)
			var schemaResp datasource.SchemaResponse
			d.Schema(context.Background(), datasource.SchemaRequest{}, &schemaResp)
			require.False(t, schemaResp.Diagnostics.HasError(), schemaResp.Diagnostics)
			objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			require.True(t, ok)
			fields := make(map[string]tftypes.Value, len(objType.AttributeTypes))
			for fieldName, attrType := range objType.AttributeTypes {
				fields[fieldName] = tftypes.NewValue(attrType, nil)
			}
			req := datasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, fields)}}
			resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}

			d.Read(context.Background(), req, resp)

			require.True(t, resp.Diagnostics.HasError(), resp.Diagnostics)
			assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "invalid DataSetId")
		})
	}
}
