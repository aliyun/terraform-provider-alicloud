package fc_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudFCCustomDomainsDataSource(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, config.FCCustomDomainSupportRegions)
	rand := tfacctest.RandInt()
	resourceId := "data.alicloud_fc_custom_domains.default"
	name := fmt.Sprintf("tf-testacc-fc-custom-domains-%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourceFCCustomDomainsConfigDependence)

	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alicloud_fc_custom_domain.default.id}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alicloud_fc_custom_domain.default.id}_fake"},
		}),
	}

	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_fc_custom_domain.default.domain_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_fc_custom_domain.default.domain_name}_fake",
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_fc_custom_domain.default.domain_name}",
			"ids":        []string{"${alicloud_fc_custom_domain.default.id}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alicloud_fc_custom_domain.default.domain_name}_fake",
			"ids":        []string{"${alicloud_fc_custom_domain.default.id}_fake"},
		}),
	}

	var existFCCustomDomainsMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"domains.#":                              "1",
			"ids.#":                                  "1",
			"names.#":                                "1",
			"domains.0.id":                           acctest.REGEXMATCH + "^tf-testacc-fc-custom-domains-\\d+\\.fc-custom-domain-\\d+\\.aliterraform\\.com$",
			"domains.0.domain_name":                  acctest.REGEXMATCH + "^tf-testacc-fc-custom-domains-\\d+\\.fc-custom-domain-\\d+\\.aliterraform\\.com$",
			"domains.0.protocol":                     "HTTP,HTTPS",
			"domains.0.account_id":                   acctest.CHECKSET,
			"domains.0.api_version":                  acctest.CHECKSET,
			"domains.0.created_time":                 acctest.CHECKSET,
			"domains.0.last_modified_time":           acctest.CHECKSET,
			"domains.0.route_config.0.path":          "/*",
			"domains.0.route_config.0.service_name":  name,
			"domains.0.route_config.0.function_name": name,
			"domains.0.route_config.0.qualifier":     "v1",
			"domains.0.route_config.0.methods.0":     "GET",
			"domains.0.route_config.0.methods.1":     "POST",
			"domains.0.cert_config.0.cert_name":      "test",
			"domains.0.cert_config.0.certificate":    strings.Replace(testFcCertificate, `\n`, "\n", -1),
		}
	}

	var fakeFCCustomDomainsMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"domains.#": "0",
			"ids.#":     "0",
			"names.#":   "0",
		}
	}

	var fcCustomDomainsRecordsCheckInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existFCCustomDomainsMapFunc,
		FakeMapFunc:  fakeFCCustomDomainsMapFunc,
	}

	fcCustomDomainsRecordsCheckInfo.DataSourceTestCheck(t, rand, idsConf, nameRegexConf, allConf)
}

func dataSourceFCCustomDomainsConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_account" "default" {}

resource "alicloud_fc_custom_domain" "default" {
	domain_name = "${var.name}.fc-custom-domain-${data.alicloud_account.default.id}.aliterraform.com"
	protocol = "HTTP,HTTPS"
	route_config {
		path = "/*"
		service_name = "${alicloud_fc_service.default.name}"
		function_name = "${alicloud_fc_function.default.name}"
		qualifier = "v1"
		methods = ["GET","POST"]
	}
	cert_config {
		cert_name = "test"
		private_key = "%s"
		certificate = "%s"
	}
}

resource "alicloud_fc_service" "default" {
    name = "${var.name}"
    description = "${var.name}-description"
}

resource "alicloud_oss_bucket" "default" {
	bucket = "${var.name}"
}

resource "alicloud_oss_bucket_object" "default" {
	bucket = "${alicloud_oss_bucket.default.id}"
	key = "fc/hello.zip"
	content = <<EOF
		# -*- coding: utf-8 -*-
	def handler(event, context):
		print("hello world")
		return 'hello world'
	EOF
}

resource "alicloud_fc_function" "default" {
	service = "${alicloud_fc_service.default.name}"
	name = "${var.name}"
	oss_bucket = "${alicloud_oss_bucket.default.id}"
	oss_key = "${alicloud_oss_bucket_object.default.key}"
	memory_size = 512
	runtime = "python3.10"
	handler = "hello.handler"
}
`, name, testFcPrivateKey, testFcCertificate)
}
