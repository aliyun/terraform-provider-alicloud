package ram

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitMFADeviceName(t *testing.T) {
	cases := []struct {
		serialNumber string
		want         string
	}{
		{"acs:ram::1234567890:mfa/device001", "device001"},
		{"acs:ram::1234567890:mfa/", ""},
		{"device001", "device001"},
		{"", ""},
	}
	for _, c := range cases {
		if got := mfaDeviceName(c.serialNumber); got != c.want {
			t.Errorf("mfaDeviceName(%q) = %q, want %q", c.serialNumber, got, c.want)
		}
	}
}

func TestUnitMFADeviceNameRegex(t *testing.T) {
	for _, valid := range []string{"device001", "device-001", "device.v1", "Device.1-2"} {
		if !mfaDeviceNameRegex.MatchString(valid) {
			t.Errorf("expected %q to match the documented device name charset", valid)
		}
	}
	for _, invalid := range []string{"", "device_001", "device/001", "device 001"} {
		if mfaDeviceNameRegex.MatchString(invalid) {
			t.Errorf("expected %q to be rejected by the documented device name charset", invalid)
		}
	}
}

func TestUnitIsMFADeviceNotExist(t *testing.T) {
	notFoundCode := mfaDeviceNotFoundErrorCode
	if !isMFADeviceNotExist(&tea.SDKError{Code: &notFoundCode}) {
		t.Errorf("expected %s to be treated as not found", mfaDeviceNotFoundErrorCode)
	}
	otherCode := "EntityNotExist.User"
	if isMFADeviceNotExist(&tea.SDKError{Code: &otherCode}) {
		t.Errorf("expected %s not to be treated as a missing MFA device", otherCode)
	}
	if isMFADeviceNotExist(errors.New("some other failure")) {
		t.Errorf("expected an unrelated error not to be treated as not found")
	}
	if isMFADeviceNotExist(&tea.SDKError{StatusCode: tea.Int(404)}) {
		t.Errorf("expected an untyped HTTP 404 to surface instead of being treated as the device absent")
	}
	if isMFADeviceNotExist(&tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden.RAM"), Message: tea.String("policy NotFound")}) {
		t.Errorf("expected a permission error mentioning NotFound not to be treated as the device absent")
	}
	if isMFADeviceNotExist(nil) {
		t.Errorf("expected nil not to be treated as not found")
	}
	for _, prefixCode := range []string{"EntityNotExist", "EntityNotExist.Virtual", "EntityNotExist.VirtualMFADevice.Other"} {
		if isMFADeviceNotExist(&tea.SDKError{StatusCode: tea.Int(404), Code: tea.String(prefixCode)}) {
			t.Errorf("expected prefix code %q not to be treated as the device absent", prefixCode)
		}
	}
	substringErr := &tea.SDKError{
		StatusCode: tea.Int(400),
		Code:       tea.String("Forbidden.RAM"),
		Data:       tea.String(`{"Message":"EntityNotExist.VirtualMFADevice mentioned in payload"}`),
	}
	if isMFADeviceNotExist(substringErr) {
		t.Errorf("expected a payload mentioning the absence code not to be treated as the device absent")
	}
	wrappedExact := &errs.ComplexError{Cause: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String(notFoundCode)}}
	if !isMFADeviceNotExist(wrappedExact) {
		t.Errorf("expected the exact absence code wrapped in ComplexError to be treated as not found")
	}
	wrappedPrefix := &errs.ComplexError{Cause: &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("EntityNotExist")}}
	if isMFADeviceNotExist(wrappedPrefix) {
		t.Errorf("expected a prefix code wrapped in ComplexError not to be treated as the device absent")
	}
}

func TestUnitListVirtualMFADevicesWith(t *testing.T) {
	device := func(serial string) map[string]interface{} {
		return map[string]interface{}{"SerialNumber": serial}
	}
	page := func(truncated bool, marker string, devices ...map[string]interface{}) map[string]interface{} {
		items := make([]interface{}, 0, len(devices))
		for _, item := range devices {
			items = append(items, item)
		}
		response := map[string]interface{}{
			"VirtualMFADevices": map[string]interface{}{"VirtualMFADevice": items},
			"IsTruncated":       truncated,
		}
		if marker != "" {
			response["Marker"] = marker
		}
		return response
	}

	t.Run("single page", func(t *testing.T) {
		calls := 0
		devices, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			calls++
			if marker != "" {
				t.Fatalf("unexpected marker %q on the first page", marker)
			}
			return page(false, "", device("serial-a"), device("serial-b")), nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 1 || len(devices) != 2 {
			t.Fatalf("calls = %d, devices = %d; want 1 call and 2 devices", calls, len(devices))
		}
	})

	t.Run("follows marker across pages", func(t *testing.T) {
		var markers []string
		devices, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			markers = append(markers, marker)
			if marker == "" {
				return page(true, "page-2", device("serial-a")), nil
			}
			if marker != "page-2" {
				t.Fatalf("unexpected marker %q", marker)
			}
			return page(false, "", device("serial-b")), nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(devices) != 2 || markers[0] != "" || markers[1] != "page-2" {
			t.Fatalf("devices = %d, markers = %v; want both pages read in order", len(devices), markers)
		}
	})

	t.Run("truncated page without a marker is an error", func(t *testing.T) {
		calls := 0
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			calls++
			return page(true, "", device("serial-a")), nil
		})
		if err == nil {
			t.Fatalf("expected an error when a truncated page has no marker")
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
	})

	t.Run("repeated marker returns an error instead of looping", func(t *testing.T) {
		calls := 0
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			calls++
			return page(true, "same-marker", device("serial-a")), nil
		})
		if err == nil {
			t.Fatalf("expected an error when the marker repeats")
		}
		if calls != 2 {
			t.Fatalf("calls = %d, want the loop to stop at the repeated marker", calls)
		}
	})

	t.Run("page guard returns an error instead of a partial result", func(t *testing.T) {
		calls := 0
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			calls++
			return page(true, "marker-"+marker+"-next", device("serial-a")), nil
		})
		if err == nil {
			t.Fatalf("expected an error when the page guard is exceeded")
		}
		if calls != mfaDeviceMaxListPages {
			t.Fatalf("calls = %d, want %d", calls, mfaDeviceMaxListPages)
		}
	})

	t.Run("non-boolean IsTruncated is an error", func(t *testing.T) {
		response := page(false, "", device("serial-a"))
		response["IsTruncated"] = "true"
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			return response, nil
		})
		if err == nil {
			t.Fatalf("expected an error for a non-boolean IsTruncated value")
		}
	})

	t.Run("missing IsTruncated ends the Ram list regardless of entry count", func(t *testing.T) {
		items := make([]interface{}, 0, 150)
		for i := 0; i < 150; i++ {
			items = append(items, device("serial-a"))
		}
		response := map[string]interface{}{
			"VirtualMFADevices": map[string]interface{}{"VirtualMFADevice": items},
		}
		devices, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			return response, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(devices) != 150 {
			t.Fatalf("devices = %d, want 150", len(devices))
		}
	})

	t.Run("missing IsTruncated on a short page ends the list", func(t *testing.T) {
		response := map[string]interface{}{
			"VirtualMFADevices": map[string]interface{}{"VirtualMFADevice": []interface{}{device("serial-a")}},
		}
		devices, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			return response, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(devices) != 1 {
			t.Fatalf("devices = %d, want 1", len(devices))
		}
	})

	t.Run("non-object entry in a page without IsTruncated is still an explicit error", func(t *testing.T) {
		items := []interface{}{device("serial-a"), "not-a-device"}
		response := map[string]interface{}{
			"VirtualMFADevices": map[string]interface{}{"VirtualMFADevice": items},
		}
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			return response, nil
		})
		if err == nil || !strings.Contains(err.Error(), "non-object") {
			t.Fatalf("expected a non-object entry error, got %v", err)
		}
	})

	t.Run("non-object entry is an explicit error", func(t *testing.T) {
		response := map[string]interface{}{
			"IsTruncated":       false,
			"VirtualMFADevices": map[string]interface{}{"VirtualMFADevice": []interface{}{device("serial-a"), "not-a-device"}},
		}
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			return response, nil
		})
		if err == nil || !strings.Contains(err.Error(), "non-object") {
			t.Fatalf("expected a non-object entry error, got %v", err)
		}
	})

	t.Run("non-object container is an explicit error", func(t *testing.T) {
		response := map[string]interface{}{
			"IsTruncated":       false,
			"VirtualMFADevices": []interface{}{device("serial-a")},
		}
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			return response, nil
		})
		if err == nil || !strings.Contains(err.Error(), "non-object") {
			t.Fatalf("expected a non-object container error, got %v", err)
		}
	})

	t.Run("non-list entries value is an explicit error", func(t *testing.T) {
		response := map[string]interface{}{
			"IsTruncated":       false,
			"VirtualMFADevices": map[string]interface{}{"VirtualMFADevice": "not-a-list"},
		}
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			return response, nil
		})
		if err == nil || !strings.Contains(err.Error(), "non-list") {
			t.Fatalf("expected a non-list entries error, got %v", err)
		}
	})

	t.Run("entry without SerialNumber is an explicit error", func(t *testing.T) {
		response := map[string]interface{}{
			"IsTruncated":       false,
			"VirtualMFADevices": map[string]interface{}{"VirtualMFADevice": []interface{}{device("serial-a"), map[string]interface{}{"ActivateDate": "2020-10-16T06:02:09Z"}}},
		}
		_, err := listVirtualMFADevicesWith(context.Background(), func(ctx context.Context, marker string) (map[string]interface{}, error) {
			return response, nil
		})
		if err == nil || !strings.Contains(err.Error(), "without a usable SerialNumber") {
			t.Fatalf("expected an entry serial number error, got %v", err)
		}
	})
}

