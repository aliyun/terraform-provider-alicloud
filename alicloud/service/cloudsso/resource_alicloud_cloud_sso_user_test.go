package cloudsso_test

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	convert "github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudsso"
	sweep "github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func serializeCloudSSOUserAccTest(t *testing.T) {
	t.Helper()
	// The runner shares the compiled test binary across separate case processes.
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	lock, err := os.OpenFile(filepath.Join(filepath.Dir(binary), "alicloud-cloud-sso-user-acc.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := lock.Close(); err != nil {
			t.Errorf("close CloudSSO user ACC lock: %v", err)
		}
	})
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
}

func testSweepCloudSsoDirectoryUser(region, directoryId string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"",
	}
	action := "ListUsers"
	request := map[string]interface{}{}
	request["DirectoryId"] = directoryId
	request["MaxResults"] = 100

	var response map[string]interface{}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		log.Printf("[ERROR] %s get an error: %#v", action, err)
		return nil
	}

	resp, err := jsonpath.Get("$.Users", response)
	totalCount, formatErr := convert.FormatInt(response["TotalCounts"])
	if formatErr != nil {
		return formatErr
	}
	if totalCount != 0 && err != nil {
		log.Printf("[ERROR] Getting resource %s attribute by path %s failed!!! Body: %v.", "$.Users", action, err)
		return nil
	}
	result, _ := resp.([]interface{})
	for _, v := range result {
		item := v.(map[string]interface{})

		skip := true
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(item["UserName"].(string)), strings.ToLower(prefix)) {
				skip = false
			}
		}
		if skip {
			log.Printf("[INFO] Skipping Cloud Sso User: %s", item["UserName"].(string))
			continue
		}
		action := "DeleteUser"
		req := map[string]interface{}{
			"UserId":      item["UserId"],
			"DirectoryId": directoryId,
		}
		_, err = client.RpcPost("cloudsso", "2021-05-15", action, nil, req, false)
		if err != nil {
			log.Printf("[ERROR] Failed to delete Cloud Sso User (%s): %s", item["UserName"].(string), err)
		}
		log.Printf("[INFO] Delete Cloud Sso User success: %s ", item["UserName"].(string))
	}
	return nil
}

func TestAccAliCloudCloudSsoUser_basic10696(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_sso_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudSsoUserMap10696)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudsso.NewCloudSSOServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudSsoUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudsso%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudSsoUserBasicDependence10696)
	serializeCloudSSOUserAccTest(t)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.CloudSsoSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"directory_id": "${local.directory_id}",
					"user_name":    name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"directory_id": acctest.CHECKSET,
						"user_name":    name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"email": "cloud_sso_user@aliyun.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"email": "cloud_sso_user@aliyun.com",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"first_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"first_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"last_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"last_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mfa_authentication_settings": "Disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mfa_authentication_settings": "Disabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mfa_authentication_settings": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mfa_authentication_settings": "Enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "Yourpassword123!",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "Yourpassword123!",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"generate_random_password": "true",
				}),
				ExpectError: regexp.MustCompile(`conflicts with`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password":                 acctest.REMOVEKEY,
					"generate_random_password": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password":                 "",
						"generate_random_password": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"require_password_reset_for_next_login": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"generate_random_password":              "true",
						"require_password_reset_for_next_login": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"generate_random_password": acctest.REMOVEKEY,
					"password":                 "Yourpassword456!",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"generate_random_password":              "false",
						"password":                              "Yourpassword456!",
						"require_password_reset_for_next_login": "true",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password":                              "Yourpassword789!",
					"require_password_reset_for_next_login": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password":                              "Yourpassword789!",
						"require_password_reset_for_next_login": "false",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Disabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Disabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Enabled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password",
					"require_password_reset_for_next_login"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"require_password_reset_for_next_login": "true",
				}),
				ExpectError: regexp.MustCompile("requires a new `password` or `generate_random_password = true`"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password":                              acctest.REMOVEKEY,
					"require_password_reset_for_next_login": acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("`password` cannot be removed once set"),
			},
		},
	})
}

func TestAccAliCloudCloudSsoUser_basic10696_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_sso_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudSsoUserMap10696)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudsso.NewCloudSSOServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudSsoUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudsso%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudSsoUserBasicDependence10696)
	serializeCloudSSOUserAccTest(t)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.CloudSsoSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"directory_id":                          "${local.directory_id}",
					"user_name":                             name,
					"description":                           name,
					"display_name":                          name,
					"email":                                 "cloud_sso_user@aliyun.com",
					"first_name":                            name,
					"last_name":                             name,
					"mfa_authentication_settings":           "Enabled",
					"password":                              "Yourpassword123!",
					"require_password_reset_for_next_login": "true",
					"status":                                "Enabled",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"directory_id":                          acctest.CHECKSET,
						"user_name":                             name,
						"description":                           name,
						"display_name":                          name,
						"email":                                 "cloud_sso_user@aliyun.com",
						"first_name":                            name,
						"last_name":                             name,
						"mfa_authentication_settings":           "Enabled",
						"password":                              "Yourpassword123!",
						"require_password_reset_for_next_login": "true",
						"status":                                "Enabled",
						"tags.%":                                "2",
						"tags.Created":                          "TF",
						"tags.For":                              "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "require_password_reset_for_next_login"},
			},
		},
	})
}

