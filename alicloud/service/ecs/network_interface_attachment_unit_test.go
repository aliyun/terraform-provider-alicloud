package ecs

// White-box unit test for alicloud_ecs_network_interface_attachment, split out
// of the external ecs_test file. This test calls unexported CRUD funcs
// (resourceAliCloudEcsNetworkInterfaceAttachment Create/Update/Delete) and
// patches the ecs.Service DescribeEcsNetworkInterfaceAttachment method, so it
// must live in the internal package ecs test binary (mirroring disk_unit_test.go).
// Provider().ResourcesMap / sharedClientForRegion are replaced with the
// package-internal unitTestProviderResources / unitTestSharedClientForRegion
// copies to avoid importing acctest (import cycle: alicloud -> service/ecs).

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func TestUnitAliCloudECSNetworkInterfaceAttachment(t *testing.T) {
	p := unitTestProviderResources()
	d, _ := schema.InternalMap(p["alicloud_ecs_network_interface_attachment"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_ecs_network_interface_attachment"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	dCreateCompletion, _ := schema.InternalMap(p["alicloud_ecs_network_interface_attachment"].Schema).Data(nil, nil)
	dCreateCompletion.MarkNewResource()
	dCreateKeyName, _ := schema.InternalMap(p["alicloud_ecs_network_interface_attachment"].Schema).Data(nil, nil)
	dCreateKeyName.MarkNewResource()
	dCreateKeyNamePrefix, _ := schema.InternalMap(p["alicloud_ecs_network_interface_attachment"].Schema).Data(nil, nil)
	dCreateKeyNamePrefix.MarkNewResource()
	for key, value := range map[string]interface{}{
		"instance_id":                          "instance_id",
		"network_interface_id":                 "network_interface_id",
		"trunk_network_instance_id":            "trunk_network_instance_id",
		"wait_for_network_configuration_ready": false,
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"NetworkInterfaceSets": map[string]interface{}{
			"NetworkInterfaceSet": []interface{}{
				map[string]interface{}{
					"Status":             "InUse",
					"InstanceId":         "instance_id",
					"NetworkInterfaceId": "network_interface_id",
				},
			},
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
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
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
			result["InstanceId"] = "MockInstanceId"
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadDescribeEcsNetworkInterfaceAttachmentNotFound": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"NetworkInterfaceSets": map[string]interface{}{
					"NetworkInterfaceSet": []interface{}{},
				},
			}
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudEcsNetworkInterfaceAttachmentCreate(d, rawClient)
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
		err := resourceAliCloudEcsNetworkInterfaceAttachmentCreate(d, rawClient)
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
		err := resourceAliCloudEcsNetworkInterfaceAttachmentCreate(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint("NetworkInterfaceId", ":", "MockInstanceId"))

	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := resourceAliCloudEcsNetworkInterfaceAttachmentUpdate(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewEcsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       helper.String("loadEndpoint error"),
				Data:       helper.String("loadEndpoint error"),
				Message:    helper.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := resourceAliCloudEcsNetworkInterfaceAttachmentDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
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
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAliCloudEcsNetworkInterfaceAttachmentDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteMockNormal", func(t *testing.T) {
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
			return responseMock["DeleteNormal"]("")
		})
		patcheDescribeVpcIpv6EgressRule := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeEcsNetworkInterface", func(*Service, string) (map[string]interface{}, error) {
			return responseMock["NoRetryError"]("NoRetryError")
		})
		err := resourceAliCloudEcsNetworkInterfaceAttachmentDelete(d, rawClient)
		patches.Reset()
		patcheDescribeVpcIpv6EgressRule.Reset()
		assert.NotNil(t, err)
	})

	t.Run("DeleteNonRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = true
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := resourceAliCloudEcsNetworkInterfaceAttachmentDelete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadDescribeEcsNetworkInterfaceAttachmentNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["ReadDescribeEcsNetworkInterfaceAttachmentNotFound"]("")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAliCloudEcsNetworkInterfaceAttachmentRead(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeEcsNetworkInterfaceAttachmentAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeEcsNetworkInterfaceAttachment", func(*Service, string) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := resourceAliCloudEcsNetworkInterfaceAttachmentRead(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})

}

const (
	unitTestNetworkInterfaceAttachmentENI      = "eni-unit-test"
	unitTestNetworkInterfaceAttachmentInstance = "i-unit-test"
)

type attachmentMockECSResponse struct {
	status int
	code   string
}

type attachmentMockECS struct {
	mu       sync.Mutex
	calls    map[string]int
	failures map[string][]attachmentMockECSResponse
	detached bool
}

func (m *attachmentMockECS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	action := r.FormValue("Action")
	networkInterfaceID := r.FormValue("NetworkInterfaceId.1")
	if networkInterfaceID == "" {
		networkInterfaceID = unitTestNetworkInterfaceAttachmentENI
	}

	m.mu.Lock()
	m.calls[action]++
	call := m.calls[action]
	var failure attachmentMockECSResponse
	if queue := m.failures[action]; len(queue) >= call {
		failure = queue[call-1]
	}
	if action == "DetachNetworkInterface" && failure.status == 0 {
		m.detached = true
	}
	detached := m.detached
	m.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	if failure.status != 0 {
		w.WriteHeader(failure.status)
		fmt.Fprintf(w, `{"RequestId":"mockrid","Code":"%s","Message":"%s"}`, failure.code, failure.code)
		return
	}
	if action == "DescribeNetworkInterfaces" {
		status := "InUse"
		if detached {
			status = "Available"
		}
		fmt.Fprintf(w, `{"RequestId":"mockrid","NetworkInterfaceSets":{"NetworkInterfaceSet":[{"NetworkInterfaceId":"%s","InstanceId":"%s","Status":"%s","Type":"Secondary","Attachment":{"InstanceId":"%s"}}]}}`,
			networkInterfaceID, unitTestNetworkInterfaceAttachmentInstance, status, unitTestNetworkInterfaceAttachmentInstance)
		return
	}
	fmt.Fprint(w, `{"RequestId":"mockrid"}`)
}

func (m *attachmentMockECS) callCount(action string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls[action]
}

func newNetworkInterfaceAttachmentRawClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")

	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoints := new(sync.Map)
	cfg := config.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	rawClient, err := tfclient.NewClient(&cfg)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ecs", strings.TrimPrefix(server.URL, "http://"))
	return rawClient
}

