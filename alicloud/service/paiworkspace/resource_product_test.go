package paiworkspace_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiworkspace"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudPaiWorkspaceProduct_createInvalid is the only remote acceptance
// entry for this resource: Schema validation rejects an unsupported product code
// before any API request, so the test never places a product order.
func TestAccAliCloudPaiWorkspaceProduct_createInvalid(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccPaiWorkspaceProductCreateInvalidConfig,
				ExpectError: regexp.MustCompile(`(?s)(must be one of.*tfacc_unsupported_share|tfacc_unsupported_share.*must be one of)`),
			},
		},
	})
}

const testAccPaiWorkspaceProductCreateInvalidConfig = `
resource "alicloud_pai_workspace_product" "default" {
  product_code = "tfacc_unsupported_share"
}
`

func TestUnitPaiWorkspaceProductCreateSendsOrder(t *testing.T) {
	var createBody map[string]interface{}
	listQuery := ""
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/productorders":
			if err := json.NewDecoder(r.Body).Decode(&createBody); err != nil {
				t.Errorf("decoding create body: %v", err)
			}
			return http.StatusOK, map[string]interface{}{
				"ProductIds": []interface{}{"PAI_share"},
				"OrderId":    "210292536260646",
			}
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/products":
			listQuery = r.URL.Query().Get("ProductCodes")
			return http.StatusOK, map[string]interface{}{
				"Products": []interface{}{map[string]interface{}{
					"ProductId":               "catalog-pai-id",
					"ProductCode":             "PAI_share",
					"IsPurchased":             true,
					"HasPermissionToPurchase": true,
					"PurchaseUrl":             "https://common-buy.aliyun.com/?commodityCode=pai",
				}},
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)

	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	element := tftypes.NewValue(elementType, map[string]tftypes.Value{
		"code":  tftypes.NewValue(tftypes.String, "region"),
		"name":  tftypes.NewValue(tftypes.String, "地域"),
		"value": tftypes.NewValue(tftypes.String, "cn-hangzhou"),
	})
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"charge_type":         tftypes.NewValue(tftypes.String, "POSTPAY"),
		"order_type":          tftypes.NewValue(tftypes.String, "BUY"),
		"pricing_cycle":       tftypes.NewValue(tftypes.String, "Hour"),
		"duration":            tftypes.NewValue(tftypes.Number, 1),
		"auto_pay":            tftypes.NewValue(tftypes.Bool, true),
		"auto_renew":          tftypes.NewValue(tftypes.Bool, false),
		"instance_properties": tftypes.NewValue(listType, []tftypes.Value{element}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	product, ok := productUnitFirstProduct(createBody)
	if !ok {
		t.Fatalf("create body has no Products[0]: %v", createBody)
	}
	if got := product["ProductCode"]; got != "PAI_share" {
		t.Fatalf("ProductCode = %v, want PAI_share", got)
	}
	if got := product["ChargeType"]; got != "POSTPAY" {
		t.Fatalf("ChargeType = %v, want POSTPAY", got)
	}
	if got := product["OrderType"]; got != "BUY" {
		t.Fatalf("OrderType = %v, want BUY", got)
	}
	if got := product["PricingCycle"]; got != "Hour" {
		t.Fatalf("PricingCycle = %v, want Hour", got)
	}
	if got := product["Duration"]; got != float64(1) {
		t.Fatalf("Duration = %v, want 1", got)
	}
	if got := product["AutoRenew"]; got != false {
		t.Fatalf("AutoRenew = %v, want false", got)
	}
	if got := createBody["AutoPay"]; got != true {
		t.Fatalf("AutoPay = %v, want the configured true", got)
	}
	properties, ok := product["InstanceProperties"].([]interface{})
	if !ok || len(properties) != 1 {
		t.Fatalf("InstanceProperties = %v, want one element", product["InstanceProperties"])
	}
	property, _ := properties[0].(map[string]interface{})
	if property["Code"] != "region" || property["Name"] != "地域" || property["Value"] != "cn-hangzhou" {
		t.Fatalf("InstanceProperties[0] = %v, want region/地域/cn-hangzhou", property)
	}
	if listQuery != "PAI_share" {
		t.Fatalf("ListProducts ProductCodes = %q, want PAI_share", listQuery)
	}
	if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
		t.Fatalf("id = %q, want the ProductIds[0]", got)
	}
	if got := productUnitStateString(t, resp.State, "product_id"); got != "catalog-pai-id" {
		t.Fatalf("product_id = %q, want the ListProducts ProductId", got)
	}
	if got := productUnitStateString(t, resp.State, "region_id"); got != "cn-hangzhou" {
		t.Fatalf("region_id = %q, want the injected client region", got)
	}
	if got := productUnitStateString(t, resp.State, "purchase_url"); got != "https://common-buy.aliyun.com/?commodityCode=pai" {
		t.Fatalf("purchase_url = %q, want the catalog value", got)
	}
	if got := productUnitStateBool(t, resp.State, "is_purchased"); !got {
		t.Fatalf("is_purchased = false, want the catalog value")
	}
}

// TestUnitPaiWorkspaceProductCreateAppliesEffectiveDefaults proves that the
// order arguments without a schema default still send POSTPAY, BUY and false,
// while the state stays null so an imported resource plans no change.
func TestUnitPaiWorkspaceProductCreateAppliesEffectiveDefaults(t *testing.T) {
	var createBody map[string]interface{}
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		switch r.URL.Path {
		case "/api/v1/productorders":
			if err := json.NewDecoder(r.Body).Decode(&createBody); err != nil {
				t.Errorf("decoding create body: %v", err)
			}
			return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
		case "/api/v1/products":
			return http.StatusOK, map[string]interface{}{
				"Products": []interface{}{map[string]interface{}{"ProductId": "PAI_share", "ProductCode": "PAI_share", "IsPurchased": true}},
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	product, ok := productUnitFirstProduct(createBody)
	if !ok {
		t.Fatalf("create body has no Products[0]: %v", createBody)
	}
	if product["ChargeType"] != "POSTPAY" || product["OrderType"] != "BUY" {
		t.Fatalf("Products[0] = %v, want the effective POSTPAY/BUY defaults", product)
	}
	if product["AutoRenew"] != false || createBody["AutoPay"] != false {
		t.Fatalf("auto renewal/pay = %v/%v, want false/false", product["AutoRenew"], createBody["AutoPay"])
	}
	if _, ok := product["PricingCycle"]; ok {
		t.Fatalf("PricingCycle = %v, want the omitted argument absent", product["PricingCycle"])
	}
	if _, ok := product["Duration"]; ok {
		t.Fatalf("Duration = %v, want the omitted argument absent", product["Duration"])
	}
	for _, name := range []string{"charge_type", "order_type"} {
		if !productUnitStateStringIsNull(t, resp.State, name) {
			t.Fatalf("%s = %q in state, want null so the omitted value plans no change", name, productUnitStateString(t, resp.State, name))
		}
	}
	for _, name := range []string{"auto_pay", "auto_renew"} {
		if !productUnitStateBoolIsNull(t, resp.State, name) {
			t.Fatalf("%s in state is not null, want null so the omitted value plans no change", name)
		}
	}
}

type productOrderCombinationCase struct {
	name         string
	productCode  string
	pricingCycle string
	properties   [][2]string
	wantError    string
}

func productOrderCombinationCases() []productOrderCombinationCase {
	return []productOrderCombinationCase{
		{name: "validPAI", productCode: "PAI_share"},
		{name: "validDataWorks", productCode: "DataWorks_share", pricingCycle: "Month", properties: [][2]string{{"region", "cn-hangzhou"}}},
		{name: "validOSS", productCode: "OSS_share", pricingCycle: "Hour", properties: [][2]string{{"commodity_type", "standard"}, {"ord_time", "2026-12-22T00:00:00Z"}}},
		{name: "validMaxCompute", productCode: "MaxCompute_share", pricingCycle: "Hour", properties: [][2]string{{"region", "cn-hangzhou"}, {"ord_time", "2026-12-22T00:00:00Z"}}},
		{name: "dataWorksMissingRegion", productCode: "DataWorks_share", pricingCycle: "Month", wantError: "region"},
		{name: "dataWorksWrongCycle", productCode: "DataWorks_share", pricingCycle: "Hour", properties: [][2]string{{"region", "cn-hangzhou"}}, wantError: `supports only pricing_cycle="Month"`},
		{name: "ossMissingCommodityType", productCode: "OSS_share", pricingCycle: "Hour", properties: [][2]string{{"ord_time", "2026-12-22T00:00:00Z"}}, wantError: "commodity_type"},
		{name: "ossMissingOrdTime", productCode: "OSS_share", pricingCycle: "Hour", properties: [][2]string{{"commodity_type", "standard"}}, wantError: "ord_time"},
		{name: "ossWrongCycle", productCode: "OSS_share", pricingCycle: "Month", properties: [][2]string{{"commodity_type", "standard"}, {"ord_time", "2026-12-22T00:00:00Z"}}, wantError: `supports only pricing_cycle="Hour"`},
		{name: "maxComputeMissingRegion", productCode: "MaxCompute_share", pricingCycle: "Hour", properties: [][2]string{{"ord_time", "2026-12-22T00:00:00Z"}}, wantError: "region"},
		{name: "maxComputeMissingOrdTime", productCode: "MaxCompute_share", pricingCycle: "Hour", properties: [][2]string{{"region", "cn-hangzhou"}}, wantError: "ord_time"},
		{name: "maxComputeWrongCycle", productCode: "MaxCompute_share", pricingCycle: "Month", properties: [][2]string{{"region", "cn-hangzhou"}, {"ord_time", "2026-12-22T00:00:00Z"}}, wantError: `supports only pricing_cycle="Hour"`},
	}
}

func TestUnitPaiWorkspaceProductCreateValidatesProductOrderCombinations(t *testing.T) {
	for _, tc := range productOrderCombinationCases() {
		t.Run(tc.name, func(t *testing.T) {
			createCalls := 0
			listCalls := 0
			var createBody map[string]interface{}
			client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
				switch r.URL.Path {
				case "/api/v1/productorders":
					createCalls++
					if err := json.NewDecoder(r.Body).Decode(&createBody); err != nil {
						t.Errorf("decoding create body: %v", err)
					}
					return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{tc.productCode}}
				case "/api/v1/products":
					listCalls++
					return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
						"ProductId": tc.productCode, "ProductCode": tc.productCode, "IsPurchased": true,
					}}}
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					return http.StatusBadRequest, map[string]interface{}{}
				}
			})
			r := productUnitResource(t, client)
			resourceSchema, objectType := productUnitSchema(t, r)
			overrides := map[string]tftypes.Value{
				"product_code": tftypes.NewValue(tftypes.String, tc.productCode),
			}
			if tc.pricingCycle != "" {
				overrides["pricing_cycle"] = tftypes.NewValue(tftypes.String, tc.pricingCycle)
			}
			if len(tc.properties) > 0 {
				listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
				elementType := listType.ElementType.(tftypes.Object)
				elements := make([]tftypes.Value, 0, len(tc.properties))
				for _, property := range tc.properties {
					elements = append(elements, productUnitProperty(elementType, property[0], property[1]))
				}
				overrides["instance_properties"] = tftypes.NewValue(listType, elements)
			}
			planValue := productUnitValue(objectType, overrides)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

			diagnostics := fmt.Sprint(resp.Diagnostics)
			if tc.wantError != "" {
				if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, tc.wantError) {
					t.Fatalf("Create diagnostics = %v, want product-combination error containing %q", resp.Diagnostics, tc.wantError)
				}
				if createCalls != 0 || listCalls != 0 {
					t.Fatalf("invalid combination called CreateProductOrders/ListProducts %d/%d times, want zero", createCalls, listCalls)
				}
				if got := productUnitStateString(t, resp.State, "id"); got != "" {
					t.Fatalf("invalid combination wrote id %q", got)
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("valid combination returned diagnostics: %v", resp.Diagnostics)
			}
			if createCalls != 1 || listCalls != 1 {
				t.Fatalf("valid combination called CreateProductOrders/ListProducts %d/%d times, want one each", createCalls, listCalls)
			}
			product, ok := productUnitFirstProduct(createBody)
			if !ok || product["ProductCode"] != tc.productCode {
				t.Fatalf("Products[0] = %v, want product code %s", product, tc.productCode)
			}
			if tc.pricingCycle == "" {
				if _, exists := product["PricingCycle"]; exists {
					t.Fatalf("PricingCycle = %v, want omitted", product["PricingCycle"])
				}
			} else if product["PricingCycle"] != tc.pricingCycle {
				t.Fatalf("PricingCycle = %v, want %s", product["PricingCycle"], tc.pricingCycle)
			}
			wireProperties, hasProperties := product["InstanceProperties"].([]interface{})
			if len(tc.properties) == 0 {
				if hasProperties || len(wireProperties) != 0 {
					t.Fatalf("InstanceProperties = %v, want omitted", product["InstanceProperties"])
				}
				return
			}
			if !hasProperties || len(wireProperties) != len(tc.properties) {
				t.Fatalf("InstanceProperties = %v, want %d entries", product["InstanceProperties"], len(tc.properties))
			}
			for i, expected := range tc.properties {
				property, ok := wireProperties[i].(map[string]interface{})
				if !ok || property["Code"] != expected[0] || property["Value"] != expected[1] {
					t.Fatalf("InstanceProperties[%d] = %v, want %s=%s", i, wireProperties[i], expected[0], expected[1])
				}
			}
		})
	}
}

