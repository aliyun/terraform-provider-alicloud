package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitDataSetCollectionMapping(t *testing.T) {
	tests := []struct {
		name      string
		response  map[string]interface{}
		wantItems int
		wantErr   bool
	}{
		{
			name:      "missing list is a valid empty page",
			response:  map[string]interface{}{},
			wantItems: 0,
		},
		{
			name:      "null list is a valid empty page",
			response:  map[string]interface{}{"DataSets": nil},
			wantItems: 0,
		},
		{
			name:      "empty list is a valid empty page",
			response:  map[string]interface{}{"DataSets": []interface{}{}},
			wantItems: 0,
		},
		{
			name:      "valid object is decoded",
			response:  map[string]interface{}{"DataSets": []interface{}{map[string]interface{}{"DataSetId": "dataset-1"}}},
			wantItems: 1,
		},
		{
			name:     "wrong list type is contract drift",
			response: map[string]interface{}{"DataSets": "not-a-list"},
			wantErr:  true,
		},
		{
			name:     "null element is contract drift",
			response: map[string]interface{}{"DataSets": []interface{}{nil}},
			wantErr:  true,
		},
		{
			name:     "scalar element is contract drift",
			response: map[string]interface{}{"DataSets": []interface{}{"dataset-1"}},
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, err := dataSetResourceItems(tt.response)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got items %v", items)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if len(items) != tt.wantItems {
				t.Fatalf("got %d items, want %d", len(items), tt.wantItems)
			}
		})
	}
}

func TestUnitDataSetFieldNamesResponseMapping(t *testing.T) {
	if names, err := dataSetNamesFromResponse(`["ip","type"]`); err != nil || len(names) != 2 {
		t.Fatalf("valid field names: names=%v err=%v", names, err)
	}
	for _, raw := range []interface{}{nil, "", "[]", "not-json", `["ip",1]`} {
		if names, err := dataSetNamesFromResponse(raw); err == nil {
			t.Fatalf("expected an error for %v, got %v", raw, names)
		}
	}
}

func TestUnitDataSetNamesInPriorOrder(t *testing.T) {
	prior := &dataSetResourceModel{
		DataSetFieldNames: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("type"), types.StringValue("ip")}),
	}
	if got := dataSetNamesInPriorOrder([]string{"ip", "type"}, prior); len(got) != 2 || got[0] != "type" || got[1] != "ip" {
		t.Fatalf("same set should keep prior order, got %v", got)
	}
	if got := dataSetNamesInPriorOrder([]string{"ip", "other"}, prior); len(got) != 2 || got[0] != "ip" || got[1] != "other" {
		t.Fatalf("different set should keep server order, got %v", got)
	}
	if got := dataSetNamesInPriorOrder([]string{"ip", "type"}, nil); len(got) != 2 || got[0] != "ip" {
		t.Fatalf("nil prior should keep server order, got %v", got)
	}
}

func TestUnitDataSetTotalCountMapping(t *testing.T) {
	for _, tt := range []struct {
		raw   interface{}
		total int
	}{
		{raw: float64(3), total: 3},
		{raw: int(3), total: 3},
		{raw: int64(3), total: 3},
		{raw: float64(0), total: 0},
		{raw: float64(1<<31 - 1), total: 1<<31 - 1},
	} {
		total, ok, err := dataSetResourceTotalCount(map[string]interface{}{"TotalCount": tt.raw})
		if err != nil || !ok || total != tt.total {
			t.Fatalf("valid TotalCount %v: total=%d ok=%v err=%v", tt.raw, total, ok, err)
		}
	}
	for _, raw := range []interface{}{
		"3", -1, []interface{}{}, float64(0.5), float64(-0.5),
		float64(1 << 31), int64(1 << 31), math.NaN(), math.Inf(1),
	} {
		if _, _, err := dataSetResourceTotalCount(map[string]interface{}{"TotalCount": raw}); err == nil {
			t.Fatalf("expected error for TotalCount %v", raw)
		}
	}
	for _, response := range []map[string]interface{}{{}, {"TotalCount": nil}} {
		total, ok, err := dataSetResourceTotalCount(response)
		if err != nil || ok || total != 0 {
			t.Fatalf("missing TotalCount must remain optional: total=%d ok=%v err=%v", total, ok, err)
		}
	}
}

