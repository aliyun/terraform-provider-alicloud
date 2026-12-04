package expressconnectrouter_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/expressconnectrouter"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

// routeMapAssociationsStateModel mirrors the data source model for decoding the
// state after a unit-test Read; the implementation's model is unexported.
type routeMapAssociationsStateModel struct {
	Id            types.String                         `tfsdk:"id"`
	Ids           types.List                           `tfsdk:"ids"`
	EcrId         types.String                         `tfsdk:"ecr_id"`
	RouteMapId    types.String                         `tfsdk:"route_map_id"`
	AssociationId types.String                         `tfsdk:"association_id"`
	Status        types.String                         `tfsdk:"status"`
	Associations  []routeMapAssociationsItemStateModel `tfsdk:"associations"`
}

type routeMapAssociationsItemStateModel struct {
	Id            types.String `tfsdk:"id"`
	EcrId         types.String `tfsdk:"ecr_id"`
	AssociationId types.String `tfsdk:"association_id"`
	RouteMapId    types.String `tfsdk:"route_map_id"`
	RegionIdList  types.Set    `tfsdk:"region_id_list"`
	Status        types.String `tfsdk:"status"`
}

// routeMapAssociationsRead drives one data source Read against the mock client
// and decodes the resulting state. It returns a nil state when Read reported an
// error diagnostic.
func routeMapAssociationsRead(ctx context.Context, t *testing.T, client *connectivity.AliyunClient, config map[string]tftypes.Value) (*datasource.ReadResponse, *routeMapAssociationsStateModel) {
	t.Helper()
	ds := expressconnectrouter.NewRouteMapAssociationsDataSource()

	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not support Configure")
	}
	var cresp datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, &cresp)
	if cresp.Diagnostics.HasError() {
		t.Fatalf("Configure diagnostics: %+v", cresp.Diagnostics)
	}

	var sresp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &sresp)
	if sresp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %+v", sresp.Diagnostics)
	}
	objType, ok := sresp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected data source schema type %T", sresp.Schema.Type().TerraformType(context.Background()))
	}

	raw := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		raw[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range config {
		if _, ok := objType.AttributeTypes[name]; !ok {
			t.Fatalf("config attribute %q is not in the schema", name)
		}
		raw[name] = value
	}

	resp := &datasource.ReadResponse{
		State: tfsdk.State{
			Schema: sresp.Schema,
			Raw:    tftypes.NewValue(objType, nil),
		},
	}
	ds.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, raw)},
	}, resp)
	if resp.Diagnostics.HasError() {
		return resp, nil
	}

	var state routeMapAssociationsStateModel
	if diags := resp.State.Get(context.Background(), &state); diags.HasError() {
		t.Fatalf("state decode diagnostics: %+v", diags)
	}
	return resp, &state
}

func routeMapAssociationsListValue(values []string) tftypes.Value {
	elems := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		elems = append(elems, tftypes.NewValue(tftypes.String, value))
	}
	return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elems)
}

func routeMapAssociationsStringsFromState(t *testing.T, value types.List) []string {
	t.Helper()
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	raw, err := value.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var entries []tftypes.Value
	if err := raw.As(&entries); err != nil {
		t.Fatal(err)
	}
	values := make([]string, 0, len(entries))
	for _, entry := range entries {
		var s string
		if err := entry.As(&s); err != nil {
			t.Fatal(err)
		}
		values = append(values, s)
	}
	return values
}

// routeMapAssociationsSetStrings unpacks a computed set of strings; the order
// of a set is not significant, so callers compare it as a set.
func routeMapAssociationsSetStrings(t *testing.T, value types.Set) []string {
	t.Helper()
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	raw, err := value.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var entries []tftypes.Value
	if err := raw.As(&entries); err != nil {
		t.Fatal(err)
	}
	values := make([]string, 0, len(entries))
	for _, entry := range entries {
		var s string
		if err := entry.As(&s); err != nil {
			t.Fatal(err)
		}
		values = append(values, s)
	}
	return values
}

func routeMapAssociationsWriteResponse(t *testing.T, w http.ResponseWriter, items []map[string]interface{}, nextToken string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if items == nil {
		items = []map[string]interface{}{}
	}
	body := map[string]interface{}{
		"RequestId":               "mock-request-id",
		"RouteMapAssociationList": items,
	}
	if nextToken != "" {
		body["NextToken"] = nextToken
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Error(err)
	}
}