func TestUnitPaiWorkspaceProductCreateFailureReportsError(t *testing.T) {
	listCalls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		if r.URL.Path == "/api/v1/products" {
			listCalls++
		}
		return http.StatusBadRequest, map[string]interface{}{
			"Code":    "InvalidParameter",
			"Message": "product code is invalid",
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "tfacc_unsupported_share"),
		"charge_type":  tftypes.NewValue(tftypes.String, "POSTPAY"),
		"order_type":   tftypes.NewValue(tftypes.String, "BUY"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create returned no diagnostics for a rejected order")
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "CreateProductOrders") {
		t.Fatalf("Create diagnostics = %v, want the CreateProductOrders context", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "outcome is unknown") || !strings.Contains(fmt.Sprint(resp.Diagnostics), "terraform import") {
		t.Fatalf("Create diagnostics = %v, want unknown-outcome recovery guidance", resp.Diagnostics)
	}
	if listCalls != 0 {
		t.Fatalf("a rejected create called ListProducts %d times", listCalls)
	}
	if got := productUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("a rejected create admitted id %q", got)
	}
}

func TestUnitPaiWorkspaceProductCreateWithoutProductIdsRecoversProductCode(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		switch r.URL.Path {
		case "/api/v1/productorders":
			return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{}}
		case "/api/v1/products":
			if got := r.URL.Query().Get("ProductCodes"); got != "PAI_share" {
				t.Errorf("ListProducts ProductCodes = %q, want PAI_share", got)
			}
			return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
				"ProductId": "catalog-pai-id", "ProductCode": "PAI_share", "IsPurchased": true,
			}}}
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			return http.StatusBadRequest, map[string]interface{}{}
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
		"charge_type":  tftypes.NewValue(tftypes.String, "POSTPAY"),
		"order_type":   tftypes.NewValue(tftypes.String, "BUY"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create failed to recover the configured product code: %v", resp.Diagnostics)
	}
	if resp.Diagnostics.WarningsCount() == 0 || !strings.Contains(fmt.Sprint(resp.Diagnostics), "do not place another order") {
		t.Fatalf("Create diagnostics = %v, want recovered-identity guidance", resp.Diagnostics)
	}
	if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
		t.Fatalf("Create without ProductIds recovered id %q, want PAI_share", got)
	}
	if got := productUnitStateString(t, resp.State, "product_id"); got != "catalog-pai-id" {
		t.Fatalf("product_id = %q, want the verified catalog ProductId", got)
	}
}

func TestUnitPaiWorkspaceProductCreateWithoutProductIdsRequiresPurchaseConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name         string
		setPurchased bool
		wantNull     bool
	}{
		{name: "false", setPurchased: true},
		{name: "missing", wantNull: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			createCalls := 0
			listCalls := 0
			client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
				switch r.URL.Path {
				case "/api/v1/productorders":
					createCalls++
					return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{}}
				case "/api/v1/products":
					listCalls++
					object := map[string]interface{}{"ProductId": "catalog-pai-id", "ProductCode": "PAI_share"}
					if tc.setPurchased {
						object["IsPurchased"] = false
					}
					return http.StatusOK, map[string]interface{}{"Products": []interface{}{object}}
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
					return http.StatusBadRequest, map[string]interface{}{}
				}
			})
			r := productUnitResource(t, client)
			resourceSchema, objectType := productUnitSchema(t, r)
			planValue := productUnitValue(objectType, map[string]tftypes.Value{
				"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
			})
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

			diagnostics := fmt.Sprint(resp.Diagnostics)
			if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "did not confirm IsPurchased=true") {
				t.Fatalf("Create diagnostics = %v, want missing purchase confirmation", resp.Diagnostics)
			}
			for _, want := range []string{"tainted", "DestroyBeforeCreate", "terraform untaint"} {
				if !strings.Contains(diagnostics, want) {
					t.Fatalf("Create diagnostics = %v, want %q recovery guidance", resp.Diagnostics, want)
				}
			}
			if createCalls != 1 || listCalls != 1 {
				t.Fatalf("CreateProductOrders/ListProducts calls = %d/%d, want exactly one each", createCalls, listCalls)
			}
			if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
				t.Fatalf("recovered id = %q, want PAI_share", got)
			}
			if got := productUnitStateString(t, resp.State, "product_id"); got != "catalog-pai-id" {
				t.Fatalf("product_id = %q, want the recovered catalog identity", got)
			}
			if got := productUnitStateBoolIsNull(t, resp.State, "is_purchased"); got != tc.wantNull {
				t.Fatalf("is_purchased null = %t, want %t", got, tc.wantNull)
			}
		})
	}
}

func TestUnitPaiWorkspaceProductCreateRecoveredIdentityReadFailuresReturnError(t *testing.T) {
	for _, tc := range []struct {
		name       string
		listStatus int
		listBody   map[string]interface{}
	}{
		{name: "httpError", listStatus: http.StatusBadRequest, listBody: map[string]interface{}{"Code": "InvalidParameter", "Message": "catalog unavailable"}},
		{name: "noMatch", listStatus: http.StatusOK, listBody: map[string]interface{}{"Products": []interface{}{}}},
		{name: "malformedCatalog", listStatus: http.StatusOK, listBody: map[string]interface{}{"Products": "not-a-list"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			createCalls := 0
			listCalls := 0
			client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
				switch r.URL.Path {
				case "/api/v1/productorders":
					createCalls++
					return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{}}
				case "/api/v1/products":
					listCalls++
					return tc.listStatus, tc.listBody
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					return http.StatusBadRequest, map[string]interface{}{}
				}
			})
			r := productUnitResource(t, client)
			resourceSchema, objectType := productUnitSchema(t, r)
			planValue := productUnitValue(objectType, map[string]tftypes.Value{
				"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
			})
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

			diagnostics := fmt.Sprint(resp.Diagnostics)
			if !resp.Diagnostics.HasError() || !strings.Contains(diagnostics, "did not confirm IsPurchased=true") {
				t.Fatalf("Create diagnostics = %v, want unavailable purchase confirmation", resp.Diagnostics)
			}
			for _, want := range []string{"tainted", "DestroyBeforeCreate", "terraform untaint"} {
				if !strings.Contains(diagnostics, want) {
					t.Fatalf("Create diagnostics = %v, want %q recovery guidance", resp.Diagnostics, want)
				}
			}
			if createCalls != 1 || listCalls != 1 {
				t.Fatalf("CreateProductOrders/ListProducts calls = %d/%d, want exactly one each", createCalls, listCalls)
			}
			if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
				t.Fatalf("recovered id = %q, want PAI_share", got)
			}
			if !productUnitStateStringIsNull(t, resp.State, "product_id") || !productUnitStateBoolIsNull(t, resp.State, "is_purchased") {
				t.Fatalf("unconfirmed catalog state was not retained as known nulls: %s", resp.State.Raw.String())
			}
			attributes := map[string]tftypes.Value{}
			if err := resp.State.Raw.As(&attributes); err != nil {
				t.Fatalf("decoding recovered state: %v", err)
			}
			for name, value := range attributes {
				if !value.IsKnown() {
					t.Fatalf("recovered state attribute %s remains unknown", name)
				}
			}
		})
	}
}

