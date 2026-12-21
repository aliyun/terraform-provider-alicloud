package ga_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ga"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudGaResourceAttachment_basic0(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccGaResourceAttachment%d", rand)
	resourceId := "alicloud_ga_resource_attachment.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccAliCloudGaResourceAttachmentPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAliCloudGaResourceAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudGaResourceAttachmentConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "accelerator_id", "alicloud_ga_accelerator.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "associated_resource_type", "WAF"),
					resource.TestCheckResourceAttr(resourceId, "associated_resource_region_id", "cn-hangzhou"),
					resource.TestCheckResourceAttrPair(resourceId, "associated_resource_id", "data.alicloud_wafv3_instances.default", "ids.0"),
					resource.TestCheckResourceAttr(resourceId, "associated_mode", "Associated"),
					resource.TestCheckResourceAttr(resourceId, "state", "active"),
				),
			},
			{
				// The minimal configuration is imported before any timeout change,
				// so the plain created state is verified on its own.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudGaResourceAttachmentConfigWithTimeouts(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "associated_mode", "Associated"),
					resource.TestCheckResourceAttr(resourceId, "state", "active"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The minimal configuration above must stay the first step; this
				// schema-validator guard runs afterwards so both behaviours are
				// covered without hiding the create path.
				Config:      testAccAliCloudGaResourceAttachmentConfigInvalidType(name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`associated_resource_type`),
			},
			{
				// Leave a valid configuration for the post-test destroy.
				Config: testAccAliCloudGaResourceAttachmentConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "associated_mode", "Associated"),
					resource.TestCheckResourceAttr(resourceId, "state", "active"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudGaResourceAttachment_complete0 creates the association with all
// three configurable operation timeouts in the very first configuration, so
// Create, Read and Delete actually consume the custom values instead of only
// accepting a timeouts change on an existing resource.
func TestAccAliCloudGaResourceAttachment_complete0(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccGaResourceAttachmentComplete%d", rand)
	resourceId := "alicloud_ga_resource_attachment.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccAliCloudGaResourceAttachmentPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAliCloudGaResourceAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudGaResourceAttachmentConfigComplete(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "accelerator_id", "alicloud_ga_accelerator.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "associated_resource_type", "WAF"),
					resource.TestCheckResourceAttr(resourceId, "associated_mode", "Associated"),
					resource.TestCheckResourceAttr(resourceId, "state", "active"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudGaResourceAttachment_complete_replacement(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccGaResourceAttachmentReplacement%d", rand)
	resourceId := "alicloud_ga_resource_attachment.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccAliCloudGaResourceAttachmentPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAliCloudGaResourceAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudGaResourceAttachmentConfigReplacement(name, "default"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "accelerator_id", "alicloud_ga_accelerator.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "associated_mode", "Associated"),
					resource.TestCheckResourceAttr(resourceId, "state", "active"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccAliCloudGaResourceAttachmentConfigReplacement(name, "replacement"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrPair(resourceId, "accelerator_id", "alicloud_ga_accelerator.replacement", "id"),
					resource.TestCheckResourceAttr(resourceId, "associated_mode", "Associated"),
					resource.TestCheckResourceAttr(resourceId, "state", "active"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// The association needs an existing WAF 3.0 instance in the association region.
// The provider is not configured yet at PreCheck, so build the client from the
// test credentials and fail with a stated precondition instead of an ids.0
// index error raised deep inside the configuration.
func testAccAliCloudGaResourceAttachmentPreCheck(t *testing.T) {
	acctest.PreCheck(t)

	rawClient, err := gaTestClientForRegion("cn-hangzhou")
	if err != nil {
		t.Fatalf("building the WAF instance precondition client: %s", err)
	}
	client, ok := rawClient.(*client.AliyunClient)
	if !ok {
		t.Fatalf("unexpected client type %T", rawClient)
	}

	request := map[string]interface{}{
		"RegionId": "cn-hangzhou",
	}
	response, err := client.RpcPost("waf-openapi", "2021-10-01", "DescribeInstance", nil, request, true)
	if err != nil {
		t.Fatalf("alicloud_ga_resource_attachment requires a readable WAF 3.0 instance in cn-hangzhou: %s", err)
	}
	if instanceId, _ := response["InstanceId"].(string); instanceId == "" {
		t.Fatal("alicloud_ga_resource_attachment requires an existing WAF 3.0 instance in cn-hangzhou; none was found")
	}
}

// testAccCheckAliCloudGaResourceAttachmentDestroy verifies both objects this
// case manages: the association is gone, and the accelerator the case created
// itself is released. Skipping every non-attachment type would let a no-op
// accelerator delete pass unnoticed.
func testAccCheckAliCloudGaResourceAttachmentDestroy(s *terraform.State) error {
	meta := acctest.Provider.Meta()
	if meta == nil {
		return fmt.Errorf("provider metadata is not available for CheckDestroy")
	}
	client := meta.(*client.AliyunClient)

	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "alicloud_ga_resource_attachment":
			if err := checkGaResourceAttachmentDestroyed(client, rs); err != nil {
				return err
			}
		case "alicloud_ga_accelerator":
			if err := checkGaAcceleratorDestroyed(client, rs); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkGaResourceAttachmentDestroyed(client *client.AliyunClient, rs *terraform.ResourceState) error {
	parts, err := helper.ParseResourceIdWithEscaped(rs.Primary.ID, 4)
	if err != nil {
		return fmt.Errorf("unexpected resource attachment ID %q: %w", rs.Primary.ID, err)
	}
	for _, part := range parts {
		if part == "" {
			return fmt.Errorf("unexpected resource attachment ID %q: every segment must be non-empty", rs.Primary.ID)
		}
	}
	canonicalParts := append([]string(nil), parts...)
	for i, part := range canonicalParts {
		canonicalParts[i] = strings.NewReplacer("\\", "\\\\", ":", "\\:").Replace(part)
	}
	if canonicalId := strings.Join(canonicalParts, ":"); canonicalId != rs.Primary.ID {
		return fmt.Errorf("unexpected non-canonical resource attachment ID %q: use %q", rs.Primary.ID, canonicalId)
	}
	request := map[string]interface{}{
		"AcceleratorId":              parts[0],
		"RegionId":                   client.RegionId,
		"AssociatedResourceType":     parts[1],
		"AssociatedResourceRegionId": parts[2],
		"AssociatedResourceId":       parts[3],
	}
	response, err := client.RpcPost("Ga", "2019-11-20", "GetGlobalAcceleratorResources", nil, request, true)
	if err != nil {
		if isGaAcceleratorNotExist(err) {
			return nil
		}
		return fmt.Errorf("checking resource attachment %s: %s", rs.Primary.ID, err)
	}
	rawRecords, present := response["AssociatedResources"]
	if !present {
		return fmt.Errorf("AssociatedResources is missing from the GetGlobalAcceleratorResources response for %s", rs.Primary.ID)
	}
	if rawRecords == nil {
		return fmt.Errorf("AssociatedResources is null in the GetGlobalAcceleratorResources response for %s", rs.Primary.ID)
	}
	records, ok := rawRecords.([]interface{})
	if !ok {
		return fmt.Errorf("unexpected AssociatedResources type %T for %s", rawRecords, rs.Primary.ID)
	}
	for _, item := range records {
		record, ok := item.(map[string]interface{})
		if !ok {
			return fmt.Errorf("unexpected AssociatedResources element type %T for %s", item, rs.Primary.ID)
		}
		// Trim both sides the same way the resource does, so a decorated echo
		// cannot hide a binding that is still present.
		if rawRecordAcceleratorId, present := record["AcceleratorId"]; present {
			recordAcceleratorId, ok := rawRecordAcceleratorId.(string)
			if !ok {
				return fmt.Errorf("unexpected AcceleratorId type %T for %s", rawRecordAcceleratorId, rs.Primary.ID)
			}
			if trimmed := strings.TrimSpace(recordAcceleratorId); trimmed != "" && trimmed != parts[0] {
				continue
			}
		}
		recordResourceType, err := checkGaResourceAttachmentField(record, "AssociatedResourceType", rs.Primary.ID)
		if err != nil {
			return err
		}
		recordResourceRegionId, err := checkGaResourceAttachmentField(record, "AssociatedResourceRegionId", rs.Primary.ID)
		if err != nil {
			return err
		}
		recordResourceId, err := checkGaResourceAttachmentField(record, "AssociatedResourceId", rs.Primary.ID)
		if err != nil {
			return err
		}
		if recordResourceType == parts[1] && recordResourceRegionId == parts[2] && recordResourceId == parts[3] {
			return fmt.Errorf("resource attachment %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func checkGaResourceAttachmentField(record map[string]interface{}, field, id string) (string, error) {
	value, present := record[field]
	if !present {
		return "", fmt.Errorf("%s is missing from an AssociatedResources element for %s", field, id)
	}
	if value == nil {
		return "", fmt.Errorf("%s is null in an AssociatedResources element for %s", field, id)
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("unexpected %s type %T in an AssociatedResources element for %s", field, value, id)
	}
	return strings.TrimSpace(text), nil
}

func checkGaAcceleratorDestroyed(client *client.AliyunClient, rs *terraform.ResourceState) error {
	request := map[string]interface{}{
		"AcceleratorId": rs.Primary.ID,
		"RegionId":      client.RegionId,
	}
	response, err := client.RpcPost("Ga", "2019-11-20", "DescribeAccelerator", nil, request, true)
	if err != nil {
		if isGaAcceleratorNotExist(err) {
			return nil
		}
		return fmt.Errorf("checking accelerator %s created by this test: %s", rs.Primary.ID, err)
	}
	rawAcceleratorId, present := response["AcceleratorId"]
	if !present {
		return fmt.Errorf("AcceleratorId is missing from the DescribeAccelerator response for %s", rs.Primary.ID)
	}
	if rawAcceleratorId == nil {
		return fmt.Errorf("AcceleratorId is null in the DescribeAccelerator response for %s", rs.Primary.ID)
	}
	acceleratorId, ok := rawAcceleratorId.(string)
	if !ok {
		return fmt.Errorf("unexpected AcceleratorId type %T in the DescribeAccelerator response for %s", rawAcceleratorId, rs.Primary.ID)
	}
	if acceleratorId == rs.Primary.ID {
		return fmt.Errorf("accelerator %s created by this test still exists", rs.Primary.ID)
	}
	return fmt.Errorf("DescribeAccelerator returned AcceleratorId %q instead of %s; cleanup is unconfirmed", acceleratorId, rs.Primary.ID)
}

func isGaAcceleratorNotExist(err error) bool {
	var sdkErr *tea.SDKError
	return errors.As(err, &sdkErr) && tea.StringValue(sdkErr.Code) == "NotExist.Accelerator"
}

func testAccAliCloudGaResourceAttachmentConfig(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

data "alicloud_wafv3_instances" "default" {}

resource "alicloud_ga_accelerator" "default" {
  accelerator_name       = var.name
  description            = var.name
  bandwidth_billing_type = "CDT"
  payment_type           = "PayAsYouGo"
}

resource "alicloud_ga_resource_attachment" "default" {
  accelerator_id                = alicloud_ga_accelerator.default.id
  associated_resource_type      = "WAF"
  associated_resource_region_id = "cn-hangzhou"
  associated_resource_id        = data.alicloud_wafv3_instances.default.ids.0
}
`, name)
}

func testAccAliCloudGaResourceAttachmentConfigWithTimeouts(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

data "alicloud_wafv3_instances" "default" {}

resource "alicloud_ga_accelerator" "default" {
  accelerator_name       = var.name
  description            = var.name
  bandwidth_billing_type = "CDT"
  payment_type           = "PayAsYouGo"
}

resource "alicloud_ga_resource_attachment" "default" {
  accelerator_id                = alicloud_ga_accelerator.default.id
  associated_resource_type      = "WAF"
  associated_resource_region_id = "cn-hangzhou"
  associated_resource_id        = data.alicloud_wafv3_instances.default.ids.0

  timeouts {
    create = "10m"
  }
}
`, name)
}

func testAccAliCloudGaResourceAttachmentConfigComplete(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

data "alicloud_wafv3_instances" "default" {}

resource "alicloud_ga_accelerator" "default" {
  accelerator_name       = var.name
  description            = var.name
  bandwidth_billing_type = "CDT"
  payment_type           = "PayAsYouGo"
}

resource "alicloud_ga_resource_attachment" "default" {
  accelerator_id                = alicloud_ga_accelerator.default.id
  associated_resource_type      = "WAF"
  associated_resource_region_id = "cn-hangzhou"
  associated_resource_id        = data.alicloud_wafv3_instances.default.ids.0

  timeouts {
    create = "20m"
    read   = "5m"
    delete = "10m"
  }
}
`, name)
}

func testAccAliCloudGaResourceAttachmentConfigReplacement(name, acceleratorRef string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

data "alicloud_wafv3_instances" "default" {}

resource "alicloud_ga_accelerator" "default" {
  accelerator_name       = var.name
  description            = var.name
  bandwidth_billing_type = "CDT"
  payment_type           = "PayAsYouGo"
}

resource "alicloud_ga_accelerator" "replacement" {
  accelerator_name       = "${var.name}-replacement"
  description            = "${var.name}-replacement"
  bandwidth_billing_type = "CDT"
  payment_type           = "PayAsYouGo"
}

resource "alicloud_ga_resource_attachment" "default" {
  accelerator_id                = alicloud_ga_accelerator.%s.id
  associated_resource_type      = "WAF"
  associated_resource_region_id = "cn-hangzhou"
  associated_resource_id        = data.alicloud_wafv3_instances.default.ids.0
}
`, name, acceleratorRef)
}

func testAccAliCloudGaResourceAttachmentConfigInvalidType(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

data "alicloud_wafv3_instances" "default" {}

resource "alicloud_ga_accelerator" "default" {
  accelerator_name       = var.name
  description            = var.name
  bandwidth_billing_type = "CDT"
  payment_type           = "PayAsYouGo"
}

resource "alicloud_ga_resource_attachment" "default" {
  accelerator_id                = alicloud_ga_accelerator.default.id
  associated_resource_type      = "ECS"
  associated_resource_region_id = "cn-hangzhou"
  associated_resource_id        = data.alicloud_wafv3_instances.default.ids.0
}
`, name)
}

// The tests below drive the resource through its public entry
// (NewResourceAttachmentResource plus Configure, CRUD and ImportState) against an
// isolated HTTP endpoint. They assert the observable request count and order, so
// the retry, cancellation and identity behaviour is verified on the same path
// the provider uses instead of on private helpers.

const (
	gaAttachmentTestAcceleratorId = "ga-test"
	gaAttachmentTestResourceId    = "waf-test"
)

type gaAttachmentFakeAPI struct {
	mu      sync.Mutex
	counts  map[string]int
	handler func(action string, call int, w http.ResponseWriter, r *http.Request)
}

func (f *gaAttachmentFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("Action")
	f.mu.Lock()
	if f.counts == nil {
		f.counts = make(map[string]int)
	}
	f.counts[action]++
	call := f.counts[action]
	f.mu.Unlock()
	f.handler(action, call, w, r)
}

func (f *gaAttachmentFakeAPI) count(action string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.counts[action]
}

type gaAttachmentHarness struct {
	t          *testing.T
	client     *client.AliyunClient
	resource   frameworkresource.Resource
	importable frameworkresource.ResourceWithImportState
	schema     schema.Schema
}

type gaAttachmentTestModel struct {
	Id                         types.String   `tfsdk:"id"`
	AcceleratorId              types.String   `tfsdk:"accelerator_id"`
	AssociatedResourceType     types.String   `tfsdk:"associated_resource_type"`
	AssociatedResourceRegionId types.String   `tfsdk:"associated_resource_region_id"`
	AssociatedResourceId       types.String   `tfsdk:"associated_resource_id"`
	AssociatedMode             types.String   `tfsdk:"associated_mode"`
	State                      types.String   `tfsdk:"state"`
	Timeouts                   timeouts.Value `tfsdk:"timeouts"`
}

func newGaAttachmentHarness(t *testing.T, api *gaAttachmentFakeAPI) *gaAttachmentHarness {
	t.Helper()
	t.Setenv(helper.EnvRetryMax5xx, "")
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)

	client := newGaAttachmentTestClient(t, server.Listener.Addr().String())
	r := ga.NewResourceAttachmentResource()

	ctx := context.Background()
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}

	configurable, ok := r.(frameworkresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("the resource does not accept provider configuration")
	}
	configureResp := frameworkresource.ConfigureResponse{}
	configurable.Configure(ctx, frameworkresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}

	importable, ok := r.(frameworkresource.ResourceWithImportState)
	if !ok {
		t.Fatalf("the resource does not implement ImportState")
	}

	return &gaAttachmentHarness{t: t, client: client, resource: r, importable: importable, schema: schemaResp.Schema}
}

func newGaAttachmentTestClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-access-key").
		SetAccessKeySecret("test-access-secret"))
	if err != nil {
		t.Fatalf("building the test credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("ga", endpoint)
	conf := config.Config{
		Region:               config.Region("cn-hangzhou"),
		RegionId:             "cn-hangzhou",
		Protocol:             "HTTP",
		AccessKey:            "test-access-key",
		SecretKey:            "test-access-secret",
		Credential:           credential,
		Endpoints:            endpoints,
		AccountType:          "Domestic",
		SkipRegionValidation: true,
	}
	client, err := client.NewClient(&conf)
	if err != nil {
		t.Fatalf("building the isolated test client: %s", err)
	}
	return client
}

func (h *gaAttachmentHarness) create(ctx context.Context) *frameworkresource.CreateResponse {
	return h.createWithTimeouts(ctx, gaAttachmentNullTimeouts())
}

func (h *gaAttachmentHarness) createWithTimeouts(ctx context.Context, configuredTimeouts timeouts.Value) *frameworkresource.CreateResponse {
	return h.createWithModel(ctx, gaAttachmentTestModel{
		Id:                         types.StringNull(),
		AcceleratorId:              types.StringValue(gaAttachmentTestAcceleratorId),
		AssociatedResourceType:     types.StringValue("WAF"),
		AssociatedResourceRegionId: types.StringValue("cn-hangzhou"),
		AssociatedResourceId:       types.StringValue(gaAttachmentTestResourceId),
		AssociatedMode:             types.StringNull(),
		State:                      types.StringNull(),
		Timeouts:                   configuredTimeouts,
	})
}

// Framework initializes private state in production; reflection avoids importing its internal package here.
func gaAttachmentInitializePrivate(target any) {
	field := reflect.ValueOf(target).Elem().FieldByName("Private")
	field.Set(reflect.New(field.Type().Elem()))
}

func gaAttachmentCopyPrivate(source, target any) {
	sourceField := reflect.ValueOf(source).Elem().FieldByName("Private")
	reflect.ValueOf(target).Elem().FieldByName("Private").Set(sourceField)
}

func (h *gaAttachmentHarness) createWithModel(ctx context.Context, model gaAttachmentTestModel) *frameworkresource.CreateResponse {
	plan := tfsdk.Plan{Schema: h.schema}
	if diags := plan.Set(ctx, model); diags.HasError() {
		h.t.Fatalf("building the create plan: %v", diags)
	}
	resp := frameworkresource.CreateResponse{State: tfsdk.State{Schema: h.schema}}
	gaAttachmentInitializePrivate(&resp)
	h.resource.Create(ctx, frameworkresource.CreateRequest{
		Plan:   plan,
		Config: tfsdk.Config{Schema: h.schema},
	}, &resp)
	return &resp
}

// nullState returns an empty state of the resource schema, which is what the
// framework hands to ImportState before the import identifier is written.
func (h *gaAttachmentHarness) nullState(ctx context.Context) tfsdk.State {
	state := tfsdk.State{Schema: h.schema}
	state.RemoveResource(ctx)
	return state
}

func (h *gaAttachmentHarness) state(t *testing.T, ctx context.Context, id string) tfsdk.State {
	t.Helper()
	return h.stateWithTimeouts(t, ctx, id, gaAttachmentNullTimeouts())
}

func (h *gaAttachmentHarness) stateWithTimeouts(t *testing.T, ctx context.Context, id string, configuredTimeouts timeouts.Value) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: h.schema}
	if diags := state.Set(ctx, gaAttachmentTestModel{
		Id:                         types.StringValue(id),
		AcceleratorId:              types.StringValue(gaAttachmentTestAcceleratorId),
		AssociatedResourceType:     types.StringValue("WAF"),
		AssociatedResourceRegionId: types.StringValue("cn-hangzhou"),
		AssociatedResourceId:       types.StringValue(gaAttachmentTestResourceId),
		AssociatedMode:             types.StringValue("Associated"),
		State:                      types.StringValue("active"),
		Timeouts:                   configuredTimeouts,
	}); diags.HasError() {
		t.Fatalf("building the state: %v", diags)
	}
	return state
}

func (h *gaAttachmentHarness) read(ctx context.Context, state tfsdk.State) *frameworkresource.ReadResponse {
	req := frameworkresource.ReadRequest{State: state}
	gaAttachmentInitializePrivate(&req)
	resp := frameworkresource.ReadResponse{State: state}
	gaAttachmentInitializePrivate(&resp)
	h.resource.Read(ctx, req, &resp)
	return &resp
}

func (h *gaAttachmentHarness) delete(ctx context.Context, state tfsdk.State) *frameworkresource.DeleteResponse {
	req := frameworkresource.DeleteRequest{State: state}
	gaAttachmentInitializePrivate(&req)
	resp := frameworkresource.DeleteResponse{State: state}
	gaAttachmentInitializePrivate(&resp)
	h.resource.Delete(ctx, req, &resp)
	return &resp
}

// gaAttachmentTimeouts builds a timeouts block with the given operation values.
func gaAttachmentTimeouts(create, read, deleteTimeout string) timeouts.Value {
	return timeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"delete": types.StringType,
	}, map[string]attr.Value{
		"create": types.StringValue(create),
		"read":   types.StringValue(read),
		"delete": types.StringValue(deleteTimeout),
	})}
}

// gaAttachmentNullTimeouts builds the unset timeouts block value with the same
// object type the schema declares, so the public entry sees a real null block
// instead of a zero value with no attribute types.
func gaAttachmentNullTimeouts() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"delete": types.StringType,
	})}
}

func gaAttachmentRecord(state string) map[string]interface{} {
	return map[string]interface{}{
		"AcceleratorId":              gaAttachmentTestAcceleratorId,
		"AssociatedResourceType":     "WAF",
		"AssociatedResourceRegionId": "cn-hangzhou",
		"AssociatedResourceId":       gaAttachmentTestResourceId,
		"AssociatedMode":             "Associated",
		"State":                      state,
	}
}

func writeGaAttachmentJSON(w http.ResponseWriter, status int, body map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeGaAttachmentRawBody(w http.ResponseWriter, status int, body string) {
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

var gaAttachmentUnreadableBodies = []struct {
	name string
	body string
}{
	{name: "empty_body", body: ""},
	{name: "non_json", body: "<html>gateway response</html>"},
	{name: "non_object_json", body: `["not","an","object"]`},
}

func diagnosticsContain(diags diag.Diagnostics, want string) bool {
	for _, d := range diags.Errors() {
		if strings.Contains(d.Summary(), want) || strings.Contains(d.Detail(), want) {
			return true
		}
	}
	return false
}

func TestUnitGaResourceAttachmentCreateRetriesOnlyDefiniteRejection(t *testing.T) {
	associated := false
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			if call == 1 {
				writeGaAttachmentJSON(w, http.StatusBadRequest, map[string]interface{}{
					"Code":      "StateError.Accelerator",
					"Message":   "the accelerator is being configured",
					"RequestId": "req-ga-rejected",
				})
				return
			}
			associated = true
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{"RequestId": "req-ga-associated"})
		case "GetGlobalAcceleratorResources":
			records := []interface{}{}
			if associated {
				records = append(records, gaAttachmentRecord("active"))
			}
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": records,
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp := h.create(ctx)
	if resp.Diagnostics.HasError() {
		t.Fatalf("creating after a definite rejection: %v", resp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got != 2 {
		t.Fatalf("expected a retry after the definite rejection: got %d AssociateResources requests, want 2", got)
	}

	var created gaAttachmentTestModel
	if diags := resp.State.Get(ctx, &created); diags.HasError() {
		t.Fatalf("reading the created state: %v", diags)
	}
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
	if created.Id.ValueString() != wantId {
		t.Fatalf("created id = %q, want %q", created.Id.ValueString(), wantId)
	}
	if created.AssociatedMode.ValueString() != "Associated" || created.State.ValueString() != "active" {
		t.Fatalf("computed values were not read back: mode=%q state=%q", created.AssociatedMode.ValueString(), created.State.ValueString())
	}
}

func TestUnitGaResourceAttachmentCreateDoesNotMarkDefiniteRejectionDeadlineUnknown(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			writeGaAttachmentJSON(w, http.StatusBadRequest, map[string]interface{}{
				"Code":      "StateError.Accelerator",
				"Message":   "the accelerator is being configured",
				"RequestId": "req-ga-rejected-deadline",
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{},
			})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp := h.createWithTimeouts(ctx, gaAttachmentTimeouts("2s", "5m", "10m"))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the short create timeout to end the definite-rejection retry")
	}
	if diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
		t.Fatalf("a deadline after only definite rejections must not become an unknown outcome: %v", resp.Diagnostics)
	}
	if !diagnosticsContain(resp.Diagnostics, "context deadline exceeded") {
		t.Fatalf("the operation deadline must be preserved after a definite rejection: %v", resp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got < 1 {
		t.Fatalf("expected at least one definite rejection before the deadline, got %d writes", got)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
		t.Fatalf("an already-decided rejection must only perform the Create preflight read: got %d reads", got)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("a definite-rejection deadline must not persist a resource state: %#v", resp.State.Raw)
	}
}

func TestUnitGaResourceAttachmentCreateDoesNotAdoptPreexistingAssociation(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "GetGlobalAcceleratorResources":
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp := h.create(ctx)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to reject a pre-existing association instead of adopting it")
	}
	if !diagnosticsContain(resp.Diagnostics, "already exists") {
		t.Fatalf("expected an already-exists diagnostic, got %v", resp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got != 0 {
		t.Fatalf("pre-existing association must not be written again: got %d AssociateResources calls", got)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("a rejected adoption must not persist an ID: %#v", resp.State.Raw)
	}
	deleteResp := h.delete(ctx, resp.State)
	if !deleteResp.Diagnostics.HasError() {
		t.Fatal("expected the null-state delete to fail before any cloud request")
	}
	if got := api.count("DisassociateResources"); got != 0 {
		t.Fatalf("the rejected adoption must not lead to deletion of the pre-existing association: got %d DisassociateResources calls", got)
	}
}

func TestUnitGaResourceAttachmentCreateConfirmsObservedUnknownOutcomeAndDeletes(t *testing.T) {
	visible := false
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			visible = true
			writeGaAttachmentJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"Code":    "InternalError",
				"Message": "the write response was lost",
			})
		case "DisassociateResources":
			visible = false
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
		case "GetGlobalAcceleratorResources":
			records := []interface{}{}
			if visible {
				records = append(records, gaAttachmentRecord("active"))
			}
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": records,
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	resp := h.create(ctx)
	if resp.Diagnostics.HasError() {
		t.Fatalf("the observed association must complete Create: %v", resp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got != 1 {
		t.Fatalf("the unknown write must not be replayed, got %d writes", got)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 3 {
		t.Fatalf("expected preflight, effect observation and active-wait reads, got %d", got)
	}
	marker, markerDiags := resp.Private.GetKey(ctx, "create_ownership_unconfirmed")
	if markerDiags.HasError() || len(marker) != 0 {
		t.Fatalf("an observed Create effect must confirm ownership: marker=%q diagnostics=%v", marker, markerDiags)
	}

	deleteReq := frameworkresource.DeleteRequest{State: resp.State}
	gaAttachmentCopyPrivate(resp, &deleteReq)
	deleteResp := frameworkresource.DeleteResponse{State: resp.State}
	gaAttachmentCopyPrivate(resp, &deleteResp)
	h.resource.Delete(ctx, deleteReq, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("the confirmed association must converge through Delete: %v", deleteResp.Diagnostics)
	}
	if got := api.count("DisassociateResources"); got != 1 {
		t.Fatalf("Delete must disassociate the confirmed association exactly once, got %d writes", got)
	}
	if visible {
		t.Fatal("Delete must remove the confirmed association")
	}
}

func TestUnitGaResourceAttachmentCreateRetainsUnknownOutcomeAfterExplicitCancellation(t *testing.T) {
	writeStarted := make(chan struct{})
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			close(writeStarted)
			time.Sleep(6 * time.Second)
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{"RequestId": "req-ga-cancelled-late"})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{},
			})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-writeStarted
		cancel()
	}()
	defer cancel()

	started := time.Now()
	resp := h.create(ctx)
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("explicit cancellation must end Create promptly: elapsed %s", elapsed)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected explicit cancellation to report an unknown write outcome")
	}
	if !diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
		t.Fatalf("explicitly cancelled in-flight write must remain unknown, got %v", resp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got != 1 {
		t.Fatalf("the cancelled write must not be replayed: got %d AssociateResources calls", got)
	}
	var created gaAttachmentTestModel
	if diags := resp.State.Get(context.Background(), &created); diags.HasError() {
		t.Fatalf("reading the retained create state: %v", diags)
	}
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
	if created.Id.ValueString() != wantId {
		t.Fatalf("explicit cancellation must retain the recovery ID: got %q, want %q", created.Id.ValueString(), wantId)
	}
}

func TestUnitGaResourceAttachmentDeleteRetainsStateAfterExplicitCancellation(t *testing.T) {
	writeStarted := make(chan struct{})
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "DisassociateResources":
			close(writeStarted)
			time.Sleep(6 * time.Second)
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
			})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-writeStarted
		cancel()
	}()
	defer cancel()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	started := time.Now()
	resp := h.delete(ctx, h.state(t, context.Background(), wantId))
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("explicit cancellation must end Delete promptly: elapsed %s", elapsed)
	}
	if !resp.Diagnostics.HasError() || !diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
		t.Fatalf("explicitly cancelled in-flight delete must remain unknown, got %v", resp.Diagnostics)
	}
	if got := api.count("DisassociateResources"); got != 1 {
		t.Fatalf("the cancelled delete must not be replayed: got %d writes", got)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
		t.Fatalf("the cancelled delete must not observe effects with a cancelled context: got %d reads", got)
	}
	var retained gaAttachmentTestModel
	if diags := resp.State.Get(context.Background(), &retained); diags.HasError() {
		t.Fatalf("reading the retained delete state: %v", diags)
	}
	if retained.Id.ValueString() != wantId {
		t.Fatalf("explicit cancellation must retain the resource ID: got %q, want %q", retained.Id.ValueString(), wantId)
	}
}

func TestUnitGaResourceAttachmentWriteCancellationRetainsUnknownOutcome(t *testing.T) {
	for _, operation := range []string{"create", "delete"} {
		t.Run(operation, func(t *testing.T) {
			writeAction := "AssociateResources"
			if operation == "delete" {
				writeAction = "DisassociateResources"
			}
			var cancel context.CancelFunc
			api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
				if action == writeAction {
					cancel()
					writeGaAttachmentRawBody(w, http.StatusOK, "")
					return
				}
				records := []interface{}{}
				if operation == "delete" {
					records = append(records, gaAttachmentRecord("active"))
				}
				writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
					"AssociatedResources": records,
				})
			}}

			h := newGaAttachmentHarness(t, api)
			ctx, cancelOperation := context.WithCancel(context.Background())
			cancel = cancelOperation
			defer cancelOperation()
			wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
			var diags diag.Diagnostics
			var state tfsdk.State
			if operation == "create" {
				resp := h.create(ctx)
				diags = resp.Diagnostics
				state = resp.State
			} else {
				resp := h.delete(ctx, h.state(t, context.Background(), wantId))
				diags = resp.Diagnostics
				state = resp.State
			}

			if !diags.HasError() || !diagnosticsContain(diags, "outcome is unknown") {
				t.Fatalf("an in-flight write cancelled by the RPC must remain unknown, got %v", diags)
			}
			if !diagnosticsContain(diags, "context canceled") {
				t.Fatalf("explicit cancellation must remain visible in the diagnostic chain: %v", diags)
			}
			if got := api.count(writeAction); got != 1 {
				t.Fatalf("the cancelled write must not be replayed: got %d %s calls", got, writeAction)
			}
			if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
				t.Fatalf("cancelled recovery must not read with a cancelled context: got %d reads", got)
			}
			var retained gaAttachmentTestModel
			if getDiags := state.Get(context.Background(), &retained); getDiags.HasError() {
				t.Fatalf("reading the retained state: %v", getDiags)
			}
			if retained.Id.ValueString() != wantId {
				t.Fatalf("the cancelled write must retain its recovery ID: got %q, want %q", retained.Id.ValueString(), wantId)
			}
		})
	}
}

func TestUnitGaResourceAttachmentUnconfirmedCreateRemainsRecoverableWhileInvisible(t *testing.T) {
	visible := false
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		if action == "AssociateResources" {
			writeGaAttachmentJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"Code":    "InternalError",
				"Message": "the write response was lost",
			})
			return
		}
		records := []interface{}{}
		if visible {
			records = append(records, gaAttachmentRecord("active"))
		}
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": records,
		})
	}}
	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	createResp := h.createWithTimeouts(ctx, gaAttachmentTimeouts("50ms", "5m", "5m"))
	if !createResp.Diagnostics.HasError() || !diagnosticsContain(createResp.Diagnostics, "outcome is unknown") {
		t.Fatalf("the lost write response must remain an unknown outcome: %v", createResp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got != 1 {
		t.Fatalf("the unknown write must not be replayed: got %d writes", got)
	}

	readReq := frameworkresource.ReadRequest{State: createResp.State}
	gaAttachmentCopyPrivate(createResp, &readReq)
	readResp := frameworkresource.ReadResponse{State: createResp.State}
	gaAttachmentCopyPrivate(createResp, &readResp)
	h.resource.Read(ctx, readReq, &readResp)
	if !readResp.Diagnostics.HasError() || !diagnosticsContain(readResp.Diagnostics, "ownership is unconfirmed") {
		t.Fatalf("Read must not turn an unconfirmed Create into confirmed absence: %v", readResp.Diagnostics)
	}
	readMarker, markerDiags := readResp.Private.GetKey(ctx, "create_ownership_unconfirmed")
	if markerDiags.HasError() || string(readMarker) != "true" {
		t.Fatalf("Read must retain the unconfirmed private marker: marker=%q diagnostics=%v", readMarker, markerDiags)
	}

	var planned gaAttachmentTestModel
	if diags := readResp.State.Get(ctx, &planned); diags.HasError() {
		t.Fatalf("building the update plan: %v", diags)
	}
	planned.Timeouts = gaAttachmentTimeouts("5m", "5m", "6m")
	plan := tfsdk.Plan{Schema: h.schema}
	if diags := plan.Set(ctx, planned); diags.HasError() {
		t.Fatalf("encoding the update plan: %v", diags)
	}
	updateReq := frameworkresource.UpdateRequest{Plan: plan, State: readResp.State}
	gaAttachmentCopyPrivate(&readResp, &updateReq)
	updateResp := frameworkresource.UpdateResponse{State: tfsdk.State{Schema: h.schema}}
	if diags := updateResp.State.Set(ctx, planned); diags.HasError() {
		t.Fatalf("initializing the update response: %v", diags)
	}
	gaAttachmentCopyPrivate(&readResp, &updateResp)
	h.resource.Update(ctx, updateReq, &updateResp)
	if !updateResp.Diagnostics.HasError() || !diagnosticsContain(updateResp.Diagnostics, "ownership is unconfirmed") {
		t.Fatalf("Update must not turn an unconfirmed Create into confirmed absence: %v", updateResp.Diagnostics)
	}
	updateMarker, markerDiags := updateResp.Private.GetKey(ctx, "create_ownership_unconfirmed")
	if markerDiags.HasError() || string(updateMarker) != "true" {
		t.Fatalf("Update must retain the unconfirmed private marker: marker=%q diagnostics=%v", updateMarker, markerDiags)
	}

	readsBeforeDelete := api.count("GetGlobalAcceleratorResources")
	deleteReq := frameworkresource.DeleteRequest{State: updateResp.State}
	gaAttachmentCopyPrivate(&updateResp, &deleteReq)
	deleteResp := frameworkresource.DeleteResponse{State: updateResp.State}
	gaAttachmentCopyPrivate(&updateResp, &deleteResp)
	h.resource.Delete(ctx, deleteReq, &deleteResp)
	if !deleteResp.Diagnostics.HasError() || !diagnosticsContain(deleteResp.Diagnostics, "ownership is unconfirmed") {
		t.Fatalf("Delete must not succeed while Create ownership is unconfirmed: %v", deleteResp.Diagnostics)
	}
	if got := api.count("DisassociateResources"); got != 0 {
		t.Fatalf("Delete must not disassociate an unconfirmed Create: got %d writes", got)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != readsBeforeDelete {
		t.Fatalf("Delete must not turn a missing record into success: reads changed from %d to %d", readsBeforeDelete, got)
	}
	deleteMarker, markerDiags := deleteResp.Private.GetKey(ctx, "create_ownership_unconfirmed")
	if markerDiags.HasError() || string(deleteMarker) != "true" {
		t.Fatalf("Delete must retain the unconfirmed private marker: marker=%q diagnostics=%v", deleteMarker, markerDiags)
	}

	visible = true
	visibleReadReq := frameworkresource.ReadRequest{State: deleteResp.State}
	gaAttachmentCopyPrivate(&deleteResp, &visibleReadReq)
	visibleReadResp := frameworkresource.ReadResponse{State: deleteResp.State}
	gaAttachmentCopyPrivate(&deleteResp, &visibleReadResp)
	h.resource.Read(ctx, visibleReadReq, &visibleReadResp)
	if visibleReadResp.Diagnostics.HasError() {
		t.Fatalf("Read must refresh the late-visible association without dropping recovery state: %v", visibleReadResp.Diagnostics)
	}
	var visibleState gaAttachmentTestModel
	if diags := visibleReadResp.State.Get(ctx, &visibleState); diags.HasError() {
		t.Fatalf("decoding the late-visible state: %v", diags)
	}
	if visibleState.State.ValueString() != "active" || visibleState.AssociatedMode.ValueString() != "Associated" {
		t.Fatalf("late-visible computed values were not refreshed: mode=%q state=%q", visibleState.AssociatedMode.ValueString(), visibleState.State.ValueString())
	}
	visibleMarker, markerDiags := visibleReadResp.Private.GetKey(ctx, "create_ownership_unconfirmed")
	if markerDiags.HasError() || string(visibleMarker) != "true" {
		t.Fatalf("late-visible Read must retain the unconfirmed private marker: marker=%q diagnostics=%v", visibleMarker, markerDiags)
	}
	visibleDeleteReq := frameworkresource.DeleteRequest{State: visibleReadResp.State}
	gaAttachmentCopyPrivate(&visibleReadResp, &visibleDeleteReq)
	visibleDeleteResp := frameworkresource.DeleteResponse{State: visibleReadResp.State}
	gaAttachmentCopyPrivate(&visibleReadResp, &visibleDeleteResp)
	h.resource.Delete(ctx, visibleDeleteReq, &visibleDeleteResp)
	if !visibleDeleteResp.Diagnostics.HasError() || !diagnosticsContain(visibleDeleteResp.Diagnostics, "ownership is unconfirmed") {
		t.Fatalf("late visibility must not bypass ownership protection: %v", visibleDeleteResp.Diagnostics)
	}
	visibleDeleteMarker, markerDiags := visibleDeleteResp.Private.GetKey(ctx, "create_ownership_unconfirmed")
	if markerDiags.HasError() || string(visibleDeleteMarker) != "true" {
		t.Fatalf("late-visible Delete must retain the unconfirmed private marker: marker=%q diagnostics=%v", visibleDeleteMarker, markerDiags)
	}
	if got := api.count("DisassociateResources"); got != 0 {
		t.Fatalf("late visibility must not permit DisassociateResources: got %d writes", got)
	}

	for name, state := range map[string]tfsdk.State{
		"read":   readResp.State,
		"update": updateResp.State,
		"delete": deleteResp.State,
	} {
		var retained gaAttachmentTestModel
		if diags := state.Get(ctx, &retained); diags.HasError() {
			t.Fatalf("reading the retained %s state: %v", name, diags)
		}
		wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
		if retained.Id.ValueString() != wantId {
			t.Fatalf("%s dropped the recovery ID: got %q, want %q", name, retained.Id.ValueString(), wantId)
		}
	}
}

func TestUnitGaResourceAttachmentDeleteDoesNotMarkPersistentThrottlingUnknown(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "DisassociateResources":
			writeGaAttachmentJSON(w, http.StatusBadRequest, map[string]interface{}{
				"Code":    "Throttling",
				"Message": "request throttled",
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
			})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
	resp := h.delete(ctx, h.stateWithTimeouts(t, ctx, wantId, gaAttachmentTimeouts("5m", "5m", "50ms")))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the throttled delete to fail with a definite rejection")
	}
	if diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
		t.Fatalf("persistent definite throttling must not become an unknown outcome: %v", resp.Diagnostics)
	}
	if !diagnosticsContain(resp.Diagnostics, "context deadline exceeded") {
		t.Fatalf("the delete deadline must be preserved after throttling: %v", resp.Diagnostics)
	}
	if got := api.count("DisassociateResources"); got < 1 {
		t.Fatalf("expected at least one throttled delete write, got %d", got)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
		t.Fatalf("definite throttling must only perform the initial Delete read: got %d reads", got)
	}
	var retained gaAttachmentTestModel
	if diags := resp.State.Get(ctx, &retained); diags.HasError() {
		t.Fatalf("reading the retained delete state: %v", diags)
	}
	if retained.Id.ValueString() != wantId {
		t.Fatalf("persistent throttling must retain the resource ID: got %q, want %q", retained.Id.ValueString(), wantId)
	}
}

func TestUnitGaResourceAttachmentCreateDoesNotMarkPersistentThrottlingUnknown(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			writeGaAttachmentJSON(w, http.StatusBadRequest, map[string]interface{}{
				"Code":      "Throttling",
				"Message":   "request throttled",
				"RequestId": "req-ga-throttled",
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{},
			})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp := h.createWithTimeouts(ctx, gaAttachmentTimeouts("50ms", "5m", "10m"))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the throttled create to fail with a definite rejection")
	}
	if diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
		t.Fatalf("persistent definite throttling must not become an unknown outcome: %v", resp.Diagnostics)
	}
	if !diagnosticsContain(resp.Diagnostics, "context deadline exceeded") {
		t.Fatalf("the create deadline must be preserved after throttling: %v", resp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got < 1 {
		t.Fatalf("expected at least one throttled create write, got %d", got)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
		t.Fatalf("definite throttling must only perform the Create preflight read: got %d reads", got)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("persistent definite throttling must not persist an ID: %#v", resp.State.Raw)
	}
}

func TestUnitGaResourceAttachmentCreateRetainsUnknownSecondAttemptAfterDefiniteRejection(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			if call == 1 {
				writeGaAttachmentJSON(w, http.StatusBadRequest, map[string]interface{}{
					"Code":      "StateError.Accelerator",
					"Message":   "the accelerator is being configured",
					"RequestId": "req-ga-rejected-first",
				})
				return
			}
			time.Sleep(6 * time.Second)
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{"RequestId": "req-ga-second-late"})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{},
			})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp := h.createWithTimeouts(ctx, gaAttachmentTimeouts("5500ms", "5m", "10m"))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the abandoned second write to report an unknown outcome")
	}
	if !diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
		t.Fatalf("the abandoned second write must remain an unknown outcome, got %v", resp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got != 2 {
		t.Fatalf("expected one definite rejection and one abandoned write, got %d writes", got)
	}
	var created gaAttachmentTestModel
	if diags := resp.State.Get(context.Background(), &created); diags.HasError() {
		t.Fatalf("reading the retained create state: %v", diags)
	}
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
	if created.Id.ValueString() != wantId {
		t.Fatalf("the abandoned second write must retain its recovery ID: got %q, want %q", created.Id.ValueString(), wantId)
	}
}

func TestUnitGaResourceAttachmentCreateDoesNotReplayUnknownOutcome(t *testing.T) {
	visible := false
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			writeGaAttachmentJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"Code":      "InternalError",
				"Message":   "gateway failure after accepting the request",
				"RequestId": "req-ga-lost",
			})
		case "GetGlobalAcceleratorResources":
			records := []interface{}{}
			if visible {
				records = append(records, gaAttachmentRecord("active"))
			}
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": records,
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp := h.create(ctx)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the create to report an unknown outcome, got success")
	}
	if got := api.count("AssociateResources"); got != 1 {
		t.Fatalf("the write must not be replayed after an unknown outcome: got %d AssociateResources requests, want 1", got)
	}
	if !diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
		t.Fatalf("the error must state that the outcome is unknown, got %v", resp.Diagnostics)
	}

	var created gaAttachmentTestModel
	if diags := resp.State.Get(context.Background(), &created); diags.HasError() {
		t.Fatalf("reading the retained create state: %v", diags)
	}
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
	if created.Id.ValueString() != wantId {
		t.Fatalf("the unknown-outcome create must retain its recoverable id: got %q, want %q", created.Id.ValueString(), wantId)
	}
	if !created.AssociatedMode.IsNull() || !created.State.IsNull() {
		t.Fatalf("unobserved computed values must be null: mode=%q state=%q", created.AssociatedMode.ValueString(), created.State.ValueString())
	}

	visible = true
	readResp := h.read(context.Background(), resp.State)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("reading the association after it becomes visible: %v", readResp.Diagnostics)
	}
	var recovered gaAttachmentTestModel
	if diags := readResp.State.Get(context.Background(), &recovered); diags.HasError() {
		t.Fatalf("reading the recovered state: %v", diags)
	}
	if recovered.Id.ValueString() != wantId || recovered.AssociatedMode.ValueString() != "Associated" || recovered.State.ValueString() != "active" {
		t.Fatalf("unexpected recovered state: id=%q mode=%q state=%q", recovered.Id.ValueString(), recovered.AssociatedMode.ValueString(), recovered.State.ValueString())
	}
}

func TestUnitGaResourceAttachmentCreateDoesNotReplayUnreadableOutcome(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusInternalServerError} {
		for _, body := range gaAttachmentUnreadableBodies {
			t.Run(fmt.Sprintf("%d/%s", status, body.name), func(t *testing.T) {
				visible := false
				wrote := false
				var cancel context.CancelFunc
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					switch action {
					case "AssociateResources":
						wrote = true
						writeGaAttachmentRawBody(w, status, body.body)
					case "GetGlobalAcceleratorResources":
						records := []interface{}{}
						if visible {
							records = append(records, gaAttachmentRecord("active"))
						} else if wrote {
							cancel()
						}
						writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
							"AssociatedResources": records,
						})
					default:
						writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
					}
				}}

				h := newGaAttachmentHarness(t, api)
				ctx, cancelOperation := context.WithCancel(context.Background())
				cancel = cancelOperation
				defer cancelOperation()

				resp := h.create(ctx)
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected the create to report an unknown outcome, got success")
				}
				if got := api.count("AssociateResources"); got != 1 {
					t.Fatalf("the unreadable write must not be replayed: got %d AssociateResources requests, want 1", got)
				}
				if !diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
					t.Fatalf("the error must state that the outcome is unknown, got %v", resp.Diagnostics)
				}

				var created gaAttachmentTestModel
				if diags := resp.State.Get(context.Background(), &created); diags.HasError() {
					t.Fatalf("reading the retained create state: %v", diags)
				}
				wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
				if created.Id.ValueString() != wantId {
					t.Fatalf("the unreadable-outcome create must retain its recoverable id: got %q, want %q", created.Id.ValueString(), wantId)
				}
				if !created.AssociatedMode.IsNull() || !created.State.IsNull() {
					t.Fatalf("unobserved computed values must be null: mode=%q state=%q", created.AssociatedMode.ValueString(), created.State.ValueString())
				}

				visible = true
				readResp := h.read(context.Background(), resp.State)
				if readResp.Diagnostics.HasError() {
					t.Fatalf("reading the association after it becomes visible: %v", readResp.Diagnostics)
				}
				var recovered gaAttachmentTestModel
				if diags := readResp.State.Get(context.Background(), &recovered); diags.HasError() {
					t.Fatalf("reading the recovered state: %v", diags)
				}
				if recovered.Id.ValueString() != wantId || recovered.AssociatedMode.ValueString() != "Associated" || recovered.State.ValueString() != "active" {
					t.Fatalf("unexpected recovered state: id=%q mode=%q state=%q", recovered.Id.ValueString(), recovered.AssociatedMode.ValueString(), recovered.State.ValueString())
				}
				if got := api.count("GetGlobalAcceleratorResources"); got != 3 {
					t.Fatalf("expected the Create preflight, one effect observation and one recovery read, got %d reads", got)
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentCreateUsesConfiguredTimeout(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			time.Sleep(2 * time.Second)
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{"RequestId": "req-ga-slow"})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{},
			})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	started := time.Now()
	resp := h.createWithTimeouts(ctx, gaAttachmentTimeouts("1s", "5m", "10m"))
	elapsed := time.Since(started)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the create to fail when the configured create timeout expires")
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("the configured create timeout was not consumed: elapsed %s", elapsed)
	}
	if got := api.count("AssociateResources"); got != 1 {
		t.Fatalf("expected exactly one write attempt, got %d", got)
	}
}

func TestUnitGaResourceAttachmentReadUsesBoundedRetryPolicy(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"Code":      "InternalError",
			"Message":   "persistent gateway failure",
			"RequestId": "req-ga-persistent-500",
		})
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	resp := h.read(ctx, h.stateWithTimeouts(t, ctx, wantId, gaAttachmentTimeouts("5m", "30s", "10m")))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the persistent 500 read to fail after the shared retry budget is exhausted")
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 3 {
		t.Fatalf("persistent generic 500 must stop after one attempt and two retries: got %d reads, want 3", got)
	}
}

func TestUnitGaResourceAttachmentReadUsesConfiguredTimeout(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
		})
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	started := time.Now()
	resp := h.read(ctx, h.stateWithTimeouts(t, ctx, wantId, gaAttachmentTimeouts("5m", "1s", "10m")))
	elapsed := time.Since(started)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the read to fail when the configured read timeout expires")
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("the configured read timeout was not consumed: elapsed %s", elapsed)
	}
}

func TestUnitGaResourceAttachmentDeleteUsesConfiguredTimeout(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
		})
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	started := time.Now()
	resp := h.delete(ctx, h.stateWithTimeouts(t, ctx, wantId, gaAttachmentTimeouts("5m", "5m", "1s")))
	elapsed := time.Since(started)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the delete to fail when the configured delete timeout expires")
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("the configured delete timeout was not consumed: elapsed %s", elapsed)
	}
}

func TestUnitGaResourceAttachmentCreateHonoursCancellation(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "AssociateResources":
			time.Sleep(2 * time.Second)
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{"RequestId": "req-ga-slow"})
		case "GetGlobalAcceleratorResources":
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{},
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	started := time.Now()
	resp := h.create(ctx)
	elapsed := time.Since(started)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the create to fail when the operation deadline expires")
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("the create did not return at the deadline: elapsed %s", elapsed)
	}
	if got := api.count("AssociateResources"); got != 1 {
		t.Fatalf("expected exactly one write attempt, got %d", got)
	}
}

func TestUnitGaResourceAttachmentReadSurfacesMalformedResponse(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": "not-a-list",
		})
	}}

	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	resp := h.read(ctx, h.state(t, ctx, wantId))
	if !resp.Diagnostics.HasError() {
		t.Fatal("a malformed list must be an error, not a missing association")
	}
	var got types.String
	if diags := resp.State.GetAttribute(ctx, path.Root("id"), &got); diags.HasError() {
		t.Fatalf("reading the retained id: %v", diags)
	}
	if got.ValueString() != wantId {
		t.Fatalf("the id was dropped on a malformed response: got %q, want %q", got.ValueString(), wantId)
	}
}

func TestUnitGaResourceAttachmentReadRejectsAmbiguousAssociatedResources(t *testing.T) {
	testCases := []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "null", response: map[string]interface{}{"AssociatedResources": nil}},
		{name: "missing", response: map[string]interface{}{}},
		{name: "malformed element", response: map[string]interface{}{"AssociatedResources": []interface{}{"not-an-object"}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
				writeGaAttachmentJSON(w, http.StatusOK, testCase.response)
			}}
			h := newGaAttachmentHarness(t, api)
			ctx := context.Background()
			wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

			resp := h.read(ctx, h.state(t, ctx, wantId))
			if !resp.Diagnostics.HasError() || !diagnosticsContain(resp.Diagnostics, "AssociatedResources") {
				t.Fatalf("an ambiguous association list must be diagnosable, got %v", resp.Diagnostics)
			}
			if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
				t.Fatalf("a non-retryable malformed response must be read once, got %d reads", got)
			}
			var gotId types.String
			if diags := resp.State.GetAttribute(ctx, path.Root("id"), &gotId); diags.HasError() {
				t.Fatalf("reading the retained id: %v", diags)
			}
			if gotId.ValueString() != wantId {
				t.Fatalf("the id was dropped on an ambiguous response: got %q, want %q", gotId.ValueString(), wantId)
			}
		})
	}
}

func TestUnitGaResourceAttachmentDeleteRejectsNullAssociatedResources(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{"AssociatedResources": nil})
	}}
	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	resp := h.delete(ctx, h.state(t, ctx, wantId))
	if !resp.Diagnostics.HasError() || !diagnosticsContain(resp.Diagnostics, "AssociatedResources is null") {
		t.Fatalf("a null association list must fail Delete, got %v", resp.Diagnostics)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
		t.Fatalf("Delete must stop after the malformed initial read, got %d reads", got)
	}
	if got := api.count("DisassociateResources"); got != 0 {
		t.Fatalf("Delete must not unbind after an ambiguous read, got %d writes", got)
	}
	var gotId types.String
	if diags := resp.State.GetAttribute(ctx, path.Root("id"), &gotId); diags.HasError() {
		t.Fatalf("reading the retained id: %v", diags)
	}
	if gotId.ValueString() != wantId {
		t.Fatalf("Delete dropped the id after an ambiguous response: got %q, want %q", gotId.ValueString(), wantId)
	}
}

func TestUnitGaResourceAttachmentRejectsMalformedIdentityFields(t *testing.T) {
	testCases := []struct {
		name    string
		id      string
		field   string
		value   interface{}
		missing bool
	}{
		{name: "numeric resource id", id: "ga-test:WAF:cn-hangzhou:123", field: "AssociatedResourceId", value: float64(123)},
		{name: "null resource id", id: "ga-test:WAF:cn-hangzhou:<nil>", field: "AssociatedResourceId", value: nil},
		{name: "missing resource type", id: "ga-test:WAF:cn-hangzhou:waf-test", field: "AssociatedResourceType", missing: true},
		{name: "null accelerator id", id: "ga-test:WAF:cn-hangzhou:waf-test", field: "AcceleratorId", value: nil},
	}
	for _, testCase := range testCases {
		for _, operation := range []string{"read", "delete", "checkDestroy"} {
			t.Run(testCase.name+"/"+operation, func(t *testing.T) {
				record := gaAttachmentRecord("active")
				if testCase.missing {
					delete(record, testCase.field)
				} else {
					record[testCase.field] = testCase.value
				}
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
						"AssociatedResources": []interface{}{record},
					})
				}}
				h := newGaAttachmentHarness(t, api)
				ctx := context.Background()

				var diags diag.Diagnostics
				var state tfsdk.State
				var checkErr error
				switch operation {
				case "read":
					resp := h.read(ctx, h.state(t, ctx, testCase.id))
					diags = resp.Diagnostics
					state = resp.State
				case "delete":
					resp := h.delete(ctx, h.state(t, ctx, testCase.id))
					diags = resp.Diagnostics
					state = resp.State
				case "checkDestroy":
					rs := &terraform.ResourceState{Primary: &terraform.InstanceState{ID: testCase.id}}
					checkErr = checkGaResourceAttachmentDestroyed(h.client, rs)
				}
				if operation == "checkDestroy" {
					if checkErr == nil || !strings.Contains(checkErr.Error(), testCase.field) {
						t.Fatalf("CheckDestroy must diagnose malformed %s, got %v", testCase.field, checkErr)
					}
				} else {
					if !diags.HasError() || !diagnosticsContain(diags, testCase.field) {
						t.Fatalf("%s must diagnose malformed %s, got %v", operation, testCase.field, diags)
					}
					var gotId types.String
					if getDiags := state.GetAttribute(ctx, path.Root("id"), &gotId); getDiags.HasError() {
						t.Fatalf("reading the retained id: %v", getDiags)
					}
					if gotId.ValueString() != testCase.id {
						t.Fatalf("%s dropped the id after a malformed response: got %q, want %q", operation, gotId.ValueString(), testCase.id)
					}
				}
				if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
					t.Fatalf("%s must stop after one malformed read, got %d reads", operation, got)
				}
				if got := api.count("DisassociateResources"); got != 0 {
					t.Fatalf("%s must not write after a malformed read, got %d writes", operation, got)
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentRejectsMalformedComputedFields(t *testing.T) {
	testCases := []struct {
		name  string
		field string
		value interface{}
	}{
		{name: "null mode", field: "AssociatedMode", value: nil},
		{name: "empty mode", field: "AssociatedMode", value: ""},
		{name: "wrong type mode", field: "AssociatedMode", value: float64(123)},
		{name: "null state", field: "State", value: nil},
		{name: "empty state", field: "State", value: ""},
		{name: "wrong type state", field: "State", value: float64(123)},
	}
	for _, testCase := range testCases {
		for _, operation := range []string{"read", "delete"} {
			t.Run(testCase.name+"/"+operation, func(t *testing.T) {
				record := gaAttachmentRecord("active")
				record[testCase.field] = testCase.value
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
						"AssociatedResources": []interface{}{record},
					})
				}}
				h := newGaAttachmentHarness(t, api)
				ctx := context.Background()
				wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

				var respState tfsdk.State
				var diags diag.Diagnostics
				if operation == "read" {
					resp := h.read(ctx, h.state(t, ctx, wantId))
					respState = resp.State
					diags = resp.Diagnostics
				} else {
					resp := h.delete(ctx, h.state(t, ctx, wantId))
					respState = resp.State
					diags = resp.Diagnostics
				}
				if !diags.HasError() || !diagnosticsContain(diags, testCase.field) {
					t.Fatalf("%s must diagnose malformed %s, got %v", operation, testCase.field, diags)
				}
				var got gaAttachmentTestModel
				if getDiags := respState.Get(ctx, &got); getDiags.HasError() {
					t.Fatalf("reading the retained state: %v", getDiags)
				}
				if got.Id.ValueString() != wantId || got.AssociatedMode.ValueString() != "Associated" || got.State.ValueString() != "active" {
					t.Fatalf("%s changed state after a malformed response: id=%q mode=%q state=%q", operation, got.Id.ValueString(), got.AssociatedMode.ValueString(), got.State.ValueString())
				}
				if gotReads := api.count("GetGlobalAcceleratorResources"); gotReads != 1 {
					t.Fatalf("%s must stop after one malformed read, got %d reads", operation, gotReads)
				}
				if gotWrites := api.count("DisassociateResources"); gotWrites != 0 {
					t.Fatalf("%s must not write after a malformed read, got %d writes", operation, gotWrites)
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentCreateNormalizesDecoratedComputedFields(t *testing.T) {
	wrote := false
	record := gaAttachmentRecord(" active\n")
	record["AssociatedMode"] = " Associated\n"
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		if action == "AssociateResources" {
			wrote = true
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
			return
		}
		records := []interface{}{}
		if wrote {
			records = append(records, record)
		}
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": records,
		})
	}}
	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()

	resp := h.create(ctx)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create must recognize a decorated active terminal state: %v", resp.Diagnostics)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 2 {
		t.Fatalf("decorated active must finish after preflight and one active-wait read, got %d reads", got)
	}
	var created gaAttachmentTestModel
	if diags := resp.State.Get(ctx, &created); diags.HasError() {
		t.Fatalf("reading the normalized create state: %v", diags)
	}
	if created.AssociatedMode.ValueString() != "Associated" || created.State.ValueString() != "active" {
		t.Fatalf("computed fields were not normalized: mode=%q state=%q", created.AssociatedMode.ValueString(), created.State.ValueString())
	}
}

func TestUnitGaResourceAttachmentCreateRejectsDecoratedWafRelease(t *testing.T) {
	wrote := false
	record := gaAttachmentRecord(" \nwafRelease\n")
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		if action == "AssociateResources" {
			wrote = true
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
			return
		}
		records := []interface{}{}
		if wrote {
			records = append(records, record)
		}
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": records,
		})
	}}
	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()

	resp := h.create(ctx)
	if !resp.Diagnostics.HasError() || !diagnosticsContain(resp.Diagnostics, "has been released") {
		t.Fatalf("Create must recognize a decorated wafRelease terminal state: %v", resp.Diagnostics)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 2 {
		t.Fatalf("decorated wafRelease must finish after preflight and one active-wait read, got %d reads", got)
	}
}

func TestUnitGaResourceAttachmentCreateRejectsMalformedState(t *testing.T) {
	record := gaAttachmentRecord("active")
	record["State"] = float64(123)
	wrote := false
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		if action == "AssociateResources" {
			wrote = true
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
			return
		}
		records := []interface{}{}
		if wrote {
			records = append(records, record)
		}
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": records,
		})
	}}
	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()

	resp := h.create(ctx)
	if !resp.Diagnostics.HasError() || !diagnosticsContain(resp.Diagnostics, "State") {
		t.Fatalf("Create must diagnose a malformed State instead of polling it, got %v", resp.Diagnostics)
	}
	if got := api.count("AssociateResources"); got != 1 {
		t.Fatalf("Create must perform exactly one association write, got %d", got)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 2 {
		t.Fatalf("Create must perform the preflight and stop after one malformed state response, got %d reads", got)
	}
	var got gaAttachmentTestModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading the retained create state: %v", diags)
	}
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
	if got.Id.ValueString() != wantId || !got.AssociatedMode.IsNull() || !got.State.IsNull() {
		t.Fatalf("Create retained unexpected state after a malformed response: id=%q mode=%q state=%q", got.Id.ValueString(), got.AssociatedMode.ValueString(), got.State.ValueString())
	}
}

func TestUnitGaResourceAttachmentReadMatchesDecoratedIdentityAmongForeignRecords(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": []interface{}{
				map[string]interface{}{
					"AcceleratorId":              "ga-bp1foreignaccelerator",
					"AssociatedResourceType":     "WAF",
					"AssociatedResourceRegionId": "cn-hangzhou",
					"AssociatedResourceId":       gaAttachmentTestResourceId,
					"AssociatedMode":             "Managed",
					"State":                      "binding",
				},
				map[string]interface{}{
					"AcceleratorId":              gaAttachmentTestAcceleratorId + "\n",
					"AssociatedResourceType":     " WAF ",
					"AssociatedResourceRegionId": "cn-hangzhou\n",
					"AssociatedResourceId":       gaAttachmentTestResourceId + "\n",
					"AssociatedMode":             " Associated\n",
					"State":                      " active\n",
				},
			},
		})
	}}

	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	resp := h.read(ctx, h.state(t, ctx, wantId))
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading a decorated but present association: %v", resp.Diagnostics)
	}
	var got types.String
	if diags := resp.State.GetAttribute(ctx, path.Root("id"), &got); diags.HasError() {
		t.Fatalf("reading the retained id: %v", diags)
	}
	if got.ValueString() != wantId {
		t.Fatalf("a decorated echo or a foreign record must not drop the association: got %q, want %q", got.ValueString(), wantId)
	}
	var state types.String
	if diags := resp.State.GetAttribute(ctx, path.Root("state"), &state); diags.HasError() {
		t.Fatalf("reading the refreshed state: %v", diags)
	}
	if state.ValueString() != "active" {
		t.Fatalf("the matching record was not used to refresh the state: got %q", state.ValueString())
	}
	var mode types.String
	if diags := resp.State.GetAttribute(ctx, path.Root("associated_mode"), &mode); diags.HasError() {
		t.Fatalf("reading the refreshed association mode: %v", diags)
	}
	if mode.ValueString() != "Associated" {
		t.Fatalf("the matching record was not used to refresh the association mode: got %q", mode.ValueString())
	}
}

func TestUnitGaResourceAttachmentReadRemovesVanishedAssociation(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": []interface{}{},
		})
	}}

	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	resp := h.read(ctx, h.state(t, ctx, wantId))
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading a vanished association: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("the vanished association must be removed from state, got %s", resp.State.Raw)
	}
}

func TestUnitGaResourceAttachmentUpdateRetainsStateWhenAssociationVanishes(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": []interface{}{},
		})
	}}
	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
	prior := h.state(t, ctx, wantId)
	var planned gaAttachmentTestModel
	if diags := prior.Get(ctx, &planned); diags.HasError() {
		t.Fatalf("decoding the prior state: %v", diags)
	}
	planned.Timeouts = gaAttachmentTimeouts("5m", "5m", "6m")
	plan := tfsdk.Plan{Schema: h.schema}
	if diags := plan.Set(ctx, planned); diags.HasError() {
		t.Fatalf("building the update plan: %v", diags)
	}
	req := frameworkresource.UpdateRequest{Plan: plan, State: prior}
	gaAttachmentInitializePrivate(&req)
	resp := frameworkresource.UpdateResponse{State: prior}
	gaAttachmentInitializePrivate(&resp)
	h.resource.Update(ctx, req, &resp)
	if !resp.Diagnostics.HasError() || !diagnosticsContain(resp.Diagnostics, "association not found") {
		t.Fatalf("Update must diagnose the vanished association: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("Update must retain a non-null state when the association vanishes")
	}
	var retained gaAttachmentTestModel
	if diags := resp.State.Get(ctx, &retained); diags.HasError() {
		t.Fatalf("decoding the retained update state: %v", diags)
	}
	if retained.Id.ValueString() != wantId {
		t.Fatalf("Update dropped the retained identity: got %q, want %q", retained.Id.ValueString(), wantId)
	}
}

func TestUnitGaResourceAttachmentReadClearsOmittedComputedFields(t *testing.T) {
	record := gaAttachmentRecord("active")
	delete(record, "AssociatedMode")
	delete(record, "State")
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": []interface{}{record},
		})
	}}
	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
	resp := h.read(ctx, h.state(t, ctx, wantId))
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading omitted computed fields: %v", resp.Diagnostics)
	}
	var refreshed gaAttachmentTestModel
	if diags := resp.State.Get(ctx, &refreshed); diags.HasError() {
		t.Fatalf("decoding the refreshed state: %v", diags)
	}
	if !refreshed.AssociatedMode.IsNull() || !refreshed.State.IsNull() {
		t.Fatalf("omitted computed fields must clear stale values: mode=%q state=%q", refreshed.AssociatedMode.ValueString(), refreshed.State.ValueString())
	}
	if refreshed.Id.ValueString() != wantId {
		t.Fatalf("refresh changed the resource identity: got %q, want %q", refreshed.Id.ValueString(), wantId)
	}
}

func TestUnitGaResourceAttachmentReadClassifiesUnreadableResponses(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusInternalServerError} {
		for _, body := range gaAttachmentUnreadableBodies {
			t.Run(fmt.Sprintf("%d/%s", status, body.name), func(t *testing.T) {
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					if call == 1 {
						writeGaAttachmentRawBody(w, status, body.body)
						return
					}
					writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
						"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
					})
				}}

				h := newGaAttachmentHarness(t, api)
				ctx := context.Background()
				wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
				resp := h.read(ctx, h.state(t, ctx, wantId))

				if status == http.StatusOK {
					if !resp.Diagnostics.HasError() {
						t.Fatal("an unreadable success response must remain an error")
					}
					if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
						t.Fatalf("an unreadable success response must not be retried, got %d reads", got)
					}
					var got types.String
					if diags := resp.State.GetAttribute(ctx, path.Root("id"), &got); diags.HasError() {
						t.Fatalf("reading the retained id: %v", diags)
					}
					if got.ValueString() != wantId {
						t.Fatalf("the id was dropped on an unreadable response: got %q, want %q", got.ValueString(), wantId)
					}
					return
				}

				if resp.Diagnostics.HasError() {
					t.Fatalf("an unreadable server error must be retried: %v", resp.Diagnostics)
				}
				if got := api.count("GetGlobalAcceleratorResources"); got != 2 {
					t.Fatalf("an unreadable server error must be retried once, got %d reads", got)
				}
				var refreshed gaAttachmentTestModel
				if diags := resp.State.Get(ctx, &refreshed); diags.HasError() {
					t.Fatalf("decoding the refreshed state: %v", diags)
				}
				if refreshed.Id.ValueString() != wantId || refreshed.State.ValueString() != "active" {
					t.Fatalf("unexpected refreshed state: id=%q state=%q", refreshed.Id.ValueString(), refreshed.State.ValueString())
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentDeleteDoesNotReplayUnknownOutcome(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		switch action {
		case "DisassociateResources":
			writeGaAttachmentJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"Code":      "InternalError",
				"Message":   "gateway failure after accepting the request",
				"RequestId": "req-ga-lost",
			})
		default:
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
			})
		}
	}}

	h := newGaAttachmentHarness(t, api)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	resp := h.delete(ctx, h.state(t, ctx, wantId))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected the delete to report an unknown outcome, got success")
	}
	if got := api.count("DisassociateResources"); got != 1 {
		t.Fatalf("the delete must not be replayed after an unknown outcome: got %d DisassociateResources requests, want 1", got)
	}
	if !diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
		t.Fatalf("the error must state that the outcome is unknown, got %v", resp.Diagnostics)
	}
}

func TestUnitGaResourceAttachmentDeleteTreatsWafReleaseAsTerminal(t *testing.T) {
	t.Run("initial read", func(t *testing.T) {
		api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
				"AssociatedResources": []interface{}{gaAttachmentRecord("wafRelease")},
			})
		}}
		h := newGaAttachmentHarness(t, api)
		ctx := context.Background()
		wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

		resp := h.delete(ctx, h.state(t, ctx, wantId))
		if resp.Diagnostics.HasError() {
			t.Fatalf("wafRelease must complete Delete without another write: %v", resp.Diagnostics)
		}
		if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
			t.Fatalf("expected only the initial read, got %d reads", got)
		}
		if got := api.count("DisassociateResources"); got != 0 {
			t.Fatalf("wafRelease is already terminal and must not be unbound again, got %d writes", got)
		}
	})

	t.Run("effect observation and final wait", func(t *testing.T) {
		records := []interface{}{gaAttachmentRecord("active")}
		api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
			switch action {
			case "DisassociateResources":
				records = []interface{}{gaAttachmentRecord("wafRelease")}
				writeGaAttachmentJSON(w, http.StatusInternalServerError, map[string]interface{}{
					"Code":    "InternalError",
					"Message": "the delete response was lost",
				})
			case "GetGlobalAcceleratorResources":
				writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
					"AssociatedResources": records,
				})
			default:
				writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
			}
		}}
		h := newGaAttachmentHarness(t, api)
		ctx := context.Background()
		wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

		resp := h.delete(ctx, h.state(t, ctx, wantId))
		if resp.Diagnostics.HasError() {
			t.Fatalf("wafRelease must complete effect observation and the final wait: %v", resp.Diagnostics)
		}
		if got := api.count("DisassociateResources"); got != 1 {
			t.Fatalf("the unknown delete must not be replayed, got %d writes", got)
		}
		if got := api.count("GetGlobalAcceleratorResources"); got != 3 {
			t.Fatalf("expected initial, effect-observation and final-wait reads, got %d", got)
		}
	})
}

func TestUnitGaResourceAttachmentDeleteMatchesOnlyAuthoritativeNotFound(t *testing.T) {
	t.Run("accelerator disappeared before initial read", func(t *testing.T) {
		api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
			writeGaAttachmentJSON(w, http.StatusBadRequest, map[string]interface{}{
				"Code":    "NotExist.Accelerator",
				"Message": "accelerator is not exist",
			})
		}}
		h := newGaAttachmentHarness(t, api)
		ctx := context.Background()
		wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

		resp := h.delete(ctx, h.state(t, ctx, wantId))
		if resp.Diagnostics.HasError() {
			t.Fatalf("exact NotExist.Accelerator must converge Delete after the initial read: %v", resp.Diagnostics)
		}
		if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
			t.Fatalf("expected only the initial read, got %d reads", got)
		}
		if got := api.count("DisassociateResources"); got != 0 {
			t.Fatalf("an absent accelerator must not be unbound again, got %d writes", got)
		}
	})

	for _, code := range []string{"NotExist.AssociateResource", "NotExist.Accelerator"} {
		t.Run(code+" before delete write", func(t *testing.T) {
			visible := true
			api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
				switch action {
				case "DisassociateResources":
					visible = false
					writeGaAttachmentJSON(w, http.StatusBadRequest, map[string]interface{}{
						"Code":    code,
						"Message": "the delete target is not exist",
					})
				case "GetGlobalAcceleratorResources":
					if !visible && code == "NotExist.Accelerator" {
						writeGaAttachmentJSON(w, http.StatusBadRequest, map[string]interface{}{
							"Code":    "NotExist.Accelerator",
							"Message": "accelerator is not exist",
						})
						return
					}
					records := []interface{}{}
					if visible {
						records = append(records, gaAttachmentRecord("active"))
					}
					writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
						"AssociatedResources": records,
					})
				default:
					writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
				}
			}}
			h := newGaAttachmentHarness(t, api)
			ctx := context.Background()
			wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

			resp := h.delete(ctx, h.state(t, ctx, wantId))
			if resp.Diagnostics.HasError() {
				t.Fatalf("exact %s must converge Delete after the pre-read race: %v", code, resp.Diagnostics)
			}
			if got := api.count("DisassociateResources"); got != 1 {
				t.Fatalf("expected one DisassociateResources request, got %d", got)
			}
			if got := api.count("GetGlobalAcceleratorResources"); got != 2 {
				t.Fatalf("expected the initial read and final absent confirmation, got %d reads", got)
			}
		})
	}

	for _, test := range []struct {
		name      string
		injection string
		body      map[string]interface{}
	}{
		{name: "locate_ar invalid parameter", injection: "initial read", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "locate_ar: the association is not found"}},
		{name: "locate_ar invalid parameter", injection: "unbind write", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "locate_ar: the association is not found"}},
		{name: "ordinary invalid parameter", injection: "initial read", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "AssociatedResourceId is invalid"}},
		{name: "ordinary invalid parameter", injection: "unbind write", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "AssociatedResourceId is invalid"}},
		{name: "prefix code", injection: "initial read", body: map[string]interface{}{"Code": "NotExist", "Message": "the accelerator is not found"}},
		{name: "prefix code", injection: "unbind write", body: map[string]interface{}{"Code": "NotExist", "Message": "the accelerator is not found"}},
		{name: "message-only authoritative code", injection: "initial read", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "NotExist.Accelerator: the accelerator is not found"}},
		{name: "message-only authoritative code", injection: "unbind write", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "NotExist.Accelerator: the accelerator is not found"}},
		{name: "data-only authoritative code", injection: "initial read", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "AssociatedResourceId is invalid", "Data": map[string]interface{}{"Detail": "NotExist.Accelerator"}}},
		{name: "data-only authoritative code", injection: "unbind write", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "AssociatedResourceId is invalid", "Data": map[string]interface{}{"Detail": "NotExist.Accelerator"}}},
	} {
		t.Run(test.injection+"/"+test.name, func(t *testing.T) {
			api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
				if action == "GetGlobalAcceleratorResources" && test.injection == "initial read" {
					writeGaAttachmentJSON(w, http.StatusBadRequest, test.body)
					return
				}
				if action == "DisassociateResources" && test.injection == "unbind write" {
					writeGaAttachmentJSON(w, http.StatusBadRequest, test.body)
					return
				}
				if action == "GetGlobalAcceleratorResources" {
					writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
						"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
					})
					return
				}
				writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
			}}
			h := newGaAttachmentHarness(t, api)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

			resp := h.delete(ctx, h.state(t, ctx, wantId))
			code := test.body["Code"].(string)
			if !resp.Diagnostics.HasError() || !diagnosticsContain(resp.Diagnostics, code) {
				t.Fatalf("%s at %s must not be treated as not-found: %v", code, test.injection, resp.Diagnostics)
			}
			wantWrites := 0
			if test.injection == "unbind write" {
				wantWrites = 1
			}
			if got := api.count("DisassociateResources"); got != wantWrites {
				t.Fatalf("unexpected write count at %s: got %d, want %d", test.injection, got, wantWrites)
			}
			if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
				t.Fatalf("a definite rejection must not trigger more reads at %s, got %d", test.injection, got)
			}
			var gotId types.String
			if diags := resp.State.GetAttribute(ctx, path.Root("id"), &gotId); diags.HasError() {
				t.Fatalf("reading the retained id: %v", diags)
			}
			if gotId.ValueString() != wantId {
				t.Fatalf("Delete dropped the id after %s rejection: got %q, want %q", test.injection, gotId.ValueString(), wantId)
			}
		})
	}
}

func TestUnitGaResourceAttachmentReadMatchesOnlyExactAcceleratorNotFound(t *testing.T) {
	for _, test := range []struct {
		name string
		body map[string]interface{}
	}{
		{name: "exact code", body: map[string]interface{}{"Code": "NotExist.Accelerator", "Message": "accelerator is not exist"}},
		{name: "prefix code", body: map[string]interface{}{"Code": "NotExist", "Message": "the accelerator is not found"}},
		{name: "message-only authoritative code", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "NotExist.Accelerator: the accelerator is not found"}},
		{name: "data-only authoritative code", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "AssociatedResourceId is invalid", "Data": map[string]interface{}{"Detail": "NotExist.Accelerator"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
				writeGaAttachmentJSON(w, http.StatusBadRequest, test.body)
			}}
			h := newGaAttachmentHarness(t, api)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

			resp := h.read(ctx, h.state(t, ctx, wantId))
			if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
				t.Fatalf("expected one authoritative read, got %d", got)
			}
			if test.name == "exact code" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("exact NotExist.Accelerator must remove the absent resource cleanly: %v", resp.Diagnostics)
				}
				if !resp.State.Raw.IsNull() {
					t.Fatalf("exact NotExist.Accelerator must remove state, got %s", resp.State.Raw)
				}
				return
			}
			code := test.body["Code"].(string)
			if !resp.Diagnostics.HasError() || !diagnosticsContain(resp.Diagnostics, code) {
				t.Fatalf("Read must reject %s, got %v", code, resp.Diagnostics)
			}
			var gotId types.String
			if diags := resp.State.GetAttribute(ctx, path.Root("id"), &gotId); diags.HasError() {
				t.Fatalf("reading the retained id: %v", diags)
			}
			if gotId.ValueString() != wantId {
				t.Fatalf("Read dropped a live association id: got %q, want %q", gotId.ValueString(), wantId)
			}
		})
	}
}

func TestUnitGaResourceAttachmentDeleteDoesNotReplayUnreadableOutcome(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusInternalServerError} {
		for _, body := range gaAttachmentUnreadableBodies {
			t.Run(fmt.Sprintf("%d/%s", status, body.name), func(t *testing.T) {
				var cancel context.CancelFunc
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					switch action {
					case "DisassociateResources":
						writeGaAttachmentRawBody(w, status, body.body)
					case "GetGlobalAcceleratorResources":
						if call == 2 {
							cancel()
						}
						writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
							"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
						})
					default:
						writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
					}
				}}

				h := newGaAttachmentHarness(t, api)
				ctx, cancelOperation := context.WithCancel(context.Background())
				cancel = cancelOperation
				defer cancelOperation()
				wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

				resp := h.delete(ctx, h.state(t, context.Background(), wantId))
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected the delete to report an unknown outcome, got success")
				}
				if got := api.count("DisassociateResources"); got != 1 {
					t.Fatalf("the unreadable delete must not be replayed: got %d DisassociateResources requests, want 1", got)
				}
				if got := api.count("GetGlobalAcceleratorResources"); got != 2 {
					t.Fatalf("expected the initial read and one effect observation, got %d reads", got)
				}
				if !diagnosticsContain(resp.Diagnostics, "outcome is unknown") {
					t.Fatalf("the error must state that the outcome is unknown, got %v", resp.Diagnostics)
				}
				var gotId types.String
				if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &gotId); diags.HasError() {
					t.Fatalf("reading the retained id: %v", diags)
				}
				if gotId.ValueString() != wantId {
					t.Fatalf("the unresolved delete must retain its id: got %q, want %q", gotId.ValueString(), wantId)
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentDeleteCompletesAfterUnreadableOutcome(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusInternalServerError} {
		for _, body := range gaAttachmentUnreadableBodies {
			t.Run(fmt.Sprintf("%d/%s", status, body.name), func(t *testing.T) {
				foreignRecord := map[string]interface{}{
					"AcceleratorId":              gaAttachmentTestAcceleratorId,
					"AssociatedResourceType":     "WAF",
					"AssociatedResourceRegionId": "cn-hangzhou",
					"AssociatedResourceId":       "waf-foreign",
					"AssociatedMode":             "Managed",
					"State":                      "binding",
				}
				records := []interface{}{gaAttachmentRecord("active"), foreignRecord}
				captured := map[string]string{}
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					switch action {
					case "DisassociateResources":
						if err := r.ParseForm(); err != nil {
							t.Errorf("parsing the delete request: %v", err)
						}
						for _, key := range []string{"AcceleratorId", "AssociatedResourceType", "AssociatedResourceRegionId", "AssociatedResourceId"} {
							captured[key] = r.Form.Get(key)
						}
						records = []interface{}{foreignRecord}
						writeGaAttachmentRawBody(w, status, body.body)
					case "GetGlobalAcceleratorResources":
						writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
							"AssociatedResources": records,
						})
					default:
						writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
					}
				}}

				h := newGaAttachmentHarness(t, api)
				ctx := context.Background()
				wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
				resp := h.delete(ctx, h.state(t, ctx, wantId))
				if resp.Diagnostics.HasError() {
					t.Fatalf("the delete must complete after the target disappears: %v", resp.Diagnostics)
				}
				if got := api.count("DisassociateResources"); got != 1 {
					t.Fatalf("the unreadable delete must not be replayed: got %d DisassociateResources requests, want 1", got)
				}
				if got := api.count("GetGlobalAcceleratorResources"); got != 3 {
					t.Fatalf("expected the initial read, effect observation and deletion wait, got %d reads", got)
				}
				wantRequest := map[string]string{
					"AcceleratorId":              gaAttachmentTestAcceleratorId,
					"AssociatedResourceType":     "WAF",
					"AssociatedResourceRegionId": "cn-hangzhou",
					"AssociatedResourceId":       gaAttachmentTestResourceId,
				}
				for key, want := range wantRequest {
					if captured[key] != want {
						t.Fatalf("delete request %s = %q, want %q", key, captured[key], want)
					}
				}
				if len(records) != 1 {
					t.Fatalf("only the target association must disappear, got %d remaining records", len(records))
				}
				remaining, ok := records[0].(map[string]interface{})
				if !ok {
					t.Fatalf("remaining association has unexpected type %T", records[0])
				}
				for key, want := range map[string]string{
					"AcceleratorId":              gaAttachmentTestAcceleratorId,
					"AssociatedResourceType":     "WAF",
					"AssociatedResourceRegionId": "cn-hangzhou",
					"AssociatedResourceId":       "waf-foreign",
					"AssociatedMode":             "Managed",
					"State":                      "binding",
				} {
					if got := fmt.Sprint(remaining[key]); got != want {
						t.Fatalf("foreign association %s = %q, want %q", key, got, want)
					}
				}

				readResp := h.read(ctx, resp.State)
				if readResp.Diagnostics.HasError() {
					t.Fatalf("reading the deleted target while the foreign association remains: %v", readResp.Diagnostics)
				}
				if !readResp.State.Raw.IsNull() {
					t.Fatalf("the deleted target must be removed from state, got %s", readResp.State.Raw)
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentUnreadableRejectionIsNotObserved(t *testing.T) {
	for _, operation := range []string{"create", "delete"} {
		for _, status := range []int{http.StatusFound, http.StatusBadRequest} {
			t.Run(fmt.Sprintf("%s/%d", operation, status), func(t *testing.T) {
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					switch action {
					case "AssociateResources", "DisassociateResources":
						writeGaAttachmentRawBody(w, status, "<html>rejected</html>")
					default:
						records := []interface{}{}
						if operation == "delete" {
							records = append(records, gaAttachmentRecord("active"))
						}
						writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
							"AssociatedResources": records,
						})
					}
				}}

				h := newGaAttachmentHarness(t, api)
				ctx := context.Background()
				wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")
				var diags diag.Diagnostics
				if operation == "create" {
					diags = h.create(ctx).Diagnostics
				} else {
					diags = h.delete(ctx, h.state(t, ctx, wantId)).Diagnostics
				}
				if !diags.HasError() {
					t.Fatal("an unreadable rejection must fail the operation")
				}
				if diagnosticsContain(diags, "outcome is unknown") {
					t.Fatalf("an unreadable rejection must remain an explicit rejection, got %v", diags)
				}
				writeAction := "AssociateResources"
				wantReads := 1
				if operation == "delete" {
					writeAction = "DisassociateResources"
				}
				if got := api.count(writeAction); got != 1 {
					t.Fatalf("an unreadable rejection must not be replayed, got %d writes", got)
				}
				if got := api.count("GetGlobalAcceleratorResources"); got != wantReads {
					t.Fatalf("an unreadable rejection must not trigger effect observation: got %d reads, want %d", got, wantReads)
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentImportStateKeepsIdentity(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": []interface{}{gaAttachmentRecord("active")},
		})
	}}

	h := newGaAttachmentHarness(t, api)
	ctx := context.Background()
	wantId := strings.Join([]string{gaAttachmentTestAcceleratorId, "WAF", "cn-hangzhou", gaAttachmentTestResourceId}, ":")

	importResp := frameworkresource.ImportStateResponse{State: h.nullState(ctx)}
	h.importable.ImportState(ctx, frameworkresource.ImportStateRequest{ID: wantId}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("importing the identity: %v", importResp.Diagnostics)
	}
	var importedId types.String
	if diags := importResp.State.GetAttribute(ctx, path.Root("id"), &importedId); diags.HasError() {
		t.Fatalf("reading the imported id: %v", diags)
	}
	if importedId.ValueString() != wantId {
		t.Fatalf("imported id = %q, want %q", importedId.ValueString(), wantId)
	}

	readResp := h.read(ctx, importResp.State)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("reading the imported state: %v", readResp.Diagnostics)
	}
	var imported gaAttachmentTestModel
	if diags := readResp.State.Get(ctx, &imported); diags.HasError() {
		t.Fatalf("decoding the refreshed imported state: %v", diags)
	}
	if imported.AssociatedMode.ValueString() != "Associated" || imported.State.ValueString() != "active" {
		t.Fatalf("the imported state was not refreshed: mode=%q state=%q", imported.AssociatedMode.ValueString(), imported.State.ValueString())
	}
}

func TestUnitGaResourceAttachmentIdRoundTrip(t *testing.T) {
	testCases := []struct {
		name      string
		parts     [4]string
		encodedId string
	}{
		{
			name:      "legacy",
			parts:     [4]string{"ga-test", "WAF", "cn-hangzhou", "waf-test"},
			encodedId: "ga-test:WAF:cn-hangzhou:waf-test",
		},
		{
			name:      "colons and backslashes",
			parts:     [4]string{"ga:test\\path", "WAF", "cn:hangzhou\\west", "waf:test\\id"},
			encodedId: "ga\\:test\\\\path:WAF:cn\\:hangzhou\\\\west:waf\\:test\\\\id",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			parts := testCase.parts
			wrote := false
			api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
				if action == "AssociateResources" {
					wrote = true
				}
				records := []interface{}{}
				if wrote {
					records = append(records, map[string]interface{}{
						"AcceleratorId":              parts[0],
						"AssociatedResourceType":     parts[1],
						"AssociatedResourceRegionId": parts[2],
						"AssociatedResourceId":       parts[3],
						"AssociatedMode":             "Associated",
						"State":                      "active",
					})
				}
				writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
					"AssociatedResources": records,
				})
			}}
			h := newGaAttachmentHarness(t, api)
			ctx := context.Background()
			createResp := h.createWithModel(ctx, gaAttachmentTestModel{
				Id:                         types.StringNull(),
				AcceleratorId:              types.StringValue(parts[0]),
				AssociatedResourceType:     types.StringValue(parts[1]),
				AssociatedResourceRegionId: types.StringValue(parts[2]),
				AssociatedResourceId:       types.StringValue(parts[3]),
				AssociatedMode:             types.StringNull(),
				State:                      types.StringNull(),
				Timeouts:                   gaAttachmentNullTimeouts(),
			})
			if createResp.Diagnostics.HasError() {
				t.Fatalf("creating the round-trip identity: %v", createResp.Diagnostics)
			}
			var created gaAttachmentTestModel
			if diags := createResp.State.Get(ctx, &created); diags.HasError() {
				t.Fatalf("reading the created identity: %v", diags)
			}
			if created.Id.ValueString() != testCase.encodedId {
				t.Fatalf("created id = %q, want %q", created.Id.ValueString(), testCase.encodedId)
			}

			importResp := frameworkresource.ImportStateResponse{State: h.nullState(ctx)}
			h.importable.ImportState(ctx, frameworkresource.ImportStateRequest{ID: testCase.encodedId}, &importResp)
			if importResp.Diagnostics.HasError() {
				t.Fatalf("importing the round-trip identity: %v", importResp.Diagnostics)
			}
			readResp := h.read(ctx, importResp.State)
			if readResp.Diagnostics.HasError() {
				t.Fatalf("reading the imported identity: %v", readResp.Diagnostics)
			}
			var imported gaAttachmentTestModel
			if diags := readResp.State.Get(ctx, &imported); diags.HasError() {
				t.Fatalf("decoding the imported identity: %v", diags)
			}
			got := [4]string{imported.AcceleratorId.ValueString(), imported.AssociatedResourceType.ValueString(), imported.AssociatedResourceRegionId.ValueString(), imported.AssociatedResourceId.ValueString()}
			if imported.Id.ValueString() != testCase.encodedId || got != parts {
				t.Fatalf("round-trip id=%q parts=%q, want id=%q parts=%q", imported.Id.ValueString(), got, testCase.encodedId, parts)
			}
		})
	}
	t.Run("empty segment", func(t *testing.T) {
		api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
			writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{})
		}}
		h := newGaAttachmentHarness(t, api)
		importResp := frameworkresource.ImportStateResponse{State: h.nullState(context.Background())}
		h.importable.ImportState(context.Background(), frameworkresource.ImportStateRequest{ID: "ga-test:WAF:cn-hangzhou:"}, &importResp)
		if !importResp.Diagnostics.HasError() {
			t.Fatal("expected an empty identity segment to be rejected during Import")
		}
		if got := api.count("GetGlobalAcceleratorResources"); got != 0 {
			t.Fatalf("an invalid import must not call GA, got %d reads", got)
		}
	})
}

func TestUnitGaResourceAttachmentRejectsNonCanonicalIdBeforeCloudRequest(t *testing.T) {
	testCases := []struct {
		name string
		id   string
	}{
		{name: "trailing delimiter", id: "ga-test:WAF:cn-hangzhou:waf-test:"},
		{name: "dangling escape", id: "ga-test:WAF:cn-hangzhou:waf-test\\"},
	}
	for _, testCase := range testCases {
		for _, operation := range []string{"import", "read", "delete"} {
			t.Run(testCase.name+"/"+operation, func(t *testing.T) {
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{"AssociatedResources": []interface{}{}})
				}}
				h := newGaAttachmentHarness(t, api)
				ctx := context.Background()
				var diags diag.Diagnostics
				switch operation {
				case "import":
					resp := frameworkresource.ImportStateResponse{State: h.nullState(ctx)}
					h.importable.ImportState(ctx, frameworkresource.ImportStateRequest{ID: testCase.id}, &resp)
					diags = resp.Diagnostics
				case "read":
					diags = h.read(ctx, h.state(t, ctx, testCase.id)).Diagnostics
				case "delete":
					diags = h.delete(ctx, h.state(t, ctx, testCase.id)).Diagnostics
				}
				if !diags.HasError() || !diagnosticsContain(diags, "non-canonical") {
					t.Fatalf("%s must reject the non-canonical ID, got %v", operation, diags)
				}
				if got := api.count("GetGlobalAcceleratorResources"); got != 0 {
					t.Fatalf("%s must validate before reading GA, got %d reads", operation, got)
				}
				if got := api.count("DisassociateResources"); got != 0 {
					t.Fatalf("%s must validate before writing GA, got %d writes", operation, got)
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentCheckDestroyRejectsNullAssociatedResources(t *testing.T) {
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{"AssociatedResources": nil})
	}}
	server := httptest.NewServer(api)
	defer server.Close()
	client := newGaAttachmentTestClient(t, server.Listener.Addr().String())
	rs := &terraform.ResourceState{Primary: &terraform.InstanceState{ID: "ga-test:WAF:cn-hangzhou:waf-test"}}

	err := checkGaResourceAttachmentDestroyed(client, rs)
	if err == nil || !strings.Contains(err.Error(), "AssociatedResources is null") {
		t.Fatalf("CheckDestroy must not pass on a null association list, got %v", err)
	}
	if got := api.count("GetGlobalAcceleratorResources"); got != 1 {
		t.Fatalf("CheckDestroy must stop after the malformed read, got %d reads", got)
	}
}

func TestUnitGaResourceAttachmentCheckDestroyRejectsAmbiguousAcceleratorResponse(t *testing.T) {
	testCases := []struct {
		name     string
		response map[string]interface{}
		want     string
	}{
		{name: "missing", response: map[string]interface{}{}, want: "AcceleratorId is missing"},
		{name: "null", response: map[string]interface{}{"AcceleratorId": nil}, want: "AcceleratorId is null"},
		{name: "wrong type", response: map[string]interface{}{"AcceleratorId": float64(123)}, want: "unexpected AcceleratorId type"},
		{name: "mismatched id", response: map[string]interface{}{"AcceleratorId": "ga-other"}, want: "cleanup is unconfirmed"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
				writeGaAttachmentJSON(w, http.StatusOK, testCase.response)
			}}
			server := httptest.NewServer(api)
			defer server.Close()
			client := newGaAttachmentTestClient(t, server.Listener.Addr().String())
			rs := &terraform.ResourceState{Primary: &terraform.InstanceState{ID: "ga-test"}}

			err := checkGaAcceleratorDestroyed(client, rs)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("CheckDestroy must not pass on an ambiguous accelerator response, got %v", err)
			}
			if got := api.count("DescribeAccelerator"); got != 1 {
				t.Fatalf("CheckDestroy must stop after one ambiguous DescribeAccelerator response, got %d reads", got)
			}
		})
	}
}

func TestUnitGaResourceAttachmentCheckDestroyMatchesOnlyExactAcceleratorNotFound(t *testing.T) {
	for _, test := range []struct {
		name string
		body map[string]interface{}
	}{
		{name: "exact code", body: map[string]interface{}{"Code": "NotExist.Accelerator", "Message": "accelerator is not exist"}},
		{name: "prefix code", body: map[string]interface{}{"Code": "NotExist", "Message": "the accelerator is not found"}},
		{name: "message-only authoritative code", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "NotExist.Accelerator: the accelerator is not found"}},
		{name: "data-only authoritative code", body: map[string]interface{}{"Code": "InvalidParameter", "Message": "AssociatedResourceId is invalid", "Data": map[string]interface{}{"Detail": "NotExist.Accelerator"}}},
	} {
		for _, operation := range []string{"attachment", "accelerator"} {
			t.Run(operation+"/"+test.name, func(t *testing.T) {
				api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
					writeGaAttachmentJSON(w, http.StatusBadRequest, test.body)
				}}
				server := httptest.NewServer(api)
				defer server.Close()
				client := newGaAttachmentTestClient(t, server.Listener.Addr().String())

				var err error
				action := "GetGlobalAcceleratorResources"
				if operation == "attachment" {
					rs := &terraform.ResourceState{Primary: &terraform.InstanceState{ID: "ga-test:WAF:cn-hangzhou:waf-test"}}
					err = checkGaResourceAttachmentDestroyed(client, rs)
				} else {
					action = "DescribeAccelerator"
					rs := &terraform.ResourceState{Primary: &terraform.InstanceState{ID: "ga-test"}}
					err = checkGaAcceleratorDestroyed(client, rs)
				}
				if test.name == "exact code" {
					if err != nil {
						t.Fatalf("exact NotExist.Accelerator must confirm %s cleanup: %v", operation, err)
					}
				} else if err == nil || !strings.Contains(err.Error(), test.body["Code"].(string)) {
					t.Fatalf("%s cleanup must reject %s, got %v", operation, test.body["Code"], err)
				}
				if got := api.count(action); got != 1 {
					t.Fatalf("%s cleanup must stop after one response, got %d reads", operation, got)
				}
			})
		}
	}
}

func TestUnitGaResourceAttachmentCheckDestroyDecodesEscapedIdentity(t *testing.T) {
	parts := [4]string{"ga:test\\path", "WAF", "cn:hangzhou\\west", "waf:test\\id"}
	encodedId := "ga\\:test\\\\path:WAF:cn\\:hangzhou\\\\west:waf\\:test\\\\id"
	captured := map[string]string{}
	api := &gaAttachmentFakeAPI{handler: func(action string, call int, w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing the CheckDestroy request: %v", err)
		}
		captured["AcceleratorId"] = r.Form.Get("AcceleratorId")
		captured["AssociatedResourceType"] = r.Form.Get("AssociatedResourceType")
		captured["AssociatedResourceRegionId"] = r.Form.Get("AssociatedResourceRegionId")
		captured["AssociatedResourceId"] = r.Form.Get("AssociatedResourceId")
		writeGaAttachmentJSON(w, http.StatusOK, map[string]interface{}{
			"AssociatedResources": []interface{}{map[string]interface{}{
				"AcceleratorId":              parts[0],
				"AssociatedResourceType":     parts[1],
				"AssociatedResourceRegionId": parts[2],
				"AssociatedResourceId":       parts[3],
				"AssociatedMode":             "Associated",
				"State":                      "active",
			}},
		})
	}}
	server := httptest.NewServer(api)
	defer server.Close()
	client := newGaAttachmentTestClient(t, server.Listener.Addr().String())
	rs := &terraform.ResourceState{Primary: &terraform.InstanceState{ID: encodedId}}

	err := checkGaResourceAttachmentDestroyed(client, rs)
	if err == nil || !strings.Contains(err.Error(), "still exists") {
		t.Fatalf("CheckDestroy must detect the residual escaped identity, got %v", err)
	}
	for i, key := range []string{"AcceleratorId", "AssociatedResourceType", "AssociatedResourceRegionId", "AssociatedResourceId"} {
		if captured[key] != parts[i] {
			t.Fatalf("CheckDestroy request %s = %q, want %q", key, captured[key], parts[i])
		}
	}
}
