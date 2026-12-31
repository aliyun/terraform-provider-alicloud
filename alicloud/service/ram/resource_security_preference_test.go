package ram_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ram"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccAliCloudRamSecurityPreference_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_security_preference.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRAMSecurityPreferenceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRamSecurityPreference")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sramsecuritypreference%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRAMSecurityPreferenceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_save_mfa_ticket":                   "true",
					"allow_user_to_change_password":            "true",
					"allow_user_to_manage_access_keys":         "true",
					"allow_user_to_manage_mfa_devices":         "true",
					"allow_user_to_manage_service_credentials": "true",
					"login_session_duration":                   "7",
					"login_network_masks":                      "42.120.66.0/24",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_save_mfa_ticket":                   "true",
						"allow_user_to_change_password":            "true",
						"allow_user_to_manage_access_keys":         "true",
						"allow_user_to_manage_mfa_devices":         "true",
						"allow_user_to_manage_service_credentials": "true",
						"login_session_duration":                   "7",
						"login_network_masks":                      "42.120.66.0/24",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mfa_operation_for_login": "independent",
					"login_network_masks":     acctest.REMOVEKEY,
					"login_session_duration":  acctest.REMOVEKEY,
					"enable_save_mfa_ticket":  acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mfa_operation_for_login": "independent",
						"login_network_masks":     acctest.REMOVEKEY,
						"login_session_duration":  acctest.REMOVEKEY,
						"enable_save_mfa_ticket":  acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_save_mfa_ticket": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_save_mfa_ticket": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_user_to_change_password": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_user_to_change_password": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_user_to_manage_access_keys": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_user_to_manage_access_keys": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_user_to_manage_service_credentials": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_user_to_manage_service_credentials": "false",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_user_to_manage_service_credentials": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_user_to_manage_service_credentials": acctest.REMOVEKEY,
					}),
					resource.TestCheckResourceAttr(resourceId, "allow_user_to_manage_service_credentials", "false"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_user_to_manage_mfa_devices": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_user_to_manage_mfa_devices": "false",
					}),
					resource.TestCheckResourceAttr(resourceId, "allow_user_to_manage_service_credentials", "false"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_user_to_manage_service_credentials": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_user_to_manage_service_credentials": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration": "8",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration": "8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_network_masks":    "10.0.0.0/8",
					"login_session_duration": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_network_masks":    "10.0.0.0/8",
						"login_session_duration": acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_network_masks": "192.168.0.0/16",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_network_masks": "192.168.0.0/16",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_network_masks":           "",
					"max_idle_days_for_access_keys": "90",
					"max_idle_days_for_users":       "90",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_network_masks":           "",
						"max_idle_days_for_access_keys": "90",
						"max_idle_days_for_users":       "90",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_save_mfa_ticket":                   "true",
					"allow_user_to_change_password":            "true",
					"allow_user_to_manage_access_keys":         "true",
					"allow_user_to_manage_mfa_devices":         "true",
					"allow_user_to_manage_service_credentials": "true",
					"login_session_duration":                   "7",
					"max_idle_days_for_access_keys":            "180",
					"max_idle_days_for_users":                  "180",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_save_mfa_ticket":                   "true",
						"allow_user_to_change_password":            "true",
						"allow_user_to_manage_access_keys":         "true",
						"allow_user_to_manage_mfa_devices":         "true",
						"allow_user_to_manage_service_credentials": "true",
						"login_session_duration":                   "7",
						"max_idle_days_for_access_keys":            "180",
						"max_idle_days_for_users":                  "180",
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

var AlicloudRAMSecurityPreferenceMap0 = map[string]string{}

func AlicloudRAMSecurityPreferenceBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
default = "%s"
}
`, name)
}

func TestUnitAlicloudRAMSecurityPreference(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_ram_security_preference"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_ram_security_preference"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"enable_save_mfa_ticket":           false,
		"allow_user_to_change_password":    false,
		"allow_user_to_manage_access_keys": false,
		"allow_user_to_manage_mfa_devices": false,
		"login_session_duration":           7,
		"login_network_masks":              "42.120.66.0/24",
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := ramTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		//GetSecurityPreference
		"SecurityPreference": map[string]interface{}{
			"AccessKeyPreference": map[string]interface{}{"AllowUserToManageAccessKeys": false},
			"LoginProfilePreference": map[string]interface{}{
				"AllowUserToChangePassword": false,
				"EnableSaveMFATicket":       false,
				"LoginNetworkMasks":         "42.120.66.0/24",
				"LoginSessionDuration":      7,
				"EnforceMFAForLogin":        false,
			},
			"MFAPreference": map[string]interface{}{"AllowUserToManageMFADevices": false},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"errs.NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_ram_security_preference", "MockId"))
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       helper.String(errorCode),
				Data:       helper.String(errorCode),
				Message:    helper.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			// at present, The result that api returned does not contain id
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewImsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := ram.ResourceSecurityPreferenceCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := ram.ResourceSecurityPreferenceCreate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := ram.ResourceSecurityPreferenceCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId("RamSecurityPreference")
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewImsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := ram.ResourceSecurityPreferenceUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateSetSecurityPreferenceAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"enable_save_mfa_ticket", "allow_user_to_change_password", "allow_user_to_manage_access_keys", "allow_user_to_manage_mfa_devices", "login_session_duration", "login_network_masks"} {
			switch p["alicloud_ram_security_preference"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_ram_security_preference"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["Normal"]("")
		})
		err := ram.ResourceSecurityPreferenceUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateSetSecurityPreferenceNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"enable_save_mfa_ticket", "allow_user_to_change_password", "allow_user_to_manage_access_keys", "allow_user_to_manage_mfa_devices", "login_session_duration", "login_network_masks"} {
			switch p["alicloud_ram_security_preference"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_ram_security_preference"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := ram.ResourceSecurityPreferenceUpdate(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		err := ram.ResourceSecurityPreferenceDelete(d, rawClient)
		assert.Nil(t, err)
	})

	//Read
	t.Run("ReadDescribeRamSecurityPreferenceNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["errs.NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := ram.ResourceSecurityPreferenceRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})
	t.Run("ReadDescribeRamSecurityPreferenceAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := false
			noRetryFlag := true
			if NotFoundFlag {
				return responseMock["errs.NotFoundError"]("ResourceNotfound")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := ram.ResourceSecurityPreferenceRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})

}

func ramSecurityPreferenceUnitResource(t *testing.T) *schema.Resource {
	t.Helper()
	r, ok := acctest.Provider.ResourcesMap["alicloud_ram_security_preference"]
	require.True(t, ok)
	return r
}

func ramSecurityPreferenceUnitRawConfigValue(r *schema.Resource, attrs map[string]interface{}) cty.Value {
	schemaType := r.CoreConfigSchema().ImpliedType()
	values := make(map[string]cty.Value, len(schemaType.AttributeTypes()))
	for name, attrType := range schemaType.AttributeTypes() {
		values[name] = cty.NullVal(attrType)
	}
	for key, value := range attrs {
		switch typed := value.(type) {
		case string:
			values[key] = cty.StringVal(typed)
		case bool:
			values[key] = cty.BoolVal(typed)
		case int:
			values[key] = cty.NumberIntVal(int64(typed))
		}
	}
	return cty.ObjectVal(values)
}

func newRAMSecurityPreferenceUnitClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	t.Helper()
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	require.NoError(t, err)
	endpoints := new(sync.Map)
	client, err := tfclient.NewClient(&config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	})
	require.NoError(t, err)
	endpoints.Store("ims", endpoint)
	return client
}

func TestUnitAlicloudRAMSecurityPreferenceServiceCredentialsCreate(t *testing.T) {
	r := ramSecurityPreferenceUnitResource(t)
	boolPtr := func(v bool) *bool { return &v }
	for _, tc := range []struct {
		name          string
		configured    *bool
		initialRemote bool
		wantInRequest bool
		wantValue     bool
	}{
		{name: "omits_when_unset", initialRemote: true},
		{name: "sends_explicit_false", configured: boolPtr(false), initialRemote: true, wantInRequest: true},
		{name: "sends_explicit_true", configured: boolPtr(true), initialRemote: false, wantInRequest: true, wantValue: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type capturedSet struct {
				present bool
				value   string
			}
			var mu sync.Mutex
			var sets []capturedSet
			remote := tc.initialRemote
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if err := request.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch request.Form.Get("Action") {
				case "SetSecurityPreference":
					values, present := request.Form["AllowUserToManageServiceCredentials"]
					value := ""
					if len(values) > 0 {
						value = values[0]
					}
					sets = append(sets, capturedSet{present: present, value: value})
					if present {
						parsed, err := strconv.ParseBool(value)
						if err != nil {
							t.Errorf("AllowUserToManageServiceCredentials is not boolean: %q", value)
						} else {
							remote = parsed
						}
					}
					fmt.Fprint(w, `{}`)
				case "GetSecurityPreference":
					fmt.Fprintf(w, `{"SecurityPreference":{"AccessKeyPreference":{"AllowUserToManageAccessKeys":false,"AllowUserToManageServiceCredentials":%t},"LoginProfilePreference":{"AllowUserToChangePassword":false,"EnableSaveMFATicket":false,"LoginNetworkMasks":"","LoginSessionDuration":6,"EnforceMFAForLogin":false},"MFAPreference":{"AllowUserToManageMFADevices":false}}}`, remote)
				default:
					t.Errorf("unexpected action %q", request.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(server.Close)
			client := newRAMSecurityPreferenceUnitClient(t, server)
			attrs := map[string]interface{}{"login_session_duration": 6}
			if tc.configured != nil {
				attrs["allow_user_to_manage_service_credentials"] = *tc.configured
			}
			diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(attrs), client)
			require.NoError(t, err)
			require.NotNil(t, diff)
			diff.RawConfig = ramSecurityPreferenceUnitRawConfigValue(r, attrs)
			state, diags := r.Apply(context.Background(), nil, diff, client)
			require.False(t, diags.HasError(), "%v", diags)
			require.NotNil(t, state)

			mu.Lock()
			captured := append([]capturedSet(nil), sets...)
			remoteAfter := remote
			mu.Unlock()
			require.Len(t, captured, 1)
			require.Equal(t, tc.wantInRequest, captured[0].present)
			if tc.wantInRequest {
				require.Equal(t, strconv.FormatBool(tc.wantValue), captured[0].value)
			}
			require.Equal(t, strconv.FormatBool(remoteAfter), state.Attributes["allow_user_to_manage_service_credentials"])
		})
	}
}

func TestUnitAlicloudRAMSecurityPreferenceServiceCredentialsUpdate(t *testing.T) {
	r := ramSecurityPreferenceUnitResource(t)
	boolPtr := func(v bool) *bool { return &v }
	type capturedSet struct {
		present bool
		value   string
	}
	var mu sync.Mutex
	var sets []capturedSet
	remote := false
	duration := 6
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if err := request.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch request.Form.Get("Action") {
		case "SetSecurityPreference":
			values, present := request.Form["AllowUserToManageServiceCredentials"]
			value := ""
			if len(values) > 0 {
				value = values[0]
			}
			sets = append(sets, capturedSet{present: present, value: value})
			if present {
				parsed, err := strconv.ParseBool(value)
				if err != nil {
					t.Errorf("AllowUserToManageServiceCredentials is not boolean: %q", value)
				} else {
					remote = parsed
				}
			}
			if value := request.Form.Get("LoginSessionDuration"); value != "" {
				parsed, err := strconv.Atoi(value)
				if err != nil {
					t.Errorf("LoginSessionDuration is not an integer: %q", value)
				} else {
					duration = parsed
				}
			}
			fmt.Fprint(w, `{}`)
		case "GetSecurityPreference":
			fmt.Fprintf(w, `{"SecurityPreference":{"AccessKeyPreference":{"AllowUserToManageAccessKeys":false,"AllowUserToManageServiceCredentials":%t},"LoginProfilePreference":{"AllowUserToChangePassword":false,"EnableSaveMFATicket":false,"LoginNetworkMasks":"","LoginSessionDuration":%d,"EnforceMFAForLogin":false},"MFAPreference":{"AllowUserToManageMFADevices":false}}}`, remote, duration)
		default:
			t.Errorf("unexpected action %q", request.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newRAMSecurityPreferenceUnitClient(t, server)

	initial := map[string]interface{}{
		"allow_user_to_manage_service_credentials": true,
		"login_session_duration":                   6,
	}
	diff, err := r.Diff(context.Background(), nil, terraform.NewResourceConfigRaw(initial), client)
	require.NoError(t, err)
	require.NotNil(t, diff)
	diff.RawConfig = ramSecurityPreferenceUnitRawConfigValue(r, initial)
	state, diags := r.Apply(context.Background(), nil, diff, client)
	require.False(t, diags.HasError(), "%v", diags)
	require.NotNil(t, state)
	mu.Lock()
	initialSets := append([]capturedSet(nil), sets...)
	mu.Unlock()
	require.Len(t, initialSets, 1)
	require.True(t, initialSets[0].present)
	require.Equal(t, "true", initialSets[0].value)

	for _, tc := range []struct {
		name        string
		attrs       map[string]interface{}
		wantSet     bool
		wantTarget  *bool
		wantInState string
	}{
		{
			name: "true_to_false_sends_false",
			attrs: map[string]interface{}{
				"allow_user_to_manage_service_credentials": false,
				"login_session_duration":                   6,
			},
			wantSet:     true,
			wantTarget:  boolPtr(false),
			wantInState: "false",
		},
		{
			name:        "removal_does_not_write_target",
			attrs:       map[string]interface{}{"login_session_duration": 6},
			wantInState: "false",
		},
		{
			name:        "unrelated_update_omits_removed_target",
			attrs:       map[string]interface{}{"login_session_duration": 7},
			wantSet:     true,
			wantInState: "false",
		},
		{
			name: "explicit_true_after_removal",
			attrs: map[string]interface{}{
				"allow_user_to_manage_service_credentials": true,
				"login_session_duration":                   7,
			},
			wantSet:     true,
			wantTarget:  boolPtr(true),
			wantInState: "true",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mu.Lock()
			before := len(sets)
			mu.Unlock()
			diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(tc.attrs), client)
			require.NoError(t, err)
			if diff != nil && len(diff.Attributes) > 0 {
				diff.RawConfig = ramSecurityPreferenceUnitRawConfigValue(r, tc.attrs)
				state, diags = r.Apply(context.Background(), state, diff, client)
				require.False(t, diags.HasError(), "%v", diags)
				require.NotNil(t, state)
			}

			mu.Lock()
			captured := append([]capturedSet(nil), sets[before:]...)
			mu.Unlock()
			if !tc.wantSet {
				require.Empty(t, captured)
			} else {
				require.Len(t, captured, 1)
				if tc.wantTarget == nil {
					require.False(t, captured[0].present)
				} else {
					require.True(t, captured[0].present)
					require.Equal(t, strconv.FormatBool(*tc.wantTarget), captured[0].value)
				}
			}
			require.Equal(t, tc.wantInState, state.Attributes["allow_user_to_manage_service_credentials"])
		})
	}
	require.Equal(t, "7", state.Attributes["login_session_duration"])
}

// Test Ram SecurityPreference. >>> Resource test cases, automatically generated.
// Case SecurityPreference测试 9192
// lintignore: AT001
func TestAccAliCloudRamSecurityPreference_basic9192(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_security_preference.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRamSecurityPreferenceMap9192)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRamSecurityPreference")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRamSecurityPreferenceBasicDependence9192)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "10",
					"login_network_masks":                     "192.168.0.0/16",
					"allow_user_to_change_password":           "true",
					"allow_user_to_manage_access_keys":        "true",
					"operation_for_risk_login":                "enforceVerify",
					"enable_save_mfa_ticket":                  "true",
					"mfa_operation_for_login":                 "mandatory",
					"allow_user_to_manage_personal_ding_talk": "true",
					"allow_user_to_manage_mfa_devices":        "true",
					"verification_types":                      []string{"sms"},
					"allow_user_to_login_with_passkey":        "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "10",
						"login_network_masks":                     "192.168.0.0/16",
						"allow_user_to_change_password":           "true",
						"allow_user_to_manage_access_keys":        "true",
						"operation_for_risk_login":                "enforceVerify",
						"enable_save_mfa_ticket":                  "true",
						"mfa_operation_for_login":                 "mandatory",
						"allow_user_to_manage_personal_ding_talk": "true",
						"allow_user_to_manage_mfa_devices":        "true",
						"verification_types.#":                    "1",
						"allow_user_to_login_with_passkey":        "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "8",
					"login_network_masks":                     "192.168.0.0/15",
					"allow_user_to_change_password":           "false",
					"allow_user_to_manage_access_keys":        "false",
					"operation_for_risk_login":                "autonomous",
					"enable_save_mfa_ticket":                  "false",
					"mfa_operation_for_login":                 "independent",
					"allow_user_to_manage_personal_ding_talk": "false",
					"allow_user_to_manage_mfa_devices":        "false",
					"verification_types": []string{
						"sms", "email", "mfa"},
					"allow_user_to_login_with_passkey": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "8",
						"login_network_masks":                     "192.168.0.0/15",
						"allow_user_to_change_password":           "false",
						"allow_user_to_manage_access_keys":        "false",
						"operation_for_risk_login":                "autonomous",
						"enable_save_mfa_ticket":                  "false",
						"mfa_operation_for_login":                 "independent",
						"allow_user_to_manage_personal_ding_talk": "false",
						"allow_user_to_manage_mfa_devices":        "false",
						"verification_types.#":                    "3",
						"allow_user_to_login_with_passkey":        "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration": "6",
					"verification_types":     []string{},
					"login_network_masks":    acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration": "6",
						"verification_types.#":   "0",
						"login_network_masks":    acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "10",
					"login_network_masks":                     "192.168.0.0/16",
					"allow_user_to_change_password":           "true",
					"allow_user_to_manage_access_keys":        "true",
					"operation_for_risk_login":                "enforceVerify",
					"enable_save_mfa_ticket":                  "true",
					"mfa_operation_for_login":                 "mandatory",
					"allow_user_to_manage_personal_ding_talk": "true",
					"allow_user_to_manage_mfa_devices":        "true",
					"verification_types":                      []string{"sms"},
					"allow_user_to_login_with_passkey":        "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "10",
						"login_network_masks":                     "192.168.0.0/16",
						"allow_user_to_change_password":           "true",
						"allow_user_to_manage_access_keys":        "true",
						"operation_for_risk_login":                "enforceVerify",
						"enable_save_mfa_ticket":                  "true",
						"mfa_operation_for_login":                 "mandatory",
						"allow_user_to_manage_personal_ding_talk": "true",
						"allow_user_to_manage_mfa_devices":        "true",
						"verification_types.#":                    "1",
						"allow_user_to_login_with_passkey":        "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "8",
					"login_network_masks":                     "192.168.0.0/15",
					"allow_user_to_change_password":           "false",
					"allow_user_to_manage_access_keys":        "false",
					"operation_for_risk_login":                "autonomous",
					"enable_save_mfa_ticket":                  "false",
					"mfa_operation_for_login":                 "independent",
					"allow_user_to_manage_personal_ding_talk": "false",
					"allow_user_to_manage_mfa_devices":        "false",
					"allow_user_to_login_with_passkey":        "false",
					"verification_types":                      []interface{}{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "8",
						"login_network_masks":                     "192.168.0.0/15",
						"allow_user_to_change_password":           "false",
						"allow_user_to_manage_access_keys":        "false",
						"operation_for_risk_login":                "autonomous",
						"enable_save_mfa_ticket":                  "false",
						"mfa_operation_for_login":                 "independent",
						"allow_user_to_manage_personal_ding_talk": "false",
						"allow_user_to_manage_mfa_devices":        "false",
						"allow_user_to_login_with_passkey":        "false",
						"verification_types.#":                    "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "10",
					"login_network_masks":                     "192.168.0.0/16",
					"allow_user_to_change_password":           "true",
					"allow_user_to_manage_access_keys":        "true",
					"operation_for_risk_login":                "enforceVerify",
					"enable_save_mfa_ticket":                  "true",
					"mfa_operation_for_login":                 "mandatory",
					"allow_user_to_manage_personal_ding_talk": "true",
					"allow_user_to_manage_mfa_devices":        "true",
					"verification_types": []string{
						"sms"},
					"allow_user_to_login_with_passkey": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "10",
						"login_network_masks":                     "192.168.0.0/16",
						"allow_user_to_change_password":           "true",
						"allow_user_to_manage_access_keys":        "true",
						"operation_for_risk_login":                "enforceVerify",
						"enable_save_mfa_ticket":                  "true",
						"mfa_operation_for_login":                 "mandatory",
						"allow_user_to_manage_personal_ding_talk": "true",
						"allow_user_to_manage_mfa_devices":        "true",
						"verification_types.#":                    "1",
						"allow_user_to_login_with_passkey":        "true",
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

var AlicloudRamSecurityPreferenceMap9192 = map[string]string{}

func AlicloudRamSecurityPreferenceBasicDependence9192(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Case SecurityPreference测试_副本1745566136705 10751
// lintignore: AT001
func TestAccAliCloudRamSecurityPreference_basic10751(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ram_security_preference.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudRamSecurityPreferenceMap10751)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ram.NewRamServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeRamSecurityPreference")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccram%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRamSecurityPreferenceBasicDependence10751)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "10",
					"login_network_masks":                     "192.168.0.0/16",
					"allow_user_to_change_password":           "true",
					"allow_user_to_manage_access_keys":        "true",
					"operation_for_risk_login":                "enforceVerify",
					"enable_save_mfa_ticket":                  "true",
					"mfa_operation_for_login":                 "mandatory",
					"allow_user_to_manage_personal_ding_talk": "true",
					"allow_user_to_manage_mfa_devices":        "true",
					"verification_types": []string{
						"sms"},
					"allow_user_to_login_with_passkey": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "10",
						"login_network_masks":                     "192.168.0.0/16",
						"allow_user_to_change_password":           "true",
						"allow_user_to_manage_access_keys":        "true",
						"operation_for_risk_login":                "enforceVerify",
						"enable_save_mfa_ticket":                  "true",
						"mfa_operation_for_login":                 "mandatory",
						"allow_user_to_manage_personal_ding_talk": "true",
						"allow_user_to_manage_mfa_devices":        "true",
						"verification_types.#":                    "1",
						"allow_user_to_login_with_passkey":        "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "8",
					"login_network_masks":                     "192.168.0.0/15",
					"allow_user_to_change_password":           "false",
					"allow_user_to_manage_access_keys":        "false",
					"operation_for_risk_login":                "autonomous",
					"enable_save_mfa_ticket":                  "false",
					"mfa_operation_for_login":                 "independent",
					"allow_user_to_manage_personal_ding_talk": "false",
					"allow_user_to_manage_mfa_devices":        "false",
					"verification_types": []string{
						"sms", "email", "mfa"},
					"allow_user_to_login_with_passkey": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "8",
						"login_network_masks":                     "192.168.0.0/15",
						"allow_user_to_change_password":           "false",
						"allow_user_to_manage_access_keys":        "false",
						"operation_for_risk_login":                "autonomous",
						"enable_save_mfa_ticket":                  "false",
						"mfa_operation_for_login":                 "independent",
						"allow_user_to_manage_personal_ding_talk": "false",
						"allow_user_to_manage_mfa_devices":        "false",
						"verification_types.#":                    "3",
						"allow_user_to_login_with_passkey":        "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration": "6",
					"verification_types":     []string{},
					"login_network_masks":    acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration": "6",
						"verification_types.#":   "0",
						"login_network_masks":    acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "10",
					"login_network_masks":                     "192.168.0.0/16",
					"allow_user_to_change_password":           "true",
					"allow_user_to_manage_access_keys":        "true",
					"operation_for_risk_login":                "enforceVerify",
					"enable_save_mfa_ticket":                  "true",
					"mfa_operation_for_login":                 "mandatory",
					"allow_user_to_manage_personal_ding_talk": "true",
					"allow_user_to_manage_mfa_devices":        "true",
					"verification_types": []string{
						"sms"},
					"allow_user_to_login_with_passkey": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "10",
						"login_network_masks":                     "192.168.0.0/16",
						"allow_user_to_change_password":           "true",
						"allow_user_to_manage_access_keys":        "true",
						"operation_for_risk_login":                "enforceVerify",
						"enable_save_mfa_ticket":                  "true",
						"mfa_operation_for_login":                 "mandatory",
						"allow_user_to_manage_personal_ding_talk": "true",
						"allow_user_to_manage_mfa_devices":        "true",
						"verification_types.#":                    "1",
						"allow_user_to_login_with_passkey":        "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "8",
					"login_network_masks":                     "192.168.0.0/15",
					"allow_user_to_change_password":           "false",
					"allow_user_to_manage_access_keys":        "false",
					"operation_for_risk_login":                "autonomous",
					"enable_save_mfa_ticket":                  "false",
					"mfa_operation_for_login":                 "independent",
					"allow_user_to_manage_personal_ding_talk": "false",
					"allow_user_to_manage_mfa_devices":        "false",
					"allow_user_to_login_with_passkey":        "false",
					"verification_types":                      []interface{}{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "8",
						"login_network_masks":                     "192.168.0.0/15",
						"allow_user_to_change_password":           "false",
						"allow_user_to_manage_access_keys":        "false",
						"operation_for_risk_login":                "autonomous",
						"enable_save_mfa_ticket":                  "false",
						"mfa_operation_for_login":                 "independent",
						"allow_user_to_manage_personal_ding_talk": "false",
						"allow_user_to_manage_mfa_devices":        "false",
						"allow_user_to_login_with_passkey":        "false",
						"verification_types.#":                    "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"login_session_duration":                  "10",
					"login_network_masks":                     "192.168.0.0/16",
					"allow_user_to_change_password":           "true",
					"allow_user_to_manage_access_keys":        "true",
					"operation_for_risk_login":                "enforceVerify",
					"enable_save_mfa_ticket":                  "true",
					"mfa_operation_for_login":                 "mandatory",
					"allow_user_to_manage_personal_ding_talk": "true",
					"allow_user_to_manage_mfa_devices":        "true",
					"verification_types": []string{
						"sms"},
					"allow_user_to_login_with_passkey": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"login_session_duration":                  "10",
						"login_network_masks":                     "192.168.0.0/16",
						"allow_user_to_change_password":           "true",
						"allow_user_to_manage_access_keys":        "true",
						"operation_for_risk_login":                "enforceVerify",
						"enable_save_mfa_ticket":                  "true",
						"mfa_operation_for_login":                 "mandatory",
						"allow_user_to_manage_personal_ding_talk": "true",
						"allow_user_to_manage_mfa_devices":        "true",
						"verification_types.#":                    "1",
						"allow_user_to_login_with_passkey":        "true",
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

var AlicloudRamSecurityPreferenceMap10751 = map[string]string{}

func AlicloudRamSecurityPreferenceBasicDependence10751(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}`, name)
}

// Test Ram SecurityPreference. <<< Resource test cases, automatically generated.
