package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const unknownThreatDetectStrategyResourceId = "alicloud_threat_detection_unknown_threat_detect_strategy.default"

// ---- acceptance test ----

// TestAccAliCloudThreatDetectionUnknownThreatDetectStrategy_basic covers the
// create/read/update/delete lifecycle of the strategy. The strategy requires
// Agentic-EDR to be purchased and activated on the test account; without it
// CreateUnknownThreatDetectStrategy returns EdrSaleAdmissionDenied.
func TestAccAliCloudThreatDetectionUnknownThreatDetectStrategy_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-hangzhou"
	}
	name := fmt.Sprintf("tf-testacc%sutds%d", region, rand)
	updatedName := name + "-updated"
	assetSelectionType := fmt.Sprintf("UNKNOWN_THREAT_DETECT_CONFIG_tf%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		IDRefreshName:            unknownThreatDetectStrategyResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckUnknownThreatDetectStrategyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccUnknownThreatDetectStrategyBasicConfig(name, assetSelectionType),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "name", name),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "asset_selection_type", assetSelectionType),
					resource.TestCheckResourceAttrSet(unknownThreatDetectStrategyResourceId, "id"),
					resource.TestCheckResourceAttrSet(unknownThreatDetectStrategyResourceId, "machine_count"),
				),
			},
			{
				ResourceName:      unknownThreatDetectStrategyResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccUnknownThreatDetectStrategyCompleteConfig(name, assetSelectionType, "hash", 1, 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(unknownThreatDetectStrategyResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "name", name),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "study_mode", "hash"),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "duration_days_after_init", "1"),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "duration_days_after_stop", "2"),
				),
			},
			{
				ResourceName:            unknownThreatDetectStrategyResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccUnknownThreatDetectStrategyCompleteConfig(updatedName, assetSelectionType, "path", 3, 5),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(unknownThreatDetectStrategyResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "study_mode", "path"),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "duration_days_after_init", "3"),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "duration_days_after_stop", "5"),
				),
			},
			{
				ResourceName:            unknownThreatDetectStrategyResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Resetting study_mode and the learn windows to the basic values must
				// converge through an in-place update.
				Config: testAccUnknownThreatDetectStrategyBasicConfig(updatedName, assetSelectionType),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(unknownThreatDetectStrategyResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "name", updatedName),
					resource.TestCheckResourceAttrSet(unknownThreatDetectStrategyResourceId, "id"),
				),
			},
			{
				ResourceName:      unknownThreatDetectStrategyResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudThreatDetectionUnknownThreatDetectStrategy_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-hangzhou"
	}
	name := fmt.Sprintf("tf-testacc%sutdsc%d", region, rand)
	updatedName := name + "-updated"
	assetSelectionType := fmt.Sprintf("UNKNOWN_THREAT_DETECT_CONFIG_tfc%d", rand)
	replacementAssetSelectionType := assetSelectionType + "_replacement"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		IDRefreshName:            unknownThreatDetectStrategyResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckUnknownThreatDetectStrategyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccUnknownThreatDetectStrategyCompleteConfig(name, assetSelectionType, "path", 7, 3),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "name", name),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "asset_selection_type", assetSelectionType),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "study_mode", "path"),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "duration_days_after_init", "7"),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "duration_days_after_stop", "3"),
					resource.TestCheckResourceAttrSet(unknownThreatDetectStrategyResourceId, "id"),
					resource.TestCheckResourceAttrSet(unknownThreatDetectStrategyResourceId, "machine_count"),
				),
			},
			{
				ResourceName:            unknownThreatDetectStrategyResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccUnknownThreatDetectStrategyCompleteConfig(updatedName, assetSelectionType, "hash", 14, 5),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(unknownThreatDetectStrategyResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "study_mode", "hash"),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "duration_days_after_init", "14"),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "duration_days_after_stop", "5"),
				),
			},
			{
				ResourceName:            unknownThreatDetectStrategyResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccUnknownThreatDetectStrategyCompleteConfig(updatedName, replacementAssetSelectionType, "hash", 14, 5),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(unknownThreatDetectStrategyResourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(unknownThreatDetectStrategyResourceId, "asset_selection_type", replacementAssetSelectionType),
					resource.TestCheckResourceAttrSet(unknownThreatDetectStrategyResourceId, "id"),
				),
			},
			{
				ResourceName:            unknownThreatDetectStrategyResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func testAccUnknownThreatDetectStrategyBasicConfig(name, assetSelectionType string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_unknown_threat_detect_strategy" "default" {
  name                      = var.name
  asset_selection_type      = "%s"
  study_mode                = "hash"
  duration_days_after_init  = 7
  duration_days_after_stop  = 7
}
`, name, assetSelectionType)
}

func testAccUnknownThreatDetectStrategyCompleteConfig(name, assetSelectionType, studyMode string, initDays, stopDays int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_unknown_threat_detect_strategy" "default" {
  name                      = var.name
  asset_selection_type      = "%s"
  study_mode                = "%s"
  duration_days_after_init  = %d
  duration_days_after_stop  = %d

  timeouts {
    create = "6m"
    read   = "4m"
    update = "6m"
    delete = "6m"
  }
}
`, name, assetSelectionType, studyMode, initDays, stopDays)
}

func testAccCheckUnknownThreatDetectStrategyDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	return checkUnknownThreatDetectStrategyDestroyed(s, func(id string) error {
		_, err := threatdetection.NewService(client).DescribeUnknownThreatDetectStrategy(id)
		return err
	})
}

// checkUnknownThreatDetectStrategyDestroyed accepts only the NotFound that
// DescribeUnknownThreatDetectStrategy constructs itself. A permission or other
// non-404 failure whose message contains "NotFound" must surface as a cleanup
// failure instead of pretending the strategy was deleted.
func checkUnknownThreatDetectStrategyDestroyed(s *terraform.State, describe func(string) error) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_unknown_threat_detect_strategy" {
			continue
		}
		err := describe(rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("strategy %s still exists", rs.Primary.ID)
		}
		if errs.IsProviderNotFound(err) {
			continue
		}
		return fmt.Errorf("describing strategy %s failed: %s", rs.Primary.ID, err)
	}
	return nil
}

// ---- unit test scaffolding ----

type unknownThreatDetectStrategyRecorder struct {
	mu      sync.Mutex
	actions []string
	forms   []url.Values
}

func (r *unknownThreatDetectStrategyRecorder) record(action string, form url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actions = append(r.actions, action)
	r.forms = append(r.forms, form)
}

func (r *unknownThreatDetectStrategyRecorder) actionList() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.actions...)
}

func (r *unknownThreatDetectStrategyRecorder) formsByAction(action string) []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []url.Values
	for i, recorded := range r.actions {
		if recorded == action {
			result = append(result, r.forms[i])
		}
	}
	return result
}

func unknownThreatDetectStrategyTestClient(t *testing.T, handler func(action string, form url.Values) (int, interface{})) (*tfclient.AliyunClient, *unknownThreatDetectStrategyRecorder) {
	t.Helper()
	recorder := &unknownThreatDetectStrategyRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		action := r.Form.Get("Action")
		recorder.record(action, r.Form)
		status, body := handler(action, r.Form)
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
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("sas", endpoint)
	return client, recorder
}

func newUnknownThreatDetectStrategyUnitResource(t *testing.T, apiClient *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := threatdetection.NewUnknownThreatDetectStrategyResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func unknownThreatDetectStrategySchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}

