---
subcategory: "Web Application Firewall (WAF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_waf_certificates"
sidebar_current: "docs-alicloud-datasource-waf-certificates"
description: |-
  Provides a list of Web Application Firewall Certificates to the user.
---

# alicloud_waf_certificates

This data source provides the Waf Certificates of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.135.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_waf_certificates" "default" {
  ids         = ["your_certificate_id"]
  instance_id = "your_instance_id"
  domain      = "your_domain_name"
}
output "waf_certificate" {
  value = data.alicloud_waf_certificates.default.certificates.0
}

```

## Argument Reference

The following arguments are supported:

* `domain` - (Optional, String) WAF domain name.
* `ids` - (Optional, Computed, List)  A list of Certificate IDs.
* `instance_id` - (Required, String) WAF instance ID.
* `name_regex` - (Optional, String) A regex string to filter results by Certificate name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Certificate names.
* `certificates` - A list of Waf Certificates.

---

### `certificates`

The certificates supports the following attributes:

* `certificate_id` - (String) Certificate recording ID.
* `certificate_name` - (String) Your certificate name.
* `common_name` - (String) Certificate bound to the domain name.
* `domain` - (String) The domain that you want to add to WAF.
* `id` - (String) The ID of the Certificate.
* `instance_id` - (String) WAF instance ID.
* `is_using` - (Bool) Indicates whether the certificate is in use.
* `sans` - (List) The Subject Alternative Names (SAN) of the certificate.
