package mscopensubscription_test

import (
	"context"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	mscsvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/mscopensubscription"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudMscSubContactVerificationMessageeDataSource(t *testing.T) {
	resourceId := "data.alicloud_msc_sub_contact_verification_message.default"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckAlicloudMscSubContactVerificationMessageDataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "status", "Success"),
				),
			},
		},
	})
}

const testAccCheckAlicloudMscSubContactVerificationMessageDataSource = `
resource "alicloud_msc_sub_contact" "default" {
  contact_name = "tftest"
  position     = "Other"
  email        = "123@163.com"
  mobile       = "12345257908"
}

data "alicloud_msc_sub_contact_verification_message" "default" {
  contact_id = alicloud_msc_sub_contact.default.id
  type       = 1
}
`

// TestUnitMscSubContactVerificationMessageDataSourceDeprecated pins the
// deprecation contract of the legacy data source: ValidateDataSourceConfig is
// the RPC the real Terraform CLI issues during plan, before any read runs, so
// a plan against the data source must surface the DeprecationMessage as a
// warning diagnostic. The test needs no credentials and never calls the API:
// it only exercises schema validation on the protocol server.
func TestUnitMscSubContactVerificationMessageDataSourceDeprecated(t *testing.T) {
	provider := &schema.Provider{DataSourcesMap: map[string]*schema.Resource{
		"alicloud_msc_sub_contact_verification_message": mscsvc.DataSourceContactVerificationMessage(),
	}}
	server := provider.GRPCProvider()

	// The SDKv2 implied type of a data source always carries the implicit
	// "id" attribute next to the declared ones, so the config object must
	// declare all four attributes or the value decoding rejects it.
	dsType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"contact_id": tftypes.String,
		"type":       tftypes.Number,
		"status":     tftypes.String,
		"id":         tftypes.String,
	}}
	config, err := tfprotov5.NewDynamicValue(dsType, tftypes.NewValue(dsType, map[string]tftypes.Value{
		"contact_id": tftypes.NewValue(tftypes.String, "contact-1"),
		"type":       tftypes.NewValue(tftypes.Number, int64(2)),
		"status":     tftypes.NewValue(tftypes.String, nil),
		"id":         tftypes.NewValue(tftypes.String, nil),
	}))
	if err != nil {
		t.Fatalf("encoding the data source config: %s", err)
	}

	resp, err := server.ValidateDataSourceConfig(context.Background(), &tfprotov5.ValidateDataSourceConfigRequest{
		TypeName: "alicloud_msc_sub_contact_verification_message",
		Config:   &config,
	})
	if err != nil {
		t.Fatalf("ValidateDataSourceConfig: %s", err)
	}

	var warning *tfprotov5.Diagnostic
	for i, d := range resp.Diagnostics {
		if d.Severity != tfprotov5.DiagnosticSeverityWarning {
			t.Errorf("diagnostic %d is %s: %s: %s", i, d.Severity, d.Summary, d.Detail)
			continue
		}
		if d.Summary == "Deprecated Resource" {
			warning = d
		}
	}
	if warning == nil {
		t.Fatalf("no deprecation warning in %s", diagnosticsText(resp.Diagnostics))
	}
	for _, substr := range []string{"v2.9.0", "alicloud_msc_sub_contact_verification_message", "alicloud_msc_sub_contacts"} {
		if !strings.Contains(warning.Detail, substr) {
			t.Errorf("the deprecation warning does not mention %q: %s", substr, warning.Detail)
		}
	}
}

// TestUnitMscSubContactVerificationMessageDataSourceRead2xxBusinessFailure
// pins the business-failure contract of the deprecated data source read:
// SendVerificationMessage reports contact-level rejections inside an HTTP
// 200 body instead of an error code, so a read answered by such a body must
// fail (status Failed) instead of reporting a sent message, and must never
// re-send. A body whose markers report success (Result 0) still reads as
// Success.
func TestUnitMscSubContactVerificationMessageDataSourceRead2xxBusinessFailure(t *testing.T) {
	for name, tc := range map[string]struct {
		body        map[string]interface{}
		expectError bool
	}{
		"success false":              {body: map[string]interface{}{"Success": false, "Code": "200", "RequestId": "unit-test"}, expectError: true},
		"success false code success": {body: map[string]interface{}{"Success": false, "Code": "success", "RequestId": "unit-test"}, expectError: true},
		"non-zero result":            {body: map[string]interface{}{"Success": true, "Code": "200", "Result": -2, "RequestId": "unit-test"}, expectError: true},
		"zero result":                {body: map[string]interface{}{"Success": true, "Code": "200", "Result": 0, "RequestId": "unit-test"}},
	} {
		t.Run(name, func(t *testing.T) {
			recorder := &contactVerificationMessageTestRecorder{}
			server := newContactVerificationMessageActionResponseTransport(t, recorder, tc.body)
			client := newContactVerificationMessageActionTestClient(t, server.URL)

			dataSource := mscsvc.DataSourceContactVerificationMessage()
			d := schema.TestResourceDataRaw(t, dataSource.Schema, map[string]interface{}{
				"contact_id": "contact-1",
				"type":       2,
			})
			err := dataSource.Read(d, client)

			if tc.expectError {
				if err == nil {
					t.Fatalf("the 2xx business failure body did not fail the read (status %q)", d.Get("status"))
				}
				if !strings.Contains(err.Error(), "SendVerificationMessage") {
					t.Errorf("the read error does not mention SendVerificationMessage: %s", err)
				}
				if got := d.Get("status"); got != "Failed" {
					t.Errorf("status = %v, want Failed", got)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected read error: %s", err)
				}
				if got := d.Get("status"); got != "Success" {
					t.Errorf("status = %v, want Success", got)
				}
				if d.Id() != "SendMscSubContactVerificationMessage" {
					t.Errorf("id = %q, want SendMscSubContactVerificationMessage", d.Id())
				}
			}
			if len(recorder.requests()) != 1 {
				t.Fatalf("SendVerificationMessage sent %d requests, want exactly 1 (a business failure must not retry)", len(recorder.requests()))
			}
		})
	}
}

func diagnosticsText(diags []*tfprotov5.Diagnostic) string {
	parts := make([]string, 0, len(diags))
	for _, d := range diags {
		parts = append(parts, d.Summary+": "+d.Detail)
	}
	return strings.Join(parts, "\n")
}
