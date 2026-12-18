package bssopenapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bssopenapi"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// bssReportDefinitionTestBillingCycle returns a cycle the service still accepts:
// CreateReportDefinition keeps at most one year of history, so a fixed cycle
// would eventually expire and fail an unrelated code change.
func bssReportDefinitionTestBillingCycle() string {
	return time.Now().Format("2006-01")
}

// TestAccAliCloudBssOpenApiReportDefinition_basic0 verifies the smallest legal
// subscription: one report type delivered to an OSS bucket.
func TestAccAliCloudBssOpenApiReportDefinition_basic0(t *testing.T) {
	resourceId := "alicloud_bss_open_api_report_definition.default"
	name := fmt.Sprintf("tf-testacc-bss-report-%d", tfacctest.RandIntRange(10000, 99999))
	cycle := bssReportDefinitionTestBillingCycle()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBssOpenApiReportDefinitionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiReportDefinitionBasic0(name, cycle),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_type"), knownvalue.StringExact("consumeDetailBillV2")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_type"), knownvalue.StringExact("OSS")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("begin_billing_cycle"), knownvalue.StringExact(cycle)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_name"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subscribe_create_time"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_task_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudBssOpenApiReportDefinition_complete0 covers the remaining
// arguments in the delivery channels that need no additional cloud fixture: a
// full OSS subscription and an email subscription.
func TestAccAliCloudBssOpenApiReportDefinition_complete0(t *testing.T) {
	resourceId := "alicloud_bss_open_api_report_definition.default"
	dataSourceId := "data.alicloud_bss_open_api_report_definitions.default"
	name := fmt.Sprintf("tf-testacc-bss-report-%d", tfacctest.RandIntRange(10000, 99999))
	cycle := bssReportDefinitionTestBillingCycle()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBssOpenApiReportDefinitionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiReportDefinitionComplete0(name, cycle, true),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_type"), knownvalue.StringExact("splitDetailBillV2")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_type"), knownvalue.StringExact("OSS")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("begin_billing_cycle"), knownvalue.StringExact(cycle)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("oss_bucket_path"), knownvalue.StringExact("bills/")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("oss_bucket_owner_account_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_name"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subscribe_create_time"), knownvalue.NotNull()),
					// The list echo of the configured report type is what a read keeps out of
					// state and what the create reconciler matches on, so it is asserted here
					// instead of being ignored on import.
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("report_definitions").AtSliceIndex(0).AtMapKey("report_type"), knownvalue.StringExact("splitDetailBillV2")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBssOpenApiReportDefinitionComplete0(name, cycle, false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_type"), knownvalue.StringExact("monthBillOverview")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_type"), knownvalue.StringExact("MSC_EMAIL")),
					// The service records the cycle it uses for the monthly bill PDF subscription
					// instead of the configured one, so the configured value must survive the apply.
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("begin_billing_cycle"), knownvalue.StringExact(cycle)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("split_file_on_user_id"), knownvalue.StringExact("true")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("not_send_on_no_data"), knownvalue.StringExact("true")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("send_with_attach"), knownvalue.StringExact("true")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("include_members"), knownvalue.StringExact("true")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_name"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subscribe_create_time"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("report_definitions").AtSliceIndex(0).AtMapKey("report_type"), knownvalue.StringExact("monthBillOverview")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The service does not return the email options, and it records the cycle it
				// uses for a monthly bill PDF subscription, so an import cannot restore them.
				ImportStateVerifyIgnore: []string{"begin_billing_cycle", "include_members", "not_send_on_no_data", "send_with_attach", "split_file_on_user_id"},
			},
		},
	})
}

// TestAccAliCloudBssOpenApiReportDefinition_focus0 covers the remaining report
// type accepted by the OSS channel. It also proves that ListReportDefinitions
// echoes the configured type, which the resource relies on when it keeps the
// configured value in state and when it reconciles an unconfirmed create.
func TestAccAliCloudBssOpenApiReportDefinition_focus0(t *testing.T) {
	resourceId := "alicloud_bss_open_api_report_definition.default"
	dataSourceId := "data.alicloud_bss_open_api_report_definitions.default"
	name := fmt.Sprintf("tf-testacc-bss-report-%d", tfacctest.RandIntRange(10000, 99999))
	cycle := bssReportDefinitionTestBillingCycle()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBssOpenApiReportDefinitionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiReportDefinitionFocus0(name, cycle),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_type"), knownvalue.StringExact("focus")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_type"), knownvalue.StringExact("OSS")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_name"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("subscribe_create_time"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("report_definitions").AtSliceIndex(0).AtMapKey("report_type"), knownvalue.StringExact("focus")),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudBssOpenApiReportDefinition_mc0 exercises the MaxCompute