func TestUnitPaiWorkspaceProductReadKeepsCreateOnlyArguments(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		if got := r.URL.Query().Get("ProductCodes"); got != "PAI_share" {
			t.Errorf("ListProducts ProductCodes = %q, want PAI_share", got)
		}
		return http.StatusOK, map[string]interface{}{
			"Products": []interface{}{map[string]interface{}{
				"ProductId":               "PAI_share",
				"ProductCode":             "PAI_share",
				"IsPurchased":             true,
				"HasPermissionToPurchase": false,
				"PurchaseUrl":             "https://common-buy.aliyun.com/?commodityCode=pai",
			}},
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	property := tftypes.NewValue(elementType, map[string]tftypes.Value{
		"code":  tftypes.NewValue(tftypes.String, "region"),
		"name":  tftypes.NewValue(tftypes.String, "地域"),
		"value": tftypes.NewValue(tftypes.String, "cn-hangzhou"),
	})
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_id":          tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"charge_type":         tftypes.NewValue(tftypes.String, "POSTPAY"),
		"order_type":          tftypes.NewValue(tftypes.String, "BUY"),
		"pricing_cycle":       tftypes.NewValue(tftypes.String, "Hour"),
		"duration":            tftypes.NewValue(tftypes.Number, 1),
		"auto_pay":            tftypes.NewValue(tftypes.Bool, true),
		"auto_renew":          tftypes.NewValue(tftypes.Bool, true),
		"instance_properties": tftypes.NewValue(listType, []tftypes.Value{property}),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
		t.Fatalf("id = %q, want PAI_share", got)
	}
	if got := productUnitStateBool(t, resp.State, "is_purchased"); !got {
		t.Fatalf("is_purchased = false, want the catalog value")
	}
	if got := productUnitStateBool(t, resp.State, "has_permission_to_purchase"); got {
		t.Fatalf("has_permission_to_purchase = true, want false")
	}
	if got := productUnitStateString(t, resp.State, "pricing_cycle"); got != "Hour" {
		t.Fatalf("pricing_cycle = %q, want the configured value kept", got)
	}
	if got := productUnitStateInt64(t, resp.State, "duration"); got != 1 {
		t.Fatalf("duration = %d, want the configured value kept", got)
	}
	for name, want := range map[string]string{"charge_type": "POSTPAY", "order_type": "BUY", "region_id": "cn-hangzhou"} {
		if got := productUnitStateString(t, resp.State, name); got != want {
			t.Fatalf("%s = %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{"auto_pay", "auto_renew"} {
		if !productUnitStateBool(t, resp.State, name) {
			t.Fatalf("%s = false, want the configured true preserved", name)
		}
	}
	var properties types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("instance_properties"), &properties); diags.HasError() {
		t.Fatalf("reading preserved instance_properties: %v", diags)
	}
	elements := properties.Elements()
	if len(elements) != 1 {
		t.Fatalf("preserved instance_properties has %d elements, want 1", len(elements))
	}
	attributes := elements[0].(types.Object).Attributes()
	if got := attributes["code"].(types.String).ValueString(); got != "region" {
		t.Fatalf("preserved instance property code = %q, want region", got)
	}
}

func TestUnitPaiWorkspaceProductReadRetainsMissingProduct(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"Products": []interface{}{map[string]interface{}{
				"ProductId":   "Other_share",
				"ProductCode": "Other_share",
			}},
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "Catalog absence does not prove") {
		t.Fatalf("Read diagnostics = %v, want retained-state guidance for catalog absence", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() || productUnitStateString(t, resp.State, "id") != "PAI_share" {
		t.Fatalf("Read discarded the irreversible order identity")
	}
}

func TestUnitPaiWorkspaceProductReadDoesNotBindDifferentProductCode(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		if got := r.URL.Query().Get("ProductCodes"); got != "PAI_share" {
			t.Errorf("ListProducts ProductCodes = %q, want PAI_share", got)
		}
		return http.StatusOK, map[string]interface{}{
			"Products": []interface{}{map[string]interface{}{
				"ProductId":   "catalog-pai-id",
				"ProductCode": "Other_share",
			}},
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "catalog-pai-id"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "Catalog absence does not prove") {
		t.Fatalf("Read diagnostics = %v, want retained-state guidance for a non-matching catalog", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() || productUnitStateString(t, resp.State, "id") != "catalog-pai-id" {
		t.Fatalf("Read changed the identity after a ProductCode mismatch")
	}
}

func TestUnitPaiWorkspaceProductImportReadRestoresProductCode(t *testing.T) {
	listCalled := false
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		listCalled = true
		if got := r.URL.Query().Get("ProductCodes"); got != "PAI_share" {
			t.Errorf("import read sent ProductCodes %q, want PAI_share", got)
		}
		return http.StatusOK, map[string]interface{}{
			"Products": []interface{}{map[string]interface{}{
				"ProductId":   "catalog-pai-id",
				"ProductCode": "PAI_share",
				"IsPurchased": true,
			}},
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	importer, ok := r.(fwresource.ResourceWithImportState)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
	}
	importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: productUnitValue(objectType, nil)}}
	importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: "PAI_share"}, importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState returned diagnostics: %v", importResp.Diagnostics)
	}
	if got := productUnitStateString(t, importResp.State, "id"); got != "PAI_share" {
		t.Fatalf("imported id = %q, want PAI_share", got)
	}

	readResp := &fwresource.ReadResponse{State: importResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("import Read returned diagnostics: %v", readResp.Diagnostics)
	}
	if !listCalled {
		t.Fatalf("import Read did not call ListProducts")
	}
	if got := productUnitStateString(t, readResp.State, "product_code"); got != "PAI_share" {
		t.Fatalf("imported product_code = %q, want the catalog value", got)
	}
	if got := productUnitStateString(t, readResp.State, "product_id"); got != "catalog-pai-id" {
		t.Fatalf("imported product_id = %q, want the catalog ProductId", got)
	}
	// The order arguments are not returned by ListProducts and carry no schema
	// default, so an imported resource keeps them null; a configuration that
	// omits them therefore plans no change instead of a replacement.
	for _, name := range []string{"charge_type", "order_type", "pricing_cycle"} {
		if !productUnitStateStringIsNull(t, readResp.State, name) {
			t.Fatalf("imported %s = %q, want null", name, productUnitStateString(t, readResp.State, name))
		}
	}
	for _, name := range []string{"auto_pay", "auto_renew"} {
		if !productUnitStateBoolIsNull(t, readResp.State, name) {
			t.Fatalf("imported %s is not null", name)
		}
	}
	if !productUnitStateInt64IsNull(t, readResp.State, "duration") {
		t.Fatalf("imported duration is not null")
	}
	var importedProperties types.List
	if diags := readResp.State.GetAttribute(context.Background(), path.Root("instance_properties"), &importedProperties); diags.HasError() {
		t.Fatalf("reading imported instance_properties: %v", diags)
	}
	if !importedProperties.IsNull() {
		t.Fatalf("imported instance_properties is not null")
	}
}

func TestUnitPaiWorkspaceProductModifyPlanReplacesChangedInstanceProperties(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		t.Errorf("ModifyPlan must not call the API")
		return http.StatusOK, map[string]interface{}{}
	})
	r := productUnitResource(t, client)
	modifier, ok := r.(fwresource.ResourceWithModifyPlan)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithModifyPlan", r)
	}
	resourceSchema, objectType := productUnitSchema(t, r)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)

	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": productUnitPropertyList(listType, elementType, "region", "cn-hangzhou"),
	})
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": productUnitPropertyList(listType, elementType, "region", "cn-shanghai"),
	})
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}

	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan returned diagnostics: %v", resp.Diagnostics)
	}
	if len(resp.RequiresReplace) != 1 || !resp.RequiresReplace[0].Equal(path.Root("instance_properties")) {
		t.Fatalf("RequiresReplace = %v, want the instance_properties path", resp.RequiresReplace)
	}
}

func TestUnitPaiWorkspaceProductModifyPlanKeepsUnchangedInstanceProperties(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		t.Errorf("ModifyPlan must not call the API")
		return http.StatusOK, map[string]interface{}{}
	})
	r := productUnitResource(t, client)
	modifier := r.(fwresource.ResourceWithModifyPlan)
	resourceSchema, objectType := productUnitSchema(t, r)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	properties := productUnitPropertyList(listType, elementType, "region", "cn-hangzhou")

	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": properties,
	})
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: stateValue}}

	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: stateValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan returned diagnostics: %v", resp.Diagnostics)
	}
	if len(resp.RequiresReplace) != 0 {
		t.Fatalf("RequiresReplace = %v, want none for an unchanged instance_properties", resp.RequiresReplace)
	}
}

func TestUnitPaiWorkspaceProductModifyPlanRejectsUnknownInstanceProperties(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		t.Errorf("ModifyPlan must not call the API")
		return http.StatusOK, map[string]interface{}{}
	})
	r := productUnitResource(t, client)
	modifier := r.(fwresource.ResourceWithModifyPlan)
	resourceSchema, objectType := productUnitSchema(t, r)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	stateProperties := productUnitPropertyList(listType, elementType, "region", "cn-hangzhou")
	nestedUnknown := tftypes.NewValue(listType, []tftypes.Value{
		tftypes.NewValue(elementType, map[string]tftypes.Value{
			"code":  tftypes.NewValue(tftypes.String, "region"),
			"name":  tftypes.NewValue(tftypes.String, nil),
			"value": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		}),
	})
	for name, planProperties := range map[string]tftypes.Value{
		"wholeList":   tftypes.NewValue(listType, tftypes.UnknownValue),
		"nestedValue": nestedUnknown,
	} {
		t.Run(name, func(t *testing.T) {
			stateValue := productUnitValue(objectType, map[string]tftypes.Value{
				"id":                  tftypes.NewValue(tftypes.String, "PAI_share"),
				"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
				"instance_properties": stateProperties,
			})
			planValue := productUnitValueWithAttribute(t, stateValue, "instance_properties", planProperties)
			resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}

			modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
			}, resp)

			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "must be known during planning") {
				t.Fatalf("ModifyPlan diagnostics = %v, want an explicit unknown-value planning error", resp.Diagnostics)
			}
			if len(resp.RequiresReplace) != 0 {
				t.Fatalf("unknown instance_properties forced replacement: %v", resp.RequiresReplace)
			}
		})
	}
}

func TestUnitPaiWorkspaceProductModifyPlanIgnoresInstancePropertyOrder(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		t.Errorf("ModifyPlan must not call the API")
		return http.StatusOK, map[string]interface{}{}
	})
	r := productUnitResource(t, client)
	modifier := r.(fwresource.ResourceWithModifyPlan)
	resourceSchema, objectType := productUnitSchema(t, r)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)

	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": tftypes.NewValue(listType, []tftypes.Value{
			productUnitProperty(elementType, "region", "cn-hangzhou"),
			productUnitProperty(elementType, "zone", "cn-hangzhou-a"),
		}),
	})
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": tftypes.NewValue(listType, []tftypes.Value{
			productUnitProperty(elementType, "zone", "cn-hangzhou-a"),
			productUnitProperty(elementType, "region", "cn-hangzhou"),
		}),
	})
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}

	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan returned diagnostics: %v", resp.Diagnostics)
	}
	if len(resp.RequiresReplace) != 0 {
		t.Fatalf("RequiresReplace = %v, want none for reordered instance properties", resp.RequiresReplace)
	}
	var planned types.List
	if diags := resp.Plan.GetAttribute(context.Background(), path.Root("instance_properties"), &planned); diags.HasError() {
		t.Fatalf("reading planned properties: %v", diags)
	}
	elements := planned.Elements()
	if len(elements) != 2 {
		t.Fatalf("planned instance_properties has %d elements, want 2", len(elements))
	}
	first := elements[0].(types.Object).Attributes()["code"].(types.String).ValueString()
	if first != "zone" {
		t.Fatalf("planned first code = %q, want the configured order starting with zone", first)
	}
}

