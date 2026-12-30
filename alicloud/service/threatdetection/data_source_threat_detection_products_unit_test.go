package threatdetection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitThreatDetectionProductFindMatchesFilters(t *testing.T) {
	idFilter := map[string]struct{}{"product-1": {}}
	object := map[string]interface{}{
		"ProductId":    "product-1",
		"ProductName":  "alibaba cloud",
		"ProductAlias": "sas",
		"ProductType":  "custom",
		"VendorId":     "vd-1",
	}
	if threatDetectionProductMatchesFilters(object, idFilter, "cloud sas", "", "") {
		t.Fatal("product_name filter matched across the ProductName and ProductAlias boundary")
	}
	if !threatDetectionProductMatchesFilters(object, idFilter, "CLOUD", "", "") {
		t.Fatal("product_name filter did not match ProductName case-insensitively")
	}
	if !threatDetectionProductMatchesFilters(object, idFilter, "SAS", "", "") {
		t.Fatal("product_name filter did not match ProductAlias case-insensitively")
	}
	if threatDetectionProductMatchesFilters(object, idFilter, "sas", "preset", "") {
		t.Fatal("product_type filter did not exclude a custom product")
	}
	if threatDetectionProductMatchesFilters(object, idFilter, "", "", "vd-2") {
		t.Fatal("vendor_id filter did not exclude a mismatching product")
	}
	if !threatDetectionProductMatchesFilters(object, idFilter, "", "custom", "vd-1") {
		t.Fatal("matching filters wrongly excluded the product")
	}
}

func validateDataSourceStringAttribute(t *testing.T, validators []validator.String, value string) bool {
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

func TestUnitThreatDetectionProductsDataSourceSchemaValidators(t *testing.T) {
	d := &threatDetectionProductsDataSource{}
	var schemaResp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building data source schema: %v", schemaResp.Diagnostics)
	}
	langAttribute := schemaResp.Schema.Attributes["lang"].(datasourceschema.StringAttribute)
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
		if got := validateDataSourceStringAttribute(t, langAttribute.Validators, tc.value); got != tc.wantErr {
			t.Fatalf("data source lang %q diagnostics.HasError() = %t, want %t", tc.value, got, tc.wantErr)
		}
	}
	typeAttribute := schemaResp.Schema.Attributes["product_type"].(datasourceschema.StringAttribute)
	for _, tc := range []struct {
		value   string
		wantErr bool
	}{
		{value: "custom"},
		{value: "preset"},
		{value: "other", wantErr: true},
	} {
		if got := validateDataSourceStringAttribute(t, typeAttribute.Validators, tc.value); got != tc.wantErr {
			t.Fatalf("data source product_type %q diagnostics.HasError() = %t, want %t", tc.value, got, tc.wantErr)
		}
	}
}

func TestUnitThreatDetectionProductsDataSourceLangAndProductIdsOnWire(t *testing.T) {
	for _, tc := range []struct {
		name          string
		ids           []string
		idsConfigured bool
		wantIDs       []string
		wantRequests  int
	}{
		{name: "null product_ids lists all", wantIDs: []string{"p-custom", "p-other"}, wantRequests: 1},
		{name: "explicit empty product_ids returns none without listing", ids: []string{}, idsConfigured: true, wantIDs: []string{}, wantRequests: 0},
		{name: "nonempty product_ids selects only the target", ids: []string{"p-custom"}, idsConfigured: true, wantIDs: []string{"p-custom"}, wantRequests: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				_ = req.ParseForm()
				requests++
				if req.Form.Get("Action") != "ListProducts" || req.Form.Get("Lang") != "en" {
					t.Errorf("request Action=%q Lang=%q, want ListProducts and en", req.Form.Get("Action"), req.Form.Get("Lang"))
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"Products":[{"ProductId":"p-custom","ProductType":"custom","ProductName":"same-name"},{"ProductId":"p-other","ProductType":"custom","ProductName":"other-name"}]}`))
			}))
			previous := threatDetectionProductEndpoint
			threatDetectionProductEndpoint = func(*client.AliyunClient) string { return strings.TrimPrefix(server.URL, "http://") }
			t.Cleanup(func() {
				threatDetectionProductEndpoint = previous
				server.Close()
			})
			d := &threatDetectionProductsDataSource{}
			configureResp := &fwdatasource.ConfigureResponse{}
			d.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: newThreatDetectionProductWireClient(t)}, configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure data source: %v", configureResp.Diagnostics)
			}
			schemaResp := &fwdatasource.SchemaResponse{}
			d.Schema(context.Background(), fwdatasource.SchemaRequest{}, schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("schema: %v", schemaResp.Diagnostics)
			}
			objectType := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			productIds := tftypes.NewValue(objectType.AttributeTypes["product_ids"], nil)
			if tc.idsConfigured {
				elements := []tftypes.Value{}
				for _, id := range tc.ids {
					elements = append(elements, tftypes.NewValue(tftypes.String, id))
				}
				productIds = tftypes.NewValue(objectType.AttributeTypes["product_ids"], elements)
			}
			config := tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":           tftypes.NewValue(tftypes.String, nil),
				"ids":          tftypes.NewValue(objectType.AttributeTypes["ids"], nil),
				"product_ids":  productIds,
				"product_name": tftypes.NewValue(tftypes.String, nil),
				"product_type": tftypes.NewValue(tftypes.String, nil),
				"vendor_id":    tftypes.NewValue(tftypes.String, nil),
				"lang":         tftypes.NewValue(tftypes.String, "en"),
				"products":     tftypes.NewValue(objectType.AttributeTypes["products"], nil),
			})}
			resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
			d.Read(context.Background(), fwdatasource.ReadRequest{Config: config}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read: %v", resp.Diagnostics)
			}
			if requests != tc.wantRequests {
				t.Fatalf("ListProducts requests=%d, want %d", requests, tc.wantRequests)
			}
			var model threatDetectionProductsDataSourceModel
			if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
				t.Fatalf("state get: %v", diags)
			}
			if model.Lang.ValueString() != "en" || len(model.Ids.Elements()) != len(tc.wantIDs) {
				t.Fatalf("state lang=%q ids=%v, want en and %v", model.Lang.ValueString(), model.Ids.Elements(), tc.wantIDs)
			}
			for i, id := range tc.wantIDs {
				if got := model.Ids.Elements()[i].(types.String).ValueString(); got != id {
					t.Fatalf("ids[%d]=%q, want %q", i, got, id)
				}
			}
		})
	}
}