func unknownThreatDetectStrategyValue(objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func unknownThreatDetectStrategyBaseOverrides() map[string]tftypes.Value {
	return map[string]tftypes.Value{
		"name":                 tftypes.NewValue(tftypes.String, "test-strategy"),
		"asset_selection_type": tftypes.NewValue(tftypes.String, "UNKNOWN_THREAT_DETECT_CONFIG_test"),
	}
}

func unknownThreatDetectStrategyCreatePlanValue(t *testing.T, r fwresource.Resource, extra map[string]tftypes.Value) (fwschema.Schema, tftypes.Value) {
	t.Helper()
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	overrides := unknownThreatDetectStrategyBaseOverrides()
	overrides["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	for name, value := range extra {
		overrides[name] = value
	}
	return resourceSchema, unknownThreatDetectStrategyValue(objType, overrides)
}

func unknownThreatDetectStrategyStateString(t *testing.T, state tfsdk.State, name string) string {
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

func unknownThreatDetectStrategyStateInt64(t *testing.T, state tfsdk.State, name string) string {
	t.Helper()
	var value types.Int64
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return fmt.Sprint(value.ValueInt64())
}

func unknownThreatDetectStrategyStrategyResponse(id interface{}, name, assetSelectionType string, extras map[string]interface{}) map[string]interface{} {
	item := map[string]interface{}{
		"Id":                 id,
		"Name":               name,
		"AssetSelectionType": assetSelectionType,
	}
	for k, v := range extras {
		item[k] = v
	}
	return map[string]interface{}{
		"Data":     []interface{}{item},
		"PageInfo": map[string]interface{}{"CurrentPage": 1, "PageSize": 100, "Count": 1, "TotalCount": 1},
	}
}

func unknownThreatDetectStrategyRawTimeouts(t *testing.T, objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, attrType := range timeoutsType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(timeoutsType, values)
}

func TestUnitUnknownThreatDetectStrategyTimeouts(t *testing.T) {
	ctx := context.Background()
	r := threatdetection.NewUnknownThreatDetectStrategyResource()
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	if _, ok := resourceSchema.Blocks["timeouts"]; !ok {
		t.Fatal("schema must declare the official timeouts block")
	}
	attributeTypes := map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
	for name, value := range map[string]timeouts.Value{
		"null":    {Object: types.ObjectNull(attributeTypes)},
		"unknown": {Object: types.ObjectUnknown(attributeTypes)},
	} {
		t.Run(name, func(t *testing.T) {
			if got, diags := value.Create(ctx, 5*time.Minute); diags.HasError() || got != 5*time.Minute {
				t.Fatalf("create timeout = %s, diags = %v", got, diags)
			}
			if got, diags := value.Read(ctx, 3*time.Minute); diags.HasError() || got != 3*time.Minute {
				t.Fatalf("read timeout = %s, diags = %v", got, diags)
			}
			if got, diags := value.Update(ctx, 5*time.Minute); diags.HasError() || got != 5*time.Minute {
				t.Fatalf("update timeout = %s, diags = %v", got, diags)
			}
			if got, diags := value.Delete(ctx, 5*time.Minute); diags.HasError() || got != 5*time.Minute {
				t.Fatalf("delete timeout = %s, diags = %v", got, diags)
			}
		})
	}

	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{}
	})
	configuredResource := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	_, planValue := unknownThreatDetectStrategyCreatePlanValue(t, configuredResource, map[string]tftypes.Value{
		"timeouts": unknownThreatDetectStrategyRawTimeouts(t, objType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, "not-a-duration"),
		}),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}
	configuredResource.Create(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("an invalid configured timeout must fail Create")
	}
	if actions := recorder.actionList(); len(actions) != 0 {
		t.Fatalf("an invalid timeout must fail before any API request, got %v", actions)
	}
}

// ---- Q-2: schema enum ----

func TestUnitUnknownThreatDetectStrategySchemaEnum(t *testing.T) {
	r := threatdetection.NewUnknownThreatDetectStrategyResource()
	resourceSchema, _ := unknownThreatDetectStrategySchemaAndType(t, r)
	studyMode, ok := resourceSchema.Attributes["study_mode"].(fwschema.StringAttribute)
	if !ok {
		t.Fatalf("study_mode attribute is %T, want schema.StringAttribute", resourceSchema.Attributes["study_mode"])
	}
	rejected := func(value string) bool {
		var resp validator.StringResponse
		for _, v := range studyMode.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("study_mode"),
				ConfigValue: types.StringValue(value),
			}, &resp)
		}
		return resp.Diagnostics.HasError()
	}
	for _, value := range []string{"hash", "path"} {
		if rejected(value) {
			t.Fatalf("%s must be accepted", value)
		}
	}
	for _, value := range []string{"Hash", "other", ""} {
		if !rejected(value) {
			t.Fatalf("%q must be rejected", value)
		}
	}
}

func TestUnitUnknownThreatDetectStrategySchemaNonEmpty(t *testing.T) {
	r := threatdetection.NewUnknownThreatDetectStrategyResource()
	resourceSchema, _ := unknownThreatDetectStrategySchemaAndType(t, r)
	validValues := map[string]string{
		"name":                 "test-strategy",
		"asset_selection_type": "UNKNOWN_THREAT_DETECT_CONFIG_test",
	}
	for name, valid := range validValues {
		attribute, ok := resourceSchema.Attributes[name].(fwschema.StringAttribute)
		if !ok {
			t.Fatalf("%s attribute is %T, want schema.StringAttribute", name, resourceSchema.Attributes[name])
		}
		rejected := func(value string) bool {
			var resp validator.StringResponse
			for _, v := range attribute.Validators {
				v.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root(name),
					ConfigValue: types.StringValue(value),
				}, &resp)
			}
			return resp.Diagnostics.HasError()
		}
		if !rejected("") {
			t.Fatalf("%s empty string must be rejected", name)
		}
		if rejected(valid) {
			t.Fatalf("%s=%q must be accepted", name, valid)
		}
	}
}

type unknownThreatDetectStrategyProtocolProvider struct {
	client *tfclient.AliyunClient
}

func (p *unknownThreatDetectStrategyProtocolProvider) Metadata(_ context.Context, _ fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *unknownThreatDetectStrategyProtocolProvider) Schema(_ context.Context, _ fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{Attributes: map[string]providerschema.Attribute{
		"region": providerschema.StringAttribute{Optional: true},
	}}
}

func (p *unknownThreatDetectStrategyProtocolProvider) Configure(_ context.Context, _ fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *unknownThreatDetectStrategyProtocolProvider) Resources(context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{threatdetection.NewUnknownThreatDetectStrategyResource}
}

func (p *unknownThreatDetectStrategyProtocolProvider) DataSources(context.Context) []func() fwdatasource.DataSource {
	return nil
}

func TestUnitUnknownThreatDetectStrategyValidateResourceConfig(t *testing.T) {
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"RequestId": "unexpected"}
	})
	server := providerserver.NewProtocol5(&unknownThreatDetectStrategyProtocolProvider{client: apiClient})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"region": tftypes.String}}
	providerConfig, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{
		"region": tftypes.NewValue(tftypes.String, "cn-hangzhou"),
	}))
	if err != nil {
		t.Fatalf("encoding provider configuration: %v", err)
	}
	configureResp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &providerConfig})
	if err != nil {
		t.Fatalf("ConfigureProvider: %v", err)
	}
	for _, diagnostic := range configureResp.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("ConfigureProvider: %s: %s", diagnostic.Summary, diagnostic.Detail)
		}
	}

	r := threatdetection.NewUnknownThreatDetectStrategyResource()
	_, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	config := func(overrides map[string]tftypes.Value) *tfprotov5.DynamicValue {
		values := map[string]tftypes.Value{
			"id":                       tftypes.NewValue(tftypes.String, nil),
			"name":                     tftypes.NewValue(tftypes.String, "test-strategy"),
			"asset_selection_type":     tftypes.NewValue(tftypes.String, "UNKNOWN_THREAT_DETECT_CONFIG_test"),
			"study_mode":               tftypes.NewValue(tftypes.String, "hash"),
			"duration_days_after_init": tftypes.NewValue(tftypes.Number, int64(7)),
			"duration_days_after_stop": tftypes.NewValue(tftypes.Number, int64(7)),
			"machine_count":            tftypes.NewValue(tftypes.Number, nil),
			"timeouts":                 unknownThreatDetectStrategyRawTimeouts(t, objType, nil),
		}
		for name, value := range overrides {
			values[name] = value
		}
		encoded, err := tfprotov5.NewDynamicValue(objType, tftypes.NewValue(objType, values))
		if err != nil {
			t.Fatalf("encoding resource configuration: %v", err)
		}
		return &encoded
	}

	cases := map[string]struct {
		overrides map[string]tftypes.Value
		wantError bool
	}{
		"valid":               {},
		"emptyName":           {overrides: map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "")}, wantError: true},
		"emptyAssetSelection": {overrides: map[string]tftypes.Value{"asset_selection_type": tftypes.NewValue(tftypes.String, "")}, wantError: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			resp, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
				TypeName: "alicloud_threat_detection_unknown_threat_detect_strategy",
				Config:   config(c.overrides),
			})
			if err != nil {
				t.Fatalf("ValidateResourceTypeConfig: %v", err)
			}
			hasError := false
			for _, diagnostic := range resp.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					hasError = true
				}
			}
			if hasError != c.wantError {
				t.Fatalf("ValidateResourceTypeConfig(%s) error = %t, want %t: %v", name, hasError, c.wantError, resp.Diagnostics)
			}
		})
	}
	if actions := recorder.actionList(); len(actions) != 0 {
		t.Fatalf("validate-phase rejection must not send API requests, got %v", actions)
	}
}