func TestAccAliCloudCloudSsoUser_completeGenerateRandomPassword10696(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cloud_sso_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCloudSsoUserMap10696)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudsso.NewCloudSSOServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudSsoUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudsso%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCloudSsoUserBasicDependence10696)
	serializeCloudSSOUserAccTest(t)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.CloudSsoSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"directory_id":                          "${local.directory_id}",
					"user_name":                             name,
					"generate_random_password":              "true",
					"require_password_reset_for_next_login": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"directory_id":                          acctest.CHECKSET,
						"user_name":                             name,
						"generate_random_password":              "true",
						"require_password_reset_for_next_login": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "generate_random_password", "require_password_reset_for_next_login"},
			},
		},
	})
}

func TestAccAliCloudCloudSsoUser_resetPasswordValidation10696(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccloudsso%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig("alicloud_cloud_sso_user.default", name, AliCloudCloudSsoUserBasicDependence10696)
	serializeCloudSSOUserAccTest(t)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.CloudSsoSupportRegions)
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"directory_id":                          "${local.directory_id}",
					"user_name":                             name,
					"require_password_reset_for_next_login": "true",
				}),
				ExpectError: regexp.MustCompile("requires a new `password` or `generate_random_password = true`"),
			},
		},
	})
}

func AliCloudCloudSsoUserBasicDependence10696(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}


	resource "alicloud_cloud_sso_directory" "default" {
  		directory_name = var.name
	}

	locals {
  		directory_id = alicloud_cloud_sso_directory.default.id
	}