func TestUnitPaiWorkspaceProductReadRejectsMissingProductsContainer(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Read admitted a response without the Products container")
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("Read removed state for an ambiguous response instead of failing")
	}
}

func TestUnitPaiWorkspaceProductReadRejectsMalformedProductEntries(t *testing.T) {
	for name, products := range map[string][]interface{}{
		"nullElement":          {nil},
		"nonObjectElement":     {"not-an-object"},
		"nonStringProductId":   {map[string]interface{}{"ProductId": float64(42), "ProductCode": "PAI_share"}},
		"nonStringProductCode": {map[string]interface{}{"ProductId": "PAI_share", "ProductCode": float64(42)}},
	} {
		t.Run(name, func(t *testing.T) {
			client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"Products": products}
			})
			r := productUnitResource(t, client)
			resourceSchema, objectType := productUnitSchema(t, r)
			stateValue := productUnitValue(objectType, map[string]tftypes.Value{
				"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
				"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("Read admitted malformed Products entries")
			}
			if resp.State.Raw.IsNull() {
				t.Fatalf("Read removed state for an ambiguous response instead of failing")
			}
			if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
				t.Fatalf("id = %q, want the original state retained", got)
			}
		})
	}
}

func TestUnitPaiWorkspaceProductReadAllowsEmptyCatalogProductID(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
			"ProductId":               "",
			"ProductCode":             "PAI_share",
			"IsPurchased":             true,
			"HasPermissionToPurchase": true,
			"PurchaseUrl":             "https://example.invalid/pai",
		}}}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_id":   tftypes.NewValue(tftypes.String, "old-catalog-id"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read rejected an allowed empty ProductId: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("Read removed state for an empty optional ProductId")
	}
	if !productUnitStateStringIsNull(t, resp.State, "product_id") {
		t.Fatalf("product_id = %q, want null", productUnitStateString(t, resp.State, "product_id"))
	}
	if !productUnitStateBool(t, resp.State, "is_purchased") {
		t.Fatalf("Read did not refresh the remaining catalog attributes")
	}
}

func TestUnitPaiWorkspaceProductCreateReadFailureReturnsWarningAndKeepsIdentity(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		switch r.URL.Path {
		case "/api/v1/productorders":
			return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
		case "/api/v1/products":
			return http.StatusOK, map[string]interface{}{"Products": []interface{}{}}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned an error that would taint the placed order: %v", resp.Diagnostics)
	}
	diagnostics := fmt.Sprint(resp.Diagnostics)
	for _, want := range []string{"already managed in Terraform state", "does not taint", "do not import it again or place another order"} {
		if !strings.Contains(diagnostics, want) {
			t.Fatalf("Create diagnostics = %v, want %q recovery guidance", resp.Diagnostics, want)
		}
	}
	if resp.Diagnostics.WarningsCount() == 0 {
		t.Fatalf("Create returned no visible post-create read warning: %v", resp.Diagnostics)
	}
	if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
		t.Fatalf("id = %q, want the placed order identity retained", got)
	}
	if !productUnitStateStringIsNull(t, resp.State, "product_id") {
		t.Fatalf("product_id = %q, want null until the catalog read succeeds", productUnitStateString(t, resp.State, "product_id"))
	}
}

func TestUnitPaiWorkspaceProductTimeoutsSchemaAndPreservation(t *testing.T) {
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
			"ProductId": "PAI_share", "ProductCode": "PAI_share", "IsPurchased": true,
		}}}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	block, ok := resourceSchema.Blocks["timeouts"].(fwschema.SingleNestedBlock)
	if !ok {
		t.Fatalf("timeouts block has type %T", resourceSchema.Blocks["timeouts"])
	}
	if _, ok := block.CustomType.(timeouts.Type); !ok {
		t.Fatalf("timeouts CustomType = %T, want timeouts.Type", block.CustomType)
	}
	if len(block.Attributes) != 2 {
		t.Fatalf("timeouts has %d attributes, want create/read", len(block.Attributes))
	}

	var nullTimeouts timeouts.Value
	if got, diags := nullTimeouts.Create(context.Background(), 5*time.Minute); diags.HasError() || got != 5*time.Minute {
		t.Fatalf("default create timeout = %s, diagnostics = %v", got, diags)
	}
	if got, diags := nullTimeouts.Read(context.Background(), 2*time.Minute); diags.HasError() || got != 2*time.Minute {
		t.Fatalf("default read timeout = %s, diagnostics = %v", got, diags)
	}

	timeoutType := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	configuredTimeouts := tftypes.NewValue(timeoutType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, "10m"),
		"read":   tftypes.NewValue(tftypes.String, "11m"),
	})
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
		"timeouts":     configuredTimeouts,
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}

	var preserved timeouts.Value
	if diags := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &preserved); diags.HasError() {
		t.Fatalf("reading preserved timeouts: %v", diags)
	}
	if got, diags := preserved.Create(context.Background(), 5*time.Minute); diags.HasError() || got != 10*time.Minute {
		t.Fatalf("preserved create timeout = %s, diagnostics = %v", got, diags)
	}
	if got, diags := preserved.Read(context.Background(), 2*time.Minute); diags.HasError() || got != 11*time.Minute {
		t.Fatalf("preserved read timeout = %s, diagnostics = %v", got, diags)
	}
}

func TestUnitPaiWorkspaceProductConfiguredReadTimeoutBoundsOperation(t *testing.T) {
	listCalls := 0
	requestCancelled := make(chan struct{})
	var cancelOnce sync.Once
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		listCalls++
		select {
		case <-r.Context().Done():
			cancelOnce.Do(func() { close(requestCancelled) })
		case <-time.After(2 * time.Second):
		}
		return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
			"ProductId": "PAI_share", "ProductCode": "PAI_share", "IsPurchased": true,
		}}}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	timeoutType := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
		"timeouts": tftypes.NewValue(timeoutType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, "5m"),
			"read":   tftypes.NewValue(tftypes.String, "50ms"),
		}),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Read succeeded after the configured timeout")
	}
	if listCalls != 1 {
		t.Fatalf("ListProducts called %d times, want one bounded attempt", listCalls)
	}
	select {
	case <-requestCancelled:
	case <-time.After(time.Second):
		t.Fatal("the in-flight ListProducts HTTP request context was not cancelled")
	}
}

func TestUnitPaiWorkspaceProductCreateHonorsCancelledContext(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create succeeded with a cancelled context")
	}
	if calls != 0 {
		t.Fatalf("cancelled Create called the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductCreateCancelsInFlightOrder(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		if r.URL.Path != "/api/v1/productorders" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			return http.StatusBadRequest, map[string]interface{}{}
		}
		select {
		case <-release:
		case <-time.After(2 * time.Second):
		}
		return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	timeoutType := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
		"timeouts": tftypes.NewValue(timeoutType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, "50ms"),
			"read":   tftypes.NewValue(tftypes.String, "2m"),
		}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	startedAt := time.Now()
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create succeeded after its configured deadline")
	}
	if elapsed := time.Since(startedAt); elapsed > time.Second {
		t.Fatalf("Create waited %s for the in-flight order instead of honouring its deadline", elapsed)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "outcome is unknown") {
		t.Fatalf("Create diagnostics = %v, want unknown-outcome guidance", resp.Diagnostics)
	}
}

func TestUnitPaiWorkspaceProductCreateReadTimeoutCancelsInFlightRequest(t *testing.T) {
	createCalls := 0
	listCalls := 0
	requestCancelled := make(chan struct{})
	var cancelOnce sync.Once
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		switch r.URL.Path {
		case "/api/v1/productorders":
			createCalls++
			return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
		case "/api/v1/products":
			listCalls++
			select {
			case <-r.Context().Done():
				cancelOnce.Do(func() { close(requestCancelled) })
			case <-time.After(2 * time.Second):
			}
			return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
				"ProductId": "PAI_share", "ProductCode": "PAI_share", "IsPurchased": true,
			}}}
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			return http.StatusBadRequest, map[string]interface{}{}
		}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	timeoutType := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
		"timeouts": tftypes.NewValue(timeoutType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, "50ms"),
			"read":   tftypes.NewValue(tftypes.String, "2m"),
		}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned an error that would taint the placed order after the read deadline: %v", resp.Diagnostics)
	}
	for _, want := range []string{"catalog read failed", "does not taint"} {
		if !strings.Contains(fmt.Sprint(resp.Diagnostics), want) {
			t.Fatalf("Create diagnostics = %v, want %q recovery guidance", resp.Diagnostics, want)
		}
	}
	if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
		t.Fatalf("committed id = %q, want PAI_share", got)
	}
	if createCalls != 1 || listCalls != 1 {
		t.Fatalf("CreateProductOrders/ListProducts calls = %d/%d, want exactly one each", createCalls, listCalls)
	}
	select {
	case <-requestCancelled:
	case <-time.After(time.Second):
		t.Fatal("the post-create ListProducts HTTP request context was not cancelled")
	}
}

