package threatdetection

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	frameworktimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitThreatDetectionProductModelFromObjectClearsOmittedMembers(t *testing.T) {
	prior := threatDetectionProductResourceModel{
		ProductAlias:               types.StringValue("old-alias"),
		VendorId:                   types.StringValue("old-vendor"),
		ActiveTime:                 types.Int64Value(1000),
		CreateTime:                 types.Int64Value(1000),
		UpdateTime:                 types.Int64Value(1000),
		ProductType:                types.StringValue("custom"),
		AllowAddDataIngestion:      types.BoolValue(false),
		TotalDataIngestionCount:    types.Int64Value(2),
		EnabledDataIngestionCount:  types.Int64Value(1),
		AbnormalDataIngestionCount: types.Int64Value(0),
	}
	object := map[string]interface{}{
		"ProductId":   "product-1",
		"ProductType": "custom",
		"CreateTime":  float64(2000),
	}
	model := threatDetectionProductModelFromObject(object, &prior)
	if !model.ActiveTime.IsNull() {
		t.Fatalf("omitted ActiveTime = %v, want null", model.ActiveTime)
	}
	if !model.ProductAlias.IsNull() || !model.VendorId.IsNull() {
		t.Fatalf("omitted string members = (%v, %v), want null", model.ProductAlias, model.VendorId)
	}
	if !model.AllowAddDataIngestion.IsNull() || !model.UpdateTime.IsNull() {
		t.Fatalf("omitted members = (%v, %v), want null", model.AllowAddDataIngestion, model.UpdateTime)
	}
	if model.CreateTime.ValueInt64() != 2000 || model.ProductType.ValueString() != "custom" {
		t.Fatalf("present members = (%v, %v), want (2000, custom)", model.CreateTime, model.ProductType)
	}
}

func TestUnitThreatDetectionProductLangDefaults(t *testing.T) {
	if got := threatDetectionProductLang(types.StringNull()); got != "zh" {
		t.Fatalf("lang(null) = %q, want zh", got)
	}
	if got := threatDetectionProductLang(types.StringUnknown()); got != "zh" {
		t.Fatalf("lang(unknown) = %q, want zh", got)
	}
	if got := threatDetectionProductLang(types.StringValue("en")); got != "en" {
		t.Fatalf("lang(en) = %q, want en", got)
	}
}

func validateResourceStringAttribute(t *testing.T, validators []validator.String, value string) bool {
	t.Helper()
	var validationResp validator.StringResponse
	request := validator.StringRequest{
		Path:           path.Root("value"),
		PathExpression: path.MatchRoot("value"),
		ConfigValue:    types.StringValue(value),
	}
	for _, attributeValidator := range validators {
		attributeValidator.ValidateString(context.Background(), request, &validationResp)
	}
	return validationResp.Diagnostics.HasError()
}

func TestUnitThreatDetectionProductResourceSchemaValidators(t *testing.T) {
	r := &threatDetectionProductResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building resource schema: %v", schemaResp.Diagnostics)
	}
	langAttribute := schemaResp.Schema.Attributes["lang"].(resourceschema.StringAttribute)
	for _, tc := range []struct {
		value   string
		wantErr bool
	}{
		{value: "zh"},
		{value: "en"},
		{value: "", wantErr: true},
		{value: " en ", wantErr: true},
		{value: "fr", wantErr: true},
	} {
		if got := validateResourceStringAttribute(t, langAttribute.Validators, tc.value); got != tc.wantErr {
			t.Fatalf("resource lang %q diagnostics.HasError() = %t, want %t", tc.value, got, tc.wantErr)
		}
	}
	for _, name := range []string{"product_name", "vendor_name"} {
		attribute := schemaResp.Schema.Attributes[name].(resourceschema.StringAttribute)
		for _, tc := range []struct {
			value   string
			wantErr bool
		}{
			{value: "value"},
			{value: "my product"},
			{value: "", wantErr: true},
			{value: "   ", wantErr: true},
			{value: " value", wantErr: true},
			{value: "value ", wantErr: true},
			{value: "\u0085value", wantErr: true},
			{value: "value\u0085", wantErr: true},
		} {
			if got := validateResourceStringAttribute(t, attribute.Validators, tc.value); got != tc.wantErr {
				t.Fatalf("resource %s %q diagnostics.HasError() = %t, want %t", name, tc.value, got, tc.wantErr)
			}
		}
	}
}