// delivery channel with the project and table names used by the bill
// subscription workflow. The subscription must be deleted before its project.
func TestAccAliCloudBssOpenApiReportDefinition_mc0(t *testing.T) {
	resourceId := "alicloud_bss_open_api_report_definition.default"
	dataSourceId := "data.alicloud_bss_open_api_report_definitions.default"
	cycle := bssReportDefinitionTestBillingCycle()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.MaxComputeProjectSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBssOpenApiReportDefinitionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiReportDefinitionMc0(cycle),
				Check:  resource.TestCheckResourceAttrPair(resourceId, "mc_project", "alicloud_maxcompute_project.default", "project_name"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_type"), knownvalue.StringExact("consumeDetailBillV2")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("report_source_type"), knownvalue.StringExact("MC")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("mc_table_name"), knownvalue.StringExact("billing_item_detail_for_billing_period")),
					statecheck.ExpectKnownValue(dataSourceId, tfjsonpath.New("report_definitions").AtSliceIndex(0).AtMapKey("report_source_type"), knownvalue.StringExact("MC")),
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"mc_project", "mc_table_name"},
			},
		},
	})
}

// TestAccAliCloudBssOpenApiReportDefinition_taskExist0 verifies the path a
// duplicate create takes: the service answers TASK_EXIST, and the provider names
// the existing report task ID and the import command instead of leaving the
// apply with a bare service error.
func TestAccAliCloudBssOpenApiReportDefinition_taskExist0(t *testing.T) {
	resourceId := "alicloud_bss_open_api_report_definition.default"
	duplicateId := "alicloud_bss_open_api_report_definition.duplicate"
	name := fmt.Sprintf("tf-testacc-bss-report-%d", tfacctest.RandIntRange(10000, 99999))
	cycle := bssReportDefinitionTestBillingCycle()
	createdId := ""

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBssOpenApiReportDefinitionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiReportDefinitionTaskExist0(name, cycle, false),
				Check: resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
					createdId = value
					return nil
				}),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:      testAccBssOpenApiReportDefinitionTaskExist0(name, cycle, true),
				ExpectError: regexp.MustCompile(`(?s)already carries a subscription of report type\s+consumeDetailBillV2\s+\(ReportTaskId\s+[1-9][0-9]*\);\s+import it with\s+\x60terraform import\s+<resource address>\s+[1-9][0-9]*\x60`),
			},
			{
				Config: testAccBssOpenApiReportDefinitionTaskExist0(name, cycle, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if createdId == "" || value != createdId {
							return fmt.Errorf("the original subscription ID changed from %q to %q after the duplicate create", createdId, value)
						}
						return nil
					}),
					func(s *terraform.State) error {
						if _, ok := s.RootModule().Resources[duplicateId]; ok {
							return fmt.Errorf("the failed duplicate create was admitted into state")
						}
						return nil
					},
				),
			},
		},
	})
}

