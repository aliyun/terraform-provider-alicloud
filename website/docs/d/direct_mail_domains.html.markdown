---
subcategory: "Direct Mail"
layout: "alicloud"
page_title: "Alicloud: alicloud_direct_mail_domains"
sidebar_current: "docs-alicloud-datasource-direct-mail-domains"
description: |-
  Provides a list of Direct Mail Domains to the user.
---

# alicloud_direct_mail_domains

This data source provides the Direct Mail Domains of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.134.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example.pop.com"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_direct_mail_domain" "default" {
  domain_name = var.name
}

data "alicloud_direct_mail_domains" "ids" {
  ids = [alicloud_direct_mail_domain.default.id]
}

output "direct_mail_domains_id_0" {
  value = data.alicloud_direct_mail_domains.ids.domains.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Domain IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Domain name.
* `key_word` - (Optional, String) The domain name. It must be 1 to 50 characters in length and can contain digits, letters, periods (.), and hyphens (-).
* `status` - (Optional, String) The status of the domain name. Valid values:
  - `0`: Indicates that the domain name is verified and available.
  - `1`: Indicates that the domain name fails to be verified and is unavailable.
  - `2`: Indicates that the domain name is available, but not filed or configured with a CNAME record.
  - `3`: Indicates that the domain name is available but not filed.
  - `4`: Indicates that the domain name is available but not configured with a CNAME record.
* `enable_details` - (Optional, Bool) Whether to query the detailed list of resource attributes. Default value: `false`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Domain names.
* `domains` - A list of Domains.

---

### `domains`

The domains supports the following attributes:

* `id` - (String) The ID of the Domain.
* `domain_id` - (String) The ID of the domain name.
* `domain_name` - (String) The domain name.
* `domain_record` - (String, Available since v1.227.1) The value of the Domain record.
* `domain_type` - (String) The type of the domain.

  -> **NOTE:** `domain_type` takes effect only if `enable_details` is set to `true`.
* `cname_auth_status` - (String) Indicates whether your ownership of the domain is verified.
* `cname_confirm_status` - (String) Indicates whether the CNAME record is successfully verified.

  -> **NOTE:** `cname_confirm_status` takes effect only if `enable_details` is set to `true`.
* `cname_record` - (String) The value of the CNAME record.

  -> **NOTE:** `cname_record` takes effect only if `enable_details` is set to `true`.
* `icp_status` - (String) The status of ICP filing.
* `mx_auth_status` - (String) Indicates whether the MX record is successfully verified.
* `mx_record` - (String) The MX verification record provided by the Direct Mail console.

  -> **NOTE:** `mx_record` takes effect only if `enable_details` is set to `true`.
* `spf_auth_status` - (String) Indicates whether the SPF record is successfully verified.
* `spf_record` - (String) The SPF verification record provided by the Direct Mail console.

  -> **NOTE:** `spf_record` takes effect only if `enable_details` is set to `true`.
* `default_domain` - (String) The default domain name.

  -> **NOTE:** `default_domain` takes effect only if `enable_details` is set to `true`.
* `host_record` - (String, Available since v1.227.1) The value of the host record.

  -> **NOTE:** `host_record` takes effect only if `enable_details` is set to `true`.
* `dns_mx` - (String) The MX record value resolved through public DNS.

  -> **NOTE:** `dns_mx` takes effect only if `enable_details` is set to `true`.
* `dns_txt` - (String) The TXT record value resolved through public DNS.

  -> **NOTE:** `dns_txt` takes effect only if `enable_details` is set to `true`.
* `dns_spf` - (String) The SPF record value resolved through public DNS.

  -> **NOTE:** `dns_spf` takes effect only if `enable_details` is set to `true`.
* `dns_dmarc` - (String, Available since v1.227.1) The DMARC record value resolved through public DNS.

  -> **NOTE:** `dns_dmarc` takes effect only if `enable_details` is set to `true`.
* `dkim_auth_status` - (String, Available since v1.227.1) The DKIM validation flag.

  -> **NOTE:** `dkim_auth_status` takes effect only if `enable_details` is set to `true`.
* `dkim_rr` - (String, Available since v1.227.1) The DKIM Host Record.

  -> **NOTE:** `dkim_rr` takes effect only if `enable_details` is set to `true`.
* `dkim_public_key` - (String, Available since v1.227.1) The DKIM public key.

  -> **NOTE:** `dkim_public_key` takes effect only if `enable_details` is set to `true`.
* `dmarc_auth_status` - (String, Available since v1.227.1) The DMARC validation flag.

  -> **NOTE:** `dmarc_auth_status` takes effect only if `enable_details` is set to `true`.
* `dmarc_record` - (String, Available since v1.227.1) The DMARC record.

  -> **NOTE:** `dmarc_record` takes effect only if `enable_details` is set to `true`.
* `dmarc_host_record` - (String, Available since v1.227.1) The DMARC Host Record.

  -> **NOTE:** `dmarc_host_record` takes effect only if `enable_details` is set to `true`.
* `tl_domain_name` - (String) The primary domain name.

  -> **NOTE:** `tl_domain_name` takes effect only if `enable_details` is set to `true`.
* `tracef_record` - (String) The CNAME verification record provided by the Direct Mail console.

  -> **NOTE:** `tracef_record` takes effect only if `enable_details` is set to `true`.
* `status` - (String) The status of the domain name.
* `create_time` - (String) The time when the DNS record was created.