func newNetworkInterfaceAttachmentResourceData(t *testing.T, id string) *schema.ResourceData {
	t.Helper()
	resources := unitTestProviderResources()
	d := schema.TestResourceDataRaw(t, resources["alicloud_ecs_network_interface_attachment"].Schema, map[string]interface{}{
		"network_interface_id": unitTestNetworkInterfaceAttachmentENI,
		"instance_id":          unitTestNetworkInterfaceAttachmentInstance,
	})
	if id == "" {
		d.MarkNewResource()
	} else {
		d.SetId(id)
	}
	return d
}

func TestUnitAliCloudECSNetworkInterfaceAttachmentRetryPolicy(t *testing.T) {
	resourceID := unitTestNetworkInterfaceAttachmentENI + ":" + unitTestNetworkInterfaceAttachmentInstance
	tests := []struct {
		name      string
		operation string
		action    string
		failures  []attachmentMockECSResponse
		wantErr   bool
		wantCalls int
	}{
		{
			name:      "create terminal InvalidEniType fails without retry",
			operation: "create",
			action:    "AttachNetworkInterface",
			failures:  []attachmentMockECSResponse{{status: http.StatusForbidden, code: "InvalidOperation.InvalidEniType"}},
			wantErr:   true,
			wantCalls: 1,
		},
		{
			name:      "delete terminal InvalidEniType fails without retry",
			operation: "delete",
			action:    "DetachNetworkInterface",
			failures:  []attachmentMockECSResponse{{status: http.StatusForbidden, code: "InvalidOperation.InvalidEniType"}},
			wantErr:   true,
			wantCalls: 1,
		},
		{
			name:      "delete terminal HasMemberEniAttached fails without retry",
			operation: "delete",
			action:    "DetachNetworkInterface",
			failures:  []attachmentMockECSResponse{{status: http.StatusForbidden, code: "InvalidOperation.HasMemberEniAttached"}},
			wantErr:   true,
			wantCalls: 1,
		},
		{
			name:      "create retries transient InvalidEniState then succeeds",
			operation: "create",
			action:    "AttachNetworkInterface",
			failures:  []attachmentMockECSResponse{{status: http.StatusBadRequest, code: "InvalidOperation.InvalidEniState"}},
			wantCalls: 2,
		},
		{
			name:      "delete retries transient OperationConflict then succeeds",
			operation: "delete",
			action:    "DetachNetworkInterface",
			failures:  []attachmentMockECSResponse{{status: http.StatusConflict, code: "OperationConflict"}},
			wantCalls: 2,
		},
		{
			name:      "create retries Throttling then succeeds",
			operation: "create",
			action:    "AttachNetworkInterface",
			failures:  []attachmentMockECSResponse{{status: http.StatusBadRequest, code: "Throttling"}},
			wantCalls: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &attachmentMockECS{calls: map[string]int{}, failures: map[string][]attachmentMockECSResponse{}}
			if len(tt.failures) > 0 {
				mock.failures[tt.action] = tt.failures
			}
			server := httptest.NewServer(mock)
			defer server.Close()
			rawClient := newNetworkInterfaceAttachmentRawClient(t, server)

			var err error
			if tt.operation == "create" {
				d := newNetworkInterfaceAttachmentResourceData(t, "")
				err = resourceAliCloudEcsNetworkInterfaceAttachmentCreate(d, rawClient)
				if err == nil && d.Id() != resourceID {
					t.Fatalf("resource ID = %q, want %q", d.Id(), resourceID)
				}
			} else {
				d := newNetworkInterfaceAttachmentResourceData(t, resourceID)
				err = resourceAliCloudEcsNetworkInterfaceAttachmentDelete(d, rawClient)
			}

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if !strings.Contains(err.Error(), tt.failures[0].code) {
					t.Fatalf("error = %v, want code %q", err, tt.failures[0].code)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := mock.callCount(tt.action); got != tt.wantCalls {
				t.Fatalf("%s calls = %d, want %d", tt.action, got, tt.wantCalls)
			}
		})
	}
}