func TestUnitDataSetResolvedTextValidation(t *testing.T) {
	validPlan := dataSetResourceModel{
		DataSetName:        types.StringValue("dataset-name"),
		DataSetDescription: types.StringValue("description"),
	}
	validConfig := dataSetResourceModel{DataSetDescription: types.StringValue("description")}
	if attribute, err := dataSetValidateResolvedTextValues(validPlan, validConfig, false); err != nil {
		t.Fatalf("valid resolved text failed on %s: %v", attribute, err)
	}

	for _, tt := range []struct {
		name      string
		plan      dataSetResourceModel
		config    dataSetResourceModel
		allow     bool
		attribute string
		want      string
	}{
		{name: "empty name", plan: dataSetResourceModel{DataSetName: types.StringValue("")}, attribute: "data_set_name", want: "got 0"},
		{name: "overlong name", plan: dataSetResourceModel{DataSetName: types.StringValue(strings.Repeat("n", 101))}, attribute: "data_set_name", want: "got 101"},
		{name: "null name", plan: dataSetResourceModel{DataSetName: types.StringNull()}, attribute: "data_set_name", want: "must not be null"},
		{name: "unknown name remains invalid at create", plan: dataSetResourceModel{DataSetName: types.StringUnknown()}, attribute: "data_set_name", want: "must be known"},
		{name: "empty description", plan: dataSetResourceModel{DataSetName: types.StringValue("name"), DataSetDescription: types.StringValue("")}, config: validConfig, attribute: "data_set_description", want: "got 0"},
		{name: "overlong description", plan: dataSetResourceModel{DataSetName: types.StringValue("name"), DataSetDescription: types.StringValue(strings.Repeat("d", 1001))}, config: validConfig, attribute: "data_set_description", want: "got 1001"},
		{name: "unknown description remains invalid at create", plan: dataSetResourceModel{DataSetName: types.StringValue("name"), DataSetDescription: types.StringUnknown()}, config: validConfig, attribute: "data_set_description", want: "must be known"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			attribute, err := dataSetValidateResolvedTextValues(tt.plan, tt.config, tt.allow)
			if err == nil || attribute != tt.attribute || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected %s on %s, got attribute=%q err=%v", tt.want, tt.attribute, attribute, err)
			}
		})
	}

	unknownPlan := dataSetResourceModel{DataSetName: types.StringUnknown(), DataSetDescription: types.StringUnknown()}
	if attribute, err := dataSetValidateResolvedTextValues(unknownPlan, validConfig, true); err != nil {
		t.Fatalf("plan-time unknown values must remain supported: attribute=%q err=%v", attribute, err)
	}
	omittedDescription := dataSetResourceModel{DataSetName: types.StringValue("name"), DataSetDescription: types.StringUnknown()}
	if attribute, err := dataSetValidateResolvedTextValues(omittedDescription, dataSetResourceModel{}, false); err != nil {
		t.Fatalf("omitted computed description must not require an apply value: attribute=%q err=%v", attribute, err)
	}
}

