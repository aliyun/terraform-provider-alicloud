package esa_test

// collection-order: bypass client_ca_certificate_hostnames -- pre-existing stock TypeList unchanged by this change; this PR only adds computed serial_number and fingerprint_sha256, and the generated cases do not exercise a reorder
import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Esa ClientCaCertificate. >>> Resource test cases, automatically generated.
// Case resource_ClientCaCertificate_set_test 12003
func TestAccAliCloudEsaClientCaCertificate_basic12003(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_client_ca_certificate.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudEsaClientCaCertificateMap12003)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaClientCaCertificate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccesa%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudEsaClientCaCertificateBasicDependence12003)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":     "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"certificate": testEsaClientCaCertificateExampleDomain,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"site_id":     acctest.CHECKSET,
						"certificate": testEsaClientCaCertificateExampleDomainState,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"client_ca_certificate_hostnames": []string{
						"test1.${data.alicloud_esa_sites.default.sites.0.site_name}", "test2.${data.alicloud_esa_sites.default.sites.0.site_name}", "test3.${data.alicloud_esa_sites.default.sites.0.site_name}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"client_ca_certificate_hostnames.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"client_ca_certificate_hostnames": []string{
						"test3.${data.alicloud_esa_sites.default.sites.0.site_name}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"client_ca_certificate_hostnames.#": "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"client_ca_certificate_hostnames": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"client_ca_certificate_hostnames.#": "0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"client_ca_certificate_hostnames": []string{
						"test1.${data.alicloud_esa_sites.default.sites.0.site_name}", "test2.${data.alicloud_esa_sites.default.sites.0.site_name}", "test3.${data.alicloud_esa_sites.default.sites.0.site_name}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"client_ca_certificate_hostnames.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func TestAccAliCloudEsaClientCaCertificate_basic12003_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_client_ca_certificate.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudEsaClientCaCertificateMap12003)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaClientCaCertificate")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccesa%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudEsaClientCaCertificateBasicDependence12003)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"client_ca_cert_name": name,
					"site_id":             "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"client_ca_certificate_hostnames": []string{
						"test1.${data.alicloud_esa_sites.default.sites.0.site_name}", "test2.${data.alicloud_esa_sites.default.sites.0.site_name}", "test3.${data.alicloud_esa_sites.default.sites.0.site_name}"},
					"certificate": testEsaClientCaCertificateExampleDomain,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"client_ca_cert_name":               name,
						"site_id":                           acctest.CHECKSET,
						"client_ca_certificate_hostnames.#": "3",
						"certificate":                       testEsaClientCaCertificateExampleDomainState,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudEsaClientCaCertificateMap12003 = map[string]string{
	"status":             acctest.CHECKSET,
	"create_time":        acctest.CHECKSET,
	"client_ca_cert_id":  acctest.CHECKSET,
	"fingerprint_sha256": acctest.CHECKSET,
	"serial_number":      acctest.CHECKSET,
}