func TestUnitThreatDetectionProductNameFromObjectPrecedence(t *testing.T) {
	both := map[string]interface{}{"ProductName": "  product-name ", "ProductAlias": "alias-name"}
	if got := threatDetectionProductNameFromObject(both); got != "product-name" {
		t.Fatalf("NameFromObject(both) = %q, want product-name", got)
	}
	aliasOnly := map[string]interface{}{"ProductAlias": " alias-name "}
	if got := threatDetectionProductNameFromObject(aliasOnly); got != "alias-name" {
		t.Fatalf("NameFromObject(alias only) = %q, want alias-name", got)
	}
	if got := threatDetectionProductNameFromObject(map[string]interface{}{}); got != "" {
		t.Fatalf("NameFromObject(empty) = %q, want empty", got)
	}
}

func TestUnitThreatDetectionProductStateAwaitingVisibility(t *testing.T) {
	partial := threatDetectionProductResourceModel{
		Id:           types.StringValue("product-1"),
		ProductId:    types.StringValue("product-1"),
		ProductName:  types.StringValue("name"),
		VendorName:   types.StringValue("vendor"),
		ProductType:  types.StringNull(),
		ProductAlias: types.StringNull(),
		VendorId:     types.StringNull(),
		CreateTime:   types.Int64Null(),
		UpdateTime:   types.Int64Null(),
		ActiveTime:   types.Int64Null(),
	}
	if !threatDetectionProductStateAwaitingVisibility(&partial) {
		t.Fatal("partial state after a create warning should await visibility")
	}
	observed := partial
	observed.ProductType = types.StringValue("custom")
	if threatDetectionProductStateAwaitingVisibility(&observed) {
		t.Fatal("observed state should not await visibility")
	}
	noId := partial
	noId.Id = types.StringNull()
	noId.ProductId = types.StringNull()
	if threatDetectionProductStateAwaitingVisibility(&noId) {
		t.Fatal("state without an identity should not await visibility")
	}
}

func importTestResource(t *testing.T, handler http.HandlerFunc) (*threatDetectionProductResource, resourceschema.Schema, func()) {
	t.Helper()
	server := httptest.NewServer(handler)
	previous := threatDetectionProductEndpoint
	threatDetectionProductEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
	r := &threatDetectionProductResource{}
	confResp := &fwresource.ConfigureResponse{}
	r.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: newThreatDetectionProductWireClient(t)}, confResp)
	if confResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", confResp.Diagnostics)
	}
	schemaResp := &fwresource.SchemaResponse{}
	r.Schema(context.Background(), fwresource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics)
	}
	return r, schemaResp.Schema, func() {
		threatDetectionProductEndpoint = previous
		server.Close()
	}
}

func TestUnitThreatDetectionProductImportStateValidation(t *testing.T) {
	for _, tc := range []struct {
		name        string
		id          string
		body        string
		wantErr     bool
		wantVendor  string
		wantNoWrite bool
	}{
		{
			name: "custom accepted and observed",
			id:   "p-custom",
			body: `{"Products":[{"ProductId":"p-custom","ProductType":"custom","ProductName":"p-custom","VendorName":"vendor-1","VendorId":"vd-1","CreateTime":1000,"UpdateTime":1000}]}`,
		},
		{
			name:        "preset rejected without writing identity",
			id:          "p-preset",
			body:        `{"Products":[{"ProductId":"p-preset","ProductType":"preset","ProductName":"p-preset"}]}`,
			wantErr:     true,
			wantNoWrite: true,
		},
		{
			name:    "missing product rejected",
			id:      "p-missing",
			body:    `{"Products":[]}`,
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, schema, cleanup := importTestResource(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			})
			t.Cleanup(cleanup)
			objectType := schema.Type().TerraformType(context.Background()).(tftypes.Object)
			resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}}
			r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: tc.id}, resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("ImportState error = %v, wantErr=%t", resp.Diagnostics, tc.wantErr)
			}
			if tc.wantErr {
				if !resp.State.Raw.IsNull() {
					t.Fatalf("rejected import wrote state: %v", resp.State.Raw)
				}
				return
			}
			var model threatDetectionProductResourceModel
			if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
				t.Fatalf("state get: %v", diags)
			}
			if model.Id.ValueString() != tc.id || model.ProductId.ValueString() != tc.id {
				t.Fatalf("imported identity = (%q, %q), want %q", model.Id.ValueString(), model.ProductId.ValueString(), tc.id)
			}
			if model.ProductType.ValueString() != "custom" {
				t.Fatalf("imported product_type = %q, want custom", model.ProductType.ValueString())
			}
			if model.VendorName.ValueString() != "vendor-1" {
				t.Fatalf("imported vendor_name = %q, want vendor-1", model.VendorName.ValueString())
			}
		})
	}
}

