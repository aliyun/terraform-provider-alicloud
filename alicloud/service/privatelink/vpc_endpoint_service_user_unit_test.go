package privatelink

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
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
		"user_id":    "1234567890",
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
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// ListVpcEndpointServiceUsers
		"Users": []interface{}{
			map[string]interface{}{"UserId": 1234567890},
		},
	}
	CreateMockResponse := map[string]interface{}{
		// AddUserToVpcEndpointService
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		message := errorCode
		if errorCode == "EndpointServiceNotFound" {
			// Contract shape: the message does not contain "NotFound", so
			// errs.NotFoundError alone cannot recognize this code.
			message = "The specified Service does not exist."
		}
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(message),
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
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewPrivatelinkClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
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
	// dExisted carries no pending changes, so Update returns without any
	// API call; the update lifecycle itself is covered by
	// TestUnitAlicloudPrivatelinkVpcEndpointServiceUserUpdateRemoveNotFound.
	err = resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate(dExisted, rawClient)
	assert.NoError(t, err)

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
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewPrivatelinkClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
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
		{
			name:    "leading-zero arn of the same account as user_id is allowed",
			userId:  "1234567890",
			userArn: "acs:ram:*:01234567890:*",
		},
		{
			name:    "leading-zero user_id with the arn of the same account is allowed",
			userId:  "0123456789",
			userArn: "acs:ram:*:123456789:*",
		},
		{
			name:      "leading-zero arn of another account is still rejected",
			userId:    "1234567890",
			userArn:   "acs:ram:*:009876543210:*",
			wantError: `resolves to account "9876543210", which conflicts with the explicitly configured user_id "1234567890"`,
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
			name: "leading-zero user_id segment with the decimal arn of the same account imports",
			id:   "epsrv-unit:0123456789:acs:ram:*:123456789:*",
		},
		{
			name: "raw unnormalizable arn segment imports without rewrite",
			id:   "epsrv-unit:1234567890:alice",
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

func TestUnitPrivateLinkEndpointServiceUserUid(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
		want  int64
		ok    bool
	}{
		{name: "int", value: 123, want: 123, ok: true},
		{name: "int64 max", value: int64(9223372036854775807), want: 9223372036854775807, ok: true},
		{name: "integral float64", value: float64(123), want: 123, ok: true},
		{name: "fractional float64", value: 123.5, ok: false},
		{name: "float64 overflow", value: float64(1 << 63), ok: false},
		{name: "json number", value: json.Number("9223372036854775807"), want: 9223372036854775807, ok: true},
		{name: "json fractional number", value: json.Number("12.5"), ok: false},
		{name: "decimal string", value: "123", want: 123, ok: true},
		{name: "signed string", value: "+123", ok: false},
		{name: "negative string", value: "-123", ok: false},
		{name: "non numeric string", value: "12a", ok: false},
		{name: "empty string", value: "", ok: false},
		{name: "nil", value: nil, ok: false},
		{name: "bool", value: true, ok: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := privateLinkEndpointServiceUserUid(tc.value)
			assert.Equal(t, tc.ok, ok)
			if tc.ok {
				assert.Equal(t, tc.want, got)
			}
		})
	}
}

func TestUnitPrivateLinkEndpointServiceUserCreateRejectsConflictWithoutRequest(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-test",
		"user_id":    "1234567890123456",
		"user_arn":   "acs:ram:*:6543210987654321:*",
	})
	d.MarkNewResource()
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{}, nil
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserCreate(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.ErrorContains(t, err, "Mismatch.UserIdAndUserArn")
	assert.Zero(t, calls)
	assert.Empty(t, d.Id())
}

func TestUnitPrivateLinkEndpointServiceUserReadUidOnlyClearsResponseArn(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-test",
		"user_id":    "1234567890123456",
	})
	d.SetId("epsrv-test:1234567890123456")
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		assert.Equal(t, "ListVpcEndpointServiceUsers", action)
		assert.Equal(t, "Users", query["UserListType"])
		return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
			"UserId":  json.Number("1234567890123456"),
			"UserARN": "acs:ram:*:1234567890123456:*",
		}}}, nil
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
	assert.Equal(t, "1234567890123456", d.Get("user_id"))
	assert.Empty(t, d.Get("user_arn"))
	assert.Equal(t, "epsrv-test:1234567890123456", d.Id())
}

func TestUnitPrivateLinkEndpointServiceUserLegacyEquivalentArnUpgrade(t *testing.T) {
	const (
		legacyId = "epsrv-test:1234567890123456"
		userId   = "1234567890123456"
		userArn  = "acs:ram:*:1234567890123456:*"
	)
	config := map[string]interface{}{
		"service_id": "epsrv-test",
		"user_id":    userId,
		"user_arn":   userArn,
	}
	raw := serviceUserUnitRawConfig(serviceUserUnitAttr(userId), serviceUserUnitAttr(userArn))
	state := serviceUserUnitState(t, legacyId, config, raw)
	var actions []string
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		actions = append(actions, action)
		assert.Equal(t, "ListVpcEndpointServiceUsers", action)
		assert.Equal(t, "Users", query["UserListType"])
		return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
			"UserId":  json.Number(userId),
			"UserARN": userArn,
		}}}, nil
	})
	defer patches.Reset()

	for cycle := 1; cycle <= 2; cycle++ {
		refreshState := state
		refreshState.RawConfig = cty.NullVal(cty.EmptyObject)
		data, err := schema.InternalMap(ResourceVpcEndpointServiceUser().Schema).Data(refreshState, nil)
		if err != nil {
			t.Fatalf("cycle %d: failed to build legacy state reader: %s", cycle, err)
		}
		if err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(data, &tfclient.AliyunClient{}); err != nil {
			t.Fatalf("cycle %d: legacy state refresh failed: %s", cycle, err)
		}
		assert.Equal(t, legacyId, data.Id())
		assert.Equal(t, userId, data.Get("user_id"))
		assert.Equal(t, userArn, data.Get("user_arn"))

		state = data.State()
		state.RawConfig = raw
		diff, err := ResourceVpcEndpointServiceUser().Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(config), nil)
		if err != nil {
			t.Fatalf("cycle %d: unchanged legacy config produced an error: %s", cycle, err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("cycle %d: unchanged legacy config produced a diff: %#v", cycle, diff)
		}
	}
	assert.Equal(t, []string{"ListVpcEndpointServiceUsers", "ListVpcEndpointServiceUsers"}, actions)
}