func TestUnitPaiWorkspaceProductCreateRejectsUnknownOrderArguments(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	nestedUnknown := tftypes.NewValue(listType, []tftypes.Value{
		tftypes.NewValue(elementType, map[string]tftypes.Value{
			"code":  tftypes.NewValue(tftypes.String, "region"),
			"name":  tftypes.NewValue(tftypes.String, nil),
			"value": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		}),
	})
	cases := []struct {
		name      string
		attribute string
		value     tftypes.Value
	}{
		{"chargeType", "charge_type", tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		{"orderType", "order_type", tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		{"pricingCycle", "pricing_cycle", tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		{"duration", "duration", tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)},
		{"autoPay", "auto_pay", tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)},
		{"autoRenew", "auto_renew", tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)},
		{"wholeList", "instance_properties", tftypes.NewValue(listType, tftypes.UnknownValue)},
		{"nestedValue", "instance_properties", nestedUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			planValue := productUnitValue(objectType, map[string]tftypes.Value{
				"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
			})
			planValue = productUnitValueWithAttribute(t, planValue, tc.attribute, tc.value)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}

			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "must be known before placing") {
				t.Fatalf("Create diagnostics = %v, want unknown-argument rejection", resp.Diagnostics)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatalf("Create wrote state for unknown %s", tc.attribute)
			}
		})
	}
	if calls != 0 {
		t.Fatalf("unknown order arguments reached the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductProtocolCreateRejectsUnknownOrderArguments(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
	})
	server, objectType := newProductProtocolServer(t, client)
	plannedValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	for _, name := range []string{"charge_type", "order_type", "pricing_cycle", "duration", "auto_pay", "auto_renew", "instance_properties"} {
		plannedValue = productUnitValueWithAttribute(t, plannedValue, name, tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue))
	}
	configValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	for _, name := range []string{"charge_type", "order_type", "pricing_cycle", "duration", "auto_pay", "auto_renew", "instance_properties"} {
		configValue = productUnitValueWithAttribute(t, configValue, name, tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue))
	}

	applyResp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     productTypeNameForProtocol,
		PriorState:   productProtocolDynamic(t, objectType, tftypes.NewValue(objectType, nil)),
		PlannedState: productProtocolDynamic(t, objectType, plannedValue),
		Config:       productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange: %v", err)
	}
	hasExpectedError := false
	for _, diagnostic := range applyResp.Diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError && strings.Contains(diagnostic.Detail, "must be known before placing") {
			hasExpectedError = true
		}
	}
	if !hasExpectedError {
		t.Fatalf("Create diagnostics = %v, want unknown-argument rejection", applyResp.Diagnostics)
	}
	if applyResp.NewState != nil {
		newValue := productProtocolValue(t, objectType, applyResp.NewState)
		if !newValue.IsNull() {
			attributes := map[string]tftypes.Value{}
			if err := newValue.As(&attributes); err != nil {
				t.Fatalf("decoding rejected Create state: %v", err)
			}
			for name, value := range attributes {
				if !value.IsKnown() {
					t.Fatalf("rejected Create left unknown state attribute %s", name)
				}
			}
		}
	}
	if calls != 0 {
		t.Fatalf("unknown order arguments reached the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductProtocolRecoveredIdentityReadFailuresReturnKnownState(t *testing.T) {
	for _, tc := range []struct {
		name       string
		listStatus int
		listBody   map[string]interface{}
	}{
		{name: "httpError", listStatus: http.StatusBadRequest, listBody: map[string]interface{}{"Code": "InvalidParameter", "Message": "catalog unavailable"}},
		{name: "noMatch", listStatus: http.StatusOK, listBody: map[string]interface{}{"Products": []interface{}{}}},
		{name: "malformedCatalog", listStatus: http.StatusOK, listBody: map[string]interface{}{"Products": "not-a-list"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			createCalls := 0
			listCalls := 0
			client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
				switch r.URL.Path {
				case "/api/v1/productorders":
					createCalls++
					return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{}}
				case "/api/v1/products":
					listCalls++
					return tc.listStatus, tc.listBody
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					return http.StatusBadRequest, map[string]interface{}{}
				}
			})
			server, objectType := newProductProtocolServer(t, client)
			plannedValue := productUnitValue(objectType, map[string]tftypes.Value{
				"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
			})
			for _, name := range []string{"id", "product_id", "region_id", "is_purchased", "has_permission_to_purchase", "purchase_url"} {
				plannedValue = productUnitValueWithAttribute(t, plannedValue, name, tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue))
			}
			configValue := productUnitValue(objectType, map[string]tftypes.Value{
				"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
			})

			applyResp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName:     productTypeNameForProtocol,
				PriorState:   productProtocolDynamic(t, objectType, tftypes.NewValue(objectType, nil)),
				PlannedState: productProtocolDynamic(t, objectType, plannedValue),
				Config:       productProtocolDynamic(t, objectType, configValue),
			})
			if err != nil {
				t.Fatalf("ApplyResourceChange: %v", err)
			}
			hasConfirmationError := false
			for _, diagnostic := range applyResp.Diagnostics {
				if diagnostic == nil || diagnostic.Severity != tfprotov5.DiagnosticSeverityError {
					continue
				}
				text := diagnostic.Summary + "\n" + diagnostic.Detail
				if strings.Contains(text, "did not confirm IsPurchased=true") {
					hasConfirmationError = true
					for _, want := range []string{"tainted", "DestroyBeforeCreate", "terraform untaint"} {
						if !strings.Contains(text, want) {
							t.Fatalf("Create diagnostics = %v, want %q recovery guidance", applyResp.Diagnostics, want)
						}
					}
				}
			}
			if !hasConfirmationError {
				t.Fatalf("Create diagnostics = %v, want unavailable purchase confirmation", applyResp.Diagnostics)
			}
			if createCalls != 1 || listCalls != 1 {
				t.Fatalf("CreateProductOrders/ListProducts calls = %d/%d, want exactly one each", createCalls, listCalls)
			}
			if applyResp.NewState == nil {
				t.Fatal("protocol Create returned no recovered state")
			}
			newValue := productProtocolValue(t, objectType, applyResp.NewState)
			attributes := map[string]tftypes.Value{}
			if err := newValue.As(&attributes); err != nil {
				t.Fatalf("decoding recovered protocol state: %v", err)
			}
			for name, value := range attributes {
				if !value.IsKnown() {
					t.Fatalf("recovered protocol state attribute %s remains unknown", name)
				}
			}
			var id string
			if err := attributes["id"].As(&id); err != nil {
				t.Fatalf("reading recovered protocol id: %v", err)
			}
			if id != "PAI_share" {
				t.Fatalf("recovered protocol id = %q, want PAI_share", id)
			}
		})
	}
}

func TestUnitPaiWorkspaceProductProtocolCreateReadFailureConvergesWithoutTaintOrSecondOrder(t *testing.T) {
	createCalls := 0
	listCalls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		switch r.URL.Path {
		case "/api/v1/productorders":
			createCalls++
			return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
		case "/api/v1/products":
			listCalls++
			if listCalls == 1 {
				return http.StatusOK, map[string]interface{}{"Products": []interface{}{}}
			}
			return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
				"ProductId": "catalog-pai-id", "ProductCode": "PAI_share", "IsPurchased": true,
			}}}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			return http.StatusBadRequest, map[string]interface{}{}
		}
	})
	server, objectType := newProductProtocolServer(t, client)
	plannedValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	for _, name := range []string{"id", "product_id", "region_id", "is_purchased", "has_permission_to_purchase", "purchase_url"} {
		plannedValue = productUnitValueWithAttribute(t, plannedValue, name, tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue))
	}
	configValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	priorValue := tftypes.NewValue(objectType, nil)

	applyResp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     productTypeNameForProtocol,
		PriorState:   productProtocolDynamic(t, objectType, priorValue),
		PlannedState: productProtocolDynamic(t, objectType, plannedValue),
		Config:       productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange: %v", err)
	}
	productProtocolRequireNoError(t, "ApplyResourceChange", applyResp.Diagnostics)
	hasReadWarning := false
	for _, diagnostic := range applyResp.Diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityWarning && strings.Contains(diagnostic.Detail, "does not taint") {
			hasReadWarning = true
		}
	}
	if !hasReadWarning {
		t.Fatalf("Create did not expose the failed catalog read with non-tainting recovery guidance: %v", applyResp.Diagnostics)
	}
	if applyResp.NewState == nil {
		t.Fatalf("protocol Create returned no state for the placed order")
	}
	newValue := productProtocolValue(t, objectType, applyResp.NewState)
	newAttributes := map[string]tftypes.Value{}
	if err := newValue.As(&newAttributes); err != nil {
		t.Fatalf("decoding Create state: %v", err)
	}
	for name, value := range newAttributes {
		if !value.IsKnown() {
			t.Fatalf("Create state attribute %s remains unknown", name)
		}
	}
	var createdID string
	if err := newAttributes["id"].As(&createdID); err != nil {
		t.Fatalf("reading Create state id: %v", err)
	}
	if createdID != "PAI_share" {
		t.Fatalf("Create state id = %q, want PAI_share", createdID)
	}

	// Create returned a warning without an error, so Core has no error-created
	// taint to clear before refreshing the retained state.
	readResp, err := server.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
		TypeName:     productTypeNameForProtocol,
		CurrentState: applyResp.NewState,
	})
	if err != nil {
		t.Fatalf("ReadResource: %v", err)
	}
	productProtocolRequireNoError(t, "ReadResource", readResp.Diagnostics)
	readAttributes := map[string]tftypes.Value{}
	if err := productProtocolValue(t, objectType, readResp.NewState).As(&readAttributes); err != nil {
		t.Fatalf("decoding refreshed state: %v", err)
	}
	var catalogID string
	if err := readAttributes["product_id"].As(&catalogID); err != nil {
		t.Fatalf("reading refreshed product_id: %v", err)
	}
	if catalogID != "catalog-pai-id" {
		t.Fatalf("refreshed product_id = %q, want the catalog ProductId", catalogID)
	}

	planResp, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         productTypeNameForProtocol,
		PriorState:       readResp.NewState,
		ProposedNewState: readResp.NewState,
		Config:           productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("PlanResourceChange: %v", err)
	}
	productProtocolRequireNoError(t, "PlanResourceChange", planResp.Diagnostics)
	if len(planResp.RequiresReplace) != 0 {
		t.Fatalf("recovery plan requires replacement: %v", planResp.RequiresReplace)
	}
	plannedRecovery := productProtocolValue(t, objectType, planResp.PlannedState)
	priorRecovery := productProtocolValue(t, objectType, readResp.NewState)
	if !plannedRecovery.Equal(priorRecovery) {
		t.Fatalf("recovery plan is not empty: prior=%s planned=%s", priorRecovery.String(), plannedRecovery.String())
	}
	if createCalls != 1 {
		t.Fatalf("CreateProductOrders called %d times, want no replay after recovery", createCalls)
	}
	if listCalls != 2 {
		t.Fatalf("ListProducts called %d times, want the failed create read and recovery refresh", listCalls)
	}
}