func TestUnitMFADeviceCreateResultUnknown(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"explicit name conflict", &tea.SDKError{StatusCode: tea.Int(409), Code: tea.String("EntityAlreadyExists.VirtualMFADevice")}, false},
		{"explicit permission refusal", &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden.RAM")}, false},
		{"explicit throttling refusal", &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Throttling.User"), Message: tea.String("code: 400, throttled")}, false},
		{"explicit rejected response", fmt.Errorf("%w: status 409", tfclient.ErrRpcRejectedResponse), false},
		{"explicit redirect rejected", fmt.Errorf("%w: status 302", tfclient.ErrRpcRejectedResponse), false},
		{"request not sent", tfclient.ErrRpcRequestNotSent, false},
		{"request not sent wrapping cancel", fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.Canceled), false},
		{"generic error", errors.New("some other failure"), false},
		{"unreadable response", fmt.Errorf("%w: status 502", tfclient.ErrUnreadableResponse), true},
		{"transport error", &url.Error{Op: "Post", URL: "https://example.invalid", Err: errors.New("connection reset")}, true},
		{"context deadline", context.DeadlineExceeded, true},
		{"server 500", &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError")}, true},
		{"service unavailable", &tea.SDKError{StatusCode: tea.Int(503), Code: tea.String("ServiceUnavailable")}, true},
		{"nil error", nil, false},
	}
	for _, c := range cases {
		if got := mfaDeviceCreateResultUnknown(c.err); got != c.want {
			t.Errorf("%s: mfaDeviceCreateResultUnknown = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestUnitMFADeviceCreateOutcomeUnknown(t *testing.T) {
	throttling := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Throttling.User"), Message: tea.String("code: 400, throttled")}
	if mfaDeviceCreateOutcomeUnknown(context.DeadlineExceeded, throttling, false) {
		t.Errorf("a throttling refusal that exhausted the budget must not be treated as an unknown write")
	}
	if !mfaDeviceCreateOutcomeUnknown(context.DeadlineExceeded, throttling, true) {
		t.Errorf("an attempt abandoned in flight after an earlier throttling refusal must be treated as an unknown write")
	}
	if !mfaDeviceCreateOutcomeUnknown(context.DeadlineExceeded, nil, false) {
		t.Errorf("a bare deadline without an explicit refusal must remain unknown")
	}
	if mfaDeviceCreateOutcomeUnknown(&tea.SDKError{StatusCode: tea.Int(409), Code: tea.String("EntityAlreadyExists.VirtualMFADevice")}, nil, false) {
		t.Errorf("an explicit name conflict must not be treated as an unknown write")
	}
	if !mfaDeviceCreateOutcomeUnknown(fmt.Errorf("%w: status 502", tfclient.ErrUnreadableResponse), nil, false) {
		t.Errorf("an unreadable response must be treated as an unknown write")
	}
}

func TestUnitMFADeviceCreateAttempts(t *testing.T) {
	var attempts mfaDeviceCreateAttempts
	throttling := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("Throttling.User")}

	attempts.start()
	dispatched, abandoned, lastErr := attempts.snapshot()
	if dispatched != 1 || !abandoned || lastErr != nil {
		t.Fatalf("in-flight attempt snapshot = (%d, %v, %v); want 1 dispatched, abandoned, no error", dispatched, abandoned, lastErr)
	}

	attempts.finish(throttling)
	dispatched, abandoned, lastErr = attempts.snapshot()
	if dispatched != 1 || abandoned || lastErr != throttling {
		t.Fatalf("completed attempt snapshot = (%d, %v, %v); want 1 dispatched, not abandoned, the attempt error", dispatched, abandoned, lastErr)
	}

	attempts.start()
	attempts.finish(throttling)
	dispatched, abandoned, lastErr = attempts.snapshot()
	if dispatched != 2 || abandoned || lastErr != throttling {
		t.Fatalf("all completed snapshot = (%d, %v, %v); want 2 dispatched, not abandoned, the last error", dispatched, abandoned, lastErr)
	}

	attempts.start()
	dispatched, abandoned, lastErr = attempts.snapshot()
	if dispatched != 3 || !abandoned || lastErr != throttling {
		t.Fatalf("abandoned retry snapshot = (%d, %v, %v); want 3 dispatched, abandoned, previous error kept", dispatched, abandoned, lastErr)
	}
}

// TestUnitMFADeviceCreateUnknownOutcomeDoesNotAdoptExistingDevice proves that
// an unknown Create outcome never records a device found by name in state:
// ownership cannot be proven from an unknown outcome, so the caller only gets
// import guidance and state stays empty, preventing a later replace from
// destroying a device this resource did not create. The scenario replays the
// counterexample: the pre-create list is empty, the create call fails with 500,
// and the bounded visibility wait then sees an unactivated device with the same
// name.
func TestUnitMFADeviceCreateUnknownOutcomeDoesNotAdoptExistingDevice(t *testing.T) {
	const deviceName = "external-device"
	const externalSerial = "acs:ram::1234567890:mfa/external-device"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var listCalls atomic.Int32
	var visible atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case mfaDeviceCreateAction:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"Code":"InternalError","Message":"create response lost"}`))
		case mfaDeviceListAction:
			listCalls.Add(1)
			if visible.Load() {
				_, _ = w.Write([]byte(`{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"` + externalSerial + `"}]}}`))
				return
			}
			visible.Store(true)
			_, _ = w.Write([]byte(`{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[]}}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newMFADeviceRPCTestClient(t, server.URL)

	r := NewMFADeviceResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
		"activate_date":           tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the unknown outcome")
	}
	if got := resp.State.Raw.String(); got != planValue.String() {
		t.Fatalf("Create mutated state after an unknown outcome: %s, want it untouched so no existing device is adopted", got)
	}
	if strings.Contains(resp.State.Raw.String(), externalSerial) {
		t.Fatalf("Create recorded the existing device %q in state after an unknown outcome", externalSerial)
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, externalSerial) || !strings.Contains(detail, "terraform import") {
		t.Fatalf("diagnostic detail %q does not point at an intentional import of %q", detail, externalSerial)
	}
	if listCalls.Load() < 2 {
		t.Fatalf("list calls = %d, want the post-failure visibility lookup to observe the existing device", listCalls.Load())
	}
}