func TestUnitPrivateLinkEndpointServiceUserReadClassifiesResponses(t *testing.T) {
	id := "epsrv-test:1234567890123456"
	cases := []struct {
		name      string
		response  map[string]interface{}
		notFound  bool
		wantError bool
	}{
		{name: "missing list", response: map[string]interface{}{}, notFound: true},
		{name: "empty list", response: map[string]interface{}{"Users": []interface{}{}}, notFound: true},
		{name: "null list", response: map[string]interface{}{"Users": nil}, wantError: true},
		{name: "non array list", response: map[string]interface{}{"Users": "bad"}, wantError: true},
		{name: "non object entry", response: map[string]interface{}{"Users": []interface{}{"bad"}}, wantError: true},
		{name: "missing uid", response: map[string]interface{}{"Users": []interface{}{map[string]interface{}{}}}, wantError: true},
		{name: "null uid", response: map[string]interface{}{"Users": []interface{}{map[string]interface{}{"UserId": nil}}}, wantError: true},
		{name: "fractional uid", response: map[string]interface{}{"Users": []interface{}{map[string]interface{}{"UserId": 123.5}}}, wantError: true},
		{name: "overflow uid", response: map[string]interface{}{"Users": []interface{}{map[string]interface{}{"UserId": float64(1 << 63)}}}, wantError: true},
		{name: "second exact match", response: map[string]interface{}{"Users": []interface{}{map[string]interface{}{"UserId": json.Number("1")}, map[string]interface{}{"UserId": json.Number("1234567890123456")}}}},
		{name: "no match", response: map[string]interface{}{"Users": []interface{}{map[string]interface{}{"UserId": json.Number("1")}}}, notFound: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service := &PrivateLinkServiceV2{client: &tfclient.AliyunClient{}}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				return tc.response, nil
			})
			object, err := service.DescribePrivateLinkVpcEndpointServiceUser(id)
			patches.Reset()
			if tc.wantError {
				assert.Error(t, err)
				assert.False(t, errs.NotFoundError(err))
				assert.Nil(t, object)
				return
			}
			if tc.notFound {
				assert.Error(t, err)
				assert.True(t, errs.NotFoundError(err))
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, object)
		})
	}
}

// serviceUserUnitEndpointServiceNotFoundError is the contract error returned
// by RemoveUserFromVpcEndpointService when the parent endpoint service (or the
// whitelist entry) no longer exists: HTTP 400 with code EndpointServiceNotFound
// and a message that does not contain "NotFound", so errs.NotFoundError alone
// does not classify it as missing.
func serviceUserUnitEndpointServiceNotFoundError() error {
	return serviceUserUnitAPIError("EndpointServiceNotFound", "The specified Service does not exist.", 400)
}

// serviceUserUnitAPIError builds a tea.SDKError shaped like the one
// client.formatError produces: the response payload is serialized into Data.
func serviceUserUnitAPIError(code, message string, statusCode int) error {
	payload, err := json.Marshal(map[string]string{
		"Code":    code,
		"Message": message,
	})
	if err != nil {
		panic(err)
	}
	return serviceUserUnitAPIErrorWithData(code, message, string(payload), statusCode)
}

// serviceUserUnitAPIErrorWithData builds a tea.SDKError with an explicit
// response Data string so tests can cover polluted payloads.
func serviceUserUnitAPIErrorWithData(code, message, data string, statusCode int) error {
	return &tea.SDKError{
		Code:       helper.String(code),
		Data:       helper.String(data),
		Message:    helper.String(message),
		StatusCode: tea.Int(statusCode),
	}
}

// serviceUserUnitUpdateData builds the ResourceData Update receives when
// user_arn changes from oldArn to newArn on an existing whitelist entry.
func serviceUserUnitUpdateData(t *testing.T, id string, attributes map[string]interface{}, attributesDiff map[string]interface{}) *schema.ResourceData {
	t.Helper()
	stateData := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, attributes)
	stateData.SetId(id)
	state := stateData.State()
	oldAttributes := make(map[string]interface{}, len(attributes))
	for key, value := range attributes {
		oldAttributes[key] = value
	}
	diff, err := newInstanceDiff("alicloud_privatelink_vpc_endpoint_service_user", oldAttributes, attributesDiff, state)
	if err != nil {
		t.Fatalf("failed to build update diff: %s", err)
	}
	data, err := schema.InternalMap(ResourceVpcEndpointServiceUser().Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("failed to build update resource data: %s", err)
	}
	return data
}

// TestUnitAlicloudPrivatelinkVpcEndpointServiceUserDeleteNotFound covers the
// idempotent delete contract: the exact EndpointServiceNotFound contract code
// means the parent service or entry is already gone, while permission and
// parameter 400/403 errors still fail the delete.
func TestUnitAlicloudPrivatelinkVpcEndpointServiceUserDeleteNotFound(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	const id = "epsrv-unit:1234567890:acs:ram:*:1234567890:*"

	// Guard the fixture: the realistic contract error must bypass the generic
	// NotFoundError helper, otherwise the test could not regress the defect.
	if errs.NotFoundError(serviceUserUnitEndpointServiceNotFoundError()) {
		t.Fatal("EndpointServiceNotFound fixture must not be classified by errs.NotFoundError")
	}

	newDeleteData := func(t *testing.T) *schema.ResourceData {
		t.Helper()
		data := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
			"service_id": "epsrv-unit",
			"user_id":    "1234567890",
			"user_arn":   "acs:ram:*:1234567890:*",
		})
		data.SetId(id)
		return data
	}

	cases := []struct {
		name    string
		apiErr  error
		wantErr bool
	}{
		{
			name:   "missing parent service is treated as already deleted",
			apiErr: serviceUserUnitEndpointServiceNotFoundError(),
		},
		{
			name:    "permission denied is not treated as not found",
			apiErr:  serviceUserUnitAPIError("Forbidden.RAM", "The user is not authorized to perform this operation.", 403),
			wantErr: true,
		},
		{
			name:    "operation denied is not treated as not found",
			apiErr:  serviceUserUnitAPIError("EndpointServiceOperationDenied", "The operation is denied.", 400),
			wantErr: true,
		},
		{
			name:    "missing user arn parameter is not treated as not found",
			apiErr:  serviceUserUnitAPIError("MissingParam.UserArn", "The parameter UserArn is missing.", 400),
			wantErr: true,
		},
		{
			name:    "mismatched user identity is not treated as not found",
			apiErr:  serviceUserUnitAPIError("Mismatch.UserIdAndUserArn", "The specified UserId and UserArn do not match.", 400),
			wantErr: true,
		},
		{
			name:    "code prefix of the contract code is not treated as not found",
			apiErr:  serviceUserUnitAPIError("EndpointService", "The operation is denied.", 403),
			wantErr: true,
		},
		{
			name:    "polluted response data is not treated as not found",
			apiErr:  serviceUserUnitAPIErrorWithData("Forbidden.RAM", "The user is not authorized to perform this operation.", `{"Code":"Forbidden.RAM","Message":"The user is not authorized to perform this operation.","Detail":"EndpointServiceNotFound"}`, 403),
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var requests []map[string]interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, apiName string, _, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
				if apiName != "RemoveUserFromVpcEndpointService" {
					return nil, fmt.Errorf("unexpected API call %s", apiName)
				}
				requests = append(requests, body)
				return nil, tc.apiErr
			})
			err := resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete(newDeleteData(t), rawClient)
			patches.Reset()
			if len(requests) != 1 {
				t.Fatalf("expected one RemoveUserFromVpcEndpointService request, got %d", len(requests))
			}
			if got := requests[0]["ServiceId"]; got != "epsrv-unit" {
				t.Fatalf("unexpected ServiceId %v", got)
			}
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected delete to return the API error")
				}
				return
			}
			if err != nil {
				t.Fatalf("expected delete to converge as already deleted, got %s", err)
			}
		})
	}
}

