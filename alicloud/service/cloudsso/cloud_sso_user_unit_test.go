package cloudsso

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	sweep "github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// TestUnitAliCloudCloudSSOUser mock-driven unit test; lives in the internal
// cloudsso package so it can call the unexported CRUD funcs.
func TestUnitAliCloudCloudSSOUser(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_cloud_sso_user"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_cloud_sso_user"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"description":  "CreateUserValue",
		"display_name": "CreateUserValue",
		"directory_id": "CreateUserValue",
		"email":        "CreateUserValue",
		"first_name":   "CreateUserValue",
		"last_name":    "CreateUserValue",
		"status":       "Disabled",
		"user_name":    "CreateUserValue",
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
		// GetUser
		"User": map[string]interface{}{
			"UserId":      "CreateUserValue",
			"Description": "CreateUserValue",
			"DisplayName": "CreateUserValue",
			"Email":       "CreateUserValue",
			"DirectoryId": "CreateUserValue",
			"FirstName":   "CreateUserValue",
			"LastName":    "CreateUserValue",
			"Status":      "Disabled",
			"UserName":    "CreateUserValue",
		},
	}
	CreateMockResponse := map[string]interface{}{
		// CreateUser
		"User": map[string]interface{}{
			"UserId": "CreateUserValue",
		},
	}
	ReadMockResponseDiff := map[string]interface{}{}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_cloud_sso_user", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	t.Run("Create", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCloudssoClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudCloudSsoUserCreate(dInit, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		ReadMockResponseDiff = map[string]interface{}{
			// GetUser Response
			"User": map[string]interface{}{
				"UserId": "CreateUserValue",
			},
		}
		errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1 // a counter used to cover retry scenario; the same below
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "CreateUser" {
					switch errorCode {
					case "NonRetryableError":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if retryIndex >= len(errorCodes)-1 {
							successResponseMock(ReadMockResponseDiff)
							return CreateMockResponse, nil
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceAliCloudCloudSsoUserCreate(dInit, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			default:
				assert.Nil(t, err)
				dCompare, _ := schema.InternalMap(p["alicloud_cloud_sso_user"].Schema).Data(dInit.State(), nil)
				for key, value := range attributes {
					_ = dCompare.Set(key, value)
				}
				assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
			}
			if retryIndex >= len(errorCodes)-1 {
				break
			}
		}
	})

	// Update
	t.Run("Update", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCloudssoClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudCloudSsoUserUpdate(dExisted, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		// UpdateUserStatus
		attributesDiff := map[string]interface{}{
			"status": "Enabled",
		}
		diff, err := newInstanceDiff("alicloud_cloud_sso_user", attributes, attributesDiff, dInit.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(p["alicloud_cloud_sso_user"].Schema).Data(dInit.State(), diff)
		ReadMockResponseDiff = map[string]interface{}{
			// GetUser Response
			"User": map[string]interface{}{
				"Status": "Enabled",
			},
		}
		errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "UpdateUserStatus" {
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
			err := resourceAliCloudCloudSsoUserUpdate(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			default:
				assert.Nil(t, err)
				dCompare, _ := schema.InternalMap(p["alicloud_cloud_sso_user"].Schema).Data(dExisted.State(), nil)
				for key, value := range attributes {
					_ = dCompare.Set(key, value)
				}
				assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
			}
			if retryIndex >= len(errorCodes)-1 {
				break
			}
		}

		// UpdateUser
		attributesDiff = map[string]interface{}{
			"description":  "UpdateUserValue",
			"display_name": "UpdateUserValue",
			"email":        "UpdateUserValue",
			"first_name":   "UpdateUserValue",
			"last_name":    "UpdateUserValue",
		}
		diff, err = newInstanceDiff("alicloud_cloud_sso_user", attributes, attributesDiff, dExisted.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(p["alicloud_cloud_sso_user"].Schema).Data(dExisted.State(), diff)
		ReadMockResponseDiff = map[string]interface{}{
			// GetUser Response
			"User": map[string]interface{}{
				"Description": "UpdateUserValue",
				"DisplayName": "UpdateUserValue",
				"Email":       "UpdateUserValue",
				"FirstName":   "UpdateUserValue",
				"LastName":    "UpdateUserValue",
			},
		}
		errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "UpdateUser" {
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
			err := resourceAliCloudCloudSsoUserUpdate(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			default:
				assert.Nil(t, err)
				dCompare, _ := schema.InternalMap(p["alicloud_cloud_sso_user"].Schema).Data(dExisted.State(), nil)
				for key, value := range attributes {
					_ = dCompare.Set(key, value)
				}
				assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
			}
			if retryIndex >= len(errorCodes)-1 {
				break
			}
		}
	})

	// Read
	t.Run("Read", func(t *testing.T) {
		errorCodes := []string{"NonRetryableError", "Throttling", "nil", "{}"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "GetUser" {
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
			err := resourceAliCloudCloudSsoUserRead(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			case "{}":
				assert.Nil(t, err)
			}
		}
	})

	// Delete
	t.Run("Delete", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCloudssoClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudCloudSsoUserDelete(dExisted, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		attributesDiff := map[string]interface{}{}
		diff, err := newInstanceDiff("alicloud_cloud_sso_user", attributes, attributesDiff, dInit.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(p["alicloud_cloud_sso_user"].Schema).Data(dInit.State(), diff)
		errorCodes := []string{"NonRetryableError", "Throttling", "DeletionConflict.User.AccessAssigment", "nil", "EntityNotExists.User"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "DeleteUser" {
					switch errorCode {
					case "NonRetryableError", "EntityNotExists.User":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if errorCodes[retryIndex] == "nil" {
							ReadMockResponse = map[string]interface{}{}
							return ReadMockResponse, nil
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceAliCloudCloudSsoUserDelete(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			case "EntityNotExists.User":
				assert.Nil(t, err)
			}

		}
	})
}

const unitCloudSSOUserUnknownValue = "74D93920-ED26-11E3-AC10-0800200C9A66"

func TestUnitAliCloudCloudSSOUserPlanValidation(t *testing.T) {
	r := resourceAliCloudCloudSsoUser()
	ctx := context.Background()

	// A password that is unknown at plan time (for example from another
	// resource) must not be treated as missing when the reset flag changes.
	if _, err := r.Diff(ctx, nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id":                          "d-unit",
		"user_name":                             "u-unit",
		"password":                              unitCloudSSOUserUnknownValue,
		"require_password_reset_for_next_login": "true",
	}), nil); err != nil {
		t.Fatalf("unknown password must defer plan-time validation: %s", err)
	}

	// The same holds for an unknown generate_random_password.
	if _, err := r.Diff(ctx, nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id":                          "d-unit",
		"user_name":                             "u-unit",
		"generate_random_password":              unitCloudSSOUserUnknownValue,
		"require_password_reset_for_next_login": "true",
	}), nil); err != nil {
		t.Fatalf("unknown generate_random_password must defer plan-time validation: %s", err)
	}

	// An unknown reset flag defers to apply-time validation instead of failing the plan.
	if _, err := r.Diff(ctx, nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id":                          "d-unit",
		"user_name":                             "u-unit",
		"require_password_reset_for_next_login": unitCloudSSOUserUnknownValue,
	}), nil); err != nil {
		t.Fatalf("unknown require_password_reset_for_next_login must defer plan-time validation: %s", err)
	}

	// Known missing credentials are still rejected at plan time.
	_, err := r.Diff(ctx, nil, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id":                          "d-unit",
		"user_name":                             "u-unit",
		"require_password_reset_for_next_login": "true",
	}), nil)
	if err == nil || !strings.Contains(err.Error(), "requires a new `password`") {
		t.Fatalf("known missing credentials must be rejected at plan time, got %v", err)
	}
}