func TestUnitDataSetResolvedValueValidation(t *testing.T) {
	oversize := make([]string, 11)
	tests := []struct {
		name          string
		names         []string
		key           string
		keyConfigured bool
		wantKey       string
		wantAttribute string
		wantErr       string
	}{
		{name: "omitted key derives first field", names: []string{"ip", "type"}, wantKey: "ip"},
		{name: "valid explicit key", names: []string{"ip", "type"}, key: "type", keyConfigured: true, wantKey: "type"},
		{name: "empty list", names: []string{}, wantAttribute: "data_set_field_names", wantErr: "between 1 and 10"},
		{name: "oversize list", names: oversize, wantAttribute: "data_set_field_names", wantErr: "got 11"},
		{name: "duplicate resolved field", names: []string{"type", "type"}, key: "type", keyConfigured: true, wantAttribute: "data_set_field_names", wantErr: `duplicate field "type"`},
		{name: "empty resolved field", names: []string{"", "type"}, key: "type", keyConfigured: true, wantAttribute: "data_set_field_names", wantErr: "[0] must not be empty"},
		{name: "empty explicit key", names: []string{"ip", "type"}, keyConfigured: true, wantAttribute: "data_set_field_key_name", wantErr: "must not be empty"},
		{name: "key outside fields", names: []string{"ip", "type"}, key: "region", keyConfigured: true, wantAttribute: "data_set_field_key_name", wantErr: "must be one of"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, attribute, err := dataSetValidateResolvedValues(tt.names, tt.key, tt.keyConfigured)
			if tt.wantErr == "" {
				if err != nil || key != tt.wantKey {
					t.Fatalf("unexpected validation result: key=%q attribute=%q err=%v", key, attribute, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) || attribute != tt.wantAttribute {
				t.Fatalf("expected %s on %s, got key=%q attribute=%q err=%v", tt.wantErr, tt.wantAttribute, key, attribute, err)
			}
		})
	}
}

func TestUnitDataSetResourceStateMapsServiceFields(t *testing.T) {
	model, err := dataSetResourceState(map[string]interface{}{
		"DataSetName":         "dataset-name",
		"DataSetFieldNames":   `["ip","type"]`,
		"DataSetFieldKeyName": "ip",
		"DataSetFileName":     "dataset.json",
		"DataSetType":         "custom",
		"DataSetStatus":       float64(1),
		"CreateTime":          float64(123),
		"UpdateTime":          float64(456),
	}, "dataset-1", nil)
	if err != nil {
		t.Fatalf("unexpected state mapping error: %v", err)
	}
	if got := model.DataSetFileName.ValueString(); got != "dataset.json" {
		t.Fatalf("DataSetFileName=%q, want dataset.json", got)
	}
	if got := model.DataSetStatus.ValueInt64(); got != 1 {
		t.Fatalf("DataSetStatus=%d, want 1", got)
	}
	if model.CreateTime.ValueInt64() != 123 || model.UpdateTime.ValueInt64() != 456 {
		t.Fatalf("timestamps were not mapped: create=%d update=%d", model.CreateTime.ValueInt64(), model.UpdateTime.ValueInt64())
	}
}

func TestUnitDataSetResourceListDeadline(t *testing.T) {
	callerDeadline := time.Now().Add(20 * time.Minute)
	ctx, cancel := context.WithDeadline(context.Background(), callerDeadline)
	defer cancel()
	got := dataSetResourceListDeadline(ctx)
	if !got.Equal(callerDeadline) {
		t.Fatalf("listing deadline=%s, want caller deadline %s", got, callerDeadline)
	}
	if remaining := time.Until(got); remaining <= dataSetReadTimeout {
		t.Fatalf("20 minute operation was shortened to %s", remaining)
	}

	fallback := dataSetResourceListDeadline(context.Background())
	if remaining := time.Until(fallback); remaining <= 4*time.Minute || remaining > dataSetReadTimeout {
		t.Fatalf("fallback deadline=%s, want approximately %s", remaining, dataSetReadTimeout)
	}
}

func TestUnitDataSetFindRejectsMalformedTotalCount(t *testing.T) {
	for _, raw := range []interface{}{float64(0.5), "bad", float64(1 << 31)} {
		t.Run(fmt.Sprintf("TotalCount_%v", raw), func(t *testing.T) {
			calls := 0
			client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
					"DataSets":   []interface{}{},
					"TotalCount": raw,
				})
			})
			_, err := dataSetResourceFind(context.Background(), client, "dataset-missing")
			if err == nil || errs.IsProviderNotFound(err) || !strings.Contains(err.Error(), "TotalCount") {
				t.Fatalf("malformed TotalCount %v must return a decoder error: %v", raw, err)
			}
			if calls != 1 {
				t.Fatalf("ListDataSets handler calls=%d, want 1", calls)
			}
		})
	}

	calls := 0
	client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
			"DataSets":   []interface{}{},
			"TotalCount": float64(0),
		})
	})
	_, err := dataSetResourceFind(context.Background(), client, "dataset-missing")
	if !errs.IsProviderNotFound(err) {
		t.Fatalf("valid zero TotalCount must retain NotFound semantics: %v", err)
	}
	if calls != 1 {
		t.Fatalf("ListDataSets handler calls=%d, want 1", calls)
	}
}

func TestUnitDataSetFindRejectsMalformedStatus(t *testing.T) {
	calls := 0
	client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
			"TotalCount": float64(1),
			"DataSets": []interface{}{map[string]interface{}{
				"DataSetId":     "dataset-1",
				"DataSetStatus": float64(0.5),
			}},
		})
	})
	_, err := dataSetResourceFind(context.Background(), client, "dataset-1")
	if err == nil || errs.IsProviderNotFound(err) || !strings.Contains(err.Error(), "DataSetStatus") {
		t.Fatalf("fractional DataSetStatus must return a decoder error, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("ListDataSets handler calls=%d, want 1", calls)
	}

	for _, status := range []float64{0, 1} {
		t.Run(fmt.Sprintf("valid_status_%v", status), func(t *testing.T) {
			client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
					"TotalCount": float64(1),
					"DataSets": []interface{}{map[string]interface{}{
						"DataSetId":     "dataset-1",
						"DataSetStatus": status,
					}},
				})
			})
			item, err := dataSetResourceFind(context.Background(), client, "dataset-1")
			if status == 0 {
				if !errs.IsProviderNotFound(err) {
					t.Fatalf("valid deleted status must remain NotFound: %v", err)
				}
				return
			}
			if err != nil || item == nil {
				t.Fatalf("valid enabled status must return the target: item=%v err=%v", item, err)
			}
		})
	}
}