func TestUnitPrivateLinkEndpointServiceUserReadRejectsInvalidArn(t *testing.T) {
	service := &PrivateLinkServiceV2{client: &tfclient.AliyunClient{}}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		return map[string]interface{}{"UserARNs": []interface{}{map[string]interface{}{"UserARN": "not-an-arn"}}}, nil
	})
	object, err := service.DescribePrivateLinkVpcEndpointServiceUser("epsrv-test::acs:ram:*:1234567890123456:*")
	patches.Reset()
	assert.Error(t, err)
	assert.False(t, errs.NotFoundError(err))
	assert.Nil(t, object)
}

func TestUnitPrivateLinkEndpointServiceUserDeleteUsesSingleIdIdentity(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-test",
		"user_id":    "legacy-non-numeric-user",
		"user_arn":   "not-an-arn",
	})
	d.SetId("epsrv-test:1234567890123456")
	var got map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
		assert.Equal(t, "RemoveUserFromVpcEndpointService", action)
		got = body
		return map[string]interface{}{}, nil
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NoError(t, err)
	assert.Equal(t, "1234567890123456", got["UserId"])
	assert.NotContains(t, got, "UserARN")
}

// TestUnitPrivateLinkEndpointServiceUsersMergesViews covers the default query
// with user_list_type unset: both whitelist views are fetched, deduplicated by
// user_id, and the UserARNs view is authoritative for the ARN.
func TestUnitPrivateLinkEndpointServiceUsersMergesViews(t *testing.T) {
	d := schema.TestResourceDataRaw(t, DataSourceVpcEndpointServiceUsers().Schema, map[string]interface{}{"service_id": "epsrv-test"})
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		switch request["UserListType"] {
		case "Users":
			return map[string]interface{}{"Users": []interface{}{map[string]interface{}{"UserId": json.Number("1234567890123456")}}}, nil
		case "UserARNs":
			return map[string]interface{}{"UserARNs": []interface{}{map[string]interface{}{"UserARN": "acs:ram:*:1234567890123456:*"}}}, nil
		}
		return map[string]interface{}{}, nil
	})
	err := dataSourceAlicloudPrivatelinkVpcEndpointServiceUsersRead(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NoError(t, err)
	assert.Equal(t, 2, calls)
	users := d.Get("users").([]interface{})
	assert.Len(t, users, 1)
	entry := users[0].(map[string]interface{})
	assert.Equal(t, "epsrv-test:1234567890123456", entry["id"])
	assert.Equal(t, "1234567890123456", entry["user_id"])
	assert.Equal(t, "acs:ram:*:1234567890123456:*", entry["user_arn"])
	assert.Equal(t, []interface{}{"epsrv-test:1234567890123456"}, d.Get("ids"))
}

// TestUnitPrivateLinkEndpointServiceUsersFollowsNextTokenWithoutSupplementaryKey
// covers the merged default query: a page from the supplementary UserARNs view
// that omits its list key must not stop pagination, or later pages of the view
// would be silently dropped.
func TestUnitPrivateLinkEndpointServiceUsersFollowsNextTokenWithoutSupplementaryKey(t *testing.T) {
	d := schema.TestResourceDataRaw(t, DataSourceVpcEndpointServiceUsers().Schema, map[string]interface{}{"service_id": "epsrv-test"})
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		switch request["UserListType"] {
		case "Users":
			return map[string]interface{}{"Users": []interface{}{map[string]interface{}{"UserId": json.Number("111")}}}, nil
		case "UserARNs":
			if request["NextToken"] == "page-2" {
				return map[string]interface{}{"UserARNs": []interface{}{map[string]interface{}{"UserARN": "acs:ram:*:222:*"}}}, nil
			}
			// The first page of the supplementary view omits UserARNs but
			// still reports a NextToken.
			return map[string]interface{}{"NextToken": "page-2"}, nil
		}
		return map[string]interface{}{}, nil
	})
	err := dataSourceAlicloudPrivatelinkVpcEndpointServiceUsersRead(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NoError(t, err)
	assert.Equal(t, 3, calls)
	users := d.Get("users").([]interface{})
	assert.Len(t, users, 2)
	assert.Equal(t, "epsrv-test:111", users[0].(map[string]interface{})["id"])
	assert.Equal(t, "epsrv-test:222", users[1].(map[string]interface{})["id"])
	assert.Equal(t, []interface{}{"epsrv-test:111", "epsrv-test:222"}, d.Get("ids"))
}

// TestUnitPrivateLinkEndpointServiceUserReadEmptyArnSegmentUidOnly covers an
// id whose third segment is empty (<service_id>:<user_id>:): Read must treat
// it as the two-segment form — the same parts[2] != "" classification Delete
// and Update use — instead of failing to normalize an ARN of "".
func TestUnitPrivateLinkEndpointServiceUserReadEmptyArnSegmentUidOnly(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-test",
		"user_id":    "1234567890123456",
	})
	d.SetId("epsrv-test:1234567890123456:")
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		assert.Equal(t, "ListVpcEndpointServiceUsers", action)
		assert.Equal(t, "Users", query["UserListType"])
		return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
			"UserId":  json.Number("1234567890123456"),
			"UserARN": "acs:ram:*:1234567890123456:*",
		}}}, nil
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
	assert.Equal(t, "1234567890123456", d.Get("user_id"))
	assert.Empty(t, d.Get("user_arn"))
	assert.Equal(t, "epsrv-test:1234567890123456:", d.Id())
}

