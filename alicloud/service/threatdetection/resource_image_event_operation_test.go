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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test ThreatDetection ImageEventOperation. >>> Resource test cases, automatically generated.
// Case 4600
func TestAccAliCloudThreatDetectionImageEventOperation_basic4600(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_image_event_operation.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudThreatDetectionImageEventOperationMap4600)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionImageEventOperation")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionimageeventoperation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudThreatDetectionImageEventOperationBasicDependence4600)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"event_type":     "maliciousFile",
					"operation_code": "whitelist",
					"conditions":     "[{\\\"condition\\\":\\\"MD5\\\",\\\"type\\\":\\\"equals\\\",\\\"value\\\":\\\"0083a31cc0083a31ccf7c10367a6e783e\\\"}]",
					"scenarios":      "{\\\"type\\\":\\\"repo\\\",\\\"value\\\":\\\"test/repo-01\\\"}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"event_type":     "maliciousFile",
						"operation_code": "whitelist",
						"conditions":     "[{\"condition\":\"MD5\",\"type\":\"equals\",\"value\":\"0083a31cc0083a31ccf7c10367a6e783e\"}]",
						"scenarios":      "{\"type\":\"repo\",\"value\":\"test/repo-01\"}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"conditions": "[{\\\"condition\\\":\\\"MD5\\\",\\\"type\\\":\\\"equals\\\",\\\"value\\\":\\\"cb1ddb97bad0c443b438e6d013a6de6f\\\"}]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"conditions": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scenarios": "{\\\"type\\\":\\\"default\\\",\\\"value\\\":\\\"\\\"}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scenarios": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"note": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"note": "test",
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

var AliCloudThreatDetectionImageEventOperationMap4600 = map[string]string{
	"source": acctest.CHECKSET,
}

func AliCloudThreatDetectionImageEventOperationBasicDependence4600(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case 4588
func TestAccAliCloudThreatDetectionImageEventOperation_basic4588(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_image_event_operation.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudThreatDetectionImageEventOperationMap4588)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionImageEventOperation")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionimageeventoperation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudThreatDetectionImageEventOperationBasicDependence4588)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"event_type":     "sensitiveFile",
					"operation_code": "whitelist",
					"conditions":     "[{\\\"condition\\\":\\\"MD5\\\",\\\"type\\\":\\\"equals\\\",\\\"value\\\":\\\"0083a31cc0083a31ccf7c10367a6e783e\\\"}]",
					"source":         "agentless",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"event_type":     "sensitiveFile",
						"operation_code": "whitelist",
						"conditions":     "[{\"condition\":\"MD5\",\"type\":\"equals\",\"value\":\"0083a31cc0083a31ccf7c10367a6e783e\"}]",
						"source":         "agentless",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"conditions": "[{\\\"condition\\\":\\\"MD5\\\",\\\"type\\\":\\\"equals\\\",\\\"value\\\":\\\"cb1ddb97bad0c443b438e6d013a6de6f\\\"}]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"conditions": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scenarios": "{\\\"type\\\":\\\"repo\\\",\\\"value\\\":\\\"test/repo-01\\\"}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scenarios": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"note": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"note": "test",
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

var AliCloudThreatDetectionImageEventOperationMap4588 = map[string]string{
	"scenarios": acctest.CHECKSET,
}

func AliCloudThreatDetectionImageEventOperationBasicDependence4588(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case 4600  twin
func TestAccAliCloudThreatDetectionImageEventOperation_basic4600_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_image_event_operation.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudThreatDetectionImageEventOperationMap4600)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionImageEventOperation")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionimageeventoperation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudThreatDetectionImageEventOperationBasicDependence4600)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"event_type":     "maliciousFile",
					"operation_code": "whitelist",
					"event_key":      "huaweicloud_ak",
					"scenarios":      "{\\\"type\\\":\\\"repo\\\",\\\"value\\\":\\\"test/repo-01\\\"}",
					"event_name":     "华为AK",
					"conditions":     "[{\\\"condition\\\":\\\"MD5\\\",\\\"type\\\":\\\"equals\\\",\\\"value\\\":\\\"0083a31cc0083a31ccf7c10367a6e783e\\\"}]",
					"source":         "agentless",
					"note":           "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"event_type":     "maliciousFile",
						"operation_code": "whitelist",
						"event_key":      "huaweicloud_ak",
						"scenarios":      "{\"type\":\"repo\",\"value\":\"test/repo-01\"}",
						"event_name":     "华为AK",
						"conditions":     "[{\"condition\":\"MD5\",\"type\":\"equals\",\"value\":\"0083a31cc0083a31ccf7c10367a6e783e\"}]",
						"source":         "agentless",
						"note":           "test",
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

// Case 4588  twin
func TestAccAliCloudThreatDetectionImageEventOperation_basic4588_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_image_event_operation.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudThreatDetectionImageEventOperationMap4588)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionImageEventOperation")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionimageeventoperation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudThreatDetectionImageEventOperationBasicDependence4588)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"event_type":     "sensitiveFile",
					"operation_code": "whitelist",
					"event_key":      "alibabacloud_ak",
					"scenarios":      "{\\\"type\\\":\\\"repo\\\",\\\"value\\\":\\\"test/repo-01\\\"}",
					"event_name":     "阿里云AK",
					"conditions":     "[{\\\"condition\\\":\\\"MD5\\\",\\\"type\\\":\\\"equals\\\",\\\"value\\\":\\\"0083a31cc0083a31ccf7c10367a6e783e\\\"}]",
					"source":         "agentless",
					"note":           "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"event_type":     "sensitiveFile",
						"operation_code": "whitelist",
						"event_key":      "alibabacloud_ak",
						"scenarios":      "{\"type\":\"repo\",\"value\":\"test/repo-01\"}",
						"event_name":     "阿里云AK",
						"conditions":     "[{\"condition\":\"MD5\",\"type\":\"equals\",\"value\":\"0083a31cc0083a31ccf7c10367a6e783e\"}]",
						"source":         "agentless",
						"note":           "test",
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

// Test ThreatDetection ImageEventOperation. <<< Resource test cases, automatically generated.

func TestUnitThreatDetectionImageEventOperationResourceDirectoryAccountIDValidation(t *testing.T) {
	imageEventOperation := acctest.Provider.ResourcesMap["alicloud_threat_detection_image_event_operation"]
	validate := imageEventOperation.Schema["resource_directory_account_id"].ValidateFunc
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

func TestUnitThreatDetectionImageEventOperationResourceDirectoryAccountIDCreateUpdateWire(t *testing.T) {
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
				case "AddImageEventOperation":
					return 200, map[string]interface{}{"Data": map[string]interface{}{"Id": 443496}}
				case "GetImageEventOperation":
					return 200, map[string]interface{}{"Data": map[string]interface{}{
						"Id": 443496, "EventType": "maliciousFile", "OperationCode": "whitelist",
						"Conditions": "[{\"condition\":\"MD5\",\"type\":\"equals\",\"value\":\"0083a31cc0083a31ccf7c10367a6e783e\"}]",
						"Scenarios":  "{\"type\":\"default\",\"value\":\"\"}", "Source": "default",
					}}
				case "UpdateImageEventOperation":
					return 200, map[string]interface{}{"Data": map[string]interface{}{"Id": 443496}}
				case "DeleteImageEventOperation":
					return 200, map[string]interface{}{}
				default:
					t.Errorf("unexpected Action %q", action)
					return 400, map[string]interface{}{}
				}
			})
			imageEventOperation := acctest.Provider.ResourcesMap["alicloud_threat_detection_image_event_operation"]
			config := map[string]interface{}{
				"event_type":     "maliciousFile",
				"operation_code": "whitelist",
				"conditions":     "[{\"condition\":\"MD5\",\"type\":\"equals\",\"value\":\"0083a31cc0083a31ccf7c10367a6e783e\"}]",
			}
			if tc.accountId != "" {
				config["resource_directory_account_id"] = tc.accountId
			}
			d := schema.TestResourceDataRaw(t, imageEventOperation.Schema, config)
			if err := imageEventOperation.Create(d, apiClient); err != nil {
				t.Fatalf("creating ImageEventOperation: %v", err)
			}
			createForms := recorder.formsByAction("AddImageEventOperation")
			if len(createForms) != 1 {
				t.Fatalf("AddImageEventOperation requests = %d, want 1", len(createForms))
			}
			values, present := createForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && present {
				t.Fatalf("ResourceDirectoryAccountId was sent when omitted: %v", values)
			}
			if tc.accountId != "" && (len(values) != 1 || values[0] != tc.accountId) {
				t.Fatalf("ResourceDirectoryAccountId = %v, want %q", values, tc.accountId)
			}
			getForms := recorder.formsByAction("GetImageEventOperation")
			if len(getForms) != 1 {
				t.Fatalf("GetImageEventOperation requests = %d, want 1", len(getForms))
			}
			getValues, getPresent := getForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && getPresent {
				t.Fatalf("GetImageEventOperation sent ResourceDirectoryAccountId when omitted: %v", getValues)
			}
			if tc.accountId != "" && (len(getValues) != 1 || getValues[0] != tc.accountId) {
				t.Fatalf("GetImageEventOperation ResourceDirectoryAccountId = %v, want %q", getValues, tc.accountId)
			}

			if err := imageEventOperation.Update(d, apiClient); err != nil {
				t.Fatalf("updating ImageEventOperation: %v", err)
			}
			updateForms := recorder.formsByAction("UpdateImageEventOperation")
			if len(updateForms) != 1 {
				t.Fatalf("UpdateImageEventOperation requests = %d, want 1", len(updateForms))
			}
			updateValues, updatePresent := updateForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && updatePresent {
				t.Fatalf("UpdateImageEventOperation sent ResourceDirectoryAccountId when omitted: %v", updateValues)
			}
			if tc.accountId != "" && (len(updateValues) != 1 || updateValues[0] != tc.accountId) {
				t.Fatalf("UpdateImageEventOperation ResourceDirectoryAccountId = %v, want %q", updateValues, tc.accountId)
			}
			if values, present := updateForms[0]["Source"]; present {
				t.Fatalf("UpdateImageEventOperation sent Source: %v", values)
			}

			if err := imageEventOperation.Delete(d, apiClient); err != nil {
				t.Fatalf("deleting ImageEventOperation: %v", err)
			}
			deleteForms := recorder.formsByAction("DeleteImageEventOperation")
			if len(deleteForms) != 1 {
				t.Fatalf("DeleteImageEventOperation requests = %d, want 1", len(deleteForms))
			}
			deleteValues, deletePresent := deleteForms[0]["ResourceDirectoryAccountId"]
			if tc.accountId == "" && deletePresent {
				t.Fatalf("DeleteImageEventOperation sent ResourceDirectoryAccountId when omitted: %v", deleteValues)
			}
			if tc.accountId != "" && (len(deleteValues) != 1 || deleteValues[0] != tc.accountId) {
				t.Fatalf("DeleteImageEventOperation ResourceDirectoryAccountId = %v, want %q", deleteValues, tc.accountId)
			}
		})
	}
}