// Every page is requested with the documented page size and the configured
// server-side filter, NextToken is followed, and the two pages are merged in
// order into one result.
func TestUnitRouteMapAssociationsReadPagination(t *testing.T) {
	var calls int32
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		atomic.AddInt32(&calls, 1)
		assert.Equal(t, "ListRouteMapAssociations", action)
		assert.Equal(t, "ecr-paged", form.Get("EcrId"))
		assert.Equal(t, fmt.Sprint(50), form.Get("MaxResults"))

		items := make([]map[string]interface{}, 0)
		switch form.Get("NextToken") {
		case "":
			for i := 0; i < 50; i++ {
				items = append(items, routeMapAssociationItem("ecr-paged", fmt.Sprintf("rma-p1-%02d", i), "rm-1", "ACTIVE", []interface{}{"cn-hangzhou"}))
			}
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": items, "NextToken": "page-2"}
		case "page-2":
			items = append(items, routeMapAssociationItem("ecr-paged", "rma-p2-00", "rm-1", "ACTIVE", []interface{}{"cn-hangzhou"}))
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": items}
		default:
			assert.Failf(t, "unexpected NextToken", "%q", form.Get("NextToken"))
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
		}
	})

	resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
		"ecr_id": tftypes.NewValue(tftypes.String, "ecr-paged"),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
	assert.Len(t, recorder.formsByAction("ListRouteMapAssociations"), 2)
	assert.Len(t, state.Associations, 51)
	ids := routeMapAssociationsStringsFromState(t, state.Ids)
	if assert.Len(t, ids, 51) {
		assert.Equal(t, "ecr-paged:rma-p1-00", ids[0])
		assert.Equal(t, "ecr-paged:rma-p2-00", ids[50])
	}
	assert.NotEmpty(t, state.Id.ValueString())
}

func TestUnitRouteMapAssociationsReadPaginationCap(t *testing.T) {
	var calls int32
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		assert.Equal(t, "ListRouteMapAssociations", action)
		call := atomic.AddInt32(&calls, 1)
		if call > 1000 {
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{routeMapAssociationItem("ecr-paged", "rma-target", "rm-1", "ACTIVE", nil)},
			}
		}
		return http.StatusOK, map[string]interface{}{
			"RouteMapAssociationList": []interface{}{routeMapAssociationItem("ecr-paged", "rma-decoy", "rm-2", "ACTIVE", nil)},
			"NextToken":               fmt.Sprintf("page-%d", call+1),
		}
	})

	resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
		"ecr_id": tftypes.NewValue(tftypes.String, "ecr-paged"),
	})
	assert.True(t, resp.Diagnostics.HasError())
	assert.Nil(t, state, "page-cap exhaustion must not write a partial data source state")
	assert.True(t, resp.State.Raw.IsNull(), "the public response state must remain the initial null object after page-cap exhaustion")
	if assert.NotEmpty(t, resp.Diagnostics.Errors()) {
		assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "pagination did not terminate")
	}
	assert.Equal(t, int32(1000), atomic.LoadInt32(&calls))
	forms := recorder.formsByAction("ListRouteMapAssociations")
	if assert.Len(t, forms, 1000) {
		assert.Equal(t, "page-1000", forms[len(forms)-1].Get("NextToken"))
	}
}

// The server-side filters are sent, and the provider-side ids and status
// filters narrow the result so an endpoint that ignores the parameters cannot
// widen it.
func TestUnitRouteMapAssociationsReadFilters(t *testing.T) {
	client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		assert.Equal(t, "ListRouteMapAssociations", action)
		assert.Equal(t, "ecr-1", form.Get("EcrId"))
		assert.Equal(t, "rm-1", form.Get("RouteMapId"))
		assert.Equal(t, "rma-target", form.Get("AssociationId"))
		return http.StatusOK, map[string]interface{}{
			"RouteMapAssociationList": []interface{}{
				routeMapAssociationItem("ecr-1", "rma-target", "rm-1", "ACTIVE", []interface{}{"cn-hangzhou", "cn-shanghai"}),
				routeMapAssociationItem("ecr-1", "rma-other", "rm-1", "ACTIVE", []interface{}{"cn-hangzhou"}),
				routeMapAssociationItem("ecr-2", "rma-target", "rm-1", "ACTIVE", []interface{}{"cn-hangzhou"}),
			},
		}
	})

	resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
		"ecr_id":         tftypes.NewValue(tftypes.String, "ecr-1"),
		"route_map_id":   tftypes.NewValue(tftypes.String, "rm-1"),
		"association_id": tftypes.NewValue(tftypes.String, "rma-target"),
		"status":         tftypes.NewValue(tftypes.String, "ACTIVE"),
		"ids":            routeMapAssociationsListValue([]string{"ecr-1:rma-target"}),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Len(t, recorder.formsByAction("ListRouteMapAssociations"), 1)
	if !assert.Len(t, state.Associations, 1) {
		return
	}
	item := state.Associations[0]
	assert.Equal(t, "ecr-1:rma-target", item.Id.ValueString())
	assert.Equal(t, "ecr-1", item.EcrId.ValueString())
	assert.Equal(t, "rma-target", item.AssociationId.ValueString())
	assert.Equal(t, "rm-1", item.RouteMapId.ValueString())
	assert.Equal(t, "ACTIVE", item.Status.ValueString())
	assert.ElementsMatch(t, []string{"cn-hangzhou", "cn-shanghai"}, routeMapAssociationsSetStrings(t, item.RegionIdList))
	assert.Equal(t, []string{"ecr-1:rma-target"}, routeMapAssociationsStringsFromState(t, state.Ids))
}