// TestUnitPrivateLinkEndpointServiceUsersRepeatedNextTokenErrors covers a
// server that keeps answering with the same NextToken: the paging loop must
// fail instead of following the repeated cursor forever, so a looping server
// is never reported as a complete user list.
func TestUnitPrivateLinkEndpointServiceUsersRepeatedNextTokenErrors(t *testing.T) {
	d := schema.TestResourceDataRaw(t, DataSourceVpcEndpointServiceUsers().Schema, map[string]interface{}{"service_id": "epsrv-test"})
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, request map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		switch request["UserListType"] {
		case "Users":
			return map[string]interface{}{
				"Users":     []interface{}{map[string]interface{}{"UserId": json.Number("111")}},
				"NextToken": "page-2",
			}, nil
		}
		return map[string]interface{}{}, nil
	})
	err := dataSourceAlicloudPrivatelinkVpcEndpointServiceUsersRead(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.ErrorContains(t, err, "repeated NextToken")
	assert.Equal(t, 2, calls)
}

// TestUnitAlicloudPrivatelinkVpcEndpointServiceUserUpdateRemoveNotFound covers
// the update path that removes the old whitelist entry: an old entry (or
// parent service) that returns EndpointServiceNotFound counts as already
// removed so the replacement is still added, while permission and parameter
// 400/403 errors fail the update before any add is attempted.
func TestUnitAlicloudPrivatelinkVpcEndpointServiceUserUpdateRemoveNotFound(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	const (
		oldArn = "acs:ram:*:1234567890:*"
		newArn = "acs:ram:*:9876543210:*"
		oldId  = "epsrv-unit:1234567890:" + oldArn
		newId  = "epsrv-unit:9876543210:" + newArn
	)
	readResponse := map[string]interface{}{
		"Users": []interface{}{
			map[string]interface{}{
				"UserId":  9876543210,
				"UserARN": newArn,
			},
		},
	}

	t.Run("missing old entry still adds the replacement", func(t *testing.T) {
		var actions []string
		var removeBody, addBody map[string]interface{}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, apiName string, _, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			actions = append(actions, apiName)
			switch apiName {
			case "RemoveUserFromVpcEndpointService":
				removeBody = body
				return nil, serviceUserUnitEndpointServiceNotFoundError()
			case "AddUserToVpcEndpointService":
				addBody = body
				return map[string]interface{}{"UserId": 9876543210}, nil
			case "ListVpcEndpointServiceUsers":
				return readResponse, nil
			default:
				return nil, fmt.Errorf("unexpected API call %s", apiName)
			}
		})
		data := serviceUserUnitUpdateData(t, oldId, map[string]interface{}{
			"service_id": "epsrv-unit",
			"user_id":    "1234567890",
			"user_arn":   oldArn,
		}, map[string]interface{}{
			"user_arn": newArn,
		})
		err := resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate(data, rawClient)
		patches.Reset()
		if err != nil {
			t.Fatalf("expected update to continue after the old entry was reported missing, got %s", err)
		}
		if len(actions) < 2 || actions[0] != "RemoveUserFromVpcEndpointService" || actions[1] != "AddUserToVpcEndpointService" {
			t.Fatalf("expected remove then add, got %v", actions)
		}
		// The id is authoritative for the old entry: a three-segment id removes
		// by UserARN only, without a redundant UserId that could mismatch the
		// account the ARN names.
		if removeBody["ServiceId"] != "epsrv-unit" || removeBody["UserARN"] != oldArn {
			t.Fatalf("unexpected remove request: %v", removeBody)
		}
		if _, hasUserId := removeBody["UserId"]; hasUserId {
			t.Fatalf("remove request must not carry UserId alongside UserARN: %v", removeBody)
		}
		if addBody["ServiceId"] != "epsrv-unit" || addBody["UserARN"] != newArn {
			t.Fatalf("unexpected add request: %v", addBody)
		}
		if data.Id() != newId {
			t.Fatalf("expected id %q, got %q", newId, data.Id())
		}
	})

	for _, tc := range []struct {
		name       string
		code       string
		message    string
		data       string
		statusCode int
	}{
		{"permission denied fails before add", "Forbidden.RAM", "The user is not authorized to perform this operation.", "", 403},
		{"operation denied fails before add", "EndpointServiceOperationDenied", "The operation is denied.", "", 400},
		{"missing user arn fails before add", "MissingParam.UserArn", "The parameter UserArn is missing.", "", 400},
		{"mismatched user identity fails before add", "Mismatch.UserIdAndUserArn", "The specified UserId and UserArn do not match.", "", 400},
		{"code prefix of the contract code fails before add", "EndpointService", "The operation is denied.", "", 403},
		{"polluted response data fails before add", "Forbidden.RAM", "The user is not authorized to perform this operation.", `{"Code":"Forbidden.RAM","Message":"The user is not authorized to perform this operation.","Detail":"EndpointServiceNotFound"}`, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions []string
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, apiName string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				actions = append(actions, apiName)
				if apiName == "RemoveUserFromVpcEndpointService" {
					if tc.data != "" {
						return nil, serviceUserUnitAPIErrorWithData(tc.code, tc.message, tc.data, tc.statusCode)
					}
					return nil, serviceUserUnitAPIError(tc.code, tc.message, tc.statusCode)
				}
				return map[string]interface{}{}, nil
			})
			data := serviceUserUnitUpdateData(t, oldId, map[string]interface{}{
				"service_id": "epsrv-unit",
				"user_id":    "1234567890",
				"user_arn":   oldArn,
			}, map[string]interface{}{
				"user_arn": newArn,
			})
			err := resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate(data, rawClient)
			patches.Reset()
			if err == nil {
				t.Fatalf("expected update to fail for %s", tc.code)
			}
			if len(actions) != 1 || actions[0] != "RemoveUserFromVpcEndpointService" {
				t.Fatalf("expected only the remove call, got %v", actions)
			}
			if data.Id() != oldId {
				t.Fatalf("expected id to stay %q, got %q", oldId, data.Id())
			}
		})
	}
}