func TestUnitMFADeviceFoundState(t *testing.T) {
	serialNumber, activateDate, ok := mfaDeviceFoundState(map[string]interface{}{
		"SerialNumber": "acs:ram::1234567890:mfa/device001",
		"ActivateDate": "2020-10-16T06:02:09Z",
	})
	if !ok || serialNumber != "acs:ram::1234567890:mfa/device001" || activateDate.ValueString() != "2020-10-16T06:02:09Z" {
		t.Fatalf("found state = (%q, %q, %v); want the serial number and activation time", serialNumber, activateDate.ValueString(), ok)
	}

	unactivatedSerial, unactivatedDate, ok := mfaDeviceFoundState(map[string]interface{}{
		"SerialNumber": "acs:ram::1234567890:mfa/device002",
	})
	if !ok || unactivatedSerial != "acs:ram::1234567890:mfa/device002" || !unactivatedDate.IsNull() {
		t.Fatalf("unactivated found state = (%q, %v, %v); want serial number and null activation date", unactivatedSerial, unactivatedDate, ok)
	}

	if serial, date, ok := mfaDeviceFoundState(map[string]interface{}{}); ok || serial != "" || !date.IsNull() {
		t.Fatalf("missing serial state = (%q, %v, %v); want no recorded identity", serial, date, ok)
	}
}

func TestUnitMFADeviceStringField(t *testing.T) {
	device := map[string]interface{}{
		"SerialNumber": "acs:ram::1234567890:mfa/device001",
		"Count":        3,
		"Nothing":      nil,
	}
	if got := mfaDeviceStringField(device, "SerialNumber"); got != "acs:ram::1234567890:mfa/device001" {
		t.Errorf("mfaDeviceStringField(SerialNumber) = %q", got)
	}
	for _, key := range []string{"Count", "Nothing", "Absent"} {
		if got := mfaDeviceStringField(device, key); got != "" {
			t.Errorf("mfaDeviceStringField(%q) = %q, want empty string", key, got)
		}
	}
}

