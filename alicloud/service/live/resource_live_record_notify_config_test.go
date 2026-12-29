package live_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/live"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The record notify configuration is a domain-level singleton. There is no
// list API for the configuration itself, and the test account cannot create an
// arbitrary owner-verified live domain, so the test reuses an existing online
// live domain of the account and manages only the configuration on it. The
// minimal and full-configuration creation paths live in one test function
// because two concurrent test processes would race for the same free domain.
func TestAccAliCloudLiveRecordNotifyConfig_basic0(t *testing.T) {
	resourceId := "alicloud_live_record_notify_config.default"
	// Resolving the domain calls the cloud API, so it must stay behind the same
	// TF_ACC gate that resource.Test applies.
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	// The step configurations are built before PreCheck runs, so the domain
	// name has to be resolved here rather than inside the PreCheck closure.
	domainName := liveRecordNotifyConfigPickDomain(t)
	const (
		authKey      = "abcdef1234567890"
		otherAuthKey = "zyxwvu0987654321"
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveRecordNotifyConfigDestroy,
		Steps: []resource.TestStep{
			{
				// Minimal configuration: only the required arguments. The two
				// optional booleans default to false and no key is created.
				Config: testAccLiveRecordNotifyConfigMinimalConfig(domainName, "http://example.com/record/notify"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "domain_name", domainName),
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify"),
					resource.TestCheckResourceAttr(resourceId, "need_status_notify", "false"),
					resource.TestCheckResourceAttr(resourceId, "on_demand_url", "*"),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "false"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccLiveRecordNotifyConfigConfig(domainName, "http://example.com/record/notify2",
					true, "http://example.com/record/on-demand2", true, authKey),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "domain_name", domainName),
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify2"),
					resource.TestCheckResourceAttr(resourceId, "need_status_notify", "true"),
					resource.TestCheckResourceAttr(resourceId, "on_demand_url", "http://example.com/record/on-demand2"),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key", authKey),
					resource.TestCheckResourceAttr(resourceId, "id", domainName),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// `*` restores the server default of on_demand_url; removing the
				// argument alone would keep the current value.
				Config: testAccLiveRecordNotifyConfigResetConfig(domainName, "http://example.com/record/notify2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "domain_name", domainName),
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify2"),
					resource.TestCheckResourceAttr(resourceId, "need_status_notify", "false"),
					resource.TestCheckResourceAttr(resourceId, "on_demand_url", "*"),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "false"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Enabling authentication without a stored or configured key is
				// rejected before any remote write.
				Config:      testAccLiveRecordNotifyConfigEnableAuthWithoutKeyConfig(domainName),
				ExpectError: regexp.MustCompile("required when enabling `notify_req_auth`"),
			},
			{
				// The key cannot be configured while authentication is disabled.
				Config:      testAccLiveRecordNotifyConfigInvalidAuthKeyConfig(domainName),
				ExpectError: regexp.MustCompile("can only be set when"),
			},
			{
				// The rejected updates leave the previous configuration in state.
				Config:   testAccLiveRecordNotifyConfigResetConfig(domainName, "http://example.com/record/notify2"),
				PlanOnly: true,
			},
			{
				// Remove the configuration so the full creation path below
				// starts from an empty state.
				Config: testAccLiveRecordNotifyConfigEmptyConfig(),
			},
			{
				// Full creation: every configurable attribute is set in the
				// creating configuration.
				Config: testAccLiveRecordNotifyConfigCompleteConfig(domainName, "http://example.com/record/notify3",
					"http://example.com/record/on-demand", authKey),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "domain_name", domainName),
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify3"),
					resource.TestCheckResourceAttr(resourceId, "need_status_notify", "true"),
					resource.TestCheckResourceAttr(resourceId, "on_demand_url", "http://example.com/record/on-demand"),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key", authKey),
					resource.TestCheckResourceAttr(resourceId, "id", domainName),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Authentication stays enabled while the key is omitted: the
				// stored key is reused and the update still succeeds.
				Config: testAccLiveRecordNotifyConfigConfig(domainName, "http://example.com/record/notify4",
					true, "http://example.com/record/on-demand", true, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify4"),
					resource.TestCheckResourceAttr(resourceId, "need_status_notify", "true"),
					resource.TestCheckResourceAttr(resourceId, "on_demand_url", "http://example.com/record/on-demand"),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key", authKey),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicit key rotates the stored authentication key.
				Config: testAccLiveRecordNotifyConfigConfig(domainName, "http://example.com/record/notify4",
					true, "http://example.com/record/on-demand", true, otherAuthKey),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify4"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key", otherAuthKey),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing every optional argument keeps the current values.
				Config: testAccLiveRecordNotifyConfigMinimalConfig(domainName, "http://example.com/record/notify4"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify4"),
					resource.TestCheckResourceAttr(resourceId, "need_status_notify", "true"),
					resource.TestCheckResourceAttr(resourceId, "on_demand_url", "http://example.com/record/on-demand"),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key", otherAuthKey),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Updating another attribute while the optional arguments stay
				// omitted keeps the stored values and the authentication key.
				Config: testAccLiveRecordNotifyConfigMinimalConfig(domainName, "http://example.com/record/notify5"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify5"),
					resource.TestCheckResourceAttr(resourceId, "need_status_notify", "true"),
					resource.TestCheckResourceAttr(resourceId, "on_demand_url", "http://example.com/record/on-demand"),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key", otherAuthKey),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicit on-demand URL replaces the retained value.
				Config: testAccLiveRecordNotifyConfigConfig(domainName, "http://example.com/record/notify5",
					true, "http://example.com/record/on-demand2", true, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", "http://example.com/record/notify5"),
					resource.TestCheckResourceAttr(resourceId, "on_demand_url", "http://example.com/record/on-demand2"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key", otherAuthKey),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Creating with authentication enabled and no key is rejected
				// before any remote write.
				Config:      testAccLiveRecordNotifyConfigInvalidCreateConfig(domainName, "http://example.com/record/notify5", "http://example.com/record/on-demand2", otherAuthKey),
				ExpectError: regexp.MustCompile("required when `notify_req_auth` is `true`"),
			},
			{
				// The rejected create leaves the existing resource unchanged.
				Config:   testAccLiveRecordNotifyConfigCompleteConfig(domainName, "http://example.com/record/notify5", "http://example.com/record/on-demand2", otherAuthKey),
				PlanOnly: true,
			},
		},
	})
}

// liveRecordNotifyConfigPickDomain returns an online live domain of the test
// account. The notify configuration can only be created on an existing domain,
// and a freshly added domain stays in configuring until its CNAME is verified.
func liveRecordNotifyConfigPickDomain(t *testing.T) string {
	// PreCheck runs before any Terraform command, so the shared provider has
	// not been configured yet and Meta() is nil. Configure it from the
	// environment once, then read the account's live domains.
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": "cn-hangzhou"})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for the pre-test domain lookup: %v", diagnostics)
		}
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	for page := 1; page <= 20; page++ {
		response, err := client.RpcPost("live", "2016-11-01", "DescribeLiveUserDomains", nil, map[string]interface{}{
			"PageNumber": page,
			"PageSize":   50,
		}, false)
		if err != nil {
			t.Fatalf("listing live domains of the test account (page %d): %v", page, err)
		}
		domains, ok := response["Domains"].(map[string]interface{})
		if !ok {
			t.Fatalf("unexpected DescribeLiveUserDomains response on page %d: missing Domains object", page)
		}
		list, ok := domains["PageData"].([]interface{})
		if !ok {
			t.Fatalf("unexpected DescribeLiveUserDomains response on page %d: missing PageData list", page)
		}
		if len(list) == 0 {
			break
		}
		for _, item := range list {
			domain, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if status, _ := domain["LiveDomainStatus"].(string); status != "online" {
				continue
			}
			name, _ := domain["DomainName"].(string)
			if name == "" {
				continue
			}
			free, err := liveRecordNotifyConfigDomainFree(client, name)
			if err != nil {
				t.Fatalf("checking the record notify configuration of domain %s: %v", name, err)
			}
			if free {
				return name
			}
		}
	}
	t.Fatalf("the test account has no online live domain without a record notify configuration; prepare one before running %s", t.Name())
	return ""
}