func TestUnitThreatDetectionProductReadAfterImportDelete(t *testing.T) {
	exists := true
	r, schema, cleanup := importTestResource(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if exists {
			_, _ = w.Write([]byte(`{"Products":[{"ProductId":"p-custom","ProductType":"custom","ProductName":"p-custom","VendorName":"vendor-1"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"Products":[]}`))
	})
	t.Cleanup(cleanup)
	objectType := schema.Type().TerraformType(context.Background()).(tftypes.Object)
	importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}}
	r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "p-custom"}, importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import custom: %v", importResp.Diagnostics)
	}
	exists = false
	readResp := &fwresource.ReadResponse{State: importResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read after delete: %v", readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatalf("deleted import kept ghost state: %v", readResp.State.Raw)
	}
}

func TestUnitThreatDetectionProductReadObservesNameVendorDrift(t *testing.T) {
	name := "remote-name-before"
	vendor := "remote-vendor-before"
	r, schema, cleanup := importTestResource(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"Products":[{"ProductId":"p-custom","ProductType":"custom","ProductName":%q,"VendorName":%q}]}`, name, vendor)
	})
	t.Cleanup(cleanup)
	objectType := schema.Type().TerraformType(context.Background()).(tftypes.Object)
	importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}}
	r.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "p-custom"}, importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import custom: %v", importResp.Diagnostics)
	}
	name = "remote-name-after"
	vendor = "remote-vendor-after"
	readResp := &fwresource.ReadResponse{State: importResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read drift: %v", readResp.Diagnostics)
	}
	var got threatDetectionProductResourceModel
	if diags := readResp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("read result state: %v", diags)
	}
	if got.ProductName.ValueString() != name || got.VendorName.ValueString() != vendor {
		t.Fatalf("observed state name=%q vendor=%q, want %q/%q", got.ProductName.ValueString(), got.VendorName.ValueString(), name, vendor)
	}
}

func TestUnitThreatDetectionProductReadKeepsCreatePartialState(t *testing.T) {
	r, schema, cleanup := importTestResource(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Products":[]}`))
	})
	t.Cleanup(cleanup)
	partial := threatDetectionProductResourceModel{
		Timeouts: frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"read":   types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
		Id:           types.StringValue("p-created"),
		ProductId:    types.StringValue("p-created"),
		ProductName:  types.StringValue("created-name"),
		VendorName:   types.StringValue("vendor-1"),
		ProductType:  types.StringNull(),
		ProductAlias: types.StringNull(),
		VendorId:     types.StringNull(),
		CreateTime:   types.Int64Null(),
		UpdateTime:   types.Int64Null(),
		ActiveTime:   types.Int64Null(),
	}
	objectType := schema.Type().TerraformType(context.Background()).(tftypes.Object)
	state := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}
	if diags := state.Set(context.Background(), &partial); diags.HasError() {
		t.Fatalf("seed partial state: %v", diags)
	}
	readResp := &fwresource.ReadResponse{State: state}
	r.Read(context.Background(), fwresource.ReadRequest{State: state}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read partial create state: %v", readResp.Diagnostics)
	}
	if readResp.State.Raw.IsNull() {
		t.Fatal("create-partial state was removed although the product was never observed")
	}
}