func TestUnitMFADeviceSerialNumberForName(t *testing.T) {
	cases := []struct {
		name       string
		accountId  string
		deviceName string
		want       string
		wantErr    bool
	}{
		{"standard", "1234567890", "device-001", "acs:ram::1234567890:mfa/device-001", false},
		{"missing account id", "", "device-001", "", true},
		{"missing device name", "1234567890", "", "", true},
	}
	for _, c := range cases {
		got, err := mfaDeviceSerialNumberForName(c.accountId, c.deviceName)
		if c.wantErr {
			if err == nil {
				t.Errorf("%s: expected an error, got serial %q", c.name, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: mfaDeviceSerialNumberForName(%q, %q) = (%q, %v), want %q", c.name, c.accountId, c.deviceName, got, err, c.want)
		}
	}
}

// TestUnitMFADeviceCreateWithoutSerialNumberRecordsIdentity proves that a
// Create accepted with 2xx but without VirtualMFADevice.SerialNumber records
// the pending name identity before the visibility wait and keeps it while the
// device is not yet visible, so a device that never becomes visible is not left
// untracked in state.
func TestUnitMFADeviceCreateWithoutSerialNumberRecordsIdentity(t *testing.T) {
	const deviceName = "derived-device"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var createCalls, deleteCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case mfaDeviceCreateAction:
			createCalls.Add(1)
			_, _ = w.Write([]byte(`{"RequestId":"req-create","VirtualMFADevice":{"Base32StringSeed":"seed"}}`))
		case mfaDeviceListAction:
			_, _ = w.Write([]byte(`{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[]}}`))
		case mfaDeviceDeleteAction:
			deleteCalls.Add(1)
			_, _ = w.Write([]byte(`{"RequestId":"req-delete"}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newMFADeviceRPCTestClient(t, server.URL)

	r := NewMFADeviceResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
		"activate_date":           tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
	})

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the missing SerialNumber")
	}
	var actual mfaDeviceResourceModel
	if diags := resp.State.Get(context.Background(), &actual); diags.HasError() {
		t.Fatalf("read Create state: %v", diags)
	}
	wantPending := "mfa-device-name:" + deviceName
	if got := actual.Id.ValueString(); got != wantPending {
		t.Fatalf("state id = %q, want the pending identity %q kept while the device is not visible", got, wantPending)
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, wantPending) {
		t.Fatalf("diagnostic detail %q does not mention the recorded identity %q", detail, wantPending)
	}
	if createCalls.Load() != 1 {
		t.Fatalf("CreateVirtualMFADevice calls = %d, want 1", createCalls.Load())
	}
	if deleteCalls.Load() != 0 {
		t.Fatalf("DeleteVirtualMFADevice calls = %d, want 0", deleteCalls.Load())
	}
}

// TestUnitMFADeviceCreateInvisibleSerialDeviceKeepsPendingIdentity proves that
// a Create whose 2xx response carries a serial number but whose device is not
// yet visible in ListVirtualMFADevices keeps the pending name identity in
// state, and that Read keeps that state while the device is still missing and
// resolves it to the listed serial number once the device becomes visible.
func TestUnitMFADeviceCreateInvisibleSerialDeviceKeepsPendingIdentity(t *testing.T) {
	const deviceName = "serial-device"
	const serialNumber = "acs:ram::1234567890:mfa/serial-device"
	const pendingId = "mfa-device-name:" + deviceName
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var visible atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case mfaDeviceCreateAction:
			_, _ = w.Write([]byte(`{"RequestId":"req-create","VirtualMFADevice":{"SerialNumber":"` + serialNumber + `","Base32StringSeed":"seed"}}`))
		case mfaDeviceListAction:
			if visible.Load() {
				_, _ = w.Write([]byte(`{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"` + serialNumber + `","ActivateDate":"2020-10-16T06:02:09Z"}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[]}}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newMFADeviceRPCTestClient(t, server.URL)

	r := NewMFADeviceResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
		"activate_date":           tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the unconfirmed visibility")
	}
	var created mfaDeviceResourceModel
	if diags := resp.State.Get(context.Background(), &created); diags.HasError() {
		t.Fatalf("read Create state: %v", diags)
	}
	if got := created.Id.ValueString(); got != pendingId {
		t.Fatalf("Create state id = %q, want the pending identity %q kept until the device is visible", got, pendingId)
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, pendingId) {
		t.Fatalf("Create diagnostic detail %q does not mention the kept pending identity %q", detail, pendingId)
	}

	readResp := &fwresource.ReadResponse{State: resp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: resp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics while device is invisible: %v", readResp.Diagnostics)
	}
	var hidden mfaDeviceResourceModel
	if diags := readResp.State.Get(context.Background(), &hidden); diags.HasError() {
		t.Fatalf("read state while device is invisible: %v", diags)
	}
	if got := hidden.Id.ValueString(); got != pendingId {
		t.Fatalf("Read dropped the accepted device from state: id = %q, want %q", got, pendingId)
	}

	visible.Store(true)
	finalResp := &fwresource.ReadResponse{State: readResp.State}
	r.Read(context.Background(), fwresource.ReadRequest{State: readResp.State}, finalResp)
	if finalResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics once device is visible: %v", finalResp.Diagnostics)
	}
	var resolved mfaDeviceResourceModel
	if diags := finalResp.State.Get(context.Background(), &resolved); diags.HasError() {
		t.Fatalf("read state once device is visible: %v", diags)
	}
	if got := resolved.Id.ValueString(); got != serialNumber {
		t.Fatalf("Read resolved state id = %q, want the listed serial number %q", got, serialNumber)
	}
	if got := resolved.ActivateDate.ValueString(); got != "2020-10-16T06:02:09Z" {
		t.Fatalf("Read resolved activate_date = %q, want the listed activation time", got)
	}
}

// TestUnitMFADeviceDeleteOnlyTreatsExactAbsenceCodeAsGone proves that Delete
// converges only on the exact absence code; a prefix code or a payload that
// merely mentions the absence code must surface as an error and keep the state.
func TestUnitMFADeviceDeleteOnlyTreatsExactAbsenceCodeAsGone(t *testing.T) {
	const deviceName = "serial-device"
	const serialNumber = "acs:ram::1234567890:mfa/serial-device"
	cases := []struct {
		name      string
		status    int
		body      string
		wantError bool
	}{
		{
			name:   "exact absence code converges",
			status: http.StatusNotFound,
			body:   `{"Code":"EntityNotExist.VirtualMFADevice","Message":"device not exist"}`,
		},
		{
			name:      "prefix absence code surfaces",
			status:    http.StatusNotFound,
			body:      `{"Code":"EntityNotExist","Message":"other entity missing"}`,
			wantError: true,
		},
		{
			name:      "prefix Virtual absence code surfaces",
			status:    http.StatusNotFound,
			body:      `{"Code":"EntityNotExist.Virtual","Message":"other virtual entity missing"}`,
			wantError: true,
		},
		{
			name:      "payload mentioning the absence code surfaces",
			status:    http.StatusBadRequest,
			body:      `{"Code":"Forbidden.RAM","Message":"EntityNotExist.VirtualMFADevice is not allowed here"}`,
			wantError: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			var deleteCalls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if r.Form.Get("Action") != mfaDeviceDeleteAction {
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if got := r.Form.Get("SerialNumber"); got != serialNumber {
					t.Errorf("DeleteVirtualMFADevice SerialNumber = %q, want %q", got, serialNumber)
				}
				deleteCalls.Add(1)
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)
			client := newMFADeviceRPCTestClient(t, server.URL)

			r := NewMFADeviceResource()
			configurable, ok := r.(fwresource.ResourceWithConfigure)
			if !ok {
				t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
			}
			var configureResp fwresource.ConfigureResponse
			configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":                      tftypes.NewValue(tftypes.String, serialNumber),
				"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
				"activate_date":           tftypes.NewValue(tftypes.String, nil),
				"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
			})
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}
			resp := &fwresource.DeleteResponse{State: state}
			r.Delete(ctx, fwresource.DeleteRequest{State: state}, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("Delete diagnostics HasError = %v, want %v: %v", got, tc.wantError, resp.Diagnostics)
			}
			var kept mfaDeviceResourceModel
			if diags := resp.State.Get(ctx, &kept); diags.HasError() {
				t.Fatalf("read Delete state: %v", diags)
			}
			if got := kept.Id.ValueString(); got != serialNumber {
				t.Fatalf("state id = %q, want the serial number kept", got)
			}
			if got := deleteCalls.Load(); got != 1 {
				t.Fatalf("DeleteVirtualMFADevice calls = %d, want 1", got)
			}
		})
	}
}