// liveRecordNotifyConfigDomainFree reports whether the domain has no record
// notify configuration yet, so the test never starts from ConfigAlreadyExists.
func liveRecordNotifyConfigDomainFree(client *tfclient.AliyunClient, domainName string) (bool, error) {
	_, err := client.RpcPost("live", "2016-11-01", "DescribeLiveRecordNotifyConfig", nil, map[string]interface{}{
		"DomainName": domainName,
	}, false)
	if err == nil {
		return false, nil
	}
	if errs.IsExpectedErrors(err, []string{"InvalidConfig.NotFound", "InvalidDomain.NotFound"}) {
		return true, nil
	}
	return false, err
}

func testAccLiveRecordNotifyConfigConfig(domainName, notifyUrl string, needStatusNotify bool, onDemandUrl string, notifyReqAuth bool, notifyAuthKey string) string {
	optional := ""
	if onDemandUrl != "" {
		optional += fmt.Sprintf("\n  on_demand_url = %q", onDemandUrl)
	}
	if notifyAuthKey != "" {
		optional += fmt.Sprintf("\n  notify_auth_key = %q", notifyAuthKey)
	}
	return fmt.Sprintf(`
resource "alicloud_live_record_notify_config" "default" {
  domain_name        = %q
  notify_url         = %q
  need_status_notify = %t
  notify_req_auth    = %t%s
}
`, domainName, notifyUrl, needStatusNotify, notifyReqAuth, optional)
}

func testAccLiveRecordNotifyConfigInvalidAuthKeyConfig(domainName string) string {
	return fmt.Sprintf(`
resource "alicloud_live_record_notify_config" "default" {
  domain_name     = %q
  notify_url      = "http://example.com/record/notify2"
  notify_req_auth = false
  notify_auth_key = "abcdef1234567890"
}
`, domainName)
}

