package cloudsso_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudsso"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAlicloudCloudSSOUsersDataSource(t *testing.T) {
	rand := tfacctest.RandInt()
	acctest.CheckoutSupportedRegions(t, true, config.CloudSsoSupportRegions)
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id":   `"${local.directory_id}"`,
			"ids":            `["${alicloud_cloud_sso_user.default.id}"]`,
			"enable_details": "true",
		}),
		FakeConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id": `"${local.directory_id}"`,
			"ids":          `["${alicloud_cloud_sso_user.default.id}_fake"]`,
		}),
	}
	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id":   `"${local.directory_id}"`,
			"name_regex":     `"${alicloud_cloud_sso_user.default.user_name}"`,
			"enable_details": "true",
		}),
		FakeConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id": `"${local.directory_id}"`,
			"name_regex":   `"${alicloud_cloud_sso_user.default.user_name}_fake"`,
		}),
	}
	provisionTypeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id":   `"${local.directory_id}"`,
			"ids":            `["${alicloud_cloud_sso_user.default.id}"]`,
			"provision_type": `"Manual"`,
			"enable_details": "true",
		}),
		FakeConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id":   `"${local.directory_id}"`,
			"ids":            `["${alicloud_cloud_sso_user.default.id}"]`,
			"provision_type": `"Synchronized"`,
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id":   `"${local.directory_id}"`,
			"ids":            `["${alicloud_cloud_sso_user.default.id}"]`,
			"status":         `"Enabled"`,
			"enable_details": "true",
		}),
		FakeConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id": `"${local.directory_id}"`,
			"ids":          `["${alicloud_cloud_sso_user.default.id}"]`,
			"status":       `"Disabled"`,
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id":   `"${local.directory_id}"`,
			"ids":            `["${alicloud_cloud_sso_user.default.id}"]`,
			"name_regex":     `"${alicloud_cloud_sso_user.default.user_name}"`,
			"provision_type": `"Manual"`,
			"status":         `"Enabled"`,
			"enable_details": "true",
		}),
		FakeConfig: testAccCheckAlicloudCloudSsoUserDataSourceName(rand, map[string]string{
			"directory_id":   `"${local.directory_id}"`,
			"ids":            `["${alicloud_cloud_sso_user.default.id}_fake"]`,
			"name_regex":     `"${alicloud_cloud_sso_user.default.user_name}_fake"`,
			"provision_type": `"Synchronized"`,
			"status":         `"Disabled"`,
		}),
	}
	var existAlicloudCloudSsoUsersDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                  "1",
			"names.#":                "1",
			"users.#":                "1",
			"users.0.user_name":      fmt.Sprintf("tf-testacccloudssouser%d", rand),
			"users.0.provision_type": "Manual",
			"users.0.update_time":    acctest.CHECKSET,
			"users.0.create_time":    acctest.CHECKSET,
			"users.0.external_id.#":  "0",
			"users.0.mfa_devices.#":  "0",
		}
	}
	var fakeAlicloudCloudSsoUsersDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":   "0",
			"names.#": "0",
		}
	}
	var alicloudCloudSsoUserCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_cloud_sso_users.default",
		ExistMapFunc: existAlicloudCloudSsoUsersDataSourceNameMapFunc,
		FakeMapFunc:  fakeAlicloudCloudSsoUsersDataSourceNameMapFunc,
	}
	preCheck := func() {
		acctest.PreCheck(t)
		acctest.PreCheckEnterpriseAccountEnabled(t)
	}
	alicloudCloudSsoUserCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, idsConf, nameRegexConf, provisionTypeConf, statusConf, allConf)
}
func testAccCheckAlicloudCloudSsoUserDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`

variable "name" {	
	default = "tf-testacccloudssouser%d"
}


resource "alicloud_cloud_sso_directory" "default" {
  directory_name    = var.name
}

locals{
  directory_id = alicloud_cloud_sso_directory.default.id
}

resource "alicloud_cloud_sso_user" "default" {	
	user_name = var.name
	directory_id = local.directory_id
}

data "alicloud_cloud_sso_users" "default" {	
	%s
}
`, rand, strings.Join(pairs, " \n "))
	return config
}

