package mscopensubscription_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	mscsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/mscopensubscription"
	fwaction "github.com/hashicorp/terraform-plugin-framework/action"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// TestAccAliCloudMscSubContactVerificationMessageAction exercises the framework
// Action form of the verification message through the real Terraform CLI
// (>= 1.14): the after_create trigger of the contact invokes the action once,
// and the second step replays an unchanged configuration so its plan fires no
// action event at all. The verification state reported by the read-only
// alicloud_msc_sub_contacts data source must keep counting down across both
// steps: the server-side last_mobile_verification_time_stamp is the remaining
// window opened by a send, so an unchanged second plan must observe a strictly
// smaller value, while a re-sent message would reset it to the initial window.
func TestAccAliCloudMscSubContactVerificationMessageAction(t *testing.T) {
	resourceId := "alicloud_msc_sub_contact.default"
	contactsId := "data.alicloud_msc_sub_contacts.default"
	var lastStamp string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckAlicloudMscSubContactVerificationMessageAction,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					testAccCheckMscSubContactVerificationStamp(contactsId, &lastStamp),
				),
			},
			{
				// Unchanged configuration: the second plan has no action event,
				// so nothing is sent again and the window opened by the first
				// step keeps counting down instead of being reset.
				Config: testAccCheckAlicloudMscSubContactVerificationMessageAction,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					testAccCheckMscSubContactVerificationStamp(contactsId, &lastStamp),
				),
			},
		},
	})
}

const testAccCheckAlicloudMscSubContactVerificationMessageAction = `
resource "alicloud_msc_sub_contact" "default" {
  contact_name = "tftest"
  position     = "Other"
  email        = "123@163.com"
  mobile       = "12345257908"

  lifecycle {
    action_trigger {
      events = [after_create, after_update]

      actions = [action.alicloud_msc_sub_contact_verification_message.default]
    }
  }
}

action "alicloud_msc_sub_contact_verification_message" "default" {
  config {
    contact_id = alicloud_msc_sub_contact.default.id
    type       = 1
  }
}

data "alicloud_msc_sub_contacts" "default" {
  ids = [alicloud_msc_sub_contact.default.id]
}
`

// testAccCheckMscSubContactVerificationStamp pins the no-re-send contract of
// the action trigger through the server-side verification window: the first
// step records the window the apply-time invoke opened, and every later step
// must observe a strictly smaller value — the same send still counting down.
// A re-sent message would reset the window to its initial value and fail the
// check.
func testAccCheckMscSubContactVerificationStamp(name string, lastStamp *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource %s not found in state", name)
		}
		count, ok := rs.Primary.Attributes["contacts.#"]
		if !ok || count != "1" {
			return fmt.Errorf("expected exactly one contact in %s, got %v", name, rs.Primary.Attributes["contacts.#"])
		}
		stamp := rs.Primary.Attributes["contacts.0.last_mobile_verification_time_stamp"]
		if *lastStamp == "" {
			window, err := strconv.Atoi(stamp)
			if err != nil || window <= 0 {
				return fmt.Errorf("the first step observed no verification window (last_mobile_verification_time_stamp %q): the after_create trigger did not send", stamp)
			}
			*lastStamp = stamp
			return nil
		}
		current, err := strconv.Atoi(stamp)
		if err != nil {
			return fmt.Errorf("parsing last_mobile_verification_time_stamp %q: %s", stamp, err)
		}
		previous, err := strconv.Atoi(*lastStamp)
		if err != nil {
			return fmt.Errorf("parsing the recorded last_mobile_verification_time_stamp %q: %s", *lastStamp, err)
		}
		if current >= previous {
			return fmt.Errorf("verification window reset between steps: last_mobile_verification_time_stamp %q -> %q; a re-sent message would reset the countdown", *lastStamp, stamp)
		}
		*lastStamp = stamp
		return nil
	}
}