func TestUnitPaiWorkspaceProductProtocolMissingCatalogEntryRetainsStateWithoutSecondOrder(t *testing.T) {
	createCalls := 0
	listCalls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		switch r.URL.Path {
		case "/api/v1/productorders":
			createCalls++
			return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
		case "/api/v1/products":
			listCalls++
			if listCalls == 1 {
				return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
					"ProductId": "catalog-pai-id", "ProductCode": "PAI_share", "IsPurchased": true,
				}}}
			}
			return http.StatusOK, map[string]interface{}{"Products": []interface{}{}}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			return http.StatusBadRequest, map[string]interface{}{}
		}
	})
	server, objectType := newProductProtocolServer(t, client)
	plannedValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	for _, name := range []string{"id", "product_id", "region_id", "is_purchased", "has_permission_to_purchase", "purchase_url"} {
		plannedValue = productUnitValueWithAttribute(t, plannedValue, name, tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue))
	}
	configValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})

	applyResp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     productTypeNameForProtocol,
		PriorState:   productProtocolDynamic(t, objectType, tftypes.NewValue(objectType, nil)),
		PlannedState: productProtocolDynamic(t, objectType, plannedValue),
		Config:       productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange: %v", err)
	}
	productProtocolRequireNoError(t, "ApplyResourceChange", applyResp.Diagnostics)

	readResp, err := server.ReadResource(context.Background(), &tfprotov5.ReadResourceRequest{
		TypeName:     productTypeNameForProtocol,
		CurrentState: applyResp.NewState,
	})
	if err != nil {
		t.Fatalf("ReadResource: %v", err)
	}
	hasMissingCatalogError := false
	for _, diagnostic := range readResp.Diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError && strings.Contains(diagnostic.Detail, "Catalog absence does not prove") {
			hasMissingCatalogError = true
		}
	}
	if !hasMissingCatalogError {
		t.Fatalf("ReadResource diagnostics = %v, want retained-state catalog-absence guidance", readResp.Diagnostics)
	}
	if readResp.NewState == nil {
		t.Fatal("ReadResource returned no state for the irreversible order")
	}
	readValue := productProtocolValue(t, objectType, readResp.NewState)
	if readValue.IsNull() {
		t.Fatal("ReadResource removed the irreversible order after catalog absence")
	}
	readAttributes := map[string]tftypes.Value{}
	if err := readValue.As(&readAttributes); err != nil {
		t.Fatalf("decoding retained state: %v", err)
	}
	var retainedID string
	if err := readAttributes["id"].As(&retainedID); err != nil || retainedID != "PAI_share" {
		t.Fatalf("retained id = %q, err = %v; want PAI_share", retainedID, err)
	}

	// A Read error preserves state without Core tainting it. The same config must
	// remain a no-op rather than selecting another non-idempotent Create.
	planResp, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         productTypeNameForProtocol,
		PriorState:       readResp.NewState,
		ProposedNewState: readResp.NewState,
		Config:           productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("PlanResourceChange: %v", err)
	}
	productProtocolRequireNoError(t, "PlanResourceChange", planResp.Diagnostics)
	if len(planResp.RequiresReplace) != 0 {
		t.Fatalf("catalog-absence recovery requires replacement: %v", planResp.RequiresReplace)
	}
	if !productProtocolValue(t, objectType, planResp.PlannedState).Equal(readValue) {
		t.Fatal("catalog-absence recovery plan is not empty")
	}
	if createCalls != 1 {
		t.Fatalf("CreateProductOrders called %d times, want only the initial order", createCalls)
	}
	if listCalls != 2 {
		t.Fatalf("ListProducts called %d times, want the create read and failed refresh", listCalls)
	}
}

func TestUnitPaiWorkspaceProductProtocolInstancePropertyReorderConvergesWithoutOrder(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		t.Errorf("order-only normalization called %s %s", r.Method, r.URL.Path)
		return http.StatusBadRequest, map[string]interface{}{}
	})
	server, objectType := newProductProtocolServer(t, client)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	stateProperties := tftypes.NewValue(listType, []tftypes.Value{
		productUnitProperty(elementType, "region", "cn-hangzhou"),
		productUnitProperty(elementType, "zone", "cn-hangzhou-a"),
	})
	configuredProperties := tftypes.NewValue(listType, []tftypes.Value{
		productUnitProperty(elementType, "zone", "cn-hangzhou-a"),
		productUnitProperty(elementType, "region", "cn-hangzhou"),
	})
	knownValues := map[string]tftypes.Value{
		"id":                         tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_id":                 tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code":               tftypes.NewValue(tftypes.String, "PAI_share"),
		"region_id":                  tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		"is_purchased":               tftypes.NewValue(tftypes.Bool, true),
		"has_permission_to_purchase": tftypes.NewValue(tftypes.Bool, true),
		"purchase_url":               tftypes.NewValue(tftypes.String, "https://example.invalid/pai"),
	}
	stateValue := productUnitValue(objectType, knownValues)
	stateValue = productUnitValueWithAttribute(t, stateValue, "instance_properties", stateProperties)
	proposedValue := productUnitValueWithAttribute(t, productUnitValue(objectType, knownValues), "instance_properties", configuredProperties)
	configValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": configuredProperties,
	})

	planResp, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         productTypeNameForProtocol,
		PriorState:       productProtocolDynamic(t, objectType, stateValue),
		ProposedNewState: productProtocolDynamic(t, objectType, proposedValue),
		Config:           productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("PlanResourceChange: %v", err)
	}
	productProtocolRequireNoError(t, "PlanResourceChange", planResp.Diagnostics)
	if len(planResp.RequiresReplace) != 0 {
		t.Fatalf("order-only change requires replacement: %v", planResp.RequiresReplace)
	}
	plannedValue := productProtocolValue(t, objectType, planResp.PlannedState)
	plannedAttributes := map[string]tftypes.Value{}
	if err := plannedValue.As(&plannedAttributes); err != nil {
		t.Fatalf("decoding planned state: %v", err)
	}
	if !plannedAttributes["instance_properties"].Equal(configuredProperties) {
		t.Fatalf("plan changed configured property order: planned=%s", plannedAttributes["instance_properties"].String())
	}

	applyResp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     productTypeNameForProtocol,
		PriorState:   productProtocolDynamic(t, objectType, stateValue),
		PlannedState: planResp.PlannedState,
		Config:       productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange: %v", err)
	}
	productProtocolRequireNoError(t, "ApplyResourceChange", applyResp.Diagnostics)
	updatedValue := productProtocolValue(t, objectType, applyResp.NewState)
	updatedAttributes := map[string]tftypes.Value{}
	if err := updatedValue.As(&updatedAttributes); err != nil {
		t.Fatalf("decoding updated state: %v", err)
	}
	for name, value := range updatedAttributes {
		if !value.IsKnown() {
			t.Fatalf("updated state attribute %s remains unknown", name)
		}
	}
	if !updatedValue.Equal(proposedValue) {
		t.Fatalf("updated state differs from the known proposed state: proposed=%s updated=%s", proposedValue.String(), updatedValue.String())
	}

	convergedResp, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         productTypeNameForProtocol,
		PriorState:       applyResp.NewState,
		ProposedNewState: applyResp.NewState,
		Config:           productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("convergence PlanResourceChange: %v", err)
	}
	productProtocolRequireNoError(t, "convergence PlanResourceChange", convergedResp.Diagnostics)
	if len(convergedResp.RequiresReplace) != 0 {
		t.Fatalf("converged plan requires replacement: %v", convergedResp.RequiresReplace)
	}
	if !productProtocolValue(t, objectType, convergedResp.PlannedState).Equal(updatedValue) {
		t.Fatalf("converged plan is not empty")
	}
	if calls != 0 {
		t.Fatalf("order-only normalization called the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductProtocolInstancePropertyNULCollisionRequiresReplacement(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		t.Errorf("content-changing plan called %s %s", r.Method, r.URL.Path)
		return http.StatusBadRequest, map[string]interface{}{}
	})
	server, objectType := newProductProtocolServer(t, client)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	stateProperty := tftypes.NewValue(elementType, map[string]tftypes.Value{
		"code":  tftypes.NewValue(tftypes.String, "a"),
		"name":  tftypes.NewValue(tftypes.String, "b\x00c"),
		"value": tftypes.NewValue(tftypes.String, nil),
	})
	plannedProperty := tftypes.NewValue(elementType, map[string]tftypes.Value{
		"code":  tftypes.NewValue(tftypes.String, "a\x00b"),
		"name":  tftypes.NewValue(tftypes.String, "c"),
		"value": tftypes.NewValue(tftypes.String, nil),
	})
	stateProperties := tftypes.NewValue(listType, []tftypes.Value{stateProperty})
	plannedProperties := tftypes.NewValue(listType, []tftypes.Value{plannedProperty})
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": stateProperties,
	})
	proposedValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": plannedProperties,
	})
	configValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": plannedProperties,
	})

	r := productUnitResource(t, client)
	resourceSchema, _ := productUnitSchema(t, r)
	modifier := r.(fwresource.ResourceWithModifyPlan)
	directResp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: proposedValue}}
	modifier.ModifyPlan(context.Background(), fwresource.ModifyPlanRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: proposedValue},
	}, directResp)
	if directResp.Diagnostics.HasError() {
		t.Fatalf("direct ModifyPlan returned diagnostics: %v", directResp.Diagnostics)
	}
	if len(directResp.RequiresReplace) != 1 || !directResp.RequiresReplace[0].Equal(path.Root("instance_properties")) {
		t.Fatalf("direct NUL-colliding content change RequiresReplace = %v, want instance_properties", directResp.RequiresReplace)
	}

	planResp, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         productTypeNameForProtocol,
		PriorState:       productProtocolDynamic(t, objectType, stateValue),
		ProposedNewState: productProtocolDynamic(t, objectType, proposedValue),
		Config:           productProtocolDynamic(t, objectType, configValue),
	})
	if err != nil {
		t.Fatalf("PlanResourceChange: %v", err)
	}
	productProtocolRequireNoError(t, "PlanResourceChange", planResp.Diagnostics)
	if len(planResp.RequiresReplace) != 1 || !planResp.RequiresReplace[0].Equal(tftypes.NewAttributePath().WithAttributeName("instance_properties")) {
		t.Fatalf("NUL-colliding content change RequiresReplace = %v, want instance_properties", planResp.RequiresReplace)
	}
	if calls != 0 {
		t.Fatalf("content-changing plan called the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductProtocolValidatesProductOrderCombinations(t *testing.T) {
	for _, tc := range productOrderCombinationCases() {
		t.Run(tc.name, func(t *testing.T) {
			createCalls := 0
			listCalls := 0
			client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
				switch r.URL.Path {
				case "/api/v1/productorders":
					createCalls++
					return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{tc.productCode}}
				case "/api/v1/products":
					listCalls++
					return http.StatusOK, map[string]interface{}{"Products": []interface{}{map[string]interface{}{
						"ProductId": tc.productCode, "ProductCode": tc.productCode, "IsPurchased": true,
					}}}
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					return http.StatusBadRequest, map[string]interface{}{}
				}
			})
			server, objectType := newProductProtocolServer(t, client)
			overrides := map[string]tftypes.Value{
				"product_code": tftypes.NewValue(tftypes.String, tc.productCode),
			}
			if tc.pricingCycle != "" {
				overrides["pricing_cycle"] = tftypes.NewValue(tftypes.String, tc.pricingCycle)
			}
			if len(tc.properties) > 0 {
				listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
				elementType := listType.ElementType.(tftypes.Object)
				elements := make([]tftypes.Value, 0, len(tc.properties))
				for _, property := range tc.properties {
					elements = append(elements, productUnitProperty(elementType, property[0], property[1]))
				}
				overrides["instance_properties"] = tftypes.NewValue(listType, elements)
			}
			configValue := productUnitValue(objectType, overrides)
			plannedValue := configValue
			for _, name := range []string{"id", "product_id", "region_id", "is_purchased", "has_permission_to_purchase", "purchase_url"} {
				plannedValue = productUnitValueWithAttribute(t, plannedValue, name, tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue))
			}

			applyResp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName:     productTypeNameForProtocol,
				PriorState:   productProtocolDynamic(t, objectType, tftypes.NewValue(objectType, nil)),
				PlannedState: productProtocolDynamic(t, objectType, plannedValue),
				Config:       productProtocolDynamic(t, objectType, configValue),
			})
			if err != nil {
				t.Fatalf("ApplyResourceChange: %v", err)
			}
			if tc.wantError == "" {
				productProtocolRequireNoError(t, "ApplyResourceChange", applyResp.Diagnostics)
				if createCalls != 1 || listCalls != 1 {
					t.Fatalf("valid combination called CreateProductOrders/ListProducts %d/%d times, want one each", createCalls, listCalls)
				}
				return
			}
			hasExpectedError := false
			for _, diagnostic := range applyResp.Diagnostics {
				if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError && strings.Contains(diagnostic.Summary+"\n"+diagnostic.Detail, tc.wantError) {
					hasExpectedError = true
				}
			}
			if !hasExpectedError {
				t.Fatalf("ApplyResourceChange diagnostics = %v, want error containing %q", applyResp.Diagnostics, tc.wantError)
			}
			if createCalls != 0 || listCalls != 0 {
				t.Fatalf("invalid combination called CreateProductOrders/ListProducts %d/%d times, want zero", createCalls, listCalls)
			}
		})
	}
}