// testAccCheckBssOpenApiReportDefinitionDestroy confirms that the subscription
// is gone from the account instead of only from the Terraform state.
func testAccCheckBssOpenApiReportDefinitionDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_bss_open_api_report_definition" {
			continue
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		request := map[string]interface{}{}
		if nbid := rs.Primary.Attributes["nbid"]; nbid != "" {
			request["Nbid"] = nbid
		}
		response, err := client.RpcPost("BssOpenApi", "2023-09-30", "ListReportDefinitions", nil, request, true)
		if err != nil {
			return fmt.Errorf("listing the bill subscriptions to confirm the delete of %s: %v", rs.Primary.ID, err)
		}
		items, _ := response["ReportDefinitions"].([]interface{})
		for _, item := range items {
			object, _ := item.(map[string]interface{})
			if object == nil {
				continue
			}
			id := ""
			switch value := object["ReportTaskId"].(type) {
			case float64:
				id = strconv.FormatInt(int64(value), 10)
			case string:
				id = value
			}
			if id == rs.Primary.ID {
				return fmt.Errorf("the bill subscription %s still exists", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccBssOpenApiReportDefinitionBasic0(name, cycle string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type         = "consumeDetailBillV2"
  report_source_type  = "OSS"
  begin_billing_cycle = "%s"
  oss_bucket_name     = alicloud_oss_bucket.default.bucket
}
`, name, cycle)
}

func testAccBssOpenApiReportDefinitionComplete0(name, cycle string, oss bool) string {
	if !oss {
		return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type           = "monthBillOverview"
  report_source_type    = "MSC_EMAIL"
  begin_billing_cycle   = "%s"
  split_file_on_user_id = "true"
  not_send_on_no_data   = "true"
  send_with_attach      = "true"
  include_members       = "true"
}

data "alicloud_bss_open_api_report_definitions" "default" {
  ids = [alicloud_bss_open_api_report_definition.default.id]
}
`, name, cycle)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_account" "default" {}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type                 = "splitDetailBillV2"
  report_source_type          = "OSS"
  begin_billing_cycle         = "%s"
  oss_bucket_name             = alicloud_oss_bucket.default.bucket
  oss_bucket_path             = "bills/"
  oss_bucket_owner_account_id = data.alicloud_account.default.id
}

data "alicloud_bss_open_api_report_definitions" "default" {
  ids = [alicloud_bss_open_api_report_definition.default.id]
}
`, name, cycle)
}

func testAccBssOpenApiReportDefinitionFocus0(name, cycle string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type         = "focus"
  report_source_type  = "OSS"
  begin_billing_cycle = "%s"
  oss_bucket_name     = alicloud_oss_bucket.default.bucket
}

data "alicloud_bss_open_api_report_definitions" "default" {
  ids = [alicloud_bss_open_api_report_definition.default.id]
}
`, name, cycle)
}

func testAccBssOpenApiReportDefinitionMc0(cycle string) string {
	return fmt.Sprintf(`
data "alicloud_account" "default" {}

resource "alicloud_maxcompute_project" "default" {
  project_name  = "bill_${data.alicloud_account.default.id}"
  product_type  = "PayAsYouGo"
  default_quota = "默认后付费Quota"
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type         = "consumeDetailBillV2"
  report_source_type  = "MC"
  begin_billing_cycle = "%s"
  mc_project          = alicloud_maxcompute_project.default.project_name
  mc_table_name       = "billing_item_detail_for_billing_period"
}

data "alicloud_bss_open_api_report_definitions" "default" {
  ids = [alicloud_bss_open_api_report_definition.default.id]
}
`, cycle)
}

func testAccBssOpenApiReportDefinitionTaskExist0(name, cycle string, duplicate bool) string {
	if !duplicate {
		return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type         = "consumeDetailBillV2"
  report_source_type  = "OSS"
  begin_billing_cycle = "%s"
  oss_bucket_name     = alicloud_oss_bucket.default.bucket
}
`, name, cycle)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type         = "consumeDetailBillV2"
  report_source_type  = "OSS"
  begin_billing_cycle = "%s"
  oss_bucket_name     = alicloud_oss_bucket.default.bucket
}

resource "alicloud_bss_open_api_report_definition" "duplicate" {
  report_type         = "consumeDetailBillV2"
  report_source_type  = "OSS"
  begin_billing_cycle = "%s"
  oss_bucket_name     = alicloud_oss_bucket.default.bucket
}
`, name, cycle, cycle)
}

