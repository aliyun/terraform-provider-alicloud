package nlb_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptrace"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nlb"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass certificate_ids -- pre-existing attribute outside this change; CreateListener supports at most one server certificate, so a two-member reorder cannot be applied
// collection-order: bypass ca_certificate_ids -- pre-existing attribute outside this change; CreateListener supports at most one CA certificate, so a two-member reorder cannot be applied

func TestAccAliCloudNlbListener_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol":      "TCP",
					"listener_port":          "80",
					"listener_description":   "${var.name}",
					"load_balancer_id":       "${alicloud_nlb_load_balancer.default.id}",
					"server_group_id":        "${alicloud_nlb_server_group.default.id}",
					"idle_timeout":           "900",
					"proxy_protocol_enabled": "true",
					"sec_sensor_enabled":     "true",
					"cps":                    "10000",
					"mss":                    "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_protocol":      "TCP",
						"listener_port":          "80",
						"listener_description":   name,
						"load_balancer_id":       acctest.CHECKSET,
						"server_group_id":        acctest.CHECKSET,
						"idle_timeout":           "900",
						"proxy_protocol_enabled": "true",
						"sec_sensor_enabled":     "true",
						"cps":                    "10000",
						"mss":                    "0",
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
				Config: AlicloudNlbListenerBasicDependence0NoPreserve(name) + `
resource "alicloud_nlb_listener" "default" {
  listener_protocol      = "TCP"
  listener_port          = "80"
  listener_description   = var.name
  load_balancer_id       = alicloud_nlb_load_balancer.default.id
  server_group_id        = alicloud_nlb_server_group.default.id
  idle_timeout           = "800"
  proxy_protocol_enabled = true
  sec_sensor_enabled     = true
  cps                    = "10000"
  mss                    = "0"
}
`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_protocol":      "TCP",
						"listener_port":          "80",
						"listener_description":   name,
						"load_balancer_id":       acctest.CHECKSET,
						"server_group_id":        acctest.CHECKSET,
						"idle_timeout":           "800",
						"proxy_protocol_enabled": "true",
						"sec_sensor_enabled":     "true",
						"cps":                    "10000",
						"mss":                    "0",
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

func TestAccAliCloudNlbListener_TCPSSL(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", "cn-hangzhou", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependenceTCPSSL)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.NLBSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol":      "TCPSSL",
					"listener_port":          "1883",
					"security_policy_id":     "tls_cipher_policy_1_0",
					"listener_description":   "${var.name}",
					"load_balancer_id":       "${alicloud_nlb_load_balancer.default.id}",
					"server_group_id":        "${alicloud_nlb_server_group.default.id}",
					"idle_timeout":           "900",
					"certificate_ids":        []string{"${local.certificate_id}"},
					"proxy_protocol_enabled": "true",
					"sec_sensor_enabled":     "true",
					"alpn_enabled":           "true",
					"alpn_policy":            "HTTP2Optional",
					"cps":                    "10000",
					"mss":                    "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_protocol":      "TCPSSL",
						"listener_port":          "1883",
						"security_policy_id":     "tls_cipher_policy_1_0",
						"listener_description":   name,
						"load_balancer_id":       acctest.CHECKSET,
						"server_group_id":        acctest.CHECKSET,
						"idle_timeout":           "900",
						"certificate_ids.#":      "1",
						"alpn_policy":            "HTTP2Optional",
						"proxy_protocol_enabled": "true",
						"sec_sensor_enabled":     "true",
						"alpn_enabled":           "true",
						"cps":                    "10000",
						"mss":                    "0",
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

var AlicloudNlbListenerMap0 = map[string]string{}

func AlicloudNlbListenerBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_nlb_zones" "default" {}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}
data "alicloud_resource_manager_resource_groups" "default" {}
resource "alicloud_vswitch" "default_1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 200)
  zone_id      = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}
resource "alicloud_vswitch" "default_2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 201)
  zone_id      = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}
locals {
  zone_id_1    = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_id_1 = alicloud_vswitch.default_1.id
  zone_id_2    = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_id_2 = alicloud_vswitch.default_2.id
}
resource "alicloud_nlb_load_balancer" "default" {
  load_balancer_name = var.name
  resource_group_id  = data.alicloud_resource_manager_resource_groups.default.ids.0
  load_balancer_type = "Network"
  address_type       = "Internet"
  address_ip_version = "Ipv4"
  tags               = {
    Created = "tfTestAcc0"
    For     = "Tftestacc 0"
  }
  vpc_id = alicloud_vpc.default.id
  zone_mappings {
    vswitch_id = local.vswitch_id_1
    zone_id    = local.zone_id_1
  }
  zone_mappings {
    vswitch_id = local.vswitch_id_2
    zone_id    = local.zone_id_2
  }
}

resource "alicloud_nlb_server_group" "default" {
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  server_group_name = var.name
  server_group_type = "Instance"
  vpc_id            = alicloud_vpc.default.id
  scheduler         = "Wrr"
  protocol          = "TCP"
  health_check {
	health_check_url =           "/test/index.html"
	health_check_domain =       "tf-testAcc.com"
    health_check_enabled         = true
    health_check_type            = "TCP"
    health_check_connect_port    = 0
    healthy_threshold            = 2
    unhealthy_threshold          = 2
    health_check_connect_timeout = 5
    health_check_interval        = 10
    http_check_method            = "GET"
    health_check_http_code       = ["http_2xx", "http_3xx", "http_4xx"]
  }
  connection_drain           = true
  connection_drain_timeout   = 60
  preserve_client_ip_enabled = true
  tags = {
    Created = "TF"
  }
  address_ip_version = "Ipv4"
}
`, name)
}

func AlicloudNlbListenerBasicDependence0NoPreserve(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_nlb_zones" "default" {}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}
data "alicloud_resource_manager_resource_groups" "default" {}
resource "alicloud_vswitch" "default_1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 200)
  zone_id      = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}
resource "alicloud_vswitch" "default_2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 201)
  zone_id      = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}
locals {
  zone_id_1    = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_id_1 = alicloud_vswitch.default_1.id
  zone_id_2    = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_id_2 = alicloud_vswitch.default_2.id
}
resource "alicloud_nlb_load_balancer" "default" {
  load_balancer_name = var.name
  resource_group_id  = data.alicloud_resource_manager_resource_groups.default.ids.0
  load_balancer_type = "Network"
  address_type       = "Internet"
  address_ip_version = "Ipv4"
  tags               = {
    Created = "tfTestAcc0"
    For     = "Tftestacc 0"
  }
  vpc_id = alicloud_vpc.default.id
  zone_mappings {
    vswitch_id = local.vswitch_id_1
    zone_id    = local.zone_id_1
  }
  zone_mappings {
    vswitch_id = local.vswitch_id_2
    zone_id    = local.zone_id_2
  }
}

resource "alicloud_nlb_server_group" "default" {
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  server_group_name = var.name
  server_group_type = "Instance"
  vpc_id            = alicloud_vpc.default.id
  scheduler         = "Wrr"
  protocol          = "TCP"
  health_check {
	health_check_url =           "/test/index.html"
	health_check_domain =       "tf-testAcc.com"
    health_check_enabled         = true
    health_check_type            = "TCP"
    health_check_connect_port    = 0
    healthy_threshold            = 2
    unhealthy_threshold          = 2
    health_check_connect_timeout = 5
    health_check_interval        = 10
    http_check_method            = "GET"
    health_check_http_code       = ["http_2xx", "http_3xx", "http_4xx"]
  }
  connection_drain           = true
  connection_drain_timeout   = 60
  preserve_client_ip_enabled = false
  tags = {
    Created = "TF"
  }
  address_ip_version = "Ipv4"
}
`, name)
}

func AlicloudNlbListenerBasicDependenceTCPSSL(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_nlb_zones" "default" {}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}
data "alicloud_resource_manager_resource_groups" "default" {}
resource "alicloud_vswitch" "default_1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 200)
  zone_id      = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}