// TestUnitPrivateLinkEndpointServiceUserDeleteLegacyEmptySegmentStateArn
// covers states created before user_arn joined the id, whose id is
// <service_id>: with the configured value only in the user_arn attribute:
// Delete must fall back to that value instead of sending a remove request
// with no principal at all.
func TestUnitPrivateLinkEndpointServiceUserDeleteLegacyEmptySegmentStateArn(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	cases := []struct {
		name     string
		stateArn string
		wantArn  string
	}{
		{
			name:     "account level arn",
			stateArn: "acs:ram:*:1234567890123456:*",
			wantArn:  "acs:ram:*:1234567890123456:*",
		},
		{
			name:     "wildcard arn",
			stateArn: "*",
			wantArn:  "*",
		},
		{
			name:     "bare account id is normalized",
			stateArn: "1234567890123456",
			wantArn:  "acs:ram:*:1234567890123456:*",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
				"service_id": "epsrv-legacy",
				"user_arn":   tc.stateArn,
			})
			d.SetId("epsrv-legacy:")
			var got map[string]interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
				assert.Equal(t, "RemoveUserFromVpcEndpointService", action)
				got = body
				return map[string]interface{}{}, nil
			})
			err := resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete(d, rawClient)
			patches.Reset()
			assert.NoError(t, err)
			assert.Equal(t, tc.wantArn, got["UserARN"])
			assert.NotContains(t, got, "UserId")
		})
	}
}

// TestUnitPrivateLinkEndpointServiceUserDeleteLegacyEmptySegmentNoPrincipal
// covers an id with no principal segment and no user_arn in the state: Delete
// must fail before any request instead of sending a body the service cannot
// resolve, so the caller keeps the state and the evidence.
func TestUnitPrivateLinkEndpointServiceUserDeleteLegacyEmptySegmentNoPrincipal(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-legacy",
	})
	d.SetId("epsrv-legacy:")
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{}, nil
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete(d, rawClient)
	patches.Reset()
	assert.ErrorContains(t, err, "neither a user_id nor a user_arn")
	assert.Equal(t, 0, calls)
}

// TestUnitPrivateLinkEndpointServiceUserReadLegacyEmptySegmentStateArn covers
// Read on a pre-upgrade state whose id names no principal: the describe must
// be derived from the state user_arn so the state keeps refreshing after the
// upgrade instead of failing on the id grammar. The UserARNs view entries
// carry no UserId, so the refreshed user_id must be backfilled from the
// account uid of the state user_arn: writing it empty would break outputs
// that depend on .user_id and ForceNew an unexpected replacement when the
// configuration pins user_id to the account uid.
func TestUnitPrivateLinkEndpointServiceUserReadLegacyEmptySegmentStateArn(t *testing.T) {
	const legacyArn = "acs:ram:*:1234567890123456:*"
	d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-legacy",
		"user_arn":   legacyArn,
	})
	d.SetId("epsrv-legacy:")
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		assert.Equal(t, "ListVpcEndpointServiceUsers", action)
		assert.Equal(t, "UserARNs", query["UserListType"])
		assert.Equal(t, legacyArn, query["UserARN"])
		return map[string]interface{}{"UserARNs": []interface{}{map[string]interface{}{"UserARN": legacyArn}}}, nil
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
	assert.Equal(t, "1234567890123456", d.Get("user_id"))
	assert.Equal(t, legacyArn, d.Get("user_arn"))
	assert.Equal(t, "epsrv-legacy:", d.Id())
}

// TestUnitPrivateLinkEndpointServiceUserUpdateLegacyEmptySegmentStateArn
// covers Update on a pre-upgrade state whose id names no principal: the old
// entry is removed by the prior user_arn from the state instead of sending an
// empty UserId with no principal at all.
func TestUnitPrivateLinkEndpointServiceUserUpdateLegacyEmptySegmentStateArn(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	const (
		oldArn = "acs:ram:*:1234567890:*"
		newArn = "acs:ram:*:9876543210:*"
	)
	var removeBody, addBody map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, apiName string, _, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
		switch apiName {
		case "RemoveUserFromVpcEndpointService":
			removeBody = body
			return map[string]interface{}{}, nil
		case "AddUserToVpcEndpointService":
			addBody = body
			return map[string]interface{}{"UserId": 9876543210}, nil
		case "ListVpcEndpointServiceUsers":
			return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
				"UserId":  json.Number("9876543210"),
				"UserARN": newArn,
			}}}, nil
		default:
			return nil, fmt.Errorf("unexpected API call %s", apiName)
		}
	})
	data := serviceUserUnitUpdateData(t, "epsrv-legacy:", map[string]interface{}{
		"service_id": "epsrv-legacy",
		"user_arn":   oldArn,
	}, map[string]interface{}{
		"user_arn": newArn,
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate(data, rawClient)
	patches.Reset()
	if err != nil {
		t.Fatalf("expected update to succeed, got %s", err)
	}
	if removeBody["ServiceId"] != "epsrv-legacy" || removeBody["UserARN"] != oldArn {
		t.Fatalf("unexpected remove request: %v", removeBody)
	}
	if _, hasUserId := removeBody["UserId"]; hasUserId {
		t.Fatalf("remove request must not carry UserId alongside UserARN: %v", removeBody)
	}
	if addBody["ServiceId"] != "epsrv-legacy" || addBody["UserARN"] != newArn {
		t.Fatalf("unexpected add request: %v", addBody)
	}
	if data.Id() != "epsrv-legacy:9876543210:"+newArn {
		t.Fatalf("unexpected id %q", data.Id())
	}
}

// TestUnitPrivateLinkEndpointServiceUserDeleteLegacyThreeSegmentBareUid
// covers states whose third id segment holds the bare account uid
// (<service_id>:<uid>:<uid>): Delete sends the normalized account-level ARN
// and no UserId, and falls back to the raw segment only when it cannot be
// normalized so extreme old states stay destroyable.
func TestUnitPrivateLinkEndpointServiceUserDeleteLegacyThreeSegmentBareUid(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	cases := []struct {
		name    string
		id      string
		wantArn string
	}{
		{
			name:    "bare account uid is normalized",
			id:      "epsrv-legacy:1234567890123456:1234567890123456",
			wantArn: "acs:ram:*:1234567890123456:*",
		},
		{
			name:    "already normalized arn stays unchanged",
			id:      "epsrv-legacy:1234567890123456:acs:ram:*:1234567890123456:*",
			wantArn: "acs:ram:*:1234567890123456:*",
		},
		{
			name:    "unrecognizable segment falls back to the raw value",
			id:      "epsrv-legacy:1234567890123456:weird-segment",
			wantArn: "weird-segment",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
				"service_id": "epsrv-legacy",
			})
			d.SetId(tc.id)
			var got map[string]interface{}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
				assert.Equal(t, "RemoveUserFromVpcEndpointService", action)
				got = body
				return map[string]interface{}{}, nil
			})
			err := resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete(d, rawClient)
			patches.Reset()
			assert.NoError(t, err)
			assert.Equal(t, tc.wantArn, got["UserARN"])
			assert.NotContains(t, got, "UserId")
		})
	}
}