func testAccLiveRecordNotifyConfigEnableAuthWithoutKeyConfig(domainName string) string {
	return fmt.Sprintf(`
resource "alicloud_live_record_notify_config" "default" {
  domain_name     = %q
  notify_url      = "http://example.com/record/notify2"
  notify_req_auth = true
}
`, domainName)
}

func testAccLiveRecordNotifyConfigEmptyConfig() string {
	return `
provider "alicloud" {
  region = "cn-hangzhou"
}
`
}

func testAccLiveRecordNotifyConfigMinimalConfig(domainName, notifyUrl string) string {
	return fmt.Sprintf(`
resource "alicloud_live_record_notify_config" "default" {
  domain_name = %q
  notify_url  = %q
}
`, domainName, notifyUrl)
}

func testAccLiveRecordNotifyConfigCompleteConfig(domainName, notifyUrl, onDemandUrl, notifyAuthKey string) string {
	return testAccLiveRecordNotifyConfigConfig(domainName, notifyUrl, true, onDemandUrl, true, notifyAuthKey)
}

func testAccLiveRecordNotifyConfigInvalidCreateConfig(domainName, notifyUrl, onDemandUrl, notifyAuthKey string) string {
	return testAccLiveRecordNotifyConfigCompleteConfig(domainName, notifyUrl, onDemandUrl, notifyAuthKey) + fmt.Sprintf(`
resource "alicloud_live_record_notify_config" "invalid" {
  domain_name     = %q
  notify_url      = "http://example.com/record/notify2"
  notify_req_auth = true
}
`, domainName)
}

func testAccLiveRecordNotifyConfigResetConfig(domainName, notifyUrl string) string {
	return fmt.Sprintf(`
resource "alicloud_live_record_notify_config" "default" {
  domain_name        = %q
  notify_url         = %q
  need_status_notify = false
  on_demand_url      = "*"
  notify_req_auth    = false
}
`, domainName, notifyUrl)
}

func testAccCheckLiveRecordNotifyConfigDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_live_record_notify_config" {
			continue
		}
		domainName := rs.Primary.Attributes["domain_name"]
		if domainName == "" {
			domainName = rs.Primary.ID
		}
		_, err := client.RpcPost("live", "2016-11-01", "DescribeLiveRecordNotifyConfig", nil,
			map[string]interface{}{"DomainName": domainName}, false)
		if err == nil {
			return fmt.Errorf("the record notify configuration of domain %s still exists", domainName)
		}
		if !errs.IsExpectedErrors(err, []string{"InvalidConfig.NotFound", "InvalidDomain.NotFound"}) {
			return fmt.Errorf("describing the record notify configuration of domain %s: %v", domainName, err)
		}
	}
	return nil
}

func liveRecordNotifyConfigUnitValue(objectType tftypes.Object, values map[string]tftypes.Value, unknownDefaults bool) tftypes.Value {
	for name, attributeType := range objectType.AttributeTypes {
		if _, ok := values[name]; !ok {
			if unknownDefaults {
				values[name] = tftypes.NewValue(attributeType, tftypes.UnknownValue)
			} else {
				values[name] = tftypes.NewValue(attributeType, nil)
			}
		}
	}
	return tftypes.NewValue(tftypes.Object{AttributeTypes: objectType.AttributeTypes}, values)
}