resource "alicloud_vswitch" "default_2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 201)
  zone_id      = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}


	resource "alicloud_ssl_certificates_service_certificate" "default" {
  		certificate_name = var.name
  		cert             = <<EOF
-----BEGIN CERTIFICATE-----
MIID1zCCAr+gAwIBAgIRAOrWWz1qmkcSg90JDHjuzFwwDQYJKoZIhvcNAQELBQAw
XjELMAkGA1UEBhMCQ04xDjAMBgNVBAoTBU15U1NMMSswKQYDVQQLEyJNeVNTTCBU
ZXN0IFJTQSAtIEZvciB0ZXN0IHVzZSBvbmx5MRIwEAYDVQQDEwlNeVNTTC5jb20w
HhcNMjQxMTI2MDczNjA4WhcNMjkxMTI1MDczNjA4WjAgMQswCQYDVQQGEwJDTjER
MA8GA1UEAxMIdGVzdC5jb20wggEiMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIB
AQDa7HDGbQ1Km0f4ZaFzYbjVN0q8KkvZ+oQUd4naGOZnlH5k0XFwmjg+TWf88YX3
5IF8c45/rXrTWucPLg7FeqR96Wq9HZEmzEhs6VG031V9Hqa32saRScCOAyhiW7Hj
OWf6BZveuxbZNbgQCR59QzX4CeAIC68xavIDAy3wcTAH9cIkD71BxEPJGGR7BIVH
9DcWXaMAnJqQfrkth0xHBjflZABHAI0wPYPfaw8fd9DRkMYOIkfjwrrcL5IvhI1u
D3wdHJQWA2vR8hjoU4dHiJLbUtQ+xV1UGVkF67CpQ6LDjSQdX7xlZ7WJMc/7dCJ9
a7tr0ZTwq4/3KSgcRvm62oGvAgMBAAGjgc0wgcowDgYDVR0PAQH/BAQDAgWgMB0G
A1UdJQQWMBQGCCsGAQUFBwMBBggrBgEFBQcDAjAfBgNVHSMEGDAWgBQogSYF0TQa
P8FzD7uTzxUcPwO/fzBjBggrBgEFBQcBAQRXMFUwIQYIKwYBBQUHMAGGFWh0dHA6
Ly9vY3NwLm15c3NsLmNvbTAwBggrBgEFBQcwAoYkaHR0cDovL2NhLm15c3NsLmNv
bS9teXNzbHRlc3Ryc2EuY3J0MBMGA1UdEQQMMAqCCHRlc3QuY29tMA0GCSqGSIb3
DQEBCwUAA4IBAQAxPOlK5WBA9kITzxYyjqe/YvWzfMlsmj0yvpyHrPeZf7HZTTFz
ebYkzrHL8ZLyOHBhag0nL7Poj6ek98NoXTuCYCi8LspdadapOeYQzLce3beu/frk
sqU0A6WLHG9Ol9yUDMCX7xvLoAY/LDrcOM3Z87C/u/ykB4wKfFN2XfR3EZx3PQqw
sV77LOnyQixB4FMHpHlKuDoUkSN9uvxwEPOeGnLZXm96hPsjPwk1bDM8qerNPpVI
CwJ6kNuZ2eLz2Umqu2Gh3l4aADdIwxRY1OOjjZNut8STosABKWVGIwQbbAdRPQze
qHZ05oVTjFy9L1DAzhQ5Zn3oUjLl5KW4tYBA
-----END CERTIFICATE-----
EOF
  		key              = <<EOF
-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA2uxwxm0NSptH+GWhc2G41TdKvCpL2fqEFHeJ2hjmZ5R+ZNFx
cJo4Pk1n/PGF9+SBfHOOf61601rnDy4OxXqkfelqvR2RJsxIbOlRtN9VfR6mt9rG
kUnAjgMoYlux4zln+gWb3rsW2TW4EAkefUM1+AngCAuvMWryAwMt8HEwB/XCJA+9
QcRDyRhkewSFR/Q3Fl2jAJyakH65LYdMRwY35WQARwCNMD2D32sPH3fQ0ZDGDiJH
48K63C+SL4SNbg98HRyUFgNr0fIY6FOHR4iS21LUPsVdVBlZBeuwqUOiw40kHV+8
ZWe1iTHP+3QifWu7a9GU8KuP9ykoHEb5utqBrwIDAQABAoIBAQCErEfIKOymKybZ
pZXLnAxswt563FMtngGPecZEM1TmrvpOVROffwbY0wZTJ3fd/FBwwIM6Y0MNdYiU
DYCMM0AewmeahqGh1qmJv3hx2eswMXQt9driz8RvDADcYt+SagbWYbHNsKovJrwO
k8gzd5jsYeewWIxqsXpLUxDzJ1VJbIqoHgkrirRRPo0onpixPWeA0RbElSwjwIUw
y43cC4WF8N7wot3cTST8yeKM8ujtqpN22ZtKnbkHTd03vnwQTMeUMJeDQmSmY5aJ
yFr7yw/Z66+7Amh6pkWhzZSDHsjI4y/S3CCdpwFlMA7ID590umJB6HFxWsmVacSe
MSs2vIJZAoGBAOiecPH1HVDQqH6PcrN/X9E3pDKSyAj+nHsVDGIZsie9f5g/qA0A
tcJtQLS0CzrpMTLsAnsfdh2T7Lg6pYFz5jnOUyMjOImAEbCtgvqBxqgFea//OhdP
8s/RmxKIAenBsk7Wbwx8/KPhbZLUNe8OnILVHDfS6kLSa49Iu+4UvrpNAoGBAPDt
mky5MMHKdHwbqxPo9jYrz1m3gqqIvv+VihO4t/DE6t2Zg43ctfFm1BVEDSwPjYs/
YV69KfVrVRUnzMZVdtHZ/dBK784YTY0OujemoaIzMKFIL8tbJFldVv2IgB+IelTX
e675hVdHjNUqZhHwccd8X6d/8icohZw62SNHb/HrAoGBAN1HSt1/c6Gau42Y212Q
fw9ARLuvEQYtXaFfxmXTV7uh8axccXndAQmwb+r1kfE6PojYJQwGQ4+jVX1ynFnm
bEz0zfUQ3gk+gJV2mK+/n7/ZZYZb3WCrtqimFUOtiVRZ40pHhV91zcX+/QK9R4je
d1elbbBUvG9QRu0IHW0+4qfJAoGAOmlQvIM1l/ZOsXw/yO71KoMKnXTJYDERJYQK
2ucw6VXEn39FjtJQ5jsI9jLugp0usvDl2YNBNfgUw7FHi1pTGWOhjqtsYmov+x/z
8+QZUerZQnDu7X2mXWgs3AEJFxwOlJ09pllmg5ecRF4oKvdBjpzP0BtMCURgyFTY
Kh56vIsCgYBMbneMvFY6PCESKIAXj16BF4lqYVXFqHVoxyfxIuVlAy3TMNwxvpbS
yDETk05Ux9yNES0WyTb1SWVG1o1wXc0dnDXCwJqLC1tzJUNUSD1AYvktoNIFErcN
gs3ercrzBTX5ezORPj9ErRAPrSq+V3z1Lge5Gl+EqgDvAfnknww75w==
-----END RSA PRIVATE KEY-----
EOF
	}

locals {
  zone_id_1    = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_id_1 = alicloud_vswitch.default_1.id
  zone_id_2    = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_id_2 = alicloud_vswitch.default_2.id
  certificate_id         = join("", [alicloud_ssl_certificates_service_certificate.default.id, "-%s"])
}
resource "alicloud_nlb_load_balancer" "default" {
  load_balancer_name = var.name
  resource_group_id  = data.alicloud_resource_manager_resource_groups.default.ids.0
  load_balancer_type = "Network"
  address_type       = "Internet"
  address_ip_version = "Ipv4"
  tags               = {
    Created = "tfTestAcc0"
    For     = "Tftestacc 0"
  }
  vpc_id = alicloud_vpc.default.id
  zone_mappings {
    vswitch_id = local.vswitch_id_1
    zone_id    = local.zone_id_1
  }
  zone_mappings {
    vswitch_id = local.vswitch_id_2
    zone_id    = local.zone_id_2
  }
  # Deleting the listener pushes the LB into "configuring"; the LB delete API
  # rejects while the LB is still configuring. Wait before LB destroy so the
  # LB exits configuring and the delete call succeeds.
  provisioner "local-exec" {
    when    = destroy
    command = "sleep 120"
  }
}
resource "alicloud_nlb_server_group" "default" {
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  server_group_name = var.name
  server_group_type = "Instance"
  vpc_id            = alicloud_vpc.default.id
  scheduler         = "Wrr"
  protocol          = "TCP"
  preserve_client_ip_enabled = false
  health_check {
	health_check_url =           "/test/index.html"
	health_check_domain =       "tf-testAcc.com"
    health_check_enabled         = true
    health_check_type            = "TCP"
    health_check_connect_port    = 0
    healthy_threshold            = 2
    unhealthy_threshold          = 2
    health_check_connect_timeout = 5
    health_check_interval        = 10
    http_check_method            = "GET"
    health_check_http_code       = ["http_2xx", "http_3xx", "http_4xx"]
  }
  tags = {
    Created = "TF"
  }
  address_ip_version = "Ipv4"
}
`, name, "cn-hangzhou")
}

func TestAccAliCloudNlbListener_basic1(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence1)
	listenerId := ""
	checkListenerId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("%s is not present in state", resourceId)
		}
		if listenerId == "" {
			listenerId = rs.Primary.ID
			return nil
		}
		if rs.Primary.ID != listenerId {
			return fmt.Errorf("listener ID changed from %s to %s", listenerId, rs.Primary.ID)
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol":      "TCP",
					"listener_port":          "80",
					"load_balancer_id":       "${alicloud_nlb_load_balancer.default.id}",
					"server_group_id":        "${alicloud_nlb_server_group.default.0.id}",
					"proxy_protocol_enabled": "true",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"listener_protocol":      "TCP",
						"listener_port":          "80",
						"load_balancer_id":       acctest.CHECKSET,
						"server_group_id":        acctest.CHECKSET,
						"proxy_protocol_enabled": "true",
						"proxy_protocol_config.0.proxy_protocol_config_private_link_ep_id_enabled":  "true",
						"proxy_protocol_config.0.proxy_protocol_config_private_link_eps_id_enabled": "false",
						"proxy_protocol_config.0.proxy_protocol_config_vpc_id_enabled":              "false",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_description":   "${var.name}_update",
					"proxy_protocol_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"listener_description":   name + "_update",
						"proxy_protocol_enabled": "false",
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
					"cps":                    "0",
					"proxy_protocol_enabled": "true",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_private_link_ep_id_enabled":  "true",
							"proxy_protocol_config_vpc_id_enabled":              "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"cps":                    "0",
						"proxy_protocol_enabled": "true",
						"proxy_protocol_config.0.proxy_protocol_config_private_link_ep_id_enabled":  "true",
						"proxy_protocol_config.0.proxy_protocol_config_private_link_eps_id_enabled": "false",
						"proxy_protocol_config.0.proxy_protocol_config_vpc_id_enabled":              "false",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_private_link_ep_id_enabled":  "true",
							"proxy_protocol_config_vpc_id_enabled":              "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"proxy_protocol_config.0.proxy_protocol_config_private_link_ep_id_enabled":  "true",
						"proxy_protocol_config.0.proxy_protocol_config_private_link_eps_id_enabled": "false",
						"proxy_protocol_config.0.proxy_protocol_config_vpc_id_enabled":              "true",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "true",
							"proxy_protocol_config_private_link_ep_id_enabled":  "true",
							"proxy_protocol_config_vpc_id_enabled":              "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"proxy_protocol_config.0.proxy_protocol_config_private_link_ep_id_enabled":  "true",
						"proxy_protocol_config.0.proxy_protocol_config_private_link_eps_id_enabled": "true",
						"proxy_protocol_config.0.proxy_protocol_config_vpc_id_enabled":              "true",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "true",
							"proxy_protocol_config_private_link_ep_id_enabled":  "true",
							"proxy_protocol_config_vpc_id_enabled":              "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "true",
							"proxy_protocol_config_private_link_ep_id_enabled":  "true",
							"proxy_protocol_config_vpc_id_enabled":              "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
				Check:    checkListenerId,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mss": "1000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mss": "1000",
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
					"server_group_id": "${alicloud_nlb_server_group.default.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_id": acctest.CHECKSET,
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
					"idle_timeout": "800",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"idle_timeout": "800",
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
					"status": "Stopped",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "true",
							"proxy_protocol_config_private_link_ep_id_enabled":  "true",
							"proxy_protocol_config_vpc_id_enabled":              "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Stopped",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "true",
							"proxy_protocol_config_private_link_ep_id_enabled":  "true",
							"proxy_protocol_config_vpc_id_enabled":              "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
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
					"proxy_protocol_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proxy_protocol_enabled": "true",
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
					"sec_sensor_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sec_sensor_enabled": "true",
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

var AlicloudNlbListenerMap1 = map[string]string{}

func AlicloudNlbListenerBasicDependence1(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_nlb_zones" "default" {}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}
data "alicloud_resource_manager_resource_groups" "default" {}
resource "alicloud_vswitch" "default_1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 200)
  zone_id      = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}
resource "alicloud_vswitch" "default_2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 201)
  zone_id      = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}
locals {
  zone_id_1    = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_id_1 = alicloud_vswitch.default_1.id
  zone_id_2    = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_id_2 = alicloud_vswitch.default_2.id
}
resource "alicloud_nlb_load_balancer" "default" {
  load_balancer_name = var.name
  resource_group_id  = data.alicloud_resource_manager_resource_groups.default.ids.0
  load_balancer_type = "Network"
  address_type       = "Internet"
  address_ip_version = "Ipv4"
  tags               = {
    Created = "tfTestAcc0"
    For     = "Tftestacc 0"
  }
  vpc_id = alicloud_vpc.default.id
  zone_mappings {
    vswitch_id = local.vswitch_id_1
    zone_id    = local.zone_id_1
  }
  zone_mappings {
    vswitch_id = local.vswitch_id_2
    zone_id    = local.zone_id_2
  }
}
resource "alicloud_nlb_server_group" "default" {
  count = 2
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  server_group_name = var.name
  server_group_type = "Instance"
  vpc_id            = alicloud_vpc.default.id
  scheduler         = "Wrr"
  protocol          = "TCP"
  health_check {
	health_check_url =           "/test/index.html"
	health_check_domain =       "tf-testAcc.com"
    health_check_enabled         = true
    health_check_type            = "TCP"
    health_check_connect_port    = 0
    healthy_threshold            = 2
    unhealthy_threshold          = 2
    health_check_connect_timeout = 5
    health_check_interval        = 10
    http_check_method            = "GET"
    health_check_http_code       = ["http_2xx", "http_3xx", "http_4xx"]
  }
  connection_drain           = true
  connection_drain_timeout   = 60
  preserve_client_ip_enabled = true
  tags = {
    Created = "TF"
  }
  address_ip_version = "Ipv4"
}
resource "alicloud_nlb_listener" "omitted" {
  listener_protocol      = "TCP"
  listener_port          = 81
  load_balancer_id       = alicloud_nlb_load_balancer.default.id
  server_group_id        = alicloud_nlb_server_group.default.0.id
  proxy_protocol_enabled = true
  proxy_protocol_config {
    proxy_protocol_config_private_link_eps_id_enabled = false
    proxy_protocol_config_vpc_id_enabled              = false
  }
}
`, name)
}

