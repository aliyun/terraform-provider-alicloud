package resourcemanager_test

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/resourcemanager"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

// collection-order stock-debt declarations (pure rename migration; see scripts/collection-order/README.md)
// collection-order: bypass abandonable_check_id -- pre-existing stock TypeList (non-deprecated account field, resource_account.go:36); pure package-rename migration (alicloud/ -> alicloud/service/resourcemanager/), schema structurally unchanged vs merge-base 2f8f887c52e916d4e87f2e7ed34bdf2aba355259
// collection-order: bypass abandon_able_check_id -- pre-existing stock TypeList (deprecated account field since provider 1.248.0, resource_account.go:94, superseded by abandonable_check_id); same pure package-rename migration, structurally unchanged vs merge-base 2f8f887c52e916d4e87f2e7ed34bdf2aba355259

func TestAccAliCloudResourceManagerAccount_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_resource_manager_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudResourceManagerAccountMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return resourcemanager.NewResourcemanagerService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeResourceManagerAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudResourceManagerAccountBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccPreCheckWithResourceManagerAccount(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": name,
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": fmt.Sprintf("%s1", name),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": fmt.Sprintf("%s1", name),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"folder_id": "${data.alicloud_resource_manager_folders.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"folder_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payer_account_id": "${data.alicloud_account.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payer_account_id": acctest.CHECKSET,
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"abandon_able_check_id", "force_delete"},
			},
		},
	})
}

func TestAccAliCloudResourceManagerAccount_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_resource_manager_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudResourceManagerAccountMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return resourcemanager.NewResourcemanagerService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeResourceManagerAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudResourceManagerAccountBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccPreCheckWithResourceManagerAccount(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     name,
					"folder_id":        "${data.alicloud_resource_manager_folders.default.ids.1}",
					"payer_account_id": "${data.alicloud_account.default.id}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name":     name,
						"folder_id":        acctest.CHECKSET,
						"payer_account_id": acctest.CHECKSET,
						"tags.%":           "2",
						"tags.Created":     "TF",
						"tags.For":         "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"abandon_able_check_id", "force_delete"},
			},
		},
	})
}

var AliCloudResourceManagerAccountMap0 = map[string]string{
	"folder_id":             acctest.CHECKSET,
	"join_method":           acctest.CHECKSET,
	"join_time":             acctest.CHECKSET,
	"modify_time":           acctest.CHECKSET,
	"resource_directory_id": acctest.CHECKSET,
	"status":                acctest.CHECKSET,
	"type":                  acctest.CHECKSET,
}

func AliCloudResourceManagerAccountBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_account" "default" {
}