// A filter that matches nothing is a successful empty result with a stable id,
// not an error.
func TestUnitRouteMapAssociationsReadNoMatch(t *testing.T) {
	client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"RouteMapAssociationList": []interface{}{
				routeMapAssociationItem("ecr-1", "rma-live", "rm-1", "ACTIVE", nil),
			},
		}
	})

	resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
		"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
		"ids":    routeMapAssociationsListValue([]string{"ecr-1:rma-missing"}),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	assert.Empty(t, state.Associations)
	assert.Empty(t, routeMapAssociationsStringsFromState(t, state.Ids))
	assert.NotEmpty(t, state.Id.ValueString(), "an empty result must still carry a stable id")
}

func TestUnitRouteMapAssociationsReadRejectsNullIds(t *testing.T) {
	for name, elements := range map[string][]tftypes.Value{
		"nullOnly": {tftypes.NewValue(tftypes.String, nil)},
		"validAndNull": {
			tftypes.NewValue(tftypes.String, "ecr-1:rma-target"),
			tftypes.NewValue(tftypes.String, nil),
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
			})
			resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
				"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
				"ids":    tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elements),
			})
			assert.True(t, resp.Diagnostics.HasError())
			assert.Nil(t, state)
			assert.Empty(t, recorder.actions, "invalid ids must be rejected before any RPC")
		})
	}
}

func TestUnitRouteMapAssociationsReadRejectsUnknownIds(t *testing.T) {
	for name, elements := range map[string][]tftypes.Value{
		"unknownOnly": {tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		"validAndUnknown": {
			tftypes.NewValue(tftypes.String, "ecr-1:rma-target"),
			tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
			})
			resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
				"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
				"ids":    tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elements),
			})
			assert.True(t, resp.Diagnostics.HasError())
			assert.Nil(t, state)
			if assert.NotEmpty(t, resp.Diagnostics.Errors()) {
				assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "known, non-null string")
			}
			assert.Empty(t, recorder.actions, "unknown ids must be rejected before any RPC")
		})
	}
}

// A 2xx response whose RouteMapAssociationList container is omitted or null
// converges to a successful empty result with a stable id (F-03): an absence
// response may carry only the absence code without the container, and failing
// the data source on that shape would break every read of an empty result.
func TestUnitRouteMapAssociationsReadMissingContainer(t *testing.T) {
	for name, response := range map[string]map[string]interface{}{
		"missingContainer": {},
		"nullContainer":    {"RouteMapAssociationList": nil},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, response
			})
			resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
				"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
			})
			assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
			if !assert.NotNil(t, state) {
				return
			}
			assert.Empty(t, state.Associations)
			assert.Empty(t, routeMapAssociationsStringsFromState(t, state.Ids))
			assert.NotEmpty(t, state.Id.ValueString(), "an empty result must still carry a stable id")
		})
	}
}

