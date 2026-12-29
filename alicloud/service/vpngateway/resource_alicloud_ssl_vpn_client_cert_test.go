package vpngateway_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	credential "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpngateway"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_ssl_vpn_client_cert", &resource.Sweeper{
		Name: "alicloud_ssl_vpn_client_cert",
		F:    testSweepSslVpnClientCerts,
	})
}

func testSweepSslVpnClientCerts(region string) error {
	rawClient, err := vpngatewayTestClientForRegion(region)
	if err != nil {
		return errs.WrapError(err)
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	var certs []vpc.SslVpnClientCertKey
	request := vpc.CreateDescribeSslVpnClientCertsRequest()
	request.RegionId = client.RegionId
	request.PageSize = requests.NewInteger(helper.PageSizeLarge)
	request.PageNumber = requests.NewInteger(1)
	for {
		raw, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.DescribeSslVpnClientCerts(request)
		})
		if err != nil {
			log.Printf("[ERROR] %s", errs.WrapError(err))
			return errs.WrapError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		response, _ := raw.(*vpc.DescribeSslVpnClientCertsResponse)
		if len(response.SslVpnClientCertKeys.SslVpnClientCertKey) < 1 {
			break
		}
		certs = append(certs, response.SslVpnClientCertKeys.SslVpnClientCertKey...)

		if len(response.SslVpnClientCertKeys.SslVpnClientCertKey) < helper.PageSizeLarge {
			break
		}

		if page, err := helper.GetNextpageNumber(request.PageNumber); err != nil {
			log.Printf("[ERROR] %s", errs.WrapError(err))
		} else {
			request.PageNumber = page
		}
	}

	sweeped := false
	for _, v := range certs {
		name := v.Name
		id := v.SslVpnClientCertId
		skip := true
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
				skip = false
				break
			}
		}
		if skip {
			log.Printf("[INFO] Skipping Ssl Client Cert: %s (%s)", name, id)
			continue
		}
		sweeped = true
		log.Printf("[INFO] Deleting Ssl Client Cert: %s (%s)", name, id)
		request := vpc.CreateDeleteSslVpnClientCertRequest()
		request.SslVpnClientCertId = id
		raw, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.DeleteSslVpnClientCert(request)
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete Ssl Client Cert (%s (%s)): %s", name, id, errs.WrapError(err))
			return errs.WrapError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}
	if sweeped {
		time.Sleep(10 * time.Second)
	}
	return nil
}

func TestAccAliCloudSslVpnClientCert_basic(t *testing.T) {
	var v vpc.DescribeSslVpnClientCertResponse

	resourceId := "alicloud_ssl_vpn_client_cert.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return vpngateway.NewVpnGatewayService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandInt()
	testAccCheck := rac.ResourceAttrMapUpdateSet()

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.APSouthEast1})
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccSslVpnClientCertConfigBasic(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_vpn_client_cert_name": fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d", rand),
						"name":                     fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d", rand),
						"ssl_vpn_server_id":        acctest.CHECKSET,
						"ca_cert":                  acctest.CHECKSET,
						"client_cert":              acctest.CHECKSET,
						"client_key":               acctest.CHECKSET,
						"client_config":            acctest.CHECKSET,
						"status":                   "normal",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccSslVpnClientCertConfigBasic(rand),
				PlanOnly: true,
			},
			{
				Config: testAccSslVpnClientCertConfig_name(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_vpn_client_cert_name": fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d_change", rand),
						"name":                     fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d_change", rand),
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSslVpnClientCertConfig_all(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_vpn_client_cert_name": fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d", rand),
						"name":                     fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d", rand),
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Exercise the deprecated `name` alias update path; the create
				// path through `name` is covered by
				// TestUnitAliCloudSslVpnClientCertCreateWithDeprecatedName.
				Config: testAccSslVpnClientCertConfig_nameAlias(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_vpn_client_cert_name": fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d_alias", rand),
						"name":                     fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d_alias", rand),
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccSslVpnClientCertConfig_nameAlias(rand),
				PlanOnly: true,
			},
			{
				// Removing the name from the configuration keeps the current name:
				// both name attributes are Optional+Computed and the API requires a
				// non-empty name on Modify.
				Config: testAccSslVpnClientCertConfig_noName(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_vpn_client_cert_name": fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d_alias", rand),
						"name":                     fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d_alias", rand),
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSslVpnClientCertConfig_name(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_vpn_client_cert_name": fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d_change", rand),
						"name":                     fmt.Sprintf("tf-testAccSslVpnClientCertConfig%d_change", rand),
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})

}

func testAccCheckSslVpnClientCertDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	vpnGatewayService := vpngateway.NewVpnGatewayService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ssl_vpn_client_cert" {
			continue
		}

		_, err := vpnGatewayService.DescribeSslVpnClientCert(rs.Primary.ID)

		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return errs.WrapError(err)
		}
	}

	return nil
}

func testAccSslVpnClientCertConfigBasic(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default = "tf-testAccSslVpnClientCertConfig%d"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id      = data.alicloud_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 1)
  zone_id      = data.alicloud_zones.default.ids.1
  vswitch_name = var.name
}


resource "alicloud_vpn_gateway" "default" {
  vpn_gateway_name             = var.name
  vpc_id                       = alicloud_vpc.default.id
  bandwidth                    = "10"
  enable_ssl                   = true
  description                  = var.name
  payment_type                 = "PayAsYouGo"
  vswitch_id                   = alicloud_vswitch.default0.id
  disaster_recovery_vswitch_id = alicloud_vswitch.default1.id
}


resource "alicloud_ssl_vpn_server" "default" {
  name           = var.name
  vpn_gateway_id = alicloud_vpn_gateway.default.id
  client_ip_pool = "192.168.0.0/16"
  local_subnet   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  protocol       = "UDP"
  cipher         = "AES-128-CBC"
  port           = "1194"
  compress       = "false"
}

resource "alicloud_ssl_vpn_client_cert" "default" {
  ssl_vpn_server_id        = alicloud_ssl_vpn_server.default.id
  ssl_vpn_client_cert_name = var.name
}
`, rand)
}

func testAccSslVpnClientCertConfig_name(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default = "tf-testAccSslVpnClientCertConfig%d"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id      = data.alicloud_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 1)
  zone_id      = data.alicloud_zones.default.ids.1
  vswitch_name = var.name
}


resource "alicloud_vpn_gateway" "default" {
  vpn_gateway_name             = var.name
  vpc_id                       = alicloud_vpc.default.id
  bandwidth                    = "10"
  enable_ssl                   = true
  description                  = var.name
  payment_type                 = "PayAsYouGo"
  vswitch_id                   = alicloud_vswitch.default0.id
  disaster_recovery_vswitch_id = alicloud_vswitch.default1.id
}

resource "alicloud_ssl_vpn_server" "default" {
  name           = var.name
  vpn_gateway_id = alicloud_vpn_gateway.default.id
  client_ip_pool = "192.168.0.0/16"
  local_subnet   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  protocol       = "UDP"
  cipher         = "AES-128-CBC"
  port           = "1194"
  compress       = "false"
}

resource "alicloud_ssl_vpn_client_cert" "default" {
  ssl_vpn_server_id        = alicloud_ssl_vpn_server.default.id
  ssl_vpn_client_cert_name = "${var.name}_change"
}
`, rand)
}

func testAccSslVpnClientCertConfig_all(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default = "tf-testAccSslVpnClientCertConfig%d"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id      = data.alicloud_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 1)
  zone_id      = data.alicloud_zones.default.ids.1
  vswitch_name = var.name
}


resource "alicloud_vpn_gateway" "default" {
  vpn_gateway_name             = var.name
  vpc_id                       = alicloud_vpc.default.id
  bandwidth                    = "10"
  enable_ssl                   = true
  description                  = var.name
  payment_type                 = "PayAsYouGo"
  vswitch_id                   = alicloud_vswitch.default0.id
  disaster_recovery_vswitch_id = alicloud_vswitch.default1.id
}