// lintignore: R001

func TestAccAliCloudNlbListener_basic4673(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap4673)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence4673)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":  "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":   "${alicloud_nlb_server_group.sg1.id}",
					"listener_protocol": "UDP",
					"listener_port":     "100",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":  acctest.CHECKSET,
						"server_group_id":   acctest.CHECKSET,
						"listener_protocol": "UDP",
						"listener_port":     "100",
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
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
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
					"certificate_ids": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"certificate_ids.#": "0",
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
					"listener_description": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_description": "test",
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
					"ca_certificate_ids": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ca_certificate_ids.#": "0",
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
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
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
					"server_group_id": "${alicloud_nlb_server_group.sg1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_id": acctest.CHECKSET,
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
					"server_group_id": "${alicloud_nlb_server_group.sg2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_id": acctest.CHECKSET,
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
					"listener_description": "testupdate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_description": "testupdate",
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
					"load_balancer_id":     "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":      "${alicloud_nlb_server_group.sg1.id}",
					"listener_protocol":    "UDP",
					"certificate_ids":      []string{},
					"listener_description": "test",
					"listener_port":        "100",
					"ca_certificate_ids":   []string{},
					"status":               "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":     acctest.CHECKSET,
						"server_group_id":      acctest.CHECKSET,
						"listener_protocol":    "UDP",
						"certificate_ids.#":    "0",
						"listener_description": "test",
						"listener_port":        "100",
						"ca_certificate_ids.#": "0",
						"status":               "Running",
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
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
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
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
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
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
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

var AlicloudNlbListenerMap4673 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudNlbListenerBasicDependence4673(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_nlb_zones" "default" {}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}
data "alicloud_resource_manager_resource_groups" "default" {}
resource "alicloud_vswitch" "default_1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 200)
  zone_id      = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}

resource "alicloud_vswitch" "default_2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 201)
  zone_id      = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}
locals {
  zone_id_1    = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_id_1 = alicloud_vswitch.default_1.id
  zone_id_2    = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_id_2 = alicloud_vswitch.default_2.id
}

resource "alicloud_nlb_load_balancer" "nlb" {
  zone_mappings {
    vswitch_id = local.vswitch_id_1
    zone_id    = local.zone_id_1
  }
  zone_mappings {
    vswitch_id = local.vswitch_id_2
    zone_id    = local.zone_id_2
  }
  load_balancer_type = "Network"
  vpc_id             = alicloud_vpc.default.id
  address_type       = "Internet"
  address_ip_version = "Ipv4"
}

resource "alicloud_nlb_server_group" "sg1" {
  scheduler = "Wrr"
  health_check {
  }
  server_group_type = "Instance"
  vpc_id            = alicloud_vpc.default.id
  protocol          = "UDP"
  server_group_name = var.name

  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}

resource "alicloud_nlb_server_group" "sg2" {
  scheduler = "Wrr"
  health_check {
  }
  server_group_type = "Instance"
  vpc_id            = alicloud_vpc.default.id
  protocol          = "UDP"
  server_group_name = var.name

  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}


`, name)
}

// Case 4675

func TestAccAliCloudNlbListener_basic4675(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap4675)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence4675)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":     "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":      "${alicloud_nlb_server_group.sg2.id}",
					"listener_protocol":    "TCP",
					"certificate_ids":      []string{},
					"listener_description": "testupdate",
					"ca_certificate_ids":   []string{},
					"status":               "Running",
					"start_port":           "1",
					"cps":                  "0",
					"idle_timeout":         "900",
					"mss":                  "1500",
					"end_port":             "65535",
					"listener_port":        "0",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":  acctest.CHECKSET,
						"server_group_id":   acctest.CHECKSET,
						"listener_protocol": "TCP",
						"listener_port":     "0",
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
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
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
					"certificate_ids": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"certificate_ids.#": "0",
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
					"listener_description": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_description": "test",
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
					"ca_certificate_ids": []string{},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ca_certificate_ids.#": "0",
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
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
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
					"cps": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cps": "1",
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
					"idle_timeout": "800",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"idle_timeout": "800",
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
					"mss": "100",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mss": "100",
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
					"proxy_protocol_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proxy_protocol_enabled": "true",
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
					"sec_sensor_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sec_sensor_enabled": "true",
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
					"server_group_id": "${alicloud_nlb_server_group.sg1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_id": acctest.CHECKSET,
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
					"server_group_id": "${alicloud_nlb_server_group.sg2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_id": acctest.CHECKSET,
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
					"listener_description": "testupdate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_description": "testupdate",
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
					"cps": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cps": "0",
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
					"idle_timeout": "900",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"idle_timeout": "900",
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
					"mss": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mss": "1500",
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
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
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
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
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
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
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
					"load_balancer_id":       "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":        "${alicloud_nlb_server_group.sg1.id}",
					"listener_protocol":      "TCP",
					"certificate_ids":        []string{},
					"listener_description":   "test",
					"ca_certificate_ids":     []string{},
					"status":                 "Running",
					"start_port":             "1",
					"cps":                    "1",
					"idle_timeout":           "800",
					"mss":                    "100",
					"end_port":               "65535",
					"proxy_protocol_enabled": "true",
					"sec_sensor_enabled":     "true",
					"listener_port":          "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":       acctest.CHECKSET,
						"server_group_id":        acctest.CHECKSET,
						"listener_protocol":      "TCP",
						"certificate_ids.#":      "0",
						"listener_description":   "test",
						"ca_certificate_ids.#":   "0",
						"status":                 "Running",
						"start_port":             "1",
						"cps":                    "1",
						"idle_timeout":           "800",
						"mss":                    "100",
						"end_port":               "65535",
						"proxy_protocol_enabled": "true",
						"sec_sensor_enabled":     "true",
						"listener_port":          "0",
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
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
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
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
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
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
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

var AlicloudNlbListenerMap4675 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudNlbListenerBasicDependence4675(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_nlb_zones" "default" {}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}
data "alicloud_resource_manager_resource_groups" "default" {}
resource "alicloud_vswitch" "default_1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 200)
  zone_id      = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}

resource "alicloud_vswitch" "default_2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 201)
  zone_id      = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}
locals {
  zone_id_1    = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_id_1 = alicloud_vswitch.default_1.id
  zone_id_2    = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_id_2 = alicloud_vswitch.default_2.id
}

resource "alicloud_nlb_load_balancer" "nlb" {
  zone_mappings {
    vswitch_id = local.vswitch_id_1
    zone_id    = local.zone_id_1
  }
  zone_mappings {
    vswitch_id = local.vswitch_id_2
    zone_id    = local.zone_id_2
  }
  load_balancer_type = "Network"
  vpc_id             = alicloud_vpc.default.id
  address_type       = "Internet"
  address_ip_version = "Ipv4"
}

resource "alicloud_nlb_server_group" "sg1" {
  scheduler = "Wrr"
  health_check {
  }
  server_group_type = "Instance"
  vpc_id            = alicloud_vpc.default.id
  any_port_enabled  = true
  protocol          = "TCP"
  server_group_name = var.name

  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}

resource "alicloud_nlb_server_group" "sg2" {
  scheduler = "Wrr"
  health_check {
  }
  server_group_type = "Instance"
  vpc_id            = alicloud_vpc.default.id
  any_port_enabled  = true
  protocol          = "TCP"
  server_group_name = var.name

  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}


`, name)
}

// Case 4683