func TestUnitLiveRecordNotifyConfigAuthKeyPlanModifier(t *testing.T) {
	var schemaResponse fwresource.SchemaResponse
	live.NewLiveRecordNotifyConfigResource().Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResponse.Diagnostics)
	}
	attr, ok := schemaResponse.Schema.Attributes["notify_auth_key"].(fwschema.StringAttribute)
	if !ok || len(attr.PlanModifiers) != 1 {
		t.Fatalf("notify_auth_key must declare exactly one plan modifier")
	}
	modifier := attr.PlanModifiers[0]
	objectType, ok := schemaResponse.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected resource schema type")
	}

	strValue := func(value string) tftypes.Value { return tftypes.NewValue(tftypes.String, value) }
	nullString := tftypes.NewValue(tftypes.String, nil)
	unknownString := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	boolValue := func(value bool) tftypes.Value { return tftypes.NewValue(tftypes.Bool, value) }
	nullBool := tftypes.NewValue(tftypes.Bool, nil)
	unknownBool := tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)

	for _, tt := range []struct {
		name        string
		stateRaw    bool
		stateAuth   tftypes.Value
		stateKey    types.String
		configAuth  tftypes.Value
		configKey   tftypes.Value
		planValue   types.String
		configValue types.String
		want        types.String
	}{
		{
			name:        "omitted auth keeps stored key when enabled",
			stateRaw:    true,
			stateAuth:   boolValue(true),
			stateKey:    types.StringValue("abcdef1234567890"),
			configAuth:  nullBool,
			configKey:   nullString,
			planValue:   types.StringUnknown(),
			configValue: types.StringNull(),
			want:        types.StringValue("abcdef1234567890"),
		},
		{
			name:        "disabled auth clears planned key",
			stateRaw:    true,
			stateAuth:   boolValue(true),
			stateKey:    types.StringValue("abcdef1234567890"),
			configAuth:  boolValue(false),
			configKey:   nullString,
			planValue:   types.StringUnknown(),
			configValue: types.StringNull(),
			want:        types.StringNull(),
		},
		{
			name:        "omitted auth with stored disabled clears planned key",
			stateRaw:    true,
			stateAuth:   boolValue(false),
			stateKey:    types.StringValue("abcdef1234567890"),
			configAuth:  nullBool,
			configKey:   nullString,
			planValue:   types.StringUnknown(),
			configValue: types.StringNull(),
			want:        types.StringNull(),
		},
		{
			name:        "explicit enabled auth keeps stored key",
			stateRaw:    true,
			stateAuth:   boolValue(false),
			stateKey:    types.StringValue("abcdef1234567890"),
			configAuth:  boolValue(true),
			configKey:   nullString,
			planValue:   types.StringUnknown(),
			configValue: types.StringNull(),
			want:        types.StringValue("abcdef1234567890"),
		},
		{
			name:        "enabled auth without stored key keeps unknown",
			stateRaw:    true,
			stateAuth:   boolValue(false),
			stateKey:    types.StringNull(),
			configAuth:  boolValue(true),
			configKey:   nullString,
			planValue:   types.StringUnknown(),
			configValue: types.StringNull(),
			want:        types.StringUnknown(),
		},
		{
			name:        "unknown auth keeps key unknown",
			stateRaw:    true,
			stateAuth:   boolValue(true),
			stateKey:    types.StringValue("abcdef1234567890"),
			configAuth:  unknownBool,
			configKey:   nullString,
			planValue:   types.StringUnknown(),
			configValue: types.StringNull(),
			want:        types.StringUnknown(),
		},
		{
			name:        "create keeps key unknown",
			stateRaw:    false,
			stateAuth:   nullBool,
			stateKey:    types.StringNull(),
			configAuth:  nullBool,
			configKey:   nullString,
			planValue:   types.StringUnknown(),
			configValue: types.StringNull(),
			want:        types.StringUnknown(),
		},
		{
			name:        "configured key is planned as configured",
			stateRaw:    true,
			stateAuth:   boolValue(true),
			stateKey:    types.StringValue("abcdef1234567890"),
			configAuth:  boolValue(true),
			configKey:   strValue("zyxwvu0987654321"),
			planValue:   types.StringValue("zyxwvu0987654321"),
			configValue: types.StringValue("zyxwvu0987654321"),
			want:        types.StringValue("zyxwvu0987654321"),
		},
		{
			name:        "configured unknown key stays unknown",
			stateRaw:    true,
			stateAuth:   boolValue(true),
			stateKey:    types.StringValue("abcdef1234567890"),
			configAuth:  boolValue(true),
			configKey:   unknownString,
			planValue:   types.StringUnknown(),
			configValue: types.StringUnknown(),
			want:        types.StringUnknown(),
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			config := tfsdk.Config{Schema: schemaResponse.Schema, Raw: liveRecordNotifyConfigUnitValue(objectType, map[string]tftypes.Value{
				"notify_req_auth": tt.configAuth,
				"notify_auth_key": tt.configKey,
			}, false)}
			stateRaw := tftypes.NewValue(objectType, nil)
			stateKeyValue := tftypes.NewValue(tftypes.String, nil)
			if !tt.stateKey.IsNull() && !tt.stateKey.IsUnknown() {
				stateKeyValue = strValue(tt.stateKey.ValueString())
			}
			if tt.stateRaw {
				stateRaw = liveRecordNotifyConfigUnitValue(objectType, map[string]tftypes.Value{
					"domain_name":     strValue("example.com"),
					"notify_req_auth": tt.stateAuth,
					"notify_auth_key": stateKeyValue,
				}, false)
			}
			plan := tfsdk.Plan{Schema: schemaResponse.Schema, Raw: liveRecordNotifyConfigUnitValue(objectType, map[string]tftypes.Value{
				"notify_req_auth": unknownBool,
				"notify_auth_key": unknownString,
			}, true)}
			resp := planmodifier.StringResponse{PlanValue: tt.planValue}
			modifier.PlanModifyString(context.Background(), planmodifier.StringRequest{
				Config:      config,
				Plan:        plan,
				State:       tfsdk.State{Schema: schemaResponse.Schema, Raw: stateRaw},
				StateValue:  tt.stateKey,
				ConfigValue: tt.configValue,
				PlanValue:   tt.planValue,
			}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if !resp.PlanValue.Equal(tt.want) {
				t.Fatalf("planned key=%v, want %v", resp.PlanValue, tt.want)
			}
		})
	}
}

func liveRecordNotifyConfigUnitClient(t *testing.T, handler http.Handler) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("live", endpoint)
	return client
}