func TestUnitBssOpenApiReportDefinitionCreateKeepsConfiguredValues(t *testing.T) {
	actions := []string{}
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		actions = append(actions, action)
		switch action {
		case "ListReportDefinitions":
			return http.StatusOK, map[string]interface{}{"ReportDefinitions": []interface{}{}}
		case "CreateReportDefinition":
			if form.Get("ReportType") != "consumeDetailBillV2" || form.Get("BeginBillingCycle") != "2026-10" {
				t.Errorf("unexpected create form: %v", form)
			}
			return http.StatusOK, map[string]interface{}{
				"ReportTaskId":      123,
				"ReportType":        "BillingItemDetailForBillingPeriod",
				"BeginBillingCycle": "2026-11",
				"ReportSourceType":  "OSS",
				"ReportSourceName":  "OSS",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssReportDefinitionUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"report_type":         tftypes.NewValue(tftypes.String, "consumeDetailBillV2"),
		"report_source_type":  tftypes.NewValue(tftypes.String, "OSS"),
		"begin_billing_cycle": tftypes.NewValue(tftypes.String, "2026-10"),
		"oss_bucket_name":     tftypes.NewValue(tftypes.String, "tf-testacc-bss-report-1"),
		"oss_bucket_path":     tftypes.NewValue(tftypes.String, "bills/"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := strings.Join(actions, ","); got != "ListReportDefinitions,CreateReportDefinition" {
		t.Fatalf("actions = %q, want the pre-create listing followed by Create", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "report_type"); got != "consumeDetailBillV2" {
		t.Fatalf("report_type = %q, want the configured value instead of the legacy response", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "begin_billing_cycle"); got != "2026-10" {
		t.Fatalf("begin_billing_cycle = %q, want the configured value", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "123" {
		t.Fatalf("id = %q, want 123", got)
	}
}

func TestUnitBssOpenApiReportDefinitionTaskExistImportGuidance(t *testing.T) {
	cases := []struct {
		name       string
		nbid       string
		wantImport string
	}{
		{name: "default marketplace", wantImport: "123"},
		{name: "scoped marketplace", nbid: "2684202000018", wantImport: "2684202000018:123"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				if form.Get("Nbid") != c.nbid {
					t.Errorf("Nbid = %q, want %q", form.Get("Nbid"), c.nbid)
				}
				switch action {
				case "ListReportDefinitions":
					return http.StatusOK, map[string]interface{}{"ReportDefinitions": []interface{}{map[string]interface{}{
						"ReportTaskId":     123,
						"ReportType":       "consumeDetailBillV2",
						"ReportSourceType": "OSS",
						"OssBucketName":    "tf-testacc-bss-report-1",
					}}}
				case "CreateReportDefinition":
					return http.StatusBadRequest, map[string]interface{}{"Code": "TASK_EXIST", "Message": "task has already exist."}
				default:
					t.Errorf("unexpected action %q", action)
					return http.StatusOK, map[string]interface{}{}
				}
			})
			r := bssReportDefinitionUnitResource(t, client)
			resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
			overrides := map[string]tftypes.Value{
				"report_type":         tftypes.NewValue(tftypes.String, "consumeDetailBillV2"),
				"report_source_type":  tftypes.NewValue(tftypes.String, "OSS"),
				"begin_billing_cycle": tftypes.NewValue(tftypes.String, "2026-10"),
				"oss_bucket_name":     tftypes.NewValue(tftypes.String, "tf-testacc-bss-report-1"),
			}
			if c.nbid != "" {
				overrides["nbid"] = tftypes.NewValue(tftypes.String, c.nbid)
			}
			planValue := bssReportDefinitionUnitValue(objectType, overrides)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("Create with TASK_EXIST returned no error")
			}
			wantDetail := "already carries a subscription of report type consumeDetailBillV2 (ReportTaskId 123); import it with `terraform import <resource address> " + c.wantImport + "`"
			if got := fmt.Sprint(resp.Diagnostics); !strings.Contains(got, wantDetail) {
				t.Fatalf("TASK_EXIST diagnostics = %v, want %q", got, wantDetail)
			}
			if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "" {
				t.Fatalf("TASK_EXIST admitted id %q", got)
			}
		})
	}
}

func TestUnitBssOpenApiReportDefinitionCreateWithoutIDDoesNotAdmitState(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listCalls := 0
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "ListReportDefinitions":
			listCalls++
			if listCalls == 2 {
				// End the polling fixture after proving that no new subscription appeared.
				cancel()
			}
			return http.StatusOK, map[string]interface{}{"ReportDefinitions": []interface{}{}}
		case "CreateReportDefinition":
			return http.StatusOK, map[string]interface{}{
				"ReportType":        "consumeDetailBillV2",
				"BeginBillingCycle": "2026-11",
				"ReportSourceType":  "OSS",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssReportDefinitionUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"report_type":         tftypes.NewValue(tftypes.String, "consumeDetailBillV2"),
		"report_source_type":  tftypes.NewValue(tftypes.String, "OSS"),
		"begin_billing_cycle": tftypes.NewValue(tftypes.String, "2026-10"),
		"oss_bucket_name":     tftypes.NewValue(tftypes.String, "tf-testacc-bss-report-1"),
		"oss_bucket_path":     tftypes.NewValue(tftypes.String, "bills/"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "no usable ReportTaskId") {
		t.Fatalf("Create without ReportTaskId diagnostics = %v, want a no-usable-ID error", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "" {
		t.Fatalf("Create without ReportTaskId admitted id %q", got)
	}
	if listCalls != 2 {
		t.Fatalf("ListReportDefinitions called %d times, want baseline and reconciliation calls", listCalls)
	}
}

func TestUnitBssOpenApiReportDefinitionReadRejectsInvalidStateID(t *testing.T) {
	cases := []struct {
		name    string
		stateId string
	}{
		{name: "null id does not fall back to report task id"},
		{name: "malformed id", stateId: "not-a-number"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				calls++
				return http.StatusOK, map[string]interface{}{}
			})
			r := bssReportDefinitionUnitResource(t, client)
			resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
			overrides := map[string]tftypes.Value{
				"report_task_id": tftypes.NewValue(tftypes.Number, 123),
			}
			if c.stateId != "" {
				overrides["id"] = tftypes.NewValue(tftypes.String, c.stateId)
			}
			stateValue := bssReportDefinitionUnitValue(objectType, overrides)
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "positive report task ID") {
				t.Fatalf("Read diagnostics = %v, want an invalid-state-ID error", resp.Diagnostics)
			}
			if calls != 0 {
				t.Fatalf("invalid state ID reached the API %d times", calls)
			}
		})
	}
}

func TestUnitBssOpenApiReportDefinitionImportReadRestoresScope(t *testing.T) {
	cases := []struct {
		name     string
		importId string
		wantNbid string
	}{
		{name: "default marketplace", importId: "123"},
		{name: "explicit marketplace", importId: "2684201000001:123", wantNbid: "2684201000001"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gotNbid := ""
			listCalls := 0
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				if action != "ListReportDefinitions" {
					t.Errorf("unexpected action %q", action)
					return http.StatusOK, map[string]interface{}{}
				}
				listCalls++
				gotNbid = form.Get("Nbid")
				return http.StatusOK, map[string]interface{}{"ReportDefinitions": []interface{}{map[string]interface{}{
					"ReportTaskId":     123,
					"ReportType":       "consumeDetailBillV2",
					"ReportSourceType": "OSS",
				}}}
			})
			r := bssReportDefinitionUnitResource(t, client)
			resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
			importer, ok := r.(fwresource.ResourceWithImportState)
			if !ok {
				t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
			}
			importResp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: bssReportDefinitionUnitValue(objectType, nil)}}
			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: c.importId}, importResp)
			if importResp.Diagnostics.HasError() {
				t.Fatalf("ImportState returned diagnostics: %v", importResp.Diagnostics)
			}
			if got := bssReportDefinitionUnitStateString(t, importResp.State, "id"); got != "123" {
				t.Fatalf("imported id = %q, want the report task ID only", got)
			}

			readResp := &fwresource.ReadResponse{State: importResp.State}
			r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)

			if readResp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %v", readResp.Diagnostics)
			}
			if listCalls != 1 || gotNbid != c.wantNbid {
				t.Fatalf("first Read sent Nbid %q in %d calls, want %q in one call", gotNbid, listCalls, c.wantNbid)
			}
			if got := bssReportDefinitionUnitStateString(t, readResp.State, "nbid"); got != c.wantNbid {
				t.Fatalf("nbid = %q, want %q", got, c.wantNbid)
			}
			if got := bssReportDefinitionUnitStateString(t, readResp.State, "report_type"); got != "consumeDetailBillV2" {
				t.Fatalf("imported report_type = %q, want the service value", got)
			}
		})
	}
}

