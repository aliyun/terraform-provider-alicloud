package alidns

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// TestUnitAlicloudAlidnsGtmInstanceSmsNotificationCountRequest locks the
// CreateInstance Parameter assembly for sms_notification_count: an unset
// field must omit the SmsNotificationCount entry (international-site orders
// reject it with InvalidParameter), while an explicit 0 and a configured
// value must keep sending it. The create is driven through the public
// Diff/Apply entries so the raw configuration reaches Create the same way
// Terraform Core hands it over at apply time.
func TestUnitAlicloudAlidnsGtmInstanceSmsNotificationCountRequest(t *testing.T) {
	cases := []struct {
		name        string
		sms         *int64
		accountType string
		wantPresent bool
		wantValue   string
	}{
		{
			name:        "unset is omitted from the order parameters",
			accountType: "Domestic",
			wantPresent: false,
		},
		{
			name:        "unset is omitted for an international account",
			accountType: "International",
			wantPresent: false,
		},
		{
			name:        "explicit 0 is sent as a configured value",
			sms:         int64Ptr(0),
			accountType: "Domestic",
			wantPresent: true,
			wantValue:   "0",
		},
		{
			name:        "configured value is sent",
			sms:         int64Ptr(1000),
			accountType: "Domestic",
			wantPresent: true,
			wantValue:   "1000",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, capturedCreate := gtmInstanceUnitTestClient(t, c.accountType)

			r := resourceAlicloudAlidnsGtmInstance()
			raw, config := gtmInstanceUnitTestRawConfig(r, c.sms)
			diff, err := r.Diff(context.Background(), nil, config, nil)
			if err != nil {
				t.Fatalf("create plan through the public resource entry failed: %s", err)
			}
			if diff == nil {
				t.Fatal("expected a create diff")
			}
			diff.RawConfig = raw
			state, diags := r.Apply(context.Background(), nil, diff, client)
			if diags.HasError() {
				t.Fatalf("create apply through the fixture failed: %+v", diags)
			}
			if state == nil || state.ID != "gtm-unit-fixture" {
				t.Fatalf("create did not consume the fixture instance id, got %+v", state)
			}

			params := capturedCreate()
			if params == nil {
				t.Fatal("the fixture did not capture a CreateInstance request")
			}
			// The fixed entries prove the capture is a well-formed order request
			// rather than an unrelated call.
			if got := params.Get("Parameter.1.Code"); got != "PackageEdition" {
				t.Fatalf("captured CreateInstance is not a well-formed order request: Parameter.1.Code=%q", got)
			}
			if got := params.Get("Parameter.2.Code"); got != "HealthcheckTaskCount" {
				t.Fatalf("captured CreateInstance is not a well-formed order request: Parameter.2.Code=%q", got)
			}
			if c.accountType == "International" && params.Get("ProductType") != "dns_gtm_public_intl" {
				t.Fatalf("international account must order dns_gtm_public_intl, got %q", params.Get("ProductType"))
			}

			value, present := gtmSmsNotificationCountEntry(params)
			if present != c.wantPresent {
				t.Fatalf("SmsNotificationCount entry present=%v, want %v (captured form: %s)", present, c.wantPresent, gtmFormValues(params))
			}
			if present && value != c.wantValue {
				t.Fatalf("SmsNotificationCount entry value=%q, want %q", value, c.wantValue)
			}
		})
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}

// gtmInstanceUnitTestRawConfig builds the create-shape raw configuration
// (a cty object with every schema attribute present, unset ones null) and
// its shimmed ResourceConfig; sms nil leaves sms_notification_count unset.
func gtmInstanceUnitTestRawConfig(r *schema.Resource, sms *int64) (cty.Value, *sdktf.ResourceConfig) {
	block := r.CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["instance_name"] = cty.StringVal("tf-unit-gtm")
	attrs["payment_type"] = cty.StringVal("Subscription")
	attrs["period"] = cty.NumberIntVal(1)
	attrs["package_edition"] = cty.StringVal("standard")
	attrs["health_check_task_count"] = cty.NumberIntVal(100)
	if sms != nil {
		attrs["sms_notification_count"] = cty.NumberIntVal(*sms)
	}
	raw := cty.ObjectVal(attrs)
	return raw, sdktf.NewResourceConfigShimmed(raw, block)
}

// gtmSmsNotificationCountEntry walks the flattened repeatList Parameter
// entries of a captured CreateInstance request and returns the value of the
// SmsNotificationCount entry and whether it is present.
func gtmSmsNotificationCountEntry(params url.Values) (string, bool) {
	for i := 1; ; i++ {
		code := params.Get(fmt.Sprintf("Parameter.%d.Code", i))
		if code == "" {
			return "", false
		}
		if code == "SmsNotificationCount" {
			return params.Get(fmt.Sprintf("Parameter.%d.Value", i)), true
		}
	}
}

func gtmFormValues(params url.Values) string {
	parts := make([]string, 0, len(params))
	for key, values := range params {
		parts = append(parts, fmt.Sprintf("%s=%q", key, strings.Join(values, ",")))
	}
	return strings.Join(parts, " ")
}

// gtmInstanceUnitTestClient serves the BssOpenApi CreateInstance and Alidns
// DescribeDnsGtmInstance calls of the create path from a private HTTP
// endpoint, and returns the form values of the first captured CreateInstance
// request. accountType is injected into the client config so the
// international-account branch runs without any identity probe.
func gtmInstanceUnitTestClient(t *testing.T, accountType string) (*client.AliyunClient, func() url.Values) {
	t.Helper()

	var (
		mu       sync.Mutex
		captured url.Values
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		params, err := url.ParseQuery(r.URL.RawQuery + "&" + string(body))
		if err != nil {
			t.Errorf("parse request form: %s", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch params.Get("Action") {
		case "CreateInstance":
			mu.Lock()
			if captured == nil {
				captured = params
			}
			mu.Unlock()
			_, _ = w.Write([]byte(`{"Data":{"InstanceId":"gtm-unit-fixture"}}`))
		case "DescribeDnsGtmInstance":
			_, _ = w.Write([]byte(`{"RequestId":"fixture"}`))
		default:
			_, _ = w.Write([]byte(`{}`))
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
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		AccountId: "1234567890123456",
		RegionId:  "cn-hangzhou", AccountType: accountType, Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("bssopenapi", endpoint)
	endpoints.Store("alidns", endpoint)

	payload := func() url.Values {
		mu.Lock()
		defer mu.Unlock()
		return captured
	}
	return client, payload
}