func TestUnitDataSetResourceListPagination(t *testing.T) {
	tests := []struct {
		name      string
		pages     map[int]map[string]interface{}
		wantItems int
		wantCalls int
		wantErr   string
	}{
		{
			name: "full page then short page",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPage(0, 100, 101),
				2: dataSetUnitTestPage(100, 1, 101),
			},
			wantItems: 101,
			wantCalls: 2,
		},
		{
			name: "TotalCount stops completed listing",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPage(0, 100, 100),
			},
			wantItems: 100,
			wantCalls: 1,
		},
		{
			name: "short page contradicts TotalCount",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPage(0, 1, 2),
			},
			wantCalls: 1,
			wantErr:   "short page 1",
		},
		{
			name: "rows exceed TotalCount",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPage(0, 2, 1),
			},
			wantCalls: 1,
			wantErr:   "exceeding TotalCount",
		},
		{
			name: "zero TotalCount with rows is contradictory",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPage(0, 1, 0),
			},
			wantCalls: 1,
			wantErr:   "exceeding TotalCount",
		},
		{
			name: "later TotalCount shrinks below observed rows",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPage(0, 100, 101),
				2: dataSetUnitTestPage(100, 1, 50),
			},
			wantCalls: 2,
			wantErr:   "exceeding TotalCount",
		},
		{
			name: "missing TotalCount permits traversal until short page",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPageWithoutTotal(0, 100),
				2: dataSetUnitTestPageWithoutTotal(100, 1),
			},
			wantItems: 101,
			wantCalls: 2,
		},
		{
			name: "empty page contradicts TotalCount",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPage(0, 0, 1),
			},
			wantCalls: 1,
			wantErr:   "empty page 1",
		},
		{
			name: "zero TotalCount and empty page are valid",
			pages: map[int]map[string]interface{}{
				1: dataSetUnitTestPage(0, 0, 0),
			},
			wantItems: 0,
			wantCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				page, err := strconv.Atoi(r.Form.Get("PageNumber"))
				if err != nil {
					t.Error(err)
				}
				calls++
				response, ok := tt.pages[page]
				if !ok {
					t.Errorf("unexpected page %d", page)
					response = dataSetUnitTestPage(0, 0, 0)
				}
				dataSetUnitTestWriteJSON(t, w, response)
			})
			items, err := dataSetResourceList(context.Background(), client, "")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got items=%d err=%v", tt.wantErr, len(items), err)
				}
			} else if err != nil || len(items) != tt.wantItems {
				t.Fatalf("unexpected listing result: items=%d want=%d err=%v", len(items), tt.wantItems, err)
			}
			if calls != tt.wantCalls {
				t.Fatalf("ListDataSets calls=%d, want %d", calls, tt.wantCalls)
			}
		})
	}
}

func TestUnitDataSetResourceFindPaginatesIdentityAndCompletion(t *testing.T) {
	find := func(t *testing.T, target string, responseForPage func(int) map[string]interface{}) (map[string]interface{}, error, int) {
		t.Helper()
		calls := 0
		client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			page, err := strconv.Atoi(r.Form.Get("PageNumber"))
			if err != nil {
				t.Error(err)
			}
			calls++
			dataSetUnitTestWriteJSON(t, w, responseForPage(page))
		})
		item, err := dataSetResourceFind(context.Background(), client, target)
		return item, err, calls
	}
	t.Run("later page target", func(t *testing.T) {
		item, err, calls := find(t, "dataset-target", func(page int) map[string]interface{} {
			switch page {
			case 1:
				return dataSetUnitTestPage(0, 100, 101)
			case 2:
				return map[string]interface{}{"TotalCount": float64(101), "DataSets": []interface{}{map[string]interface{}{"DataSetId": "dataset-target"}}}
			default:
				t.Errorf("unexpected page %d", page)
				return dataSetUnitTestPage(0, 0, 0)
			}
		})
		if err != nil || item["DataSetId"] != "dataset-target" || calls != 2 {
			t.Fatalf("later-page target was not selected: item=%v calls=%d err=%v", item, calls, err)
		}
	})
	t.Run("completed multi-page miss", func(t *testing.T) {
		item, err, calls := find(t, "dataset-target", func(page int) map[string]interface{} {
			switch page {
			case 1:
				return dataSetUnitTestPage(0, 100, 101)
			case 2:
				return dataSetUnitTestPage(100, 1, 101)
			default:
				t.Errorf("unexpected page %d", page)
				return dataSetUnitTestPage(0, 0, 0)
			}
		})
		if item != nil || !errs.IsProviderNotFound(err) || calls != 2 {
			t.Fatalf("completed miss must be NotFound after two pages: item=%v calls=%d err=%v", item, calls, err)
		}
	})
	t.Run("page cap is not NotFound", func(t *testing.T) {
		total := dataSetMaxPages*dataSetPageSize + 1
		item, err, calls := find(t, "dataset-target", func(page int) map[string]interface{} {
			return dataSetUnitTestPage((page-1)*dataSetPageSize, dataSetPageSize, total)
		})
		if item != nil || err == nil || errs.IsProviderNotFound(err) || !strings.Contains(err.Error(), "did not complete") || calls != dataSetMaxPages {
			t.Fatalf("page cap must remain an error: item=%v calls=%d err=%v", item, calls, err)
		}
	})
}