// ---------------------------------------------------------------------------
// The alicloud_msc_sub_contact_verification_message action through the
// provider protocol. The tests below drive ValidateActionConfig and
// InvokeAction on a real proto5 server, and the transport is a local HTTP
// server, so the invoke path exercises request construction, signing, the
// endpoint resolution of MscOpenSubscription and the response decoding
// instead of stubs.
// ---------------------------------------------------------------------------

const contactVerificationMessageActionTestType = "alicloud_msc_sub_contact_verification_message"

var contactVerificationMessageActionTestConfigType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
	"contact_id": tftypes.String,
	"type":       tftypes.Number,
}}

type contactVerificationMessageActionTestProvider struct {
	client *client.AliyunClient
}

func (p *contactVerificationMessageActionTestProvider) Metadata(_ context.Context, _ fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *contactVerificationMessageActionTestProvider) Schema(_ context.Context, _ fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *contactVerificationMessageActionTestProvider) Configure(_ context.Context, _ fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ActionData = p.client
}

func (p *contactVerificationMessageActionTestProvider) Resources(_ context.Context) []func() fwresource.Resource {
	return nil
}

func (p *contactVerificationMessageActionTestProvider) DataSources(_ context.Context) []func() fwdatasource.DataSource {
	return nil
}

func (p *contactVerificationMessageActionTestProvider) Actions(_ context.Context) []func() fwaction.Action {
	return []func() fwaction.Action{mscsvc.NewContactVerificationMessageAction}
}

// newContactVerificationMessageActionServer returns a configured proto5
// server exposing the action. ConfigureProvider is what hands the client to
// the framework as the action's provider data, so it must run before any
// action RPC.
func newContactVerificationMessageActionServer(t *testing.T, client *client.AliyunClient) tfprotov5.ActionServer {
	t.Helper()
	server := providerserver.NewProtocol5(&contactVerificationMessageActionTestProvider{
		client: client,
	})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatalf("encoding the provider config: %s", err)
	}
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatalf("ConfigureProvider: %s", err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("ConfigureProvider: %s: %s", d.Summary, d.Detail)
		}
	}
	actionServer, ok := server.(tfprotov5.ActionServer)
	if !ok {
		t.Fatalf("the protocol server does not implement actions: %T", server)
	}
	return actionServer
}

// newContactVerificationMessageActionTestClient builds a real client whose
// MscOpenSubscription endpoint is the local test server.
func newContactVerificationMessageActionTestClient(t *testing.T, serverURL string) *client.AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building the credential: %s", err)
	}
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	endpoints.Store("mscopensubscription", endpoint)
	client, err := client.NewClient(&config.Config{
		SkipRegionValidation: true,
		RegionId:             "cn-hangzhou",
		Protocol:             "http",
		AccountType:          "Normal",
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	})
	if err != nil {
		t.Fatalf("building the local transport client: %s", err)
	}
	return client
}

func contactVerificationMessageTestConfig(t *testing.T, contactId string, channelType int64) *tfprotov5.DynamicValue {
	t.Helper()
	value := tftypes.NewValue(contactVerificationMessageActionTestConfigType, map[string]tftypes.Value{
		"contact_id": tftypes.NewValue(tftypes.String, contactId),
		"type":       tftypes.NewValue(tftypes.Number, channelType),
	})
	dv, err := tfprotov5.NewDynamicValue(contactVerificationMessageActionTestConfigType, value)
	if err != nil {
		t.Fatalf("encoding the action config: %s", err)
	}
	return &dv
}

func contactVerificationMessageTestHasError(diags []*tfprotov5.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == tfprotov5.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

func contactVerificationMessageTestDiagsText(diags []*tfprotov5.Diagnostic) string {
	parts := make([]string, 0, len(diags))
	for _, d := range diags {
		parts = append(parts, d.Summary+": "+d.Detail)
	}
	return strings.Join(parts, "\n")
}

// contactVerificationMessageTestRecorder captures every SendVerificationMessage
// request the local transport receives.
type contactVerificationMessageTestRecorder struct {
	mutex  sync.Mutex
	params []url.Values
}

func (r *contactVerificationMessageTestRecorder) record(form url.Values) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.params = append(r.params, form)
}

