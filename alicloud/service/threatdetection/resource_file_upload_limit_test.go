package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test ThreatDetection FileUploadLimit. >>> Resource test cases, automatically generated.
// Case 4279
// lintignore: AT001
func TestAccAliCloudThreatDetectionFileUploadLimit_basic4279(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_file_upload_limit.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionFileUploadLimitMap4279)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionFileUploadLimit")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionfileuploadlimit%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionFileUploadLimitBasicDependence4279)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"limit": "100",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"limit": "100",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"limit": "120",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"limit": "120",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"limit": "100",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"limit": "100",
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

var AlicloudThreatDetectionFileUploadLimitMap4279 = map[string]string{}

func AlicloudThreatDetectionFileUploadLimitBasicDependence4279(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case 4279  twin
// lintignore: AT001
func TestAccAliCloudThreatDetectionFileUploadLimit_basic4279_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_file_upload_limit.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionFileUploadLimitMap4279)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionFileUploadLimit")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionfileuploadlimit%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionFileUploadLimitBasicDependence4279)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"limit": "120",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"limit": "120",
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

// Test ThreatDetection FileUploadLimit. <<< Resource test cases, automatically generated.

func TestUnitThreatDetectionFileUploadLimitResourceDirectoryAccountIDValidation(t *testing.T) {
	fileUploadLimit := acctest.Provider.ResourcesMap["alicloud_threat_detection_file_upload_limit"]
	attr, ok := fileUploadLimit.Schema["resource_directory_account_id"]
	if !ok {
		t.Fatal("resource_directory_account_id schema attribute is missing")
	}
	if !attr.Optional || !attr.ForceNew {
		t.Fatalf("resource_directory_account_id Optional=%t ForceNew=%t, want Optional and ForceNew", attr.Optional, attr.ForceNew)
	}
	validate := attr.ValidateFunc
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

func TestUnitThreatDetectionFileUploadLimitResourceDirectoryAccountIDReplacement(t *testing.T) {
	fileUploadLimit := acctest.Provider.ResourcesMap["alicloud_threat_detection_file_upload_limit"]
	newState := func() *sdkterraform.InstanceState {
		return &sdkterraform.InstanceState{
			ID: "1234567890123456",
			Attributes: map[string]string{
				"id":                            "1234567890123456",
				"limit":                         "100",
				"resource_directory_account_id": "1276085894171234",
			},
		}
	}
	for _, tc := range []struct {
		name        string
		config      map[string]interface{}
		wantReplace bool
	}{
		{
			name:        "same scope limit change",
			config:      map[string]interface{}{"limit": 120, "resource_directory_account_id": "1276085894171234"},
			wantReplace: false,
		},
		{
			name:        "changed scope",
			config:      map[string]interface{}{"limit": 100, "resource_directory_account_id": "1276085894171235"},
			wantReplace: true,
		},
		{
			name:        "removed scope",
			config:      map[string]interface{}{"limit": 100},
			wantReplace: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diff, err := fileUploadLimit.Diff(context.Background(), newState(), sdkterraform.NewResourceConfigRaw(tc.config), nil)
			if err != nil {
				t.Fatalf("diffing FileUploadLimit: %v", err)
			}
			if diff == nil {
				t.Fatal("diff = nil, want changes")
			}
			if got := diff.RequiresNew(); got != tc.wantReplace {
				t.Fatalf("RequiresNew() = %t, want %t (diff: %#v)", got, tc.wantReplace, diff)
			}
		})
	}
}