func TestUnitDataSetUpdateNotFoundKeepsPriorState(t *testing.T) {
	client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		if r.Form.Get("Action") == "UpdateDataSet" {
			dataSetUnitTestWriteJSON(t, w, map[string]interface{}{"RequestId": "update-request"})
			return
		}
		dataSetUnitTestWriteJSON(t, w, map[string]interface{}{"DataSets": []interface{}{}, "TotalCount": 0})
	})
	r := &dataSetResource{}
	var configureResponse fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResponse.Diagnostics)
	}
	var schemaResponse fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
	objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	stateValue := dataSetUnitUpdateValue(t, objectType, "old description")
	planValue := dataSetUnitUpdateValue(t, objectType, "new description")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResponse.Schema, Raw: planValue},
		Config: tfsdk.Config{Schema: schemaResponse.Schema, Raw: planValue},
		State:  tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must return the ListDataSets NotFound error")
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "not found") {
		t.Fatalf("Update returned an unrelated diagnostic: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Update returned a null state, which Framework rejects")
	}
	if !resp.State.Raw.Equal(stateValue) {
		t.Fatalf("Update changed the prior state: got %s, want %s", resp.State.Raw, stateValue)
	}
}

func TestUnitDataSetUpdateRejectsResolvedInvalidDescription(t *testing.T) {
	for _, description := range []string{"", strings.Repeat("d", 1001)} {
		t.Run(fmt.Sprintf("length_%d", len(description)), func(t *testing.T) {
			updateCalls := 0
			listCalls := 0
			client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "UpdateDataSet" {
					updateCalls++
					dataSetUnitTestWriteJSON(t, w, map[string]interface{}{"RequestId": "update-request"})
					return
				}
				listCalls++
				dataSetUnitTestWriteJSON(t, w, map[string]interface{}{"DataSets": []interface{}{}, "TotalCount": 0})
			})
			r, schemaResponse := dataSetUnitResource(t, client)
			objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			stateValue := dataSetUnitUpdateValue(t, objectType, "old description")
			planValue := dataSetUnitUpdateValue(t, objectType, description)
			configValue := dataSetUnitValue(t, objectType, map[string]tftypes.Value{
				"data_set_name":           tftypes.NewValue(tftypes.String, "dataset-name"),
				"data_set_description":    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"data_set_field_key_name": tftypes.NewValue(tftypes.String, "ip"),
				"data_set_field_names": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "ip"),
					tftypes.NewValue(tftypes.String, "type"),
				}),
			}, false)
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:   tfsdk.Plan{Schema: schemaResponse.Schema, Raw: planValue},
				Config: tfsdk.Config{Schema: schemaResponse.Schema, Raw: configValue},
				State:  tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue},
			}, resp)

			attributeError := false
			for _, diagnostic := range resp.Diagnostics {
				withPath, ok := diagnostic.(diag.DiagnosticWithPath)
				if ok && withPath.Path().Equal(path.Root("data_set_description")) {
					attributeError = true
				}
			}
			if !attributeError {
				t.Fatalf("Update must return a data_set_description diagnostic: %v", resp.Diagnostics)
			}
			if updateCalls != 0 || listCalls != 0 {
				t.Fatalf("invalid resolved description issued RPCs: UpdateDataSet=%d ListDataSets=%d", updateCalls, listCalls)
			}
			if !resp.State.Raw.Equal(stateValue) {
				t.Fatal("invalid resolved description changed the prior state")
			}
		})
	}
}