// TestUnitMFADeviceCreateWithoutResolvableAccountIdRecordsPendingIdentity
// proves that an unresolvable caller account ID no longer blocks the create
// and that a 2xx response without SerialNumber still records a name-based
// pending identity in state.
func TestUnitMFADeviceCreateWithoutResolvableAccountIdRecordsPendingIdentity(t *testing.T) {
	const deviceName = "unresolved-account"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var createCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "GetCallerIdentity":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"Code":"Forbidden","Message":"sts unavailable"}`))
		case mfaDeviceCreateAction:
			createCalls.Add(1)
			_, _ = w.Write([]byte(`{"RequestId":"req-create","VirtualMFADevice":{"Base32StringSeed":"seed"}}`))
		case mfaDeviceListAction:
			_, _ = w.Write([]byte(`{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[]}}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newMFADeviceUnresolvedAccountClient(t, server.URL)

	r := NewMFADeviceResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
		"activate_date":           tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
	})

	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Create to report the missing SerialNumber")
	}
	if createCalls.Load() != 1 {
		t.Fatalf("CreateVirtualMFADevice calls = %d, want 1 even when the account ID cannot be resolved", createCalls.Load())
	}
	var actual mfaDeviceResourceModel
	if diags := resp.State.Get(context.Background(), &actual); diags.HasError() {
		t.Fatalf("read Create state: %v", diags)
	}
	wantPending := "mfa-device-name:" + deviceName
	if got := actual.Id.ValueString(); got != wantPending {
		t.Fatalf("state id = %q, want the pending identity %q recorded for a 2xx response without SerialNumber", got, wantPending)
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, wantPending) {
		t.Fatalf("diagnostic detail %q does not mention the recorded pending identity %q", detail, wantPending)
	}
}

func TestUnitMFADevicePendingIdentity(t *testing.T) {
	if got := mfaDevicePendingId("device-001"); got != "mfa-device-name:device-001" {
		t.Errorf("mfaDevicePendingId = %q", got)
	}
	if name, ok := mfaDevicePendingName("mfa-device-name:device-001"); !ok || name != "device-001" {
		t.Errorf("mfaDevicePendingName pending = (%q, %v), want device-001", name, ok)
	}
	for _, id := range []string{"acs:ram::1234567890:mfa/device-001", "mfa-device-name:", ""} {
		if name, ok := mfaDevicePendingName(id); ok || name != "" {
			t.Errorf("mfaDevicePendingName(%q) = (%q, %v), want not pending", id, name, ok)
		}
	}
}

// TestUnitMFADeviceImportStateRejectsPendingIdentity proves that the internal
// pending identity created while a device is not yet visible cannot be
// imported, while importing by the device serial number still passes through.
func TestUnitMFADeviceImportStateRejectsPendingIdentity(t *testing.T) {
	ctx := context.Background()
	r := NewMFADeviceResource()
	importer, ok := r.(fwresource.ResourceWithImportState)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithImportState", r)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	newResp := func() *fwresource.ImportStateResponse {
		raw := tftypes.NewValue(objectType, map[string]tftypes.Value{
			"id":                      tftypes.NewValue(tftypes.String, nil),
			"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, nil),
			"activate_date":           tftypes.NewValue(tftypes.String, nil),
			"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
		})
		return &fwresource.ImportStateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: raw}}
	}

	pendingResp := newResp()
	importer.ImportState(ctx, fwresource.ImportStateRequest{ID: "mfa-device-name:demo-device"}, pendingResp)
	if !pendingResp.Diagnostics.HasError() {
		t.Fatal("expected importing the internal pending identity to fail")
	}
	foundPendingError := false
	for _, d := range pendingResp.Diagnostics.Errors() {
		if strings.Contains(d.Detail(), "pending identity") {
			foundPendingError = true
		}
	}
	if !foundPendingError {
		t.Fatalf("pending import diagnostics = %v, want an error explaining the internal pending identity", pendingResp.Diagnostics)
	}

	const serial = "acs:ram::1234567890:mfa/demo-device"
	serialResp := newResp()
	importer.ImportState(ctx, fwresource.ImportStateRequest{ID: serial}, serialResp)
	if serialResp.Diagnostics.HasError() {
		t.Fatalf("ImportState diagnostics: %v", serialResp.Diagnostics)
	}
	var actual mfaDeviceResourceModel
	if diags := serialResp.State.Get(ctx, &actual); diags.HasError() {
		t.Fatalf("read ImportState value: %v", diags)
	}
	if got := actual.Id.ValueString(); got != serial {
		t.Fatalf("imported id = %q, want %q", got, serial)
	}
}

// TestUnitMFADeviceReadResolvesPendingIdentity proves that Read resolves a
// pending name identity to the listed serial number once the device becomes
// visible and keeps the pending identity while it is still missing.
func TestUnitMFADeviceReadResolvesPendingIdentity(t *testing.T) {
	const deviceName = "pending-device"
	const serialNumber = "acs:ram::1234567890:mfa/pending-device"
	const pendingId = "mfa-device-name:" + deviceName
	cases := []struct {
		name       string
		listBody   string
		wantId     string
		wantActive bool
	}{
		{
			name:       "device visible resolves serial",
			listBody:   `{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"` + serialNumber + `","ActivateDate":"2020-10-16T06:02:09Z"}]}}`,
			wantId:     serialNumber,
			wantActive: true,
		},
		{
			name:     "device still invisible keeps pending identity",
			listBody: `{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[]}}`,
			wantId:   pendingId,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if r.Form.Get("Action") != mfaDeviceListAction {
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_, _ = w.Write([]byte(tc.listBody))
			}))
			t.Cleanup(server.Close)
			client := newMFADeviceRPCTestClient(t, server.URL)

			r := NewMFADeviceResource()
			configurable, ok := r.(fwresource.ResourceWithConfigure)
			if !ok {
				t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
			}
			var configureResp fwresource.ConfigureResponse
			configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":                      tftypes.NewValue(tftypes.String, pendingId),
				"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
				"activate_date":           tftypes.NewValue(tftypes.String, nil),
				"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
			})
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}
			resp := &fwresource.ReadResponse{State: state}
			r.Read(ctx, fwresource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
			}
			var actual mfaDeviceResourceModel
			if diags := resp.State.Get(ctx, &actual); diags.HasError() {
				t.Fatalf("read Read state: %v", diags)
			}
			if got := actual.Id.ValueString(); got != tc.wantId {
				t.Fatalf("state id = %q, want %q", got, tc.wantId)
			}
			if got := actual.VirtualMFADeviceName.ValueString(); got != deviceName {
				t.Fatalf("state name = %q, want %q", got, deviceName)
			}
			if tc.wantActive && actual.ActivateDate.ValueString() != "2020-10-16T06:02:09Z" {
				t.Fatalf("state activate_date = %q, want the listed activation time", actual.ActivateDate.ValueString())
			}
			if !tc.wantActive && !actual.ActivateDate.IsNull() {
				t.Fatalf("state activate_date = %q, want null", actual.ActivateDate.ValueString())
			}
		})
	}
}