resource "alicloud_ssl_vpn_server" "default" {
  name           = var.name
  vpn_gateway_id = alicloud_vpn_gateway.default.id
  client_ip_pool = "192.168.0.0/16"
  local_subnet   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  protocol       = "UDP"
  cipher         = "AES-128-CBC"
  port           = "1194"
  compress       = "false"
}

resource "alicloud_ssl_vpn_client_cert" "default" {
  ssl_vpn_server_id        = alicloud_ssl_vpn_server.default.id
  ssl_vpn_client_cert_name = var.name
}
`, rand)
}

func testAccSslVpnClientCertConfig_nameAlias(rand int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSslVpnClientCertConfig%d"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id      = data.alicloud_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 1)
  zone_id      = data.alicloud_zones.default.ids.1
  vswitch_name = var.name
}


resource "alicloud_vpn_gateway" "default" {
  vpn_gateway_name             = var.name
  vpc_id                       = alicloud_vpc.default.id
  bandwidth                    = "10"
  enable_ssl                   = true
  description                  = var.name
  payment_type                 = "PayAsYouGo"
  vswitch_id                   = alicloud_vswitch.default0.id
  disaster_recovery_vswitch_id = alicloud_vswitch.default1.id
}


resource "alicloud_ssl_vpn_server" "default" {
  name           = var.name
  vpn_gateway_id = alicloud_vpn_gateway.default.id
  client_ip_pool = "192.168.0.0/16"
  local_subnet   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  protocol       = "UDP"
  cipher         = "AES-128-CBC"
  port           = "1194"
  compress       = "false"
}

resource "alicloud_ssl_vpn_client_cert" "default" {
  ssl_vpn_server_id = alicloud_ssl_vpn_server.default.id
  name              = "${var.name}_alias"
}
`, rand)
}

func testAccSslVpnClientCertConfig_noName(rand int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "tf-testAccSslVpnClientCertConfig%d"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id      = data.alicloud_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 1)
  zone_id      = data.alicloud_zones.default.ids.1
  vswitch_name = var.name
}


resource "alicloud_vpn_gateway" "default" {
  vpn_gateway_name             = var.name
  vpc_id                       = alicloud_vpc.default.id
  bandwidth                    = "10"
  enable_ssl                   = true
  description                  = var.name
  payment_type                 = "PayAsYouGo"
  vswitch_id                   = alicloud_vswitch.default0.id
  disaster_recovery_vswitch_id = alicloud_vswitch.default1.id
}


resource "alicloud_ssl_vpn_server" "default" {
  name           = var.name
  vpn_gateway_id = alicloud_vpn_gateway.default.id
  client_ip_pool = "192.168.0.0/16"
  local_subnet   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  protocol       = "UDP"
  cipher         = "AES-128-CBC"
  port           = "1194"
  compress       = "false"
}