func TestAccAliCloudNlbListener_basic4683(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap4683)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", "cn-hangzhou", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence4683WithBackend)
	var clientCertificate tls.Certificate
	listenerId := ""
	checkListenerId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("%s is not present in state", resourceId)
		}
		if listenerId == "" {
			listenerId = rs.Primary.ID
			return nil
		}
		if rs.Primary.ID != listenerId {
			return fmt.Errorf("listener ID changed from %s to %s", listenerId, rs.Primary.ID)
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccNlbListenerCaCertificate(t, name)
			clientCertificate = testAccNlbListenerClientCertificate(t, testAccNlbListenerClientCN)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ca_enabled":             "true",
					"load_balancer_id":       "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":        "${alicloud_nlb_server_group.sg1.id}",
					"listener_protocol":      "TCPSSL",
					"listener_port":          "0",
					"start_port":             "1",
					"end_port":               "65535",
					"certificate_ids":        []string{"${local.certificate_id}"},
					"ca_certificate_ids":     []string{"${local.ca_certificate_id}"},
					"proxy_protocol_enabled": "true",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "false",
							"proxy_protocol_config_cn_id_enabled":               "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"load_balancer_id":       acctest.CHECKSET,
						"server_group_id":        acctest.CHECKSET,
						"listener_protocol":      "TCPSSL",
						"listener_port":          "0",
						"start_port":             "1",
						"end_port":               "65535",
						"certificate_ids.#":      "1",
						"ca_certificate_ids.#":   "1",
						"ca_enabled":             "true",
						"proxy_protocol_enabled": "true",
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled": "false",
					}),
					testAccCheckNlbListenerCnIdEffect(&clientCertificate, ""),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_description": "${var.name}_cn_id_true",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "false",
							"proxy_protocol_config_cn_id_enabled":               "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"listener_description": name + "_cn_id_true",
						"ca_enabled":           "true",
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled": "true",
					}),
					testAccCheckNlbListenerCnIdEffect(&clientCertificate, testAccNlbListenerClientCN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "true",
							"proxy_protocol_config_cn_id_enabled":               "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"proxy_protocol_config.0.proxy_protocol_config_vpc_id_enabled": "true",
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled":  "true",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"proxy_protocol_config.0.proxy_protocol_config_vpc_id_enabled": "false",
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled":  "true",
					}),
					testAccCheckNlbListenerCnIdEffect(&clientCertificate, testAccNlbListenerClientCN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "false",
							"proxy_protocol_config_cn_id_enabled":               "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled": "false",
					}),
					testAccCheckNlbListenerCnIdEffect(&clientCertificate, ""),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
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
					"ca_enabled":             "false",
					"ca_certificate_ids":     []string{},
					"proxy_protocol_enabled": "true",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_ep_id_enabled":  "true",
							"proxy_protocol_config_private_link_eps_id_enabled": "true",
						},
					},
					"certificate_ids": []string{"${local.certificate_update_id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkListenerId,
					testAccCheck(map[string]string{
						"certificate_ids.#":    "1",
						"ca_certificate_ids.#": "0",
						"ca_enabled":           "false",
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled": "false",
						"proxy_protocol_enabled": "true",
						"proxy_protocol_config.0.proxy_protocol_config_private_link_ep_id_enabled":  "true",
						"proxy_protocol_config.0.proxy_protocol_config_private_link_eps_id_enabled": "true",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_description": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_description": "test",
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
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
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
					"cps": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cps": "1",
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
					"idle_timeout": "800",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"idle_timeout": "800",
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
					"mss": "100",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mss": "100",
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
					"proxy_protocol_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proxy_protocol_enabled": "true",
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
					"sec_sensor_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sec_sensor_enabled": "true",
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
					"security_policy_id": "tls_cipher_policy_1_0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_policy_id": "tls_cipher_policy_1_0",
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
					"alpn_enabled": "true",
					"alpn_policy":  "HTTP1Only",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alpn_enabled": "true",
						"alpn_policy":  "HTTP1Only",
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
					"alpn_policy": "HTTP1Only",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"alpn_policy": "HTTP1Only",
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
					"server_group_id": "${alicloud_nlb_server_group.sg1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_id": acctest.CHECKSET,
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
					"server_group_id": "${alicloud_nlb_server_group.sg2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_id": acctest.CHECKSET,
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
					"listener_description": "testupdate",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_description": "testupdate",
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
					"cps": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cps": "0",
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
					"idle_timeout": "900",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"idle_timeout": "900",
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
					"mss": "1500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mss": "1500",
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
					"security_policy_id": "tls_cipher_policy_1_2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_policy_id": "tls_cipher_policy_1_2",
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"alpn_policy": "HTTP2Preferred",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"alpn_policy": "HTTP2Preferred",
			//		}),
			//	),
			//},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"ca_enabled": "true",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"ca_enabled": "true",
			//		}),
			//	),
			//},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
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
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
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
					"load_balancer_id":       "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":        "${alicloud_nlb_server_group.sg1.id}",
					"listener_protocol":      "TCPSSL",
					"certificate_ids":        []string{"${local.certificate_id}"},
					"listener_description":   "test",
					"status":                 "Running",
					"start_port":             "1",
					"cps":                    "1",
					"idle_timeout":           "800",
					"mss":                    "100",
					"end_port":               "65535",
					"proxy_protocol_enabled": "true",
					"sec_sensor_enabled":     "true",
					"listener_port":          "0",
					"security_policy_id":     "tls_cipher_policy_1_0",
					"alpn_enabled":           "true",
					"alpn_policy":            "HTTP1Only",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":       acctest.CHECKSET,
						"server_group_id":        acctest.CHECKSET,
						"listener_protocol":      "TCPSSL",
						"certificate_ids.#":      "1",
						"listener_description":   "test",
						"status":                 "Running",
						"start_port":             "1",
						"cps":                    "1",
						"idle_timeout":           "800",
						"mss":                    "100",
						"end_port":               "65535",
						"proxy_protocol_enabled": "true",
						"sec_sensor_enabled":     "true",
						"listener_port":          "0",
						"security_policy_id":     "tls_cipher_policy_1_0",
						"alpn_enabled":           "true",
						"alpn_policy":            "HTTP1Only",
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
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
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
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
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
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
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

var AlicloudNlbListenerMap4683 = map[string]string{
	"status": acctest.CHECKSET,
}

func testAccNlbListenerPagedObjects(readPage func(page, pageSize int) ([]map[string]interface{}, int, error)) ([]map[string]interface{}, error) {
	const pageSize = 100
	objects := []map[string]interface{}{}
	for page := 1; ; page++ {
		pageObjects, total, err := readPage(page, pageSize)
		if err != nil {
			return nil, err
		}
		if total < 0 {
			return nil, fmt.Errorf("negative total %d on page %d", total, page)
		}
		objects = append(objects, pageObjects...)
		if page*pageSize >= total {
			return objects, nil
		}
		if len(pageObjects) == 0 {
			return nil, fmt.Errorf("page %d is empty before the reported total %d", page, total)
		}
	}
}

func TestUnitAlicloudNlbListenerWarehousePagination(t *testing.T) {
	t.Run("page two hit", func(t *testing.T) {
		calls := 0
		objects, err := testAccNlbListenerPagedObjects(func(page, pageSize int) ([]map[string]interface{}, int, error) {
			calls++
			if page == 1 {
				return make([]map[string]interface{}, pageSize), 101, nil
			}
			return []map[string]interface{}{{"InstanceId": "owned-on-page-two"}}, 101, nil
		})
		if err != nil || len(objects) != 101 || calls != 2 {
			t.Fatalf("unexpected pagination result: objects=%d calls=%d err=%v", len(objects), calls, err)
		}
		if objects[100]["InstanceId"] != "owned-on-page-two" {
			t.Fatalf("page-two object was not retained: %v", objects[100])
		}
	})
	t.Run("exhausted not found", func(t *testing.T) {
		objects, err := testAccNlbListenerPagedObjects(func(page, pageSize int) ([]map[string]interface{}, int, error) {
			return nil, 0, nil
		})
		if err != nil || len(objects) != 0 {
			t.Fatalf("unexpected empty pagination result: objects=%v err=%v", objects, err)
		}
	})
	t.Run("empty page before total is an error", func(t *testing.T) {
		if _, err := testAccNlbListenerPagedObjects(func(page, pageSize int) ([]map[string]interface{}, int, error) {
			return nil, 101, nil
		}); err == nil {
			t.Fatal("expected an empty-page consistency error")
		}
	})
}

const testAccNlbListenerCaCertificatePEM = `-----BEGIN CERTIFICATE-----
MIIC/TCCAeWgAwIBAgIUelrAmlHy9juIwzWR5o7l5HhDR9EwDQYJKoZIhvcNAQEL
BQAwJjEXMBUGA1UEAwwOdGYtdGVzdC1ubGItY2ExCzAJBgNVBAYTAkNOMB4XDTI2
MTIyMDA4NTUyNVoXDTM2MTIxNzA4NTUyNVowJjEXMBUGA1UEAwwOdGYtdGVzdC1u
bGItY2ExCzAJBgNVBAYTAkNOMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKC
AQEA2uxwxm0NSptH+GWhc2G41TdKvCpL2fqEFHeJ2hjmZ5R+ZNFxcJo4Pk1n/PGF
9+SBfHOOf61601rnDy4OxXqkfelqvR2RJsxIbOlRtN9VfR6mt9rGkUnAjgMoYlux
4zln+gWb3rsW2TW4EAkefUM1+AngCAuvMWryAwMt8HEwB/XCJA+9QcRDyRhkewSF
R/Q3Fl2jAJyakH65LYdMRwY35WQARwCNMD2D32sPH3fQ0ZDGDiJH48K63C+SL4SN
bg98HRyUFgNr0fIY6FOHR4iS21LUPsVdVBlZBeuwqUOiw40kHV+8ZWe1iTHP+3Qi
fWu7a9GU8KuP9ykoHEb5utqBrwIDAQABoyMwITAPBgNVHRMBAf8EBTADAQH/MA4G
A1UdDwEB/wQEAwIBBjANBgkqhkiG9w0BAQsFAAOCAQEAaX3xqjkdMgOgNqJG/a+u
5pGJETQ06ColqGDQ4WLx2LvNxBSHHQp+rPYijjZfH4odpTQX7t1SR3vRyQ+WevtB
fsRzgEwLeFUuQpMp/UlNzE76gP+UJscEIm5XrLQIFWtmGrV1sTeho3BDTU+8O0nP
x1vkf7d6234rRzcQS8b8B5klukNLDOgez2RhJMSWnpl+MFFvfCwhxPymZhVgzDlU
2ogu2P2U/GlrYoJvv8zvcEfXHY+6TTrPOvy7LctiAR0NXu8naL686T9UGTWMCaMZ
WQohB6AIlXZazu+g6QgHVHp8PR0K55fgI5vVbcgEIgVX+FqvYWnTOfAkMZGMg0kp
mg==
-----END CERTIFICATE-----
`

func testAccNlbListenerCaCertificate(t *testing.T, name string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	fixtureProvider := sdkv2.Provider()
	raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": os.Getenv("ALICLOUD_REGION")})
	if diagnostics := fixtureProvider.Configure(ctx, raw); diagnostics.HasError() {
		t.Fatalf("configuring the provider for the NLB CA fixture: %v", diagnostics)
	}
	cloudClient, ok := fixtureProvider.Meta().(*client.AliyunClient)
	if !ok || cloudClient == nil {
		t.Fatal("configuring the provider for the NLB CA fixture returned no Alibaba Cloud client")
	}
	warehouseName := fmt.Sprintf("%s-%d", name, time.Now().UnixNano())

	objectList := func(response map[string]interface{}, field string) ([]map[string]interface{}, error) {
		value, ok := response[field]
		if !ok || value == nil {
			return nil, nil
		}
		items, ok := value.([]interface{})
		if !ok {
			return nil, fmt.Errorf("response field %s has type %T", field, value)
		}
		objects := make([]map[string]interface{}, 0, len(items))
		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("response field %s contains %T", field, item)
			}
			objects = append(objects, object)
		}
		return objects, nil
	}
	findWarehouse := func(ctx context.Context, instanceId string) (map[string]interface{}, error) {
		warehouses, err := testAccNlbListenerPagedObjects(func(page, pageSize int) ([]map[string]interface{}, int, error) {
			response, err := cloudClient.RpcPostWithContext(ctx, "cas", "2020-04-07", "ListCertWarehouse", nil, map[string]interface{}{
				"InstanceId":  instanceId,
				"CurrentPage": page,
				"ShowSize":    pageSize,
			})
			if err != nil {
				return nil, 0, err
			}
			warehouses, err := objectList(response, "CertWarehouseList")
			if err != nil {
				return nil, 0, err
			}
			total, err := strconv.Atoi(fmt.Sprint(response["TotalCount"]))
			if err != nil {
				return nil, 0, fmt.Errorf("ListCertWarehouse TotalCount: %w", err)
			}
			return warehouses, total, nil
		})
		if err != nil {
			return nil, err
		}
		for _, warehouse := range warehouses {
			if fmt.Sprint(warehouse["InstanceId"]) == instanceId {
				return warehouse, nil
			}
		}
		return nil, nil
	}
	listCertificates := func(ctx context.Context, warehouseId string) ([]map[string]interface{}, error) {
		return testAccNlbListenerPagedObjects(func(page, pageSize int) ([]map[string]interface{}, int, error) {
			response, err := cloudClient.RpcPostWithContext(ctx, "cas", "2020-04-07", "ListCert", nil, map[string]interface{}{
				"WarehouseId": warehouseId,
				"CurrentPage": page,
				"ShowSize":    pageSize,
			})
			if err != nil {
				return nil, 0, err
			}
			certificates, err := objectList(response, "CertList")
			if err != nil {
				return nil, 0, err
			}
			total, err := strconv.Atoi(fmt.Sprint(response["TotalCount"]))
			if err != nil {
				return nil, 0, fmt.Errorf("ListCert TotalCount: %w", err)
			}
			return certificates, total, nil
		})
	}

	const identifierEnv = "TF_VAR_ca_certificate_id"
	previousIdentifier, identifierWasSet := os.LookupEnv(identifierEnv)
	warehouseInstanceId := ""
	warehouseId := ""
	certificateId := ""
	t.Cleanup(func() {
		var err error
		if identifierWasSet {
			err = os.Setenv(identifierEnv, previousIdentifier)
		} else {
			err = os.Unsetenv(identifierEnv)
		}
		if err != nil {
			t.Errorf("restoring %s: %v", identifierEnv, err)
		}
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cleanupCancel()
		if warehouseId != "" && warehouseId != "<nil>" {
			certificates, lookupErr := listCertificates(cleanupCtx, warehouseId)
			if lookupErr != nil {
				t.Errorf("listing certificates in warehouse %s: %v", warehouseInstanceId, lookupErr)
				if certificateId != "" {
					if _, deleteErr := cloudClient.RpcPostWithContext(cleanupCtx, "cas", "2020-04-07", "DeletePCACert", nil, map[string]interface{}{"Identifier": certificateId}); deleteErr != nil {
						t.Errorf("deleting CA certificate %s: %v", certificateId, deleteErr)
					}
				}
			}
			for _, certificate := range certificates {
				identifier := fmt.Sprint(certificate["Identifier"])
				if identifier == "" || identifier == "<nil>" {
					continue
				}
				if _, deleteErr := cloudClient.RpcPostWithContext(cleanupCtx, "cas", "2020-04-07", "DeletePCACert", nil, map[string]interface{}{"Identifier": identifier}); deleteErr != nil {
					t.Errorf("deleting CA certificate %s: %v", identifier, deleteErr)
				}
			}
			if remaining, readbackErr := listCertificates(cleanupCtx, warehouseId); readbackErr != nil {
				t.Errorf("reading back certificates in warehouse %s: %v", warehouseInstanceId, readbackErr)
			} else if len(remaining) != 0 {
				t.Errorf("CA warehouse %s still contains %d certificates", warehouseInstanceId, len(remaining))
			}
		} else if certificateId != "" {
			if _, deleteErr := cloudClient.RpcPostWithContext(cleanupCtx, "cas", "2020-04-07", "DeletePCACert", nil, map[string]interface{}{"Identifier": certificateId}); deleteErr != nil {
				t.Errorf("deleting CA certificate %s: %v", certificateId, deleteErr)
			}
		}
		if warehouseInstanceId != "" && warehouseInstanceId != "<nil>" {
			if _, deleteErr := cloudClient.RpcPostWithContext(cleanupCtx, "cas", "2020-04-07", "DeleteWarehouse", nil, map[string]interface{}{"WarehouseInstanceId": warehouseInstanceId}); deleteErr != nil {
				t.Errorf("deleting CA warehouse %s: %v", warehouseInstanceId, deleteErr)
			}
			warehouse, readbackErr := findWarehouse(cleanupCtx, warehouseInstanceId)
			if readbackErr != nil {
				t.Errorf("reading back CA warehouse %s: %v", warehouseInstanceId, readbackErr)
			} else if warehouse != nil {
				t.Errorf("CA warehouse %s still exists", warehouseInstanceId)
			}
		}
	})

	createResponse, createErr := cloudClient.RpcPostWithContext(ctx, "cas", "2020-04-07", "CreateWarehouse", nil, map[string]interface{}{
		"Name": warehouseName,
		"Type": "uploadedAuthorityCertificate",
	})
	if createErr != nil {
		t.Fatalf("CreateWarehouse %s returned no authoritative owned instance ID; any residual requires exact-identity reconciliation and no name-only object will be deleted: %v", warehouseName, createErr)
	}
	warehouseInstanceId = fmt.Sprint(createResponse["WarehouseInstanceId"])
	if warehouseInstanceId == "" || warehouseInstanceId == "<nil>" {
		t.Fatalf("CreateWarehouse %s returned an empty owned instance ID; any residual requires exact-identity reconciliation", warehouseName)
	}
	warehouse, readbackErr := findWarehouse(ctx, warehouseInstanceId)
	if readbackErr != nil {
		t.Fatalf("reading back owned CA warehouse %s: %v", warehouseInstanceId, readbackErr)
	}
	if warehouse == nil {
		t.Fatalf("owned CA warehouse %s was not found after CreateWarehouse", warehouseInstanceId)
	}
	warehouseInstanceId = fmt.Sprint(warehouse["InstanceId"])
	warehouseId = fmt.Sprint(warehouse["WhId"])
	if warehouseId == "" || warehouseId == "<nil>" {
		t.Fatalf("CA warehouse %s returned no WhId", warehouseInstanceId)
	}
	uploadResponse, err := cloudClient.RpcPostWithContext(ctx, "cas", "2020-04-07", "UploadPCACert", nil, map[string]interface{}{
		"WarehouseId": warehouseId,
		"Cert":        testAccNlbListenerCaCertificatePEM,
		"Name":        warehouseName,
	})
	if err != nil {
		t.Fatalf("uploading CA certificate to warehouse %s: %v", warehouseInstanceId, err)
	}
	certificateId = fmt.Sprint(uploadResponse["Identifier"])
	if certificateId == "" || certificateId == "<nil>" {
		t.Fatalf("UploadPCACert in warehouse %s returned no Identifier", warehouseInstanceId)
	}
	if err := os.Setenv(identifierEnv, certificateId); err != nil {
		t.Fatalf("setting %s: %v", identifierEnv, err)
	}
}

const testAccNlbListenerClientCN = "tf-nlb-cnid-client"

func testAccNlbListenerClientCertificate(t *testing.T, commonName string) tls.Certificate {
	t.Helper()
	caBlock, _ := pem.Decode([]byte(testAccNlbListenerCaCertificatePEM))
	if caBlock == nil {
		t.Fatal("decoding NLB test CA certificate")
	}
	caCertificate, err := x509.ParseCertificate(caBlock.Bytes)
	if err != nil {
		t.Fatalf("parsing NLB test CA certificate: %v", err)
	}
	keyPEM := regexp.MustCompile(`(?s)-----BEGIN RSA PRIVATE KEY-----.*?-----END RSA PRIVATE KEY-----`).FindString(AlicloudNlbListenerBasicDependence4683(""))
	keyBlock, _ := pem.Decode([]byte(keyPEM))
	if keyBlock == nil {
		t.Fatal("decoding NLB test CA private key")
	}
	caKey, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		t.Fatalf("parsing NLB test CA private key: %v", err)
	}
	clientKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating NLB client private key: %v", err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    now.Add(-5 * time.Minute),
		NotAfter:     now.Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	certificateDER, err := x509.CreateCertificate(rand.Reader, template, caCertificate, &clientKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("signing NLB client certificate: %v", err)
	}
	certificate, err := tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificateDER}),
		pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(clientKey)}),
	)
	if err != nil {
		t.Fatalf("building NLB client certificate: %v", err)
	}
	return certificate
}