func TestUnitBssOpenApiReportDefinitionRejectsInvalidImportIDs(t *testing.T) {
	for _, id := range []string{"", "not-a-number", "0", "-1", "nbid:", ":123", "nbid:123:extra", "nbid:not-a-number"} {
		t.Run(id, func(t *testing.T) {
			calls := 0
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				calls++
				return http.StatusOK, map[string]interface{}{}
			})
			r := bssReportDefinitionUnitResource(t, client)
			resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
			importer := r.(fwresource.ResourceWithImportState)
			resp := &fwresource.ImportStateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: bssReportDefinitionUnitValue(objectType, nil)}}

			importer.ImportState(context.Background(), fwresource.ImportStateRequest{ID: id}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("import ID %q must be rejected", id)
			}
			if calls != 0 {
				t.Fatalf("invalid import ID %q reached the API %d times", id, calls)
			}
		})
	}
}

func bssReportDefinitionUnitClient(t *testing.T, handler func(action string, form url.Values) (int, interface{})) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		status, body := handler(r.Form.Get("Action"), r.Form)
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
	client, err := tfclient.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("bssopenapi", endpoint)
	return client
}

func bssReportDefinitionUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := bssopenapi.NewBssOpenApiReportDefinitionResource()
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

func bssReportDefinitionUnitSchema(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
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

func bssReportDefinitionUnitValue(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

func bssReportDefinitionUnitStateString(t *testing.T, state tfsdk.State, name string) string {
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