func TestUnitPaiWorkspaceProductProtocolImportedProductOmitsOrderArguments(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		t.Errorf("imported omitted-order planning called %s %s", r.Method, r.URL.Path)
		return http.StatusBadRequest, map[string]interface{}{}
	})
	server, objectType := newProductProtocolServer(t, client)
	for _, productCode := range []string{"DataWorks_share", "OSS_share", "MaxCompute_share"} {
		t.Run(productCode, func(t *testing.T) {
			stateValue := productUnitValue(objectType, map[string]tftypes.Value{
				"id":                         tftypes.NewValue(tftypes.String, productCode),
				"product_id":                 tftypes.NewValue(tftypes.String, productCode),
				"product_code":               tftypes.NewValue(tftypes.String, productCode),
				"region_id":                  tftypes.NewValue(tftypes.String, "cn-hangzhou"),
				"is_purchased":               tftypes.NewValue(tftypes.Bool, true),
				"has_permission_to_purchase": tftypes.NewValue(tftypes.Bool, true),
				"purchase_url":               tftypes.NewValue(tftypes.String, "https://example.invalid/product"),
			})
			configValue := productUnitValue(objectType, map[string]tftypes.Value{
				"product_code": tftypes.NewValue(tftypes.String, productCode),
			})
			validateResp, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
				TypeName: productTypeNameForProtocol,
				Config:   productProtocolDynamic(t, objectType, configValue),
			})
			if err != nil {
				t.Fatalf("ValidateResourceTypeConfig: %v", err)
			}
			productProtocolRequireNoError(t, "ValidateResourceTypeConfig", validateResp.Diagnostics)

			planResp, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         productTypeNameForProtocol,
				PriorState:       productProtocolDynamic(t, objectType, stateValue),
				ProposedNewState: productProtocolDynamic(t, objectType, stateValue),
				Config:           productProtocolDynamic(t, objectType, configValue),
			})
			if err != nil {
				t.Fatalf("PlanResourceChange: %v", err)
			}
			productProtocolRequireNoError(t, "PlanResourceChange", planResp.Diagnostics)
			if len(planResp.RequiresReplace) != 0 {
				t.Fatalf("imported omitted-order plan requires replacement: %v", planResp.RequiresReplace)
			}
			plannedValue := productProtocolValue(t, objectType, planResp.PlannedState)
			plannedAttributes := map[string]tftypes.Value{}
			priorAttributes := map[string]tftypes.Value{}
			if err := plannedValue.As(&plannedAttributes); err != nil {
				t.Fatalf("decoding imported planned state: %v", err)
			}
			if err := stateValue.As(&priorAttributes); err != nil {
				t.Fatalf("decoding imported prior state: %v", err)
			}
			for name, prior := range priorAttributes {
				planned := plannedAttributes[name]
				if prior.Equal(planned) {
					continue
				}
				if name == "instance_properties" {
					priorEmpty, priorErr := productUnitEmptyProtocolList(prior)
					plannedEmpty, plannedErr := productUnitEmptyProtocolList(planned)
					if priorErr != nil || plannedErr != nil {
						t.Fatalf("decoding instance_properties normalization: %v / %v", priorErr, plannedErr)
					}
					if priorEmpty && plannedEmpty {
						continue
					}
				}
				t.Fatalf("unexpected imported plan difference for %s: prior=%s planned=%s", name, prior.String(), planned.String())
			}
		})
	}
	if calls != 0 {
		t.Fatalf("imported omitted-order planning reached the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductProtocolRejectsInvalidOrderArguments(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		t.Errorf("invalid-order planning called %s %s", r.Method, r.URL.Path)
		return http.StatusBadRequest, map[string]interface{}{}
	})
	server, objectType := newProductProtocolServer(t, client)
	knownValues := map[string]tftypes.Value{
		"product_code":  tftypes.NewValue(tftypes.String, "PAI_share"),
		"charge_type":   tftypes.NewValue(tftypes.String, "POSTPAY"),
		"order_type":    tftypes.NewValue(tftypes.String, "BUY"),
		"pricing_cycle": tftypes.NewValue(tftypes.String, "Hour"),
		"duration":      tftypes.NewValue(tftypes.Number, 1),
		"auto_pay":      tftypes.NewValue(tftypes.Bool, true),
		"auto_renew":    tftypes.NewValue(tftypes.Bool, true),
	}
	for _, tc := range []struct {
		name      string
		attribute string
		value     tftypes.Value
	}{
		{name: "productCode", attribute: "product_code", value: tftypes.NewValue(tftypes.String, "tfacc_unsupported_share")},
		{name: "chargeType", attribute: "charge_type", value: tftypes.NewValue(tftypes.String, "PREPAY")},
		{name: "orderType", attribute: "order_type", value: tftypes.NewValue(tftypes.String, "SELL")},
		{name: "pricingCycleYear", attribute: "pricing_cycle", value: tftypes.NewValue(tftypes.String, "Year")},
		{name: "pricingCycleLowercase", attribute: "pricing_cycle", value: tftypes.NewValue(tftypes.String, "month")},
		{name: "durationZero", attribute: "duration", value: tftypes.NewValue(tftypes.Number, 0)},
		{name: "durationTwo", attribute: "duration", value: tftypes.NewValue(tftypes.Number, 2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			configValue := productUnitValueWithAttribute(t, productUnitValue(objectType, knownValues), tc.attribute, tc.value)

			validateResp, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
				TypeName: productTypeNameForProtocol,
				Config:   productProtocolDynamic(t, objectType, configValue),
			})
			if err != nil {
				t.Fatalf("ValidateResourceTypeConfig: %v", err)
			}
			hasExpectedError := false
			for _, diagnostic := range validateResp.Diagnostics {
				if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError && strings.Contains(diagnostic.Summary+"\n"+diagnostic.Detail, "must be one of") {
					hasExpectedError = true
				}
			}
			if !hasExpectedError {
				t.Fatalf("ValidateResourceTypeConfig diagnostics = %v, want Schema value-domain rejection", validateResp.Diagnostics)
			}
		})
	}
	if calls != 0 {
		t.Fatalf("invalid order arguments reached the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductProtocolUnknownScalarChangeFailsDuringPlan(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		t.Errorf("unknown-scalar planning called %s %s", r.Method, r.URL.Path)
		return http.StatusBadRequest, map[string]interface{}{}
	})
	server, objectType := newProductProtocolServer(t, client)
	knownValues := map[string]tftypes.Value{
		"id":                         tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_id":                 tftypes.NewValue(tftypes.String, "catalog-pai-id"),
		"product_code":               tftypes.NewValue(tftypes.String, "PAI_share"),
		"charge_type":                tftypes.NewValue(tftypes.String, "POSTPAY"),
		"order_type":                 tftypes.NewValue(tftypes.String, "BUY"),
		"pricing_cycle":              tftypes.NewValue(tftypes.String, "Hour"),
		"duration":                   tftypes.NewValue(tftypes.Number, 1),
		"auto_pay":                   tftypes.NewValue(tftypes.Bool, true),
		"auto_renew":                 tftypes.NewValue(tftypes.Bool, true),
		"region_id":                  tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		"is_purchased":               tftypes.NewValue(tftypes.Bool, true),
		"has_permission_to_purchase": tftypes.NewValue(tftypes.Bool, true),
		"purchase_url":               tftypes.NewValue(tftypes.String, "https://example.invalid/pai"),
	}
	stateValue := productUnitValue(objectType, knownValues)
	for _, name := range []string{"product_code", "charge_type", "order_type", "pricing_cycle", "duration", "auto_pay", "auto_renew"} {
		t.Run(name, func(t *testing.T) {
			unknown := tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue)
			proposedValue := productUnitValueWithAttribute(t, stateValue, name, unknown)
			configValue := productUnitValue(objectType, map[string]tftypes.Value{
				"product_code":  knownValues["product_code"],
				"charge_type":   knownValues["charge_type"],
				"order_type":    knownValues["order_type"],
				"pricing_cycle": knownValues["pricing_cycle"],
				"duration":      knownValues["duration"],
				"auto_pay":      knownValues["auto_pay"],
				"auto_renew":    knownValues["auto_renew"],
			})
			configValue = productUnitValueWithAttribute(t, configValue, name, unknown)

			planResp, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         productTypeNameForProtocol,
				PriorState:       productProtocolDynamic(t, objectType, stateValue),
				ProposedNewState: productProtocolDynamic(t, objectType, proposedValue),
				Config:           productProtocolDynamic(t, objectType, configValue),
			})
			if err != nil {
				t.Fatalf("PlanResourceChange: %v", err)
			}
			hasExpectedError := false
			for _, diagnostic := range planResp.Diagnostics {
				if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError && strings.Contains(diagnostic.Summary+"\n"+diagnostic.Detail, "must be known during planning") {
					hasExpectedError = true
				}
			}
			if !hasExpectedError {
				t.Fatalf("PlanResourceChange diagnostics = %v, want an explicit unknown-scalar planning error", planResp.Diagnostics)
			}
			// Framework may retain schema replacement paths alongside the error; the diagnostic prevents Apply.
		})
	}
	if calls != 0 {
		t.Fatalf("unknown-scalar planning called the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductProtocolUnknownInstancePropertyChangeFailsDuringPlan(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		t.Errorf("unknown-value planning called %s %s", r.Method, r.URL.Path)
		return http.StatusBadRequest, map[string]interface{}{}
	})
	server, objectType := newProductProtocolServer(t, client)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"instance_properties": productUnitPropertyList(listType, elementType, "region", "cn-hangzhou"),
	})
	nestedUnknown := tftypes.NewValue(listType, []tftypes.Value{
		tftypes.NewValue(elementType, map[string]tftypes.Value{
			"code":  tftypes.NewValue(tftypes.String, "region"),
			"name":  tftypes.NewValue(tftypes.String, nil),
			"value": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		}),
	})
	for name, plannedProperties := range map[string]tftypes.Value{
		"wholeList":   tftypes.NewValue(listType, tftypes.UnknownValue),
		"nestedValue": nestedUnknown,
	} {
		t.Run(name, func(t *testing.T) {
			proposedValue := productUnitValueWithAttribute(t, stateValue, "instance_properties", plannedProperties)
			configValue := productUnitValue(objectType, map[string]tftypes.Value{
				"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
				"instance_properties": plannedProperties,
			})
			planResp, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         productTypeNameForProtocol,
				PriorState:       productProtocolDynamic(t, objectType, stateValue),
				ProposedNewState: productProtocolDynamic(t, objectType, proposedValue),
				Config:           productProtocolDynamic(t, objectType, configValue),
			})
			if err != nil {
				t.Fatalf("PlanResourceChange: %v", err)
			}
			hasExpectedError := false
			for _, diagnostic := range planResp.Diagnostics {
				if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError && strings.Contains(diagnostic.Summary+"\n"+diagnostic.Detail, "must be known during planning") {
					hasExpectedError = true
				}
			}
			if !hasExpectedError {
				t.Fatalf("PlanResourceChange diagnostics = %v, want an explicit unknown-value planning error", planResp.Diagnostics)
			}
			if len(planResp.RequiresReplace) != 0 {
				t.Fatalf("unknown-value plan requires replacement: %v", planResp.RequiresReplace)
			}
		})
	}
	if calls != 0 {
		t.Fatalf("unknown-value planning called the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductUpdateRejectsInPlaceChange(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "Other_share"),
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
	}, resp)

	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "not supported") {
		t.Fatalf("Update diagnostics = %v, want an explicit unsupported error", resp.Diagnostics)
	}
	if calls != 0 {
		t.Fatalf("Update called the API %d times", calls)
	}
}