// TestUnitPrivateLinkEndpointServiceUserUpdateLegacyThreeSegmentBareUid
// covers Update on a state whose third id segment holds the bare account uid:
// the remove request carries the normalized account-level ARN and no UserId,
// matching how the service stores the entry.
func TestUnitPrivateLinkEndpointServiceUserUpdateLegacyThreeSegmentBareUid(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	const newArn = "acs:ram:*:9876543210:*"
	var removeBody, addBody map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, apiName string, _, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
		switch apiName {
		case "RemoveUserFromVpcEndpointService":
			removeBody = body
			return map[string]interface{}{}, nil
		case "AddUserToVpcEndpointService":
			addBody = body
			return map[string]interface{}{"UserId": 9876543210}, nil
		case "ListVpcEndpointServiceUsers":
			return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
				"UserId":  json.Number("9876543210"),
				"UserARN": newArn,
			}}}, nil
		default:
			return nil, fmt.Errorf("unexpected API call %s", apiName)
		}
	})
	data := serviceUserUnitUpdateData(t, "epsrv-legacy:1234567890:1234567890", map[string]interface{}{
		"service_id": "epsrv-legacy",
		"user_arn":   "1234567890",
	}, map[string]interface{}{
		"user_arn": newArn,
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate(data, rawClient)
	patches.Reset()
	if err != nil {
		t.Fatalf("expected update to succeed, got %s", err)
	}
	if removeBody["ServiceId"] != "epsrv-legacy" || removeBody["UserARN"] != "acs:ram:*:1234567890:*" {
		t.Fatalf("unexpected remove request: %v", removeBody)
	}
	if _, hasUserId := removeBody["UserId"]; hasUserId {
		t.Fatalf("remove request must not carry UserId alongside UserARN: %v", removeBody)
	}
	if addBody["ServiceId"] != "epsrv-legacy" || addBody["UserARN"] != newArn {
		t.Fatalf("unexpected add request: %v", addBody)
	}
	if data.Id() != "epsrv-legacy:9876543210:"+newArn {
		t.Fatalf("unexpected id %q", data.Id())
	}
}

// TestUnitPrivateLinkEndpointServiceUserReadTwoSegmentDropsDirtyStateArn
// covers a two-segment id whose state user_arn is a dirty value left by the
// v1.295.0 no-op update: Read drops values that fail to normalize or name
// another account instead of failing refresh, plan and destroy, while a
// matching account-level ARN is kept.
func TestUnitPrivateLinkEndpointServiceUserReadTwoSegmentDropsDirtyStateArn(t *testing.T) {
	cases := []struct {
		name        string
		stateArn    string
		wantUserArn string
	}{
		{
			name:        "arn of another account is dropped",
			stateArn:    "acs:ram:*:9876543210:*",
			wantUserArn: "",
		},
		{
			name:        "unnormalizable value is dropped",
			stateArn:    "not-an-arn",
			wantUserArn: "",
		},
		{
			name:        "matching account-level arn is kept",
			stateArn:    "acs:ram:*:1234567890123456:*",
			wantUserArn: "acs:ram:*:1234567890123456:*",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
				"service_id": "epsrv-test",
				"user_id":    "1234567890123456",
				"user_arn":   tc.stateArn,
			})
			d.SetId("epsrv-test:1234567890123456")
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				assert.Equal(t, "ListVpcEndpointServiceUsers", action)
				assert.Equal(t, "Users", query["UserListType"])
				return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
					"UserId": json.Number("1234567890123456"),
				}}}, nil
			})
			err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
			patches.Reset()
			assert.NoError(t, err)
			assert.Equal(t, "1234567890123456", d.Get("user_id"))
			assert.Equal(t, tc.wantUserArn, d.Get("user_arn"))
		})
	}
}

// TestUnitPrivateLinkEndpointServiceUserReadToleratesNullResponseFields
// covers response entries carrying explicit null fields: a Users entry with
// UserARN null must not fail the identity check, and a UserARNs entry with
// UserId null falls back to the id segments instead of failing the refresh.
func TestUnitPrivateLinkEndpointServiceUserReadToleratesNullResponseFields(t *testing.T) {
	t.Run("users entry with null response arn", func(t *testing.T) {
		const stateArn = "acs:ram:*:1234567890123456:*"
		d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
			"service_id": "epsrv-test",
			"user_id":    "1234567890123456",
			"user_arn":   stateArn,
		})
		d.SetId("epsrv-test:1234567890123456")
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
				"UserId":  json.Number("1234567890123456"),
				"UserARN": nil,
			}}}, nil
		})
		err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "1234567890123456", d.Get("user_id"))
		assert.Equal(t, stateArn, d.Get("user_arn"))
	})
	t.Run("user arns entry with null response uid", func(t *testing.T) {
		const stateArn = "acs:ram:*:1234567890123456:*"
		d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
			"service_id": "epsrv-legacy",
			"user_arn":   stateArn,
		})
		d.SetId("epsrv-legacy:")
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return map[string]interface{}{"UserARNs": []interface{}{map[string]interface{}{
				"UserARN": stateArn,
				"UserId":  nil,
			}}}, nil
		})
		err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "1234567890123456", d.Get("user_id"))
		assert.Equal(t, stateArn, d.Get("user_arn"))
	})
}