// A malformed collection container or association identity is a contract drift
// and must surface as an error instead of an empty result or invalid ID.
func TestUnitRouteMapAssociationsReadMalformed(t *testing.T) {
	for name, testCase := range map[string]struct {
		response   map[string]interface{}
		wantDetail string
	}{
		"scalarContainer": {
			response:   map[string]interface{}{"RouteMapAssociationList": "not-an-array"},
			wantDetail: "RouteMapAssociationList",
		},
		"missingAssociationId": {
			response: map[string]interface{}{"RouteMapAssociationList": []interface{}{
				map[string]interface{}{"EcrId": "ecr-1", "RouteMapId": "rm-1"},
			}},
			wantDetail: "EcrId and AssociationId",
		},
		"nonStringAssociationId": {
			response: map[string]interface{}{"RouteMapAssociationList": []interface{}{
				map[string]interface{}{"EcrId": "ecr-1", "AssociationId": 5, "RouteMapId": "rm-1"},
			}},
			wantDetail: "EcrId and AssociationId",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, testCase.response
			})

			resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
				"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
			})
			assert.True(t, resp.Diagnostics.HasError())
			assert.Nil(t, state)
			found := false
			for _, e := range resp.Diagnostics.Errors() {
				if strings.Contains(e.Detail(), testCase.wantDetail) {
					found = true
				}
			}
			assert.True(t, found, "diagnostics: %+v", resp.Diagnostics)
		})
	}
}

// EcrId is a required filter and is also sent to the server, but an endpoint
// that ignores it must not widen the result. With no other filter configured,
// EcrId is the only thing separating the two routes, so a router's association
// must not include another router's item.
func TestUnitRouteMapAssociationsReadEcrIdFilter(t *testing.T) {
	client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		assert.Equal(t, "ListRouteMapAssociations", action)
		assert.Equal(t, "ecr-1", form.Get("EcrId"))
		return http.StatusOK, map[string]interface{}{
			"RouteMapAssociationList": []interface{}{
				routeMapAssociationItem("ecr-1", "rma-own", "rm-1", "ACTIVE", []interface{}{"cn-hangzhou"}),
				routeMapAssociationItem("ecr-2", "rma-foreign", "rm-1", "ACTIVE", []interface{}{"cn-hangzhou"}),
			},
		}
	})

	resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
		"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
	})
	assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
	if !assert.NotNil(t, state) {
		return
	}
	if assert.Len(t, state.Associations, 1) {
		assert.Equal(t, "ecr-1:rma-own", state.Associations[0].Id.ValueString())
		assert.Equal(t, "ecr-1", state.Associations[0].EcrId.ValueString())
	}
	assert.Equal(t, []string{"ecr-1:rma-own"}, routeMapAssociationsStringsFromState(t, state.Ids))
}

func TestUnitRouteMapAssociationsReadRetryAndTokenValidation(t *testing.T) {
	t.Run("transientRetriedThenSucceeds", func(t *testing.T) {
		var calls int32
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			assert.Equal(t, "ListRouteMapAssociations", action)
			if atomic.AddInt32(&calls, 1) == 1 {
				return http.StatusBadRequest, map[string]interface{}{
					"Code":    "OperationDenied.ForceDeleting",
					"Message": "the router is being force deleted",
				}
			}
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{
					routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "ACTIVE", nil),
				},
			}
		})

		resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
			"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
		})
		assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
		if assert.NotNil(t, state) {
			assert.Len(t, state.Associations, 1)
		}
		assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
	})

	t.Run("nonTransientNotRetried", func(t *testing.T) {
		var calls int32
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			assert.Equal(t, "ListRouteMapAssociations", action)
			atomic.AddInt32(&calls, 1)
			return http.StatusBadRequest, map[string]interface{}{
				"Code":    "InvalidParameter",
				"Message": "the request is invalid",
			}
		})

		resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
			"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
		})
		assert.True(t, resp.Diagnostics.HasError())
		assert.Nil(t, state)
		assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
	})

	t.Run("nonStringNextTokenIsError", func(t *testing.T) {
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"RouteMapAssociationList": []interface{}{
					routeMapAssociationItem("ecr-1", "rma-1", "rm-1", "ACTIVE", nil),
				},
				"NextToken": 123,
			}
		})

		resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
			"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
		})
		assert.True(t, resp.Diagnostics.HasError())
		assert.Nil(t, state)
	})
}