func TestUnitLiveRecordNotifyConfigUpdateReadNotFound(t *testing.T) {
	for _, errorCode := range []string{"InvalidConfig.NotFound", "InvalidDomain.NotFound"} {
		for _, changed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/changed=%t", errorCode, changed), func(t *testing.T) {
				var actions, requestErrors []string
				apiClient := liveRecordNotifyConfigUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						requestErrors = append(requestErrors, err.Error())
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					action := r.Form.Get("Action")
					actions = append(actions, action)
					w.Header().Set("Content-Type", "application/json")
					if action == "UpdateLiveRecordNotifyConfig" {
						fmt.Fprint(w, `{"RequestId":"update-request"}`)
						return
					}
					w.WriteHeader(http.StatusNotFound)
					fmt.Fprintf(w, `{"Code":%q,"Message":"configuration absent","RequestId":"describe-request"}`, errorCode)
				}))

				r := live.NewLiveRecordNotifyConfigResource()
				configurable, ok := r.(fwresource.ResourceWithConfigure)
				if !ok {
					t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
				}
				var configureResp fwresource.ConfigureResponse
				configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
				if configureResp.Diagnostics.HasError() {
					t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
				}
				var schemaResp fwresource.SchemaResponse
				r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
				if schemaResp.Diagnostics.HasError() {
					t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
				}
				objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
				if !ok {
					t.Fatalf("unexpected resource schema type %T", schemaResp.Schema.Type().TerraformType(context.Background()))
				}
				strValue := func(value string) tftypes.Value { return tftypes.NewValue(tftypes.String, value) }
				boolValue := func(value bool) tftypes.Value { return tftypes.NewValue(tftypes.Bool, value) }
				stateAttributes := map[string]tftypes.Value{
					"id":                 strValue("example.com"),
					"domain_name":        strValue("example.com"),
					"notify_url":         strValue("http://example.com/record/before"),
					"need_status_notify": boolValue(false),
					"on_demand_url":      strValue("*"),
					"notify_req_auth":    boolValue(false),
					"notify_auth_key":    tftypes.NewValue(tftypes.String, nil),
				}
				planAttributes := make(map[string]tftypes.Value, len(stateAttributes))
				for key, value := range stateAttributes {
					planAttributes[key] = value
				}
				if changed {
					planAttributes["notify_url"] = strValue("http://example.com/record/after")
				}
				stateValue := liveRecordNotifyConfigUnitValue(objectType, stateAttributes, false)
				planValue := liveRecordNotifyConfigUnitValue(objectType, planAttributes, false)
				req := fwresource.UpdateRequest{
					Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planValue},
					Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue},
					State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue},
				}
				resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}
				r.Update(context.Background(), req, resp)

				if len(requestErrors) > 0 {
					t.Fatalf("mock endpoint request errors: %v", requestErrors)
				}
				if !resp.Diagnostics.HasError() {
					t.Fatal("Update must report an error when read-back reports that the configuration is absent")
				}
				var messages []string
				for _, diagnostic := range resp.Diagnostics.Errors() {
					messages = append(messages, diagnostic.Summary()+" "+diagnostic.Detail())
				}
				message := strings.Join(messages, "\n")
				if !strings.Contains(message, "configuration no longer exists") || !strings.Contains(message, "terraform refresh") {
					t.Fatalf("Update diagnostics = %q, want actionable absent-configuration guidance", message)
				}
				if resp.State.Raw.IsNull() || !resp.State.Raw.Equal(stateValue) {
					t.Fatalf("Update state = %v, want the prior non-null state", resp.State.Raw)
				}
				var updateCalls, describeCalls int
				for _, action := range actions {
					switch action {
					case "UpdateLiveRecordNotifyConfig":
						updateCalls++
					case "DescribeLiveRecordNotifyConfig":
						describeCalls++
					}
				}
				wantUpdateCalls := 0
				if changed {
					wantUpdateCalls = 1
				}
				if updateCalls != wantUpdateCalls || describeCalls != 1 {
					t.Fatalf("update calls=%d, describe calls=%d; want update=%d and describe=1", updateCalls, describeCalls, wantUpdateCalls)
				}
			})
		}
	}
}

func liveRecordNotifyConfigUnitResource(t *testing.T, handler http.Handler) (fwresource.Resource, fwresource.SchemaResponse, tftypes.Object) {
	t.Helper()
	r := live.NewLiveRecordNotifyConfigResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: liveRecordNotifyConfigUnitClient(t, handler)}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected resource schema type %T", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp, objectType
}

func liveRecordNotifyConfigUnitBaseAttributes() map[string]tftypes.Value {
	return map[string]tftypes.Value{
		"id":                 tftypes.NewValue(tftypes.String, "example.com"),
		"domain_name":        tftypes.NewValue(tftypes.String, "example.com"),
		"notify_url":         tftypes.NewValue(tftypes.String, "http://example.com/record/before"),
		"need_status_notify": tftypes.NewValue(tftypes.Bool, false),
		"on_demand_url":      tftypes.NewValue(tftypes.String, "*"),
		"notify_req_auth":    tftypes.NewValue(tftypes.Bool, false),
		"notify_auth_key":    tftypes.NewValue(tftypes.String, nil),
	}
}