func testAccCheckNlbListenerCnIdEffect(certificate *tls.Certificate, expectedCN string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		if certificate == nil || len(certificate.Certificate) == 0 || certificate.PrivateKey == nil {
			return fmt.Errorf("NLB CnId client certificate is not initialized")
		}
		loadBalancer, ok := state.RootModule().Resources["alicloud_nlb_load_balancer.cnid"]
		if !ok || loadBalancer.Primary == nil || loadBalancer.Primary.Attributes["dns_name"] == "" {
			return fmt.Errorf("NLB load balancer DNS name is not present in state")
		}
		publicIPv4Address := ""
		for key, address := range loadBalancer.Primary.Attributes {
			if strings.HasPrefix(key, "zone_mappings.") && strings.HasSuffix(key, ".public_ipv4_address") && address != "" {
				publicIPv4Address = address
				break
			}
		}
		if net.ParseIP(publicIPv4Address) == nil {
			return fmt.Errorf("NLB public IPv4 address is not present in state")
		}
		expectedBody := "client_cn=" + expectedCN
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		var body string
		var err error
		for {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return fmt.Errorf("NLB CnId effect expected %q, last body %q, last error %v: %w", expectedBody, body, err, ctxErr)
			}
			body, err = testAccNlbListenerCnIdRequest(ctx, loadBalancer.Primary.Attributes["dns_name"], publicIPv4Address, certificate)
			if err == nil && body == expectedBody {
				return nil
			}
			if err == nil {
				err = fmt.Errorf("unexpected response body %q", body)
			}
			select {
			case <-ctx.Done():
				return fmt.Errorf("NLB CnId effect expected %q, last body %q, last error %v: %w", expectedBody, body, err, ctx.Err())
			case <-ticker.C:
			}
		}
	}
}