func TestUnitThreatDetectionFileUploadLimitResourceDirectoryAccountIDWire(t *testing.T) {
	for _, tc := range []struct {
		name      string
		accountId string
	}{
		{name: "configured", accountId: "1276085894171234"},
		{name: "omitted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiClient, recorder := threatDetectionFileUploadLimitTestClient(t, func(action string, form url.Values) (int, interface{}) {
				switch action {
				case "CreateFileUploadLimit":
					return 200, map[string]interface{}{"RequestId": "create"}
				case "GetFileUploadLimit":
					return 200, map[string]interface{}{"RequestId": "get", "Data": map[string]interface{}{"Limit": 100}}
				case "UpdateFileUploadLimit":
					return 200, map[string]interface{}{"RequestId": "update"}
				default:
					t.Errorf("unexpected Action %q", action)
					return 400, map[string]interface{}{}
				}
			})
			fileUploadLimit := acctest.Provider.ResourcesMap["alicloud_threat_detection_file_upload_limit"]
			config := map[string]interface{}{"limit": 100}
			if tc.accountId != "" {
				config["resource_directory_account_id"] = tc.accountId
			}
			d := schema.TestResourceDataRaw(t, fileUploadLimit.Schema, config)
			if err := fileUploadLimit.Create(d, apiClient); err != nil {
				t.Fatalf("creating FileUploadLimit: %v", err)
			}
			createForms := recorder.formsByAction("CreateFileUploadLimit")
			if len(createForms) != 1 {
				t.Fatalf("CreateFileUploadLimit requests = %d, want 1", len(createForms))
			}
			assertFileUploadLimitResourceDirectoryAccountID(t, "CreateFileUploadLimit", createForms[0], tc.accountId)
			if got := createForms[0].Get("Limit"); got != "100" {
				t.Fatalf("CreateFileUploadLimit Limit = %q, want 100", got)
			}
			if got := d.Id(); got != "1234567890123456" {
				t.Fatalf("resource id = %q, want 1234567890123456", got)
			}
			getForms := recorder.formsByAction("GetFileUploadLimit")
			if len(getForms) != 1 {
				t.Fatalf("GetFileUploadLimit requests after create = %d, want 1", len(getForms))
			}
			assertFileUploadLimitResourceDirectoryAccountID(t, "GetFileUploadLimit", getForms[0], tc.accountId)
			if got := d.Get("limit"); got != 100 {
				t.Fatalf("limit after read = %v, want 100", got)
			}

			fresh := schema.TestResourceDataRaw(t, fileUploadLimit.Schema, map[string]interface{}{})
			fresh.SetId("1234567890123456")
			if tc.accountId != "" {
				if err := fresh.Set("resource_directory_account_id", tc.accountId); err != nil {
					t.Fatalf("setting resource_directory_account_id on fresh state: %v", err)
				}
			}
			if err := fileUploadLimit.Read(fresh, apiClient); err != nil {
				t.Fatalf("reading FileUploadLimit from remote state: %v", err)
			}
			if got := fresh.Get("limit"); got != 100 {
				t.Fatalf("limit read from remote state = %v, want 100", got)
			}
			if got := fresh.Get("resource_directory_account_id"); got != tc.accountId {
				t.Fatalf("resource_directory_account_id after read = %v, want %q", got, tc.accountId)
			}
			getForms = recorder.formsByAction("GetFileUploadLimit")
			if len(getForms) != 2 {
				t.Fatalf("GetFileUploadLimit requests after state read = %d, want 2", len(getForms))
			}
			assertFileUploadLimitResourceDirectoryAccountID(t, "GetFileUploadLimit", getForms[1], tc.accountId)

			if err := fileUploadLimit.Update(d, apiClient); err != nil {
				t.Fatalf("updating FileUploadLimit: %v", err)
			}
			updateForms := recorder.formsByAction("UpdateFileUploadLimit")
			if len(updateForms) != 1 {
				t.Fatalf("UpdateFileUploadLimit requests = %d, want 1", len(updateForms))
			}
			assertFileUploadLimitResourceDirectoryAccountID(t, "UpdateFileUploadLimit", updateForms[0], tc.accountId)
			if got := updateForms[0].Get("Limit"); got != "100" {
				t.Fatalf("UpdateFileUploadLimit Limit = %q, want 100", got)
			}
			getForms = recorder.formsByAction("GetFileUploadLimit")
			if len(getForms) != 3 {
				t.Fatalf("GetFileUploadLimit requests after update = %d, want 3", len(getForms))
			}
			assertFileUploadLimitResourceDirectoryAccountID(t, "GetFileUploadLimit", getForms[2], tc.accountId)
		})
	}
}

func TestUnitThreatDetectionFileUploadLimitResourceDirectoryAccountIDImportID(t *testing.T) {
	fileUploadLimit := acctest.Provider.ResourcesMap["alicloud_threat_detection_file_upload_limit"]
	d := schema.TestResourceDataRaw(t, fileUploadLimit.Schema, map[string]interface{}{})
	d.SetId("1511928242963727:1276085894171234")
	imported, err := fileUploadLimit.Importer.StateContext(context.Background(), d, nil)
	if err != nil {
		t.Fatalf("importing composite id: %v", err)
	}
	if len(imported) != 1 || imported[0].Id() != "1511928242963727" {
		t.Fatalf("imported id = %q, want 1511928242963727", imported[0].Id())
	}
	if got := imported[0].Get("resource_directory_account_id"); got != "1276085894171234" {
		t.Fatalf("resource_directory_account_id = %v, want 1276085894171234", got)
	}

	plain := schema.TestResourceDataRaw(t, fileUploadLimit.Schema, map[string]interface{}{})
	plain.SetId("1511928242963727")
	importedPlain, err := fileUploadLimit.Importer.StateContext(context.Background(), plain, nil)
	if err != nil {
		t.Fatalf("importing plain id: %v", err)
	}
	if importedPlain[0].Id() != "1511928242963727" || importedPlain[0].Get("resource_directory_account_id") != "" {
		t.Fatalf("plain import = id %q attr %v", importedPlain[0].Id(), importedPlain[0].Get("resource_directory_account_id"))
	}

	for _, raw := range []string{"1511928242963727:", ":1276085894171234", "1511928242963727:abc", "1511928242963727:01", "1511928242963727:+1", "1511928242963727:0", "1511928242963727:-1", "1511928242963727:9223372036854775808"} {
		invalid := schema.TestResourceDataRaw(t, fileUploadLimit.Schema, map[string]interface{}{})
		invalid.SetId(raw)
		if _, err := fileUploadLimit.Importer.StateContext(context.Background(), invalid, nil); err == nil {
			t.Fatalf("import id %q accepted, want error", raw)
		}
	}
}