func TestUnitDataSetUpdateAllowsResolvedValidDescription(t *testing.T) {
	updateCalls := 0
	updatedDescription := ""
	client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "UpdateDataSet" {
			updateCalls++
			updatedDescription = r.Form.Get("DataSetDescription")
			dataSetUnitTestWriteJSON(t, w, map[string]interface{}{"RequestId": "update-request"})
			return
		}
		dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
			"TotalCount": float64(1),
			"DataSets": []interface{}{map[string]interface{}{
				"DataSetId": "dataset-1", "DataSetName": "dataset-name",
				"DataSetDescription": "new description", "DataSetFieldKeyName": "ip",
				"DataSetFieldNames": `["ip","type"]`, "DataSetStatus": float64(1),
			}},
		})
	})
	r, schemaResponse := dataSetUnitResource(t, client)
	objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	stateValue := dataSetUnitUpdateValue(t, objectType, "old description")
	planValue := dataSetUnitUpdateValue(t, objectType, "new description")
	configValue := dataSetUnitValue(t, objectType, map[string]tftypes.Value{
		"data_set_name":           tftypes.NewValue(tftypes.String, "dataset-name"),
		"data_set_description":    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"data_set_field_key_name": tftypes.NewValue(tftypes.String, "ip"),
		"data_set_field_names": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "ip"),
			tftypes.NewValue(tftypes.String, "type"),
		}),
	}, false)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResponse.Schema, Raw: planValue},
		Config: tfsdk.Config{Schema: schemaResponse.Schema, Raw: configValue},
		State:  tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("valid resolved update failed: %v", resp.Diagnostics)
	}
	if updateCalls != 1 || updatedDescription != "new description" {
		t.Fatalf("valid resolved update calls=%d description=%q", updateCalls, updatedDescription)
	}
}

func TestUnitDataSetModifyPlanRejectsUnknownReplacementName(t *testing.T) {
	r := &dataSetResource{}
	var schemaResponse fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
	objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	newValue := func(unknownDefaults bool) tftypes.Value {
		return dataSetUnitValue(t, objectType, map[string]tftypes.Value{
			"data_set_name":           tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"data_set_description":    tftypes.NewValue(tftypes.String, nil),
			"data_set_field_key_name": tftypes.NewValue(tftypes.String, "ip"),
			"data_set_field_names": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
				tftypes.NewValue(tftypes.String, "ip"),
				tftypes.NewValue(tftypes.String, "type"),
			}),
		}, unknownDefaults)
	}
	plan := tfsdk.Plan{Schema: schemaResponse.Schema, Raw: newValue(true)}
	config := tfsdk.Config{Schema: schemaResponse.Schema, Raw: newValue(false)}
	for _, test := range []struct {
		name      string
		state     tfsdk.State
		wantError bool
	}{
		{name: "existing dataset", state: tfsdk.State{Schema: schemaResponse.Schema, Raw: dataSetUnitUpdateValue(t, objectType, "")}, wantError: true},
		{name: "first create", state: tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(objectType, nil)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := fwresource.ModifyPlanResponse{}
			r.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{Plan: plan, Config: config, State: test.state}, &resp)
			if resp.Diagnostics.HasError() != test.wantError {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if test.wantError && !strings.Contains(fmt.Sprint(resp.Diagnostics), "replacement name must be known") {
				t.Fatalf("missing unknown replacement name diagnostic: %v", resp.Diagnostics)
			}
		})
	}
}

func TestUnitDataSetFieldKeyPlanModifierPreservesExistingKey(t *testing.T) {
	r := &dataSetResource{}
	var schemaResponse fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
	objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	value := func(name string, fields []string, key tftypes.Value, unknownDefaults bool) tftypes.Value {
		elements := make([]tftypes.Value, 0, len(fields))
		for _, field := range fields {
			elements = append(elements, tftypes.NewValue(tftypes.String, field))
		}
		return dataSetUnitValue(t, objectType, map[string]tftypes.Value{
			"data_set_name":           tftypes.NewValue(tftypes.String, name),
			"data_set_field_names":    tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elements),
			"data_set_field_key_name": key,
			"data_set_description":    tftypes.NewValue(tftypes.String, nil),
		}, unknownDefaults)
	}
	for _, tt := range []struct {
		name        string
		planName    string
		planFields  []string
		stateName   string
		stateFields []string
		stateKey    types.String
		want        string
	}{
		{name: "unchanged imported non-first key is preserved", planName: "dataset-name", planFields: []string{"ip", "type"}, stateName: "dataset-name", stateFields: []string{"ip", "type"}, stateKey: types.StringValue("type"), want: "type"},
		{name: "initial creation derives first field", planName: "dataset-name", planFields: []string{"ip", "type"}, stateKey: types.StringNull(), want: "ip"},
		{name: "order replacement derives new first field", planName: "dataset-name", planFields: []string{"type", "ip"}, stateName: "dataset-name", stateFields: []string{"ip", "type"}, stateKey: types.StringValue("ip"), want: "type"},
		{name: "name replacement derives first field instead of preserving imported key", planName: "new-name", planFields: []string{"ip", "type"}, stateName: "old-name", stateFields: []string{"ip", "type"}, stateKey: types.StringValue("type"), want: "ip"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			plan := tfsdk.Plan{Schema: schemaResponse.Schema, Raw: value(tt.planName, tt.planFields, tftypes.NewValue(tftypes.String, tftypes.UnknownValue), true)}
			config := tfsdk.Config{Schema: schemaResponse.Schema, Raw: value(tt.planName, tt.planFields, tftypes.NewValue(tftypes.String, nil), false)}
			stateRaw := tftypes.NewValue(objectType, nil)
			if !tt.stateKey.IsNull() {
				stateRaw = value(tt.stateName, tt.stateFields, tftypes.NewValue(tftypes.String, tt.stateKey.ValueString()), true)
			}
			resp := planmodifier.StringResponse{PlanValue: types.StringUnknown()}
			dataSetFieldKeyPlanModifier{}.PlanModifyString(context.Background(), planmodifier.StringRequest{
				Config: config, Plan: plan, State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateRaw}, StateValue: tt.stateKey,
			}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if !resp.PlanValue.Equal(types.StringValue(tt.want)) {
				t.Fatalf("planned key=%v, want %q", resp.PlanValue, tt.want)
			}
		})
	}
}