func TestUnitThreatDetectionProductUpdatePriorUnknownBaseline(t *testing.T) {
	for _, tc := range []struct {
		name              string
		postTime          int64
		nameAlreadyTarget bool
		wantErr           bool
		wantStateTime     int64
	}{
		{name: "old object with old time does not converge", postTime: 1000, wantErr: true, wantStateTime: 0},
		{name: "time advancing from the pre-update baseline converges", postTime: 2000, wantStateTime: 2000},
		{name: "target name with omitted changed vendor still needs time evidence", postTime: 1000, nameAlreadyTarget: true, wantErr: true},
		{name: "target name and changed vendor converge after time advances", postTime: 2000, nameAlreadyTarget: true, wantStateTime: 2000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			updateCalls := 0
			listCalls := 0
			r, schema, cleanup := importTestResource(t, func(w http.ResponseWriter, req *http.Request) {
				_ = req.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				if req.Form.Get("Action") == "UpdateProduct" {
					updateCalls++
					_, _ = w.Write([]byte(`{"RequestId":"update-request"}`))
					return
				}
				listCalls++
				updateTime := int64(1000)
				if updateCalls > 0 {
					updateTime = tc.postTime
				}
				name := "same-name"
				if tc.nameAlreadyTarget {
					name = "new-name"
				}
				_, _ = fmt.Fprintf(w, `{"Products":[{"ProductId":"p-custom","ProductType":"custom","ProductName":%q,"UpdateTime":%d}]}`, name, updateTime)
			})
			t.Cleanup(cleanup)
			nullTimeouts := frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
				"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
			})}
			stateModel := threatDetectionProductResourceModel{
				Timeouts: nullTimeouts, Id: types.StringValue("p-custom"), ProductId: types.StringValue("p-custom"),
				ProductName: types.StringValue("same-name"), VendorName: types.StringValue("old-vendor"),
				ProductType: types.StringValue("custom"), UpdateTime: types.Int64Null(), Lang: types.StringValue("zh"),
			}
			planModel := stateModel
			planModel.VendorName = types.StringValue("new-vendor")
			if tc.nameAlreadyTarget {
				planModel.ProductName = types.StringValue("new-name")
			}
			planModel.Timeouts = frameworktimeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{
				"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
			}, map[string]attr.Value{
				"create": types.StringNull(), "read": types.StringNull(), "update": types.StringValue("100ms"), "delete": types.StringNull(),
			})}
			objectType := schema.Type().TerraformType(context.Background()).(tftypes.Object)
			state := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}
			plan := tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}
			if diags := state.Set(context.Background(), &stateModel); diags.HasError() {
				t.Fatalf("seed state: %v", diags)
			}
			if diags := plan.Set(context.Background(), &planModel); diags.HasError() {
				t.Fatalf("seed plan: %v", diags)
			}
			resp := &fwresource.UpdateResponse{State: state}
			r.Update(context.Background(), fwresource.UpdateRequest{Plan: plan, State: state}, resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("Update error = %v, wantErr=%t", resp.Diagnostics, tc.wantErr)
			}
			if updateCalls != 1 || listCalls < 2 {
				t.Fatalf("UpdateProduct calls=%d, ListProducts calls=%d; want 1 and at least 2", updateCalls, listCalls)
			}
			var got threatDetectionProductResourceModel
			if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
				t.Fatalf("read result state: %v", diags)
			}
			if tc.wantErr {
				if !strings.Contains(resp.Diagnostics[0].Detail(), "previous state is kept") || got.VendorName.ValueString() != "old-vendor" {
					t.Fatalf("stale update did not preserve old state: diagnostics=%v state=%v", resp.Diagnostics, got)
				}
				return
			}
			if got.UpdateTime.ValueInt64() != tc.wantStateTime || got.VendorName.ValueString() != "new-vendor" {
				t.Fatalf("converged state update_time=%d vendor=%q", got.UpdateTime.ValueInt64(), got.VendorName.ValueString())
			}
		})
	}
}

