package threatdetection_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// NOTE: Test depends on data source or hardcoded are not stable and may fail at any time

// Test ThreatDetection CycleTask. >>> Resource test cases, automatically generated.
// Case CycleTask 10574
func TestAccAliCloudThreatDetectionCycleTask_basic10574(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_cycle_task.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionCycleTaskMap10574)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionCycleTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetection%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionCycleTaskBasicDependence10574)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"target_end_time":   "6",
					"task_name":         "VIRUS_VUL_SCHEDULE_SCAN",
					"task_type":         "VIRUS_VUL_SCHEDULE_SCAN",
					"param":             "{\\\"targetInfo\\\":[{\\\"name\\\":\\\"未分组\\\",\\\"type\\\":\\\"groupId\\\",\\\"target\\\":10358625},{\\\"name\\\":\\\"test\\\",\\\"type\\\":\\\"groupId\\\",\\\"target\\\":12206415}]}",
					"first_date_str":    "1650556800000",
					"interval_period":   "7",
					"enable":            "1",
					"target_start_time": "0",
					"source":            "console_batch",
					"period_unit":       "day",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_end_time":   acctest.CHECKSET,
						"task_name":         "VIRUS_VUL_SCHEDULE_SCAN",
						"task_type":         "VIRUS_VUL_SCHEDULE_SCAN",
						"param":             acctest.CHECKSET,
						"first_date_str":    acctest.CHECKSET,
						"interval_period":   acctest.CHECKSET,
						"enable":            acctest.CHECKSET,
						"target_start_time": acctest.CHECKSET,
						"source":            "console_batch",
						"period_unit":       "day",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"target_end_time":   "12",
					"param":             "{\\\"targetInfo\\\": [{\\\"name\\\":\\\"未分组\\\",\\\"type\\\":\\\"groupId\\\",\\\"target\\\":10358625}]}",
					"first_date_str":    "1664380800000",
					"interval_period":   "14",
					"enable":            "0",
					"target_start_time": "6",
					"period_unit":       "hour",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_end_time":   "12",
						"param":             acctest.CHECKSET,
						"first_date_str":    acctest.CHECKSET,
						"interval_period":   acctest.CHECKSET,
						"enable":            "0",
						"target_start_time": "6",
						"period_unit":       "hour",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"source"},
			},
		},
	})
}

var AlicloudThreatDetectionCycleTaskMap10574 = map[string]string{}