func TestAccAliCloudThreatDetectionImageEventOperation_completeResourceDirectoryAccount(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("resource directory acceptance test requires explicit acceptance-test opt-in")
	}
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring provider for resource directory member discovery: %v", diagnostics)
		}
	}
	memberAccountId := testAccThreatDetectionImageEventOperationRequireMemberAccount(t, acctest.Provider.Meta().(*client.AliyunClient))
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_image_event_operation.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudThreatDetectionImageEventOperationMapResourceDirectoryAccount)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeThreatDetectionImageEventOperation", "resource_directory_account_id")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionimageeventoperation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudThreatDetectionImageEventOperationResourceDirectoryAccountDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"event_type":                    "maliciousFile",
					"operation_code":                "whitelist",
					"conditions":                    "[{\\\"condition\\\":\\\"MD5\\\",\\\"type\\\":\\\"equals\\\",\\\"value\\\":\\\"0083a31cc0083a31ccf7c10367a6e783e\\\"}]",
					"scenarios":                     "{\\\"type\\\":\\\"default\\\",\\\"value\\\":\\\"\\\"}",
					"resource_directory_account_id": memberAccountId,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"event_type":                    "maliciousFile",
						"operation_code":                "whitelist",
						"conditions":                    "[{\"condition\":\"MD5\",\"type\":\"equals\",\"value\":\"0083a31cc0083a31ccf7c10367a6e783e\"}]",
						"scenarios":                     acctest.CHECKSET,
						"resource_directory_account_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"event_type":                    "maliciousFile",
					"operation_code":                "whitelist",
					"conditions":                    "[{\\\"condition\\\":\\\"MD5\\\",\\\"type\\\":\\\"equals\\\",\\\"value\\\":\\\"0083a31cc0083a31ccf7c10367a6e783e\\\"}]",
					"scenarios":                     "{\\\"type\\\":\\\"default\\\",\\\"value\\\":\\\"\\\"}",
					"resource_directory_account_id": memberAccountId,
					"note":                          "updated",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"note": "updated",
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
		},
	})
}

