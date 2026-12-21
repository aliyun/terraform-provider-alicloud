package ecs_test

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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const diagnosticReportTestResource = "alicloud_ecs_diagnostic_report.default"

func TestAccAliCloudECSDiagnosticReport_basic(t *testing.T) {
	// Keep the provider request/response trace in the remote task log so the
	// request-side AdditionalOptions evidence can be read from the run.
	t.Setenv("DEBUG", "terraform")
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	name := fmt.Sprintf("tf-testacc%sdiagnosticreport%d", region, rand)

	var reportId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsDiagnosticReportDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudECSDiagnosticReportBasic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEcsDiagnosticReportId(diagnosticReportTestResource, &reportId),
					resource.TestCheckResourceAttrPair(diagnosticReportTestResource, "resource_id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttrSet(diagnosticReportTestResource, "metric_set_id"),
				),
			},
			{
				ResourceName:            diagnosticReportTestResource,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"additional_options"},
			},
			{
				Config: testAccAliCloudECSDiagnosticReportBasicWithOptions(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEcsDiagnosticReportRecreated(diagnosticReportTestResource, &reportId),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "additional_options.%", "2"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "additional_options.env", "test"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "additional_options.trace", "enabled"),
				),
			},
			{
				ResourceName:            diagnosticReportTestResource,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"additional_options"},
			},
			{
				Config: testAccAliCloudECSDiagnosticReportBasic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEcsDiagnosticReportRecreated(diagnosticReportTestResource, &reportId),
					resource.TestCheckNoResourceAttr(diagnosticReportTestResource, "additional_options.%"),
					resource.TestCheckNoResourceAttr(diagnosticReportTestResource, "additional_options.env"),
				),
			},
			{
				ResourceName:            diagnosticReportTestResource,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"additional_options"},
			},
		},
	})
}

func TestAccAliCloudECSDiagnosticReport_complete(t *testing.T) {
	// Keep the provider request/response trace in the remote task log so the
	// request-side AdditionalOptions evidence can be read from the run.
	t.Setenv("DEBUG", "terraform")
	rand := tfacctest.RandIntRange(10000, 99999)
	region := os.Getenv("ALICLOUD_REGION")
	if region == "" {
		region = "cn-beijing"
	}
	name := fmt.Sprintf("tf-testacc%sdiagnosticreportcomplete%d", region, rand)

	var reportId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEcsDiagnosticReportDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudECSDiagnosticReportComplete(name, "prod"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEcsDiagnosticReportId(diagnosticReportTestResource, &reportId),
					resource.TestCheckResourceAttrPair(diagnosticReportTestResource, "resource_id", "alicloud_instance.default", "id"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "metric_set_id", "dms-instancedefault"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "start_time", "2022-07-11T12:00Z"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "end_time", "2022-07-11T14:00Z"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "additional_options.%", "2"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "additional_options.env", "prod"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "additional_options.mode", "full"),
				),
			},
			{
				ResourceName:            diagnosticReportTestResource,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"additional_options"},
			},
			{
				Config: testAccAliCloudECSDiagnosticReportComplete(name, "staging"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckEcsDiagnosticReportRecreated(diagnosticReportTestResource, &reportId),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "metric_set_id", "dms-instancedefault"),
					resource.TestCheckResourceAttr(diagnosticReportTestResource, "additional_options.env", "staging"),
				),
			},
			{
				ResourceName:            diagnosticReportTestResource,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"additional_options"},
			},
		},
	})
}

func testAccCheckEcsDiagnosticReportId(resourceId string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is not in state", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty ID", resourceId)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func testAccCheckEcsDiagnosticReportRecreated(resourceId string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is not in state", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty ID", resourceId)
		}
		if *previous != "" && rs.Primary.ID == *previous {
			return fmt.Errorf("expected %s to be replaced, but its ID stayed %s", resourceId, *previous)
		}
		*previous = rs.Primary.ID
		return nil
	}
}

func testAccCheckEcsDiagnosticReportDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ecs_diagnostic_report" {
			continue
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		_, err := ecs.NewService(client).DescribeDiagnosticReport(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing diagnostic report %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("diagnostic report %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccAliCloudECSDiagnosticReportBasic(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_ecs_diagnostic_report" "default" {
  resource_id = alicloud_instance.default.id
}
`, testAccAliCloudECSDiagnosticReportDependence(name))
}

func testAccAliCloudECSDiagnosticReportBasicWithOptions(name string) string {
	return fmt.Sprintf(`%s

resource "alicloud_ecs_diagnostic_report" "default" {
  resource_id = alicloud_instance.default.id

  additional_options = {
    env   = "test"
    trace = "enabled"
  }
}
`, testAccAliCloudECSDiagnosticReportDependence(name))
}

func testAccAliCloudECSDiagnosticReportComplete(name, env string) string {
	return fmt.Sprintf(`%s

resource "alicloud_ecs_diagnostic_report" "default" {
  resource_id   = alicloud_instance.default.id
  metric_set_id = "dms-instancedefault"
  start_time    = "2022-07-11T12:00Z"
  end_time      = "2022-07-11T14:00Z"

  additional_options = {
    env  = "%s"
    mode = "full"
  }
}
`, testAccAliCloudECSDiagnosticReportDependence(name), env)
}

func testAccAliCloudECSDiagnosticReportDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_essd"
  available_resource_creation = "Instance"
}

data "alicloud_images" "default" {
  most_recent  = true
  owners       = "system"
  architecture = "x86_64"
  os_type      = "linux"
}

data "alicloud_instance_types" "default" {
  availability_zone = data.alicloud_zones.default.zones.0.id
  image_id          = data.alicloud_images.default.images.0.id
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  image_id                   = data.alicloud_images.default.images.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  security_groups            = alicloud_security_group.default.*.id
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = "10"
  availability_zone          = data.alicloud_zones.default.zones.0.id
  instance_charge_type       = "PostPaid"
  vswitch_id                 = alicloud_vswitch.default.id
  instance_name              = var.name
}
`, name)
}

// ---------------------------------------------------------------------------
// Unit tests for alicloud_ecs_diagnostic_report. They build a real
// *client.AliyunClient against a local HTTP server and drive the public
// Framework resource entry, so the assertions cover the actual RPC
// serialization, the operation timeouts and the response-shape handling.
// ---------------------------------------------------------------------------

type diagnosticReportUnitStateModel struct {
	Id                types.String   `tfsdk:"id"`
	Timeouts          timeouts.Value `tfsdk:"timeouts"`
	ResourceId        types.String   `tfsdk:"resource_id"`
	MetricSetId       types.String   `tfsdk:"metric_set_id"`
	StartTime         types.String   `tfsdk:"start_time"`
	EndTime           types.String   `tfsdk:"end_time"`
	AdditionalOptions types.Map      `tfsdk:"additional_options"`
}

func newDiagnosticReportUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	unitClient, err := client.NewClient(&clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("ecs", endpoint)
	return unitClient
}

func newDiagnosticReportUnitResource(t *testing.T, unitClient *client.AliyunClient) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := ecs.NewDiagnosticReportResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("diagnostic report resource does not accept provider meta")
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: unitClient}, &configureResp)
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

func diagnosticReportUnitRawValue(t *testing.T, objType tftypes.Object, plan bool, id string, options map[string]string, timeoutValues map[string]interface{}) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	if plan {
		values["id"] = tftypes.NewValue(objType.AttributeTypes["id"], tftypes.UnknownValue)
		values["resource_id"] = tftypes.NewValue(tftypes.String, "i-unit")
		for _, name := range []string{"metric_set_id", "start_time", "end_time"} {
			values[name] = tftypes.NewValue(objType.AttributeTypes[name], tftypes.UnknownValue)
		}
	} else {
		values["id"] = tftypes.NewValue(tftypes.String, id)
		values["resource_id"] = tftypes.NewValue(tftypes.String, "i-unit")
		values["metric_set_id"] = tftypes.NewValue(tftypes.String, "dms-instancedefault")
		values["start_time"] = tftypes.NewValue(tftypes.String, "2022-07-11T12:00Z")
		values["end_time"] = tftypes.NewValue(tftypes.String, "2022-07-11T14:00Z")
	}
	if options != nil {
		optionValues := make(map[string]tftypes.Value, len(options))
		for key, value := range options {
			optionValues[key] = tftypes.NewValue(tftypes.String, value)
		}
		values["additional_options"] = tftypes.NewValue(objType.AttributeTypes["additional_options"], optionValues)
	}
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	timeoutAttrs := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name := range timeoutsType.AttributeTypes {
		timeoutAttrs[name] = tftypes.NewValue(tftypes.String, nil)
	}
	for name, value := range timeoutValues {
		timeoutAttrs[name] = tftypes.NewValue(tftypes.String, value)
	}
	values["timeouts"] = tftypes.NewValue(timeoutsType, timeoutAttrs)
	return tftypes.NewValue(objType, values)
}