// ---- Q-3: create request shape ----

func TestUnitUnknownThreatDetectStrategyCreateRequestShape(t *testing.T) {
	cases := map[string]struct {
		studyMode     tftypes.Value
		initDays      tftypes.Value
		stopDays      tftypes.Value
		wantStudy     string
		wantInit      string
		wantStop      string
		expectNoStudy bool
	}{
		"allSet": {
			studyMode: tftypes.NewValue(tftypes.String, "hash"),
			initDays:  tftypes.NewValue(tftypes.Number, int64(1)),
			stopDays:  tftypes.NewValue(tftypes.Number, int64(2)),
			wantStudy: "hash", wantInit: "1", wantStop: "2",
		},
		"onlyRequired": {
			studyMode:     tftypes.NewValue(tftypes.String, nil),
			initDays:      tftypes.NewValue(tftypes.Number, nil),
			stopDays:      tftypes.NewValue(tftypes.Number, nil),
			expectNoStudy: true,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
				switch action {
				case "CreateUnknownThreatDetectStrategy":
					return http.StatusOK, map[string]interface{}{"Id": float64(123456)}
				case "ListUnknownThreatDetectStrategy":
					if form.Get("CurrentPage") != "1" {
						return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
					}
					return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(123456), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", map[string]interface{}{
						"StudyMode":             c.wantStudy,
						"DurationDaysAfterInit": float64(1),
						"DurationDaysAfterStop": float64(2),
						"MachineCount":          float64(0),
					})
				}
				return http.StatusOK, map[string]interface{}{}
			})
			r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
			resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, map[string]tftypes.Value{
				"study_mode":               c.studyMode,
				"duration_days_after_init": c.initDays,
				"duration_days_after_stop": c.stopDays,
			})
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), req, resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}
			createForms := recorder.formsByAction("CreateUnknownThreatDetectStrategy")
			if len(createForms) != 1 {
				t.Fatalf("expected one Create call, got %v", recorder.actionList())
			}
			form := createForms[0]
			if form.Get("Name") != "test-strategy" {
				t.Fatalf("Name = %q", form.Get("Name"))
			}
			if form.Get("AssetSelectionType") != "UNKNOWN_THREAT_DETECT_CONFIG_test" {
				t.Fatalf("AssetSelectionType = %q", form.Get("AssetSelectionType"))
			}
			if c.expectNoStudy && form.Get("StudyMode") != "" {
				t.Fatalf("StudyMode must not be sent when unset, got %q", form.Get("StudyMode"))
			}
			if c.wantStudy != "" && form.Get("StudyMode") != c.wantStudy {
				t.Fatalf("StudyMode = %q, want %q", form.Get("StudyMode"), c.wantStudy)
			}
			if c.wantInit != "" && form.Get("DurationDaysAfterInit") != c.wantInit {
				t.Fatalf("DurationDaysAfterInit = %q, want %q", form.Get("DurationDaysAfterInit"), c.wantInit)
			}
			if c.wantStop != "" && form.Get("DurationDaysAfterStop") != c.wantStop {
				t.Fatalf("DurationDaysAfterStop = %q, want %q", form.Get("DurationDaysAfterStop"), c.wantStop)
			}
			if c.expectNoStudy {
				for _, name := range []string{"StudyMode", "DurationDaysAfterInit", "DurationDaysAfterStop"} {
					if form.Get(name) != "" {
						t.Fatalf("%s must not be sent when unset, got %q", name, form.Get(name))
					}
				}
			}
			if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "123456" {
				t.Fatalf("id = %q, want 123456", got)
			}
		})
	}
}

func TestUnitUnknownThreatDetectStrategyCreateNumericId(t *testing.T) {
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			return http.StatusOK, map[string]interface{}{"Id": float64(1189784)}
		case "ListUnknownThreatDetectStrategy":
			if form.Get("CurrentPage") != "1" {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
			}
			return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(1189784), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", nil)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, nil)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "1189784" {
		t.Fatalf("id = %q, want canonical 1189784", got)
	}
	sawIdFilter := false
	for _, form := range recorder.formsByAction("ListUnknownThreatDetectStrategy") {
		if form.Get("Id") == "1189784" {
			sawIdFilter = true
		}
	}
	if !sawIdFilter {
		t.Fatalf("the read-back must filter by the canonical Id 1189784, got %v", recorder.actionList())
	}
}

func TestUnitUnknownThreatDetectStrategyWireInt64Identity(t *testing.T) {
	const targetId = "9007199254740993"
	deleted := false
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			return http.StatusOK, json.RawMessage(`{"Id":9007199254740993}`)
		case "ListUnknownThreatDetectStrategy":
			if deleted {
				return http.StatusOK, json.RawMessage(`{"Data":[],"PageInfo":{"CurrentPage":1,"PageSize":100,"Count":0,"TotalCount":1}}`)
			}
			return http.StatusOK, json.RawMessage(`{"Data":[{"Id":9007199254740992,"Name":"adjacent-decoy","AssetSelectionType":"UNKNOWN_THREAT_DETECT_CONFIG_decoy","StudyMode":"path","DurationDaysAfterInit":3,"DurationDaysAfterStop":5,"MachineCount":111},{"Id":9007199254740993,"Name":"test-strategy","AssetSelectionType":"UNKNOWN_THREAT_DETECT_CONFIG_test","StudyMode":"hash","DurationDaysAfterInit":7,"DurationDaysAfterStop":14,"MachineCount":222}],"PageInfo":{"CurrentPage":1,"PageSize":100,"Count":2,"TotalCount":2}}`)
		case "DeleteUnknownThreatDetectStrategy":
			deleted = true
			return http.StatusOK, map[string]interface{}{"RequestId": "deleted"}
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, map[string]tftypes.Value{
		"study_mode":               tftypes.NewValue(tftypes.String, "hash"),
		"duration_days_after_init": tftypes.NewValue(tftypes.Number, int64(7)),
		"duration_days_after_stop": tftypes.NewValue(tftypes.Number, int64(14)),
	})
	createReq := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), createReq, createResp)

	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", createResp.Diagnostics)
	}
	if got := unknownThreatDetectStrategyStateString(t, createResp.State, "id"); got != targetId {
		t.Fatalf("id = %q, want exact wire Id %s", got, targetId)
	}
	if got := unknownThreatDetectStrategyStateInt64(t, createResp.State, "machine_count"); got != "222" {
		t.Fatalf("machine_count = %q, want the target strategy value 222", got)
	}
	listForms := recorder.formsByAction("ListUnknownThreatDetectStrategy")
	if len(listForms) == 0 || listForms[0].Get("Id") != targetId {
		t.Fatalf("read-back must filter by exact wire Id %s, got %v", targetId, listForms)
	}

	deleteReq := fwresource.DeleteRequest{State: createResp.State}
	deleteResp := &fwresource.DeleteResponse{State: createResp.State}
	r.Delete(context.Background(), deleteReq, deleteResp)

	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v", deleteResp.Diagnostics)
	}
	deleteForms := recorder.formsByAction("DeleteUnknownThreatDetectStrategy")
	if len(deleteForms) != 1 || deleteForms[0].Get("IdList.1") != targetId {
		t.Fatalf("Delete must target only exact wire Id %s, got %v", targetId, deleteForms)
	}
}

