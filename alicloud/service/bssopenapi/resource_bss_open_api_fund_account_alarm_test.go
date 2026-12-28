package bssopenapi_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bssopenapi"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// TestAccAliCloudBssOpenApiFundAccountAlarm_complete0 covers both addresses of
// the alarm in one sequence: the fund account owned by the calling account
// first, then an explicit fund account whose threshold is updated in place,
// because Set is an upsert. The alarm is a singleton per fund account, and the
// account pool rotates the test between accounts whose fund accounts may
// already carry an alarm, so the two addresses cannot run as parallel cases:
// the second ACC case would race the first one on the same physical alarm. A
// data source in the config is read during the plan of the apply invocation,
// before that apply's own Set, so its state is a snapshot of the alarm as it
// was before the step: the data source assertions therefore run on the final
// no-change step, whose plan-time read reflects the alarm the previous step
// set instead of one that pre-exists on the account.
func TestAccAliCloudBssOpenApiFundAccountAlarm_complete0(t *testing.T) {
	resourceId := "alicloud_bss_open_api_fund_account_alarm.default"
	fundAccountId := testAccBssOpenApiFundAccountAlarmRequireFundAccount(t)
	fundAccountID := strconv.FormatInt(fundAccountId, 10)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckBssOpenApiFundAccountAlarmDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccBssOpenApiFundAccountAlarmOwnerConfig("100"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.StringExact("owner")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("fund_account_id"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("threshold_amount"), knownvalue.StringExact("100")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("alarm_enabled"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBssOpenApiFundAccountAlarmAccountConfig(fundAccountId, "100"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.StringExact(fundAccountID)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("fund_account_id"), knownvalue.Int64Exact(fundAccountId)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("threshold_amount"), knownvalue.StringExact("100")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("alarm_enabled"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBssOpenApiFundAccountAlarmAccountConfig(fundAccountId, "200"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.StringExact(fundAccountID)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("fund_account_id"), knownvalue.Int64Exact(fundAccountId)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("threshold_amount"), knownvalue.StringExact("200")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("alarm_enabled"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The same config as the previous step: the apply is a no-op, so
				// the data source in the config is planned against the alarm the
				// previous step set.
				Config: testAccBssOpenApiFundAccountAlarmAccountConfig(fundAccountId, "200"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("id"), knownvalue.StringExact(fundAccountID)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("fund_account_id"), knownvalue.Int64Exact(fundAccountId)),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("threshold_amount"), knownvalue.StringExact("200")),
					statecheck.ExpectKnownValue(resourceId, tfjsonpath.New("alarm_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("data."+resourceId, tfjsonpath.New("id"), knownvalue.StringExact(fundAccountID)),
					statecheck.ExpectKnownValue("data."+resourceId, tfjsonpath.New("fund_account_id"), knownvalue.Int64Exact(fundAccountId)),
					statecheck.ExpectKnownValue("data."+resourceId, tfjsonpath.New("alarm_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("data."+resourceId, tfjsonpath.New("threshold_amount"), knownvalue.StringExact("200")),
				},
			},
		},
	})
}

// testAccBssOpenApiFundAccountAlarmRequireFundAccount resolves a fund account
// of the calling account that the test addresses explicitly. PreCheck runs
// before any Terraform command, so the shared provider has not been configured
// yet and Meta() is nil; configure it once from the environment to read the
// listing. The explicit address must use a real fund account ID: the account
// UID is not one, and every alarm call that addresses it is rejected with
// NoFundAccountPermission.
func testAccBssOpenApiFundAccountAlarmRequireFundAccount(t *testing.T) int64 {
	t.Helper()
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": "cn-hangzhou"})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for the fund account lookup failed: %v", diagnostics)
		}
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	// BssOpenApi serves every product version from the central business
	// endpoint, so the region of the configured provider is irrelevant here.
	response, err := client.RpcPost("BssOpenApi", "2023-09-30", "ListFundAccount", nil, map[string]interface{}{}, true)
	if err != nil {
		t.Fatalf("listing the fund accounts for the alarm lifecycle failed: %s", err)
	}
	raw, ok := response["Data"]
	if !ok {
		t.Fatalf("listing the fund accounts returned no Data collection")
	}
	if raw == nil {
		t.Fatalf("listing the fund accounts returned a null Data collection")
	}
	accounts, ok := raw.([]interface{})
	if !ok {
		t.Fatalf("listing the fund accounts returned Data of type %T", raw)
	}
	for _, item := range accounts {
		account, _ := item.(map[string]interface{})
		if fmt.Sprint(account["FundAccountStatus"]) != "VALID" {
			continue
		}
		fundAccountId, err := strconv.ParseInt(fmt.Sprint(account["FundAccountId"]), 10, 64)
		if err != nil || fundAccountId <= 0 {
			continue
		}
		return fundAccountId
	}
	t.Skip("the calling account has no valid fund account whose alarm can be addressed explicitly")
	return 0
}

func testAccBssOpenApiFundAccountAlarmOwnerConfig(threshold string) string {
	return fmt.Sprintf(`
resource "alicloud_bss_open_api_fund_account_alarm" "default" {
  threshold_amount = %q
}
`, threshold)
}

func testAccBssOpenApiFundAccountAlarmAccountConfig(fundAccountId int64, threshold string) string {
	return fmt.Sprintf(`
resource "alicloud_bss_open_api_fund_account_alarm" "default" {
  fund_account_id  = %d
  threshold_amount = %q
}

data "alicloud_bss_open_api_fund_account_alarm" "default" {
  fund_account_id = %d
}
`, fundAccountId, threshold, fundAccountId)
}

func testAccCheckBssOpenApiFundAccountAlarmDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_bss_open_api_fund_account_alarm" {
			continue
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		request := map[string]interface{}{}
		if rs.Primary.ID != "owner" {
			fundAccountId, err := strconv.ParseInt(rs.Primary.ID, 10, 64)
			if err != nil || fundAccountId <= 0 {
				return fmt.Errorf("the destroyed resource left the unusable ID %q", rs.Primary.ID)
			}
			request["FundAccountId"] = fundAccountId
		}
		// GetFundAccountLowAvailableAmountAlarm answers with the alarm DTO at
		// the top level of the response, unlike the Data-wrapped Boolean of Set
		// and Cancel.
		response, err := client.RpcPost("BssOpenApi", "2023-09-30", "GetFundAccountLowAvailableAmountAlarm", nil, request, true)
		if err != nil {
			return fmt.Errorf("reading the fund account alarm to confirm the delete of %s: %v", rs.Primary.ID, err)
		}
		if enabled, _ := response["AlarmEnabled"].(bool); enabled {
			return fmt.Errorf("the fund account alarm %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func bssFundAccountAlarmUnitResource(t *testing.T, client *tfclient.AliyunClient) fwresource.Resource {
	t.Helper()
	r := bssopenapi.NewBssOpenApiFundAccountAlarmResource()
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

func bssFundAccountAlarmUnitStateBool(t *testing.T, state tfsdk.State, name string) bool {
	t.Helper()
	var value types.Bool
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value.ValueBool()
}

func bssFundAccountAlarmUnitStateInt64(t *testing.T, state tfsdk.State, name string) int64 {
	t.Helper()
	var value types.Int64
	if diags := state.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	return value.ValueInt64()
}

// TestUnitBssOpenApiFundAccountAlarmCreateOmitsFundAccountIdForOwner verifies
// that a create without fund_account_id addresses the fund account owned by
// the calling account: the owner form carries no FundAccountId, the state ID
// is `owner`, and the state keeps the planned threshold.
func TestUnitBssOpenApiFundAccountAlarmCreateOmitsFundAccountIdForOwner(t *testing.T) {
	actions := []string{}
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		actions = append(actions, action)
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			if form.Get("FundAccountId") != "" || form.Get("ThresholdAmount") != "100" {
				t.Errorf("unexpected set form: %v", form)
			}
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			if form.Get("FundAccountId") != "" {
				t.Errorf("unexpected get form: %v", form)
			}
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := strings.Join(actions, ","); got != "SetFundAccountLowAvailableAmountAlarm,GetFundAccountLowAvailableAmountAlarm" {
		t.Fatalf("actions = %q, want the set followed by the read-back", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "owner" {
		t.Fatalf("id = %q, want owner", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want 100", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want true")
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateAdoptsUnconfirmedWrite verifies the
// reconcile of a Set whose outcome is unknown: the read-back answers an
// enabled alarm with the planned threshold, so the resource adopts it with a
// warning instead of failing the apply.
func TestUnitBssOpenApiFundAccountAlarmCreateAdoptsUnconfirmedWrite(t *testing.T) {
	actions := []string{}
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		actions = append(actions, action)
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		case "GetFundAccountLowAvailableAmountAlarm":
			if form.Get("FundAccountId") != "123" {
				t.Errorf("unexpected get form: %v", form)
			}
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := strings.Join(actions, ","); got != "SetFundAccountLowAvailableAmountAlarm,GetFundAccountLowAvailableAmountAlarm" {
		t.Fatalf("actions = %q, want the failed set followed by one reconcile read", got)
	}
	if len(resp.Diagnostics.Warnings()) == 0 {
		t.Fatalf("Create must warn about the reconciled unconfirmed result, diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "123" {
		t.Fatalf("id = %q, want 123", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want true")
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateTracksMismatchedAlarmOnUnconfirmedWrite
// verifies that an unconfirmed Set whose read-back does not match the plan
// keeps the alarm tracked: the alarm reads back enabled with another
// threshold, so the create reports the unknown outcome instead of guessing,
// but persists the managed state, because an alarm that exists on the fund
// account must not lose its Terraform record over a threshold the read-back
// could not reconcile; the next apply re-runs the upsert and converges.
func TestUnitBssOpenApiFundAccountAlarmCreateTracksMismatchedAlarmOnUnconfirmedWrite(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "50",
			}
		default:
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the unconfirmed outcome, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "enabled=true") || !strings.Contains(fmt.Sprint(resp.Diagnostics), "upsert") {
		t.Fatalf("Create diagnostics = %v, want the read-back state and the re-apply guidance", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "owner" {
		t.Fatalf("id = %q, want the existing alarm to stay tracked", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value of the tracked alarm", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want the existing alarm to stay managed")
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateTracksUnconfirmedWriteWithoutThreshold
// verifies that an unconfirmed Set whose read-back answers an enabled alarm
// without a readable threshold still keeps the alarm tracked: the alarm exists
// on the fund account, so the create fails with the managed state instead of
// dropping the record over a threshold the read-back cannot decide.
func TestUnitBssOpenApiFundAccountAlarmCreateTracksUnconfirmedWriteWithoutThreshold(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"AlarmEnabled": true}
		default:
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the unconfirmed outcome, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "enabled=true") {
		t.Fatalf("Create diagnostics = %v, want the enabled read-back", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "123" {
		t.Fatalf("id = %q, want the existing alarm to stay tracked", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value of the tracked alarm", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want the existing alarm to stay managed")
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateAdoptsUnconfirmedWriteAfterSecondRead
// verifies that the reconcile of an unconfirmed write settles a read-back that
// raced the write's commit: the first read answers the pre-write state of the
// fund account (enabled=false), and the bounded second read answers the alarm
// the write committed, so the create adopts it with a warning instead of
// deciding the write was not applied.
func TestUnitBssOpenApiFundAccountAlarmCreateAdoptsUnconfirmedWriteAfterSecondRead(t *testing.T) {
	getCalls := 0
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		case "GetFundAccountLowAvailableAmountAlarm":
			getCalls++
			if getCalls == 1 {
				return http.StatusOK, map[string]interface{}{"AlarmEnabled": false}
			}
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v, want the alarm of the second read to be adopted", resp.Diagnostics)
	}
	if getCalls != 2 {
		t.Fatalf("GetFundAccountLowAvailableAmountAlarm was called %d times, want the bounded second read", getCalls)
	}
	if len(resp.Diagnostics.Warnings()) == 0 {
		t.Fatalf("Create must warn about the reconciled unconfirmed result, diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "owner" {
		t.Fatalf("id = %q, want owner", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value", got)
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateFailsWhenUnconfirmedWriteStaysDisabled
// verifies that an unconfirmed Set is not adopted when the alarm reads back
// disabled on both reads of the reconcile: no alarm exists on the fund
// account, so the create reports the unknown outcome without persisting a
// managed state for an alarm the service does not hold.
func TestUnitBssOpenApiFundAccountAlarmCreateFailsWhenUnconfirmedWriteStaysDisabled(t *testing.T) {
	getCalls := 0
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		case "GetFundAccountLowAvailableAmountAlarm":
			getCalls++
			return http.StatusOK, map[string]interface{}{"AlarmEnabled": false}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the unconfirmed outcome, diagnostics: %v", resp.Diagnostics)
	}
	if getCalls != 2 {
		t.Fatalf("GetFundAccountLowAvailableAmountAlarm was called %d times, want the bounded second read", getCalls)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "disabled") {
		t.Fatalf("Create diagnostics = %v, want the disabled read-back", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateReconcilesUnreadableVerdict verifies
// that a Set the service answers 2xx with a Data member that is not a boolean
// is reconciled with a read instead of failing with no state: the request was
// processed, so its outcome is unknown exactly like a failed call, and an
// alarm the write committed must not be orphaned over an unreadable verdict.
func TestUnitBssOpenApiFundAccountAlarmCreateReconcilesUnreadableVerdict(t *testing.T) {
	actions := []string{}
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		actions = append(actions, action)
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": "true"}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v, want the unreadable verdict to be reconciled", resp.Diagnostics)
	}
	if got := strings.Join(actions, ","); got != "SetFundAccountLowAvailableAmountAlarm,GetFundAccountLowAvailableAmountAlarm" {
		t.Fatalf("actions = %q, want the set followed by the read-back", got)
	}
	if len(resp.Diagnostics.Warnings()) == 0 {
		t.Fatalf("Create must warn about the reconciled result, diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "123" {
		t.Fatalf("id = %q, want the reconciled alarm to stay managed", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want true")
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateFailsWithoutStateWhenRequestNotSent
// verifies that a Set the provider proves was never sent — the operation
// context ended before the transport began — is reported as a refusal: the
// create fails, no managed state is persisted for an alarm the service never
// received, and no reconcile read runs, because there is nothing to reconcile.
func TestUnitBssOpenApiFundAccountAlarmCreateFailsWithoutStateWhenRequestNotSent(t *testing.T) {
	calls := 0
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the not-sent request, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "was not sent") {
		t.Fatalf("Create diagnostics = %v, want the not-sent error", resp.Diagnostics)
	}
	if calls != 0 {
		t.Fatalf("the cancelled context reached the API %d times, want no call and no reconcile read", calls)
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateDataFalseFailsWhenDisabled verifies
// that a Set answered with Data=false is reconciled with a read: an alarm that
// still reads back disabled is a negative verdict, not a success.
func TestUnitBssOpenApiFundAccountAlarmCreateDataFalseFailsWhenDisabled(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": false}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"AlarmEnabled": false}
		default:
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the Data=false verdict, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "Data=false") {
		t.Fatalf("Create diagnostics = %v, want the Data=false verdict", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateTracksConfirmedWriteWhenReadBackFails
// verifies that a Set the service confirmed with Data=true is not reported as
// a success when the read-back fails: reporting success would persist the
// planned values without any confirmation, so the create fails, but the alarm
// stays tracked in state with the planned values, because the confirmed write
// must not lose its Terraform record.
func TestUnitBssOpenApiFundAccountAlarmCreateTracksConfirmedWriteWhenReadBackFails(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the unverifiable read-back, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "Data=true") || !strings.Contains(fmt.Sprint(resp.Diagnostics), "reading the alarm back failed") {
		t.Fatalf("Create diagnostics = %v, want the Data=true confirmation and the failed read-back", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "123" {
		t.Fatalf("id = %q, want the tracked alarm", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value of the tracked alarm", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want the tracked alarm to stay managed")
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateTracksUnconfirmedWriteWhenReadBackFails
// verifies that a Set whose outcome is unknown and whose read-back also fails
// leaves the alarm tracked instead of orphaning a possibly committed write:
// the create reports the unknown outcome but persists the managed state, so
// the next apply re-runs the upsert and converges.
func TestUnitBssOpenApiFundAccountAlarmCreateTracksUnconfirmedWriteWhenReadBackFails(t *testing.T) {
	actions := []string{}
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		actions = append(actions, action)
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the unknown outcome with the failed read-back, diagnostics: %v", resp.Diagnostics)
	}
	// The read-back fails with a server error, so the standard read policy
	// retries it before Create reports the outcome; the reconcile reads are
	// Get calls, however many the policy takes.
	if actions[0] != "SetFundAccountLowAvailableAmountAlarm" {
		t.Fatalf("actions = %q, want the set first", actions)
	}
	for _, action := range actions[1:] {
		if action != "GetFundAccountLowAvailableAmountAlarm" {
			t.Fatalf("actions = %q, want only reconcile reads after the set", actions)
		}
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "is unknown") || !strings.Contains(fmt.Sprint(resp.Diagnostics), "reading the alarm back failed") {
		t.Fatalf("Create diagnostics = %v, want the unknown outcome and the failed read-back", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "123" {
		t.Fatalf("id = %q, want the possibly committed alarm to stay tracked", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value of the tracked alarm", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want the possibly committed alarm to stay managed")
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateRetriesTransientRequestTimeout
// verifies that the CRM-contract transient RequestTimeout answer — a decoded
// 400 with Code "RequestTimeout" — is retried instead of failing the write on
// the first response: the replay converges, because Set is an upsert of the
// whole alarm, so a second Set that succeeds ends the write.
func TestUnitBssOpenApiFundAccountAlarmCreateRetriesTransientRequestTimeout(t *testing.T) {
	setCalls := 0
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			setCalls++
			if setCalls == 1 {
				return http.StatusBadRequest, map[string]interface{}{"Code": "RequestTimeout", "Message": "try again"}
			}
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v, want the transient RequestTimeout to be retried", resp.Diagnostics)
	}
	if setCalls != 2 {
		t.Fatalf("SetFundAccountLowAvailableAmountAlarm was sent %d times, want the retried write to reach the service twice", setCalls)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want true")
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateFailsWhenConfirmedWriteReadsDisabled
// verifies that a Set the service confirmed with Data=true is reported when
// the read-back contradicts the confirmation: an alarm that reads back
// disabled was denied by the service, and writing the planned values anyway
// would record an alarm the service does not hold.
func TestUnitBssOpenApiFundAccountAlarmCreateFailsWhenConfirmedWriteReadsDisabled(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"AlarmEnabled": false}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the contradicted confirmation, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "Data=true") || !strings.Contains(fmt.Sprint(resp.Diagnostics), "disabled") {
		t.Fatalf("Create diagnostics = %v, want the Data=true confirmation and the disabled read-back", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateFailsWhenConfirmedWriteDrifts
// verifies that a Set the service confirmed with Data=true is reported when
// the alarm reads back another threshold than the planned one. The threshold
// comparison is exact, so a pair that differs only beyond the 16 significant
// digits of a float64 is a real drift and fails the apply instead of being
// swallowed by an inexact comparison that records the planned value.
func TestUnitBssOpenApiFundAccountAlarmCreateFailsWhenConfirmedWriteDrifts(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100.0000000000000001",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100.0000000000000002"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must report the read-back drift, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "Data=true") || !strings.Contains(fmt.Sprint(resp.Diagnostics), "upsert") {
		t.Fatalf("Create diagnostics = %v, want the Data=true confirmation and the re-apply guidance", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateRejectsUnknownValues verifies that a
// plan whose fund_account_id or threshold_amount is still unknown fails before
// any API call: an unknown fund_account_id must not default to the owner
// address, which would write the alarm to the fund account of the calling
// account with the resource ID fixed as `owner`, and an unknown
// threshold_amount cannot be sent to the service.
func TestUnitBssOpenApiFundAccountAlarmCreateRejectsUnknownValues(t *testing.T) {
	cases := []struct {
		name string
		plan map[string]tftypes.Value
	}{
		{name: "unknown fund_account_id", plan: map[string]tftypes.Value{
			"fund_account_id":  tftypes.NewValue(tftypes.Number, tftypes.UnknownValue),
			"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		}},
		{name: "unknown threshold_amount", plan: map[string]tftypes.Value{
			"threshold_amount": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				calls++
				return http.StatusOK, map[string]interface{}{}
			})
			r := bssFundAccountAlarmUnitResource(t, client)
			resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
			planValue := bssReportDefinitionUnitValue(objectType, c.plan)
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("Create must reject the unknown plan value, diagnostics: %v", resp.Diagnostics)
			}
			if calls != 0 {
				t.Fatalf("the unknown plan value reached the API %d times", calls)
			}
		})
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateMatchesNormalizedThreshold verifies
// that the reconcile of an unconfirmed write compares the read-back threshold
// with the planned one numerically: an alarm that reads back "100.00" for the
// planned "100" is the same amount and is adopted instead of failing the apply
// with a mismatch that re-applying could never converge.
func TestUnitBssOpenApiFundAccountAlarmCreateMatchesNormalizedThreshold(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100.00",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v, want the normalized read-back to match", resp.Diagnostics)
	}
	if len(resp.Diagnostics.Warnings()) == 0 {
		t.Fatalf("Create must warn about the reconciled unconfirmed result, diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value", got)
	}
}

// TestUnitBssOpenApiFundAccountAlarmCreateKeepsPlannedThresholdWhenServiceNormalizes
// verifies that a confirmed write keeps the planned threshold in state even
// when the service answers the same amount with another decimal
// representation: writing the read-back value would make the apply report an
// inconsistent result for a non-computed attribute, so drift detection stays
// with Read.
func TestUnitBssOpenApiFundAccountAlarmCreateKeepsPlannedThresholdWhenServiceNormalizes(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100.00",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	planValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the planned value", got)
	}
	if !bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled") {
		t.Fatalf("alarm_enabled = false, want true")
	}
}

// TestUnitBssOpenApiFundAccountAlarmReadRemovesDisabledAlarm verifies that a
// Read of a cancelled alarm removes the resource from state instead of
// reporting drift on a resource that no longer exists.
func TestUnitBssOpenApiFundAccountAlarmReadRemovesDisabledAlarm(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "GetFundAccountLowAvailableAmountAlarm" {
			t.Errorf("unexpected action %q", action)
		}
		return http.StatusOK, map[string]interface{}{"AlarmEnabled": false}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "owner"),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("state = %v, want a removed resource", resp.State.Raw)
	}
}

// TestUnitBssOpenApiFundAccountAlarmReadTakesServiceThreshold verifies that
// the threshold the service returns wins over the one in state, so drift on
// the only writable argument is detected.
func TestUnitBssOpenApiFundAccountAlarmReadTakesServiceThreshold(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "GetFundAccountLowAvailableAmountAlarm" {
			t.Errorf("unexpected action %q", action)
		}
		if form.Get("FundAccountId") != "123" {
			t.Errorf("unexpected get form: %v", form)
		}
		return http.StatusOK, map[string]interface{}{
			"AlarmEnabled": true, "ThresholdAmount": "150",
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "150" {
		t.Fatalf("threshold_amount = %q, want the service value", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "123" {
		t.Fatalf("id = %q, want the unchanged identity", got)
	}
	if got := bssFundAccountAlarmUnitStateInt64(t, resp.State, "fund_account_id"); got != 123 {
		t.Fatalf("fund_account_id = %d, want the unchanged identity", got)
	}
}

// TestUnitBssOpenApiFundAccountAlarmReadDetectsDriftBeyondFloatPrecision
// verifies that Read compares the thresholds exactly: a read-back that
// differs from the state only beyond the 16 significant digits of a float64
// is a real drift and overwrites the state, instead of an inexact comparison
// reporting no changes while the alarm carries another threshold.
func TestUnitBssOpenApiFundAccountAlarmReadDetectsDriftBeyondFloatPrecision(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "GetFundAccountLowAvailableAmountAlarm" {
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
		return http.StatusOK, map[string]interface{}{
			"AlarmEnabled": true, "ThresholdAmount": "100.0000000000000001",
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "owner"),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100.0000000000000002"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100.0000000000000001" {
		t.Fatalf("threshold_amount = %q, want the drifted service value", got)
	}
}

// TestUnitBssOpenApiFundAccountAlarmReadFailsWhenAlarmEnabledIsAbsent verifies
// that an answer of GetFundAccountLowAvailableAmountAlarm that omits the
// documented AlarmEnabled member is a contract break and is reported, instead
// of being read as a disabled alarm that removes the resource from state.
func TestUnitBssOpenApiFundAccountAlarmReadFailsWhenAlarmEnabledIsAbsent(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "GetFundAccountLowAvailableAmountAlarm" {
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
		return http.StatusOK, map[string]interface{}{"ThresholdAmount": "100"}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "owner"),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Read must report the absent AlarmEnabled member, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "AlarmEnabled") {
		t.Fatalf("Read diagnostics = %v, want the AlarmEnabled contract break", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatalf("state was removed, want the resource to stay in state on the contract break")
	}
}

// TestUnitBssOpenApiFundAccountAlarmReadParsesNumericThreshold verifies that
// the threshold the service answers as a JSON number is read as its decimal
// string instead of being dropped: a dropped threshold would disable drift
// detection and the write reconciliation silently.
func TestUnitBssOpenApiFundAccountAlarmReadParsesNumericThreshold(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "GetFundAccountLowAvailableAmountAlarm" {
			t.Errorf("unexpected action %q", action)
		}
		return http.StatusOK, map[string]interface{}{
			"AlarmEnabled": true, "ThresholdAmount": 100.5,
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "owner"),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100.5" {
		t.Fatalf("threshold_amount = %q, want the numeric answer as a decimal string", got)
	}
}

// TestUnitBssOpenApiFundAccountAlarmReadKeepsStateRepresentationWhenServiceNormalizes
// verifies that a read-back threshold the service answers with another but
// numerically equal decimal representation ("100.00" for the state "100") does
// not overwrite the state: the overwrite would make every refresh report a
// diff against the configuration and re-trigger an Update that cannot
// converge, because re-applying writes the configured representation again.
func TestUnitBssOpenApiFundAccountAlarmReadKeepsStateRepresentationWhenServiceNormalizes(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		if action != "GetFundAccountLowAvailableAmountAlarm" {
			t.Errorf("unexpected action %q", action)
		}
		return http.StatusOK, map[string]interface{}{
			"AlarmEnabled": true, "ThresholdAmount": "100.00",
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "owner"),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the state representation of a numerically equal threshold", got)
	}
}

// TestUnitBssOpenApiFundAccountAlarmUpdateSetsThresholdInPlace verifies that
// an update re-sends the threshold of the addressed fund account without
// touching the identity of the resource.
// TestUnitBssOpenApiFundAccountAlarmUpdateRejectsUnknownThreshold verifies
// that an update rejects a plan whose threshold is still unknown before any
// call: reading the unknown value as a string folds it into the empty string,
// which Set would send as a ThresholdAmount the service contract does not
// define, while Create rejects the same plan before any call. The update
// addresses the fund account through the state ID, so only the threshold is
// checked.
func TestUnitBssOpenApiFundAccountAlarmUpdateRejectsUnknownThreshold(t *testing.T) {
	calls := 0
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		calls++
		return http.StatusOK, map[string]interface{}{}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	identity := map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id": tftypes.NewValue(tftypes.Number, 123),
	}
	stateValue := bssReportDefinitionUnitValue(objectType, mergeValues(identity, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	}))
	planValue := bssReportDefinitionUnitValue(objectType, mergeValues(identity, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue),
	}))
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Update must reject the unknown threshold, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "threshold_amount must be known") {
		t.Fatalf("Update diagnostics = %v, want the unknown threshold_amount rejection", resp.Diagnostics)
	}
	if calls != 0 {
		t.Fatalf("the unknown threshold reached the API %d times, want no call", calls)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the prior state the rejected update leaves in place", got)
	}
}

func TestUnitBssOpenApiFundAccountAlarmUpdateSetsThresholdInPlace(t *testing.T) {
	setForm := url.Values{}
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			setForm = form
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "200",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	identity := map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id": tftypes.NewValue(tftypes.Number, 123),
	}
	stateValue := bssReportDefinitionUnitValue(objectType, mergeValues(identity, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	}))
	planValue := bssReportDefinitionUnitValue(objectType, mergeValues(identity, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "200"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	}))
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	if got := setForm.Get("FundAccountId"); got != "123" {
		t.Fatalf("set FundAccountId = %q, want 123", got)
	}
	if got := setForm.Get("ThresholdAmount"); got != "200" {
		t.Fatalf("set ThresholdAmount = %q, want 200", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != "123" {
		t.Fatalf("id = %q, want the unchanged identity", got)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "200" {
		t.Fatalf("threshold_amount = %q, want the planned value", got)
	}
}

// TestUnitBssOpenApiFundAccountAlarmUpdateFailsWhenReadBackFails verifies
// that an update is not reported as a success when the read-back fails after
// the service confirmed the Set with Data=true: reporting success would
// persist the planned values without any confirmation. The error leaves the
// prior state of the resource in place, which still tracks the alarm.
func TestUnitBssOpenApiFundAccountAlarmUpdateFailsWhenReadBackFails(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "SetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	identity := map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id": tftypes.NewValue(tftypes.Number, 123),
	}
	stateValue := bssReportDefinitionUnitValue(objectType, mergeValues(identity, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	}))
	planValue := bssReportDefinitionUnitValue(objectType, mergeValues(identity, map[string]tftypes.Value{
		"threshold_amount": tftypes.NewValue(tftypes.String, "200"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	}))
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Update must report the failed read-back, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "Data=true") || !strings.Contains(fmt.Sprint(resp.Diagnostics), "reading the alarm back failed") {
		t.Fatalf("Update diagnostics = %v, want the Data=true confirmation and the failed read-back", resp.Diagnostics)
	}
	if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != "100" {
		t.Fatalf("threshold_amount = %q, want the prior state the update error leaves in place", got)
	}
}

// TestUnitBssOpenApiFundAccountAlarmDeleteToleratesAlreadyCancelled verifies
// the delete reconcile of a refused Cancel: the alarm reads back disabled, so
// an alarm that vanished outside of the apply does not pin the resource in
// state forever.
func TestUnitBssOpenApiFundAccountAlarmDeleteToleratesAlreadyCancelled(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CancelFundAccountLowAvailableAmountAlarm":
			return http.StatusBadRequest, map[string]interface{}{"Code": "AlarmNotExists", "Message": "no alarm"}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"AlarmEnabled": false}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v, want the already-cancelled alarm to be tolerated", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmDeleteFailsWhenStillEnabled verifies that
// an unconfirmed Cancel whose read-back still answers an enabled alarm is
// reported instead of dropping a resource whose alarm survives.
func TestUnitBssOpenApiFundAccountAlarmDeleteFailsWhenStillEnabled(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CancelFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100",
			}
		default:
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "owner"),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Delete must report the unconfirmed cancel, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "CancelFundAccountLowAvailableAmountAlarm") {
		t.Fatalf("Delete diagnostics = %v, want the original cancel error", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmDeleteFailsWhenConfirmReadFails verifies
// that a cancel the service confirms with Data=true is re-verified with one
// read, and that a read-back which fails fails the delete: reporting a
// successful delete would remove the resource from state and promise a next
// refresh that never happens, so an alarm that survived the confirmed cancel
// would be unmanaged. The failed delete keeps the resource in state for the
// next apply to retry.
func TestUnitBssOpenApiFundAccountAlarmDeleteFailsWhenConfirmReadFails(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CancelFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Delete must report the failed confirm read, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "Data=true") || !strings.Contains(fmt.Sprint(resp.Diagnostics), "retried on the next apply") {
		t.Fatalf("Delete diagnostics = %v, want the Data=true confirmation and the retry guidance", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmDeleteRetriesTransientRequestTimeout
// verifies that the CRM-contract transient RequestTimeout answer of the
// cancel — a decoded 400 with Code "RequestTimeout" — is retried instead of
// failing the delete on the first response: the replay converges, because
// Cancel removes the whole alarm, so a replay after a commit is the same
// absence as a first application.
func TestUnitBssOpenApiFundAccountAlarmDeleteRetriesTransientRequestTimeout(t *testing.T) {
	cancelCalls := 0
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CancelFundAccountLowAvailableAmountAlarm":
			cancelCalls++
			if cancelCalls == 1 {
				return http.StatusBadRequest, map[string]interface{}{"Code": "RequestTimeout", "Message": "try again"}
			}
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"AlarmEnabled": false}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v, want the transient RequestTimeout to be retried", resp.Diagnostics)
	}
	if cancelCalls != 2 {
		t.Fatalf("CancelFundAccountLowAvailableAmountAlarm was sent %d times, want the retried cancel to reach the service twice", cancelCalls)
	}
}

// TestUnitBssOpenApiFundAccountAlarmDeleteToleratesAbsentDataWhenDisabled
// verifies that a cancel the service answers without an explicit Data=true
// is reconciled with one read: the alarm reads back disabled, so the absence
// is confirmed and the delete ends without an error.
func TestUnitBssOpenApiFundAccountAlarmDeleteToleratesAbsentDataWhenDisabled(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CancelFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"AlarmEnabled": false}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete returned diagnostics: %v, want the confirmed absence to end the delete", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmDeleteFailsWhenUnconfirmedAndReadFails
// verifies that a cancel the service answers without an explicit Data=true
// does not end the delete when the confirm read fails too: reporting success
// would promise a next refresh that never happens after a delete, so the
// delete fails and the resource stays in state for the next apply to retry.
func TestUnitBssOpenApiFundAccountAlarmDeleteFailsWhenUnconfirmedAndReadFails(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CancelFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusInternalServerError, map[string]interface{}{"Code": "InternalError", "Message": "try again"}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Delete must report the unconfirmed cancel with the failed confirm read, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "Data=true") {
		t.Fatalf("Delete diagnostics = %v, want the missing Data=true confirmation", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmDeleteFailsWhenStillEnabledAfterConfirm
// verifies that a cancel the service confirms with Data=true is reported when
// the alarm still reads back enabled: the confirmation is contradicted, and
// the next apply retries the cancel instead of dropping a resource whose alarm
// survives.
func TestUnitBssOpenApiFundAccountAlarmDeleteFailsWhenStillEnabledAfterConfirm(t *testing.T) {
	client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
		switch action {
		case "CancelFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{"Data": true}
		case "GetFundAccountLowAvailableAmountAlarm":
			return http.StatusOK, map[string]interface{}{
				"AlarmEnabled": true, "ThresholdAmount": "100",
			}
		default:
			t.Errorf("unexpected action %q", action)
			return http.StatusOK, map[string]interface{}{}
		}
	})
	r := bssFundAccountAlarmUnitResource(t, client)
	resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
	stateValue := bssReportDefinitionUnitValue(objectType, map[string]tftypes.Value{
		"id":               tftypes.NewValue(tftypes.String, "123"),
		"fund_account_id":  tftypes.NewValue(tftypes.Number, 123),
		"threshold_amount": tftypes.NewValue(tftypes.String, "100"),
		"alarm_enabled":    tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatalf("Delete must report the contradicted cancel, diagnostics: %v", resp.Diagnostics)
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "Data=true") {
		t.Fatalf("Delete diagnostics = %v, want the contradicted Data=true answer", resp.Diagnostics)
	}
}

// TestUnitBssOpenApiFundAccountAlarmImportReadRestoresScope verifies both
// import forms: `owner` imports the alarm of the fund account owned by the
// calling account, and a fund account ID imports the alarm of that account
// with the address the first Read re-sends.
func TestUnitBssOpenApiFundAccountAlarmImportReadRestoresScope(t *testing.T) {
	cases := []struct {
		name            string
		importId        string
		wantFundAccount string
	}{
		{name: "owner", importId: "owner", wantFundAccount: ""},
		{name: "fund account id", importId: "123", wantFundAccount: "123"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			getForm := url.Values{}
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				if action != "GetFundAccountLowAvailableAmountAlarm" {
					t.Errorf("unexpected action %q", action)
					return http.StatusOK, map[string]interface{}{}
				}
				getForm = form
				return http.StatusOK, map[string]interface{}{
					"AlarmEnabled": true, "ThresholdAmount": "100",
				}
			})
			r := bssFundAccountAlarmUnitResource(t, client)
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
			if got := bssReportDefinitionUnitStateString(t, importResp.State, "id"); got != c.importId {
				t.Fatalf("imported id = %q, want %q", got, c.importId)
			}

			readResp := &fwresource.ReadResponse{State: importResp.State}
			r.Read(context.Background(), fwresource.ReadRequest{State: importResp.State}, readResp)

			if readResp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %v", readResp.Diagnostics)
			}
			if got := getForm.Get("FundAccountId"); got != c.wantFundAccount {
				t.Fatalf("Read sent FundAccountId %q, want %q", got, c.wantFundAccount)
			}
			if got := bssReportDefinitionUnitStateString(t, readResp.State, "threshold_amount"); got != "100" {
				t.Fatalf("imported threshold_amount = %q, want the service value", got)
			}
			if !bssFundAccountAlarmUnitStateBool(t, readResp.State, "alarm_enabled") {
				t.Fatalf("imported alarm_enabled = false, want true")
			}
		})
	}
}

func TestUnitBssOpenApiFundAccountAlarmRejectsInvalidImportIDs(t *testing.T) {
	for _, id := range []string{"", "not-a-number", "0", "-1", "1.5", "Owner", "123:456"} {
		t.Run(id, func(t *testing.T) {
			calls := 0
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				calls++
				return http.StatusOK, map[string]interface{}{}
			})
			r := bssFundAccountAlarmUnitResource(t, client)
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

// TestUnitBssOpenApiFundAccountAlarmReadRejectsInvalidStateID verifies that a
// state ID that is neither `owner` nor a fund account ID fails before any API
// call, instead of addressing an arbitrary fund account.
func TestUnitBssOpenApiFundAccountAlarmReadRejectsInvalidStateID(t *testing.T) {
	cases := []struct {
		name    string
		stateId string
	}{
		{name: "null id"},
		{name: "malformed id", stateId: "not-a-number"},
		{name: "zero id", stateId: "0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				calls++
				return http.StatusOK, map[string]interface{}{}
			})
			r := bssFundAccountAlarmUnitResource(t, client)
			resourceSchema, objectType := bssReportDefinitionUnitSchema(t, r)
			overrides := map[string]tftypes.Value{}
			if c.stateId != "" {
				overrides["id"] = tftypes.NewValue(tftypes.String, c.stateId)
			}
			stateValue := bssReportDefinitionUnitValue(objectType, overrides)
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics = %v, want an invalid-state-ID error", resp.Diagnostics)
			}
			if calls != 0 {
				t.Fatalf("invalid state ID reached the API %d times", calls)
			}
		})
	}
}

func bssFundAccountAlarmUnitDataSource(t *testing.T, client *tfclient.AliyunClient) fwdatasource.DataSource {
	t.Helper()
	d := bssopenapi.NewBssOpenApiFundAccountAlarmDataSource()
	configurable, ok := d.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", d)
	}
	var resp fwdatasource.ConfigureResponse
	configurable.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", resp.Diagnostics)
	}
	return d
}

// TestUnitBssOpenApiFundAccountAlarmDataSourceReflectsTheServiceState verifies
// the two answers the data source distinguishes: an enabled alarm returns its
// threshold, and a fund account without an alarm returns alarm_enabled=false
// with a null threshold instead of failing.
func TestUnitBssOpenApiFundAccountAlarmDataSourceReflectsTheServiceState(t *testing.T) {
	cases := []struct {
		name            string
		withFundAccount bool
		enabled         bool
		threshold       string
		wantId          string
	}{
		{name: "enabled alarm of the owner fund account", enabled: true, threshold: "100", wantId: "owner"},
		{name: "no alarm of an addressed fund account", withFundAccount: true, wantId: "123"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := bssReportDefinitionUnitClient(t, func(action string, form url.Values) (int, interface{}) {
				if action != "GetFundAccountLowAvailableAmountAlarm" {
					t.Errorf("unexpected action %q", action)
					return http.StatusOK, map[string]interface{}{}
				}
				return http.StatusOK, map[string]interface{}{"AlarmEnabled": c.enabled, "ThresholdAmount": c.threshold}
			})
			d := bssFundAccountAlarmUnitDataSource(t, client)
			var schemaResp fwdatasource.SchemaResponse
			d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("building schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
			}
			configOverrides := map[string]tftypes.Value{}
			if c.withFundAccount {
				configOverrides["fund_account_id"] = tftypes.NewValue(tftypes.Number, 123)
			}
			configValue := bssReportDefinitionUnitValue(objectType, configOverrides)
			resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: bssReportDefinitionUnitValue(objectType, nil)}}

			d.Read(context.Background(), fwdatasource.ReadRequest{
				Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue},
			}, resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
			}
			if got := bssReportDefinitionUnitStateString(t, resp.State, "id"); got != c.wantId {
				t.Fatalf("id = %q, want %q", got, c.wantId)
			}
			if got := bssFundAccountAlarmUnitStateBool(t, resp.State, "alarm_enabled"); got != c.enabled {
				t.Fatalf("alarm_enabled = %t, want %t", got, c.enabled)
			}
			if got := bssReportDefinitionUnitStateString(t, resp.State, "threshold_amount"); got != c.threshold {
				t.Fatalf("threshold_amount = %q, want %q", got, c.threshold)
			}
		})
	}
}

func mergeValues(groups ...map[string]tftypes.Value) map[string]tftypes.Value {
	merged := map[string]tftypes.Value{}
	for _, group := range groups {
		for name, value := range group {
			merged[name] = value
		}
	}
	return merged
}