func TestUnitAliCloudCloudSSOUserPasswordRemovalValidation(t *testing.T) {
	r := resourceAliCloudCloudSsoUser()
	ctx := context.Background()

	prior := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"directory_id": "d-unit",
		"user_name":    "u-unit",
		"password":     "OldPassw0rd!",
	})
	prior.SetId("d-unit:u-unit")
	state := prior.State()

	// Removing password without switching to a random password is rejected at plan time.
	_, err := r.Diff(ctx, state, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id": "d-unit",
		"user_name":    "u-unit",
	}), nil)
	if err == nil || !strings.Contains(err.Error(), "`password` cannot be removed once set") {
		t.Fatalf("removing password must be rejected at plan time, got %v", err)
	}

	// Switching to a generated password is a valid write path.
	if _, err := r.Diff(ctx, state, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id":             "d-unit",
		"user_name":                "u-unit",
		"generate_random_password": "true",
	}), nil); err != nil {
		t.Fatalf("replacing password with generate_random_password must remain allowed: %s", err)
	}

	// Setting a new password remains allowed.
	if _, err := r.Diff(ctx, state, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id": "d-unit",
		"user_name":    "u-unit",
		"password":     "NewPassw0rd!",
	}), nil); err != nil {
		t.Fatalf("setting a new password must remain allowed: %s", err)
	}
}