func runDiagnosticReportUnitCreate(t *testing.T, r fwresource.Resource, schema fwschema.Schema, objType tftypes.Object, options map[string]string, createTimeout string) (*fwresource.CreateResponse, time.Duration) {
	t.Helper()
	planRaw := diagnosticReportUnitRawValue(t, objType, true, "", options, map[string]interface{}{"create": createTimeout})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(objType, nil)}}
	started := time.Now()
	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schema, Raw: planRaw}}, resp)
	return resp, time.Since(started)
}

func diagnosticReportUnitState(t *testing.T, state tfsdk.State) diagnosticReportUnitStateModel {
	t.Helper()
	var model diagnosticReportUnitStateModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	return model
}

func diagnosticReportUnitTimeout(t *testing.T, value timeouts.Value, name string) string {
	t.Helper()
	attr, ok := value.Attributes()[name]
	if !ok {
		t.Fatalf("timeouts attribute %q is missing from state", name)
	}
	s, ok := attr.(types.String)
	if !ok {
		t.Fatalf("timeouts attribute %q is %T, want types.String", name, attr)
	}
	if s.IsNull() {
		return ""
	}
	return s.ValueString()
}

func diagnosticReportUnitWriteJSON(w http.ResponseWriter, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func diagnosticReportUnitParseForm(t *testing.T, r *http.Request) url.Values {
	t.Helper()
	if err := r.ParseForm(); err != nil {
		t.Errorf("parse form: %s", err)
		return nil
	}
	return r.Form
}

func TestUnitEcsDiagnosticReportTimeoutsSchema(t *testing.T) {
	_, schema, _ := newDiagnosticReportUnitResource(t, newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("schema inspection must not issue a request")
	}))
	block, ok := schema.Blocks["timeouts"].(fwschema.SingleNestedBlock)
	if !ok {
		t.Fatalf("timeouts block is %T, want schema.SingleNestedBlock", schema.Blocks["timeouts"])
	}
	for _, name := range []string{"create", "read", "delete"} {
		if _, ok := block.Attributes[name]; !ok {
			t.Fatalf("timeouts block is missing %q", name)
		}
	}
	if _, ok := block.Attributes["update"]; ok {
		t.Fatal("timeouts block must not declare an update timeout; the resource has no in-place update")
	}
}

