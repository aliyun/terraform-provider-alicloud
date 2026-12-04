package sae_test

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sae"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	saeLoadBalancerNlbResourceId   = "alicloud_sae_load_balancer_nlb.default"
	saeLoadBalancerNlbDataSourceId = "data.alicloud_sae_load_balancer_nlb.default"
)

func TestAccAliCloudSAELoadBalancerNlb_complete(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.NLBSupportRegions)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tfacc%d", rand)
	dependence := AlicloudSAELoadBalancerNlbBasicDependence0(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.NLBSupportRegions)
			acctest.PreCheckWithRegions(t, true, connectivity.SaeSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSaeLoadBalancerNlbDestroy,
		Steps: []resource.TestStep{
			{
				// AC1: bind the NLB instance with a TCP:80 -> 8080 listener on two zones.
				Config: dependence + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8080
        protocol    = "TCP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "id"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "app_id"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "nlb_id"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "address_type", "Intranet"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "zone_mappings.#", "2"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "TCP",
						"port":        "80",
						"target_port": "8080",
					}),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "dns_name"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "created_by_sae"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.#", "1"),
					resource.TestCheckResourceAttrPair(saeLoadBalancerNlbDataSourceId, "instances.0.nlb_id", saeLoadBalancerNlbResourceId, "nlb_id"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbDataSourceId, "instances.0.dns_name"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbDataSourceId, "instances.0.created_by_sae"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "TCP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.port", "80"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.target_port", "8080"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				// AC4: import by the application ID and compare the imported state.
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
			{
				// AC2: add a UDP:90 -> 9090 listener; the existing TCP listener stays.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(saeLoadBalancerNlbResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: dependence + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8080
        protocol    = "TCP"
        cert_ids    = ""
      },
      {
        port        = 90
        target_port = 9090
        protocol    = "UDP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "TCP",
						"port":        "80",
						"target_port": "8080",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "UDP",
						"port":        "90",
						"target_port": "9090",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.#", "2"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "TCP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.1.protocol", "UDP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.1.port", "90"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.1.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
			{
				// AC2b: change the target port of the TCP listener; the listener is unbound and
				// rebound with the new target port instead of being updated in place.
				Config: dependence + saeLoadBalancerNlbConfig(`[
      {
        port        = 80
        target_port = 8081
        protocol    = "TCP"
        cert_ids    = ""
      },
      {
        port        = 90
        target_port = 9090
        protocol    = "UDP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "TCP",
						"port":        "80",
						"target_port": "8081",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.target_port", "8081"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
			{
				// AC3: remove TCP:80 and keep only UDP:90. UnbindNlb must be called for the removed listener.
				Config: dependence + saeLoadBalancerNlbConfig(`[
      {
        port        = 90
        target_port = 9090
        protocol    = "UDP"
        cert_ids    = ""
      },
    ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "UDP",
						"port":        "90",
						"target_port": "9090",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "UDP"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.port", "90"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(saeLoadBalancerNlbResourceId, plancheck.ResourceActionNoop),
					},
				},
				Config: dependence + `
resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id = alicloud_sae_application.default.id
  nlb_id = alicloud_nlb_load_balancer.default.id

  listeners = [
    {
      port        = 90
      target_port = 9090
      protocol    = "UDP"
      cert_ids    = ""
    },
  ]
}

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id     = alicloud_sae_application.default.id
  depends_on = [alicloud_sae_load_balancer_nlb.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "address_type", "Intranet"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "zone_mappings.#", "2"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "UDP",
						"port":        "90",
						"target_port": "9090",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
			{
				Config: dependence + `
resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id        = alicloud_sae_application.default.id
  nlb_id        = alicloud_nlb_load_balancer.default.id
  zone_mappings = []

  listeners = [
    {
      port        = 90
      target_port = 9090
      protocol    = "UDP"
      cert_ids    = ""
    },
  ]
}

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id     = alicloud_sae_application.default.id
  depends_on = [alicloud_sae_load_balancer_nlb.default]
}
`,
				ExpectError: regexp.MustCompile("must contain at least 1"),
			},
			{
				// AC5: remove the binding while the application and the NLB instance stay alive,
				// then check the listeners are unbound from the cloud. The data source is left out
				// on purpose: it would be read during the plan, before the binding is destroyed.
				Config: dependence + `
output "app_id" {
  value = alicloud_sae_application.default.id
}

output "nlb_id" {
  value = alicloud_nlb_load_balancer.default.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSaeLoadBalancerNlbListenersRemoved(),
				),
			},
		},
	})
}