// TestUnitPrivateLinkEndpointServiceUserByUserARNSkipsUnknownGrammarEntries
// covers the UserARNs view paging: an ARN-shaped value the normalizer rejects
// is skipped (or matched verbatim) instead of failing the whole page, while
// values without the acs: prefix still fail as malformed.
func TestUnitPrivateLinkEndpointServiceUserByUserARNSkipsUnknownGrammarEntries(t *testing.T) {
	const targetArn = "acs:ram:*:1234567890123456:*"
	cases := []struct {
		name      string
		arns      []interface{}
		wantFound bool
		wantError bool
	}{
		{
			name: "unknown grammar entry is skipped and the target still matches",
			arns: []interface{}{
				map[string]interface{}{"UserARN": "acs:ram:dee:1234567890123456:role/foo"},
				map[string]interface{}{"UserARN": targetArn},
			},
			wantFound: true,
		},
		{
			name: "unknown grammar only ends as not found",
			arns: []interface{}{
				map[string]interface{}{"UserARN": "acs:ram:dee:1234567890123456:role/foo"},
			},
		},
		{
			name:      "value without the acs prefix still fails the page",
			arns:      []interface{}{map[string]interface{}{"UserARN": "not-an-arn"}},
			wantError: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service := &PrivateLinkServiceV2{client: &tfclient.AliyunClient{}}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
				return map[string]interface{}{"UserARNs": tc.arns}, nil
			})
			object, err := service.DescribePrivateLinkVpcEndpointServiceUser("epsrv-test::" + targetArn)
			patches.Reset()
			if tc.wantError {
				assert.Error(t, err)
				assert.False(t, errs.NotFoundError(err))
				assert.Nil(t, object)
				return
			}
			if tc.wantFound {
				assert.NoError(t, err)
				assert.Equal(t, targetArn, object["UserARN"])
				return
			}
			assert.Error(t, err)
			assert.True(t, errs.NotFoundError(err))
			assert.Nil(t, object)
		})
	}
}

// TestUnitPrivateLinkEndpointServiceUserReadLegacyThreeSegmentRawArn covers
// refresh of a state whose third id segment is a value the normalizer cannot
// interpret: Read falls back to the raw segment instead of failing, resolves
// the entry through the Users view, and skips the response-ARN identity
// comparison it cannot perform against a raw segment.
func TestUnitPrivateLinkEndpointServiceUserReadLegacyThreeSegmentRawArn(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-test",
	})
	d.SetId("epsrv-test:1234567890123456:alice")
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		calls++
		assert.Equal(t, "ListVpcEndpointServiceUsers", action)
		assert.Equal(t, "Users", query["UserListType"])
		assert.Equal(t, "1234567890123456", query["UserId"])
		return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
			"UserId":  json.Number("1234567890123456"),
			"UserARN": "acs:ram:*:1234567890123456:*",
		}}}, nil
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
	assert.Equal(t, "1234567890123456", d.Get("user_id"))
	assert.Equal(t, "alice", d.Get("user_arn"))
	assert.Equal(t, "epsrv-test:1234567890123456:alice", d.Id())
}

// TestUnitPrivateLinkEndpointServiceUserUpdateLegacyThreeSegmentRawArn
// covers Update on a state whose third id segment is a value the normalizer
// cannot interpret: the remove request falls back to the raw segment, the same
// fallback Delete applies, so the membership swap keeps working.
func TestUnitPrivateLinkEndpointServiceUserUpdateLegacyThreeSegmentRawArn(t *testing.T) {
	rawClient := &tfclient.AliyunClient{RegionId: "cn-hangzhou"}
	const newArn = "acs:ram:*:9876543210:*"
	var removeBody, addBody map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _, _, apiName string, _, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
		switch apiName {
		case "RemoveUserFromVpcEndpointService":
			removeBody = body
			return map[string]interface{}{}, nil
		case "AddUserToVpcEndpointService":
			addBody = body
			return map[string]interface{}{"UserId": 9876543210}, nil
		case "ListVpcEndpointServiceUsers":
			return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
				"UserId":  json.Number("9876543210"),
				"UserARN": newArn,
			}}}, nil
		default:
			return nil, fmt.Errorf("unexpected API call %s", apiName)
		}
	})
	data := serviceUserUnitUpdateData(t, "epsrv-legacy:1234567890:weird-segment", map[string]interface{}{
		"service_id": "epsrv-legacy",
		"user_arn":   "weird-segment",
	}, map[string]interface{}{
		"user_arn": newArn,
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate(data, rawClient)
	patches.Reset()
	if err != nil {
		t.Fatalf("expected update to succeed, got %s", err)
	}
	if removeBody["ServiceId"] != "epsrv-legacy" || removeBody["UserARN"] != "weird-segment" {
		t.Fatalf("unexpected remove request: %v", removeBody)
	}
	if _, hasUserId := removeBody["UserId"]; hasUserId {
		t.Fatalf("remove request must not carry UserId alongside UserARN: %v", removeBody)
	}
	if addBody["ServiceId"] != "epsrv-legacy" || addBody["UserARN"] != newArn {
		t.Fatalf("unexpected add request: %v", addBody)
	}
	if data.Id() != "epsrv-legacy:9876543210:"+newArn {
		t.Fatalf("unexpected id %q", data.Id())
	}
}

// TestUnitPrivateLinkEndpointServiceUserByUserARNQueriesRawUnnormalizableArn
// covers the UserARNs view lookup for a requested arn the normalizer cannot
// interpret: the query is sent with the raw value instead of failing locally,
// and an empty view ends as NotFound.
func TestUnitPrivateLinkEndpointServiceUserByUserARNQueriesRawUnnormalizableArn(t *testing.T) {
	service := &PrivateLinkServiceV2{client: &tfclient.AliyunClient{}}
	var gotQuery map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		gotQuery = query
		return map[string]interface{}{"UserARNs": []interface{}{}}, nil
	})
	object, err := service.DescribePrivateLinkVpcEndpointServiceUser("epsrv-test::alice")
	patches.Reset()
	assert.Error(t, err)
	assert.True(t, errs.NotFoundError(err))
	assert.Nil(t, object)
	assert.Equal(t, "alice", gotQuery["UserARN"])
	assert.Equal(t, "UserARNs", gotQuery["UserListType"])
}

// TestUnitPrivateLinkEndpointServiceUserByUserIdCanonicalizesLeadingZeros
// covers a resource id whose user_id segment carries leading zeros: the Users
// view query and the per-entry comparison use the canonical decimal form, so
// the entry the id names is still found, and refresh heals user_id to the
// canonical form.
func TestUnitPrivateLinkEndpointServiceUserByUserIdCanonicalizesLeadingZeros(t *testing.T) {
	t.Run("describe resolves the entry behind a leading-zero id", func(t *testing.T) {
		service := &PrivateLinkServiceV2{client: &tfclient.AliyunClient{}}
		var gotQuery map[string]interface{}
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			gotQuery = query
			return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
				"UserId": json.Number("1357924680123456"),
			}}}, nil
		})
		object, err := service.DescribePrivateLinkVpcEndpointServiceUser("epsrv-test:01357924680123456")
		patches.Reset()
		assert.NoError(t, err)
		assert.NotNil(t, object)
		assert.Equal(t, json.Number("1357924680123456"), object["UserId"])
		assert.Equal(t, "1357924680123456", gotQuery["UserId"])
		assert.Equal(t, "Users", gotQuery["UserListType"])
	})
	t.Run("read heals user_id to the canonical form", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
			"service_id": "epsrv-test",
		})
		d.SetId("epsrv-test:01357924680123456")
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, _ string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			assert.Equal(t, "1357924680123456", query["UserId"])
			return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
				"UserId": json.Number("1357924680123456"),
			}}}, nil
		})
		err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
		patches.Reset()
		assert.NoError(t, err)
		assert.Equal(t, "1357924680123456", d.Get("user_id"))
		assert.Empty(t, d.Get("user_arn"))
		assert.Equal(t, "epsrv-test:01357924680123456", d.Id())
	})
}