func TestUnitDataSetReadDeleteRejectMalformedIdentity(t *testing.T) {
	for _, target := range []string{"read", "delete"} {
		t.Run(target, func(t *testing.T) {
			client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "DeleteDataSet" {
					w.WriteHeader(http.StatusBadRequest)
					dataSetUnitTestWriteJSON(t, w, map[string]interface{}{"Code": "Forbidden", "Message": "delete rejected"})
					return
				}
				dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
					"TotalCount": float64(1),
					"DataSets":   []interface{}{map[string]interface{}{"DataSetName": "dataset-name"}},
				})
			})
			r, schemaResponse := dataSetUnitResource(t, client)
			objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			stateValue := dataSetUnitValue(t, objectType, map[string]tftypes.Value{
				"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
				"id":                      tftypes.NewValue(tftypes.String, "dataset-1"),
				"data_set_name":           tftypes.NewValue(tftypes.String, "dataset-name"),
				"data_set_description":    tftypes.NewValue(tftypes.String, nil),
				"data_set_field_key_name": tftypes.NewValue(tftypes.String, "ip"),
				"data_set_field_names": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "ip"),
					tftypes.NewValue(tftypes.String, "type"),
				}),
			}, true)
			if target == "read" {
				resp := fwresource.ReadResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}
				r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}, &resp)
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "DataSetId") {
					t.Fatalf("Read must reject a row without DataSetId: %v", resp.Diagnostics)
				}
				if !resp.State.Raw.Equal(stateValue) {
					t.Fatal("Read removed or changed state for a malformed response")
				}
				return
			}
			resp := fwresource.DeleteResponse{}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}, &resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "DataSetId") {
				t.Fatalf("Delete must propagate the malformed response instead of succeeding: %v", resp.Diagnostics)
			}
		})
	}
}

func TestUnitDataSetReadDeleteRejectContradictoryTotals(t *testing.T) {
	for _, target := range []string{"read", "delete"} {
		t.Run(target, func(t *testing.T) {
			client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") == "DeleteDataSet" {
					dataSetUnitTestWriteJSON(t, w, map[string]interface{}{"RequestId": "delete-request"})
					return
				}
				dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
					"TotalCount": float64(0),
					"DataSets": []interface{}{map[string]interface{}{
						"DataSetId": "dataset-other",
					}},
				})
			})
			r, schemaResponse := dataSetUnitResource(t, client)
			objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			stateValue := dataSetUnitUpdateValue(t, objectType, "description")
			if target == "read" {
				resp := fwresource.ReadResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}
				r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}, &resp)
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "exceeding TotalCount") {
					t.Fatalf("Read must reject contradictory totals: %v", resp.Diagnostics)
				}
				if !resp.State.Raw.Equal(stateValue) {
					t.Fatal("Read changed state for contradictory totals")
				}
				return
			}
			resp := fwresource.DeleteResponse{}
			r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: stateValue}}, &resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "exceeding TotalCount") {
				t.Fatalf("Delete must propagate contradictory totals: %v", resp.Diagnostics)
			}
		})
	}
}