func TestAccAliCloudThreatDetectionFileUploadLimit_completeResourceDirectoryAccount(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("resource directory acceptance test requires explicit acceptance-test opt-in")
	}
	acctest.PreCheck(t)
	if acctest.Provider.Meta() == nil {
		if diagnostics := acctest.Provider.Configure(context.Background(), sdkterraform.NewResourceConfigRaw(map[string]interface{}{})); diagnostics.HasError() {
			t.Fatalf("configuring provider for resource directory member discovery: %v", diagnostics)
		}
	}
	memberAccountId := testAccThreatDetectionFileUploadLimitRequireMemberAccount(t, acctest.Provider.Meta().(*client.AliyunClient))
	restoreLimit := testAccThreatDetectionFileUploadLimitRestoreLimit(t, acctest.Provider.Meta().(*client.AliyunClient), memberAccountId)
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_file_upload_limit.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionFileUploadLimitMapResourceDirectoryAccount)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionFileUploadLimit", "resource_directory_account_id")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionfileuploadlimit%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionFileUploadLimitBasicDependence4279)
	importStep := func() resource.TestStep {
		return resource.TestStep{
			ResourceName:      resourceId,
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: func(s *terraform.State) (string, error) {
				rs := s.RootModule().Resources[resourceId]
				return fmt.Sprintf("%s:%s", rs.Primary.ID, rs.Primary.Attributes["resource_directory_account_id"]), nil
			},
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"limit":                         "200",
					"resource_directory_account_id": memberAccountId,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"limit":                         "200",
						"resource_directory_account_id": memberAccountId,
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"limit": "300",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"limit":                         "300",
						"resource_directory_account_id": memberAccountId,
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"limit": restoreLimit,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"limit":                         restoreLimit,
						"resource_directory_account_id": memberAccountId,
					}),
				),
			},
			importStep(),
		},
	})
}

var AlicloudThreatDetectionFileUploadLimitMapResourceDirectoryAccount = map[string]string{}

func testAccThreatDetectionFileUploadLimitRestoreLimit(t *testing.T, apiClient *client.AliyunClient, memberAccountId string) string {
	t.Helper()
	resourceDirectoryAccountId, err := strconv.ParseInt(memberAccountId, 10, 64)
	if err != nil {
		t.Fatalf("parsing member account id %q: %v", memberAccountId, err)
	}
	response, err := apiClient.RpcPost("Sas", "2018-12-03", "GetFileUploadLimit", nil, map[string]interface{}{"ResourceDirectoryAccountId": resourceDirectoryAccountId}, false)
	if err != nil {
		t.Skipf("skipping the test case because the member account upload limit is unavailable: %v", err)
	}
	data, ok := response["Data"].(map[string]interface{})
	if !ok {
		t.Skip("skipping the test case because the member account upload limit is empty")
	}
	limit, ok := threatDetectionFileUploadLimitIntValue(data["Limit"])
	if !ok || limit < 100 || limit > 10000 {
		return "100"
	}
	return strconv.Itoa(limit)
}

func threatDetectionFileUploadLimitIntValue(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case float64:
		if v != float64(int(v)) {
			return 0, false
		}
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return int(n), true
	case string:
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

func testAccThreatDetectionFileUploadLimitRequireMemberAccount(t *testing.T, apiClient *client.AliyunClient) string {
	t.Helper()
	response, err := apiClient.RpcPost("Sas", "2018-12-03", "DescribeMonitorAccounts", nil, map[string]interface{}{}, false)
	if err != nil {
		t.Skipf("skipping the test case because monitored member accounts are unavailable: %v", err)
	}
	monitored := make(map[string]struct{})
	if accounts, ok := response["AccountIdInfos"].([]interface{}); ok {
		for _, item := range accounts {
			account, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if accountId, ok := account["AccountId"].(string); ok && accountId != "" {
				monitored[accountId] = struct{}{}
			}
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

func assertFileUploadLimitResourceDirectoryAccountID(t *testing.T, action string, form url.Values, want string) {
	t.Helper()
	values, present := form["ResourceDirectoryAccountId"]
	if want == "" {
		if present {
			t.Fatalf("%s sent ResourceDirectoryAccountId when omitted: %v", action, values)
		}
		return
	}
	if !present || len(values) != 1 || values[0] != want {
		t.Fatalf("%s ResourceDirectoryAccountId = %v, want %q", action, values, want)
	}
}

func threatDetectionFileUploadLimitTestClient(t *testing.T, handler func(action string, form url.Values) (int, interface{})) (*client.AliyunClient, *unknownThreatDetectStrategyRecorder) {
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
	cfg := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountId: "1234567890123456", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("sas", endpoint)
	return apiClient, recorder
}