// TestUnitPrivateLinkEndpointServiceUserNormalizeArnCanonicalizesLeadingZeros
// covers the account uid segment canonicalization: every numerically-valid
// spelling (bare uid or account-level ARN, with or without leading zeros)
// normalizes to the same canonical decimal ARN, so ids, state and server
// responses become comparable by value.
func TestUnitPrivateLinkEndpointServiceUserNormalizeArnCanonicalizesLeadingZeros(t *testing.T) {
	cases := []struct {
		name    string
		userArn string
		wantArn string
		wantErr bool
	}{
		{name: "bare decimal uid", userArn: "1234567890", wantArn: "acs:ram:*:1234567890:*"},
		{name: "bare leading-zero uid", userArn: "01234567890", wantArn: "acs:ram:*:1234567890:*"},
		{name: "decimal account arn", userArn: "acs:ram:*:1234567890:*", wantArn: "acs:ram:*:1234567890:*"},
		{name: "leading-zero account arn", userArn: "acs:ram:*:01234567890:*", wantArn: "acs:ram:*:1234567890:*"},
		{name: "wildcard stays raw", userArn: "*", wantArn: "*"},
		{name: "uninterpret value is rejected", userArn: "alice", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotArn, err := privateLinkEndpointServiceUserNormalizeArn(tc.userArn)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.wantArn, gotArn)
		})
	}
}

// TestUnitPrivateLinkEndpointServiceUserSameAccountUid covers the value-based
// account uid comparison the identity-pair guards use: numerically equivalent
// spellings name the same account, different numbers or non-numeric values do
// not.
func TestUnitPrivateLinkEndpointServiceUserSameAccountUid(t *testing.T) {
	assert.True(t, privateLinkEndpointServiceUserSameAccountUid("1234567890", "1234567890"))
	assert.True(t, privateLinkEndpointServiceUserSameAccountUid("1234567890", "01234567890"))
	assert.True(t, privateLinkEndpointServiceUserSameAccountUid("01234567890", "1234567890"))
	assert.False(t, privateLinkEndpointServiceUserSameAccountUid("1234567890", "9876543210"))
	assert.False(t, privateLinkEndpointServiceUserSameAccountUid("1234567890", "0"))
	assert.False(t, privateLinkEndpointServiceUserSameAccountUid("", "1234567890"))
	assert.True(t, privateLinkEndpointServiceUserSameAccountUid("", ""))
	assert.True(t, privateLinkEndpointServiceUserSameAccountUid("alice", "alice"))
	assert.False(t, privateLinkEndpointServiceUserSameAccountUid("alice", "bob"))
}

// TestUnitPrivateLinkEndpointServiceUserStateFuncCanonicalizesArn covers the
// user_arn StateFunc: a configured account spelling lands in the state in its
// canonical decimal ARN form, while values the normalizer rejects are kept
// raw for the apply-time grammar check.
func TestUnitPrivateLinkEndpointServiceUserStateFuncCanonicalizesArn(t *testing.T) {
	stateFunc := ResourceVpcEndpointServiceUser().Schema["user_arn"].StateFunc
	assert.Equal(t, "acs:ram:*:1234567890:*", stateFunc("1234567890"))
	assert.Equal(t, "acs:ram:*:1234567890:*", stateFunc("01234567890"))
	assert.Equal(t, "acs:ram:*:1234567890:*", stateFunc("acs:ram:*:01234567890:*"))
	assert.Equal(t, "*", stateFunc("*"))
	assert.Equal(t, "alice", stateFunc("alice"))
}

// TestUnitPrivateLinkEndpointServiceUserImportStateCanonicalizesLeadingZeroArn
// covers import of a three-part id whose trailing arn carries a leading-zero
// account uid: the import rewrites the segment to the canonical ARN and the
// numerically-consistent user_id segment no longer fails the import.
func TestUnitPrivateLinkEndpointServiceUserImportStateCanonicalizesLeadingZeroArn(t *testing.T) {
	data := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-unit",
	})
	data.SetId("epsrv-unit:1234567890:acs:ram:*:01234567890:*")
	results, err := resourceAliCloudPrivateLinkVpcEndpointServiceUserImportState(data, nil)
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "epsrv-unit:1234567890:acs:ram:*:1234567890:*", results[0].Id())
}

// TestUnitPrivateLinkEndpointServiceUserReadLeadingZeroArnRefreshesCleanly
// covers the post-apply refresh of an entry created with a leading-zero
// account spelling: the third id segment normalizes to the canonical ARN, the
// strict response-ARN and identity-pair checks compare by value, and the
// refresh completes without tainting the state.
func TestUnitPrivateLinkEndpointServiceUserReadLeadingZeroArnRefreshesCleanly(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceVpcEndpointServiceUser().Schema, map[string]interface{}{
		"service_id": "epsrv-test",
	})
	d.SetId("epsrv-test:1234567890:acs:ram:*:01234567890:*")
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, query map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		assert.Equal(t, "ListVpcEndpointServiceUsers", action)
		assert.Equal(t, "Users", query["UserListType"])
		assert.Equal(t, "1234567890", query["UserId"])
		return map[string]interface{}{"Users": []interface{}{map[string]interface{}{
			"UserId":  json.Number("1234567890"),
			"UserARN": "acs:ram:*:1234567890:*",
		}}}, nil
	})
	err := resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, &tfclient.AliyunClient{})
	patches.Reset()
	assert.NoError(t, err)
	assert.Equal(t, "1234567890", d.Get("user_id"))
	assert.Equal(t, "acs:ram:*:1234567890:*", d.Get("user_arn"))
	assert.Equal(t, "epsrv-test:1234567890:acs:ram:*:01234567890:*", d.Id())
}