func testAccNlbListenerCnIdRequest(ctx context.Context, dnsName, publicIPv4Address string, certificate *tls.Certificate) (string, error) {
	if !strings.HasSuffix(dnsName, ".nlb.aliyuncsslb.com") {
		return "", fmt.Errorf("unexpected NLB DNS name %q", dnsName)
	}
	if net.ParseIP(publicIPv4Address) == nil {
		return "", fmt.Errorf("invalid NLB public IPv4 address")
	}
	serverCertificatePEM := regexp.MustCompile(`(?s)-----BEGIN CERTIFICATE-----.*?-----END CERTIFICATE-----`).FindString(AlicloudNlbListenerBasicDependence4683(""))
	serverBlock, _ := pem.Decode([]byte(serverCertificatePEM))
	if serverBlock == nil {
		return "", fmt.Errorf("decoding NLB test server certificate")
	}
	serverCertificate, err := x509.ParseCertificate(serverBlock.Bytes)
	if err != nil {
		return "", fmt.Errorf("parsing NLB test server certificate: %w", err)
	}
	serverRoots := x509.NewCertPool()
	serverRoots.AddCert(serverCertificate)
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			Certificates: []tls.Certificate{*certificate},
			RootCAs:      serverRoots,
			ServerName:   "test.com",
			MinVersion:   tls.VersionTLS12,
			MaxVersion:   tls.VersionTLS12,
			NextProtos:   []string{"http/1.1"},
		},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, net.JoinHostPort(publicIPv4Address, "443"))
		},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport,
		Timeout:   15 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	var traceMutex sync.Mutex
	traceEvents := []string{}
	recordTrace := func(format string, args ...interface{}) {
		traceMutex.Lock()
		defer traceMutex.Unlock()
		traceEvents = append(traceEvents, fmt.Sprintf(format, args...))
	}
	traceSnapshot := func() string {
		traceMutex.Lock()
		defer traceMutex.Unlock()
		return strings.Join(traceEvents, ",")
	}
	clientTrace := &httptrace.ClientTrace{
		GetConn:           func(hostPort string) { recordTrace("get_conn") },
		GotConn:           func(info httptrace.GotConnInfo) { recordTrace("got_conn reused=%t", info.Reused) },
		ConnectStart:      func(network, address string) { recordTrace("connect_start") },
		ConnectDone:       func(network, address string, connectErr error) { recordTrace("connect_done error=%v", connectErr) },
		TLSHandshakeStart: func() { recordTrace("tls_start") },
		TLSHandshakeDone: func(state tls.ConnectionState, handshakeErr error) {
			recordTrace("tls_done version=%x alpn=%q error=%v", state.Version, state.NegotiatedProtocol, handshakeErr)
		},
		WroteRequest:         func(info httptrace.WroteRequestInfo) { recordTrace("wrote_request error=%v", info.Err) },
		GotFirstResponseByte: func() { recordTrace("first_response_byte") },
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://%s:443/", dnsName), nil)
	if err != nil {
		return "", err
	}
	request.Host = "test.com"
	request = request.WithContext(httptrace.WithClientTrace(request.Context(), clientTrace))
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("%w; http_trace=%s", err, traceSnapshot())
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected NLB response status %s; http_trace=%s", response.Status, traceSnapshot())
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 4096))
	if err != nil {
		return "", fmt.Errorf("%w; http_trace=%s", err, traceSnapshot())
	}
	return strings.TrimSpace(string(body)), nil
}

func AlicloudNlbListenerBasicDependence4683WithBackend(name string) string {
	return AlicloudNlbListenerBasicDependence4683(name) + `
data "alicloud_instance_types" "cnid" {
  availability_zone    = data.alicloud_nlb_zones.default.zones.0.id
  instance_type_family = "ecs.g7nex"
}

data "alicloud_images" "cnid" {
  name_regex    = "^ubuntu_24_04_x64*"
  most_recent   = true
  owners        = "system"
  instance_type = data.alicloud_instance_types.cnid.instance_types.0.id
}

resource "alicloud_security_group" "cnid" {
  name   = "${var.name}_cnid"
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_security_group_rule" "cnid" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "443/443"
  priority          = 1
  security_group_id = alicloud_security_group.cnid.id
  cidr_ip           = alicloud_vpc.default.cidr_block
}

resource "alicloud_instance" "cnid" {
  image_id                   = data.alicloud_images.cnid.images.0.id
  instance_type              = data.alicloud_instance_types.cnid.instance_types.0.id
  instance_name              = "${var.name}_cnid"
  security_groups            = [alicloud_security_group.cnid.id]
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = 10
  availability_zone          = data.alicloud_nlb_zones.default.zones.0.id
  instance_charge_type       = "PostPaid"
  system_disk_category       = "cloud_essd"
  vswitch_id                 = alicloud_vswitch.default_1.id
  user_data = base64encode(<<-EOF
#!/bin/bash
set -eux
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y nginx
cat > /etc/nginx/conf.d/cnid.conf <<'NGINX'
log_format cnid '$time_iso8601 client=$proxy_protocol_addr cn="$proxy_protocol_tlv_ssl_cn" verify=$proxy_protocol_tlv_ssl_verify status=$status';
server {
    listen 443 proxy_protocol;
    access_log /var/log/nginx/cnid-access.log cnid;
    location / {
        default_type text/plain;
        return 200 "client_cn=$proxy_protocol_tlv_ssl_cn\n";
    }
}
NGINX
nginx -t
systemctl restart nginx
EOF
  )
}

resource "alicloud_nlb_load_balancer" "cnid" {
  zone_mappings {
    vswitch_id = local.vswitch_id_1
    zone_id    = local.zone_id_1
  }
  zone_mappings {
    vswitch_id = local.vswitch_id_2
    zone_id    = local.zone_id_2
  }
  load_balancer_type = "Network"
  vpc_id             = alicloud_vpc.default.id
  address_type       = "Internet"
  address_ip_version = "Ipv4"
}

resource "alicloud_nlb_server_group" "cnid" {
  scheduler = "Wrr"
  health_check {
    health_check_enabled         = true
    health_check_type            = "TCP"
    health_check_connect_port    = 443
    health_check_interval        = 2
    health_check_connect_timeout = 1
    healthy_threshold            = 2
    unhealthy_threshold          = 2
  }
  server_group_type          = "Instance"
  vpc_id                     = alicloud_vpc.default.id
  any_port_enabled           = false
  protocol                   = "TCP"
  preserve_client_ip_enabled = false
  server_group_name          = "${var.name}_cnid"
  resource_group_id          = data.alicloud_resource_manager_resource_groups.default.ids.0
}

resource "alicloud_nlb_server_group_server_attachment" "cnid" {
  server_group_id = alicloud_nlb_server_group.cnid.id
  server_type     = "Ecs"
  server_id       = alicloud_instance.cnid.id
  port            = 443
}

resource "alicloud_nlb_listener" "cnid" {
  listener_protocol      = "TCPSSL"
  listener_port          = 443
  load_balancer_id       = alicloud_nlb_load_balancer.cnid.id
  server_group_id        = alicloud_nlb_server_group.cnid.id
  certificate_ids        = alicloud_nlb_listener.default.certificate_ids
  ca_certificate_ids     = alicloud_nlb_listener.default.ca_certificate_ids
  ca_enabled             = alicloud_nlb_listener.default.ca_enabled
  proxy_protocol_enabled = alicloud_nlb_listener.default.proxy_protocol_enabled
  alpn_enabled           = true
  alpn_policy            = "HTTP1Only"
  dynamic "proxy_protocol_config" {
    for_each = alicloud_nlb_listener.default.proxy_protocol_config
    content {
      proxy_protocol_config_private_link_eps_id_enabled = false
      proxy_protocol_config_vpc_id_enabled              = false
      proxy_protocol_config_cn_id_enabled               = proxy_protocol_config.value.proxy_protocol_config_cn_id_enabled
    }
  }
}
`
}

func AlicloudNlbListenerBasicDependence4683(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_nlb_zones" "default" {}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}
data "alicloud_resource_manager_resource_groups" "default" {}
resource "alicloud_vswitch" "default_1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 200)
  zone_id      = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}

resource "alicloud_vswitch" "default_2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 201)
  zone_id      = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}