// ---- Q-4: read valid response mapping ----

func TestUnitUnknownThreatDetectStrategyReadValidResponse(t *testing.T) {
	apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(42), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", map[string]interface{}{
			"StudyMode":             "path",
			"DurationDaysAfterInit": float64(3),
			"DurationDaysAfterStop": float64(5),
			"MachineCount":          float64(10),
		})
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	stateValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "42"),
		"timeouts": unknownThreatDetectStrategyRawTimeouts(t, objType, map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, "6m"),
			"read":   tftypes.NewValue(tftypes.String, "4m"),
			"update": tftypes.NewValue(tftypes.String, "7m"),
			"delete": tftypes.NewValue(tftypes.String, "8m"),
		}),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", readResp.Diagnostics)
	}
	if got := unknownThreatDetectStrategyStateString(t, readResp.State, "name"); got != "test-strategy" {
		t.Fatalf("name = %q", got)
	}
	if got := unknownThreatDetectStrategyStateString(t, readResp.State, "asset_selection_type"); got != "UNKNOWN_THREAT_DETECT_CONFIG_test" {
		t.Fatalf("asset_selection_type = %q", got)
	}
	if got := unknownThreatDetectStrategyStateString(t, readResp.State, "study_mode"); got != "path" {
		t.Fatalf("study_mode = %q", got)
	}
	if got := unknownThreatDetectStrategyStateInt64(t, readResp.State, "duration_days_after_init"); got != "3" {
		t.Fatalf("duration_days_after_init = %q", got)
	}
	if got := unknownThreatDetectStrategyStateInt64(t, readResp.State, "machine_count"); got != "10" {
		t.Fatalf("machine_count = %q", got)
	}
	var timeoutState timeouts.Value
	if diags := readResp.State.GetAttribute(context.Background(), path.Root("timeouts"), &timeoutState); diags.HasError() {
		t.Fatalf("reading preserved timeouts: %v", diags)
	}
	if got, diags := timeoutState.Create(context.Background(), time.Minute); diags.HasError() || got != 6*time.Minute {
		t.Fatalf("create timeout = %s, diags = %v, want preserved 6m", got, diags)
	}
	if got, diags := timeoutState.Read(context.Background(), time.Minute); diags.HasError() || got != 4*time.Minute {
		t.Fatalf("read timeout = %s, diags = %v, want preserved 4m", got, diags)
	}
	if got, diags := timeoutState.Update(context.Background(), time.Minute); diags.HasError() || got != 7*time.Minute {
		t.Fatalf("update timeout = %s, diags = %v, want preserved 7m", got, diags)
	}
	if got, diags := timeoutState.Delete(context.Background(), time.Minute); diags.HasError() || got != 8*time.Minute {
		t.Fatalf("delete timeout = %s, diags = %v, want preserved 8m", got, diags)
	}
}

// ---- Q-4b: import/refresh normalizes a numeric-but-non-canonical Id ----

func TestUnitUnknownThreatDetectStrategyReadNormalizesImportId(t *testing.T) {
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(42), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", map[string]interface{}{
			"StudyMode":             "hash",
			"DurationDaysAfterInit": float64(7),
			"DurationDaysAfterStop": float64(7),
		})
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	stateValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "0042"),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read of a non-canonical but equal Id must succeed: %v", readResp.Diagnostics)
	}
	if got := unknownThreatDetectStrategyStateString(t, readResp.State, "id"); got != "42" {
		t.Fatalf("id = %q, want canonical 42", got)
	}
	sawCanonicalFilter := false
	for _, form := range recorder.formsByAction("ListUnknownThreatDetectStrategy") {
		if form.Get("Id") == "42" {
			sawCanonicalFilter = true
		}
	}
	if !sawCanonicalFilter {
		t.Fatalf("refresh must filter by the canonical Id 42, got %v", recorder.actionList())
	}
	var importedState timeouts.Value
	if diags := readResp.State.GetAttribute(context.Background(), path.Root("timeouts"), &importedState); diags.HasError() {
		t.Fatalf("reading imported timeouts: %v", diags)
	}
	if got, diags := importedState.Create(context.Background(), 5*time.Minute); diags.HasError() || got != 5*time.Minute {
		t.Fatalf("imported create timeout = %s, diags = %v", got, diags)
	}
	if got, diags := importedState.Read(context.Background(), 3*time.Minute); diags.HasError() || got != 3*time.Minute {
		t.Fatalf("imported read timeout = %s, diags = %v", got, diags)
	}
	if got, diags := importedState.Update(context.Background(), 5*time.Minute); diags.HasError() || got != 5*time.Minute {
		t.Fatalf("imported update timeout = %s, diags = %v", got, diags)
	}
	if got, diags := importedState.Delete(context.Background(), 5*time.Minute); diags.HasError() || got != 5*time.Minute {
		t.Fatalf("imported delete timeout = %s, diags = %v", got, diags)
	}
}

// ---- Q-5: read rejects missing required fields ----

func TestUnitUnknownThreatDetectStrategyReadRejectsMissingRequired(t *testing.T) {
	for name, item := range map[string]map[string]interface{}{
		"missingName":               {"Id": float64(42), "AssetSelectionType": "cfg"},
		"missingAssetSelectionType": {"Id": float64(42), "Name": "n"},
	} {
		t.Run(name, func(t *testing.T) {
			apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{item}}
			})
			r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
			resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
			stateValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "42"),
			})
			readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			r.Read(context.Background(), readReq, readResp)

			if !readResp.Diagnostics.HasError() {
				t.Fatal("a response missing a required field must fail the read")
			}
		})
	}
}

// ---- Q-6: collection read resolves the target by exact Id ----

func TestUnitUnknownThreatDetectStrategyDescribeIdentity(t *testing.T) {
	target := map[string]interface{}{
		"Id":                 float64(210),
		"Name":               "target",
		"AssetSelectionType": "cfg-target",
	}
	decoy := map[string]interface{}{
		"Id":                 float64(999),
		"Name":               "decoy",
		"AssetSelectionType": "cfg-decoy",
	}
	cases := map[string]struct {
		items        []interface{}
		wantName     string
		wantNotFound bool
	}{
		"decoyFirstTargetSecond": {items: []interface{}{decoy, target}, wantName: "target"},
		"targetFirstDecoySecond": {items: []interface{}{target, decoy}, wantName: "target"},
		"decoyOnly":              {items: []interface{}{decoy}, wantNotFound: true},
		"emptyList":              {items: []interface{}{}, wantNotFound: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
				if form.Get("CurrentPage") != "1" {
					return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
				}
				return http.StatusOK, map[string]interface{}{"Data": c.items}
			})
			object, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")

			if c.wantNotFound {
				if err == nil {
					t.Fatalf("expected NotFound, got object %v", object)
				}
				if !errs.NotFoundError(err) {
					t.Fatalf("expected a NotFound error, got %v", err)
				}
			} else {
				if err != nil {
					t.Fatalf("Describe returned an error: %v", err)
				}
				if got := fmt.Sprint(object["Name"]); got != c.wantName {
					t.Fatalf("resolved Name = %q, want %q", got, c.wantName)
				}
			}
			forms := recorder.formsByAction("ListUnknownThreatDetectStrategy")
			if len(forms) < 1 || forms[0].Get("Id") != "210" {
				t.Fatalf("unexpected Id filter: %v", forms)
			}
		})
	}
}