// TestAccAliCloudSAELoadBalancerNlb_basic covers the minimal configuration: address_type and
// zone_mappings are omitted and must be derived from the NLB instance.
func TestAccAliCloudSAELoadBalancerNlb_basic(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.NLBSupportRegions)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tfacc%d", rand)
	dependence := AlicloudSAELoadBalancerNlbBasicDependence0(name)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.NLBSupportRegions)
			acctest.PreCheckWithRegions(t, true, connectivity.SaeSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSaeLoadBalancerNlbDestroy,
		Steps: []resource.TestStep{
			{
				Config: dependence + `
resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id = alicloud_sae_application.default.id
  nlb_id = alicloud_nlb_load_balancer.default.id

  listeners = [
    {
      port        = 80
      target_port = 8080
      protocol    = "TCP"
      cert_ids    = ""
    },
  ]
}

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id     = alicloud_sae_application.default.id
  depends_on = [alicloud_sae_load_balancer_nlb.default]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "id"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "address_type", "Intranet"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "zone_mappings.#", "2"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "TCP",
						"port":        "80",
						"target_port": "8080",
					}),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(saeLoadBalancerNlbResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: dependence + `
resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id = alicloud_sae_application.default.id
  nlb_id = alicloud_nlb_load_balancer.default.id

  listeners = [
    {
      port        = 80
      target_port = 8080
      protocol    = "TCP"
      cert_ids    = ""
    },
    {
      port        = 90
      target_port = 9090
      protocol    = "UDP"
      cert_ids    = ""
    },
  ]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "address_type", "Intranet"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "zone_mappings.#", "2"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(saeLoadBalancerNlbResourceId, "listeners.*", map[string]string{
						"protocol":    "UDP",
						"port":        "90",
						"target_port": "9090",
					}),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudSAELoadBalancerNlb_complete_tcpssl(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, connectivity.NLBSupportRegions)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tfaccssl%d", rand)
	dependence := AlicloudSAELoadBalancerNlbBasicDependence0(name)
	certificate, privateKey := saeLoadBalancerNlbTestCertificate(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, connectivity.NLBSupportRegions)
			acctest.PreCheckWithRegions(t, true, connectivity.SaeSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSaeLoadBalancerNlbDestroy,
		Steps: []resource.TestStep{
			{
				Config: dependence + saeLoadBalancerNlbTCPSSLConfig("alicloud_ssl_certificates_service_certificate.default[0].cert_identifier", certificate, privateKey),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.#", "1"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.0.protocol", "TCPSSL"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.0.port", "443"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbResourceId, "listeners.0.target_port", "8443"),
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "listeners.0.cert_ids"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "TCPSSL"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
					resource.TestCheckResourceAttrPair(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.cert_ids", saeLoadBalancerNlbResourceId, "listeners.0.cert_ids"),
					testAccCheckSaeLoadBalancerNlbCertificate("alicloud_ssl_certificates_service_certificate.default[0]"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
			{
				Config: dependence + saeLoadBalancerNlbTCPSSLConfig("alicloud_ssl_certificates_service_certificate.default[1].cert_identifier", certificate, privateKey),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(saeLoadBalancerNlbResourceId, "listeners.0.cert_ids"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.protocol", "TCPSSL"),
					resource.TestCheckResourceAttr(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.status", "Bounded"),
					resource.TestCheckResourceAttrPair(saeLoadBalancerNlbDataSourceId, "instances.0.listeners.0.cert_ids", saeLoadBalancerNlbResourceId, "listeners.0.cert_ids"),
					testAccCheckSaeLoadBalancerNlbCertificate("alicloud_ssl_certificates_service_certificate.default[1]"),
				),
			},
			{
				ResourceName:      saeLoadBalancerNlbResourceId,
				ImportState:       true,
				ImportStateIdFunc: saeLoadBalancerNlbImportStateId(saeLoadBalancerNlbResourceId),
				ImportStateVerify: true,
			},
		},
	})
}

func saeLoadBalancerNlbImportStateId(resourceName string) func(*terraform.State) (string, error) {
	return func(s *terraform.State) (string, error) {
		binding, ok := s.RootModule().Resources[resourceName]
		if !ok || binding.Primary == nil {
			return "", fmt.Errorf("NLB binding %s is missing from the test state", resourceName)
		}
		appId := binding.Primary.Attributes["app_id"]
		nlbId := binding.Primary.Attributes["nlb_id"]
		if appId == "" || nlbId == "" {
			return "", fmt.Errorf("NLB binding %s has incomplete import identity: app_id=%q nlb_id=%q", resourceName, appId, nlbId)
		}
		return appId + ":" + nlbId, nil
	}
}

func testAccCheckSaeLoadBalancerNlbCertificate(certificateResourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		var certificate *terraform.ResourceState
		legacyName := strings.NewReplacer("[0]", ".0", "[1]", ".1").Replace(certificateResourceName)
		for _, name := range []string{certificateResourceName, legacyName} {
			if candidate, ok := s.RootModule().Resources[name]; ok {
				certificate = candidate
				break
			}
		}
		if certificate == nil || certificate.Primary == nil || certificate.Primary.ID == "" {
			return fmt.Errorf("certificate resource %s is missing from the test state", certificateResourceName)
		}
		dataSource, ok := s.RootModule().Resources[saeLoadBalancerNlbDataSourceId]
		if !ok || dataSource.Primary == nil {
			return fmt.Errorf("data source %s is missing from the test state", saeLoadBalancerNlbDataSourceId)
		}
		actual := dataSource.Primary.Attributes["instances.0.listeners.0.cert_ids"]
		if !strings.HasPrefix(actual, certificate.Primary.ID+"-") {
			return fmt.Errorf("cert_ids = %q, want the ID of certificate %s with a region suffix", actual, certificateResourceName)
		}
		return nil
	}
}

func saeLoadBalancerNlbTCPSSLConfig(certificateReference, certificate, privateKey string) string {
	return fmt.Sprintf(`
resource "alicloud_ssl_certificates_service_certificate" "default" {
  count            = 2
  certificate_name = "${var.name}-cert-${count.index}"
  cert             = <<EOF
%s
EOF
  key              = <<EOF
%s
EOF
}

resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id       = alicloud_sae_application.default.id
  nlb_id       = alicloud_nlb_load_balancer.default.id
  address_type = "Intranet"

  zone_mappings = [
    {
      vswitch_id = data.alicloud_vswitches.default_0.ids[0]
      zone_id    = data.alicloud_nlb_zones.default.zones.0.id
    },
    {
      vswitch_id = data.alicloud_vswitches.default_1.ids[0]
      zone_id    = data.alicloud_nlb_zones.default.zones.1.id
    },
  ]

  listeners = [
    {
      port        = 443
      target_port = 8443
      protocol    = "TCPSSL"
      cert_ids    = %s
    },
  ]
}

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id     = alicloud_sae_application.default.id
  depends_on = [alicloud_sae_load_balancer_nlb.default]
}
`, strings.TrimSpace(certificate), strings.TrimSpace(privateKey), certificateReference)
}

func saeLoadBalancerNlbTestCertificate(t *testing.T) (string, string) {
	t.Helper()
	privateKey, err := rsa.GenerateKey(cryptorand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating the test private key: %s", err)
	}
	serial, err := cryptorand.Int(cryptorand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		t.Fatalf("generating the test certificate serial: %s", err)
	}
	now := time.Now()
	template := x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "tfacc.example.com"},
		DNSNames:              []string{"tfacc.example.com"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(cryptorand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("creating the test certificate: %s", err)
	}
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})
	return string(certificate), string(privateKeyPEM)
}

func AlicloudSAELoadBalancerNlbBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_regions" "default" {
  current = true
}

data "alicloud_nlb_zones" "default" {
}

data "alicloud_vpcs" "default" {
  is_default = true
}

data "alicloud_vswitches" "default_0" {
  vpc_id  = data.alicloud_vpcs.default.ids[0]
  zone_id = data.alicloud_nlb_zones.default.zones.0.id
}

data "alicloud_vswitches" "default_1" {
  vpc_id  = data.alicloud_vpcs.default.ids[0]
  zone_id = data.alicloud_nlb_zones.default.zones.1.id
}

resource "alicloud_nlb_load_balancer" "default" {
  load_balancer_name = var.name
  address_type       = "Intranet"
  vpc_id             = data.alicloud_vpcs.default.ids[0]

  zone_mappings {
    vswitch_id = data.alicloud_vswitches.default_0.ids[0]
    zone_id    = data.alicloud_nlb_zones.default.zones.0.id
  }

  zone_mappings {
    vswitch_id = data.alicloud_vswitches.default_1.ids[0]
    zone_id    = data.alicloud_nlb_zones.default.zones.1.id
  }
}

resource "alicloud_sae_namespace" "default" {
  namespace_id          = "${data.alicloud_regions.default.regions.0.id}:%s"
  namespace_name        = var.name
  namespace_description = var.name
}

resource "alicloud_sae_application" "default" {
  app_name        = var.name
  app_description = var.name
  namespace_id    = alicloud_sae_namespace.default.namespace_id
  image_url       = "registry-vpc.%s.aliyuncs.com/lxepoo/apache-php5"
  package_type    = "Image"
  jdk             = "Open JDK 8"
  vpc_id          = data.alicloud_vpcs.default.ids[0]
  vswitch_id      = data.alicloud_vswitches.default_0.ids[0]
  timezone        = "Asia/Shanghai"
  replicas        = 1
  cpu             = 500
  memory          = 2048
}
`, name, name, acctest.DefaultRegionToTest)
}

func saeLoadBalancerNlbConfig(listeners string) string {
	return fmt.Sprintf(`
resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id       = alicloud_sae_application.default.id
  nlb_id       = alicloud_nlb_load_balancer.default.id
  address_type = "Intranet"

  zone_mappings = [
    {
      vswitch_id = data.alicloud_vswitches.default_0.ids[0]
      zone_id    = data.alicloud_nlb_zones.default.zones.0.id
    },
    {
      vswitch_id = data.alicloud_vswitches.default_1.ids[0]
      zone_id    = data.alicloud_nlb_zones.default.zones.1.id
    },
  ]

  listeners = %s
}

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id     = alicloud_sae_application.default.id
  depends_on = [alicloud_sae_load_balancer_nlb.default]
}
`, listeners)
}

func testAccCheckSaeLoadBalancerNlbDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_sae_load_balancer_nlb" {
			continue
		}
		appId := rs.Primary.Attributes["app_id"]
		nlbId := rs.Primary.Attributes["nlb_id"]
		object, err := sae.NewService(client).DescribeApplicationNlbs(context.Background(), appId)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
		instances, err := loadBalancerNlbInstancesForTest(object)
		if err != nil {
			return err
		}
		if _, ok := instances[nlbId]; ok {
			return fmt.Errorf("%s still reports NLB instance %s bound to application %s", saeLoadBalancerNlbResourceId, nlbId, appId)
		}
	}
	return nil
}

func testAccCheckSaeLoadBalancerNlbListenersRemoved() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		appId, nlbId, err := saeLoadBalancerNlbOutputs(s)
		if err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := sae.NewService(client).DescribeApplicationNlbs(context.Background(), appId)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return err
		}
		instances, err := loadBalancerNlbInstancesForTest(object)
		if err != nil {
			return err
		}
		rawInstance, ok := instances[nlbId]
		if !ok {
			return nil
		}
		instance, ok := rawInstance.(map[string]interface{})
		if !ok {
			return fmt.Errorf("the description of NLB instance %s has unexpected type %T", nlbId, rawInstance)
		}
		rawListeners, ok := instance["Listeners"]
		if !ok || rawListeners == nil {
			return nil
		}
		listeners, ok := rawListeners.(map[string]interface{})
		if !ok {
			return fmt.Errorf("the listeners of NLB instance %s have unexpected type %T", nlbId, rawListeners)
		}
		if len(listeners) > 0 {
			return fmt.Errorf("application %s still reports listeners %v for NLB instance %s", appId, listeners, nlbId)
		}
		return nil
	}
}

func saeLoadBalancerNlbOutputs(s *terraform.State) (string, string, error) {
	root := s.RootModule()
	appOutput, ok := root.Outputs["app_id"]
	if !ok {
		return "", "", fmt.Errorf("the app_id output is missing from the test state")
	}
	nlbOutput, ok := root.Outputs["nlb_id"]
	if !ok {
		return "", "", fmt.Errorf("the nlb_id output is missing from the test state")
	}
	return fmt.Sprintf("%v", appOutput.Value), fmt.Sprintf("%v", nlbOutput.Value), nil
}

func loadBalancerNlbInstancesForTest(object map[string]interface{}) (map[string]interface{}, error) {
	if object == nil {
		return map[string]interface{}{}, nil
	}
	raw, ok := object["Instances"]
	if !ok || raw == nil {
		return map[string]interface{}{}, nil
	}
	instances, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("$.Data.Instances has unexpected type %T", raw)
	}
	return instances, nil
}

type saeLoadBalancerNlbCapturedRequest struct {
	method string
	path   string
	form   url.Values
	query  url.Values
	body   url.Values
}

type saeLoadBalancerNlbRequestRecorder struct {
	mu       sync.Mutex
	requests []saeLoadBalancerNlbCapturedRequest
}

func (r *saeLoadBalancerNlbRequestRecorder) record(method, path string, form, query, body url.Values) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, saeLoadBalancerNlbCapturedRequest{method: method, path: path, form: form, query: query, body: body})
}

func (r *saeLoadBalancerNlbRequestRecorder) captured(method, path string) []saeLoadBalancerNlbCapturedRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []saeLoadBalancerNlbCapturedRequest
	for _, request := range r.requests {
		if request.method == method && request.path == path {
			result = append(result, request)
		}
	}
	return result
}

func saeLoadBalancerNlbTestClient(t *testing.T, handler func(method, path string, form url.Values) (int, interface{})) (*connectivity.AliyunClient, *saeLoadBalancerNlbRequestRecorder) {
	t.Helper()
	return saeLoadBalancerNlbTestHTTPClient(t, func(w http.ResponseWriter, r *http.Request) {
		status, body := handler(r.Method, r.URL.Path, r.Form)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Error(err)
			}
		}
	})
}

func saeLoadBalancerNlbTestHTTPClient(t *testing.T, handler http.HandlerFunc) (*connectivity.AliyunClient, *saeLoadBalancerNlbRequestRecorder) {
	t.Helper()
	recorder := &saeLoadBalancerNlbRequestRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		recorder.record(r.Method, r.URL.Path, r.Form, r.URL.Query(), r.PostForm)
		handler(w, r)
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
	config := &connectivity.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("sae", endpoint)
	endpoints.Store("nlb", endpoint)
	return client, recorder
}

func saeLoadBalancerNlbUnitResource(t *testing.T, client *connectivity.AliyunClient) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := sae.NewLoadBalancerNlbResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objectType
}

func saeLoadBalancerNlbTestValue(objectType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

func saeLoadBalancerNlbUnitSetTerraformValue(t *testing.T, value types.Set) tftypes.Value {
	t.Helper()
	raw, err := value.ToTerraformValue(context.Background())
	if err != nil {
		t.Fatalf("encoding set value: %s", err)
	}
	return raw
}

type saeLoadBalancerNlbUnitListener struct {
	Port       types.Int64  `tfsdk:"port"`
	TargetPort types.Int64  `tfsdk:"target_port"`
	Protocol   types.String `tfsdk:"protocol"`
	CertIds    types.String `tfsdk:"cert_ids"`
}

type saeLoadBalancerNlbUnitZoneMapping struct {
	VSwitchId types.String `tfsdk:"vswitch_id"`
	ZoneId    types.String `tfsdk:"zone_id"`
}

func saeLoadBalancerNlbUnitListenerSet(t *testing.T, resourceSchema fwschema.Schema, listeners []saeLoadBalancerNlbUnitListener) types.Set {
	t.Helper()
	attribute, ok := resourceSchema.Attributes["listeners"].(fwschema.SetAttribute)
	if !ok {
		t.Fatalf("listeners attribute is %T", resourceSchema.Attributes["listeners"])
	}
	value, diags := types.SetValueFrom(context.Background(), attribute.ElementType, listeners)
	if diags.HasError() {
		t.Fatalf("building listeners: %v", diags)
	}
	return value
}

func saeLoadBalancerNlbUnitZoneSet(t *testing.T, resourceSchema fwschema.Schema) types.Set {
	t.Helper()
	attribute, ok := resourceSchema.Attributes["zone_mappings"].(fwschema.SetAttribute)
	if !ok {
		t.Fatalf("zone_mappings attribute is %T", resourceSchema.Attributes["zone_mappings"])
	}
	value, diags := types.SetValueFrom(context.Background(), attribute.ElementType, []saeLoadBalancerNlbUnitZoneMapping{{
		VSwitchId: types.StringValue("vsw-test"),
		ZoneId:    types.StringValue("cn-hangzhou-a"),
	}, {
		VSwitchId: types.StringValue("vsw-test-2"),
		ZoneId:    types.StringValue("cn-hangzhou-b"),
	}})
	if diags.HasError() {
		t.Fatalf("building zone_mappings: %v", diags)
	}
	return value
}

func saeLoadBalancerNlbUnitOverrides(t *testing.T, resourceSchema fwschema.Schema, listeners []saeLoadBalancerNlbUnitListener) map[string]tftypes.Value {
	t.Helper()
	return map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, "app-test"),
		"app_id":         tftypes.NewValue(tftypes.String, "app-test"),
		"nlb_id":         tftypes.NewValue(tftypes.String, "nlb-test"),
		"address_type":   tftypes.NewValue(tftypes.String, "Intranet"),
		"zone_mappings":  saeLoadBalancerNlbUnitSetTerraformValue(t, saeLoadBalancerNlbUnitZoneSet(t, resourceSchema)),
		"listeners":      saeLoadBalancerNlbUnitSetTerraformValue(t, saeLoadBalancerNlbUnitListenerSet(t, resourceSchema, listeners)),
		"dns_name":       tftypes.NewValue(tftypes.String, nil),
		"created_by_sae": tftypes.NewValue(tftypes.Bool, nil),
	}
}

func saeLoadBalancerNlbUnitTCPListener() saeLoadBalancerNlbUnitListener {
	return saeLoadBalancerNlbUnitListener{
		Port:       types.Int64Value(80),
		TargetPort: types.Int64Value(8080),
		Protocol:   types.StringValue("TCP"),
		CertIds:    types.StringValue(""),
	}
}

func saeLoadBalancerNlbUnitDiagnosticsText(diags diag.Diagnostics) string {
	var text strings.Builder
	for _, diagnostic := range diags {
		text.WriteString(diagnostic.Summary())
		text.WriteString(diagnostic.Detail())
	}
	return text.String()
}

func saeLoadBalancerNlbUnitInstance(targetPort interface{}) map[string]interface{} {
	return map[string]interface{}{
		"DnsName":      "nlb-test.example.com",
		"CreatedBySae": false,
		"Listeners": map[string]interface{}{
			"TCP:80": map[string]interface{}{
				"Port":       float64(80),
				"Protocol":   "TCP",
				"TargetPort": targetPort,
				"Status":     "Bounded",
			},
		},
	}
}

func saeLoadBalancerNlbUnitData(instances map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"Data": map[string]interface{}{"Instances": instances}}
}

func saeLoadBalancerNlbUnitNLB(zoneCount int) map[string]interface{} {
	zones := []interface{}{
		map[string]interface{}{"VSwitchId": "vsw-test", "ZoneId": "cn-hangzhou-a"},
		map[string]interface{}{"VSwitchId": "vsw-test-2", "ZoneId": "cn-hangzhou-b"},
	}
	return map[string]interface{}{"AddressType": "Intranet", "ZoneMappings": zones[:zoneCount]}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbListenersSchemaValidation(t *testing.T) {
	r := sae.NewLoadBalancerNlbResource()
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	attribute, ok := schemaResp.Schema.Attributes["listeners"].(fwschema.SetAttribute)
	if !ok {
		t.Fatalf("listeners attribute is %T", schemaResp.Schema.Attributes["listeners"])
	}
	validate := func(value types.Set) diag.Diagnostics {
		var resp validator.SetResponse
		for _, v := range attribute.Validators {
			v.ValidateSet(context.Background(), validator.SetRequest{Path: path.Root("listeners"), ConfigValue: value}, &resp)
		}
		return resp.Diagnostics
	}
	base := saeLoadBalancerNlbUnitTCPListener()
	udp := base
	udp.Protocol = types.StringValue("UDP")
	udp.Port = types.Int64Value(90)
	udp.TargetPort = types.Int64Value(9090)
	tcpssl := base
	tcpssl.Protocol = types.StringValue("TCPSSL")
	tcpssl.Port = types.Int64Value(443)
	tcpssl.CertIds = types.StringValue("cert-test")
	unknownProtocol := base
	unknownProtocol.Protocol = types.StringUnknown()
	zeroPort := base
	zeroPort.Port = types.Int64Value(0)
	unknownPort := base
	unknownPort.Port = types.Int64Unknown()
	unknownPort.TargetPort = types.Int64Value(9090)
	unknownTargetPort := base
	unknownTargetPort.TargetPort = types.Int64Unknown()

	for _, value := range []types.Set{
		types.SetNull(attribute.ElementType),
		types.SetUnknown(attribute.ElementType),
		saeLoadBalancerNlbUnitListenerSet(t, schemaResp.Schema, []saeLoadBalancerNlbUnitListener{base, udp}),
		saeLoadBalancerNlbUnitListenerSet(t, schemaResp.Schema, []saeLoadBalancerNlbUnitListener{tcpssl}),
		saeLoadBalancerNlbUnitListenerSet(t, schemaResp.Schema, []saeLoadBalancerNlbUnitListener{unknownProtocol}),
		saeLoadBalancerNlbUnitListenerSet(t, schemaResp.Schema, []saeLoadBalancerNlbUnitListener{zeroPort, unknownPort}),
		saeLoadBalancerNlbUnitListenerSet(t, schemaResp.Schema, []saeLoadBalancerNlbUnitListener{unknownTargetPort}),
	} {
		if diags := validate(value); diags.HasError() {
			t.Fatalf("valid listeners were rejected: %v", diags)
		}
	}

	tests := []struct {
		name      string
		listeners []saeLoadBalancerNlbUnitListener
		contains  string
	}{
		{name: "unsupported protocol", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.Protocol = types.StringValue("HTTP")
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "HTTP"},
		{name: "out of range port", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.Port = types.Int64Value(70000)
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "65535"},
		{name: "out of range target port", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.TargetPort = types.Int64Value(-1)
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "65535"},
		{name: "null port", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.Port = types.Int64Null()
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "must be configured"},
		{name: "null target port", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.TargetPort = types.Int64Null()
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "must be configured"},
		{name: "duplicate key", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.TargetPort = types.Int64Value(9090)
			return []saeLoadBalancerNlbUnitListener{base, value}
		}(), contains: "TCP:80"},
		{name: "cert ids outside TCPSSL", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.CertIds = types.StringValue("cert-test")
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "TCPSSL"},
		{name: "null cert ids", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.CertIds = types.StringNull()
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "must be configured"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			diags := validate(saeLoadBalancerNlbUnitListenerSet(t, schemaResp.Schema, test.listeners))
			if !diags.HasError() {
				t.Fatal("invalid listeners passed the public Schema validators")
			}
			if text := saeLoadBalancerNlbUnitDiagnosticsText(diags); !strings.Contains(text, test.contains) || !strings.Contains(text, "listeners") {
				t.Fatalf("unexpected diagnostics: %s", text)
			}
		})
	}
}

type saeLoadBalancerNlbUnitProvider struct {
	client *connectivity.AliyunClient
}

func (p *saeLoadBalancerNlbUnitProvider) Metadata(ctx context.Context, req fwprovider.MetadataRequest, resp *fwprovider.MetadataResponse) {
	resp.TypeName = "alicloud"
}

func (p *saeLoadBalancerNlbUnitProvider) Schema(ctx context.Context, req fwprovider.SchemaRequest, resp *fwprovider.SchemaResponse) {
	resp.Schema = providerschema.Schema{}
}

func (p *saeLoadBalancerNlbUnitProvider) Configure(ctx context.Context, req fwprovider.ConfigureRequest, resp *fwprovider.ConfigureResponse) {
	resp.ResourceData = p.client
	resp.DataSourceData = p.client
}

func (p *saeLoadBalancerNlbUnitProvider) Resources(ctx context.Context) []func() fwresource.Resource {
	return []func() fwresource.Resource{sae.NewLoadBalancerNlbResource}
}

func (p *saeLoadBalancerNlbUnitProvider) DataSources(ctx context.Context) []func() fwdatasource.DataSource {
	return nil
}

func saeLoadBalancerNlbUnitProtocolServer(t *testing.T, client *connectivity.AliyunClient) tfprotov5.ProviderServer {
	t.Helper()
	server := providerserver.NewProtocol5(&saeLoadBalancerNlbUnitProvider{client: client})()
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatalf("encoding provider config: %s", err)
	}
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov5.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatalf("ConfigureProvider: %s", err)
	}
	for _, diagnostic := range resp.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("ConfigureProvider: %s: %s", diagnostic.Summary, diagnostic.Detail)
		}
	}
	return server
}

func saeLoadBalancerNlbUnitDynamic(t *testing.T, objectType tftypes.Object, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(objectType, value)
	if err != nil {
		t.Fatalf("encoding resource value: %s", err)
	}
	return &dynamic
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbProtocolValidationBeforeUpdate(t *testing.T) {
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(float64(8080))})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	server := saeLoadBalancerNlbUnitProtocolServer(t, client)
	base := saeLoadBalancerNlbUnitTCPListener()
	validRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{base}))

	tests := []struct {
		name      string
		listeners []saeLoadBalancerNlbUnitListener
		contains  string
	}{
		{name: "unsupported protocol", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.Protocol = types.StringValue("HTTP")
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "HTTP"},
		{name: "out of range port", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.Port = types.Int64Value(70000)
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "65535"},
		{name: "out of range target port", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.TargetPort = types.Int64Value(-1)
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "65535"},
		{name: "duplicate key", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.TargetPort = types.Int64Value(9090)
			return []saeLoadBalancerNlbUnitListener{base, value}
		}(), contains: "TCP:80"},
		{name: "cert ids outside TCPSSL", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.CertIds = types.StringValue("cert-test")
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "TCPSSL"},
		{name: "null cert ids", listeners: func() []saeLoadBalancerNlbUnitListener {
			value := base
			value.CertIds = types.StringNull()
			return []saeLoadBalancerNlbUnitListener{value}
		}(), contains: "must be configured"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, test.listeners)
			overrides["id"] = tftypes.NewValue(tftypes.String, nil)
			configRaw := saeLoadBalancerNlbTestValue(objectType, overrides)
			config := saeLoadBalancerNlbUnitDynamic(t, objectType, configRaw)
			validated, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
				TypeName: "alicloud_sae_load_balancer_nlb",
				Config:   config,
			})
			if err != nil {
				t.Fatalf("ValidateResourceTypeConfig: %s", err)
			}
			found := false
			for _, diagnostic := range validated.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError && diagnostic.Attribute != nil && strings.Contains(diagnostic.Attribute.String(), "listeners") && strings.Contains(diagnostic.Detail, test.contains) {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing listeners diagnostic containing %q: %v", test.contains, validated.Diagnostics)
			}
			updateResp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: validRaw}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: configRaw},
				State: tfsdk.State{Schema: resourceSchema, Raw: validRaw},
			}, &updateResp)
			if !updateResp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(updateResp.Diagnostics), test.contains) {
				t.Fatalf("unexpected Update diagnostics: %v", updateResp.Diagnostics)
			}
			if len(recorder.requests) != 0 {
				t.Fatalf("invalid plan reached cloud requests: %v", recorder.requests)
			}
		})
	}

	udp := base
	udp.Protocol = types.StringValue("UDP")
	udp.Port = types.Int64Value(90)
	udp.TargetPort = types.Int64Value(9090)
	tcpssl := base
	tcpssl.Protocol = types.StringValue("TCPSSL")
	tcpssl.Port = types.Int64Value(443)
	tcpssl.CertIds = types.StringValue("cert-test")
	unknownProtocol := base
	unknownProtocol.Protocol = types.StringUnknown()
	zeroPort := base
	zeroPort.Port = types.Int64Value(0)
	unknownPort := base
	unknownPort.Port = types.Int64Unknown()
	unknownPort.TargetPort = types.Int64Value(9090)
	unknownTargetPort := base
	unknownTargetPort.TargetPort = types.Int64Unknown()
	for _, test := range []struct {
		name      string
		listeners []saeLoadBalancerNlbUnitListener
	}{
		{name: "valid TCP UDP and TCPSSL", listeners: []saeLoadBalancerNlbUnitListener{base, udp, tcpssl}},
		{name: "unknown protocol", listeners: []saeLoadBalancerNlbUnitListener{unknownProtocol}},
		{name: "unknown port does not duplicate zero", listeners: []saeLoadBalancerNlbUnitListener{zeroPort, unknownPort}},
		{name: "unknown target port", listeners: []saeLoadBalancerNlbUnitListener{unknownTargetPort}},
	} {
		t.Run(test.name, func(t *testing.T) {
			overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, test.listeners)
			overrides["id"] = tftypes.NewValue(tftypes.String, nil)
			configRaw := saeLoadBalancerNlbTestValue(objectType, overrides)
			config := saeLoadBalancerNlbUnitDynamic(t, objectType, configRaw)
			validated, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
				TypeName: "alicloud_sae_load_balancer_nlb",
				Config:   config,
			})
			if err != nil {
				t.Fatalf("ValidateResourceTypeConfig: %s", err)
			}
			for _, diagnostic := range validated.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					t.Fatalf("valid plan was rejected: %s: %s", diagnostic.Summary, diagnostic.Detail)
				}
			}
			if len(recorder.requests) != 0 {
				t.Fatalf("plan reached cloud requests: %v", recorder.requests)
			}
		})
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbUpdateUnbindsRemovedListener(t *testing.T) {
	deleted := false
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		if method == http.MethodDelete {
			deleted = true
			return http.StatusOK, map[string]interface{}{"Success": true}
		}
		instance := saeLoadBalancerNlbUnitInstance(float64(8080))
		listeners := instance["Listeners"].(map[string]interface{})
		listeners["UDP:90"] = map[string]interface{}{
			"Port":       float64(90),
			"Protocol":   "UDP",
			"TargetPort": float64(9090),
			"Status":     "Bounded",
		}
		if deleted {
			delete(listeners, "TCP:80")
		}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	tcp := saeLoadBalancerNlbUnitTCPListener()
	udp := tcp
	udp.Protocol = types.StringValue("UDP")
	udp.Port = types.Int64Value(90)
	udp.TargetPort = types.Int64Value(9090)
	stateRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{tcp, udp}))
	planRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{udp}))
	resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Update(context.Background(), fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("removing a listener: %v", resp.Diagnostics)
	}
	requests := recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")
	if len(requests) != 1 {
		t.Fatalf("UnbindNlb calls = %d, want 1", len(requests))
	}
	for key, expected := range map[string]string{"AppId": "app-test", "NlbId": "nlb-test", "Protocol": "TCP", "Port": "80"} {
		if actual := requests[0].form.Get(key); actual != expected {
			t.Fatalf("%s = %q, want %q", key, actual, expected)
		}
	}
	if len(recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb")) != 0 {
		t.Fatal("removing a listener unexpectedly called BindNlb")
	}
	var id types.String
	resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() || id.ValueString() != "app-test" {
		t.Fatalf("legacy identity changed after Update: id=%q diagnostics=%v", id.ValueString(), resp.Diagnostics)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbUpdateWaitsForEntryUnbindingRemovedListeners(t *testing.T) {
	describeCalls := 0
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"Success": true}
		}
		describeCalls++
		instance := saeLoadBalancerNlbUnitInstance(nil)
		listeners := instance["Listeners"].(map[string]interface{})
		listeners["TCP:80"].(map[string]interface{})["Status"] = "Unbinding"
		listeners["UDP:90"] = map[string]interface{}{"Port": float64(90), "Protocol": "UDP", "TargetPort": float64(9090), "Status": "Bounded"}
		listeners["TCPSSL:443"] = map[string]interface{}{"Port": float64(443), "Protocol": "TCPSSL", "TargetPort": float64(8443), "CertIds": "cert-test", "Status": "Bounded"}
		if describeCalls > 2 {
			delete(listeners, "TCP:80")
			delete(listeners, "UDP:90")
		}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	tcp := saeLoadBalancerNlbUnitTCPListener()
	udp := tcp
	udp.Protocol = types.StringValue("UDP")
	udp.Port = types.Int64Value(90)
	udp.TargetPort = types.Int64Value(9090)
	tcpssl := tcp
	tcpssl.Protocol = types.StringValue("TCPSSL")
	tcpssl.Port = types.Int64Value(443)
	tcpssl.TargetPort = types.Int64Value(8443)
	tcpssl.CertIds = types.StringValue("cert-test")
	stateRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{tcp, udp, tcpssl}))
	planRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{tcpssl}))
	resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	r.Update(context.Background(), fwresource.UpdateRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("updating with an entry Unbinding listener: %v", resp.Diagnostics)
	}
	if describeCalls != 4 {
		t.Fatalf("Update returned before all removed listeners disappeared: describes=%d", describeCalls)
	}
	deleted := recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")
	if len(deleted) != 1 || deleted[0].form.Get("Protocol") != "UDP" || deleted[0].form.Get("Port") != "90" {
		t.Fatalf("stable listener Unbind calls = %v, want only UDP:90 once", deleted)
	}
	var listeners types.Set
	resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("listeners"), &listeners)...)
	if resp.Diagnostics.HasError() || len(listeners.Elements()) != 1 {
		t.Fatalf("unexpected final listeners: diagnostics=%v listeners=%v", resp.Diagnostics, listeners)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbProtocolUpdatePreservesLegacyIdentity(t *testing.T) {
	deleted := false
	client, _ := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		if method == http.MethodDelete {
			deleted = true
			return http.StatusOK, map[string]interface{}{"Success": true}
		}
		instance := saeLoadBalancerNlbUnitInstance(float64(8080))
		listeners := instance["Listeners"].(map[string]interface{})
		listeners["UDP:90"] = map[string]interface{}{
			"Port": float64(90), "Protocol": "UDP", "TargetPort": float64(9090), "Status": "Bounded",
		}
		if deleted {
			delete(listeners, "TCP:80")
		}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	_, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	server := saeLoadBalancerNlbUnitProtocolServer(t, client)
	tcp := saeLoadBalancerNlbUnitTCPListener()
	udp := tcp
	udp.Protocol = types.StringValue("UDP")
	udp.Port = types.Int64Value(90)
	udp.TargetPort = types.Int64Value(9090)
	priorRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{tcp, udp}))
	planRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{udp}))
	resp, err := server.ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:     "alicloud_sae_load_balancer_nlb",
		PriorState:   saeLoadBalancerNlbUnitDynamic(t, objectType, priorRaw),
		PlannedState: saeLoadBalancerNlbUnitDynamic(t, objectType, planRaw),
		Config:       saeLoadBalancerNlbUnitDynamic(t, objectType, planRaw),
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange: %s", err)
	}
	for _, diagnostic := range resp.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("ApplyResourceChange: %s: %s", diagnostic.Summary, diagnostic.Detail)
		}
	}
	newState, err := resp.NewState.Unmarshal(objectType)
	if err != nil {
		t.Fatalf("decoding new state: %s", err)
	}
	var values map[string]tftypes.Value
	if err := newState.As(&values); err != nil {
		t.Fatalf("decoding new state attributes: %s", err)
	}
	var id string
	if err := values["id"].As(&id); err != nil {
		t.Fatalf("decoding new state id: %s", err)
	}
	if id != "app-test" {
		t.Fatalf("new state id = %q, want legacy plan id %q", id, "app-test")
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbRejectsEmptyZoneMappings(t *testing.T) {
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"Success": true}
	})
	_, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	zoneSet := saeLoadBalancerNlbUnitZoneSet(t, resourceSchema)
	emptyZoneSet, diags := types.SetValueFrom(context.Background(), zoneSet.ElementType(context.Background()), []saeLoadBalancerNlbUnitZoneMapping{})
	if diags.HasError() {
		t.Fatalf("building empty zone_mappings: %v", diags)
	}
	overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
	overrides["zone_mappings"] = saeLoadBalancerNlbUnitSetTerraformValue(t, emptyZoneSet)
	configRaw := saeLoadBalancerNlbTestValue(objectType, overrides)
	server := saeLoadBalancerNlbUnitProtocolServer(t, client)
	validated, err := server.ValidateResourceTypeConfig(context.Background(), &tfprotov5.ValidateResourceTypeConfigRequest{
		TypeName: "alicloud_sae_load_balancer_nlb",
		Config:   saeLoadBalancerNlbUnitDynamic(t, objectType, configRaw),
	})
	if err != nil {
		t.Fatalf("ValidateResourceTypeConfig: %s", err)
	}
	found := false
	for _, diagnostic := range validated.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError && diagnostic.Attribute != nil && strings.Contains(diagnostic.Attribute.String(), "zone_mappings") && strings.Contains(diagnostic.Detail, "at least 1") {
			found = true
		}
	}
	if !found {
		t.Fatalf("empty zone_mappings was not rejected: %v", validated.Diagnostics)
	}
	if len(recorder.requests) != 0 {
		t.Fatalf("empty zone_mappings reached cloud requests: %v", recorder.requests)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbUpdateRestoresAfterBindFailure(t *testing.T) {
	for _, test := range []struct {
		name              string
		rollbackBindFails bool
		wantTargetPort    interface{}
		wantContains      []string
	}{
		{name: "rollback restores previous listener", wantTargetPort: float64(8080), wantContains: []string{"InvalidParameter"}},
		{name: "rollback failure is retained", rollbackBindFails: true, wantTargetPort: float64(-1), wantContains: []string{"InvalidParameter", "RollbackFailed"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			boundTargetPort := float64(8080)
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				if method == http.MethodDelete {
					boundTargetPort = -1
					return http.StatusOK, map[string]interface{}{"Success": true}
				}
				if method == http.MethodPost && path == "/pop/v1/sam/app/nlb" {
					if strings.Contains(form.Get("Listeners"), "8081") {
						boundTargetPort = 8081
						return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "new listener rejected"}
					}
					if test.rollbackBindFails {
						return http.StatusBadRequest, map[string]interface{}{"Code": "RollbackFailed", "Message": "rollback rejected"}
					}
					boundTargetPort = 8080
					return http.StatusOK, map[string]interface{}{"Success": true}
				}
				if boundTargetPort < 0 {
					return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{})
				}
				return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(boundTargetPort)})
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			listener := saeLoadBalancerNlbUnitTCPListener()
			listener.TargetPort = types.Int64Value(8081)
			stateRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()}))
			planRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{listener}))
			resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
			r.Update(context.Background(), fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planRaw},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw},
			}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("BindNlb failure was not returned")
			}
			text := saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics)
			for _, expected := range append(test.wantContains, "Resource app-test BindNlb Failed", "SDK alibaba-cloud-sdk-go ERROR") {
				if !strings.Contains(text, expected) {
					t.Fatalf("diagnostics %q do not contain %q", text, expected)
				}
			}
			if !resp.State.Raw.Equal(stateRaw) {
				t.Fatalf("failed Update replaced prior state: got %v, want %v", resp.State.Raw, stateRaw)
			}
			if boundTargetPort != test.wantTargetPort {
				t.Fatalf("final listener target port = %v, want %v", boundTargetPort, test.wantTargetPort)
			}
			if calls := len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")); calls != 2 {
				t.Fatalf("UnbindNlb calls = %d, want 2", calls)
			}
			if calls := len(recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb")); calls != 2 {
				t.Fatalf("BindNlb calls = %d, want 2", calls)
			}
		})
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbCreateRejectsUnresolvedCertIds(t *testing.T) {
	for _, test := range []struct {
		name    string
		certIds types.String
	}{
		{name: "null", certIds: types.StringNull()},
		{name: "unknown", certIds: types.StringUnknown()},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				return http.StatusOK, map[string]interface{}{"Success": true}
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			listener := saeLoadBalancerNlbUnitTCPListener()
			listener.CertIds = test.certIds
			plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{listener}))}
			resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), "cert_ids") {
				t.Fatalf("unexpected Create diagnostics: %v", resp.Diagnostics)
			}
			if len(recorder.requests) != 0 {
				t.Fatalf("unresolved cert_ids reached cloud requests: %v", recorder.requests)
			}
		})
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbNetworkPlanModifiers(t *testing.T) {
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		return http.StatusInternalServerError, map[string]interface{}{"Code": "UnexpectedPlanRequest"}
	})
	_, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	server := saeLoadBalancerNlbUnitProtocolServer(t, client)
	tcp := saeLoadBalancerNlbUnitTCPListener()
	udp := tcp
	udp.Protocol = types.StringValue("UDP")
	udp.Port = types.Int64Value(90)
	udp.TargetPort = types.Int64Value(9090)

	priorRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{tcp}))
	proposedOverrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{tcp, udp})
	configOverrides := func(overrides map[string]tftypes.Value) map[string]tftypes.Value {
		result := make(map[string]tftypes.Value, len(overrides))
		for key, value := range overrides {
			result[key] = value
		}
		result["id"] = tftypes.NewValue(tftypes.String, nil)
		return result
	}
	omittedOverrides := configOverrides(proposedOverrides)
	omittedOverrides["address_type"] = tftypes.NewValue(tftypes.String, nil)
	zoneMappings := omittedOverrides["zone_mappings"]
	omittedOverrides["zone_mappings"] = tftypes.NewValue(zoneMappings.Type(), nil)

	changedAddressOverrides := configOverrides(proposedOverrides)
	changedAddressOverrides["address_type"] = tftypes.NewValue(tftypes.String, "Internet")
	changedZonesOverrides := configOverrides(proposedOverrides)
	zoneAttribute := resourceSchema.Attributes["zone_mappings"].(fwschema.SetAttribute)
	changedZones, diags := types.SetValueFrom(context.Background(), zoneAttribute.ElementType, []saeLoadBalancerNlbUnitZoneMapping{
		{VSwitchId: types.StringValue("vsw-test"), ZoneId: types.StringValue("cn-hangzhou-a")},
		{VSwitchId: types.StringValue("vsw-test-changed"), ZoneId: types.StringValue("cn-hangzhou-b")},
	})
	if diags.HasError() {
		t.Fatalf("building changed zone_mappings: %v", diags)
	}
	changedZonesOverrides["zone_mappings"] = saeLoadBalancerNlbUnitSetTerraformValue(t, changedZones)

	tests := []struct {
		name              string
		proposedOverrides map[string]tftypes.Value
		configOverrides   map[string]tftypes.Value
		wantReplace       string
		wantPreserved     bool
	}{
		{name: "omitted network values preserve state and update", proposedOverrides: proposedOverrides, configOverrides: omittedOverrides, wantPreserved: true},
		{name: "explicit unchanged network values update", proposedOverrides: proposedOverrides, configOverrides: configOverrides(proposedOverrides)},
		{name: "explicit address type change replaces", proposedOverrides: changedAddressOverrides, configOverrides: changedAddressOverrides, wantReplace: "address_type"},
		{name: "explicit zone mappings change replaces", proposedOverrides: changedZonesOverrides, configOverrides: changedZonesOverrides, wantReplace: "zone_mappings"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan, err := server.PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
				TypeName:         "alicloud_sae_load_balancer_nlb",
				PriorState:       saeLoadBalancerNlbUnitDynamic(t, objectType, priorRaw),
				ProposedNewState: saeLoadBalancerNlbUnitDynamic(t, objectType, saeLoadBalancerNlbTestValue(objectType, test.proposedOverrides)),
				Config:           saeLoadBalancerNlbUnitDynamic(t, objectType, saeLoadBalancerNlbTestValue(objectType, test.configOverrides)),
			})
			if err != nil {
				t.Fatalf("PlanResourceChange: %s", err)
			}
			for _, diagnostic := range plan.Diagnostics {
				if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
					t.Fatalf("PlanResourceChange: %s: %s", diagnostic.Summary, diagnostic.Detail)
				}
			}
			if test.wantReplace == "" && len(plan.RequiresReplace) != 0 {
				t.Fatalf("listener-only update requires replacement: %v", plan.RequiresReplace)
			}
			if test.wantReplace != "" {
				found := false
				for _, attributePath := range plan.RequiresReplace {
					if strings.Contains(attributePath.String(), test.wantReplace) {
						found = true
					}
				}
				if !found {
					t.Fatalf("replacement paths %v do not contain %q", plan.RequiresReplace, test.wantReplace)
				}
			}
			if test.wantPreserved {
				plannedState, err := plan.PlannedState.Unmarshal(objectType)
				if err != nil {
					t.Fatalf("decoding planned state: %s", err)
				}
				var planned, prior map[string]tftypes.Value
				if err := plannedState.As(&planned); err != nil {
					t.Fatalf("decoding planned attributes: %s", err)
				}
				if err := priorRaw.As(&prior); err != nil {
					t.Fatalf("decoding prior attributes: %s", err)
				}
				for _, attribute := range []string{"address_type", "zone_mappings"} {
					if !planned[attribute].Equal(prior[attribute]) {
						t.Fatalf("%s was not preserved: planned=%v prior=%v", attribute, planned[attribute], prior[attribute])
					}
				}
			}
		})
	}
	if len(recorder.requests) != 0 {
		t.Fatalf("planning reached cloud requests: %v", recorder.requests)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbCreateRejectsUnresolvedValuesBeforeRequests(t *testing.T) {
	listenerTests := []struct {
		name   string
		mutate func(*saeLoadBalancerNlbUnitListener)
	}{
		{name: "protocol", mutate: func(v *saeLoadBalancerNlbUnitListener) { v.Protocol = types.StringUnknown() }},
		{name: "port", mutate: func(v *saeLoadBalancerNlbUnitListener) { v.Port = types.Int64Unknown() }},
		{name: "target port", mutate: func(v *saeLoadBalancerNlbUnitListener) { v.TargetPort = types.Int64Unknown() }},
		{name: "cert ids", mutate: func(v *saeLoadBalancerNlbUnitListener) { v.CertIds = types.StringUnknown() }},
	}
	for _, test := range listenerTests {
		t.Run(test.name, func(t *testing.T) {
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedRequest"}
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			listener := saeLoadBalancerNlbUnitTCPListener()
			test.mutate(&listener)
			plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{listener}))}
			resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("unknown listener member was accepted")
			}
			if len(recorder.requests) != 0 {
				t.Fatalf("unknown listener member reached cloud requests: %v", recorder.requests)
			}
		})
	}
	zoneTests := []struct {
		name   string
		mutate func(*saeLoadBalancerNlbUnitZoneMapping)
	}{
		{name: "vswitch id", mutate: func(v *saeLoadBalancerNlbUnitZoneMapping) { v.VSwitchId = types.StringUnknown() }},
		{name: "zone id", mutate: func(v *saeLoadBalancerNlbUnitZoneMapping) { v.ZoneId = types.StringUnknown() }},
	}
	for _, test := range zoneTests {
		t.Run(test.name, func(t *testing.T) {
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedRequest"}
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
			zones := []saeLoadBalancerNlbUnitZoneMapping{
				{VSwitchId: types.StringValue("vsw-test"), ZoneId: types.StringValue("cn-hangzhou-a")},
				{VSwitchId: types.StringValue("vsw-test-2"), ZoneId: types.StringValue("cn-hangzhou-b")},
			}
			test.mutate(&zones[0])
			zoneAttribute := resourceSchema.Attributes["zone_mappings"].(fwschema.SetAttribute)
			zoneSet, diags := types.SetValueFrom(context.Background(), zoneAttribute.ElementType, zones)
			if diags.HasError() {
				t.Fatalf("building zone_mappings: %v", diags)
			}
			overrides["zone_mappings"] = saeLoadBalancerNlbUnitSetTerraformValue(t, zoneSet)
			plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, overrides)}
			resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("unknown zone member was accepted")
			}
			if len(recorder.requests) != 0 {
				t.Fatalf("unknown zone member reached cloud requests: %v", recorder.requests)
			}
		})
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbUpdateRejectsUnresolvedValuesBeforeRequests(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*saeLoadBalancerNlbUnitListener)
	}{
		{name: "protocol", mutate: func(v *saeLoadBalancerNlbUnitListener) { v.Protocol = types.StringUnknown() }},
		{name: "port", mutate: func(v *saeLoadBalancerNlbUnitListener) { v.Port = types.Int64Unknown() }},
		{name: "target port", mutate: func(v *saeLoadBalancerNlbUnitListener) { v.TargetPort = types.Int64Unknown() }},
		{name: "cert ids", mutate: func(v *saeLoadBalancerNlbUnitListener) { v.CertIds = types.StringUnknown() }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedRequest"}
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			stateRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()}))
			listener := saeLoadBalancerNlbUnitTCPListener()
			test.mutate(&listener)
			planRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{listener}))
			resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
			r.Update(context.Background(), fwresource.UpdateRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("unknown listener member was accepted")
			}
			if len(recorder.requests) != 0 {
				t.Fatalf("unknown listener member reached Describe/Unbind/Bind: %v", recorder.requests)
			}
		})
	}
	t.Run("zone member", func(t *testing.T) {
		client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
			return http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedRequest"}
		})
		r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
		stateRaw := saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()}))
		overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
		zoneAttribute := resourceSchema.Attributes["zone_mappings"].(fwschema.SetAttribute)
		zoneSet, diags := types.SetValueFrom(context.Background(), zoneAttribute.ElementType, []saeLoadBalancerNlbUnitZoneMapping{
			{VSwitchId: types.StringUnknown(), ZoneId: types.StringValue("cn-hangzhou-a")},
			{VSwitchId: types.StringValue("vsw-test-2"), ZoneId: types.StringValue("cn-hangzhou-b")},
		})
		if diags.HasError() {
			t.Fatalf("building zone_mappings: %v", diags)
		}
		overrides["zone_mappings"] = saeLoadBalancerNlbUnitSetTerraformValue(t, zoneSet)
		planRaw := saeLoadBalancerNlbTestValue(objectType, overrides)
		resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
		r.Update(context.Background(), fwresource.UpdateRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}, Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planRaw}}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("unknown zone member was accepted")
		}
		if len(recorder.requests) != 0 {
			t.Fatalf("unknown zone member reached Describe/Unbind/Bind: %v", recorder.requests)
		}
	})
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbCreateBindErrorRecoversIdentity(t *testing.T) {
	for _, test := range []struct {
		name           string
		describeStatus int
		describeBody   func() map[string]interface{}
		wantIdentity   bool
	}{
		{name: "accepted binding is visible", describeStatus: http.StatusOK, describeBody: func() map[string]interface{} {
			return saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(float64(8080))})
		}, wantIdentity: true},
		{name: "rejected binding is absent", describeStatus: http.StatusOK, describeBody: func() map[string]interface{} {
			return saeLoadBalancerNlbUnitData(map[string]interface{}{})
		}},
		{name: "unreadable binding outcome is preserved", describeStatus: http.StatusForbidden, describeBody: func() map[string]interface{} {
			return map[string]interface{}{"Code": "AuthenticationFailed", "Message": "readback unavailable"}
		}, wantIdentity: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				if method == http.MethodPost {
					return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "bind failed after submission"}
				}
				return test.describeStatus, test.describeBody()
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()}))}
			resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("BindNlb failure was not returned")
			}
			var id types.String
			resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("id"), &id)...)
			if got := id.ValueString() == "app-test:nlb-test"; got != test.wantIdentity {
				t.Fatalf("identity retained = %t, want %t; id=%q state=%v", got, test.wantIdentity, id.ValueString(), resp.State.Raw)
			}
			if len(recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb")) != 1 {
				t.Fatal("Create did not call BindNlb exactly once")
			}
			if len(recorder.captured(http.MethodGet, "/pop/v1/sam/app/nlb")) == 0 {
				t.Fatal("Create did not confirm the remote binding after the BindNlb error")
			}
		})
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbCreatePreBindFailureLeavesEmptyState(t *testing.T) {
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidLoadBalancerId.NotFound", "Message": "forced lookup failure"}
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
	overrides["address_type"] = tftypes.NewValue(tftypes.String, nil)
	zoneMappings := overrides["zone_mappings"]
	overrides["zone_mappings"] = tftypes.NewValue(zoneMappings.Type(), nil)
	plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, overrides)}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), "GetLoadBalancerAttribute") {
		t.Fatalf("unexpected Create diagnostics: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatalf("pre-bind failure wrote state: %v", resp.State.Raw)
	}
	if calls := len(recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb")); calls != 0 {
		t.Fatalf("BindNlb calls = %d, want 0", calls)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbCreateRetriesProvisioningNLB(t *testing.T) {
	nlbCalls := 0
	var tokens []string
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		if form.Get("Action") == "GetLoadBalancerAttribute" {
			nlbCalls++
			tokens = append(tokens, form.Get("ClientToken"))
			if nlbCalls == 1 {
				return http.StatusBadRequest, map[string]interface{}{"Code": "OperationFailed.GetXipFailed", "Message": "the load balancer is being created"}
			}
			return http.StatusOK, saeLoadBalancerNlbUnitNLB(2)
		}
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"Success": true}
		}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(float64(8080))})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
	overrides["address_type"] = tftypes.NewValue(tftypes.String, nil)
	zoneMappings := overrides["zone_mappings"]
	overrides["zone_mappings"] = tftypes.NewValue(zoneMappings.Type(), nil)
	plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, overrides)}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("retrying a provisioning NLB: %v", resp.Diagnostics)
	}
	if nlbCalls != 2 || len(tokens) != 2 || tokens[0] == "" || tokens[0] != tokens[1] {
		t.Fatalf("NLB calls = %d, ClientTokens = %v; want one retry with a stable token", nlbCalls, tokens)
	}
	var nlbRequests []saeLoadBalancerNlbCapturedRequest
	for _, request := range recorder.requests {
		if request.form.Get("Action") == "GetLoadBalancerAttribute" {
			nlbRequests = append(nlbRequests, request)
		}
	}
	if len(nlbRequests) != 2 {
		t.Fatalf("captured NLB requests = %d, want 2", len(nlbRequests))
	}
	for _, request := range nlbRequests {
		if request.query.Get("LoadBalancerId") != "" || request.body.Get("LoadBalancerId") != "nlb-test" || request.body.Get("RegionId") != "cn-hangzhou" {
			t.Fatalf("NLB request query/body mismatch: query=%v body=%v", request.query, request.body)
		}
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbCreateSendsKnownZeroPorts(t *testing.T) {
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		if method == http.MethodPost {
			return http.StatusOK, map[string]interface{}{"Success": true}
		}
		instance := saeLoadBalancerNlbUnitInstance(float64(0))
		instance["Listeners"] = map[string]interface{}{"TCP:0": map[string]interface{}{
			"Port": float64(0), "Protocol": "TCP", "TargetPort": float64(0), "Status": "Bounded",
		}}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	listener := saeLoadBalancerNlbUnitTCPListener()
	listener.Port = types.Int64Value(0)
	listener.TargetPort = types.Int64Value(0)
	plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{listener}))}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("creating with known zero ports: %v", resp.Diagnostics)
	}
	bindRequests := recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb")
	if len(bindRequests) != 1 || !strings.Contains(bindRequests[0].form.Get("Listeners"), `"Port":0`) || !strings.Contains(bindRequests[0].form.Get("Listeners"), `"TargetPort":0`) {
		t.Fatalf("known zero ports were not sent: %v", bindRequests)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbCreateValidatesConditionalZoneCount(t *testing.T) {
	for _, test := range []struct {
		name          string
		instanceZones int
		wantError     bool
	}{
		{name: "multi-zone NLB rejects one mapping", instanceZones: 2, wantError: true},
		{name: "single-zone NLB accepts one mapping", instanceZones: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				if form.Get("Action") == "GetLoadBalancerAttribute" {
					return http.StatusOK, saeLoadBalancerNlbUnitNLB(test.instanceZones)
				}
				if method == http.MethodPost {
					return http.StatusOK, map[string]interface{}{"Success": true}
				}
				return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(float64(8080))})
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
			zoneAttribute := resourceSchema.Attributes["zone_mappings"].(fwschema.SetAttribute)
			zoneSet, diags := types.SetValueFrom(context.Background(), zoneAttribute.ElementType, []saeLoadBalancerNlbUnitZoneMapping{{
				VSwitchId: types.StringValue("vsw-test"), ZoneId: types.StringValue("cn-hangzhou-a"),
			}})
			if diags.HasError() {
				t.Fatalf("building one zone mapping: %v", diags)
			}
			overrides["zone_mappings"] = saeLoadBalancerNlbUnitSetTerraformValue(t, zoneSet)
			plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, overrides)}
			resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
			if got := resp.Diagnostics.HasError(); got != test.wantError {
				t.Fatalf("Create error = %t, want %t; diagnostics=%v", got, test.wantError, resp.Diagnostics)
			}
			bindCalls := len(recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb"))
			if test.wantError {
				if !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), "at least two") || bindCalls != 0 {
					t.Fatalf("invalid zone count reached BindNlb or returned wrong error: diagnostics=%v calls=%d", resp.Diagnostics, bindCalls)
				}
			} else if bindCalls != 1 {
				t.Fatalf("single-zone BindNlb calls = %d, want 1", bindCalls)
			}
		})
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbCreateHonorsContextCancellation(t *testing.T) {
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		return http.StatusOK, map[string]interface{}{"Success": true}
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
	overrides["address_type"] = tftypes.NewValue(tftypes.String, nil)
	zoneMappings := overrides["zone_mappings"]
	overrides["zone_mappings"] = tftypes.NewValue(zoneMappings.Type(), nil)
	plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, overrides)}
	resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r.Create(ctx, fwresource.CreateRequest{Plan: plan}, &resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), "context canceled") {
		t.Fatalf("unexpected cancellation diagnostics: %v", resp.Diagnostics)
	}
	if len(recorder.requests) != 0 {
		t.Fatalf("cancelled Create reached cloud requests: %v", recorder.requests)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbReadToleratesUnbindingMissingTargetPort(t *testing.T) {
	instance := saeLoadBalancerNlbUnitInstance(nil)
	listener := instance["Listeners"].(map[string]interface{})["TCP:80"].(map[string]interface{})
	listener["Status"] = "Unbinding"
	client, _ := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()}))}
	resp := fwresource.ReadResponse{State: state}
	r.Read(context.Background(), fwresource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading an Unbinding listener without TargetPort: %v", resp.Diagnostics)
	}
	var listeners types.Set
	resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("listeners"), &listeners)...)
	if resp.Diagnostics.HasError() || len(listeners.Elements()) != 0 {
		t.Fatalf("unexpected listeners after refresh: diagnostics=%v listeners=%v", resp.Diagnostics, listeners)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbRejectsMalformedData(t *testing.T) {
	handler := func(method, path string, form url.Values) (int, interface{}) {
		if method == http.MethodPost && path == "/pop/v1/sam/app/nlb" {
			return http.StatusOK, map[string]interface{}{"Success": true}
		}
		return http.StatusOK, map[string]interface{}{"Data": "unexpected"}
	}
	t.Run("create wait returns an error and preserves identity", func(t *testing.T) {
		client, recorder := saeLoadBalancerNlbTestClient(t, handler)
		r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
		overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
		plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, overrides)}
		resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
		if !resp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), "$.Data") {
			t.Fatalf("unexpected create diagnostics: %v", resp.Diagnostics)
		}
		for attribute, expected := range map[string]string{"id": "app-test:nlb-test", "app_id": "app-test", "nlb_id": "nlb-test"} {
			var value types.String
			resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root(attribute), &value)...)
			if value.ValueString() != expected {
				t.Fatalf("%s = %q, want %q", attribute, value.ValueString(), expected)
			}
		}
		if len(recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb")) != 1 {
			t.Fatal("Create did not reach BindNlb exactly once")
		}
	})
	t.Run("read returns an error and keeps state", func(t *testing.T) {
		client, _ := saeLoadBalancerNlbTestClient(t, handler)
		r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
		state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()}))}
		resp := fwresource.ReadResponse{State: state}
		r.Read(context.Background(), fwresource.ReadRequest{State: state}, &resp)
		if !resp.Diagnostics.HasError() || resp.State.Raw.IsNull() {
			t.Fatalf("unexpected read result: diagnostics=%v raw=%v", resp.Diagnostics, resp.State.Raw)
		}
	})
	t.Run("delete returns an error without unbinding", func(t *testing.T) {
		client, recorder := saeLoadBalancerNlbTestClient(t, handler)
		r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
		state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()}))}
		var resp fwresource.DeleteResponse
		r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
		if !resp.Diagnostics.HasError() || len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")) != 0 {
			t.Fatalf("unexpected delete result: diagnostics=%v requests=%v", resp.Diagnostics, recorder.requests)
		}
	})
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbDeleteRecoversIdentity(t *testing.T) {
	newPartialState := func(t *testing.T, client *connectivity.AliyunClient) (fwresource.Resource, tfsdk.State) {
		r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
		state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, "app-test"),
		})}
		return r, state
	}
	t.Run("zero instances is already absent", func(t *testing.T) {
		client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
			return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{})
		})
		r, state := newPartialState(t, client)
		var resp fwresource.DeleteResponse
		r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
		if resp.Diagnostics.HasError() || len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")) != 0 {
			t.Fatalf("unexpected delete result: diagnostics=%v requests=%v", resp.Diagnostics, recorder.requests)
		}
	})
	t.Run("application not found is already absent", func(t *testing.T) {
		client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
			return http.StatusBadRequest, map[string]interface{}{"Code": "InvalidAppId.NotFound", "Message": "application not found"}
		})
		r, state := newPartialState(t, client)
		var resp fwresource.DeleteResponse
		r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
		if resp.Diagnostics.HasError() || len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")) != 0 {
			t.Fatalf("unexpected delete result: diagnostics=%v requests=%v", resp.Diagnostics, recorder.requests)
		}
	})
	t.Run("one instance recovers nlb id and unbinds", func(t *testing.T) {
		deleted := false
		client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
			if method == http.MethodDelete {
				deleted = true
				return http.StatusOK, map[string]interface{}{"Success": true}
			}
			instance := saeLoadBalancerNlbUnitInstance(float64(8080))
			if deleted {
				instance["Listeners"] = map[string]interface{}{}
			}
			return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-recovered": instance})
		})
		r, state := newPartialState(t, client)
		var resp fwresource.DeleteResponse
		r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("deleting with a recoverable identity: %v", resp.Diagnostics)
		}
		requests := recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")
		if len(requests) != 1 {
			t.Fatalf("UnbindNlb calls = %d, want 1", len(requests))
		}
		for key, expected := range map[string]string{"AppId": "app-test", "NlbId": "nlb-recovered", "Protocol": "TCP", "Port": "80"} {
			if actual := requests[0].form.Get(key); actual != expected {
				t.Fatalf("%s = %q, want %q", key, actual, expected)
			}
		}
	})
	t.Run("multiple instances require an explicit identity", func(t *testing.T) {
		client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
			return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{
				"nlb-one": saeLoadBalancerNlbUnitInstance(float64(8080)),
				"nlb-two": saeLoadBalancerNlbUnitInstance(float64(8080)),
			})
		})
		r, state := newPartialState(t, client)
		var resp fwresource.DeleteResponse
		r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
		if !resp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), "2 NLB instances") {
			t.Fatalf("unexpected delete diagnostics: %v", resp.Diagnostics)
		}
		if len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")) != 0 {
			t.Fatal("Delete issued UnbindNlb without a unique identity")
		}
	})
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbDeleteWaitsForTransitionalListener(t *testing.T) {
	describeCalls := 0
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"Success": true}
		}
		describeCalls++
		if describeCalls == 1 {
			return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(float64(8080))})
		}
		instance := saeLoadBalancerNlbUnitInstance(nil)
		listeners := instance["Listeners"].(map[string]interface{})
		listeners["TCP:80"].(map[string]interface{})["Status"] = "Unbinding"
		if describeCalls > 2 {
			instance["Listeners"] = map[string]interface{}{}
		}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, map[string]tftypes.Value{
		"id":     tftypes.NewValue(tftypes.String, "app-test"),
		"app_id": tftypes.NewValue(tftypes.String, "app-test"),
		"nlb_id": tftypes.NewValue(tftypes.String, "nlb-test"),
	})}
	var resp fwresource.DeleteResponse
	r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("deleting a transitional listener without TargetPort: %v", resp.Diagnostics)
	}
	if describeCalls != 3 || len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")) != 1 {
		t.Fatalf("unexpected request sequence: describes=%d requests=%v", describeCalls, recorder.requests)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbDeleteWaitsForEntryUnbindingWithoutDelete(t *testing.T) {
	describeCalls := 0
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		describeCalls++
		instance := saeLoadBalancerNlbUnitInstance(nil)
		listeners := instance["Listeners"].(map[string]interface{})
		listeners["TCP:80"].(map[string]interface{})["Status"] = "Unbinding"
		if describeCalls > 2 {
			instance["Listeners"] = map[string]interface{}{}
		}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, map[string]tftypes.Value{
		"id":     tftypes.NewValue(tftypes.String, "app-test"),
		"app_id": tftypes.NewValue(tftypes.String, "app-test"),
		"nlb_id": tftypes.NewValue(tftypes.String, "nlb-test"),
	})}
	var resp fwresource.DeleteResponse
	r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("deleting an entry Unbinding listener: %v", resp.Diagnostics)
	}
	if describeCalls != 3 {
		t.Fatalf("Delete returned before the entry Unbinding listener disappeared: describes=%d", describeCalls)
	}
	if calls := len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")); calls != 0 {
		t.Fatalf("UnbindNlb calls for an already-unbinding listener = %d, want 0", calls)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbDeleteRetainsErrorWhenVerificationSeesUnbinding(t *testing.T) {
	describeCalls := 0
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"Success": false, "Code": "InternalError", "Message": "unbind failed"}
		}
		describeCalls++
		instance := saeLoadBalancerNlbUnitInstance(float64(8080))
		if describeCalls == 2 {
			listener := instance["Listeners"].(map[string]interface{})["TCP:80"].(map[string]interface{})
			listener["Status"] = "Unbinding"
			delete(listener, "TargetPort")
		}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, map[string]tftypes.Value{
		"id":     tftypes.NewValue(tftypes.String, "app-test"),
		"app_id": tftypes.NewValue(tftypes.String, "app-test"),
		"nlb_id": tftypes.NewValue(tftypes.String, "nlb-test"),
	})}
	var resp fwresource.DeleteResponse
	r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
	text := saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics)
	if !resp.Diagnostics.HasError() || !strings.Contains(text, "InternalError") || !strings.Contains(text, "unbind failed") {
		t.Fatalf("Unbind failure was not retained after an Unbinding verification read: %v", resp.Diagnostics)
	}
	if describeCalls != 2 || len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")) != 1 {
		t.Fatalf("unexpected request sequence: describes=%d requests=%v", describeCalls, recorder.requests)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbDeleteVerifiesFailedUnbind(t *testing.T) {
	tests := []struct {
		name          string
		secondStatus  int
		secondBody    func() interface{}
		wantError     bool
		wantCalls     int
		errorContains []string
	}{
		{name: "listener still present", secondStatus: http.StatusOK, secondBody: func() interface{} {
			return saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(float64(8080))})
		}, wantError: true, errorContains: []string{"InternalError"}},
		{name: "failed status after first unbind is retried", secondStatus: http.StatusOK, secondBody: func() interface{} {
			instance := saeLoadBalancerNlbUnitInstance(float64(8080))
			listener := instance["Listeners"].(map[string]interface{})["TCP:80"].(map[string]interface{})
			listener["Status"] = "Failed"
			delete(listener, "TargetPort")
			return saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
		}, wantError: true, wantCalls: 2, errorContains: []string{"after one recovery attempt"}},
		{name: "listener absent", secondStatus: http.StatusOK, secondBody: func() interface{} {
			instance := saeLoadBalancerNlbUnitInstance(float64(8080))
			instance["Listeners"] = map[string]interface{}{}
			return saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
		}},
		{name: "application not found", secondStatus: http.StatusBadRequest, secondBody: func() interface{} {
			return map[string]interface{}{"Code": "InvalidAppId.NotFound", "Message": "application not found"}
		}},
		{name: "describe error is retained", secondStatus: http.StatusBadRequest, secondBody: func() interface{} {
			return map[string]interface{}{"Code": "Forbidden.RAM", "Message": "describe denied"}
		}, wantError: true, errorContains: []string{"InternalError", "describe denied", "TCP:80", "app-test"}},
		{name: "malformed listeners are retained", secondStatus: http.StatusOK, secondBody: func() interface{} {
			return saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": map[string]interface{}{"Listeners": "unexpected"}})
		}, wantError: true, errorContains: []string{"InternalError", "Listeners"}},
		{name: "malformed listener entry is retained", secondStatus: http.StatusOK, secondBody: func() interface{} {
			return saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": map[string]interface{}{"Listeners": map[string]interface{}{"TCP:80": "unexpected"}}})
		}, wantError: true, errorContains: []string{"InternalError", "unexpected type string"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			describeCalls := 0
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				if method == http.MethodDelete {
					if test.name == "failed status after first unbind is retried" {
						return http.StatusOK, map[string]interface{}{"Success": true}
					}
					return http.StatusOK, map[string]interface{}{"Success": false, "Code": "InternalError", "Message": "unbind failed"}
				}
				describeCalls++
				if describeCalls == 1 {
					return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": saeLoadBalancerNlbUnitInstance(float64(8080))})
				}
				return test.secondStatus, test.secondBody()
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, map[string]tftypes.Value{
				"id":     tftypes.NewValue(tftypes.String, "app-test"),
				"app_id": tftypes.NewValue(tftypes.String, "app-test"),
				"nlb_id": tftypes.NewValue(tftypes.String, "nlb-test"),
			})}
			var resp fwresource.DeleteResponse
			r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() != test.wantError {
				t.Fatalf("delete error = %v, want %v: %v", resp.Diagnostics.HasError(), test.wantError, resp.Diagnostics)
			}
			text := saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics)
			for _, expected := range test.errorContains {
				if !strings.Contains(text, expected) {
					t.Fatalf("diagnostics %q do not contain %q", text, expected)
				}
			}
			wantCalls := test.wantCalls
			if wantCalls == 0 {
				wantCalls = 1
			}
			if len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")) != wantCalls {
				t.Fatalf("UnbindNlb calls = %d, want %d", len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")), wantCalls)
			}
		})
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbDeleteRetriesTransientFailedUnbind(t *testing.T) {
	describeCalls := 0
	client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
		if method == http.MethodDelete {
			return http.StatusOK, map[string]interface{}{"Success": true}
		}
		describeCalls++
		instance := saeLoadBalancerNlbUnitInstance(float64(8080))
		if describeCalls == 2 {
			listener := instance["Listeners"].(map[string]interface{})["TCP:80"].(map[string]interface{})
			listener["Status"] = "Failed"
			delete(listener, "TargetPort")
		}
		if describeCalls > 2 {
			return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{})
		}
		return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
	})
	r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
	state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, map[string]tftypes.Value{
		"id":     tftypes.NewValue(tftypes.String, "app-test"),
		"app_id": tftypes.NewValue(tftypes.String, "app-test"),
		"nlb_id": tftypes.NewValue(tftypes.String, "nlb-test"),
	})}
	var resp fwresource.DeleteResponse
	r.Delete(context.Background(), fwresource.DeleteRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("deleting after one transient Failed status: %v", resp.Diagnostics)
	}
	if calls := len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")); calls != 2 {
		t.Fatalf("UnbindNlb calls = %d, want 2", calls)
	}
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbPortResponseValidation(t *testing.T) {
	for _, test := range []struct {
		name       string
		port       interface{}
		targetPort interface{}
		contains   string
	}{
		{name: "missing target port", targetPort: nil, contains: "TargetPort"},
		{name: "malformed target port", targetPort: "not-a-number", contains: "TargetPort"},
		{name: "fractional target port", targetPort: 0.5, contains: "TargetPort"},
		{name: "negative target port", targetPort: -1, contains: "TargetPort"},
		{name: "out of range target port", targetPort: 70000, contains: "TargetPort"},
		{name: "overflowing target port", targetPort: 1e100, contains: "TargetPort"},
		{name: "fractional port", port: 80.9, targetPort: 8080, contains: "Port"},
		{name: "out of range port", port: 70000, targetPort: 8080, contains: "Port"},
	} {
		t.Run(test.name, func(t *testing.T) {
			instance := saeLoadBalancerNlbUnitInstance(test.targetPort)
			if test.port != nil {
				listeners := instance["Listeners"].(map[string]interface{})
				listeners["TCP:80"].(map[string]interface{})["Port"] = test.port
			}
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()}))}
			resp := fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan.Raw}}
			r.Update(context.Background(), fwresource.UpdateRequest{Plan: plan, State: tfsdk.State{Schema: resourceSchema, Raw: plan.Raw}}, &resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), test.contains) {
				t.Fatalf("unexpected update diagnostics: %v", resp.Diagnostics)
			}
			if len(recorder.captured(http.MethodDelete, "/pop/v1/sam/app/nlb")) != 0 || len(recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb")) != 0 {
				t.Fatal("malformed listener ports triggered a binding write")
			}
		})
	}
	t.Run("legal zero is preserved", func(t *testing.T) {
		instance := saeLoadBalancerNlbUnitInstance(float64(0))
		listeners := instance["Listeners"].(map[string]interface{})
		listener := listeners["TCP:80"].(map[string]interface{})
		listener["Port"] = float64(0)
		delete(listeners, "TCP:80")
		listeners["TCP:0"] = listener
		client, _ := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
			return http.StatusOK, saeLoadBalancerNlbUnitData(map[string]interface{}{"nlb-test": instance})
		})
		r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
		configured := saeLoadBalancerNlbUnitTCPListener()
		configured.Port = types.Int64Value(0)
		configured.TargetPort = types.Int64Value(0)
		state := tfsdk.State{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{configured}))}
		resp := fwresource.ReadResponse{State: state}
		r.Read(context.Background(), fwresource.ReadRequest{State: state}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("reading a legal zero TargetPort: %v", resp.Diagnostics)
		}
		var value types.Set
		resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("listeners"), &value)...)
		var actual []saeLoadBalancerNlbUnitListener
		resp.Diagnostics.Append(value.ElementsAs(context.Background(), &actual, false)...)
		if resp.Diagnostics.HasError() || len(actual) != 1 || actual[0].TargetPort.ValueInt64() != 0 {
			t.Fatalf("unexpected listener state: listeners=%v diagnostics=%v", actual, resp.Diagnostics)
		}
	})
}

// lintignore: R001
func TestUnitSaeLoadBalancerNlbRejectsInvalidZoneMappings(t *testing.T) {
	tests := []struct {
		name     string
		zones    interface{}
		contains string
	}{
		{name: "wrong collection type", zones: "unexpected", contains: "ZoneMappings"},
		{name: "invalid element", zones: []interface{}{"unexpected", map[string]interface{}{"VSwitchId": "vsw-test", "ZoneId": "cn-hangzhou-a"}}, contains: "unexpected type string"},
		{name: "missing vswitch", zones: []interface{}{map[string]interface{}{"ZoneId": "cn-hangzhou-a"}}, contains: "VSwitchId"},
		{name: "missing zone", zones: []interface{}{map[string]interface{}{"VSwitchId": "vsw-test"}}, contains: "ZoneId"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, recorder := saeLoadBalancerNlbTestClient(t, func(method, path string, form url.Values) (int, interface{}) {
				if path == "/" {
					return http.StatusOK, map[string]interface{}{"AddressType": "Intranet", "ZoneMappings": test.zones}
				}
				return http.StatusOK, map[string]interface{}{"Success": true}
			})
			r, resourceSchema, objectType := saeLoadBalancerNlbUnitResource(t, client)
			overrides := saeLoadBalancerNlbUnitOverrides(t, resourceSchema, []saeLoadBalancerNlbUnitListener{saeLoadBalancerNlbUnitTCPListener()})
			attribute := resourceSchema.Attributes["zone_mappings"].(fwschema.SetAttribute)
			overrides["zone_mappings"] = saeLoadBalancerNlbUnitSetTerraformValue(t, types.SetNull(attribute.ElementType))
			plan := tfsdk.Plan{Schema: resourceSchema, Raw: saeLoadBalancerNlbTestValue(objectType, overrides)}
			resp := fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Create(context.Background(), fwresource.CreateRequest{Plan: plan}, &resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(saeLoadBalancerNlbUnitDiagnosticsText(resp.Diagnostics), test.contains) {
				t.Fatalf("unexpected create diagnostics: %v", resp.Diagnostics)
			}
			if len(recorder.captured(http.MethodPost, "/pop/v1/sam/app/nlb")) != 0 {
				t.Fatal("invalid zone mappings reached BindNlb")
			}
		})
	}
}