`, name)
}

var AliCloudCloudSsoUserMap10696 = map[string]string{
	"create_time":    acctest.CHECKSET,
	"user_id":        acctest.CHECKSET,
	"status":         acctest.CHECKSET,
	"provision_type": "Manual",
	"update_time":    acctest.CHECKSET,
	"external_id.#":  "0",
	"mfa_devices.#":  "0",
}

var cloudSSOUserExpectedMFADevices = []map[string]interface{}{
	{
		"device_id":      "mfa-device-1",
		"device_name":    "unit-totp",
		"device_type":    "TOTP",
		"effective_time": "2026-01-03T03:04:05Z",
	},
	{
		"device_id":      "mfa-device-2",
		"device_name":    "unit-passkey",
		"device_type":    "PlatformPasskey",
		"effective_time": "2026-01-04T03:04:05Z",
	},
}

func cloudSSOUserReadOnlyAttributesResource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, registered := range cloudsso.ServicePackage().SDKResources {
		if registered.TypeName == "alicloud_cloud_sso_user" {
			return registered.Factory()
		}
	}
	t.Fatal("alicloud_cloud_sso_user is not registered in SDKResources")
	return nil
}

func cloudSSOUserReadOnlyAttributesClient(t *testing.T, wantDirectoryID, wantUserID string) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse cloudsso test request: %v", err)
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		response := map[string]interface{}{"RequestId": "test-request-id"}
		switch r.Form.Get("Action") {
		case "GetUser":
			if got := r.Form.Get("DirectoryId"); got != wantDirectoryID {
				t.Errorf("GetUser DirectoryId = %q, want %q", got, wantDirectoryID)
			}
			if got := r.Form.Get("UserId"); got != wantUserID {
				t.Errorf("GetUser UserId = %q, want %q", got, wantUserID)
			}
			response["User"] = map[string]interface{}{
				"UserId":        wantUserID,
				"UserName":      "u-unit",
				"DirectoryId":   wantDirectoryID,
				"DisplayName":   "unit-user",
				"Status":        "Enabled",
				"ProvisionType": "Synchronized",
				"UpdateTime":    "2026-01-02T03:04:05Z",
				"ExternalId": map[string]interface{}{
					"Id":     "ext-user-1",
					"Issuer": "SCIM",
				},
			}
		case "GetUserMFAAuthenticationSettings":
			if got := r.Form.Get("DirectoryId"); got != wantDirectoryID {
				t.Errorf("GetUserMFAAuthenticationSettings DirectoryId = %q, want %q", got, wantDirectoryID)
			}
			if got := r.Form.Get("UserId"); got != wantUserID {
				t.Errorf("GetUserMFAAuthenticationSettings UserId = %q, want %q", got, wantUserID)
			}
			response["UserMFAAuthenticationSettings"] = "Enabled"
		case "ListMFADevicesForUser":
			if got := r.Form.Get("DirectoryId"); got != wantDirectoryID {
				t.Errorf("ListMFADevicesForUser DirectoryId = %q, want %q", got, wantDirectoryID)
			}
			if got := r.Form.Get("UserId"); got != wantUserID {
				t.Errorf("ListMFADevicesForUser UserId = %q, want %q", got, wantUserID)
			}
			devices := make([]interface{}, 0, len(cloudSSOUserExpectedMFADevices))
			for _, device := range cloudSSOUserExpectedMFADevices {
				devices = append(devices, map[string]interface{}{
					"DeviceId":      device["device_id"],
					"DeviceName":    device["device_name"],
					"DeviceType":    device["device_type"],
					"EffectiveTime": device["effective_time"],
				})
			}
			response["MFADevices"] = devices
		default:
			t.Errorf("unexpected cloudsso API action %q", r.Form.Get("Action"))
			http.Error(w, "unexpected action", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("encode cloudsso test response: %v", err)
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
		ClientConnectTimeout: 5000, ClientReadTimeout: 5000,
	}
	testClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cloudsso", endpoint)
	return testClient
}

func assertCloudSSOUserNonEmptyExternalID(t *testing.T, externalID interface{}) {
	t.Helper()
	values, ok := externalID.([]interface{})
	if !ok || len(values) != 1 {
		t.Fatalf("external_id = %#v, want a single non-empty item", externalID)
	}
	item, ok := values[0].(map[string]interface{})
	if !ok {
		t.Fatalf("external_id item = %#v, want an object", values[0])
	}
	if item["external_id"] != "ext-user-1" || item["issuer"] != "SCIM" {
		t.Fatalf("external_id item = %#v, want external_id=ext-user-1 issuer=SCIM", item)
	}
}

func assertCloudSSOUserNonEmptyMFADevices(t *testing.T, mfaDevices interface{}) {
	t.Helper()
	values, ok := mfaDevices.([]interface{})
	if !ok || len(values) != len(cloudSSOUserExpectedMFADevices) {
		t.Fatalf("mfa_devices = %#v, want %d items", mfaDevices, len(cloudSSOUserExpectedMFADevices))
	}
	for i, want := range cloudSSOUserExpectedMFADevices {
		item, ok := values[i].(map[string]interface{})
		if !ok {
			t.Fatalf("mfa_devices.%d = %#v, want an object", i, values[i])
		}
		for key, wantValue := range want {
			if item[key] != wantValue {
				t.Fatalf("mfa_devices.%d.%s = %v, want %v", i, key, item[key], wantValue)
			}
		}
	}
}

func TestUnitAliCloudCloudSSOUserReadOnlyAttributesRefresh(t *testing.T) {
	r := cloudSSOUserReadOnlyAttributesResource(t)
	testClient := cloudSSOUserReadOnlyAttributesClient(t, "d-unit", "u-unit")
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"directory_id": "d-unit",
		"user_name":    "u-unit",
	})
	d.SetId("d-unit:u-unit")
	for key, value := range map[string]interface{}{
		"provision_type": "Manual",
		"external_id": []interface{}{map[string]interface{}{
			"external_id": "stale-external-id",
			"issuer":      "STALE",
		}},
		"mfa_devices": []interface{}{map[string]interface{}{
			"device_id":      "stale-device",
			"device_name":    "stale-name",
			"device_type":    "TOTP",
			"effective_time": "2025-01-01T00:00:00Z",
		}},
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatalf("set prior state %s: %v", key, err)
		}
	}
	if err := r.Read(d, testClient); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	assertCloudSSOUserNonEmptyExternalID(t, d.Get("external_id"))
	assertCloudSSOUserNonEmptyMFADevices(t, d.Get("mfa_devices"))
	if got := d.Get("provision_type"); got != "Synchronized" {
		t.Fatalf("provision_type = %v, want Synchronized", got)
	}
	if got := d.Get("update_time"); got != "2026-01-02T03:04:05Z" {
		t.Fatalf("update_time = %v, want 2026-01-02T03:04:05Z", got)
	}
}

func TestUnitAliCloudCloudSSOUserReadOnlyAttributesImport(t *testing.T) {
	r := cloudSSOUserReadOnlyAttributesResource(t)
	testClient := cloudSSOUserReadOnlyAttributesClient(t, "d-unit", "u-unit")
	d := r.Data(nil)
	d.SetId("d-unit:u-unit")
	imported, err := r.Importer.State(d, testClient)
	if err != nil {
		t.Fatalf("import state failed: %v", err)
	}
	if len(imported) != 1 || imported[0].Id() != "d-unit:u-unit" {
		t.Fatalf("imported states = %#v, want the passthrough resource id", imported)
	}
	if err := r.Read(imported[0], testClient); err != nil {
		t.Fatalf("read after import failed: %v", err)
	}
	assertCloudSSOUserNonEmptyExternalID(t, imported[0].Get("external_id"))
	assertCloudSSOUserNonEmptyMFADevices(t, imported[0].Get("mfa_devices"))
	if got := imported[0].Get("directory_id"); got != "d-unit" {
		t.Fatalf("directory_id = %v, want d-unit", got)
	}
	if got := imported[0].Get("provision_type"); got != "Synchronized" {
		t.Fatalf("provision_type = %v, want Synchronized", got)
	}
	if got := imported[0].Get("update_time"); got != "2026-01-02T03:04:05Z" {
		t.Fatalf("update_time = %v, want 2026-01-02T03:04:05Z", got)
	}
}
