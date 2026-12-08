---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_domains"
sidebar_current: "docs-alicloud-datasource-apig-domains"
description: |-
  Provides a list of Apig Domain owned by an Alibaba Cloud account.
---

# alicloud_apig_domains

This data source provides Apig Domain available to the user.[What is Domain](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateDomain)

-> **NOTE:** Available since v1.284.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_apig_domain" "default" {
  domain_name  = "example-domain.example.com"
  gateway_type = "API"
  protocol     = "HTTP"
}

data "alicloud_apig_domains" "default" {
  ids               = ["${alicloud_apig_domain.default.id}"]
  name_regex        = alicloud_apig_domain.default.domain_name
  resource_group_id = ""
}

output "alicloud_apig_domain_example_id" {
  value = data.alicloud_apig_domains.default.domains.0.id
}
```

## Argument Reference

The following arguments are supported:

* `resource_group_id` - (Optional, String) The ID of the resource group
* `ids` - (Optional, Computed, List) A list of Domain IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Domain IDs.
* `names` - (List) A list of name of Domains.
* `domains` - A list of Domain Entries.

---

### `domains`

The domains supports the following attributes:

* `ca_cert_identifier` - (String) CA certificate identifier.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `cert_identifier` - (String) tls cert identifier.
* `client_ca_cert` - (String) client CA certificate.
* `domain_id` - (String) domain id.
* `domain_name` - (String) domain name.
* `domain_scope` - (String) domain scope.
* `force_https` - (Bool) Set the HTTPS protocol type and whether to enable forced HTTPS redirection.
* `http2_option` - (String) Whether to enable http2 settings.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `m_tls_enabled` - (Bool) Whether to enable mTLS mutual authentication.
* `protocol` - (String) Protocol, HTTP/HTTPS.
* `resource_group_id` - (String) The ID of the resource group.
* `tls_cipher_suites_config` - TlsCipherSuitesConfig.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `tls_max` - (String) The maximum version of the TLS protocol.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `tls_min` - (String) The minimum version of the TLS protocol.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `id` - (String) The ID of the resource supplied above.

---

### `domains-tls_cipher_suites_config`

The tls_cipher_suites_config supports the following attributes:

* `config_type` - (String) config type, Default or Custom.
* `tls_cipher_suite` - tls Cipher Suite.

---

### `domains-tls_cipher_suites_config-tls_cipher_suite`

The tls_cipher_suite supports the following attributes:

* `name` - (String) cipher suite name.
* `support_versions` - (List) support versions.