func TestUnitEcsDiagnosticReportCreateAdditionalOptionsWire(t *testing.T) {
	var createForm url.Values
	describeCalls := 0
	unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		form := diagnosticReportUnitParseForm(t, r)
		switch form.Get("Action") {
		case "CreateDiagnosticReport":
			createForm = form
			diagnosticReportUnitWriteJSON(w, map[string]interface{}{"RequestId": "req-create", "ReportId": "dr-unit"})
		case "DescribeDiagnosticReportAttributes":
			describeCalls++
			diagnosticReportUnitWriteJSON(w, map[string]interface{}{
				"RequestId": "req-describe", "ReportId": "dr-unit", "ResourceId": "i-unit",
				"MetricSetId": "dms-instancedefault", "StartTime": "2022-07-11T12:00Z", "EndTime": "2022-07-11T14:00Z",
				"Status": "Finished",
			})
		default:
			t.Errorf("unexpected Action %q", form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r, schema, objType := newDiagnosticReportUnitResource(t, unitClient)
	resp, _ := runDiagnosticReportUnitCreate(t, r, schema, objType, map[string]string{"env": "prod", "mode": "full"}, "60s")
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create failed: %v", resp.Diagnostics)
	}
	rawOptions := createForm.Get("AdditionalOptions")
	if rawOptions == "" {
		t.Fatalf("CreateDiagnosticReport request carries no AdditionalOptions: %v", createForm)
	}
	var sentOptions map[string]string
	if err := json.Unmarshal([]byte(rawOptions), &sentOptions); err != nil {
		t.Fatalf("AdditionalOptions %q is not a JSON object: %s", rawOptions, err)
	}
	if len(sentOptions) != 2 || sentOptions["env"] != "prod" || sentOptions["mode"] != "full" {
		t.Fatalf("AdditionalOptions = %v, want env=prod mode=full", sentOptions)
	}
	if createForm.Get("RegionId") != "cn-hangzhou" || createForm.Get("ResourceId") != "i-unit" {
		t.Fatalf("create identity parameters = RegionId %q ResourceId %q", createForm.Get("RegionId"), createForm.Get("ResourceId"))
	}
	if _, sent := createForm["MetricSetId"]; sent {
		t.Fatalf("unknown MetricSetId must not be sent: %v", createForm)
	}
	if describeCalls != 1 {
		t.Fatalf("DescribeDiagnosticReportAttributes calls = %d, want 1", describeCalls)
	}
	state := diagnosticReportUnitState(t, resp.State)
	if state.Id.ValueString() != "dr-unit" || state.ResourceId.ValueString() != "i-unit" {
		t.Fatalf("state identity = %q/%q, want dr-unit/i-unit", state.Id.ValueString(), state.ResourceId.ValueString())
	}
	if state.MetricSetId.ValueString() != "dms-instancedefault" || state.StartTime.ValueString() != "2022-07-11T12:00Z" || state.EndTime.ValueString() != "2022-07-11T14:00Z" {
		t.Fatalf("state computed values = %q/%q/%q", state.MetricSetId.ValueString(), state.StartTime.ValueString(), state.EndTime.ValueString())
	}
	if got := diagnosticReportUnitTimeout(t, state.Timeouts, "create"); got != "60s" {
		t.Fatalf("state timeouts.create = %q, want 60s", got)
	}
	options := make(map[string]string)
	if diags := state.AdditionalOptions.ElementsAs(context.Background(), &options, false); diags.HasError() {
		t.Fatalf("reading additional_options state: %v", diags)
	}
	if len(options) != 2 || options["env"] != "prod" || options["mode"] != "full" {
		t.Fatalf("state additional_options = %v, want env=prod mode=full", options)
	}
}

func TestUnitEcsDiagnosticReportCreateRetriesTransientCodes(t *testing.T) {
	for _, tc := range []struct {
		code   string
		status int
	}{
		{code: "Forbidden.CreateSLR", status: http.StatusForbidden},
		{code: "InvalidAxt.ServiceNotReady", status: http.StatusForbidden},
		{code: "InvalidOperation.CloudAssistantNotReady", status: http.StatusBadRequest},
	} {
		t.Run(tc.code, func(t *testing.T) {
			createCalls := 0
			unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				form := diagnosticReportUnitParseForm(t, r)
				switch form.Get("Action") {
				case "CreateDiagnosticReport":
					createCalls++
					if createCalls == 1 {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(tc.status)
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": tc.code, "Message": "transient refusal", "RequestId": "req-refused"})
						return
					}
					diagnosticReportUnitWriteJSON(w, map[string]interface{}{"RequestId": "req-create", "ReportId": "dr-unit"})
				case "DescribeDiagnosticReportAttributes":
					diagnosticReportUnitWriteJSON(w, map[string]interface{}{
						"RequestId": "req-describe", "ReportId": "dr-unit", "ResourceId": "i-unit",
						"MetricSetId": "dms-instancedefault", "StartTime": "2022-07-11T12:00Z", "EndTime": "2022-07-11T14:00Z",
					})
				default:
					t.Errorf("unexpected Action %q", form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r, schema, objType := newDiagnosticReportUnitResource(t, unitClient)
			resp, _ := runDiagnosticReportUnitCreate(t, r, schema, objType, nil, "30s")
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create did not retry %s: %v", tc.code, resp.Diagnostics)
			}
			if createCalls != 2 {
				t.Fatalf("CreateDiagnosticReport calls = %d, want 2", createCalls)
			}
			state := diagnosticReportUnitState(t, resp.State)
			if state.Id.ValueString() != "dr-unit" {
				t.Fatalf("state id = %q, want dr-unit", state.Id.ValueString())
			}
		})
	}
}

func TestUnitEcsDiagnosticReportCreateIncompleteSuccessResponse(t *testing.T) {
	unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		form := diagnosticReportUnitParseForm(t, r)
		switch form.Get("Action") {
		case "CreateDiagnosticReport":
			diagnosticReportUnitWriteJSON(w, map[string]interface{}{"RequestId": "req-create", "ReportId": "dr-unit"})
		case "DescribeDiagnosticReportAttributes":
			diagnosticReportUnitWriteJSON(w, map[string]interface{}{
				"RequestId": "req-describe", "ReportId": "dr-unit", "ResourceId": "i-unit",
				"MetricSetId": "dms-instancedefault",
			})
		default:
			t.Errorf("unexpected Action %q", form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r, schema, objType := newDiagnosticReportUnitResource(t, unitClient)
	resp, _ := runDiagnosticReportUnitCreate(t, r, schema, objType, nil, "60s")
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail when the successful describe response omits computed attributes")
	}
	found := false
	for _, diagnostic := range resp.Diagnostics.Errors() {
		if strings.Contains(diagnostic.Summary(), "incomplete describe response") {
			found = true
		}
	}
	if !found {
		t.Fatalf("Create diagnostics = %v, want an incomplete describe response error", resp.Diagnostics)
	}
	state := diagnosticReportUnitState(t, resp.State)
	if state.Id.ValueString() != "dr-unit" || state.ResourceId.ValueString() != "i-unit" || state.MetricSetId.ValueString() != "dms-instancedefault" {
		t.Fatalf("confirmed state = %q/%q/%q, want dr-unit/i-unit/dms-instancedefault", state.Id.ValueString(), state.ResourceId.ValueString(), state.MetricSetId.ValueString())
	}
	for name, value := range map[string]types.String{"start_time": state.StartTime, "end_time": state.EndTime} {
		if value.IsUnknown() {
			t.Fatalf("state %s is unknown; an incomplete response must not write unknown values", name)
		}
		if !value.IsNull() {
			t.Fatalf("state %s = %q, want null for an omitted response field", name, value.ValueString())
		}
	}
	if got := diagnosticReportUnitTimeout(t, state.Timeouts, "create"); got != "60s" {
		t.Fatalf("state timeouts.create = %q, want 60s", got)
	}
}

func TestUnitEcsDiagnosticReportCreateSingleDeadline(t *testing.T) {
	unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		form := diagnosticReportUnitParseForm(t, r)
		switch form.Get("Action") {
		case "CreateDiagnosticReport":
			diagnosticReportUnitWriteJSON(w, map[string]interface{}{"RequestId": "req-create", "ReportId": "dr-unit"})
		case "DescribeDiagnosticReportAttributes":
			select {
			case <-time.After(3 * time.Second):
			case <-r.Context().Done():
				return
			}
			diagnosticReportUnitWriteJSON(w, map[string]interface{}{
				"RequestId": "req-describe", "ReportId": "dr-unit", "ResourceId": "i-unit",
				"MetricSetId": "dms-instancedefault", "StartTime": "2022-07-11T12:00Z", "EndTime": "2022-07-11T14:00Z",
			})
		default:
			t.Errorf("unexpected Action %q", form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r, schema, objType := newDiagnosticReportUnitResource(t, unitClient)
	resp, elapsed := runDiagnosticReportUnitCreate(t, r, schema, objType, nil, "1s")
	if elapsed > 2500*time.Millisecond {
		t.Fatalf("Create took %s with a 1s timeouts.create; the read-back must share the create deadline", elapsed)
	}
	if resp.Diagnostics.HasError() {
		t.Fatalf("a failed read-back after a confirmed create must warn instead of failing: %v", resp.Diagnostics)
	}
	if len(resp.Diagnostics.Warnings()) == 0 {
		t.Fatal("Create must warn when the post-create read-back cannot finish within the deadline")
	}
	state := diagnosticReportUnitState(t, resp.State)
	if state.Id.ValueString() != "dr-unit" {
		t.Fatalf("state id = %q, want dr-unit", state.Id.ValueString())
	}
	if !state.StartTime.IsNull() || state.StartTime.IsUnknown() {
		t.Fatalf("state start_time = %v, want null after a failed read-back", state.StartTime)
	}
}

func TestUnitEcsDiagnosticReportDeleteSingleDeadline(t *testing.T) {
	deleteCalls := 0
	describeCalls := 0
	unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		form := diagnosticReportUnitParseForm(t, r)
		switch form.Get("Action") {
		case "DeleteDiagnosticReports":
			deleteCalls++
			diagnosticReportUnitWriteJSON(w, map[string]interface{}{"RequestId": "req-delete"})
		case "DescribeDiagnosticReportAttributes":
			describeCalls++
			select {
			case <-time.After(3 * time.Second):
			case <-r.Context().Done():
				return
			}
			diagnosticReportUnitWriteJSON(w, map[string]interface{}{
				"RequestId": "req-describe", "ReportId": "dr-unit", "ResourceId": "i-unit",
				"MetricSetId": "dms-instancedefault", "StartTime": "2022-07-11T12:00Z", "EndTime": "2022-07-11T14:00Z",
			})
		default:
			t.Errorf("unexpected Action %q", form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r, schema, objType := newDiagnosticReportUnitResource(t, unitClient)
	stateRaw := diagnosticReportUnitRawValue(t, objType, false, "dr-unit", nil, map[string]interface{}{"delete": "1s"})
	resp := &fwresource.DeleteResponse{}
	started := time.Now()
	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: schema, Raw: stateRaw}}, resp)
	elapsed := time.Since(started)
	if elapsed > 2500*time.Millisecond {
		t.Fatalf("Delete took %s with a 1s timeouts.delete; the disappearance poll must share the delete deadline", elapsed)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("Delete must fail when the disappearance check cannot finish within the deadline")
	}
	if deleteCalls != 1 {
		t.Fatalf("DeleteDiagnosticReports calls = %d, want 1", deleteCalls)
	}
	if describeCalls != 1 {
		t.Fatalf("DescribeDiagnosticReportAttributes calls = %d, want 1", describeCalls)
	}
}

func TestUnitEcsDiagnosticReportUpdateTimeoutsOnly(t *testing.T) {
	unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("a timeouts-only update must not call the service")
		w.WriteHeader(http.StatusBadRequest)
	})
	r, schema, objType := newDiagnosticReportUnitResource(t, unitClient)
	stateRaw := diagnosticReportUnitRawValue(t, objType, false, "dr-unit", map[string]string{"env": "prod"}, map[string]interface{}{"create": "60s"})
	planRaw := diagnosticReportUnitRawValue(t, objType, false, "dr-unit", map[string]string{"env": "prod"}, map[string]interface{}{"create": "90s", "delete": "2m"})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: stateRaw}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schema, Raw: planRaw},
		State: tfsdk.State{Schema: schema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("timeouts-only Update failed: %v", resp.Diagnostics)
	}
	state := diagnosticReportUnitState(t, resp.State)
	if got := diagnosticReportUnitTimeout(t, state.Timeouts, "create"); got != "90s" {
		t.Fatalf("state timeouts.create = %q, want 90s", got)
	}
	if got := diagnosticReportUnitTimeout(t, state.Timeouts, "delete"); got != "2m" {
		t.Fatalf("state timeouts.delete = %q, want 2m", got)
	}
}