resource "alicloud_ssl_vpn_client_cert" "default" {
  ssl_vpn_server_id = alicloud_ssl_vpn_server.default.id
}
`, rand)
}

// TestUnitAliCloudSslVpnClientCertUpdateName covers the rename request on both
// write paths. Read stores the API name in both Optional+Computed attributes,
// so changing only the deprecated `name` alias must still send the new name.
func TestUnitAliCloudSslVpnClientCertUpdateName(t *testing.T) {
	cases := []struct {
		name     string
		config   map[string]interface{}
		wantName string
	}{
		{
			name:     "rename_through_deprecated_name_alias",
			config:   map[string]interface{}{"name": "new-name"},
			wantName: "new-name",
		},
		{
			name:     "rename_through_ssl_vpn_client_cert_name",
			config:   map[string]interface{}{"ssl_vpn_client_cert_name": "new-name"},
			wantName: "new-name",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := sdkv2.Provider().ResourcesMap["alicloud_ssl_vpn_client_cert"]
			if r == nil {
				t.Fatal("alicloud_ssl_vpn_client_cert is not registered in the provider")
			}
			old := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
				"ssl_vpn_server_id":        "vss-unit-test",
				"name":                     "old-name",
				"ssl_vpn_client_cert_name": "old-name",
			})
			old.SetId("vsc-unit-test")

			config := map[string]interface{}{"ssl_vpn_server_id": "vss-unit-test"}
			for key, value := range tc.config {
				config[key] = value
			}
			currentName := "old-name"
			client, mock := sslVpnClientCertUnitClient(t, &currentName)

			diff, err := r.Diff(context.Background(), old.State(), sdktf.NewResourceConfigRaw(config), client)
			if err != nil {
				t.Fatalf("plan the rename: %s", err)
			}
			if diff == nil || diff.Empty() {
				t.Fatal("renaming the certificate produced no resource diff")
			}
			if _, onlyAlias := tc.config["name"]; onlyAlias {
				// The unchanged Optional+Computed attribute has no diff entry, so
				// the pre-fix GetOk-only check read the stale state value.
				if _, ok := diff.Attributes["ssl_vpn_client_cert_name"]; ok {
					t.Fatal("unchanged ssl_vpn_client_cert_name unexpectedly has a diff entry")
				}
			}
			state, diags := r.Apply(context.Background(), old.State(), diff, client)
			if diags.HasError() {
				t.Fatalf("apply the rename: %v", diags)
			}

			calls := mock.modifyCalls()
			if len(calls) != 1 {
				t.Fatalf("ModifySslVpnClientCert calls = %d, want 1", len(calls))
			}
			if got := calls[0].Get("Name"); got != tc.wantName {
				t.Fatalf("ModifySslVpnClientCert.Name = %q, want %q", got, tc.wantName)
			}
			for _, key := range []string{"name", "ssl_vpn_client_cert_name"} {
				if got := state.Attributes[key]; got != tc.wantName {
					t.Fatalf("state %s = %q, want %q", key, got, tc.wantName)
				}
			}
			diff, err = r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), client)
			if err != nil {
				t.Fatalf("re-plan after the rename: %s", err)
			}
			if diff != nil && !diff.Empty() {
				t.Fatalf("rename did not converge, remaining diff: %#v", diff.Attributes)
			}
		})
	}
}

// TestUnitAliCloudSslVpnClientCertCreateWithDeprecatedName covers the create
// path through the deprecated `name` alias: the value must be sent as Name and
// Read must backfill both attributes.
func TestUnitAliCloudSslVpnClientCertCreateWithDeprecatedName(t *testing.T) {
	r := sdkv2.Provider().ResourcesMap["alicloud_ssl_vpn_client_cert"]
	if r == nil {
		t.Fatal("alicloud_ssl_vpn_client_cert is not registered in the provider")
	}
	currentName := ""
	client, mock := sslVpnClientCertUnitClient(t, &currentName)

	config := map[string]interface{}{
		"ssl_vpn_server_id": "vss-unit-test",
		"name":              "legacy-created",
	}
	state := &sdktf.InstanceState{}
	diff, err := r.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), client)
	if err != nil {
		t.Fatalf("plan the create: %s", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatal("creating the certificate produced no resource diff")
	}
	state, diags := r.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("apply the create: %v", diags)
	}

	calls := mock.createCalls()
	if len(calls) != 1 {
		t.Fatalf("CreateSslVpnClientCert calls = %d, want 1", len(calls))
	}
	if got := calls[0].Get("Name"); got != "legacy-created" {
		t.Fatalf("CreateSslVpnClientCert.Name = %q, want %q", got, "legacy-created")
	}
	for _, key := range []string{"name", "ssl_vpn_client_cert_name"} {
		if got := state.Attributes[key]; got != "legacy-created" {
			t.Fatalf("state %s = %q, want %q", key, got, "legacy-created")
		}
	}
}

// TestUnitAliCloudSslVpnClientCertSchemaValidation covers the constraints
// added with the new attribute: the two name attributes are mutually
// exclusive and both reject an empty/over-long name or an http(s):// prefix.
func TestUnitAliCloudSslVpnClientCertSchemaValidation(t *testing.T) {
	r := sdkv2.Provider().ResourcesMap["alicloud_ssl_vpn_client_cert"]
	if r == nil {
		t.Fatal("alicloud_ssl_vpn_client_cert is not registered in the provider")
	}

	t.Run("mutually_exclusive", func(t *testing.T) {
		diags := r.Validate(sdktf.NewResourceConfigRaw(map[string]interface{}{
			"ssl_vpn_server_id":        "vss-unit-test",
			"name":                     "legacy-name",
			"ssl_vpn_client_cert_name": "new-name",
		}))
		if !diags.HasError() {
			t.Fatal("configuring both name and ssl_vpn_client_cert_name was accepted")
		}
		found := false
		for _, diag := range diags {
			if strings.Contains(diag.Summary+" "+diag.Detail, "conflicts with") {
				found = true
			}
		}
		if !found {
			t.Fatalf("no conflict diagnostic among %d diagnostics: %v", len(diags), diags)
		}
	})

	for _, key := range []string{"ssl_vpn_client_cert_name", "name"} {
		validate := r.Schema[key].ValidateFunc
		if validate == nil {
			t.Fatalf("%s has no ValidateFunc", key)
		}
		cases := []struct {
			name    string
			value   string
			wantErr bool
		}{
			{name: "single_char", value: "a"},
			{name: "allowed", value: "terraform-example"},
			{name: "max_length", value: strings.Repeat("a", 100)},
			{name: "multibyte_max_length", value: strings.Repeat("证", 100)},
			{name: "empty", value: "", wantErr: true},
			{name: "http_prefix", value: "http://example.com", wantErr: true},
			{name: "https_prefix", value: "https://example.com", wantErr: true},
			{name: "too_long", value: strings.Repeat("a", 101), wantErr: true},
			{name: "multibyte_too_long", value: strings.Repeat("证", 101), wantErr: true},
		}
		for _, tc := range cases {
			t.Run(key+"/"+tc.name, func(t *testing.T) {
				_, errs := validate(tc.value, key)
				if tc.wantErr && len(errs) == 0 {
					t.Fatalf("%s accepted invalid value %q", key, tc.value)
				}
				if !tc.wantErr && len(errs) != 0 {
					t.Fatalf("%s rejected valid value %q: %v", key, tc.value, errs)
				}
			})
		}
	}
}

type sslVpnClientCertUnitRequests struct {
	mu       sync.Mutex
	creates  []url.Values
	modifies []url.Values
}

func (r *sslVpnClientCertUnitRequests) createCalls() []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]url.Values(nil), r.creates...)
}

func (r *sslVpnClientCertUnitRequests) modifyCalls() []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]url.Values(nil), r.modifies...)
}

func sslVpnClientCertUnitClient(t *testing.T, currentName *string) (*client.AliyunClient, *sslVpnClientCertUnitRequests) {
	t.Helper()
	mock := &sslVpnClientCertUnitRequests{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("Action") {
		case "CreateSslVpnClientCert":
			mock.mu.Lock()
			mock.creates = append(mock.creates, r.Form)
			*currentName = r.Form.Get("Name")
			mock.mu.Unlock()
			_, _ = w.Write([]byte(`{"RequestId":"mock","SslVpnClientCertId":"vsc-unit-test"}`))
		case "ModifySslVpnClientCert":
			// RPC parameters with position:"Query" (including Name) reach the
			// server in the URL query; r.Form merges query and body after ParseForm.
			mock.mu.Lock()
			mock.modifies = append(mock.modifies, r.Form)
			*currentName = r.Form.Get("Name")
			mock.mu.Unlock()
			_, _ = w.Write([]byte(`{"RequestId":"mock"}`))
		case "DescribeSslVpnClientCert":
			mock.mu.Lock()
			name := *currentName
			mock.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId":          "mock",
				"SslVpnClientCertId": "vsc-unit-test",
				"SslVpnServerId":     "vss-unit-test",
				"Name":               name,
				"Status":             "normal",
				"CaCert":             "ca",
				"ClientCert":         "cert",
				"ClientKey":          "key",
				"ClientConfig":       "config",
			})
		default:
			t.Errorf("unexpected RPC action: %s", r.URL.Query().Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"UnexpectedAction","Message":"unit-test"}`))
		}
	}))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	endpoints := &sync.Map{}
	endpoints.Store("vpc", endpoint)
	staticCredential, err := credential.NewCredential(new(credential.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	config := &config.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	return client, mock
}