// ---- F-02: collection read walks pages until the target is found ----

func TestUnitUnknownThreatDetectStrategyDescribePaginates(t *testing.T) {
	pageOne := make([]interface{}, 0, 100)
	for i := 0; i < 100; i++ {
		pageOne = append(pageOne, map[string]interface{}{
			"Id":                 float64(1000 + i),
			"Name":               fmt.Sprintf("decoy-%d", i),
			"AssetSelectionType": "cfg-decoy",
		})
	}
	target := map[string]interface{}{
		"Id":                 float64(210),
		"Name":               "target",
		"AssetSelectionType": "cfg-target",
	}
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch form.Get("CurrentPage") {
		case "1":
			return http.StatusOK, map[string]interface{}{
				"Data":     pageOne,
				"PageInfo": map[string]interface{}{"CurrentPage": 1, "PageSize": 100, "Count": 100, "TotalCount": 101},
			}
		case "2":
			return http.StatusOK, map[string]interface{}{
				"Data":     []interface{}{target},
				"PageInfo": map[string]interface{}{"CurrentPage": 2, "PageSize": 100, "Count": 1, "TotalCount": 101},
			}
		}
		return http.StatusOK, map[string]interface{}{"Data": []interface{}{}}
	})
	object, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")
	if err != nil {
		t.Fatalf("Describe returned an error: %v", err)
	}
	if got := fmt.Sprint(object["Name"]); got != "target" {
		t.Fatalf("resolved Name = %q, want target", got)
	}
	forms := recorder.formsByAction("ListUnknownThreatDetectStrategy")
	if len(forms) != 2 || forms[0].Get("CurrentPage") != "1" || forms[1].Get("CurrentPage") != "2" {
		t.Fatalf("expected two pages walked, got forms %v", forms)
	}
}

func TestUnitUnknownThreatDetectStrategyDescribeUsesReportedPageSize(t *testing.T) {
	pageOne := make([]interface{}, 0, 20)
	for i := 0; i < 20; i++ {
		pageOne = append(pageOne, map[string]interface{}{
			"Id":                 float64(2000 + i),
			"Name":               fmt.Sprintf("decoy-%d", i),
			"AssetSelectionType": "cfg-decoy",
		})
	}
	target := map[string]interface{}{
		"Id":                 float64(210),
		"Name":               "target",
		"AssetSelectionType": "cfg-target",
	}
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch form.Get("CurrentPage") {
		case "1":
			// The service clamps the page size to 20 and reports TotalCount 0;
			// pagination must trust the reported page size, not the requested 100.
			return http.StatusOK, map[string]interface{}{
				"Data":     pageOne,
				"PageInfo": map[string]interface{}{"CurrentPage": 1, "PageSize": 20, "Count": 20, "TotalCount": 0},
			}
		case "2":
			return http.StatusOK, map[string]interface{}{
				"Data":     []interface{}{target},
				"PageInfo": map[string]interface{}{"CurrentPage": 2, "PageSize": 20, "Count": 1, "TotalCount": 0},
			}
		}
		return http.StatusOK, map[string]interface{}{"Data": []interface{}{}}
	})
	object, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")
	if err != nil {
		t.Fatalf("Describe returned an error: %v", err)
	}
	if got := fmt.Sprint(object["Name"]); got != "target" {
		t.Fatalf("resolved Name = %q, want target", got)
	}
	forms := recorder.formsByAction("ListUnknownThreatDetectStrategy")
	if len(forms) != 2 || forms[1].Get("CurrentPage") != "2" {
		t.Fatalf("expected the clamped second page to be read, got forms %v", forms)
	}
}

func TestUnitUnknownThreatDetectStrategyDescribeExhaustsPagesBeforeNotFound(t *testing.T) {
	page := make([]interface{}, 0, 100)
	for i := 0; i < 100; i++ {
		page = append(page, map[string]interface{}{
			"Id":                 float64(3000 + i),
			"Name":               fmt.Sprintf("decoy-%d", i),
			"AssetSelectionType": "cfg-decoy",
		})
	}
	tail := page[:30]
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch form.Get("CurrentPage") {
		case "1":
			return http.StatusOK, map[string]interface{}{
				"Data":     page,
				"PageInfo": map[string]interface{}{"CurrentPage": 1, "PageSize": 100, "Count": 100, "TotalCount": 130},
			}
		case "2":
			return http.StatusOK, map[string]interface{}{
				"Data":     tail,
				"PageInfo": map[string]interface{}{"CurrentPage": 2, "PageSize": 100, "Count": 30, "TotalCount": 130},
			}
		}
		return http.StatusOK, map[string]interface{}{"Data": []interface{}{}}
	})
	_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")
	if err == nil || !errs.NotFoundError(err) {
		t.Fatalf("expected NotFound after exhausting pages, got %v", err)
	}
	forms := recorder.formsByAction("ListUnknownThreatDetectStrategy")
	if len(forms) != 2 || forms[0].Get("CurrentPage") != "1" || forms[1].Get("CurrentPage") != "2" {
		t.Fatalf("expected both full pages to be walked, got forms %v", forms)
	}
}

func TestUnitUnknownThreatDetectStrategyCreateDoesNotRecoverIdWhenResponseLacksId(t *testing.T) {
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			return http.StatusOK, map[string]interface{}{"RequestId": "req-1"}
		case "ListUnknownThreatDetectStrategy":
			return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(777), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", nil)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, nil)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create without a usable $.Id must still report an error")
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("an unverifiable strategy must not be adopted, got id %q", got)
	}
	if forms := recorder.formsByAction("ListUnknownThreatDetectStrategy"); len(forms) != 0 {
		t.Fatalf("missing response identity must not trigger a list-based adoption attempt, got %v", forms)
	}
}

func TestUnitUnknownThreatDetectStrategyCreateRecoverySkipsAmbiguousMatch(t *testing.T) {
	created := false
	apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			created = true
			return http.StatusOK, map[string]interface{}{"RequestId": "req-1"}
		case "ListUnknownThreatDetectStrategy":
			if !created || form.Get("CurrentPage") != "1" {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
			}
			return http.StatusOK, map[string]interface{}{
				"Data": []interface{}{
					map[string]interface{}{"Id": float64(1), "Name": "test-strategy", "AssetSelectionType": "UNKNOWN_THREAT_DETECT_CONFIG_test"},
					map[string]interface{}{"Id": float64(2), "Name": "test-strategy", "AssetSelectionType": "UNKNOWN_THREAT_DETECT_CONFIG_test"},
				},
				"PageInfo": map[string]interface{}{"TotalCount": 2},
			}
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, nil)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create without a usable $.Id must report an error")
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("ambiguous recovery must not adopt an id, got %q", got)
	}
}

func TestUnitUnknownThreatDetectStrategyCreateDoesNotAdoptPreexistingStrategy(t *testing.T) {
	// A strategy that already matched the planned identity before the create must
	// not be taken over when the create outcome is unknown.
	apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "boom"}
		case "ListUnknownThreatDetectStrategy":
			if form.Get("CurrentPage") != "1" {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
			}
			return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(888), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", nil)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, nil)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create on a 5xx response must report an error")
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("an unknown create must not adopt a pre-existing strategy, got id %q", got)
	}
}

