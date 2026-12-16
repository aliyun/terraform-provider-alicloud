package privatelink

import (
	"context"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestUnitAlicloudPrivatelinkVpcEndpointServiceUser(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_privatelink_vpc_endpoint_service_user"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_privatelink_vpc_endpoint_service_user"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"user_id":    "AddUserToVpcEndpointServiceValue",
		"service_id": "AddUserToVpcEndpointServiceValue",
		"dry_run":    false,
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
	rawClient, err := unitTestSharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*connectivity.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// ListVpcEndpointServiceUsers
		"Users": []interface{}{
			map[string]interface{}{},
		},
	}
	CreateMockResponse := map[string]interface{}{
		// AddUserToVpcEndpointService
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_privatelink_vpc_endpoint_service_user", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewPrivatelinkClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAliCloudPrivateLinkVpcEndpointServiceUserCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// ListVpcEndpointServiceUsers Response
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "AddUserToVpcEndpointService" {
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
		err := resourceAliCloudPrivateLinkVpcEndpointServiceUserCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_privatelink_vpc_endpoint_service_user"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	err = resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate(dExisted, rawClient)
	assert.NotNil(t, err)

	// Read
	attributesDiff := map[string]interface{}{}
	diff, err := newInstanceDiff("alicloud_privatelink_vpc_endpoint_service_user", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_privatelink_vpc_endpoint_service_user"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ListVpcEndpointServiceUsers" {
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
		err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&connectivity.AliyunClient{}), "NewPrivatelinkClient", func(_ *connectivity.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	attributesDiff = map[string]interface{}{}
	diff, err = newInstanceDiff("alicloud_privatelink_vpc_endpoint_service_user", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_privatelink_vpc_endpoint_service_user"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "EndpointServiceNotFound"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "RemoveUserFromVpcEndpointService" {
				switch errorCode {
				case "NonRetryableError", "EndpointServiceNotFound":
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
		err := resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "EndpointServiceNotFound":
			assert.Nil(t, err)
		}
	}

}

// serviceUserUnitRawConfig builds the raw (cty) configuration CustomizeDiff
// reads: only the attributes the user actually wrote are non-null, which is
// what distinguishes an explicit user_id from the computed value the state
// may retain.
func serviceUserUnitRawConfig(userId, userArn cty.Value) cty.Value {
	return cty.ObjectVal(map[string]cty.Value{
		"dry_run":    cty.NullVal(cty.Bool),
		"service_id": cty.StringVal("epsrv-unit"),
		"user_arn":   userArn,
		"user_id":    userId,
	})
}

func serviceUserUnitAttr(v string) cty.Value {
	if v == "" {
		return cty.NullVal(cty.String)
	}
	if v == "(unknown)" {
		return cty.UnknownVal(cty.String)
	}
	return cty.StringVal(v)
}

// serviceUserUnitState builds the prior state the diff runs against, with the
// raw config the SDK propagates into ResourceDiff.GetRawConfig().
func serviceUserUnitState(t *testing.T, id string, attributes map[string]interface{}, raw cty.Value) *sdkterraform.InstanceState {
	t.Helper()
	data := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, attributes)
	if id != "" {
		data.SetId(id)
	}
	state := data.State()
	state.RawConfig = raw
	return state
}

func serviceUserUnitDiff(t *testing.T, state *sdkterraform.InstanceState, config map[string]interface{}) error {
	t.Helper()
	_, err := ResourceVpcEndpointServiceUser().Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(config), nil)
	return err
}

// TestUnitAlicloudPrivatelinkVpcEndpointServiceUserRawConfigValidation covers
// the plan-time guard that keeps an explicit user_id from being silently
// widened into a wildcard or another account's whitelist entry.
func TestUnitAlicloudPrivatelinkVpcEndpointServiceUserRawConfigValidation(t *testing.T) {
	cases := []struct {
		name      string
		userId    string
		userArn   string
		wantError string
	}{
		{
			name:      "explicit user_id with wildcard user_arn is rejected",
			userId:    "1234567890",
			userArn:   "*",
			wantError: `user_arn "*" cannot be combined with an explicit user_id`,
		},
		{
			name:      "explicit user_id with another account's arn is rejected",
			userId:    "1234567890",
			userArn:   "acs:ram:*:9876543210:*",
			wantError: `resolves to account "9876543210", which conflicts with the explicitly configured user_id "1234567890"`,
		},
		{
			name:    "explicit user_id with a consistent account arn is allowed",
			userId:  "1234567890",
			userArn: "acs:ram:*:1234567890:*",
		},
		{
			name:    "wildcard user_arn without an explicit user_id is allowed",
			userId:  "",
			userArn: "*",
		},
		{
			name:    "explicit user_id alone is allowed",
			userId:  "1234567890",
			userArn: "",
		},
		{
			name:    "unknown user_id defers the conflict check",
			userId:  "(unknown)",
			userArn: "*",
		},
		{
			name:    "unknown user_arn defers the conflict check",
			userId:  "1234567890",
			userArn: "(unknown)",
		},
		{
			name:    "arn without an account uid is not compared to user_id",
			userId:  "1234567890",
			userArn: "acs:ram:*:*:user/foo",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateVpcEndpointServiceUserRawConfig(serviceUserUnitRawConfig(serviceUserUnitAttr(tc.userId), serviceUserUnitAttr(tc.userArn)))
			if tc.wantError == "" {
				if err != nil {
					t.Fatalf("unexpected plan-time rejection: %s", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected a plan-time rejection containing %q", tc.wantError)
			}
			if !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("plan-time rejection = %q, want it to contain %q", err.Error(), tc.wantError)
			}
		})
	}
	if err := validateVpcEndpointServiceUserRawConfig(cty.NullVal(cty.EmptyObject)); err != nil {
		t.Fatalf("null raw config must be skipped, got %s", err)
	}
}

// TestUnitAlicloudPrivatelinkVpcEndpointServiceUserCustomizeDiff runs the
// resource diff itself, covering the CustomizeDiff wiring: the raw config only
// carries what the user wrote, so a computed user_id retained in the state
// next to user_arn="*" must stay allowed, while explicit conflicts are
// rejected on both create and update plans.
func TestUnitAlicloudPrivatelinkVpcEndpointServiceUserCustomizeDiff(t *testing.T) {
	const consistentArn = "acs:ram:*:1234567890:*"
	existingState := func(t *testing.T, raw cty.Value) *sdkterraform.InstanceState {
		t.Helper()
		return serviceUserUnitState(t, "epsrv-unit:1234567890:"+consistentArn, map[string]interface{}{
			"service_id": "epsrv-unit",
			"user_id":    "1234567890",
			"user_arn":   consistentArn,
		}, raw)
	}

	cases := []struct {
		name      string
		config    map[string]interface{}
		raw       cty.Value
		state     func(t *testing.T, raw cty.Value) *sdkterraform.InstanceState
		wantError string
	}{
		{
			name: "update swapping the arn to the wildcard while keeping user_id is rejected",
			config: map[string]interface{}{
				"service_id": "epsrv-unit",
				"user_id":    "1234567890",
				"user_arn":   "*",
			},
			raw:       serviceUserUnitRawConfig(serviceUserUnitAttr("1234567890"), serviceUserUnitAttr("*")),
			state:     existingState,
			wantError: `user_arn "*" cannot be combined with an explicit user_id`,
		},
		{
			name: "update swapping the arn to another account while keeping user_id is rejected",
			config: map[string]interface{}{
				"service_id": "epsrv-unit",
				"user_id":    "1234567890",
				"user_arn":   "acs:ram:*:9876543210:*",
			},
			raw:       serviceUserUnitRawConfig(serviceUserUnitAttr("1234567890"), serviceUserUnitAttr("acs:ram:*:9876543210:*")),
			state:     existingState,
			wantError: `resolves to account "9876543210", which conflicts with the explicitly configured user_id "1234567890"`,
		},
		{
			name: "update keeping a consistent arn next to user_id is planned",
			config: map[string]interface{}{
				"service_id": "epsrv-unit",
				"user_id":    "1234567890",
				"user_arn":   consistentArn,
			},
			raw:   serviceUserUnitRawConfig(serviceUserUnitAttr("1234567890"), serviceUserUnitAttr(consistentArn)),
			state: existingState,
		},
		{
			name: "wildcard arn with only a computed user_id retained in the state is planned",
			config: map[string]interface{}{
				"service_id": "epsrv-unit",
				"user_arn":   "*",
			},
			raw:   serviceUserUnitRawConfig(serviceUserUnitAttr(""), serviceUserUnitAttr("*")),
			state: existingState,
		},
		{
			name: "create pairing an explicit user_id with the wildcard arn is rejected",
			config: map[string]interface{}{
				"service_id": "epsrv-unit",
				"user_id":    "1234567890",
				"user_arn":   "*",
			},
			raw:       serviceUserUnitRawConfig(serviceUserUnitAttr("1234567890"), serviceUserUnitAttr("*")),
			state:     nil,
			wantError: `user_arn "*" cannot be combined with an explicit user_id`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state *sdkterraform.InstanceState
			if tc.state != nil {
				state = tc.state(t, tc.raw)
			} else if tc.raw != cty.NilVal {
				// A create plan still runs against an (empty) prior state,
				// which is where the SDK takes the raw config from.
				state = &sdkterraform.InstanceState{RawConfig: tc.raw}
			}
			err := serviceUserUnitDiff(t, state, tc.config)
			if tc.wantError == "" {
				if err != nil {
					t.Fatalf("unexpected plan-time rejection: %s", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected a plan-time rejection containing %q", tc.wantError)
			}
			if !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("plan-time rejection = %q, want it to contain %q", err.Error(), tc.wantError)
			}
		})
	}
}

// TestUnitAlicloudPrivatelinkVpcEndpointServiceUserImportState covers the
// import guard: contradictory three-part ids are rejected before any API call
// instead of silently managing a different whitelist entry than the id names.
func TestUnitAlicloudPrivatelinkVpcEndpointServiceUserImportState(t *testing.T) {
	cases := []struct {
		name      string
		id        string
		wantError string
	}{
		{
			name:      "wildcard arn with a user_id segment is rejected",
			id:        "epsrv-unit:1234567890:*",
			wantError: `user_arn "*" cannot be combined with the user_id segment "1234567890"`,
		},
		{
			name:      "arn resolving to another account is rejected",
			id:        "epsrv-unit:1234567890:acs:ram:*:9876543210:*",
			wantError: `resolves to account "9876543210", which conflicts with the user_id segment "1234567890"`,
		},
		{
			name: "consistent arn with its user_id segment imports",
			id:   "epsrv-unit:1234567890:acs:ram:*:1234567890:*",
		},
		{
			name: "two-part id imports",
			id:   "epsrv-unit:1234567890",
		},
		{
			name: "wildcard entry with an empty user_id segment imports",
			id:   "epsrv-unit::*",
		},
		{
			name:      "id without a user segment is rejected",
			id:        "epsrv-unit",
			wantError: "invalid resource id epsrv-unit, expected format <service_id>:<user_id> or <service_id>:<user_id>:<user_arn>",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
				"service_id": "epsrv-unit",
			})
			data.SetId(tc.id)
			results, err := resourceAliCloudPrivateLinkVpcEndpointServiceUserImportState(data, nil)
			if tc.wantError == "" {
				if err != nil {
					t.Fatalf("unexpected import rejection: %s", err)
				}
				if len(results) != 1 || results[0] != data || results[0].Id() != tc.id {
					t.Fatalf("import must keep the passthrough result for %q", tc.id)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected an import rejection containing %q", tc.wantError)
			}
			if !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("import rejection = %q, want it to contain %q", err.Error(), tc.wantError)
			}
		})
	}
}