// TestUnitMFADeviceDeleteResolvesPendingIdentity proves that Delete resolves a
// pending name identity to the listed serial number, falls back to the derived
// serial number when the device never becomes visible so EntityNotExist
// converges, and keeps the pending identity only when no identity is derivable.
func TestUnitMFADeviceDeleteResolvesPendingIdentity(t *testing.T) {
	const deviceName = "pending-device"
	const serialNumber = "acs:ram::1234567890:mfa/pending-device"
	const derivedSerialNumber = "acs:ram::1234567890:mfa/pending-device"
	cases := []struct {
		name                  string
		listBody              string
		deleteStatus          int
		deleteBody            string
		timeout               time.Duration
		unresolvedAccount     bool
		wantError             bool
		wantDeletes           int32
		wantDeleteSerial      string
		wantErrorDetailSubstr string
	}{
		{
			name:             "device visible resolves and deletes serial",
			listBody:         `{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"` + serialNumber + `"}]}}`,
			timeout:          5 * time.Second,
			wantDeletes:      1,
			wantDeleteSerial: serialNumber,
		},
		{
			name:             "invisible device derives serial and deletes",
			listBody:         `{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[]}}`,
			timeout:          time.Second,
			wantDeletes:      1,
			wantDeleteSerial: derivedSerialNumber,
		},
		{
			name:             "invisible device derived delete treats not exist as converged",
			listBody:         `{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[]}}`,
			timeout:          time.Second,
			deleteStatus:     http.StatusNotFound,
			deleteBody:       `{"Code":"EntityNotExist.VirtualMFADevice","Message":"device not exist"}`,
			wantDeletes:      1,
			wantDeleteSerial: derivedSerialNumber,
		},
		{
			name:                  "account id unavailable and invisible keeps pending identity with an error",
			listBody:              `{"RequestId":"req-list","IsTruncated":false,"VirtualMFADevices":{"VirtualMFADevice":[]}}`,
			timeout:               time.Second,
			unresolvedAccount:     true,
			wantError:             true,
			wantErrorDetailSubstr: "pending identity is kept in state",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()
			var deleteCalls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request form: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "GetCallerIdentity":
					w.WriteHeader(http.StatusForbidden)
					_, _ = w.Write([]byte(`{"Code":"Forbidden","Message":"sts unavailable"}`))
				case mfaDeviceListAction:
					_, _ = w.Write([]byte(tc.listBody))
				case mfaDeviceDeleteAction:
					deleteCalls.Add(1)
					if got := r.Form.Get("SerialNumber"); got != tc.wantDeleteSerial {
						t.Errorf("DeleteVirtualMFADevice SerialNumber = %q, want %q", got, tc.wantDeleteSerial)
					}
					if tc.deleteStatus != 0 {
						w.WriteHeader(tc.deleteStatus)
					}
					body := tc.deleteBody
					if body == "" {
						body = `{"RequestId":"req-delete"}`
					}
					_, _ = w.Write([]byte(body))
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(server.Close)
			var client *tfclient.AliyunClient
			if tc.unresolvedAccount {
				client = newMFADeviceUnresolvedAccountClient(t, server.URL)
			} else {
				client = newMFADeviceRPCTestClient(t, server.URL)
			}

			r := NewMFADeviceResource()
			configurable, ok := r.(fwresource.ResourceWithConfigure)
			if !ok {
				t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
			}
			var configureResp fwresource.ConfigureResponse
			configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
			if configureResp.Diagnostics.HasError() {
				t.Fatalf("configure resource: %v", configureResp.Diagnostics)
			}
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
			}
			stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"id":                      tftypes.NewValue(tftypes.String, "mfa-device-name:"+deviceName),
				"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
				"activate_date":           tftypes.NewValue(tftypes.String, nil),
				"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
			})
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}
			resp := &fwresource.DeleteResponse{State: state}
			r.Delete(ctx, fwresource.DeleteRequest{State: state}, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("Delete diagnostics HasError = %v, want %v: %v", got, tc.wantError, resp.Diagnostics)
			}
			if tc.wantError {
				detail := resp.Diagnostics.Errors()[0].Detail()
				if !strings.Contains(detail, tc.wantErrorDetailSubstr) {
					t.Fatalf("Delete detail %q does not contain %q", detail, tc.wantErrorDetailSubstr)
				}
				var kept mfaDeviceResourceModel
				if diags := resp.State.Get(context.Background(), &kept); diags.HasError() {
					t.Fatalf("read Delete state: %v", diags)
				}
				if got := kept.Id.ValueString(); got != "mfa-device-name:"+deviceName {
					t.Fatalf("state id = %q, want the pending identity kept", got)
				}
			}
			if got := deleteCalls.Load(); got != tc.wantDeletes {
				t.Fatalf("DeleteVirtualMFADevice calls = %d, want %d", got, tc.wantDeletes)
			}
		})
	}
}

// newMFADeviceRPCTestClient builds a client with a fixed account ID and the RAM
// endpoint pointed at endpoint so the MFA resource unit tests do not depend on
// a helper defined in another entity's internal unit test file.
func newMFADeviceRPCTestClient(t *testing.T, endpoint string) *tfclient.AliyunClient {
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
	client, err := tfclient.NewClient(&tfconfig.Config{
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
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ram", strings.TrimPrefix(endpoint, "http://"))
	return client
}

// newMFADeviceUnresolvedAccountClient builds a client whose account ID is not
// cached and whose STS endpoint rejects GetCallerIdentity, so account ID
// resolution fails without touching the network.
func newMFADeviceUnresolvedAccountClient(t *testing.T, endpoint string) *tfclient.AliyunClient {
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
	endpointHost := strings.TrimPrefix(endpoint, "http://")
	client, err := tfclient.NewClient(&tfconfig.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		StsEndpoint:          endpointHost,
	})
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("ram", endpointHost)
	return client
}

func TestUnitMFADeviceSerialNumberFromCreateResponse(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		want     string
	}{
		{
			name:     "serial number present",
			response: map[string]interface{}{"VirtualMFADevice": map[string]interface{}{"SerialNumber": "acs:ram::1234567890:mfa/device001"}},
			want:     "acs:ram::1234567890:mfa/device001",
		},
		{
			name:     "device missing",
			response: map[string]interface{}{},
			want:     "",
		},
		{
			name:     "serial number missing",
			response: map[string]interface{}{"VirtualMFADevice": map[string]interface{}{"Base32StringSeed": "seed"}},
			want:     "",
		},
	}
	for _, c := range cases {
		if got := mfaDeviceSerialNumberFromCreateResponse(c.response); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func mfaDeviceRawTimeouts(objectType tftypes.Object, create, read, deleteTimeout interface{}) tftypes.Value {
	timeoutType := objectType.AttributeTypes["timeouts"]
	return tftypes.NewValue(timeoutType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, create),
		"read":   tftypes.NewValue(tftypes.String, read),
		"delete": tftypes.NewValue(tftypes.String, deleteTimeout),
	})
}