func TestUnitUnknownThreatDetectStrategyCreateDoesNotAdoptConcurrentStrategyOnServerError(t *testing.T) {
	created := false
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			created = true
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "boom"}
		case "ListUnknownThreatDetectStrategy":
			if !created || form.Get("CurrentPage") != "1" {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
			}
			return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(888), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", nil)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, nil)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create on a 5xx response must report an error")
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("a concurrent actor's unique new strategy must not be adopted, got id %q", got)
	}
	if forms := recorder.formsByAction("ListUnknownThreatDetectStrategy"); len(forms) != 0 {
		t.Fatalf("an unknown Create outcome must not trigger ownership guessing, got %v", forms)
	}
	if actions := recorder.actionList(); len(actions) != 1 || actions[0] != "CreateUnknownThreatDetectStrategy" {
		t.Fatalf("only the original Create call is allowed, got %v", actions)
	}
}

func TestUnitUnknownThreatDetectStrategyCreateSkipsRecoveryOnTerminalRejection(t *testing.T) {
	for name, status := range map[string]int{
		"badRequest": http.StatusBadRequest,
		"forbidden":  http.StatusForbidden,
	} {
		t.Run(name, func(t *testing.T) {
			apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
				switch action {
				case "CreateUnknownThreatDetectStrategy":
					return status, map[string]interface{}{"Code": "EdrSaleAdmissionDenied", "Message": "not purchased"}
				case "ListUnknownThreatDetectStrategy":
					if form.Get("CurrentPage") != "1" {
						return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
					}
					return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(999), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", nil)
				}
				return http.StatusOK, map[string]interface{}{}
			})
			r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
			resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, nil)
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("Create on a 4xx rejection must report an error")
			}
			if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "" {
				t.Fatalf("a terminal 4xx rejection must not adopt an existing strategy, got id %q", got)
			}
			if forms := recorder.formsByAction("ListUnknownThreatDetectStrategy"); len(forms) != 0 {
				t.Fatalf("a terminal 4xx must not run identity recovery, got forms %v", forms)
			}
		})
	}
}

func TestUnitUnknownThreatDetectStrategyCreateFailurePreservesDeleteTimeout(t *testing.T) {
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			return http.StatusOK, map[string]interface{}{"Id": float64(321)}
		case "ListUnknownThreatDetectStrategy":
			return http.StatusForbidden, map[string]interface{}{"Code": "APINotAuthorize", "Message": "denied"}
		case "DeleteUnknownThreatDetectStrategy":
			return http.StatusNotFound, map[string]interface{}{"Code": "404", "Message": "not found"}
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	planValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
		"id":                       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"name":                     tftypes.NewValue(tftypes.String, "test-strategy"),
		"asset_selection_type":     tftypes.NewValue(tftypes.String, "UNKNOWN_THREAT_DETECT_CONFIG_test"),
		"study_mode":               tftypes.NewValue(tftypes.String, "hash"),
		"duration_days_after_init": tftypes.NewValue(tftypes.Number, int64(7)),
		"duration_days_after_stop": tftypes.NewValue(tftypes.Number, int64(7)),
		"timeouts": unknownThreatDetectStrategyRawTimeouts(t, objType, map[string]tftypes.Value{
			"delete": tftypes.NewValue(tftypes.String, "30m"),
		}),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: unknownThreatDetectStrategyValue(objType, nil)}}

	r.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a non-NotFound readback failure must fail Create")
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "321" {
		t.Fatalf("partial state id = %q, want 321", got)
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "name"); got != "test-strategy" {
		t.Fatalf("partial state name = %q, want the planned value", got)
	}
	var partial timeouts.Value
	if diags := resp.State.GetAttribute(context.Background(), path.Root("timeouts"), &partial); diags.HasError() {
		t.Fatalf("reading partial-state timeouts: %v", diags)
	}
	if got, diags := partial.Delete(context.Background(), 5*time.Minute); diags.HasError() || got != 30*time.Minute {
		t.Fatalf("partial-state delete timeout = %s, diags = %v, want configured 30m", got, diags)
	}

	deleteResp := &fwresource.DeleteResponse{State: resp.State}
	r.Delete(context.Background(), fwresource.DeleteRequest{State: resp.State}, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete using the preserved partial state: %v", deleteResp.Diagnostics)
	}
	if forms := recorder.formsByAction("DeleteUnknownThreatDetectStrategy"); len(forms) != 1 || forms[0].Get("IdList.1") != "321" {
		t.Fatalf("Delete must consume the preserved identity, got %v", forms)
	}
}

func TestUnitUnknownThreatDetectStrategyCreateWaitsForVisibility(t *testing.T) {
	// A create that succeeds but is not immediately listable must be polled
	// instead of treated as a failure on the first empty page.
	created := false
	postCreateLists := 0
	apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CreateUnknownThreatDetectStrategy":
			created = true
			return http.StatusOK, map[string]interface{}{"Id": float64(321)}
		case "ListUnknownThreatDetectStrategy":
			if !created {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
			}
			postCreateLists++
			if postCreateLists < 2 {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
			}
			return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(321), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", nil)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, planValue := unknownThreatDetectStrategyCreatePlanValue(t, r, nil)
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must wait for visibility instead of failing: %v", resp.Diagnostics)
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "id"); got != "321" {
		t.Fatalf("id = %q, want 321", got)
	}
	if postCreateLists < 2 {
		t.Fatalf("the read-back must have polled more than once while the strategy was not yet visible, got %d", postCreateLists)
	}
}

func TestUnitUnknownThreatDetectStrategyDescribeStopsAtPageCap(t *testing.T) {
	page := make([]interface{}, 0, 100)
	for i := 0; i < 100; i++ {
		page = append(page, map[string]interface{}{
			"Id":                 float64(5000 + i),
			"Name":               fmt.Sprintf("decoy-%d", i),
			"AssetSelectionType": "cfg-decoy",
		})
	}
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{
			"Data":     page,
			"PageInfo": map[string]interface{}{"PageSize": 100, "Count": 100, "TotalCount": 1000000},
		}
	})
	_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")
	if err == nil {
		t.Fatal("a never-ending page walk must fail instead of returning NotFound")
	}
	if errs.NotFoundError(err) {
		t.Fatalf("the page cap must not be classified as NotFound: %v", err)
	}
	if forms := recorder.formsByAction("ListUnknownThreatDetectStrategy"); len(forms) != 1000 {
		t.Fatalf("expected the walk to stop at 1000 pages, got %d requests", len(forms))
	}
}