func TestUnitDataSetCreateMappingErrorIncludesRecoveryHint(t *testing.T) {
	client := dataSetUnitTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") == "CreateDataSet" {
			dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
				"DataSetRecordStatistic": map[string]interface{}{"DataSetId": "dataset-1"},
			})
			return
		}
		dataSetUnitTestWriteJSON(t, w, map[string]interface{}{
			"TotalCount": float64(1),
			"DataSets":   []interface{}{map[string]interface{}{"DataSetId": "dataset-1", "DataSetName": "dataset-name"}},
		})
	})
	r, schemaResponse := dataSetUnitResource(t, client)
	objectType := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	names := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
		tftypes.NewValue(tftypes.String, "ip"),
		tftypes.NewValue(tftypes.String, "type"),
	})
	nullTimeouts := tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil)
	planValue := dataSetUnitValue(t, objectType, map[string]tftypes.Value{
		"timeouts":                nullTimeouts,
		"data_set_name":           tftypes.NewValue(tftypes.String, "dataset-name"),
		"data_set_description":    tftypes.NewValue(tftypes.String, nil),
		"data_set_field_key_name": tftypes.NewValue(tftypes.String, "ip"),
		"data_set_field_names":    names,
	}, true)
	configValue := dataSetUnitValue(t, objectType, map[string]tftypes.Value{
		"timeouts":                nullTimeouts,
		"data_set_name":           tftypes.NewValue(tftypes.String, "dataset-name"),
		"data_set_description":    tftypes.NewValue(tftypes.String, nil),
		"data_set_field_key_name": tftypes.NewValue(tftypes.String, nil),
		"data_set_field_names":    names,
	}, false)
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResponse.Schema, Raw: planValue},
		Config: tfsdk.Config{Schema: schemaResponse.Schema, Raw: configValue},
	}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must report the read-back mapping error")
	}
	diagnostics := fmt.Sprint(resp.Diagnostics)
	if !strings.Contains(diagnostics, "Check the Threat Detection console") || !strings.Contains(diagnostics, "terraform import") {
		t.Fatalf("Create error lacks recovery guidance: %v", resp.Diagnostics)
	}
	var state dataSetResourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &state)...)
	if state.Id.ValueString() != "dataset-1" {
		t.Fatalf("Create did not preserve the returned ID in state: %v", state.Id)
	}
}

func dataSetUnitResource(t *testing.T, client *tfclient.AliyunClient) (*dataSetResource, fwresource.SchemaResponse) {
	t.Helper()
	r := &dataSetResource{}
	var configureResponse fwresource.ConfigureResponse
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResponse.Diagnostics)
	}
	var schemaResponse fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
	return r, schemaResponse
}

func dataSetUnitUpdateValue(t *testing.T, objectType tftypes.Object, description string) tftypes.Value {
	t.Helper()
	return dataSetUnitValue(t, objectType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, "dataset-1"),
		"data_set_name":           tftypes.NewValue(tftypes.String, "dataset-name"),
		"data_set_description":    tftypes.NewValue(tftypes.String, description),
		"data_set_field_key_name": tftypes.NewValue(tftypes.String, "ip"),
		"data_set_field_names": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "ip"),
			tftypes.NewValue(tftypes.String, "type"),
		}),
	}, true)
}

func dataSetUnitValue(t *testing.T, objectType tftypes.Object, values map[string]tftypes.Value, unknownDefaults bool) tftypes.Value {
	t.Helper()
	for name, valueType := range objectType.AttributeTypes {
		if _, ok := values[name]; !ok {
			if unknownDefaults {
				values[name] = tftypes.NewValue(valueType, tftypes.UnknownValue)
			} else {
				values[name] = tftypes.NewValue(valueType, nil)
			}
		}
	}
	return tftypes.NewValue(tftypes.Object{AttributeTypes: objectType.AttributeTypes}, values)
}

func dataSetUnitTestPage(start, count, total int) map[string]interface{} {
	items := make([]interface{}, 0, count)
	for index := start; index < start+count; index++ {
		items = append(items, map[string]interface{}{"DataSetId": fmt.Sprintf("dataset-%d", index)})
	}
	return map[string]interface{}{"DataSets": items, "TotalCount": total}
}

func dataSetUnitTestPageWithoutTotal(start, count int) map[string]interface{} {
	page := dataSetUnitTestPage(start, count, 0)
	delete(page, "TotalCount")
	return page
}

func dataSetUnitTestWriteJSON(t *testing.T, w http.ResponseWriter, response map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		t.Error(err)
	}
}

func dataSetUnitTestClient(t *testing.T, handler http.HandlerFunc) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		if action := r.Form.Get("Action"); action != "ListDataSets" && action != "UpdateDataSet" && action != "CreateDataSet" && action != "DeleteDataSet" {
			t.Errorf("Action=%q, want a DataSet lifecycle action", action)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientReadTimeout: 1000, ClientConnectTimeout: 1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cloud_siem", endpoint)
	return client
}