resource "alicloud_ssl_certificates_service_certificate" "default" {
  		certificate_name = var.name
  		cert             = <<EOF
-----BEGIN CERTIFICATE-----
MIID1zCCAr+gAwIBAgIRAOrWWz1qmkcSg90JDHjuzFwwDQYJKoZIhvcNAQELBQAw
XjELMAkGA1UEBhMCQ04xDjAMBgNVBAoTBU15U1NMMSswKQYDVQQLEyJNeVNTTCBU
ZXN0IFJTQSAtIEZvciB0ZXN0IHVzZSBvbmx5MRIwEAYDVQQDEwlNeVNTTC5jb20w
HhcNMjQxMTI2MDczNjA4WhcNMjkxMTI1MDczNjA4WjAgMQswCQYDVQQGEwJDTjER
MA8GA1UEAxMIdGVzdC5jb20wggEiMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIB
AQDa7HDGbQ1Km0f4ZaFzYbjVN0q8KkvZ+oQUd4naGOZnlH5k0XFwmjg+TWf88YX3
5IF8c45/rXrTWucPLg7FeqR96Wq9HZEmzEhs6VG031V9Hqa32saRScCOAyhiW7Hj
OWf6BZveuxbZNbgQCR59QzX4CeAIC68xavIDAy3wcTAH9cIkD71BxEPJGGR7BIVH
9DcWXaMAnJqQfrkth0xHBjflZABHAI0wPYPfaw8fd9DRkMYOIkfjwrrcL5IvhI1u
D3wdHJQWA2vR8hjoU4dHiJLbUtQ+xV1UGVkF67CpQ6LDjSQdX7xlZ7WJMc/7dCJ9
a7tr0ZTwq4/3KSgcRvm62oGvAgMBAAGjgc0wgcowDgYDVR0PAQH/BAQDAgWgMB0G
A1UdJQQWMBQGCCsGAQUFBwMBBggrBgEFBQcDAjAfBgNVHSMEGDAWgBQogSYF0TQa
P8FzD7uTzxUcPwO/fzBjBggrBgEFBQcBAQRXMFUwIQYIKwYBBQUHMAGGFWh0dHA6
Ly9vY3NwLm15c3NsLmNvbTAwBggrBgEFBQcwAoYkaHR0cDovL2NhLm15c3NsLmNv
bS9teXNzbHRlc3Ryc2EuY3J0MBMGA1UdEQQMMAqCCHRlc3QuY29tMA0GCSqGSIb3
DQEBCwUAA4IBAQAxPOlK5WBA9kITzxYyjqe/YvWzfMlsmj0yvpyHrPeZf7HZTTFz
ebYkzrHL8ZLyOHBhag0nL7Poj6ek98NoXTuCYCi8LspdadapOeYQzLce3beu/frk
sqU0A6WLHG9Ol9yUDMCX7xvLoAY/LDrcOM3Z87C/u/ykB4wKfFN2XfR3EZx3PQqw
sV77LOnyQixB4FMHpHlKuDoUkSN9uvxwEPOeGnLZXm96hPsjPwk1bDM8qerNPpVI
CwJ6kNuZ2eLz2Umqu2Gh3l4aADdIwxRY1OOjjZNut8STosABKWVGIwQbbAdRPQze
qHZ05oVTjFy9L1DAzhQ5Zn3oUjLl5KW4tYBA
-----END CERTIFICATE-----
EOF
  		key              = <<EOF
-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA2uxwxm0NSptH+GWhc2G41TdKvCpL2fqEFHeJ2hjmZ5R+ZNFx
cJo4Pk1n/PGF9+SBfHOOf61601rnDy4OxXqkfelqvR2RJsxIbOlRtN9VfR6mt9rG
kUnAjgMoYlux4zln+gWb3rsW2TW4EAkefUM1+AngCAuvMWryAwMt8HEwB/XCJA+9
QcRDyRhkewSFR/Q3Fl2jAJyakH65LYdMRwY35WQARwCNMD2D32sPH3fQ0ZDGDiJH
48K63C+SL4SNbg98HRyUFgNr0fIY6FOHR4iS21LUPsVdVBlZBeuwqUOiw40kHV+8
ZWe1iTHP+3QifWu7a9GU8KuP9ykoHEb5utqBrwIDAQABAoIBAQCErEfIKOymKybZ
pZXLnAxswt563FMtngGPecZEM1TmrvpOVROffwbY0wZTJ3fd/FBwwIM6Y0MNdYiU
DYCMM0AewmeahqGh1qmJv3hx2eswMXQt9driz8RvDADcYt+SagbWYbHNsKovJrwO
k8gzd5jsYeewWIxqsXpLUxDzJ1VJbIqoHgkrirRRPo0onpixPWeA0RbElSwjwIUw
y43cC4WF8N7wot3cTST8yeKM8ujtqpN22ZtKnbkHTd03vnwQTMeUMJeDQmSmY5aJ
yFr7yw/Z66+7Amh6pkWhzZSDHsjI4y/S3CCdpwFlMA7ID590umJB6HFxWsmVacSe
MSs2vIJZAoGBAOiecPH1HVDQqH6PcrN/X9E3pDKSyAj+nHsVDGIZsie9f5g/qA0A
tcJtQLS0CzrpMTLsAnsfdh2T7Lg6pYFz5jnOUyMjOImAEbCtgvqBxqgFea//OhdP
8s/RmxKIAenBsk7Wbwx8/KPhbZLUNe8OnILVHDfS6kLSa49Iu+4UvrpNAoGBAPDt
mky5MMHKdHwbqxPo9jYrz1m3gqqIvv+VihO4t/DE6t2Zg43ctfFm1BVEDSwPjYs/
YV69KfVrVRUnzMZVdtHZ/dBK784YTY0OujemoaIzMKFIL8tbJFldVv2IgB+IelTX
e675hVdHjNUqZhHwccd8X6d/8icohZw62SNHb/HrAoGBAN1HSt1/c6Gau42Y212Q
fw9ARLuvEQYtXaFfxmXTV7uh8axccXndAQmwb+r1kfE6PojYJQwGQ4+jVX1ynFnm
bEz0zfUQ3gk+gJV2mK+/n7/ZZYZb3WCrtqimFUOtiVRZ40pHhV91zcX+/QK9R4je
d1elbbBUvG9QRu0IHW0+4qfJAoGAOmlQvIM1l/ZOsXw/yO71KoMKnXTJYDERJYQK
2ucw6VXEn39FjtJQ5jsI9jLugp0usvDl2YNBNfgUw7FHi1pTGWOhjqtsYmov+x/z
8+QZUerZQnDu7X2mXWgs3AEJFxwOlJ09pllmg5ecRF4oKvdBjpzP0BtMCURgyFTY
Kh56vIsCgYBMbneMvFY6PCESKIAXj16BF4lqYVXFqHVoxyfxIuVlAy3TMNwxvpbS
yDETk05Ux9yNES0WyTb1SWVG1o1wXc0dnDXCwJqLC1tzJUNUSD1AYvktoNIFErcN
gs3ercrzBTX5ezORPj9ErRAPrSq+V3z1Lge5Gl+EqgDvAfnknww75w==
-----END RSA PRIVATE KEY-----
EOF
	}

resource "alicloud_ssl_certificates_service_certificate" "update" {
  		certificate_name = "${var.name}_update"
  		cert             = <<EOF
-----BEGIN CERTIFICATE-----
MIID1zCCAr+gAwIBAgIRAOrWWz1qmkcSg90JDHjuzFwwDQYJKoZIhvcNAQELBQAw
XjELMAkGA1UEBhMCQ04xDjAMBgNVBAoTBU15U1NMMSswKQYDVQQLEyJNeVNTTCBU
ZXN0IFJTQSAtIEZvciB0ZXN0IHVzZSBvbmx5MRIwEAYDVQQDEwlNeVNTTC5jb20w
HhcNMjQxMTI2MDczNjA4WhcNMjkxMTI1MDczNjA4WjAgMQswCQYDVQQGEwJDTjER
MA8GA1UEAxMIdGVzdC5jb20wggEiMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIB
AQDa7HDGbQ1Km0f4ZaFzYbjVN0q8KkvZ+oQUd4naGOZnlH5k0XFwmjg+TWf88YX3
5IF8c45/rXrTWucPLg7FeqR96Wq9HZEmzEhs6VG031V9Hqa32saRScCOAyhiW7Hj
OWf6BZveuxbZNbgQCR59QzX4CeAIC68xavIDAy3wcTAH9cIkD71BxEPJGGR7BIVH
9DcWXaMAnJqQfrkth0xHBjflZABHAI0wPYPfaw8fd9DRkMYOIkfjwrrcL5IvhI1u
D3wdHJQWA2vR8hjoU4dHiJLbUtQ+xV1UGVkF67CpQ6LDjSQdX7xlZ7WJMc/7dCJ9
a7tr0ZTwq4/3KSgcRvm62oGvAgMBAAGjgc0wgcowDgYDVR0PAQH/BAQDAgWgMB0G
A1UdJQQWMBQGCCsGAQUFBwMBBggrBgEFBQcDAjAfBgNVHSMEGDAWgBQogSYF0TQa
P8FzD7uTzxUcPwO/fzBjBggrBgEFBQcBAQRXMFUwIQYIKwYBBQUHMAGGFWh0dHA6
Ly9vY3NwLm15c3NsLmNvbTAwBggrBgEFBQcwAoYkaHR0cDovL2NhLm15c3NsLmNv
bS9teXNzbHRlc3Ryc2EuY3J0MBMGA1UdEQQMMAqCCHRlc3QuY29tMA0GCSqGSIb3
DQEBCwUAA4IBAQAxPOlK5WBA9kITzxYyjqe/YvWzfMlsmj0yvpyHrPeZf7HZTTFz
ebYkzrHL8ZLyOHBhag0nL7Poj6ek98NoXTuCYCi8LspdadapOeYQzLce3beu/frk
sqU0A6WLHG9Ol9yUDMCX7xvLoAY/LDrcOM3Z87C/u/ykB4wKfFN2XfR3EZx3PQqw
sV77LOnyQixB4FMHpHlKuDoUkSN9uvxwEPOeGnLZXm96hPsjPwk1bDM8qerNPpVI
CwJ6kNuZ2eLz2Umqu2Gh3l4aADdIwxRY1OOjjZNut8STosABKWVGIwQbbAdRPQze
qHZ05oVTjFy9L1DAzhQ5Zn3oUjLl5KW4tYBA
-----END CERTIFICATE-----
EOF
  		key              = <<EOF
-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA2uxwxm0NSptH+GWhc2G41TdKvCpL2fqEFHeJ2hjmZ5R+ZNFx
cJo4Pk1n/PGF9+SBfHOOf61601rnDy4OxXqkfelqvR2RJsxIbOlRtN9VfR6mt9rG
kUnAjgMoYlux4zln+gWb3rsW2TW4EAkefUM1+AngCAuvMWryAwMt8HEwB/XCJA+9
QcRDyRhkewSFR/Q3Fl2jAJyakH65LYdMRwY35WQARwCNMD2D32sPH3fQ0ZDGDiJH
48K63C+SL4SNbg98HRyUFgNr0fIY6FOHR4iS21LUPsVdVBlZBeuwqUOiw40kHV+8
ZWe1iTHP+3QifWu7a9GU8KuP9ykoHEb5utqBrwIDAQABAoIBAQCErEfIKOymKybZ
pZXLnAxswt563FMtngGPecZEM1TmrvpOVROffwbY0wZTJ3fd/FBwwIM6Y0MNdYiU
DYCMM0AewmeahqGh1qmJv3hx2eswMXQt9driz8RvDADcYt+SagbWYbHNsKovJrwO
k8gzd5jsYeewWIxqsXpLUxDzJ1VJbIqoHgkrirRRPo0onpixPWeA0RbElSwjwIUw
y43cC4WF8N7wot3cTST8yeKM8ujtqpN22ZtKnbkHTd03vnwQTMeUMJeDQmSmY5aJ
yFr7yw/Z66+7Amh6pkWhzZSDHsjI4y/S3CCdpwFlMA7ID590umJB6HFxWsmVacSe
MSs2vIJZAoGBAOiecPH1HVDQqH6PcrN/X9E3pDKSyAj+nHsVDGIZsie9f5g/qA0A
tcJtQLS0CzrpMTLsAnsfdh2T7Lg6pYFz5jnOUyMjOImAEbCtgvqBxqgFea//OhdP
8s/RmxKIAenBsk7Wbwx8/KPhbZLUNe8OnILVHDfS6kLSa49Iu+4UvrpNAoGBAPDt
mky5MMHKdHwbqxPo9jYrz1m3gqqIvv+VihO4t/DE6t2Zg43ctfFm1BVEDSwPjYs/
YV69KfVrVRUnzMZVdtHZ/dBK784YTY0OujemoaIzMKFIL8tbJFldVv2IgB+IelTX
e675hVdHjNUqZhHwccd8X6d/8icohZw62SNHb/HrAoGBAN1HSt1/c6Gau42Y212Q
fw9ARLuvEQYtXaFfxmXTV7uh8axccXndAQmwb+r1kfE6PojYJQwGQ4+jVX1ynFnm
bEz0zfUQ3gk+gJV2mK+/n7/ZZYZb3WCrtqimFUOtiVRZ40pHhV91zcX+/QK9R4je
d1elbbBUvG9QRu0IHW0+4qfJAoGAOmlQvIM1l/ZOsXw/yO71KoMKnXTJYDERJYQK
2ucw6VXEn39FjtJQ5jsI9jLugp0usvDl2YNBNfgUw7FHi1pTGWOhjqtsYmov+x/z
8+QZUerZQnDu7X2mXWgs3AEJFxwOlJ09pllmg5ecRF4oKvdBjpzP0BtMCURgyFTY
Kh56vIsCgYBMbneMvFY6PCESKIAXj16BF4lqYVXFqHVoxyfxIuVlAy3TMNwxvpbS
yDETk05Ux9yNES0WyTb1SWVG1o1wXc0dnDXCwJqLC1tzJUNUSD1AYvktoNIFErcN
gs3ercrzBTX5ezORPj9ErRAPrSq+V3z1Lge5Gl+EqgDvAfnknww75w==
-----END RSA PRIVATE KEY-----
EOF
	}