data "alicloud_resource_manager_folders" "default" {
}
`, name)
}

func TestUnitAliCloudResourceManagerAccount(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_resource_manager_account"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_resource_manager_account"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"display_name":        "CreateResourceAccountValue",
		"folder_id":           "CreateResourceAccountValue",
		"account_name_prefix": "CreateResourceAccountValue",
		"payer_account_id":    "CreateResourceAccountValue",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetAccount
		"Account": map[string]interface{}{
			"AccountId":           "CreateResourceAccountValue",
			"DisplayName":         "CreateResourceAccountValue",
			"FolderId":            "CreateResourceAccountValue",
			"JoinMethod":          "CreateResourceAccountValue",
			"JoinTime":            "CreateResourceAccountValue",
			"ModifyTime":          "CreateResourceAccountValue",
			"ResourceDirectoryId": "CreateResourceAccountValue",
			"Status":              "CreateResourceAccountValue",
			"Type":                "CreateResourceAccountValue",
		},
		"PayerAccountId": "CreateResourceAccountValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_resource_manager_account", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create is covered deterministically by the mock RPC tests below; the
	// remaining lifecycle handlers keep the shared DoRequest patching.
	ReadMockResponseDiff := map[string]interface{}{
		// GetAccount Response
		"Account": map[string]interface{}{
			"AccountId": "CreateResourceAccountValue",
		},
	}

	// Update
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewResourcemanagerClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourcemanager.ResourceAccountUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// MoveAccount
	attributesDiff := map[string]interface{}{
		"folder_id": "MoveAccountValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_resource_manager_account", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_resource_manager_account"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetAccount Response
		"Account": map[string]interface{}{
			"FolderId": "MoveAccountValue",
		},
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "MoveAccount" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourcemanager.ResourceAccountUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_resource_manager_account"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// UpdateAccount
	attributesDiff = map[string]interface{}{
		"display_name": "UpdateAccountValue",
	}
	diff, err = acctest.NewInstanceDiff("alicloud_resource_manager_account", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_resource_manager_account"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// GetAccount Response
		"Account": map[string]interface{}{
			"DisplayName": "UpdateAccountValue",
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateAccount" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourcemanager.ResourceAccountUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_resource_manager_account"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "GetAccount" {
				switch errorCode {
				case "{}":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := resourcemanager.ResourceAccountRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	err = resourcemanager.ResourceAccountDelete(dExisted, rawClient)
	assert.Nil(t, err)

}

func newResourceAccountMockClient(t *testing.T, handle func(action string, form url.Values) (int, map[string]interface{})) *tfclient.AliyunClient {
	t.Helper()
	return resourceAccountMockClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %v", err)
			return
		}
		status, response := handle(r.Form.Get("Action"), r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("write RPC response: %v", err)
		}
	})))
}

func resourceAccountMockClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	t.Helper()
	t.Cleanup(server.Close)
	staticCredential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("resourcemanager", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	t.Setenv("no_proxy", "127.0.0.1,localhost")
	cfg := &config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestUnitAliCloudResourceManagerAccountCreateUncertainResult(t *testing.T) {
	const displayName = "unit-test-resource-account"

	t.Run("ServerErrorAfterCreateKeepsOriginalErrorWithoutReplay", func(t *testing.T) {
		var createCalls atomic.Int32
		accountCreated := false
		client := newResourceAccountMockClient(t, func(action string, _ url.Values) (int, map[string]interface{}) {
			if action != "CreateResourceAccount" {
				t.Errorf("unexpected RPC action %q", action)
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": "unexpected action"}
			}
			createCalls.Add(1)
			if accountCreated {
				// A replay of the failed create would hit the account the first
				// request already created and mask the original error with 409.
				return http.StatusConflict, map[string]interface{}{
					"Code":      "InvalidParameter.Account.DisplayName.AlreadyUsed",
					"Message":   "The displayname of account has been used.",
					"RequestId": "req-conflict",
				}
			}
			accountCreated = true
			return http.StatusInternalServerError, map[string]interface{}{
				"Code":      "InternalError",
				"Message":   "An internal exception occurred, please try again later.",
				"RequestId": "req-original-500",
			}
		})

		d := schema.TestResourceDataRaw(t, resourcemanager.ResourceAccount().Schema, map[string]interface{}{"display_name": displayName})
		d.MarkNewResource()

		err := resourcemanager.ResourceAccountCreate(d, client)
		assert.Error(t, err)
		assert.Equal(t, int32(1), createCalls.Load(), "an ambiguous server error must not replay the non-idempotent create")
		assert.Empty(t, d.Id(), "an unconfirmed create must not write an id into state")
		assert.ErrorContains(t, err, "InternalError")
		assert.ErrorContains(t, err, "req-original-500")
		assert.ErrorContains(t, err, "may have been created")
		assert.ErrorContains(t, err, "terraform import alicloud_resource_manager_account.<name> <account_id>")
		assert.NotContains(t, err.Error(), "DisplayName.AlreadyUsed")
	})

	t.Run("UnreadableSuccessResponseIsNotTreatedAsSuccess", func(t *testing.T) {
		var createCalls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse RPC request: %v", err)
				return
			}
			if action := r.Form.Get("Action"); action != "CreateResourceAccount" {
				t.Errorf("unexpected RPC action %q", action)
			}
			createCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not-json"))
		}))
		client := resourceAccountMockClient(t, server)

		d := schema.TestResourceDataRaw(t, resourcemanager.ResourceAccount().Schema, map[string]interface{}{"display_name": displayName})
		d.MarkNewResource()

		err := resourcemanager.ResourceAccountCreate(d, client)
		assert.Error(t, err)
		assert.Equal(t, int32(1), createCalls.Load())
		assert.Empty(t, d.Id())
		assert.ErrorContains(t, err, "rpc response body could not be decoded")
		assert.ErrorContains(t, err, "may have been created")
		assert.ErrorContains(t, err, "terraform import alicloud_resource_manager_account.<name> <account_id>")
	})

	t.Run("ExistingDisplayNameIsNotAdopted", func(t *testing.T) {
		var createCalls atomic.Int32
		var lookupCalls atomic.Int32
		client := newResourceAccountMockClient(t, func(action string, _ url.Values) (int, map[string]interface{}) {
			switch action {
			case "CreateResourceAccount":
				createCalls.Add(1)
				return http.StatusConflict, map[string]interface{}{
					"Code":      "InvalidParameter.Account.DisplayName.AlreadyUsed",
					"Message":   "The displayname of account has been used.",
					"RequestId": "req-already-used",
				}
			case "ListAccounts":
				lookupCalls.Add(1)
				return http.StatusOK, map[string]interface{}{
					"Accounts": []interface{}{
						map[string]interface{}{"AccountId": "existing-account-id", "DisplayName": displayName},
					},
					"TotalCount": 1,
					"RequestId":  "req-list",
				}
			case "GetAccount":
				lookupCalls.Add(1)
				return http.StatusOK, map[string]interface{}{
					"Account": map[string]interface{}{
						"AccountId":   "existing-account-id",
						"DisplayName": displayName,
					},
					"RequestId": "req-get",
				}
			default:
				lookupCalls.Add(1)
				return http.StatusOK, map[string]interface{}{"RequestId": "req-other"}
			}
		})

		d := schema.TestResourceDataRaw(t, resourcemanager.ResourceAccount().Schema, map[string]interface{}{"display_name": displayName})
		d.MarkNewResource()

		err := resourcemanager.ResourceAccountCreate(d, client)
		assert.Error(t, err)
		assert.Equal(t, int32(1), createCalls.Load(), "a display name conflict is definitive and must not be replayed")
		assert.Zero(t, lookupCalls.Load(), "the provider must not look up or adopt an account by display name")
		assert.Empty(t, d.Id(), "a pre-existing account must not be adopted into state")
		assert.ErrorContains(t, err, "InvalidParameter.Account.DisplayName.AlreadyUsed")
		assert.ErrorContains(t, err, "does not adopt")
		assert.ErrorContains(t, err, "terraform import alicloud_resource_manager_account.<name> <account_id>")
	})

	t.Run("ThrottledCreateIsRetriedThenRecorded", func(t *testing.T) {
		const accountId = "1234567890123456"
		var createCalls atomic.Int32
		client := newResourceAccountMockClient(t, func(action string, _ url.Values) (int, map[string]interface{}) {
			switch action {
			case "CreateResourceAccount":
				if createCalls.Add(1) == 1 {
					return http.StatusTooManyRequests, map[string]interface{}{
						"Code":      "Throttling",
						"Message":   "Request was denied due to request throttling.",
						"RequestId": "req-throttle",
					}
				}
				return http.StatusOK, map[string]interface{}{
					"Account":   map[string]interface{}{"AccountId": accountId, "DisplayName": displayName},
					"RequestId": "req-create",
				}
			case "GetAccount":
				return http.StatusOK, map[string]interface{}{
					"Account": map[string]interface{}{
						"AccountId":           accountId,
						"DisplayName":         displayName,
						"FolderId":            "fd-unit-test",
						"JoinMethod":          "created",
						"JoinTime":            "2026-01-01T00:00:00Z",
						"ModifyTime":          "2026-01-01T00:00:00Z",
						"ResourceDirectoryId": "rd-unit-test",
						"Status":              "CreateSuccess",
						"Type":                "ResourceAccount",
					},
					"RequestId": "req-get",
				}
			case "GetPayerForAccount":
				return http.StatusOK, map[string]interface{}{"PayerAccountId": accountId, "RequestId": "req-payer"}
			case "ListTagResources":
				return http.StatusOK, map[string]interface{}{"TagResources": []interface{}{}, "RequestId": "req-tags"}
			case "MoveAccount", "UpdateAccount", "UpdatePayerForAccount":
				return http.StatusOK, map[string]interface{}{"RequestId": "req-update"}
			default:
				t.Errorf("unexpected RPC action %q", action)
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction", "Message": "unexpected action"}
			}
		})

		d := schema.TestResourceDataRaw(t, resourcemanager.ResourceAccount().Schema, map[string]interface{}{"display_name": displayName})
		d.MarkNewResource()

		err := resourcemanager.ResourceAccountCreate(d, client)
		assert.NoError(t, err)
		assert.Equal(t, int32(2), createCalls.Load(), "throttling rejections are still replayed within the operation timeout")
		assert.Equal(t, accountId, d.Id())
	})

	t.Run("ExistingAccountEmailConflictIsNotReplayed", func(t *testing.T) {
		var createCalls atomic.Int32
		client := newResourceAccountMockClient(t, func(action string, _ url.Values) (int, map[string]interface{}) {
			if action != "CreateResourceAccount" {
				t.Errorf("unexpected RPC action %q", action)
			}
			createCalls.Add(1)
			return http.StatusConflict, map[string]interface{}{
				"Code":      "EntityAlreadyExists.ResourceDirectory.Account",
				"Message":   "The email address that the system generates when you create a member account already exists. Try again later.",
				"RequestId": "req-email-conflict",
			}
		})

		d := schema.TestResourceDataRaw(t, resourcemanager.ResourceAccount().Schema, map[string]interface{}{"display_name": displayName})
		d.MarkNewResource()

		err := resourcemanager.ResourceAccountCreate(d, client)
		assert.Error(t, err)
		assert.Equal(t, int32(1), createCalls.Load(), "an existence conflict must fail fast instead of replaying the create")
		assert.Empty(t, d.Id())
		assert.ErrorContains(t, err, "req-email-conflict")
		assert.ErrorContains(t, err, "does not adopt")
		assert.ErrorContains(t, err, "terraform import alicloud_resource_manager_account.<name> <account_id>")
		assert.NotContains(t, err.Error(), "no member account was created")
	})

	t.Run("WideErrorCodeDoesNotUseConflictGuidance", func(t *testing.T) {
		var createCalls atomic.Int32
		client := newResourceAccountMockClient(t, func(action string, _ url.Values) (int, map[string]interface{}) {
			if action != "CreateResourceAccount" {
				t.Errorf("unexpected RPC action %q", action)
			}
			createCalls.Add(1)
			return http.StatusBadRequest, map[string]interface{}{
				"Code":      "InvalidParameter",
				"Message":   "Specified parameter is not valid.",
				"RequestId": "req-wide-code",
			}
		})

		d := schema.TestResourceDataRaw(t, resourcemanager.ResourceAccount().Schema, map[string]interface{}{"display_name": displayName})
		d.MarkNewResource()

		err := resourcemanager.ResourceAccountCreate(d, client)
		assert.Error(t, err)
		assert.Equal(t, int32(1), createCalls.Load())
		assert.Empty(t, d.Id())
		assert.ErrorContains(t, err, "InvalidParameter")
		assert.NotContains(t, err.Error(), "does not adopt")
		assert.NotContains(t, err.Error(), "terraform import alicloud_resource_manager_account")
	})
}

// Test ResourceManager Account. >>> Resource test cases, automatically generated.
// Case Account_Test_Case_20250409_1 10666
func TestAccAliCloudResourceManagerAccount_basic10666(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_resource_manager_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudResourceManagerAccountMap10666)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return resourcemanager.NewResourceManagerServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeResourceManagerAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccresourcemanager%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudResourceManagerAccountBasicDependence10666)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			testAccPreCheckWithResourceManagerAccount(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": name,
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"folder_id": "${data.alicloud_resource_manager_folders.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"folder_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payer_account_id": "${data.alicloud_account.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payer_account_id": acctest.CHECKSET,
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_name_prefix", "resell_account_type", "force_delete"},
			},
		},
	})
}

func TestAccAliCloudResourceManagerAccount_basic10666_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_resource_manager_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudResourceManagerAccountMap10666)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return resourcemanager.NewResourceManagerServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeResourceManagerAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccresourcemanager%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudResourceManagerAccountBasicDependence10666)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			testAccPreCheckWithResourceManagerAccount(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name":     name,
					"folder_id":        "${data.alicloud_resource_manager_folders.default.ids.1}",
					"payer_account_id": "${data.alicloud_account.default.id}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name":     name,
						"folder_id":        acctest.CHECKSET,
						"payer_account_id": acctest.CHECKSET,
						"tags.%":           "2",
						"tags.Created":     "TF",
						"tags.For":         "Test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"account_name_prefix", "resell_account_type", "force_delete"},
			},
		},
	})
}

var AliCloudResourceManagerAccountMap10666 = map[string]string{
	"folder_id":             acctest.CHECKSET,
	"join_method":           acctest.CHECKSET,
	"join_time":             acctest.CHECKSET,
	"modify_time":           acctest.CHECKSET,
	"resource_directory_id": acctest.CHECKSET,
	"status":                acctest.CHECKSET,
	"type":                  acctest.CHECKSET,
}

func AliCloudResourceManagerAccountBasicDependence10666(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_account" "default" {
}

data "alicloud_resource_manager_folders" "default" {
}
`, name)
}

// Test ResourceManager Account. <<< Resource test cases, automatically generated.