func (r *contactVerificationMessageTestRecorder) requests() []url.Values {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return append([]url.Values(nil), r.params...)
}

// newContactVerificationMessageActionTransport serves SendVerificationMessage
// from a local HTTP server. A non-zero failureStatus answers with that HTTP
// status; a non-empty failureCode additionally reports that error code in the
// body. Status 400 carries a non-retryable code, and status 500 exercises a
// generic server error: the send runs under NonIdempotentWritePolicy, so
// neither is retried and a failing invocation must not re-send.
func newContactVerificationMessageActionTransport(t *testing.T, recorder *contactVerificationMessageTestRecorder, failureStatus int, failureCode string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		recorder.record(r.Form)
		w.Header().Set("Content-Type", "application/json")
		if failureStatus != 0 {
			w.WriteHeader(failureStatus)
			if failureCode != "" {
				_ = json.NewEncoder(w).Encode(map[string]string{
					"Code": failureCode, "Message": "unit test failure", "RequestId": "unit-test",
				})
			}
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId": "unit-test-send",
		})
	}))
	t.Cleanup(server.Close)
	return server
}

// newContactVerificationMessageActionResponseTransport serves a fixed HTTP
// 200 JSON body, so 2xx bodies carrying business failure markers (Success
// false, or a non-zero Result such as the missing-contact -2) can exercise
// the response validation of the send paths.
func newContactVerificationMessageActionResponseTransport(t *testing.T, recorder *contactVerificationMessageTestRecorder, body map[string]interface{}) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		recorder.record(r.Form)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(server.Close)
	return server
}

// TestUnitMscSubContactVerificationMessageActionInvoke2xxBusinessFailure
// pins the business-failure contract of the send: SendVerificationMessage
// reports contact-level rejections inside an HTTP 200 body instead of an
// error code, so an invoke answered by such a body must surface an error
// diagnostic and must never re-send.
func TestUnitMscSubContactVerificationMessageActionInvoke2xxBusinessFailure(t *testing.T) {
	for name, body := range map[string]map[string]interface{}{
		"success false":              {"Success": false, "Code": "200", "RequestId": "unit-test"},
		"success false code success": {"Success": false, "Code": "success", "RequestId": "unit-test"},
		"non-zero result":            {"Success": true, "Code": "200", "Result": -2, "RequestId": "unit-test"},
	} {
		t.Run(name, func(t *testing.T) {
			recorder := &contactVerificationMessageTestRecorder{}
			server := newContactVerificationMessageActionResponseTransport(t, recorder, body)
			client := newContactVerificationMessageActionTestClient(t, server.URL)
			actionServer := newContactVerificationMessageActionServer(t, client)

			stream, err := actionServer.InvokeAction(context.Background(), &tfprotov5.InvokeActionRequest{
				ActionType: contactVerificationMessageActionTestType,
				Config:     contactVerificationMessageTestConfig(t, "contact-1", 1),
			})
			if err != nil {
				t.Fatalf("InvokeAction: %s", err)
			}

			var completed *tfprotov5.CompletedInvokeActionEventType
			for event := range stream.Events {
				if e, ok := event.Type.(tfprotov5.CompletedInvokeActionEventType); ok {
					completedSnapshot := e
					completed = &completedSnapshot
				}
			}
			if completed == nil {
				t.Fatal("the invoke produced no completed event")
			}
			if !contactVerificationMessageTestHasError(completed.Diagnostics) {
				t.Fatalf("a 2xx business failure reported no error: %s", contactVerificationMessageTestDiagsText(completed.Diagnostics))
			}
			if !strings.Contains(contactVerificationMessageTestDiagsText(completed.Diagnostics), "SendVerificationMessage") {
				t.Errorf("the error diagnostics do not mention SendVerificationMessage: %s", contactVerificationMessageTestDiagsText(completed.Diagnostics))
			}
			if len(recorder.requests()) != 1 {
				t.Fatalf("SendVerificationMessage sent %d requests, want exactly 1 (a business failure must not retry)", len(recorder.requests()))
			}
		})
	}
}