func AliCloudEsaClientCaCertificateBasicDependence12003(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}
`, name)
}

// Test Esa ClientCaCertificate. <<< Resource test cases, automatically generated.

// generated by https://www.ssleye.com/ssltool/self_sign.html
const testEsaClientCaCertificate = `-----BEGIN CERTIFICATE-----\nMIIDLDCCAhSgAwIBAgIUbW7alHwt3HICHGVsLkqpW9Cd4oIwDQYJKoZIhvcNAQEL\nBQAwLjEQMA4GA1UEAwwHdGVzdC1jYTENMAsGA1UECgwEdGVzdDELMAkGA1UEBhMC\nQ04wHhcNMjYwNjAxMDMyMzEzWhcNMzYwNTI5MDMyMzEzWjAuMRAwDgYDVQQDDAd0\nZXN0LWNhMQ0wCwYDVQQKDAR0ZXN0MQswCQYDVQQGEwJDTjCCASIwDQYJKoZIhvcN\nAQEBBQADggEPADCCAQoCggEBAJvUEYwZodySRvwKaHVFgJsGe85tXYDzcHMlBS/7\n904+hVg/zPn3W83vlGHg0S9TUjDDYz+mx9XtGqbVTLNsnAFw6jnPvg6LoK3BE6fN\nT/muS4tkVN7zfKekC6RIPqpDoZEAVfXNzIdg31WdRhfDsUZ7ZgseTsh/o+0ophq/\nz8MwlLd0PYJJNQx+lvmBsBaqXKZ15+TXN4WwZ4Y0euXrX5uCd/eU+KrtsultZb/5\nF1yGR7ON2QCeYe0F1Csi+mdfuniipBtt4evtGRFRkTewzLPSoo8R/IokO50vtfl7\nNTTlwVw+N777PJZF5j0XdjGWtlxL98XpxkugpXSzsWUAewMCAwEAAaNCMEAwDwYD\nVR0TAQH/BAUwAwEB/zAOBgNVHQ8BAf8EBAMCAYYwHQYDVR0OBBYEFIPFTEjW2zDy\nKmmsULjCisAJyu9QMA0GCSqGSIb3DQEBCwUAA4IBAQCSbwv8pOa1Tmv3eUCju4lW\n09JIYAE+H6n3tYRCwao0UdJ69c8yyNVVzbYf/3IbYBPs73OwW8sk3kKlZAHaPcUF\nFsCixLskgWKrJyCcK+sCt0c8JC+GeBHmJcncaq0E7XzxNB5R0KY2w6S7KCjeK1G9\niNsxvAVqNpISuHByd1LNKOT5S1niUx9Yd9eQTCcXEzZnE8Y2tf+gkUPjG9+5kxKL\nXHT3Choi7HjUYmwduKpV7wOAJdlBuyHegBii2xzRhdSriqffbqfczy9D5XSC6Q+w\nyF2ugGWW1IXF10DkMH3ixzbdGTohIUHpRZea3ELKhshMEo6ZqIhCLG3dv1kyeRG+\n-----END CERTIFICATE-----`

// Self-signed test CA (basicConstraints CA:TRUE, keyCertSign/cRLSign) valid until 2036.
const testEsaClientCaCertificateExampleDomain = `-----BEGIN CERTIFICATE-----\nMIIDJTCCAg2gAwIBAgIUUhe46tf/qg33aiqrt6Kb8YZUZDcwDQYJKoZIhvcNAQEL\nBQAwOjELMAkGA1UEBhMCQ04xDTALBgNVBAoMBDExMjMxHDAaBgNVBAMME2V4YW1w\nbGUtdGVzdDEyMy5jb20wHhcNMjYxMjA1MTMwODM2WhcNMzYxMjAyMTMwODM2WjA6\nMQswCQYDVQQGEwJDTjENMAsGA1UECgwEMTEyMzEcMBoGA1UEAwwTZXhhbXBsZS10\nZXN0MTIzLmNvbTCCASIwDQYJKoZIhvcNAQEBBQADggEPADCCAQoCggEBALYtlGdo\n05jFv+gMUonOXdX3xFNEzrDIvOdod2mGPYrih5nZtLntYJAD5jVSHW68D9fu4Ipy\ncBv3PIpc/pYsX4XbzJVIPwKz4Inh0yjtB47j+kzypbWSU1t8GH+IyTA/mqPI56It\n43D08vWcZFf7eD5KbjBAMsFXN6lPOrL1fUjzeX4zgUUwJR0CFkECi6Ro32oHFN+Z\n1wF84JFuyJSvylhuMyegJmjX4h4IG59Tn95XxPEXVfFCxBrjgKFvC/DZW5kDbXm/\n2wMbqTHE/MD0ND4Y7watG0zwHpEfYLi8potaEOm2spD58PJFuu56nRbLQONKPLnc\nWCgjlixDlZcs/qMCAwEAAaMjMCEwDwYDVR0TAQH/BAUwAwEB/zAOBgNVHQ8BAf8E\nBAMCAQYwDQYJKoZIhvcNAQELBQADggEBAG8LNqSoDuj3ksChLdIJFmUIPsPjuJ+K\nS/c1RP3e2ko9GPqUtXjgV+ri+nI8SLK2uoZfVrfQnvm/wC1IklL1VizeCCA+UqSX\nhIOmJPKeDZrYu+LZ6OMJ6NcsGtY1toEkRKxjZ/DpjD+M3IAUEBsTjVzEdlt70170\nT7ZSfaHQitlpLwkxPzFGjI3WmAtK2Gs9FowXSb/qpBnn+b8PWuM4nqCUfoMTpNDH\n9PBD8tIvlNVNC5n/G3MOLyOVzYLtA3KUoos+3ywekkSaTBLi//qnTmFm49YfJNFz\n3IGAFqlNcFI6noVGD/13vXaV1T8REcMh7jcTdQoHVIGFVUv7x7UdfBE=\n-----END CERTIFICATE-----`

var testEsaClientCaCertificateExampleDomainState = strings.ReplaceAll(testEsaClientCaCertificateExampleDomain, "\\n", "\n")
