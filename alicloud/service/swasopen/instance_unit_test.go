package swasopen

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func TestUnitSimpleApplicationServerInstance(t *testing.T) {
	p := unitTestProviderResources()
	dInit, _ := schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"auto_renew":        false,
		"payment_type":      "Subscription",
		"plan_id":           "CreateInstancesValue",
		"instance_name":     "CreateInstancesValue",
		"image_id":          "CreateInstancesValue",
		"period":            1,
		"data_disk_size":    100,
		"auto_renew_period": 1,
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
		// ListInstances
		"Instances": []interface{}{
			map[string]interface{}{
				"InstanceId":   "CreateInstancesValue",
				"ImageId":      "CreateInstancesValue",
				"InstanceName": "CreateInstancesValue",
				"PlanId":       "CreateInstancesValue",
				"Status":       "Running",
				"ChargeType":   "PrePaid",
			},
		},
		"InstanceIds": []interface{}{
			"CreateInstancesValue",
		},
	}
	CreateMockResponse := map[string]interface{}{
		// CreateInstances
		"InstanceIds": []interface{}{
			"CreateInstancesValue",
		},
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
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_simple_application_server_instance", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewSwasClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceInstanceCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// ListInstances Response
		"InstanceIds": []interface{}{
			"CreateInstancesValue",
		},
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateInstances" {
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
		err := resourceInstanceCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dInit.State(), nil)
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
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewSwasClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = resourceInstanceUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// ResetSystem
	attributesDiff := map[string]interface{}{
		"image_id": "ResetSystemValue",
	}
	diff, err := newInstanceDiff("alicloud_simple_application_server_instance", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// ListInstances Response
		"Instances": []interface{}{
			map[string]interface{}{
				"ImageId": "ResetSystemValue",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "IncorrectInstanceStatus", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ResetSystem" {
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
		err := resourceInstanceUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// UpgradeInstance
	attributesDiff = map[string]interface{}{
		"plan_id": "UpgradeInstanceValue",
	}
	diff, err = newInstanceDiff("alicloud_simple_application_server_instance", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// ListInstances Response
		"Instances": []interface{}{
			map[string]interface{}{
				"PlanId": "UpgradeInstanceValue",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "IncorrectInstanceStatus", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpgradeInstance" {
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
		err := resourceInstanceUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// UpdateInstanceAttribute
	attributesDiff = map[string]interface{}{
		"instance_name": "UpdateInstanceAttributeValue",
		"password":      "UpdateInstanceAttributeValue",
	}
	diff, err = newInstanceDiff("alicloud_simple_application_server_instance", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// ListInstances Response
		"Instances": []interface{}{
			map[string]interface{}{
				"InstanceName": "UpdateInstanceAttributeValue",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "IncorrectInstanceStatus", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "UpdateInstanceAttribute" {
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
		err := resourceInstanceUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// StopInstance
	attributesDiff = map[string]interface{}{
		"status": "Stopped",
	}
	diff, err = newInstanceDiff("alicloud_simple_application_server_instance", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// ListInstances Response
		"Instances": []interface{}{
			map[string]interface{}{
				"Status": "Stopped",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "IncorrectInstanceStatus", "Throttling.User", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "StopInstance" {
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
		err := resourceInstanceUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// StartInstance
	attributesDiff = map[string]interface{}{
		"status": "Running",
	}
	diff, err = newInstanceDiff("alicloud_simple_application_server_instance", attributes, attributesDiff, dExisted.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// ListInstances Response
		"Instances": []interface{}{
			map[string]interface{}{
				"Status": "Running",
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "IncorrectInstanceStatus", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "StartInstance" {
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
		err := resourceInstanceUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_simple_application_server_instance"].Schema).Data(dExisted.State(), nil)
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
			if *action == "ListInstances" {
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
		err := resourceInstanceRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete without force_delete keeps the instance and returns the escape error
	err = resourceInstanceDelete(dExisted, rawClient)
	assert.NotNil(t, err)

}

func TestUnitSimpleApplicationServerInstanceForceDelete(t *testing.T) {
	for _, tc := range []struct {
		name            string
		forceDelete     bool
		refundStatus    int
		refundCode      string
		refundFailures  int32
		instanceAbsent  bool
		listStatus      int
		listCode        string
		listErrorAs200  bool
		listFailures    int32
		suppress5xx     bool
		deleteTimeout   time.Duration
		wantError       string
		wantRefundCalls int32
	}{
		{
			name:        "guard_without_force_delete",
			forceDelete: false,
			wantError:   "set 'force_delete' to true",
		},
		{
			name:            "refund_success_and_released",
			forceDelete:     true,
			refundStatus:    200,
			instanceAbsent:  true,
			wantRefundCalls: 1,
		},
		{
			name:            "refund_not_found_and_absent",
			forceDelete:     true,
			refundStatus:    400,
			refundCode:      "ResourceNotExists",
			refundFailures:  100,
			instanceAbsent:  true,
			wantRefundCalls: 1,
		},
		{
			name:            "refund_not_found_but_still_present",
			forceDelete:     true,
			refundStatus:    400,
			refundCode:      "ResourceNotExists",
			refundFailures:  100,
			wantError:       "while the instance still exists",
			wantRefundCalls: 1,
		},
		{
			name:            "refund_not_found_and_confirm_lookup_internal_error",
			forceDelete:     true,
			refundStatus:    400,
			refundCode:      "ResourceNotExists",
			refundFailures:  100,
			instanceAbsent:  true,
			listStatus:      500,
			listCode:        "InternalError",
			listFailures:    100,
			suppress5xx:     true,
			wantError:       "failed to confirm the absence",
			wantRefundCalls: 1,
		},
		{
			name:            "refund_success_release_lookup_internal_error",
			forceDelete:     true,
			refundStatus:    200,
			instanceAbsent:  true,
			listStatus:      500,
			listCode:        "InternalError",
			listFailures:    100,
			suppress5xx:     true,
			wantError:       "was not released within the delete budget",
			wantRefundCalls: 1,
		},
		{
			name:            "refund_success_release_lookup_internal_error_retried",
			forceDelete:     true,
			refundStatus:    200,
			instanceAbsent:  true,
			listStatus:      500,
			listCode:        "InternalError",
			listFailures:    1,
			deleteTimeout:   8 * time.Second,
			wantRefundCalls: 1,
		},
		{
			name:            "refund_success_release_lookup_internal_error_envelope_retried",
			forceDelete:     true,
			refundStatus:    200,
			instanceAbsent:  true,
			listStatus:      500,
			listCode:        "InternalError",
			listErrorAs200:  true,
			listFailures:    1,
			deleteTimeout:   8 * time.Second,
			wantRefundCalls: 1,
		},
		{
			name:            "refund_business_error_fails_fast",
			forceDelete:     true,
			refundStatus:    400,
			refundCode:      "InvalidParameter",
			refundFailures:  100,
			instanceAbsent:  true,
			wantError:       "InvalidParameter",
			wantRefundCalls: 1,
		},
		{
			name:            "refund_resource_status_error_retried",
			forceDelete:     true,
			refundStatus:    400,
			refundCode:      "ResourceStatusError",
			refundFailures:  1,
			instanceAbsent:  true,
			deleteTimeout:   6 * time.Second,
			wantRefundCalls: 2,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.suppress5xx {
				t.Setenv(helper.EnvRetryMax5xx, "0")
			}
			var refunds, lists atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "RefundInstance":
					refunds.Add(1)
					if r.Form.Get("InstanceId") != "swas-force-delete" || r.Form.Get("ProductCode") != "ace_eweb" ||
						r.Form.Get("ProductType") != "" || r.Form.Get("ImmediatelyRelease") != "1" || r.Form.Get("ClientToken") == "" {
						t.Errorf("unexpected RefundInstance params: %v", r.Form)
					}
					if tc.refundStatus == 200 || refunds.Load() > tc.refundFailures {
						_, _ = w.Write([]byte(`{"Success":true,"Code":"Success","Data":{"OrderId":123456}}`))
						return
					}
					w.WriteHeader(tc.refundStatus)
					_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"refund rejected"}`, tc.refundCode)
				case "ListInstances":
					lists.Add(1)
					if tc.listStatus != 0 && lists.Load() <= tc.listFailures {
						if tc.listErrorAs200 {
							_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"list transient"}`, tc.listCode)
							return
						}
						w.WriteHeader(tc.listStatus)
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"list rejected"}`, tc.listCode)
						return
					}
					if tc.instanceAbsent {
						_, _ = w.Write([]byte(`{"Instances":[]}`))
						return
					}
					_, _ = w.Write([]byte(`{"Instances":[{"InstanceId":"swas-force-delete","Status":"Running"}]}`))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			client := newSwasForceDeleteTestClient(t, server.URL)
			res := ResourceInstance()
			timeout := tc.deleteTimeout
			if timeout == 0 {
				timeout = 2 * time.Second
			}
			res.Timeouts.Delete = schema.DefaultTimeout(timeout)
			d := res.Data(nil)
			d.SetId("swas-force-delete")
			if err := d.Set("payment_type", "Subscription"); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("force_delete", tc.forceDelete); err != nil {
				t.Fatal(err)
			}

			err := res.Delete(d, client)
			if tc.wantError == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Errorf("expected error containing %q, got %v", tc.wantError, err)
			}
			if got := refunds.Load(); got != tc.wantRefundCalls {
				t.Errorf("RefundInstance calls = %d, want %d", got, tc.wantRefundCalls)
			}
			if tc.wantRefundCalls == 0 && lists.Load() != 0 {
				t.Errorf("ListInstances calls = %d, want 0", lists.Load())
			}
			if tc.wantRefundCalls > 0 && tc.wantError == "" && lists.Load() == 0 {
				t.Error("expected the release confirmation to call ListInstances")
			}
		})
	}
}

func newSwasForceDeleteTestClient(t *testing.T, serverURL string) *tfclient.AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy"} {
		t.Setenv(name, "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatal(err)
	}
	host := strings.TrimPrefix(serverURL, "http://")
	var endpoints sync.Map
	endpoints.Store("bssopenapi", host)
	endpoints.Store("swas_open", host)
	client, err := tfclient.NewClient(&config.Config{
		SkipRegionValidation: true, RegionId: "cn-hangzhou", Protocol: "HTTP", AccountType: "Normal",
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-access-key-secret", Credential: credential,
		Endpoints: &endpoints, SignVersion: &sync.Map{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}