func TestUnitMscSubContactVerificationMessageActionValidateActionConfig(t *testing.T) {
	server := newContactVerificationMessageActionServer(t, &client.AliyunClient{RegionId: "cn-hangzhou"})

	resp, err := server.ValidateActionConfig(context.Background(), &tfprotov5.ValidateActionConfigRequest{
		ActionType: contactVerificationMessageActionTestType,
		Config:     contactVerificationMessageTestConfig(t, "contact-1", 2),
	})
	if err != nil {
		t.Fatalf("ValidateActionConfig: %s", err)
	}
	if contactVerificationMessageTestHasError(resp.Diagnostics) {
		t.Fatalf("valid config rejected: %s", contactVerificationMessageTestDiagsText(resp.Diagnostics))
	}

	resp, err = server.ValidateActionConfig(context.Background(), &tfprotov5.ValidateActionConfigRequest{
		ActionType: contactVerificationMessageActionTestType,
		Config:     contactVerificationMessageTestConfig(t, "contact-1", 3),
	})
	if err != nil {
		t.Fatalf("ValidateActionConfig (invalid type): %s", err)
	}
	if !contactVerificationMessageTestHasError(resp.Diagnostics) {
		t.Fatalf("type = 3 accepted, want an OneOf(1, 2) validation error")
	}
}

// TestUnitMscSubContactVerificationMessageActionInvoke drives InvokeAction
// through the provider protocol against a local MscOpenSubscription
// transport: the invoke must send exactly one SendVerificationMessage request
// with the configured parameters and finish with a completed event carrying
// no error diagnostics.
func TestUnitMscSubContactVerificationMessageActionInvoke(t *testing.T) {
	recorder := &contactVerificationMessageTestRecorder{}
	server := newContactVerificationMessageActionTransport(t, recorder, 0, "")
	client := newContactVerificationMessageActionTestClient(t, server.URL)
	actionServer := newContactVerificationMessageActionServer(t, client)

	stream, err := actionServer.InvokeAction(context.Background(), &tfprotov5.InvokeActionRequest{
		ActionType: contactVerificationMessageActionTestType,
		Config:     contactVerificationMessageTestConfig(t, "contact-1", 2),
	})
	if err != nil {
		t.Fatalf("InvokeAction: %s", err)
	}

	var progress []string
	var completed *tfprotov5.CompletedInvokeActionEventType
	for event := range stream.Events {
		switch e := event.Type.(type) {
		case tfprotov5.ProgressInvokeActionEventType:
			progress = append(progress, e.Message)
		case tfprotov5.CompletedInvokeActionEventType:
			completedSnapshot := e
			completed = &completedSnapshot
		}
	}
	if completed == nil {
		t.Fatal("the invoke produced no completed event")
	}
	if contactVerificationMessageTestHasError(completed.Diagnostics) {
		t.Fatalf("invoke failed: %s", contactVerificationMessageTestDiagsText(completed.Diagnostics))
	}
	if len(progress) < 1 || !strings.Contains(progress[0], "Sending the email verification message to contact contact-1") {
		t.Errorf("first progress event = %v, want the sending notice", progress)
	}
	if !anyProgressContains(progress, "RequestId unit-test-send") {
		t.Errorf("progress events %v do not report the request id", progress)
	}

	requests := recorder.requests()
	if len(requests) != 1 {
		t.Fatalf("SendVerificationMessage sent %d requests, want 1", len(requests))
	}
	form := requests[0]
	if form.Get("Action") != "SendVerificationMessage" {
		t.Errorf("Action = %q, want SendVerificationMessage", form.Get("Action"))
	}
	if form.Get("ContactId") != "contact-1" {
		t.Errorf("ContactId = %q, want contact-1", form.Get("ContactId"))
	}
	if form.Get("Type") != "2" {
		t.Errorf("Type = %q, want 2", form.Get("Type"))
	}
	if form.Get("Locale") != "en" {
		t.Errorf("Locale = %q, want en", form.Get("Locale"))
	}
}