func TestUnitUnknownThreatDetectStrategyNoPermissionFallback(t *testing.T) {
	target := map[string]interface{}{
		"Id":                 float64(210),
		"Name":               "target",
		"AssetSelectionType": "cfg-target",
	}
	decoy := map[string]interface{}{
		"Id":                 float64(999),
		"Name":               "decoy",
		"AssetSelectionType": "cfg-decoy",
	}
	noPermission := func() (int, interface{}) {
		return http.StatusBadRequest, map[string]interface{}{"Code": "NoPermission", "Message": "denied"}
	}

	t.Run("targetOnLaterPageWithMissingPageSize", func(t *testing.T) {
		apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if form.Get("Id") != "" {
				return noPermission()
			}
			switch form.Get("CurrentPage") {
			case "1":
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{decoy}}
			case "2":
				return http.StatusOK, map[string]interface{}{
					"Data":     []interface{}{target},
					"PageInfo": map[string]interface{}{"PageSize": 100},
				}
			}
			return http.StatusOK, map[string]interface{}{"Data": []interface{}{}}
		})
		object, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")
		if err != nil {
			t.Fatalf("fallback Describe returned an error: %v", err)
		}
		if got := fmt.Sprint(object["Name"]); got != "target" {
			t.Fatalf("fallback resolved Name = %q, want target", got)
		}
		forms := recorder.formsByAction("ListUnknownThreatDetectStrategy")
		if len(forms) != 3 || forms[0].Get("Id") != "210" || forms[1].Get("Id") != "" || forms[2].Get("Id") != "" {
			t.Fatalf("expected filtered denial followed by two unfiltered pages, got %v", forms)
		}
		if forms[1].Get("CurrentPage") != "1" || forms[2].Get("CurrentPage") != "2" {
			t.Fatalf("missing PageSize must not stop the fallback before page two: %v", forms)
		}
	})

	t.Run("completeTraversalWithoutTargetIsNotFound", func(t *testing.T) {
		apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if form.Get("Id") != "" {
				return noPermission()
			}
			if form.Get("CurrentPage") == "1" {
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{decoy}}
			}
			return http.StatusOK, map[string]interface{}{"Data": []interface{}{}}
		})
		_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")
		if err == nil || !errs.IsProviderNotFound(err) {
			t.Fatalf("a complete no-match traversal must be NotFound, got %v", err)
		}
		if forms := recorder.formsByAction("ListUnknownThreatDetectStrategy"); len(forms) != 3 {
			t.Fatalf("NotFound must follow the filtered request and both unfiltered pages, got %v", forms)
		}
	})

	t.Run("secondNoPermissionPreservesState", func(t *testing.T) {
		apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return noPermission()
		})
		r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
		resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
		stateValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, "210"),
		})
		readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
		r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, readResp)
		if !readResp.Diagnostics.HasError() {
			t.Fatal("a second NoPermission must remain an error")
		}
		if readResp.State.Raw.IsNull() {
			t.Fatal("a genuine permission failure must preserve state")
		}
		forms := recorder.formsByAction("ListUnknownThreatDetectStrategy")
		if len(forms) != 2 || forms[1].Get("Id") != "" {
			t.Fatalf("expected one filtered and one unfiltered denial, got %v", forms)
		}
	})

	t.Run("malformedFallbackIsNotNotFound", func(t *testing.T) {
		apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if form.Get("Id") != "" {
				return noPermission()
			}
			return http.StatusOK, map[string]interface{}{"Data": "not-an-array"}
		})
		_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")
		if err == nil || errs.IsProviderNotFound(err) {
			t.Fatalf("malformed fallback data must remain an error, got %v", err)
		}
	})

	t.Run("fallbackPageCapIsNotNotFound", func(t *testing.T) {
		page := make([]interface{}, 0, 100)
		for i := 0; i < 100; i++ {
			page = append(page, map[string]interface{}{
				"Id":                 float64(6000 + i),
				"Name":               fmt.Sprintf("decoy-%d", i),
				"AssetSelectionType": "cfg-decoy",
			})
		}
		apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			if form.Get("Id") != "" {
				return noPermission()
			}
			return http.StatusOK, map[string]interface{}{
				"Data":     page,
				"PageInfo": map[string]interface{}{"PageSize": 100},
			}
		})
		_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("210")
		if err == nil || errs.IsProviderNotFound(err) {
			t.Fatalf("fallback page-cap exhaustion must remain an error, got %v", err)
		}
		if forms := recorder.formsByAction("ListUnknownThreatDetectStrategy"); len(forms) != 1001 {
			t.Fatalf("expected one filtered request plus 1000 fallback pages, got %d", len(forms))
		}
	})
}

// ---- Q-7: not-found versus malformed responses ----

func TestUnitUnknownThreatDetectStrategyNotFoundClassification(t *testing.T) {
	t.Run("typed404IsNotFound", func(t *testing.T) {
		apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusNotFound, map[string]interface{}{"Code": "404", "Message": "not found"}
		})
		_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("gone")
		if err == nil || !errs.NotFoundError(err) {
			t.Fatalf("a typed 404 must be NotFound, got %v", err)
		}
	})

	t.Run("responseCode404WithEmptyArrayIsNotFound", func(t *testing.T) {
		apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusOK, map[string]interface{}{"Code": "404", "Data": []interface{}{}}
		})
		_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("gone")
		if err == nil || !errs.NotFoundError(err) {
			t.Fatalf("a confirmed empty array with Code 404 must be NotFound, got %v", err)
		}
	})

	t.Run("forbiddenIsNotNotFound", func(t *testing.T) {
		apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusForbidden, map[string]interface{}{"Code": "APINotAuthorize", "Message": "denied"}
		})
		_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("live")
		if err == nil {
			t.Fatal("403 must be returned as an error")
		}
		if errs.NotFoundError(err) {
			t.Fatalf("403 must not be NotFound: %v", err)
		}
	})

	t.Run("malformedContainersAreErrors", func(t *testing.T) {
		containers := map[string]interface{}{
			"null":   nil,
			"scalar": "not-an-array",
			"object": map[string]interface{}{},
		}
		for name, container := range containers {
			t.Run(name, func(t *testing.T) {
				apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
					return http.StatusOK, map[string]interface{}{"Data": container}
				})
				_, err := threatdetection.NewService(apiClient).DescribeUnknownThreatDetectStrategy("live")
				if err == nil {
					t.Fatalf("malformed container %v must be an error", container)
				}
				if errs.NotFoundError(err) {
					t.Fatalf("malformed container %v must not be NotFound: %v", container, err)
				}
			})
		}
	})
}

// ---- Q-8: read removes missing resource, keeps state on non-404 ----

func TestUnitUnknownThreatDetectStrategyReadRemovesMissing(t *testing.T) {
	apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusNotFound, map[string]interface{}{"Code": "404", "Message": "not found"}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	stateValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "gone"),
	})
	readReq := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), readReq, readResp)

	if readResp.Diagnostics.HasError() {
		t.Fatalf("a typed 404 must be treated as NotFound: %v", readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Fatal("a missing strategy must be removed from state")
	}
}

func TestUnitUnknownThreatDetectStrategyReadKeepsStateOn403(t *testing.T) {
	apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		return http.StatusForbidden, map[string]interface{}{"Code": "APINotAuthorize", "Message": "denied"}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	stateValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "live"),
	})
	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, readResp)

	if !readResp.Diagnostics.HasError() {
		t.Fatal("a 403 must be returned as an error")
	}
	if readResp.State.Raw.IsNull() {
		t.Fatal("a failed describe must keep the strategy in state")
	}
}

// ---- Q-9: delete sends IdList and treats typed 404 as idempotent ----

func TestUnitUnknownThreatDetectStrategyDelete(t *testing.T) {
	cases := map[string]struct {
		status    int
		body      map[string]interface{}
		wantError bool
	}{
		"confirmed": {status: http.StatusOK, body: map[string]interface{}{"RequestId": "ok"}},
		"typed404":  {status: http.StatusNotFound, body: map[string]interface{}{"Code": "404", "Message": "not found"}},
		"forbidden": {status: http.StatusForbidden, body: map[string]interface{}{"Code": "denied"}, wantError: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
				if action == "ListUnknownThreatDetectStrategy" {
					if form.Get("Id") != "" {
						return http.StatusBadRequest, map[string]interface{}{"Code": "NoPermission", "Message": "no matching strategy"}
					}
					return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
				}
				return c.status, c.body
			})
			r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
			resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
			stateValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
				"id": tftypes.NewValue(tftypes.String, "42"),
			})
			deleteReq := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
			deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			r.Delete(context.Background(), deleteReq, deleteResp)

			if c.wantError && !deleteResp.Diagnostics.HasError() {
				t.Fatal("expected a delete error")
			}
			if !c.wantError && deleteResp.Diagnostics.HasError() {
				t.Fatalf("Delete returned diagnostics: %v", deleteResp.Diagnostics)
			}
			forms := recorder.formsByAction("DeleteUnknownThreatDetectStrategy")
			if len(forms) != 1 || forms[0].Get("IdList.1") != "42" {
				t.Fatalf("unexpected delete request: %v", recorder.actionList())
			}
			if name == "confirmed" {
				listForms := recorder.formsByAction("ListUnknownThreatDetectStrategy")
				if len(listForms) != 2 || listForms[0].Get("Id") != "42" || listForms[1].Get("Id") != "" {
					t.Fatalf("delete convergence must use the filtered NoPermission fallback, got %v", listForms)
				}
			}
		})
	}
}