func TestUnitThreatDetectionProductUpdateSkipsWriteForLangOnly(t *testing.T) {
	updateCalls := 0
	listCalls := 0
	r, schema, cleanup := importTestResource(t, func(w http.ResponseWriter, req *http.Request) {
		_ = req.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if req.Form.Get("Action") == "UpdateProduct" {
			updateCalls++
			_, _ = w.Write([]byte(`{"RequestId":"unexpected-update"}`))
			return
		}
		listCalls++
		_, _ = w.Write([]byte(`{"Products":[{"ProductId":"p-custom","ProductType":"custom","ProductName":"out-of-band-name","VendorName":"out-of-band-vendor","UpdateTime":2000}]}`))
	})
	t.Cleanup(cleanup)
	nullTimeouts := frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
	})}
	stateModel := threatDetectionProductResourceModel{
		Timeouts: nullTimeouts, Id: types.StringValue("p-custom"), ProductId: types.StringValue("p-custom"),
		ProductName: types.StringValue("configured-name"), VendorName: types.StringValue("configured-vendor"),
		ProductType: types.StringValue("custom"), UpdateTime: types.Int64Value(1000), Lang: types.StringValue("zh"),
	}
	planModel := stateModel
	planModel.Lang = types.StringValue("en")
	objectType := schema.Type().TerraformType(context.Background()).(tftypes.Object)
	state := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}
	plan := tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}
	if diags := state.Set(context.Background(), &stateModel); diags.HasError() {
		t.Fatalf("seed state: %v", diags)
	}
	if diags := plan.Set(context.Background(), &planModel); diags.HasError() {
		t.Fatalf("seed plan: %v", diags)
	}
	resp := &fwresource.UpdateResponse{State: state}
	r.Update(context.Background(), fwresource.UpdateRequest{Plan: plan, State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("lang-only Update: %v", resp.Diagnostics)
	}
	if updateCalls != 0 || listCalls == 0 {
		t.Fatalf("UpdateProduct calls=%d, ListProducts calls=%d; want 0 and at least 1", updateCalls, listCalls)
	}
	var got threatDetectionProductResourceModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("read result state: %v", diags)
	}
	if got.Lang.ValueString() != "en" || got.ProductName.ValueString() != "configured-name" || got.VendorName.ValueString() != "configured-vendor" || got.UpdateTime.ValueInt64() != 2000 {
		t.Fatalf("lang-only result state = %#v", got)
	}
}

func TestUnitThreatDetectionProductUpdateSendsOnlyChangedFields(t *testing.T) {
	for _, tc := range []struct {
		name          string
		nameChanged   bool
		vendorChanged bool
		remoteName    string
		remoteVendor  string
	}{
		{name: "name only", nameChanged: true},
		{name: "vendor only", vendorChanged: true},
		{name: "name and vendor", nameChanged: true, vendorChanged: true},
		{name: "name only ignores unchanged remote vendor", nameChanged: true, remoteVendor: "out-of-band-vendor"},
		{name: "vendor only ignores unchanged remote name", vendorChanged: true, remoteName: "out-of-band-name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			updateCalls := 0
			gotName := false
			gotVendor := false
			r, schema, cleanup := importTestResource(t, func(w http.ResponseWriter, req *http.Request) {
				_ = req.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				if req.Form.Get("Action") == "UpdateProduct" {
					updateCalls++
					_, gotName = req.Form["ProductName"]
					_, gotVendor = req.Form["VendorName"]
					_, _ = w.Write([]byte(`{"RequestId":"update-request"}`))
					return
				}
				name := "old-name"
				vendor := "old-vendor"
				if tc.nameChanged {
					name = "new-name"
				}
				if tc.vendorChanged {
					vendor = "new-vendor"
				}
				if tc.remoteName != "" {
					name = tc.remoteName
				}
				if tc.remoteVendor != "" {
					vendor = tc.remoteVendor
				}
				_, _ = fmt.Fprintf(w, `{"Products":[{"ProductId":"p-custom","ProductType":"custom","ProductName":%q,"VendorName":%q,"UpdateTime":2000}]}`, name, vendor)
			})
			t.Cleanup(cleanup)
			nullTimeouts := frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
				"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
			})}
			stateModel := threatDetectionProductResourceModel{
				Timeouts: nullTimeouts, Id: types.StringValue("p-custom"), ProductId: types.StringValue("p-custom"),
				ProductName: types.StringValue("old-name"), VendorName: types.StringValue("old-vendor"),
				ProductType: types.StringValue("custom"), UpdateTime: types.Int64Value(1000), Lang: types.StringValue("zh"),
			}
			planModel := stateModel
			if tc.nameChanged {
				planModel.ProductName = types.StringValue("new-name")
			}
			if tc.vendorChanged {
				planModel.VendorName = types.StringValue("new-vendor")
			}
			objectType := schema.Type().TerraformType(context.Background()).(tftypes.Object)
			state := tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}
			plan := tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}
			if diags := state.Set(context.Background(), &stateModel); diags.HasError() {
				t.Fatalf("seed state: %v", diags)
			}
			if diags := plan.Set(context.Background(), &planModel); diags.HasError() {
				t.Fatalf("seed plan: %v", diags)
			}
			resp := &fwresource.UpdateResponse{State: state}
			r.Update(context.Background(), fwresource.UpdateRequest{Plan: plan, State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Update: %v", resp.Diagnostics)
			}
			if updateCalls != 1 || gotName != tc.nameChanged || gotVendor != tc.vendorChanged {
				t.Fatalf("UpdateProduct calls=%d ProductName present=%t VendorName present=%t", updateCalls, gotName, gotVendor)
			}
			var got threatDetectionProductResourceModel
			if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
				t.Fatalf("read result state: %v", diags)
			}
			if got.ProductName.ValueString() != planModel.ProductName.ValueString() || got.VendorName.ValueString() != planModel.VendorName.ValueString() {
				t.Fatalf("Update replaced planned Required values: name=%q vendor=%q", got.ProductName.ValueString(), got.VendorName.ValueString())
			}
		})
	}
}

