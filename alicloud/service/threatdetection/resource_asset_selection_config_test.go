package threatdetection_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sort"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test ThreatDetection AssetSelectionConfig. >>> Resource test cases, automatically generated.
// Case AssetSelectionConfig 9090
// lintignore: AT001
func TestAccAliCloudThreatDetectionAssetSelectionConfig_basic9090(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_asset_selection_config.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionAssetSelectionConfigMap9090)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionAssetSelectionConfig")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetection%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionAssetSelectionConfigBasicDependence9090)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"business_type": "agentlesss_vul_white_1",
					"target_type":   "instance",
					"platform":      "all",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"business_type": "agentlesss_vul_white_1",
						"target_type":   "instance",
						"platform":      "all",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AlicloudThreatDetectionAssetSelectionConfigMap9090 = map[string]string{}

func AlicloudThreatDetectionAssetSelectionConfigBasicDependence9090(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Test ThreatDetection AssetSelectionConfig. <<< Resource test cases, automatically generated.

// lintignore: AT001
func TestAccAliCloudThreatDetectionAssetSelectionConfig_completeResourceDirectoryAccount(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("resource directory acceptance test requires explicit acceptance-test opt-in")
	}
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring provider for resource directory member discovery: %v", diagnostics)
		}
	}
	memberAccountId := testAccThreatDetectionAssetSelectionConfigRequireMemberAccount(t, acctest.Provider.Meta().(*client.AliyunClient))
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_asset_selection_config.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudThreatDetectionAssetSelectionConfigMapResourceDirectoryAccount)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionAssetSelectionConfig")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccthreatdetection%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionAssetSelectionConfigBasicDependence9090)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"business_type":                 "agentlesss_vul_white_1",
					"target_type":                   "instance",
					"platform":                      "all",
					"resource_directory_account_id": memberAccountId,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"business_type":                 "agentlesss_vul_white_1",
						"target_type":                   "instance",
						"platform":                      "all",
						"resource_directory_account_id": memberAccountId,
					}),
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

var AliCloudThreatDetectionAssetSelectionConfigMapResourceDirectoryAccount = map[string]string{}

func testAccThreatDetectionAssetSelectionConfigRequireMemberAccount(t *testing.T, apiClient *client.AliyunClient) string {
	t.Helper()
	response, err := apiClient.RpcPost("Sas", "2018-12-03", "DescribeMonitorAccounts", nil, map[string]interface{}{}, false)
	if err != nil {
		t.Skipf("skipping the test case because monitored member accounts are unavailable: %v", err)
	}
	accounts, ok := response["AccountIdInfos"].([]interface{})
	if !ok || len(accounts) == 0 {
		t.Skip("skipping the test case because the resource directory has no monitored member account")
	}
	monitored := make(map[string]struct{})
	for _, item := range accounts {
		account, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if accountId, ok := account["AccountId"].(string); ok && accountId != "" {
			monitored[accountId] = struct{}{}
		}
	}
	if len(monitored) == 0 {
		t.Skip("skipping the test case because the resource directory has no monitored member account")
	}

	request := map[string]interface{}{
		"PageNumber": 1,
		"PageSize":   100,
	}
	accountIds := make([]string, 0)
	for {
		response, err := apiClient.RpcPost("ResourceDirectoryMaster", "2022-04-19", "ListAccounts", nil, request, true)
		if err != nil {
			t.Skipf("skipping the test case because the resource directory accounts are unavailable: %v", err)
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
			if status, ok := account["Status"].(string); !ok || status != "CreateSuccess" {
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

func TestUnitThreatDetectionAssetSelectionConfigResourceDirectoryAccountIDValidation(t *testing.T) {
	assetSelectionConfig := acctest.Provider.ResourcesMap["alicloud_threat_detection_asset_selection_config"]
	field, ok := assetSelectionConfig.Schema["resource_directory_account_id"]
	if !ok {
		t.Fatal("resource_directory_account_id is missing from the resource schema")
	}
	if !field.Optional || !field.ForceNew || field.Required || field.Computed || field.Type != schema.TypeString {
		t.Fatalf("resource_directory_account_id schema = {Optional:%t Required:%t Computed:%t ForceNew:%t Type:%v}, want Optional ForceNew TypeString", field.Optional, field.Required, field.Computed, field.ForceNew, field.Type)
	}
	validate := field.ValidateFunc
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
	businessTypeValidate := assetSelectionConfig.Schema["business_type"].ValidateFunc
	if _, errors := businessTypeValidate("agentlesss_vul_white_1", "business_type"); len(errors) > 0 {
		t.Fatalf("business_type validation rejected a value without the ID separator: %v", errors)
	}
	if _, errors := businessTypeValidate("agentlesss_vul_white_1:1276085894171234", "business_type"); len(errors) == 0 {
		t.Fatal("business_type validation accepted the ID separator")
	}
}

func TestUnitThreatDetectionAssetSelectionConfigResourceDirectoryAccountIDWire(t *testing.T) {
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
				case "CreateAssetSelectionConfig":
					return 200, map[string]interface{}{"Data": map[string]interface{}{"SelectionKey": "key-1"}}
				case "GetAssetSelectionConfig":
					return 200, map[string]interface{}{"Data": map[string]interface{}{
						"BusinessType": "agentlesss_vul_white_1", "TargetType": "instance", "Platform": "all",
					}}
				default:
					t.Errorf("unexpected Action %q", action)
					return 400, map[string]interface{}{}
				}
			})
			assetSelectionConfig := acctest.Provider.ResourcesMap["alicloud_threat_detection_asset_selection_config"]
			config := map[string]interface{}{
				"business_type": "agentlesss_vul_white_1",
				"target_type":   "instance",
				"platform":      "all",
			}
			if tc.accountId != "" {
				config["resource_directory_account_id"] = tc.accountId
			}
			d := schema.TestResourceDataRaw(t, assetSelectionConfig.Schema, config)
			if err := assetSelectionConfig.Create(d, apiClient); err != nil {
				t.Fatalf("creating AssetSelectionConfig: %v", err)
			}
			wantID := "agentlesss_vul_white_1"
			if tc.accountId != "" {
				wantID = wantID + ":" + tc.accountId
			}
			if got := d.Id(); got != wantID {
				t.Fatalf("resource ID = %q, want %q", got, wantID)
			}
			createForms := recorder.formsByAction("CreateAssetSelectionConfig")
			if len(createForms) != 1 {
				t.Fatalf("CreateAssetSelectionConfig requests = %d, want 1", len(createForms))
			}
			values, present := createForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && present {
				t.Fatalf("CreateAssetSelectionConfig sent ResourceDirectoryAccountId when omitted: %v", values)
			}
			if tc.accountId != "" && (len(values) != 1 || values[0] != tc.accountId) {
				t.Fatalf("CreateAssetSelectionConfig ResourceDirectoryAccountId = %v, want %q", values, tc.accountId)
			}
			getForms := recorder.formsByAction("GetAssetSelectionConfig")
			if len(getForms) != 1 {
				t.Fatalf("GetAssetSelectionConfig requests = %d, want 1", len(getForms))
			}
			getValues, getPresent := getForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && getPresent {
				t.Fatalf("GetAssetSelectionConfig sent ResourceDirectoryAccountId when omitted: %v", getValues)
			}
			if tc.accountId != "" && (len(getValues) != 1 || getValues[0] != tc.accountId) {
				t.Fatalf("GetAssetSelectionConfig ResourceDirectoryAccountId = %v, want %q", getValues, tc.accountId)
			}
		})
	}
}