func TestUnitUnknownThreatDetectStrategyDeleteWaitsForAbsence(t *testing.T) {
	present := func() (int, interface{}) {
		return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(42), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", nil)
	}

	t.Run("presentPollsUntilTimeout", func(t *testing.T) {
		apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteUnknownThreatDetectStrategy":
				return http.StatusOK, map[string]interface{}{"RequestId": "ok"}
			case "ListUnknownThreatDetectStrategy":
				return present()
			}
			return http.StatusOK, map[string]interface{}{}
		})
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()

		err := threatdetection.NewService(apiClient).DeleteUnknownThreatDetectStrategyContext(ctx, "42")

		if err == nil {
			t.Fatal("a strategy that stays listable must not be reported as deleted")
		}
		if got := len(recorder.formsByAction("DeleteUnknownThreatDetectStrategy")); got != 1 {
			t.Fatalf("expected one Delete call, got %d", got)
		}
		if got := len(recorder.formsByAction("ListUnknownThreatDetectStrategy")); got < 2 {
			t.Fatalf("the waiter must keep polling while the strategy is present, got %d List calls", got)
		}
	})

	t.Run("presentThenAbsentSucceeds", func(t *testing.T) {
		var mu sync.Mutex
		listCalls := 0
		apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteUnknownThreatDetectStrategy":
				return http.StatusOK, map[string]interface{}{"RequestId": "ok"}
			case "ListUnknownThreatDetectStrategy":
				mu.Lock()
				listCalls++
				call := listCalls
				mu.Unlock()
				if call == 1 {
					return present()
				}
				return http.StatusOK, map[string]interface{}{"Data": []interface{}{}, "PageInfo": map[string]interface{}{"TotalCount": 0}}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if err := threatdetection.NewService(apiClient).DeleteUnknownThreatDetectStrategyContext(ctx, "42"); err != nil {
			t.Fatalf("Delete must succeed after the strategy disappears: %v", err)
		}
		if got := len(recorder.formsByAction("ListUnknownThreatDetectStrategy")); got != 2 {
			t.Fatalf("expected one present poll followed by one absent poll, got %d List calls", got)
		}
	})

	t.Run("describeErrorFails", func(t *testing.T) {
		apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			switch action {
			case "DeleteUnknownThreatDetectStrategy":
				return http.StatusOK, map[string]interface{}{"RequestId": "ok"}
			case "ListUnknownThreatDetectStrategy":
				return http.StatusForbidden, map[string]interface{}{"Code": "APINotAuthorize", "Message": "denied"}
			}
			return http.StatusOK, map[string]interface{}{}
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := threatdetection.NewService(apiClient).DeleteUnknownThreatDetectStrategyContext(ctx, "42")

		if err == nil {
			t.Fatal("a non-NotFound describe failure must fail the delete")
		}
		if got := len(recorder.formsByAction("ListUnknownThreatDetectStrategy")); got != 1 {
			t.Fatalf("a describe error must not be retried as present, got %d List calls", got)
		}
	})
}

func TestUnitUnknownThreatDetectStrategyDeleteKeepsStateWhilePresent(t *testing.T) {
	apiClient, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "DeleteUnknownThreatDetectStrategy":
			return http.StatusOK, map[string]interface{}{"RequestId": "ok"}
		case "ListUnknownThreatDetectStrategy":
			return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(42), "test-strategy", "UNKNOWN_THREAT_DETECT_CONFIG_test", nil)
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	stateValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "42"),
		"timeouts": unknownThreatDetectStrategyRawTimeouts(t, objType, map[string]tftypes.Value{
			"delete": tftypes.NewValue(tftypes.String, "2s"),
		}),
	})
	req := fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("a strategy that stays listable must not be reported as deleted")
	}
	if !resp.State.Raw.Equal(stateValue) {
		t.Fatal("a failed delete must keep the resource in state")
	}
}

// ---- Q-10: update request shape ----

func TestUnitUnknownThreatDetectStrategyUpdateRequestShape(t *testing.T) {
	apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "UpdateUnknownThreatDetectStrategy":
			return http.StatusOK, map[string]interface{}{"RequestId": "ok"}
		case "ListUnknownThreatDetectStrategy":
			return http.StatusOK, unknownThreatDetectStrategyStrategyResponse(float64(42), "updated-name", "UNKNOWN_THREAT_DETECT_CONFIG_test", map[string]interface{}{
				"StudyMode":             "path",
				"DurationDaysAfterInit": float64(7),
				"DurationDaysAfterStop": float64(9),
				"MachineCount":          float64(2),
			})
		}
		return http.StatusOK, map[string]interface{}{}
	})
	r := newUnknownThreatDetectStrategyUnitResource(t, apiClient)
	resourceSchema, objType := unknownThreatDetectStrategySchemaAndType(t, r)
	planValue := unknownThreatDetectStrategyValue(objType, map[string]tftypes.Value{
		"id":                       tftypes.NewValue(tftypes.String, "42"),
		"name":                     tftypes.NewValue(tftypes.String, "updated-name"),
		"asset_selection_type":     tftypes.NewValue(tftypes.String, "UNKNOWN_THREAT_DETECT_CONFIG_test"),
		"study_mode":               tftypes.NewValue(tftypes.String, "path"),
		"duration_days_after_init": tftypes.NewValue(tftypes.Number, int64(7)),
		"duration_days_after_stop": tftypes.NewValue(tftypes.Number, int64(9)),
	})
	req := fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Update(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	forms := recorder.formsByAction("UpdateUnknownThreatDetectStrategy")
	if len(forms) != 1 {
		t.Fatalf("expected one Update call, got %v", recorder.actionList())
	}
	form := forms[0]
	if form.Get("Id") != "42" {
		t.Fatalf("Id = %q, want 42", form.Get("Id"))
	}
	if form.Get("Name") != "updated-name" {
		t.Fatalf("Name = %q", form.Get("Name"))
	}
	if form.Get("StudyMode") != "path" {
		t.Fatalf("StudyMode = %q", form.Get("StudyMode"))
	}
	if form.Get("DurationDaysAfterInit") != "7" {
		t.Fatalf("DurationDaysAfterInit = %q, want 7", form.Get("DurationDaysAfterInit"))
	}
	if got := unknownThreatDetectStrategyStateString(t, resp.State, "name"); got != "updated-name" {
		t.Fatalf("name state = %q", got)
	}
}

// ---- Q-11: check destroy ----

func TestUnitUnknownThreatDetectStrategyCheckDestroy(t *testing.T) {
	state := unknownThreatDetectStrategyDestroyState("live")

	t.Run("non404_fails", func(t *testing.T) {
		client, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusForbidden, map[string]interface{}{"Code": "denied"}
		})
		err := checkUnknownThreatDetectStrategyDestroyed(state, func(id string) error {
			_, describeErr := threatdetection.NewService(client).DescribeUnknownThreatDetectStrategy(id)
			return describeErr
		})
		if err == nil {
			t.Fatal("a non-404 describe failure must fail the cleanup check")
		}
	})

	t.Run("typed404_succeeds", func(t *testing.T) {
		client, _ := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
			return http.StatusNotFound, map[string]interface{}{"Code": "404", "Message": "not found"}
		})
		err := checkUnknownThreatDetectStrategyDestroyed(state, func(id string) error {
			_, describeErr := threatdetection.NewService(client).DescribeUnknownThreatDetectStrategy(id)
			return describeErr
		})
		if err != nil {
			t.Fatalf("a typed 404 must count as destroyed: %s", err)
		}
	})
}

func unknownThreatDetectStrategyDestroyState(id string) *terraform.State {
	return &terraform.State{Modules: []*terraform.ModuleState{{
		Path: []string{"root"},
		Resources: map[string]*terraform.ResourceState{
			"alicloud_threat_detection_unknown_threat_detect_strategy.default": {
				Type:    "alicloud_threat_detection_unknown_threat_detect_strategy",
				Primary: &terraform.InstanceState{ID: id},
			},
		},
	}}}
}