func liveRecordNotifyConfigUnitClone(attributes map[string]tftypes.Value) map[string]tftypes.Value {
	clone := make(map[string]tftypes.Value, len(attributes))
	for name, value := range attributes {
		clone[name] = value
	}
	return clone
}

func liveRecordNotifyConfigUnitDescribeResponse(w http.ResponseWriter, notifyUrl string, needStatus, auth bool, onDemand, key string) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"RequestId":"describe-request","LiveRecordNotifyConfig":{"NotifyUrl":%q,"NeedStatusNotify":%t,"OnDemandUrl":%q,"NotifyReqAuth":%t,"NotifyAuthKey":%q}}`, notifyUrl, needStatus, onDemand, auth, key)
}

func TestUnitLiveRecordNotifyConfigExplicitUnknown(t *testing.T) {
	optionalValues := []struct {
		name  string
		value tftypes.Value
	}{
		{name: "need_status_notify", value: tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)},
		{name: "on_demand_url", value: tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		{name: "notify_req_auth", value: tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue)},
		{name: "notify_auth_key", value: tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
	}
	for _, operation := range []string{"create", "update"} {
		for _, optional := range optionalValues {
			t.Run(operation+"/"+optional.name, func(t *testing.T) {
				var mu sync.Mutex
				var actions []string
				r, schemaResp, objectType := liveRecordNotifyConfigUnitResource(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					if err := req.ParseForm(); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					action := req.Form.Get("Action")
					mu.Lock()
					actions = append(actions, action)
					mu.Unlock()
					if action == "DescribeLiveRecordNotifyConfig" {
						liveRecordNotifyConfigUnitDescribeResponse(w, "http://example.com/record/before", false, false, "*", "")
						return
					}
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `{"RequestId":"write-request"}`)
				}))

				base := liveRecordNotifyConfigUnitBaseAttributes()
				configAttributes := liveRecordNotifyConfigUnitClone(base)
				planAttributes := liveRecordNotifyConfigUnitClone(base)
				configAttributes["id"] = tftypes.NewValue(tftypes.String, nil)
				configAttributes[optional.name] = optional.value
				planAttributes[optional.name] = optional.value
				configValue := liveRecordNotifyConfigUnitValue(objectType, configAttributes, false)
				planValue := liveRecordNotifyConfigUnitValue(objectType, planAttributes, false)
				stateValue := liveRecordNotifyConfigUnitValue(objectType, base, false)
				config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue}

				if operation == "create" {
					planAttributes["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
					planValue = liveRecordNotifyConfigUnitValue(objectType, planAttributes, false)
					req := fwresource.CreateRequest{
						Config: config,
						Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue},
					}
					resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
					r.Create(context.Background(), req, resp)
					if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "`"+optional.name+"`") {
						t.Fatalf("Create diagnostics = %v, want explicit unknown %s rejection", resp.Diagnostics, optional.name)
					}
				} else {
					req := fwresource.UpdateRequest{
						Config: config,
						Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue},
						State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue},
					}
					resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}
					r.Update(context.Background(), req, resp)
					if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "`"+optional.name+"`") {
						t.Fatalf("Update diagnostics = %v, want explicit unknown %s rejection", resp.Diagnostics, optional.name)
					}
					if resp.State.Raw.IsNull() || !resp.State.Raw.Equal(stateValue) {
						t.Fatalf("Update state = %v, want unchanged prior state", resp.State.Raw)
					}
				}
				mu.Lock()
				defer mu.Unlock()
				if len(actions) != 0 {
					t.Fatalf("API actions = %v, want no request for explicit unknown %s", actions, optional.name)
				}
			})
		}
	}
}

func TestUnitLiveRecordNotifyConfigNullOptionalConfiguration(t *testing.T) {
	optionalNames := []string{"need_status_notify", "on_demand_url", "notify_req_auth", "notify_auth_key"}
	for _, operation := range []string{"create", "update"} {
		for _, optionalName := range optionalNames {
			t.Run(operation+"/"+optionalName, func(t *testing.T) {
				var mu sync.Mutex
				var actions, requestErrors []string
				r, schemaResp, objectType := liveRecordNotifyConfigUnitResource(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					if err := req.ParseForm(); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					action := req.Form.Get("Action")
					mu.Lock()
					actions = append(actions, action)
					mu.Unlock()
					if action == "DescribeLiveRecordNotifyConfig" {
						if operation == "update" {
							liveRecordNotifyConfigUnitDescribeResponse(w, "http://example.com/record/after", true, true, "http://example.com/record/on-demand", "abcdef1234567890")
						} else {
							liveRecordNotifyConfigUnitDescribeResponse(w, "http://example.com/record/before", false, false, "*", "")
						}
						return
					}

					wantNeedStatus, wantAuth, wantKey := "false", "false", ""
					wantOnDemand, onDemandPresent := "*", true
					if operation == "update" {
						wantNeedStatus, wantAuth, wantKey = "true", "true", "abcdef1234567890"
						wantOnDemand = "http://example.com/record/on-demand"
					} else if optionalName == "on_demand_url" {
						onDemandPresent = false
					}
					if got := req.Form.Get("NeedStatusNotify"); got != wantNeedStatus {
						requestErrors = append(requestErrors, fmt.Sprintf("NeedStatusNotify=%q, want %q", got, wantNeedStatus))
					}
					if got := req.Form.Get("NotifyReqAuth"); got != wantAuth {
						requestErrors = append(requestErrors, fmt.Sprintf("NotifyReqAuth=%q, want %q", got, wantAuth))
					}
					if got := req.Form.Get("NotifyAuthKey"); got != wantKey {
						requestErrors = append(requestErrors, fmt.Sprintf("NotifyAuthKey=%q, want %q", got, wantKey))
					}
					values, present := req.Form["OnDemandUrl"]
					if present != onDemandPresent || (present && (len(values) != 1 || values[0] != wantOnDemand)) {
						requestErrors = append(requestErrors, fmt.Sprintf("OnDemandUrl=%v (present=%t), want %q (present=%t)", values, present, wantOnDemand, onDemandPresent))
					}
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `{"RequestId":"write-request"}`)
				}))

				stateAttributes := liveRecordNotifyConfigUnitBaseAttributes()
				planAttributes := liveRecordNotifyConfigUnitClone(stateAttributes)
				configAttributes := liveRecordNotifyConfigUnitClone(stateAttributes)
				configAttributes["id"] = tftypes.NewValue(tftypes.String, nil)
				configAttributes[optionalName] = tftypes.NewValue(configAttributes[optionalName].Type(), nil)
				if operation == "create" {
					planAttributes["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
					planAttributes[optionalName] = tftypes.NewValue(planAttributes[optionalName].Type(), tftypes.UnknownValue)
				} else {
					stateAttributes["notify_url"] = tftypes.NewValue(tftypes.String, "http://example.com/record/before")
					stateAttributes["need_status_notify"] = tftypes.NewValue(tftypes.Bool, true)
					stateAttributes["on_demand_url"] = tftypes.NewValue(tftypes.String, "http://example.com/record/on-demand")
					stateAttributes["notify_req_auth"] = tftypes.NewValue(tftypes.Bool, true)
					stateAttributes["notify_auth_key"] = tftypes.NewValue(tftypes.String, "abcdef1234567890")
					planAttributes = liveRecordNotifyConfigUnitClone(stateAttributes)
					configAttributes = liveRecordNotifyConfigUnitClone(stateAttributes)
					configAttributes["id"] = tftypes.NewValue(tftypes.String, nil)
					configAttributes["notify_url"] = tftypes.NewValue(tftypes.String, "http://example.com/record/after")
					planAttributes["notify_url"] = configAttributes["notify_url"]
					configAttributes[optionalName] = tftypes.NewValue(configAttributes[optionalName].Type(), nil)
				}
				configValue := liveRecordNotifyConfigUnitValue(objectType, configAttributes, false)
				planValue := liveRecordNotifyConfigUnitValue(objectType, planAttributes, false)
				stateValue := liveRecordNotifyConfigUnitValue(objectType, stateAttributes, false)

				if operation == "create" {
					req := fwresource.CreateRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue}, Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue}}
					resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
					r.Create(context.Background(), req, resp)
					if resp.Diagnostics.HasError() {
						t.Fatalf("Create rejected null %s: %v", optionalName, resp.Diagnostics)
					}
				} else {
					req := fwresource.UpdateRequest{
						Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue},
						Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue},
						State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue},
					}
					resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateValue}}
					r.Update(context.Background(), req, resp)
					if resp.Diagnostics.HasError() {
						t.Fatalf("Update rejected null %s: %v", optionalName, resp.Diagnostics)
					}
				}
				if len(requestErrors) > 0 {
					t.Fatalf("write request errors: %v", requestErrors)
				}
				mu.Lock()
				defer mu.Unlock()
				if len(actions) != 2 || actions[1] != "DescribeLiveRecordNotifyConfig" {
					t.Fatalf("API actions = %v, want one write followed by one Describe", actions)
				}
				wantWrite := "AddLiveRecordNotifyConfig"
				if operation == "update" {
					wantWrite = "UpdateLiveRecordNotifyConfig"
				}
				if actions[0] != wantWrite {
					t.Fatalf("write action = %s, want %s", actions[0], wantWrite)
				}
			})
		}
	}
}

func TestUnitLiveRecordNotifyConfigCreateTimeoutIncludesReconciliation(t *testing.T) {
	var mu sync.Mutex
	var actions []string
	r, schemaResp, objectType := liveRecordNotifyConfigUnitResource(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		action := req.Form.Get("Action")
		mu.Lock()
		actions = append(actions, action)
		mu.Unlock()
		if action == "AddLiveRecordNotifyConfig" {
			time.Sleep(100 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"RequestId":"delayed-add"}`)
			return
		}
		liveRecordNotifyConfigUnitDescribeResponse(w, "http://example.com/record/before", false, false, "*", "")
	}))

	planAttributes := liveRecordNotifyConfigUnitBaseAttributes()
	planAttributes["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	configAttributes := liveRecordNotifyConfigUnitClone(planAttributes)
	configAttributes["id"] = tftypes.NewValue(tftypes.String, nil)
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("unexpected timeouts type %T", objectType.AttributeTypes["timeouts"])
	}
	timeoutValue := liveRecordNotifyConfigUnitValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, "20ms"),
	}, false)
	planAttributes["timeouts"] = timeoutValue
	configAttributes["timeouts"] = timeoutValue
	planValue := liveRecordNotifyConfigUnitValue(objectType, planAttributes, false)
	configValue := liveRecordNotifyConfigUnitValue(objectType, configAttributes, false)
	req := fwresource.CreateRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configValue},
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planValue},
	}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(context.Background(), req, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must retain the Add timeout error instead of starting a fresh reconciliation budget")
	}
	var messages []string
	for _, diagnostic := range resp.Diagnostics.Errors() {
		messages = append(messages, diagnostic.Summary()+" "+diagnostic.Detail())
	}
	if message := strings.Join(messages, "\n"); !strings.Contains(message, "context deadline exceeded") {
		t.Fatalf("Create diagnostics = %q, want the original operation deadline", message)
	}
	for _, attribute := range []string{"id", "domain_name"} {
		var value string
		diagnostics := resp.State.GetAttribute(context.Background(), path.Root(attribute), &value)
		if diagnostics.HasError() {
			t.Fatalf("reading persisted %s: %v", attribute, diagnostics)
		}
		if value != "example.com" {
			t.Fatalf("persisted %s = %q, want example.com", attribute, value)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(actions) != 1 || actions[0] != "AddLiveRecordNotifyConfig" {
		t.Fatalf("API actions = %v, want only Add after the operation deadline is exhausted", actions)
	}
}

func TestUnitLiveRecordNotifyConfigCreateFailureClassification(t *testing.T) {
	for _, tt := range []struct {
		name         string
		addStatus    int
		addBody      string
		cancelBefore bool
		wantActions  []string
		wantSuccess  bool
		wantIdentity bool
	}{
		{
			name:         "request not sent",
			cancelBefore: true,
			wantActions:  nil,
		},
		{
			name:        "undecodable rejected response",
			addStatus:   http.StatusBadRequest,
			addBody:     `<html>rejected</html>`,
			wantActions: []string{"AddLiveRecordNotifyConfig"},
		},
		{
			name:        "terminal business rejection",
			addStatus:   http.StatusBadRequest,
			addBody:     `{"Code":"InvalidNotifyUrl.Malformed","Message":"invalid URL","RequestId":"rejected-add"}`,
			wantActions: []string{"AddLiveRecordNotifyConfig"},
		},
		{
			name:         "unreadable successful response remains recoverable",
			addStatus:    http.StatusOK,
			addBody:      `<html>response lost</html>`,
			wantActions:  []string{"AddLiveRecordNotifyConfig", "DescribeLiveRecordNotifyConfig"},
			wantSuccess:  true,
			wantIdentity: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			var actions []string
			r, schemaResp, objectType := liveRecordNotifyConfigUnitResource(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if err := req.ParseForm(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				action := req.Form.Get("Action")
				mu.Lock()
				actions = append(actions, action)
				mu.Unlock()
				if action == "DescribeLiveRecordNotifyConfig" {
					liveRecordNotifyConfigUnitDescribeResponse(w, "http://example.com/record/before", false, false, "*", "")
					return
				}
				w.WriteHeader(tt.addStatus)
				fmt.Fprint(w, tt.addBody)
			}))

			planAttributes := liveRecordNotifyConfigUnitBaseAttributes()
			planAttributes["id"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
			configAttributes := liveRecordNotifyConfigUnitClone(planAttributes)
			configAttributes["id"] = tftypes.NewValue(tftypes.String, nil)
			req := fwresource.CreateRequest{
				Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: liveRecordNotifyConfigUnitValue(objectType, configAttributes, false)},
				Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: liveRecordNotifyConfigUnitValue(objectType, planAttributes, false)},
			}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancelBefore {
				cancel()
			}
			r.Create(ctx, req, resp)

			if got := !resp.Diagnostics.HasError(); got != tt.wantSuccess {
				t.Fatalf("Create success = %t, want %t; diagnostics = %v", got, tt.wantSuccess, resp.Diagnostics)
			}
			if !tt.wantIdentity && !resp.State.Raw.IsNull() {
				t.Fatalf("Create state = %v, want no identity for a definite failure", resp.State.Raw)
			}
			if tt.wantIdentity {
				for _, attribute := range []string{"id", "domain_name"} {
					var value string
					diagnostics := resp.State.GetAttribute(context.Background(), path.Root(attribute), &value)
					if diagnostics.HasError() || value != "example.com" {
						t.Fatalf("persisted %s = %q, diagnostics = %v; want example.com", attribute, value, diagnostics)
					}
				}
			}
			mu.Lock()
			defer mu.Unlock()
			if strings.Join(actions, ",") != strings.Join(tt.wantActions, ",") {
				t.Fatalf("API actions = %v, want %v", actions, tt.wantActions)
			}
		})
	}
}