func mfaDeviceTestTimeoutsValue(t *testing.T, create, read, deleteTimeout *string) timeouts.Value {
	t.Helper()
	attrTypes := map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"delete": types.StringType,
	}
	value := func(in *string) attr.Value {
		if in == nil {
			return types.StringNull()
		}
		return types.StringValue(*in)
	}
	return timeouts.Value{Object: types.ObjectValueMust(attrTypes, map[string]attr.Value{
		"create": value(create),
		"read":   value(read),
		"delete": value(deleteTimeout),
	})}
}

// TestUnitMFADeviceTimeoutsAccessor covers the official timeouts accessors:
// unset values fall back to the original budgets, configured values are parsed
// per lifecycle, and invalid values return a diagnostic with the default.
func TestUnitMFADeviceTimeoutsAccessor(t *testing.T) {
	ctx := context.Background()
	r := NewMFADeviceResource()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	if _, ok := schemaResp.Schema.Blocks["timeouts"]; !ok {
		t.Fatal("schema must declare the official timeouts block")
	}

	nullTimeouts := timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"delete": types.StringType,
	})}
	if got, diags := nullTimeouts.Create(ctx, mfaDeviceWriteTimeout); diags.HasError() || got != mfaDeviceWriteTimeout {
		t.Errorf("null create timeout = %s (diags %v), want default %s", got, diags, mfaDeviceWriteTimeout)
	}
	if got, diags := nullTimeouts.Read(ctx, mfaDeviceReadTimeout); diags.HasError() || got != mfaDeviceReadTimeout {
		t.Errorf("null read timeout = %s (diags %v), want default %s", got, diags, mfaDeviceReadTimeout)
	}
	if got, diags := nullTimeouts.Delete(ctx, mfaDeviceDeleteTimeout); diags.HasError() || got != mfaDeviceDeleteTimeout {
		t.Errorf("null delete timeout = %s (diags %v), want default %s", got, diags, mfaDeviceDeleteTimeout)
	}

	create := "2m"
	read := "3m"
	deleteTimeout := "4m"
	custom := mfaDeviceTestTimeoutsValue(t, &create, &read, &deleteTimeout)
	if got, diags := custom.Create(ctx, mfaDeviceWriteTimeout); diags.HasError() || got != 2*time.Minute {
		t.Errorf("custom create timeout = %s (diags %v), want 2m", got, diags)
	}
	if got, diags := custom.Read(ctx, mfaDeviceReadTimeout); diags.HasError() || got != 3*time.Minute {
		t.Errorf("custom read timeout = %s (diags %v), want 3m", got, diags)
	}
	if got, diags := custom.Delete(ctx, mfaDeviceDeleteTimeout); diags.HasError() || got != 4*time.Minute {
		t.Errorf("custom delete timeout = %s (diags %v), want 4m", got, diags)
	}

	invalid := "not-a-duration"
	bad := mfaDeviceTestTimeoutsValue(t, &invalid, &invalid, &invalid)
	if got, diags := bad.Create(ctx, mfaDeviceWriteTimeout); !diags.HasError() || got != mfaDeviceWriteTimeout {
		t.Errorf("invalid create timeout = %s (diags %v), want default with diagnostic", got, diags)
	}
	if got, diags := bad.Read(ctx, mfaDeviceReadTimeout); !diags.HasError() || got != mfaDeviceReadTimeout {
		t.Errorf("invalid read timeout = %s (diags %v), want default with diagnostic", got, diags)
	}
	if got, diags := bad.Delete(ctx, mfaDeviceDeleteTimeout); !diags.HasError() || got != mfaDeviceDeleteTimeout {
		t.Errorf("invalid delete timeout = %s (diags %v), want default with diagnostic", got, diags)
	}
}