func TestUnitThreatDetectionProductCreateNeverAdoptsByListing(t *testing.T) {
	for _, tc := range []struct {
		name       string
		statusCode int
		response   string
	}{
		{name: "unknown outcome with concurrent matching product", statusCode: http.StatusInternalServerError, response: `{"Code":"InternalError","Message":"outcome unknown","RequestId":"create-request"}`},
		{name: "decodable request timeout is an unknown outcome", statusCode: http.StatusRequestTimeout, response: `{"Code":"RequestTimeout","Message":"outcome unknown","RequestId":"create-request"}`},
		{name: "success without product ID with matching product", statusCode: http.StatusOK, response: `{"RequestId":"create-request"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actions := []string{}
			r, schema, cleanup := importTestResource(t, func(w http.ResponseWriter, req *http.Request) {
				_ = req.ParseForm()
				action := req.Form.Get("Action")
				actions = append(actions, action)
				w.Header().Set("Content-Type", "application/json")
				if action == "ListProducts" {
					_, _ = w.Write([]byte(`{"Products":[{"ProductId":"p-concurrent","ProductType":"custom","ProductName":"same-name","VendorName":"vendor-1"}]}`))
					return
				}
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.response))
			})
			t.Cleanup(cleanup)
			planModel := threatDetectionProductResourceModel{
				Timeouts: frameworktimeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{
					"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
				}, map[string]attr.Value{
					"create": types.StringValue("100ms"), "read": types.StringNull(), "update": types.StringNull(), "delete": types.StringNull(),
				})},
				ProductName: types.StringValue("same-name"), VendorName: types.StringValue("vendor-1"), Lang: types.StringValue("zh"),
			}
			objectType := schema.Type().TerraformType(context.Background()).(tftypes.Object)
			plan := tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}
			if diags := plan.Set(context.Background(), &planModel); diags.HasError() {
				t.Fatalf("seed plan: %v", diags)
			}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Detail(), "No product was adopted") {
				t.Fatalf("Create diagnostics = %v, want explicit no-adoption error", resp.Diagnostics)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("Create wrote an unowned product into state: %v", resp.State.Raw)
			}
			for _, action := range actions {
				if action == "ListProducts" || action == "DeleteProduct" {
					t.Fatalf("Create attempted to adopt or delete by listing: actions=%v", actions)
				}
			}
		})
	}
}