func TestUnitEcsDiagnosticReportUpdateRejectsAttributeChange(t *testing.T) {
	unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("a rejected update must not call the service")
		w.WriteHeader(http.StatusBadRequest)
	})
	r, schema, objType := newDiagnosticReportUnitResource(t, unitClient)
	stateRaw := diagnosticReportUnitRawValue(t, objType, false, "dr-unit", nil, map[string]interface{}{"create": "60s"})
	planRaw := diagnosticReportUnitRawValue(t, objType, false, "dr-other", nil, map[string]interface{}{"create": "90s"})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schema, Raw: stateRaw}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: schema, Raw: planRaw},
		State: tfsdk.State{Schema: schema, Raw: stateRaw},
	}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must reject a change to a RequiresReplace argument")
	}
}

func TestUnitEcsDiagnosticReportDescribeShapes(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		payload  map[string]interface{}
		notFound bool
	}{
		{name: "documented 403 ReportNotExist", status: http.StatusForbidden, payload: map[string]interface{}{"Code": "InvalidParameter.ReportNotExist", "Message": "The specified report does not exist.", "RequestId": "req-gone"}, notFound: true},
		{name: "legal 200 RequestId-only envelope", status: http.StatusOK, payload: map[string]interface{}{"RequestId": "req-gone"}, notFound: true},
		{name: "200 response with another business field", status: http.StatusOK, payload: map[string]interface{}{"RequestId": "req-bad", "ResourceId": "i-other"}, notFound: false},
		{name: "200 response with null ReportId", status: http.StatusOK, payload: map[string]interface{}{"RequestId": "req-bad", "ReportId": nil}, notFound: false},
		{name: "200 response with empty ReportId", status: http.StatusOK, payload: map[string]interface{}{"RequestId": "req-bad", "ReportId": ""}, notFound: false},
		{name: "200 response describing another report", status: http.StatusOK, payload: map[string]interface{}{"RequestId": "req-bad", "ReportId": "dr-other"}, notFound: false},
		{name: "200 response with non-string RequestId", status: http.StatusOK, payload: map[string]interface{}{"RequestId": 123}, notFound: false},
		{name: "200 empty object", status: http.StatusOK, payload: map[string]interface{}{}, notFound: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				form := diagnosticReportUnitParseForm(t, r)
				if form.Get("Action") != "DescribeDiagnosticReportAttributes" {
					t.Errorf("unexpected Action %q", form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_ = json.NewEncoder(w).Encode(tc.payload)
			})
			object, err := ecs.NewService(unitClient).DescribeDiagnosticReport(context.Background(), "dr-unit")
			if tc.notFound {
				if object != nil {
					t.Fatalf("object = %v, want nil for a gone report", object)
				}
				if !errs.NotFoundError(err) {
					t.Fatalf("error = %v, want a NotFound error", err)
				}
				return
			}
			if err == nil {
				t.Fatal("malformed response must be an error")
			}
			if errs.NotFoundError(err) {
				t.Fatalf("malformed response %v was mistaken for NotFound", tc.payload)
			}
		})
	}
}

func TestUnitEcsDiagnosticReportDescribeExistingShape(t *testing.T) {
	unitClient := newDiagnosticReportUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		form := diagnosticReportUnitParseForm(t, r)
		if form.Get("Action") != "DescribeDiagnosticReportAttributes" || form.Get("ReportId") != "dr-unit" {
			t.Errorf("unexpected request action=%q report=%q", form.Get("Action"), form.Get("ReportId"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		diagnosticReportUnitWriteJSON(w, map[string]interface{}{
			"RequestId": "req-live", "ReportId": "dr-unit", "ResourceId": "i-unit",
			"MetricSetId": "dms-instancedefault", "StartTime": "2022-07-11T12:00Z", "EndTime": "2022-07-11T14:00Z",
			"Status": "InProgress",
		})
	})
	object, err := ecs.NewService(unitClient).DescribeDiagnosticReport(context.Background(), "dr-unit")
	if err != nil {
		t.Fatalf("DescribeDiagnosticReport failed: %v", err)
	}
	if object["ReportId"] != "dr-unit" || object["MetricSetId"] != "dms-instancedefault" {
		t.Fatalf("object = %v, want the live report fields", object)
	}
}