func TestUnitAliCloudCloudSSOUserReplacementValidation(t *testing.T) {
	r := resourceAliCloudCloudSsoUser()
	ctx := context.Background()

	prior := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"directory_id": "d-unit",
		"user_name":    "u-unit",
		"password":     "OldPassw0rd!",
	})
	prior.SetId("d-unit:u-unit")
	state := prior.State()

	// Changing a ForceNew field replaces the user, so omitting the old password
	// must not trigger the in-place removal guard. The plan must still be a
	// real replacement plan, not merely free of validation errors.
	diff, err := r.Diff(ctx, state, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id": "d-unit",
		"user_name":    "u-new",
	}), nil)
	if err != nil {
		t.Fatalf("password removal on a replacement plan must be allowed: %s", err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("password removal with user_name change must plan a replacement, diff=%#v", diff)
	}

	// Replacing the user while keeping the same password may also change the
	// reset flag: the new user receives the configured password on create.
	diff, err = r.Diff(ctx, state, terraform.NewResourceConfigRaw(map[string]interface{}{
		"directory_id":                          "d-unit",
		"user_name":                             "u-new",
		"password":                              "OldPassw0rd!",
		"require_password_reset_for_next_login": "true",
	}), nil)
	if err != nil {
		t.Fatalf("reset flag change on a replacement plan must be allowed: %s", err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("reset flag change with user_name change must plan a replacement, diff=%#v", diff)
	}
}

type cloudSSOCapturedRequest struct {
	action string
	form   url.Values
}

// cloudSSOUserTestClient builds an Aliyun client whose "cloudsso" endpoint
// points at a local httptest server, so public Resource Diff/Apply exercises
// the real RPC serialization without touching the cloud.
func cloudSSOUserTestClient(t *testing.T, capture func(action string, form url.Values)) *tfclient.AliyunClient {
	t.Helper()
	return newCloudSSOUserTestClient(t, func(action string, form url.Values) map[string]interface{} {
		capture(action, form)
		response := map[string]interface{}{"RequestId": "test-request-id"}
		switch action {
		case "GetUser":
			response["User"] = map[string]interface{}{
				"UserId":      "u-unit",
				"UserName":    "u-unit",
				"Status":      "Enabled",
				"Description": "",
				"DisplayName": "",
				"Email":       "",
				"FirstName":   "",
				"LastName":    "",
			}
		case "GetUserMFAAuthenticationSettings":
			response["UserMFAAuthenticationSettings"] = "Enabled"
		case "ListMFADevicesForUser":
			response["MFADevices"] = []interface{}{}
		case "ResetUserPassword":
		default:
			t.Errorf("unexpected cloudsso API action %q", action)
		}
		return response
	})
}

func newCloudSSOUserTestClient(t *testing.T, handle func(action string, form url.Values) map[string]interface{}) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse cloudsso test request: %v", err)
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		response := handle(r.Form.Get("Action"), r.PostForm)
		if response == nil {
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
	cfg := &tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
		ClientConnectTimeout: 5000, ClientReadTimeout: 5000,
	}
	testClient, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("cloudsso", endpoint)
	return testClient
}