func TestUnitPaiWorkspaceProductUpdateOnlyTimeoutsPreservesOrderState(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_id":   tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
		"is_purchased": tftypes.NewValue(tftypes.Bool, true),
		"purchase_url": tftypes.NewValue(tftypes.String, "https://example.invalid/pai"),
	})
	timeoutType := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	planValue := productUnitValueWithAttribute(t, stateValue, "timeouts", tftypes.NewValue(timeoutType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, "10m"),
		"read":   tftypes.NewValue(tftypes.String, "11m"),
	}))
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("timeout-only Update returned diagnostics: %v", resp.Diagnostics)
	}
	if calls != 0 {
		t.Fatalf("timeout-only Update called the API %d times", calls)
	}
	if got := productUnitStateString(t, resp.State, "id"); got != "PAI_share" {
		t.Fatalf("id = %q, want the original order identity", got)
	}
	if got := productUnitStateString(t, resp.State, "purchase_url"); got != "https://example.invalid/pai" {
		t.Fatalf("purchase_url = %q, want catalog state preserved", got)
	}
	if !productUnitStateBool(t, resp.State, "is_purchased") {
		t.Fatalf("is_purchased = false, want catalog state preserved")
	}
	var updatedTimeouts timeouts.Value
	if diags := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &updatedTimeouts); diags.HasError() {
		t.Fatalf("reading updated timeouts: %v", diags)
	}
	if got, diags := updatedTimeouts.Read(context.Background(), 2*time.Minute); diags.HasError() || got != 11*time.Minute {
		t.Fatalf("updated read timeout = %s, diagnostics = %v", got, diags)
	}
}

func productUnitProperty(elementType tftypes.Object, code, value string) tftypes.Value {
	return tftypes.NewValue(elementType, map[string]tftypes.Value{
		"code":  tftypes.NewValue(tftypes.String, code),
		"name":  tftypes.NewValue(tftypes.String, nil),
		"value": tftypes.NewValue(tftypes.String, value),
	})
}

func productUnitPropertyList(listType tftypes.List, elementType tftypes.Object, code, value string) tftypes.Value {
	return tftypes.NewValue(listType, []tftypes.Value{productUnitProperty(elementType, code, value)})
}

func TestUnitPaiWorkspaceProductDeleteDoesNotCallAPI(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	stateValue := productUnitValue(objectType, map[string]tftypes.Value{
		"id":           tftypes.NewValue(tftypes.String, "PAI_share"),
		"product_code": tftypes.NewValue(tftypes.String, "PAI_share"),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v", resp.Diagnostics)
	}
	if resp.Diagnostics.WarningsCount() == 0 {
		t.Fatalf("Delete returned no warning that the order remains active")
	}
	if calls != 0 {
		t.Fatalf("Delete called the API %d times; the service has no cancel operation", calls)
	}
}

func TestUnitPaiWorkspaceProductRejectsEmptyInstanceProperty(t *testing.T) {
	calls := 0
	client := productUnitClient(t, func(w http.ResponseWriter, r *http.Request) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{"ProductIds": []interface{}{"PAI_share"}}
	})
	r := productUnitResource(t, client)
	resourceSchema, objectType := productUnitSchema(t, r)
	listType := objectType.AttributeTypes["instance_properties"].(tftypes.List)
	elementType := listType.ElementType.(tftypes.Object)
	element := tftypes.NewValue(elementType, map[string]tftypes.Value{
		"code":  tftypes.NewValue(tftypes.String, nil),
		"name":  tftypes.NewValue(tftypes.String, nil),
		"value": tftypes.NewValue(tftypes.String, nil),
	})
	planValue := productUnitValue(objectType, map[string]tftypes.Value{
		"product_code":        tftypes.NewValue(tftypes.String, "PAI_share"),
		"charge_type":         tftypes.NewValue(tftypes.String, "POSTPAY"),
		"order_type":          tftypes.NewValue(tftypes.String, "BUY"),
		"instance_properties": tftypes.NewValue(listType, []tftypes.Value{element}),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create admitted an empty instance_properties element")
	}
	if calls != 0 {
		t.Fatalf("an invalid instance property reached the API %d times", calls)
	}
}

const productTypeNameForProtocol = "alicloud_pai_workspace_product"

type productProtocolProvider struct {
	client *tfclient.AliyunClient
}

func (p *productProtocolProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *productProtocolProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *productProtocolProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *productProtocolProvider) Resources(ctx context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{paiworkspace.NewProductResource}
}

func (p *productProtocolProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return nil
}

func newProductProtocolServer(t *testing.T, client *tfclient.AliyunClient) (tfprotov5.ProviderServer, tftypes.Object) {
	t.Helper()
	r := productUnitResource(t, client)
	_, objectType := productUnitSchema(t, r)
	server := providerserver.NewProtocol5(&productProtocolProvider{client: client})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	providerConfig := tftypes.NewValue(providerType, map[string]tftypes.Value{})
	config, err := tfprotov5.NewDynamicValue(providerType, providerConfig)
	if err != nil {
		t.Fatalf("encoding provider config: %v", err)
	}
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatalf("ConfigureProvider: %v", err)
	}
	productProtocolRequireNoError(t, "ConfigureProvider", resp.Diagnostics)
	return server, objectType
}

func productProtocolDynamic(t *testing.T, objectType tftypes.Object, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(objectType, value)
	if err != nil {
		t.Fatalf("encoding resource value: %v", err)
	}
	return &dynamic
}

func productProtocolValue(t *testing.T, objectType tftypes.Object, dynamic *tfprotov5.DynamicValue) tftypes.Value {
	t.Helper()
	if dynamic == nil {
		t.Fatal("protocol response carried no resource value")
	}
	value, err := dynamic.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding resource value: %v", err)
	}
	return value
}

func productProtocolRequireNoError(t *testing.T, operation string, diagnostics []*tfprotov5.Diagnostic) {
	t.Helper()
	for _, diagnostic := range diagnostics {
		if diagnostic != nil && diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("%s: %s: %s", operation, diagnostic.Summary, diagnostic.Detail)
		}
	}
}

func productUnitEmptyProtocolList(value tftypes.Value) (bool, error) {
	if value.IsNull() {
		return true, nil
	}
	var elements []tftypes.Value
	if err := value.As(&elements); err != nil {
		return false, err
	}
	return len(elements) == 0, nil
}

func productUnitValueWithAttribute(t *testing.T, value tftypes.Value, name string, attribute tftypes.Value) tftypes.Value {
	t.Helper()
	objectType := value.Type().(tftypes.Object)
	attributes := map[string]tftypes.Value{}
	if err := value.As(&attributes); err != nil {
		t.Fatalf("reading resource attributes: %v", err)
	}
	attributes[name] = attribute
	return tftypes.NewValue(objectType, attributes)
}

func productUnitClient(t *testing.T, handler func(w http.ResponseWriter, r *http.Request) (int, interface{})) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status, body := handler(w, r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
		}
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
	client, err := tfclient.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	// The ROA request path lower-cases the product code before resolving the endpoint.
	endpoints.Store("aiworkspace", endpoint)
	return client
}

func productUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := paiworkspace.NewProductResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func productUnitSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var resp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", resp.Diagnostics)
	}
	objectType, ok := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", resp.Schema.Type().TerraformType(ctx))
	}
	return resp.Schema, objectType
}

func productUnitValue(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

func productUnitFirstProduct(body map[string]interface{}) (map[string]interface{}, bool) {
	products, ok := body["Products"].([]interface{})
	if !ok || len(products) == 0 {
		return nil, false
	}
	product, ok := products[0].(map[string]interface{})
	return product, ok
}

func productUnitStateString(t *testing.T, state tfsdk.State, name string) string {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func productUnitStateBool(t *testing.T, state tfsdk.State, name string) bool {
	t.Helper()
	var value types.Bool
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value.ValueBool()
}

func productUnitStateInt64(t *testing.T, state tfsdk.State, name string) int64 {
	t.Helper()
	var value types.Int64
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value.ValueInt64()
}

func productUnitStateStringIsNull(t *testing.T, state tfsdk.State, name string) bool {
	t.Helper()
	var value types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value.IsNull()
}

func productUnitStateBoolIsNull(t *testing.T, state tfsdk.State, name string) bool {
	t.Helper()
	var value types.Bool
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value.IsNull()
}

func productUnitStateInt64IsNull(t *testing.T, state tfsdk.State, name string) bool {
	t.Helper()
	var value types.Int64
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value.IsNull()
}