func cloudSSOUsersReadOnlyAttributesDataSource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, registered := range cloudsso.ServicePackage().SDKDataSources {
		if registered.TypeName == "alicloud_cloud_sso_users" {
			return registered.Factory()
		}
	}
	t.Fatal("alicloud_cloud_sso_users is not registered in SDKDataSources")
	return nil
}

var cloudSSOUsersExpectedMFADevices = []map[string]interface{}{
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

func cloudSSOUsersReadOnlyAttributesClient(t *testing.T, wantDirectoryID, wantUserID string) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse cloudsso test request: %v", err)
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		response := map[string]interface{}{"RequestId": "test-request-id"}
		switch r.Form.Get("Action") {
		case "ListUsers":
			if got := r.Form.Get("DirectoryId"); got != wantDirectoryID {
				t.Errorf("ListUsers DirectoryId = %q, want %q", got, wantDirectoryID)
			}
			response["Users"] = []interface{}{
				map[string]interface{}{
					"UserId":        wantUserID,
					"UserName":      "u-unit",
					"DisplayName":   "unit-user",
					"Email":         "unit-user@example.com",
					"Status":        "Enabled",
					"ProvisionType": "Synchronized",
					"CreateTime":    "2026-01-01T00:00:00Z",
					"UpdateTime":    "2026-01-02T03:04:05Z",
					"ExternalId": map[string]interface{}{
						"Id":     "ext-user-1",
						"Issuer": "SCIM",
					},
				},
			}
		case "ListMFADevicesForUser":
			if got := r.Form.Get("DirectoryId"); got != wantDirectoryID {
				t.Errorf("ListMFADevicesForUser DirectoryId = %q, want %q", got, wantDirectoryID)
			}
			if got := r.Form.Get("UserId"); got != wantUserID {
				t.Errorf("ListMFADevicesForUser UserId = %q, want %q", got, wantUserID)
			}
			devices := make([]interface{}, 0, len(cloudSSOUsersExpectedMFADevices))
			for _, device := range cloudSSOUsersExpectedMFADevices {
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

func assertCloudSSOUsersNonEmptyExternalID(t *testing.T, externalID interface{}) {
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

func assertCloudSSOUsersNonEmptyMFADevices(t *testing.T, mfaDevices interface{}) {
	t.Helper()
	values, ok := mfaDevices.([]interface{})
	if !ok || len(values) != len(cloudSSOUsersExpectedMFADevices) {
		t.Fatalf("mfa_devices = %#v, want %d items", mfaDevices, len(cloudSSOUsersExpectedMFADevices))
	}
	for i, want := range cloudSSOUsersExpectedMFADevices {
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

func TestUnitAliCloudCloudSSOUsersDataSourceReadOnlyAttributes(t *testing.T) {
	testClient := cloudSSOUsersReadOnlyAttributesClient(t, "d-unit", "u-unit")
	ds := cloudSSOUsersReadOnlyAttributesDataSource(t)
	for _, enableDetails := range []bool{false, true} {
		name := "enable_details_false"
		if enableDetails {
			name = "enable_details_true"
		}
		t.Run(name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
				"directory_id":   "d-unit",
				"enable_details": enableDetails,
			})
			if err := ds.Read(d, testClient); err != nil {
				t.Fatalf("read failed: %v", err)
			}
			if got := d.Get("ids").([]interface{}); len(got) != 1 || got[0] != "d-unit:u-unit" {
				t.Fatalf("ids = %#v, want [d-unit:u-unit]", got)
			}
			users := d.Get("users").([]interface{})
			if len(users) != 1 {
				t.Fatalf("users = %#v, want a single user", users)
			}
			user := users[0].(map[string]interface{})
			assertCloudSSOUsersNonEmptyExternalID(t, user["external_id"])
			if user["update_time"] != "2026-01-02T03:04:05Z" {
				t.Fatalf("update_time = %v, want 2026-01-02T03:04:05Z", user["update_time"])
			}
			if user["provision_type"] != "Synchronized" {
				t.Fatalf("provision_type = %v, want Synchronized", user["provision_type"])
			}
			if enableDetails {
				assertCloudSSOUsersNonEmptyMFADevices(t, user["mfa_devices"])
			}
		})
	}
}