func TestUnitThreatDetectionAssetSelectionConfigResourceDirectoryAccountIDImportID(t *testing.T) {
	resourceSchema := acctest.Provider.ResourcesMap["alicloud_threat_detection_asset_selection_config"]
	for _, tc := range []struct {
		name      string
		raw       string
		wantID    string
		wantType  string
		wantScope interface{}
	}{
		{name: "plain business type", raw: "agentlesss_vul_white_1", wantID: "agentlesss_vul_white_1", wantType: "agentlesss_vul_white_1", wantScope: ""},
		{name: "scoped business type", raw: "agentlesss_vul_white_1:1276085894171234", wantID: "agentlesss_vul_white_1:1276085894171234", wantType: "agentlesss_vul_white_1", wantScope: "1276085894171234"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceSchema.Schema, map[string]interface{}{})
			d.SetId(tc.raw)
			imported, err := resourceSchema.Importer.StateContext(context.Background(), d, nil)
			if err != nil {
				t.Fatalf("importing %q: %v", tc.raw, err)
			}
			if len(imported) != 1 || imported[0].Id() != tc.wantID {
				t.Fatalf("imported id for %q = %q, want %q", tc.raw, imported[0].Id(), tc.wantID)
			}
			if got := imported[0].Get("business_type"); got != tc.wantType {
				t.Fatalf("business_type for %q = %v, want %v", tc.raw, got, tc.wantType)
			}
			if got := imported[0].Get("resource_directory_account_id"); got != tc.wantScope {
				t.Fatalf("resource_directory_account_id for %q = %v, want %v", tc.raw, got, tc.wantScope)
			}
		})
	}

	for _, raw := range []string{"", "agentlesss_vul_white_1:", ":1276085894171234", "agentlesss_vul_white_1:abc", "agentlesss_vul_white_1:01", "agentlesss_vul_white_1:+1", "agentlesss_vul_white_1:0", "agentlesss_vul_white_1:-1", "agentlesss_vul_white_1:9223372036854775808", "agentlesss_vul_white_1:key-1:instance:all"} {
		invalid := schema.TestResourceDataRaw(t, resourceSchema.Schema, map[string]interface{}{})
		invalid.SetId(raw)
		if _, err := resourceSchema.Importer.StateContext(context.Background(), invalid, nil); err == nil {
			t.Fatalf("import id %q accepted, want error", raw)
		}
	}
}