variable "ca_certificate_id" {
  type    = string
  default = ""
}

locals {
  zone_id_1    = data.alicloud_nlb_zones.default.zones.0.id
  vswitch_id_1 = alicloud_vswitch.default_1.id
  zone_id_2    = data.alicloud_nlb_zones.default.zones.1.id
  vswitch_id_2 = alicloud_vswitch.default_2.id
  certificate_id         = join("", [alicloud_ssl_certificates_service_certificate.default.id, "-%s"])
  certificate_update_id         = join("", [alicloud_ssl_certificates_service_certificate.default.id, "-%s"])
  ca_certificate_id      = var.ca_certificate_id
}

resource "alicloud_nlb_load_balancer" "nlb" {
  zone_mappings {
    vswitch_id = local.vswitch_id_1
    zone_id    = local.zone_id_1
  }
  zone_mappings {
    vswitch_id = local.vswitch_id_2
    zone_id    = local.zone_id_2
  }
  load_balancer_type = "Network"
  vpc_id             = alicloud_vpc.default.id
  address_type       = "Internet"
  address_ip_version = "Ipv4"
}

resource "alicloud_nlb_server_group" "sg1" {
  scheduler = "Wrr"
  health_check {
  }
  server_group_type          = "Instance"
  vpc_id                     = alicloud_vpc.default.id
  any_port_enabled           = true
  protocol                   = "TCP"
  preserve_client_ip_enabled = false
  server_group_name          = var.name

  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}

resource "alicloud_nlb_server_group" "sg2" {
  scheduler = "Wrr"
  health_check {
  }
  server_group_type          = "Instance"
  vpc_id                     = alicloud_vpc.default.id
  any_port_enabled           = true
  protocol                   = "TCP"
  preserve_client_ip_enabled = false
  server_group_name          = var.name

  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}


`, name, "cn-hangzhou", "cn-hangzhou")
}

// Case 4673  twin

func TestAccAliCloudNlbListener_basic4673_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap4673)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence4673)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":     "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":      "${alicloud_nlb_server_group.sg2.id}",
					"listener_protocol":    "UDP",
					"certificate_ids":      []string{},
					"listener_description": "testupdate",
					"listener_port":        "100",
					"ca_certificate_ids":   []string{},
					"status":               "Running",
					"sec_sensor_enabled":   "true",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":     acctest.CHECKSET,
						"server_group_id":      acctest.CHECKSET,
						"listener_protocol":    "UDP",
						"certificate_ids.#":    "0",
						"listener_description": "testupdate",
						"listener_port":        "100",
						"ca_certificate_ids.#": "0",
						"status":               "Running",
						"sec_sensor_enabled":   "true",
						"tags.%":               "2",
						"tags.Created":         "TF",
						"tags.For":             "Test",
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

// Case 4675  twin

func TestAccAliCloudNlbListener_basic4675_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap4675)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence4675)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":     "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":      "${alicloud_nlb_server_group.sg2.id}",
					"listener_protocol":    "TCP",
					"certificate_ids":      []string{},
					"listener_description": "testupdate",
					"ca_certificate_ids":   []string{},
					"status":               "Running",
					"start_port":           "1",
					"cps":                  "0",
					"idle_timeout":         "900",
					"mss":                  "1500",
					"end_port":             "65535",
					"listener_port":        "0",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":     acctest.CHECKSET,
						"server_group_id":      acctest.CHECKSET,
						"listener_protocol":    "TCP",
						"certificate_ids.#":    "0",
						"listener_description": "testupdate",
						"ca_certificate_ids.#": "0",
						"status":               "Running",
						"start_port":           "1",
						"cps":                  "0",
						"idle_timeout":         "900",
						"mss":                  "1500",
						"end_port":             "65535",
						"listener_port":        "0",
						"tags.%":               "2",
						"tags.Created":         "TF",
						"tags.For":             "Test",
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

// Case 4683  twin

func TestAccAliCloudNlbListener_basic4683_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_nlb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudNlbListenerMap4683)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nlb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", "cn-hangzhou", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence4683WithBackend)
	var clientCertificate, secondaryClientCertificate tls.Certificate
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccNlbListenerCaCertificate(t, name)
			clientCertificate = testAccNlbListenerClientCertificate(t, testAccNlbListenerClientCN)
			secondaryClientCertificate = testAccNlbListenerClientCertificate(t, testAccNlbListenerClientCN+"-secondary")
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":       "${alicloud_nlb_load_balancer.nlb.id}",
					"server_group_id":        "${alicloud_nlb_server_group.sg1.id}",
					"listener_protocol":      "TCPSSL",
					"certificate_ids":        []string{"${local.certificate_id}"},
					"ca_certificate_ids":     []string{"${local.ca_certificate_id}"},
					"ca_enabled":             "true",
					"proxy_protocol_enabled": "true",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "false",
							"proxy_protocol_config_cn_id_enabled":               "true",
						},
					},
					"listener_description": "cn_id_create_true",
					"status":               "Running",
					"alpn_enabled":         "true",
					"start_port":           "1",
					"cps":                  "0",
					"idle_timeout":         "900",
					"mss":                  "1500",
					"end_port":             "65535",
					"listener_port":        "0",
					"security_policy_id":   "tls_cipher_policy_1_2",
					"alpn_policy":          "HTTP2Preferred",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":       acctest.CHECKSET,
						"server_group_id":        acctest.CHECKSET,
						"listener_protocol":      "TCPSSL",
						"certificate_ids.#":      "1",
						"ca_certificate_ids.#":   "1",
						"ca_enabled":             "true",
						"listener_description":   "cn_id_create_true",
						"status":                 "Running",
						"alpn_enabled":           "true",
						"start_port":             "1",
						"cps":                    "0",
						"idle_timeout":           "900",
						"mss":                    "1500",
						"end_port":               "65535",
						"listener_port":          "0",
						"security_policy_id":     "tls_cipher_policy_1_2",
						"alpn_policy":            "HTTP2Preferred",
						"proxy_protocol_enabled": "true",
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled": "true",
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
					testAccCheckNlbListenerCnIdEffect(&clientCertificate, testAccNlbListenerClientCN),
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
					"listener_description": "cn_id_switch_client",
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "false",
							"proxy_protocol_config_cn_id_enabled":               "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"listener_description": "cn_id_switch_client",
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled": "true",
					}),
					testAccCheckNlbListenerCnIdEffect(&secondaryClientCertificate, testAccNlbListenerClientCN+"-secondary"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_config": []map[string]interface{}{
						{
							"proxy_protocol_config_private_link_eps_id_enabled": "false",
							"proxy_protocol_config_vpc_id_enabled":              "false",
							"proxy_protocol_config_cn_id_enabled":               "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proxy_protocol_config.0.proxy_protocol_config_cn_id_enabled": "false",
					}),
					testAccCheckNlbListenerCnIdEffect(&secondaryClientCertificate, ""),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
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

// An empty string inside certificate list parameters is decoded as a nil
// element by the SDK, which crashes the request serializer. It must be
// rejected at validation time instead of reaching the SDK.

func TestAccAliCloudNlbListener_emptyStringInList(t *testing.T) {
	resourceId := "alicloud_nlb_listener.default"
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%snlblistener%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudNlbListenerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.NLBSupportRegions)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"listener_protocol":  "TCP",
					"listener_port":      "80",
					"load_balancer_id":   "${alicloud_nlb_load_balancer.default.id}",
					"server_group_id":    "${alicloud_nlb_server_group.default.id}",
					"ca_certificate_ids": []string{"", "cert-not-exist"},
				}),
				ExpectError: regexp.MustCompile(`ca_certificate_ids\.0.*to not be an empty string`),
			},
		},
	})
}

// Test Nlb Listener. <<< Resource test cases, automatically generated.