func anyProgressContains(progress []string, substr string) bool {
	for _, message := range progress {
		if strings.Contains(message, substr) {
			return true
		}
	}
	return false
}

// TestUnitMscSubContactVerificationMessageActionInvokeError verifies the
// failure contract: a terminal 400 from SendVerificationMessage surfaces as
// an error diagnostic on the completed event and is never re-sent.
func TestUnitMscSubContactVerificationMessageActionInvokeError(t *testing.T) {
	recorder := &contactVerificationMessageTestRecorder{}
	server := newContactVerificationMessageActionTransport(t, recorder, http.StatusBadRequest, "InvalidParameter.MessageType")
	client := newContactVerificationMessageActionTestClient(t, server.URL)
	actionServer := newContactVerificationMessageActionServer(t, client)

	stream, err := actionServer.InvokeAction(context.Background(), &tfprotov5.InvokeActionRequest{
		ActionType: contactVerificationMessageActionTestType,
		Config:     contactVerificationMessageTestConfig(t, "contact-1", 1),
	})
	if err != nil {
		t.Fatalf("InvokeAction: %s", err)
	}

	var completed *tfprotov5.CompletedInvokeActionEventType
	for event := range stream.Events {
		if e, ok := event.Type.(tfprotov5.CompletedInvokeActionEventType); ok {
			completedSnapshot := e
			completed = &completedSnapshot
		}
	}
	if completed == nil {
		t.Fatal("the invoke produced no completed event")
	}
	if !contactVerificationMessageTestHasError(completed.Diagnostics) {
		t.Fatalf("a failed invoke reported no error: %s", contactVerificationMessageTestDiagsText(completed.Diagnostics))
	}
	if !strings.Contains(contactVerificationMessageTestDiagsText(completed.Diagnostics), "SendVerificationMessage") {
		t.Errorf("the error diagnostics do not mention SendVerificationMessage: %s", contactVerificationMessageTestDiagsText(completed.Diagnostics))
	}
	if len(recorder.requests()) != 1 {
		t.Fatalf("SendVerificationMessage sent %d requests, want exactly 1 (terminal error must not retry)", len(recorder.requests()))
	}
}

// TestUnitMscSubContactVerificationMessageActionInvoke5xxFailsOnce pins the
// retry contract of the send: a generic 5xx answer leaves the send in an
// unknown state and the send runs under NonIdempotentWritePolicy, so the
// invoke fails immediately without a second request that could deliver
// another message to the contact.
func TestUnitMscSubContactVerificationMessageActionInvoke5xxFailsOnce(t *testing.T) {
	recorder := &contactVerificationMessageTestRecorder{}
	server := newContactVerificationMessageActionTransport(t, recorder, http.StatusInternalServerError, "InternalError")
	client := newContactVerificationMessageActionTestClient(t, server.URL)
	actionServer := newContactVerificationMessageActionServer(t, client)

	stream, err := actionServer.InvokeAction(context.Background(), &tfprotov5.InvokeActionRequest{
		ActionType: contactVerificationMessageActionTestType,
		Config:     contactVerificationMessageTestConfig(t, "contact-1", 2),
	})
	if err != nil {
		t.Fatalf("InvokeAction: %s", err)
	}

	var completed *tfprotov5.CompletedInvokeActionEventType
	for event := range stream.Events {
		if e, ok := event.Type.(tfprotov5.CompletedInvokeActionEventType); ok {
			completedSnapshot := e
			completed = &completedSnapshot
		}
	}
	if completed == nil {
		t.Fatal("the invoke produced no completed event")
	}
	if !contactVerificationMessageTestHasError(completed.Diagnostics) {
		t.Fatalf("a 5xx invoke reported no error: %s", contactVerificationMessageTestDiagsText(completed.Diagnostics))
	}
	if len(recorder.requests()) != 1 {
		t.Fatalf("SendVerificationMessage sent %d requests, want exactly 1 (unknown 5xx outcome must not be retried)", len(recorder.requests()))
	}
}