// TestUnitMFADeviceOperationTimeoutsWired proves the configured timeouts reach
// the real CRUD paths: an invalid duration fails the operation before any
// request is sent, while a valid custom value is applied and the Read path
// keeps the configured timeouts in state after rebuilding it from the list
// response.
func TestUnitMFADeviceOperationTimeoutsWired(t *testing.T) {
	const deviceName = "timeout-device"
	const serialNumber = "acs:ram::1234567890:mfa/timeout-device"
	ctx := context.Background()

	r := NewMFADeviceResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}

	t.Run("create rejects an invalid timeout before sending a request", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"RequestId":"req-create","VirtualMFADevice":{"SerialNumber":"` + serialNumber + `"}}`))
		}))
		t.Cleanup(server.Close)
		client := newMFADeviceRPCTestClient(t, server.URL)
		var configureResp fwresource.ConfigureResponse
		configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
		if configureResp.Diagnostics.HasError() {
			t.Fatalf("configure resource: %v", configureResp.Diagnostics)
		}
		planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
			"id":                      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
			"activate_date":           tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			"timeouts":                mfaDeviceRawTimeouts(objectType, "not-a-duration", nil, nil),
		})
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
		r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected Create to reject the invalid create timeout")
		}
		if requests.Load() != 0 {
			t.Fatalf("requests = %d, want 0 when the configured timeout cannot be parsed", requests.Load())
		}
	})

	t.Run("delete rejects an invalid timeout before sending a request", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"RequestId":"req-delete"}`))
		}))
		t.Cleanup(server.Close)
		client := newMFADeviceRPCTestClient(t, server.URL)
		var configureResp fwresource.ConfigureResponse
		configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
		if configureResp.Diagnostics.HasError() {
			t.Fatalf("configure resource: %v", configureResp.Diagnostics)
		}
		stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
			"id":                      tftypes.NewValue(tftypes.String, serialNumber),
			"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
			"activate_date":           tftypes.NewValue(tftypes.String, nil),
			"timeouts":                mfaDeviceRawTimeouts(objectType, nil, nil, "not-a-duration"),
		})
		state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}
		resp := &fwresource.DeleteResponse{State: state}
		r.Delete(ctx, fwresource.DeleteRequest{State: state}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected Delete to reject the invalid delete timeout")
		}
		if requests.Load() != 0 {
			t.Fatalf("requests = %d, want 0 when the configured timeout cannot be parsed", requests.Load())
		}
	})

	t.Run("read applies and preserves configured timeouts", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse request form: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.Form.Get("Action") != mfaDeviceListAction {
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if got := r.Form.Get("Version"); got != "2015-05-01" {
				t.Errorf("request Version = %q, want 2015-05-01", got)
			}
			requests.Add(1)
			_, _ = w.Write([]byte(`{"RequestId":"req-list","VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"` + serialNumber + `","ActivateDate":"2020-10-16T06:02:09Z"}]}}`))
		}))
		t.Cleanup(server.Close)
		client := newMFADeviceRPCTestClient(t, server.URL)
		var configureResp fwresource.ConfigureResponse
		configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
		if configureResp.Diagnostics.HasError() {
			t.Fatalf("configure resource: %v", configureResp.Diagnostics)
		}
		stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
			"id":                      tftypes.NewValue(tftypes.String, serialNumber),
			"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
			"activate_date":           tftypes.NewValue(tftypes.String, nil),
			"timeouts":                mfaDeviceRawTimeouts(objectType, "4m", "2m", "9m"),
		})
		state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}
		resp := &fwresource.ReadResponse{State: state}
		r.Read(ctx, fwresource.ReadRequest{State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
		}
		if requests.Load() != 1 {
			t.Fatalf("requests = %d, want 1", requests.Load())
		}
		var actual mfaDeviceResourceModel
		if diags := resp.State.Get(ctx, &actual); diags.HasError() {
			t.Fatalf("read state: %v", diags)
		}
		if got := actual.ActivateDate.ValueString(); got != "2020-10-16T06:02:09Z" {
			t.Fatalf("activate_date = %q, want the listed activation time", got)
		}
		if got, diags := actual.Timeouts.Create(ctx, time.Minute); diags.HasError() || got != 4*time.Minute {
			t.Fatalf("state timeouts.create = %s (diags %v), want 4m preserved", got, diags)
		}
		if got, diags := actual.Timeouts.Read(ctx, time.Minute); diags.HasError() || got != 2*time.Minute {
			t.Fatalf("state timeouts.read = %s (diags %v), want 2m preserved", got, diags)
		}
		if got, diags := actual.Timeouts.Delete(ctx, time.Minute); diags.HasError() || got != 9*time.Minute {
			t.Fatalf("state timeouts.delete = %s (diags %v), want 9m preserved", got, diags)
		}
	})

	t.Run("timeouts-only update applies timeouts without an API call", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"RequestId":"req"}`))
		}))
		t.Cleanup(server.Close)
		client := newMFADeviceRPCTestClient(t, server.URL)
		var configureResp fwresource.ConfigureResponse
		configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
		if configureResp.Diagnostics.HasError() {
			t.Fatalf("configure resource: %v", configureResp.Diagnostics)
		}
		stateValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
			"id":                      tftypes.NewValue(tftypes.String, serialNumber),
			"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
			"activate_date":           tftypes.NewValue(tftypes.String, nil),
			"timeouts":                mfaDeviceRawTimeouts(objectType, "4m", "3m", "6m"),
		})
		planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
			"id":                      tftypes.NewValue(tftypes.String, serialNumber),
			"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
			"activate_date":           tftypes.NewValue(tftypes.String, nil),
			"timeouts":                mfaDeviceRawTimeouts(objectType, "5m", "2m", "7m"),
		})
		state := tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}
		resp := &fwresource.UpdateResponse{State: state}
		r.Update(ctx, fwresource.UpdateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}, State: state}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
		}
		if requests.Load() != 0 {
			t.Fatalf("requests = %d, want 0 for a timeouts-only update", requests.Load())
		}
		var actual mfaDeviceResourceModel
		if diags := resp.State.Get(ctx, &actual); diags.HasError() {
			t.Fatalf("read state: %v", diags)
		}
		if got := actual.Id.ValueString(); got != serialNumber {
			t.Fatalf("state id = %q, want %q kept", got, serialNumber)
		}
		if got, diags := actual.Timeouts.Create(ctx, time.Minute); diags.HasError() || got != 5*time.Minute {
			t.Fatalf("state timeouts.create = %s (diags %v), want 5m applied", got, diags)
		}
		if got, diags := actual.Timeouts.Read(ctx, time.Minute); diags.HasError() || got != 2*time.Minute {
			t.Fatalf("state timeouts.read = %s (diags %v), want 2m applied", got, diags)
		}
		if got, diags := actual.Timeouts.Delete(ctx, time.Minute); diags.HasError() || got != 7*time.Minute {
			t.Fatalf("state timeouts.delete = %s (diags %v), want 7m applied", got, diags)
		}
	})
}

// TestUnitMFADeviceRequestUsesRamContract proves the MFA RPCs use the public
// Ram/2015-05-01 actions: the version is sent on every request and the list
// request does not fabricate undeclared MaxItems/Marker parameters on the
// first page.
func TestUnitMFADeviceRequestUsesRamContract(t *testing.T) {
	const deviceName = "ram-contract-device"
	ctx := context.Background()
	var mu sync.Mutex
	var actions, versions []string
	var listHasMaxItems, listHasMarkerFirstPage bool
	var listCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		actions = append(actions, r.Form.Get("Action"))
		versions = append(versions, r.Form.Get("Version"))
		if r.Form.Get("Action") == mfaDeviceListAction {
			listCalls++
			if listCalls == 1 {
				listHasMaxItems = r.Form.Has("MaxItems")
				listHasMarkerFirstPage = r.Form.Has("Marker")
			}
		}
		mu.Unlock()
		switch r.Form.Get("Action") {
		case mfaDeviceCreateAction:
			_, _ = w.Write([]byte(`{"RequestId":"req-create","VirtualMFADevice":{"SerialNumber":"acs:ram::1234567890:mfa/` + deviceName + `"}}`))
		case mfaDeviceListAction:
			_, _ = w.Write([]byte(`{"RequestId":"req-list","VirtualMFADevices":{"VirtualMFADevice":[{"SerialNumber":"acs:ram::1234567890:mfa/` + deviceName + `"}]}}`))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newMFADeviceRPCTestClient(t, server.URL)

	r := NewMFADeviceResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(ctx, fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	planValue := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"virtual_mfa_device_name": tftypes.NewValue(tftypes.String, deviceName),
		"activate_date":           tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"timeouts":                tftypes.NewValue(objectType.AttributeTypes["timeouts"], nil),
	})
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planValue}}
	r.Create(ctx, fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(actions) < 2 || actions[0] != mfaDeviceCreateAction || actions[1] != mfaDeviceListAction {
		t.Fatalf("actions = %v, want create then list", actions)
	}
	for _, version := range versions {
		if version != "2015-05-01" {
			t.Fatalf("request versions = %v, want every request on 2015-05-01", versions)
		}
	}
	if listHasMaxItems {
		t.Error("the first list request must not send the undeclared MaxItems parameter")
	}
	if listHasMarkerFirstPage {
		t.Error("the first list request must not send a Marker parameter")
	}
}