func TestUnitRouteMapAssociationsReadBodyCodeClassification(t *testing.T) {
	t.Run("terminalBodyCodeIsNotAnEmptyResult", func(t *testing.T) {
		client, recorder := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{
				"Code": "InvalidParameter", "Message": "list body failure", "RequestId": "list-terminal-request",
				"RouteMapAssociationList": []interface{}{},
			}
		})
		resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
			"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
		})
		assertRouteMapAssociationBodyError(t, resp.Diagnostics, "InvalidParameter", "list body failure", "list-terminal-request")
		assert.Nil(t, state)
		assert.Len(t, recorder.formsByAction("ListRouteMapAssociations"), 1)
	})

	t.Run("transientBodyCodeRetriesThenLegalEmptySucceeds", func(t *testing.T) {
		var calls int32
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if atomic.AddInt32(&calls, 1) == 1 {
				return http.StatusOK, map[string]interface{}{
					"Code": "Conflict.Lock", "Message": "list is locked", "RequestId": "list-transient-request",
				}
			}
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
		})
		resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
			"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
		})
		assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
		if assert.NotNil(t, state) {
			assert.Empty(t, state.Associations)
			assert.Empty(t, routeMapAssociationsStringsFromState(t, state.Ids))
			assert.NotEmpty(t, state.Id.ValueString())
		}
		assert.Equal(t, int32(2), atomic.LoadInt32(&calls))
	})

	t.Run("legalEmptyWithoutCodeSucceeds", func(t *testing.T) {
		client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
		})
		resp, state := routeMapAssociationsRead(context.Background(), t, client, map[string]tftypes.Value{
			"ecr_id": tftypes.NewValue(tftypes.String, "ecr-1"),
		})
		assert.False(t, resp.Diagnostics.HasError(), "diagnostics: %+v", resp.Diagnostics)
		if assert.NotNil(t, state) {
			assert.Empty(t, state.Associations)
			assert.NotEmpty(t, state.Id.ValueString())
		}
	})
}

func TestUnitRouteMapAssociationsReadCancellation(t *testing.T) {
	var calls int32
	requestStarted := make(chan struct{})
	releaseResponse := make(chan struct{})
	client, _ := routeMapAssociationTestClient(t, func(action string, form url.Values) (int, interface{}) {
		if atomic.AddInt32(&calls, 1) == 1 {
			close(requestStarted)
		}
		<-releaseResponse
		return http.StatusOK, map[string]interface{}{"RouteMapAssociationList": []interface{}{}}
	})
	defer func() {
		select {
		case <-releaseResponse:
		default:
			close(releaseResponse)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-requestStarted:
			cancel()
		case <-time.After(2 * time.Second):
		}
	}()

	type readResult struct {
		resp  *datasource.ReadResponse
		state *routeMapAssociationsStateModel
	}
	done := make(chan readResult, 1)
	go func() {
		resp, state := routeMapAssociationsRead(ctx, t, client, map[string]tftypes.Value{
			"ecr_id": tftypes.NewValue(tftypes.String, "ecr-cancelled"),
		})
		done <- readResult{resp: resp, state: state}
	}()

	select {
	case result := <-done:
		close(releaseResponse)
		assert.True(t, result.resp.Diagnostics.HasError())
		assert.Nil(t, result.state)
		foundCancellation := false
		for _, diagnostic := range result.resp.Diagnostics.Errors() {
			if strings.Contains(diagnostic.Detail(), context.Canceled.Error()) {
				foundCancellation = true
			}
		}
		assert.True(t, foundCancellation, "diagnostics: %+v", result.resp.Diagnostics)
		assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
	case <-time.After(2 * time.Second):
		close(releaseResponse)
		t.Fatal("data source Read did not cancel its in-flight RPC")
	}
}

// TestAccAliCloudExpressConnectRouterRouteMapAssociations_basic reads the data
// source against a real association. EcrId is the required server-side filter,
// and the exported attributes must match the resource that created them.
func TestAccAliCloudExpressConnectRouterRouteMapAssociations_basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests require TF_ACC; the route map fixture needs the test account credentials")
	}
	t.Setenv("ALICLOUD_REGION", "cn-hangzhou")
	routeMapId := routeMapFixture(t)
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	name := fmt.Sprintf("tf-testAcc%sexpressconnectrouterroutemapassociations%d", region, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckRouteMapAssociationDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRouteMapAssociationsQuery(name, routeMapId, []string{"cn-hangzhou"}, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.#", "1"),
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.id", routeMapAssociationResourceId, "id"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.ecr_id", routeMapAssociationResourceId, "ecr_id"),
					resource.TestCheckResourceAttrPair(routeMapAssociationsDataSourceId, "associations.0.association_id", routeMapAssociationResourceId, "association_id"),
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.0.route_map_id", routeMapId),
					resource.TestCheckResourceAttr(routeMapAssociationsDataSourceId, "associations.0.region_id_list.#", "1"),
					resource.TestCheckTypeSetElemAttr(routeMapAssociationsDataSourceId, "associations.0.region_id_list.*", "cn-hangzhou"),
				),
			},
		},
	})
}