func TestUnitAliCloudECSNetworkInterfaceAttachmentRetryableErrorCodes(t *testing.T) {
	for _, code := range []string{"InvalidOperation.InvalidEniState", "InvalidOperation.InvalidEcsState", "OperationConflict", "ServiceUnavailable", "InternalError"} {
		err := &tea.SDKError{Code: helper.String(code), Message: helper.String(code), StatusCode: tea.Int(http.StatusBadRequest)}
		if !errs.IsExpectedErrors(err, errs.NetworkInterfaceInvalidOperations) {
			t.Errorf("%s must remain retryable", code)
		}
	}
	for _, code := range []string{"InvalidOperation.InvalidEniType", "InvalidOperation.HasMemberEniAttached"} {
		err := &tea.SDKError{Code: helper.String(code), Message: helper.String(code), StatusCode: tea.Int(http.StatusForbidden)}
		if errs.IsExpectedErrors(err, errs.NetworkInterfaceInvalidOperations) {
			t.Errorf("%s is a terminal rejection and must not be retried", code)
		}
		if helper.NeedRetry(err) {
			t.Errorf("%s must not be classified transient by NeedRetry", code)
		}
	}
	for _, code := range []string{"Throttling", "Rejected.Throttling", "ServiceUnavailable"} {
		err := &tea.SDKError{Code: helper.String(code), Message: helper.String(code), StatusCode: tea.Int(http.StatusBadRequest)}
		if !helper.NeedRetry(err) {
			t.Errorf("%s must remain retryable through NeedRetry", code)
		}
	}
}