func AlicloudThreatDetectionCycleTaskBasicDependence10574(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}`, name)
}

// Test ThreatDetection CycleTask. <<< Resource test cases, automatically generated.

func TestUnitThreatDetectionCycleTaskResourceDirectoryAccountIDValidation(t *testing.T) {
	cycleTask := acctest.Provider.ResourcesMap["alicloud_threat_detection_cycle_task"]
	validate := cycleTask.Schema["resource_directory_account_id"].ValidateFunc
	for _, tc := range []struct {
		value   string
		wantErr bool
	}{
		{value: "1276085894171234"},
		{value: "2147483648"},
		{value: "9223372036854775807"},
		{value: "9223372036854775808", wantErr: true},
		{value: "", wantErr: true},
		{value: "0", wantErr: true},
		{value: "-1", wantErr: true},
		{value: "01", wantErr: true},
		{value: "+1", wantErr: true},
		{value: "not-a-number", wantErr: true},
	} {
		t.Run(tc.value, func(t *testing.T) {
			_, errors := validate(tc.value, "resource_directory_account_id")
			if len(errors) > 0 != tc.wantErr {
				t.Fatalf("validation errors = %v, wantErr %t", errors, tc.wantErr)
			}
		})
	}
}

func TestUnitThreatDetectionCycleTaskResourceDirectoryAccountIDCRUDWire(t *testing.T) {
	for _, tc := range []struct {
		name      string
		accountId string
	}{
		{name: "configured", accountId: "1276085894171234"},
		{name: "omitted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := unknownThreatDetectStrategyTestClient(t, func(action string, form url.Values) (int, interface{}) {
				switch action {
				case "CreateCycleTask":
					return 200, map[string]interface{}{"ConfigId": "ct-config-1"}
				case "DescribeCycleTaskList":
					return 200, map[string]interface{}{"CycleScheduleResponseList": []interface{}{map[string]interface{}{
						"ConfigId": "ct-config-1", "TaskName": "VIRUS_VUL_SCHEDULE_SCAN", "TaskType": "VIRUS_VUL_SCHEDULE_SCAN",
						"IntervalPeriod": 7, "FirstDateStr": "1650556800000", "Param": "{}", "PeriodUnit": "day",
						"TargetStartTime": 0, "TargetEndTime": 6, "Enable": 1,
					}}}
				case "ModifyCycleTask":
					return 200, map[string]interface{}{}
				case "DeleteCycleTask":
					return 200, map[string]interface{}{}
				default:
					t.Errorf("unexpected Action %q", action)
					return 400, map[string]interface{}{}
				}
			})
			cycleTask := acctest.Provider.ResourcesMap["alicloud_threat_detection_cycle_task"]
			config := map[string]interface{}{
				"enable":            "1",
				"first_date_str":    "1650556800000",
				"interval_period":   "7",
				"param":             "{}",
				"period_unit":       "day",
				"target_end_time":   "6",
				"target_start_time": "0",
				"task_name":         "VIRUS_VUL_SCHEDULE_SCAN",
				"task_type":         "VIRUS_VUL_SCHEDULE_SCAN",
			}
			if tc.accountId != "" {
				config["resource_directory_account_id"] = tc.accountId
			}
			d := schema.TestResourceDataRaw(t, cycleTask.Schema, config)
			if err := cycleTask.Create(d, apiClient); err != nil {
				t.Fatalf("creating CycleTask: %v", err)
			}
			createForms := recorder.formsByAction("CreateCycleTask")
			if len(createForms) != 1 {
				t.Fatalf("CreateCycleTask requests = %d, want 1", len(createForms))
			}
			values, present := createForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && present {
				t.Fatalf("ResourceDirectoryAccountId was sent when omitted: %v", values)
			}
			if tc.accountId != "" && (len(values) != 1 || values[0] != tc.accountId) {
				t.Fatalf("ResourceDirectoryAccountId = %v, want %q", values, tc.accountId)
			}
			describeForms := recorder.formsByAction("DescribeCycleTaskList")
			if len(describeForms) == 0 {
				t.Fatalf("DescribeCycleTaskList requests = 0, want at least 1")
			}
			for _, form := range describeForms {
				if form.Get("ConfigId") != "ct-config-1" {
					t.Fatalf("DescribeCycleTaskList ConfigId = %q, want ct-config-1", form.Get("ConfigId"))
				}
				describeValues, describePresent := form["ResourceDirectoryAccountId"]
				if tc.accountId == "" && describePresent {
					t.Fatalf("DescribeCycleTaskList sent ResourceDirectoryAccountId when omitted: %v", describeValues)
				}
				if tc.accountId != "" && (len(describeValues) != 1 || describeValues[0] != tc.accountId) {
					t.Fatalf("DescribeCycleTaskList ResourceDirectoryAccountId = %v, want %q", describeValues, tc.accountId)
				}
			}
			if got := fmt.Sprint(d.Get("resource_directory_account_id")); got != tc.accountId {
				t.Fatalf("state resource_directory_account_id = %q, want %q", got, tc.accountId)
			}
			if err := cycleTask.Update(d, apiClient); err != nil {
				t.Fatalf("updating CycleTask: %v", err)
			}
			updateForms := recorder.formsByAction("ModifyCycleTask")
			if len(updateForms) != 1 {
				t.Fatalf("ModifyCycleTask requests = %d, want 1", len(updateForms))
			}
			updateValues, updatePresent := updateForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && updatePresent {
				t.Fatalf("ModifyCycleTask sent ResourceDirectoryAccountId when omitted: %v", updateValues)
			}
			if tc.accountId != "" && (len(updateValues) != 1 || updateValues[0] != tc.accountId) {
				t.Fatalf("ModifyCycleTask ResourceDirectoryAccountId = %v, want %q", updateValues, tc.accountId)
			}
			if err := cycleTask.Delete(d, apiClient); err != nil {
				t.Fatalf("deleting CycleTask: %v", err)
			}
			deleteForms := recorder.formsByAction("DeleteCycleTask")
			if len(deleteForms) != 1 {
				t.Fatalf("DeleteCycleTask requests = %d, want 1", len(deleteForms))
			}
			deleteValues, deletePresent := deleteForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && deletePresent {
				t.Fatalf("DeleteCycleTask sent ResourceDirectoryAccountId when omitted: %v", deleteValues)
			}
			if tc.accountId != "" && (len(deleteValues) != 1 || deleteValues[0] != tc.accountId) {
				t.Fatalf("DeleteCycleTask ResourceDirectoryAccountId = %v, want %q", deleteValues, tc.accountId)
			}
		})
	}
}

func TestUnitThreatDetectionCycleTaskResourceDirectoryAccountIDImportID(t *testing.T) {
	cycleTask := acctest.Provider.ResourcesMap["alicloud_threat_detection_cycle_task"]
	d := schema.TestResourceDataRaw(t, cycleTask.Schema, map[string]interface{}{})
	d.SetId("ct-config-1:1276085894171234")
	imported, err := cycleTask.Importer.StateContext(context.Background(), d, nil)
	if err != nil {
		t.Fatalf("importing composite id: %v", err)
	}
	if len(imported) != 1 || imported[0].Id() != "ct-config-1" {
		t.Fatalf("imported id = %q, want ct-config-1", imported[0].Id())
	}
	if got := imported[0].Get("resource_directory_account_id"); got != "1276085894171234" {
		t.Fatalf("resource_directory_account_id = %v, want 1276085894171234", got)
	}

	plain := schema.TestResourceDataRaw(t, cycleTask.Schema, map[string]interface{}{})
	plain.SetId("ct-config-1")
	importedPlain, err := cycleTask.Importer.StateContext(context.Background(), plain, nil)
	if err != nil {
		t.Fatalf("importing plain id: %v", err)
	}
	if importedPlain[0].Id() != "ct-config-1" || importedPlain[0].Get("resource_directory_account_id") != "" {
		t.Fatalf("plain import = id %q attr %v", importedPlain[0].Id(), importedPlain[0].Get("resource_directory_account_id"))
	}

	for _, raw := range []string{"ct-config-1:", ":1276085894171234", "ct-config-1:abc", "ct-config-1:01", "ct-config-1:+1", "ct-config-1:0", "ct-config-1:-1", "ct-config-1:9223372036854775808"} {
		invalid := schema.TestResourceDataRaw(t, cycleTask.Schema, map[string]interface{}{})
		invalid.SetId(raw)
		if _, err := cycleTask.Importer.StateContext(context.Background(), invalid, nil); err == nil {
			t.Fatalf("import id %q accepted, want error", raw)
		}
	}
}

func TestAccAliCloudThreatDetectionCycleTask_completeResourceDirectoryAccount(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("resource directory acceptance test requires explicit acceptance-test opt-in")
	}
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring provider for resource directory member discovery: %v", diagnostics)
		}
	}
	memberAccountId := testAccThreatDetectionCycleTaskRequireMemberAccount(t, acctest.Provider.Meta().(*client.AliyunClient))
	param := "{\\\"targetInfo\\\":[{\\\"name\\\":\\\"未分组\\\",\\\"type\\\":\\\"groupId\\\",\\\"target\\\":10358625}]}"
	altAccountId := testAccThreatDetectionCycleTaskAlternateAccountId(t, memberAccountId)
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_cycle_task.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudThreatDetectionCycleTaskMapResourceDirectoryAccount)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionCycleTask", "resource_directory_account_id")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetection%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionCycleTaskBasicDependence10574)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"target_end_time":               "6",
					"task_name":                     "VIRUS_VUL_SCHEDULE_SCAN",
					"task_type":                     "VIRUS_VUL_SCHEDULE_SCAN",
					"param":                         param,
					"first_date_str":                "1650556800000",
					"interval_period":               "7",
					"enable":                        "1",
					"target_start_time":             "0",
					"period_unit":                   "day",
					"resource_directory_account_id": memberAccountId,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_end_time":               acctest.CHECKSET,
						"task_name":                     "VIRUS_VUL_SCHEDULE_SCAN",
						"task_type":                     "VIRUS_VUL_SCHEDULE_SCAN",
						"param":                         acctest.CHECKSET,
						"first_date_str":                acctest.CHECKSET,
						"interval_period":               acctest.CHECKSET,
						"enable":                        acctest.CHECKSET,
						"target_start_time":             acctest.CHECKSET,
						"period_unit":                   "day",
						"resource_directory_account_id": memberAccountId,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs := s.RootModule().Resources[resourceId]
					return fmt.Sprintf("%s:%s", rs.Primary.ID, rs.Primary.Attributes["resource_directory_account_id"]), nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"target_end_time":   "12",
					"interval_period":   "14",
					"enable":            "0",
					"target_start_time": "6",
					"period_unit":       "hour",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"target_end_time":               "12",
						"interval_period":               "14",
						"enable":                        "0",
						"target_start_time":             "6",
						"period_unit":                   "hour",
						"resource_directory_account_id": memberAccountId,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs := s.RootModule().Resources[resourceId]
					return fmt.Sprintf("%s:%s", rs.Primary.ID, rs.Primary.Attributes["resource_directory_account_id"]), nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_directory_account_id": altAccountId,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
		},
	})
}

func testAccThreatDetectionCycleTaskAlternateAccountId(t *testing.T, accountId string) string {
	t.Helper()
	parsed, err := strconv.ParseInt(accountId, 10, 64)
	if err != nil {
		t.Fatalf("parsing member account id %q: %v", accountId, err)
	}
	if parsed == 9223372036854775807 {
		parsed--
	} else {
		parsed++
	}
	return strconv.FormatInt(parsed, 10)
}

func testAccThreatDetectionCycleTaskRequireMemberAccount(t *testing.T, apiClient *client.AliyunClient) string {
	t.Helper()
	response, err := apiClient.RpcPost("Sas", "2018-12-03", "DescribeMonitorAccounts", nil, map[string]interface{}{}, false)
	if err != nil {
		t.Fatalf("listing monitored accounts: %v", err)
	}
	accounts, ok := response["AccountIdInfos"].([]interface{})
	if !ok {
		t.Fatalf("DescribeMonitorAccounts returned no AccountIdInfos array: %v", response)
	}
	if len(accounts) == 0 {
		t.Skip("skipping the test case because the resource directory has no monitored member account")
	}
	monitored := make(map[string]struct{})
	for _, item := range accounts {
		account, ok := item.(map[string]interface{})
		if !ok {
			t.Fatalf("unexpected monitored account entry %T", item)
		}
		if accountId, ok := account["AccountId"].(string); ok && accountId != "" {
			monitored[accountId] = struct{}{}
		}
	}
	if len(monitored) == 0 {
		t.Fatalf("DescribeMonitorAccounts returned no usable AccountId: %v", response)
	}

	request := map[string]interface{}{
		"PageNumber": 1,
		"PageSize":   100,
	}
	accountIds := make([]string, 0)
	for {
		response, err := apiClient.RpcPost("ResourceDirectoryMaster", "2022-04-19", "ListAccounts", nil, request, true)
		if err != nil {
			t.Fatalf("listing resource directory accounts: %v", err)
		}
		resourceDirectory, ok := response["Accounts"].(map[string]interface{})
		if !ok {
			t.Fatalf("unexpected ListAccounts response: %v", response)
		}
		items, ok := resourceDirectory["Account"].([]interface{})
		if !ok && resourceDirectory["Account"] != nil {
			t.Fatalf("unexpected ListAccounts Account payload: %v", resourceDirectory["Account"])
		}
		for _, item := range items {
			account, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if !testAccThreatDetectionCycleTaskMemberStatusUsable(fmt.Sprint(account["Status"])) {
				continue
			}
			accountId, _ := account["AccountId"].(string)
			if _, ok := monitored[accountId]; ok {
				accountIds = append(accountIds, accountId)
			}
		}
		if len(items) < 100 {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}
	if len(accountIds) == 0 {
		t.Skip("skipping the test case because no monitored member account remains in the resource directory")
	}
	sort.Strings(accountIds)
	return accountIds[0]
}

func testAccThreatDetectionCycleTaskMemberStatusUsable(status string) bool {
	return status == "CreateSuccess" || status == "PromoteSuccess" || status == "InviteSuccess"
}

var AliCloudThreatDetectionCycleTaskMapResourceDirectoryAccount = map[string]string{}
