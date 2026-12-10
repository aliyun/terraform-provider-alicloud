---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_dns_domain_txt_guid"
sidebar_current: "docs-alicloud-datasource-dns-domain-txt-guid"
description: |-
    Provides the generation of txt records to realize the retrieval and verification of domain names.
---

# alicloud_dns_domain_txt_guid

Provides the generation of txt records to realize the retrieval and verification of domain names.

-> **NOTE:** Available since v1.80.0+

## Example Usage

```terraform
data "alicloud_dns_domain_txt_guid" "this" {
  domain_name = "example111.abc"
  type        = "ADD_SUB_DOMAIN"
}

output "rr" {
  value = "${data.alicloud_dns_domain_txt_guid.this.rr}"
}

output "value" {
  value = "${data.alicloud_dns_domain_txt_guid.this.value}"
}
```

## Argument Reference

The following arguments are supported:

* `domain_name` - (Required, String) Verified domain name.
* `type` - (Required, String) Txt verification function. Value:`ADD_SUB_DOMAIN`, `RETRIEVAL`. Valid values: `ADD_SUB_DOMAIN`, `RETRIEVAL`.
* `lang` - (Optional, String) User language. Valid values: `en`, `zh`, `jp`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `rr` - (String) Host record.
* `value` - (String) Record the value.