func TestUnitThreatDetectionImageEventOperationResourceDirectoryAccountIDImportID(t *testing.T) {
	imageEventOperation := acctest.Provider.ResourcesMap["alicloud_threat_detection_image_event_operation"]
	d := schema.TestResourceDataRaw(t, imageEventOperation.Schema, map[string]interface{}{})
	d.SetId("443496:1276085894171234")
	imported, err := imageEventOperation.Importer.StateContext(context.Background(), d, nil)
	if err != nil {
		t.Fatalf("importing composite id: %v", err)
	}
	if len(imported) != 1 || imported[0].Id() != "443496" {
		t.Fatalf("imported id = %q, want 443496", imported[0].Id())
	}
	if got := imported[0].Get("resource_directory_account_id"); got != "1276085894171234" {
		t.Fatalf("resource_directory_account_id = %v, want 1276085894171234", got)
	}

	plain := schema.TestResourceDataRaw(t, imageEventOperation.Schema, map[string]interface{}{})
	plain.SetId("443496")
	importedPlain, err := imageEventOperation.Importer.StateContext(context.Background(), plain, nil)
	if err != nil {
		t.Fatalf("importing plain id: %v", err)
	}
	if importedPlain[0].Id() != "443496" || importedPlain[0].Get("resource_directory_account_id") != "" {
		t.Fatalf("plain import = id %q attr %v", importedPlain[0].Id(), importedPlain[0].Get("resource_directory_account_id"))
	}

	for _, raw := range []string{"443496:", ":1276085894171234", "443496:abc", "443496:01", "443496:+1", "443496:0", "443496:-1", "443496:9223372036854775808"} {
		invalid := schema.TestResourceDataRaw(t, imageEventOperation.Schema, map[string]interface{}{})
		invalid.SetId(raw)
		if _, err := imageEventOperation.Importer.StateContext(context.Background(), invalid, nil); err == nil {
			t.Fatalf("import id %q accepted, want error", raw)
		}
	}
}

var AliCloudThreatDetectionImageEventOperationMapResourceDirectoryAccount = map[string]string{}

func testAccThreatDetectionImageEventOperationRequireMemberAccount(t *testing.T, apiClient *client.AliyunClient) string {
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

func AliCloudThreatDetectionImageEventOperationResourceDirectoryAccountDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

`, name)
}