// TestUnitAliCloudCloudSSOUserResetPasswordRequestMatrix runs the public
// Resource Diff/Apply lifecycle against an isolated HTTP endpoint and pins the
// ResetUserPassword Action and parameter keys/values for the password,
// generate_random_password and require_password_reset_for_next_login matrix.
func TestUnitAliCloudCloudSSOUserResetPasswordRequestMatrix(t *testing.T) {
	baseState := func(extra map[string]interface{}) map[string]interface{} {
		state := map[string]interface{}{
			"directory_id":                "d-unit",
			"user_name":                   "u-unit",
			"status":                      "Enabled",
			"mfa_authentication_settings": "Enabled",
		}
		for k, v := range extra {
			state[k] = v
		}
		return state
	}
	baseConfig := func(extra map[string]interface{}) map[string]interface{} {
		cfg := map[string]interface{}{
			"directory_id": "d-unit",
			"user_name":    "u-unit",
		}
		for k, v := range extra {
			cfg[k] = v
		}
		return cfg
	}

	cases := []struct {
		name       string
		state      map[string]interface{}
		config     map[string]interface{}
		wantParams map[string]string
		wantAbsent []string
	}{
		{
			name:  "password with require true",
			state: baseState(nil),
			config: baseConfig(map[string]interface{}{
				"password":                              "NewPassw0rd!",
				"require_password_reset_for_next_login": true,
			}),
			wantParams: map[string]string{
				"DirectoryId":                      "d-unit",
				"UserId":                           "u-unit",
				"Password":                         "NewPassw0rd!",
				"RequirePasswordResetForNextLogin": "true",
			},
			wantAbsent: []string{"GenerateRandomPassword"},
		},
		{
			name:  "generate random password with require true",
			state: baseState(nil),
			config: baseConfig(map[string]interface{}{
				"generate_random_password":              true,
				"require_password_reset_for_next_login": true,
			}),
			wantParams: map[string]string{
				"DirectoryId":                      "d-unit",
				"UserId":                           "u-unit",
				"GenerateRandomPassword":           "true",
				"RequirePasswordResetForNextLogin": "true",
			},
			wantAbsent: []string{"Password"},
		},
		{
			name: "password-only change keeps require true",
			state: baseState(map[string]interface{}{
				"password":                              "OldPassw0rd!",
				"require_password_reset_for_next_login": true,
			}),
			config: baseConfig(map[string]interface{}{
				"password":                              "NewPassw0rd!",
				"require_password_reset_for_next_login": true,
			}),
			wantParams: map[string]string{
				"DirectoryId":                      "d-unit",
				"UserId":                           "u-unit",
				"Password":                         "NewPassw0rd!",
				"RequirePasswordResetForNextLogin": "true",
			},
			wantAbsent: []string{"GenerateRandomPassword"},
		},
		{
			name: "require true to false sends explicit false",
			state: baseState(map[string]interface{}{
				"password":                              "OldPassw0rd!",
				"require_password_reset_for_next_login": true,
			}),
			config: baseConfig(map[string]interface{}{
				"password":                              "NewPassw0rd!",
				"require_password_reset_for_next_login": false,
			}),
			wantParams: map[string]string{
				"DirectoryId":                      "d-unit",
				"UserId":                           "u-unit",
				"Password":                         "NewPassw0rd!",
				"RequirePasswordResetForNextLogin": "false",
			},
			wantAbsent: []string{"GenerateRandomPassword"},
		},
		{
			name: "generate random password require true to false sends explicit false",
			state: baseState(map[string]interface{}{
				"generate_random_password":              true,
				"require_password_reset_for_next_login": true,
			}),
			config: baseConfig(map[string]interface{}{
				"generate_random_password":              true,
				"require_password_reset_for_next_login": false,
			}),
			wantParams: map[string]string{
				"DirectoryId":                      "d-unit",
				"UserId":                           "u-unit",
				"GenerateRandomPassword":           "true",
				"RequirePasswordResetForNextLogin": "false",
			},
			wantAbsent: []string{"Password"},
		},
		{
			name: "password removed while generate random password is enabled",
			state: baseState(map[string]interface{}{
				"password": "OldPassw0rd!",
			}),
			config: baseConfig(map[string]interface{}{
				"generate_random_password": true,
			}),
			wantParams: map[string]string{
				"DirectoryId":            "d-unit",
				"UserId":                 "u-unit",
				"GenerateRandomPassword": "true",
			},
			wantAbsent: []string{"Password", "RequirePasswordResetForNextLogin"},
		},
		{
			name: "password change with omitted reset flag",
			state: baseState(map[string]interface{}{
				"password": "OldPassw0rd!",
			}),
			config: baseConfig(map[string]interface{}{
				"password": "NewPassw0rd!",
			}),
			wantParams: map[string]string{
				"DirectoryId": "d-unit",
				"UserId":      "u-unit",
				"Password":    "NewPassw0rd!",
			},
			wantAbsent: []string{"GenerateRandomPassword", "RequirePasswordResetForNextLogin"},
		},
		{
			name: "password change with explicit false reset flag",
			state: baseState(map[string]interface{}{
				"password":                              "OldPassw0rd!",
				"generate_random_password":              false,
				"require_password_reset_for_next_login": false,
			}),
			config: baseConfig(map[string]interface{}{
				"password":                              "NewPassw0rd!",
				"generate_random_password":              false,
				"require_password_reset_for_next_login": false,
			}),
			wantParams: map[string]string{
				"DirectoryId": "d-unit",
				"UserId":      "u-unit",
				"Password":    "NewPassw0rd!",
			},
			wantAbsent: []string{"GenerateRandomPassword", "RequirePasswordResetForNextLogin"},
		},
		{
			name:  "generate random password with omitted reset flag",
			state: baseState(nil),
			config: baseConfig(map[string]interface{}{
				"generate_random_password": true,
			}),
			wantParams: map[string]string{
				"DirectoryId":            "d-unit",
				"UserId":                 "u-unit",
				"GenerateRandomPassword": "true",
			},
			wantAbsent: []string{"Password", "RequirePasswordResetForNextLogin"},
		},
	}

	r := resourceAliCloudCloudSsoUser()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var captured []cloudSSOCapturedRequest
			testClient := cloudSSOUserTestClient(t, func(action string, form url.Values) {
				mu.Lock()
				captured = append(captured, cloudSSOCapturedRequest{action: action, form: form})
				mu.Unlock()
			})
			prior := schema.TestResourceDataRaw(t, r.Schema, tc.state)
			prior.SetId("d-unit:u-unit")
			state := prior.State()
			diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(tc.config), testClient)
			if err != nil {
				t.Fatalf("diff failed: %v", err)
			}
			if diff == nil {
				t.Fatal("expected an in-place diff")
			}
			if diff.RequiresNew() {
				t.Fatalf("expected an in-place update, got a replacement diff: %#v", diff)
			}
			if _, diags := r.Apply(context.Background(), state, diff, testClient); diags.HasError() {
				t.Fatalf("apply failed: %v", diags)
			}

			mu.Lock()
			requests := append([]cloudSSOCapturedRequest(nil), captured...)
			mu.Unlock()
			var resetForms []url.Values
			for _, req := range requests {
				switch req.action {
				case "ResetUserPassword":
					resetForms = append(resetForms, req.form)
				case "GetUser", "GetUserMFAAuthenticationSettings", "ListMFADevicesForUser":
				default:
					t.Errorf("unexpected cloudsso API action %q", req.action)
				}
			}
			if len(resetForms) != 1 {
				t.Fatalf("expected exactly one ResetUserPassword request, got %d", len(resetForms))
			}
			form := resetForms[0]
			for key, want := range tc.wantParams {
				if values, ok := form[key]; !ok || len(values) == 0 {
					t.Errorf("ResetUserPassword missing %s, want %q", key, want)
				} else if got := values[0]; got != want {
					t.Errorf("ResetUserPassword %s = %q, want %q", key, got, want)
				}
			}
			for _, key := range tc.wantAbsent {
				if values, ok := form[key]; ok && len(values) > 0 {
					t.Errorf("ResetUserPassword must not send %s, got %v", key, values)
				}
			}
			for key := range form {
				switch key {
				case "DirectoryId", "UserId", "Password", "GenerateRandomPassword", "RequirePasswordResetForNextLogin":
				default:
					t.Errorf("unexpected ResetUserPassword parameter %s=%v", key, form[key])
				}
			}
		})
	}
}
