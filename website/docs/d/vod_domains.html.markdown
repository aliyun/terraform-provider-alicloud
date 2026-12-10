---
subcategory: "ApsaraVideo VoD (VOD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_vod_domains"
sidebar_current: "docs-alicloud-datasource-vod-domains"
description: |-
  Provides a list of Vod Domains to the user.
---

# alicloud_vod_domains

This data source provides the Vod Domains of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.136.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_vod_domain" "default" {
  domain_name = "your_domain_name"
  scope       = "domestic"
  sources {
    source_type    = "domain"
    source_content = "your_source_content"
    source_port    = "80"
  }
  tags = {
    key1 = "value1"
    key2 = "value2"
  }
}

data "alicloud_vod_domains" "default" {
  ids = [alicloud_vod_domain.default.id]
  tags = {
    key1 = "value1"
    key2 = "value2"
  }
}
output "vod_domain" {
  value = data.alicloud_vod_domains.default.domains.0
}

```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter results by Domain name.
* `ids` - (Optional, Computed, List)  A list of Domain IDs. Its element value is same as Domain Name.
* `domain_search_type` - (Optional, String) The search method. Valid values:
  * `fuzzy_match`: fuzzy match. This is the default value.
  * `pre_match`: prefix match.
  * `suf_match`: suffix match.
  * `full_match`: exact match
* `status` - (Optional, String) The status of the domain name. The value of this parameter is used as a condition to filter domain names. Valid values: `check_failed`, `checking`, `configure_failed`, `configuring`, `offline`, `online`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
  * `Key`: It can be up to 64 characters in length. It cannot be a null string.
  * `Value`: It can be up to 128 characters in length. It can be a null string.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
  * `onine`: indicates that the domain name is enabled.
  * `offline`: indicates that the domain name is disabled.
  * `configuring`: indicates that the domain name is being configured.
  * `configure_failed`: indicates that the domain name failed to be configured.
  * `checking`: indicates that the domain name is under review.
  * `check_failed`: indicates that the domain name failed the review.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Domain names.
* `domains` - A list of Vod Domains.

---

### `domains`

The domains supports the following attributes:

* `gmt_created` - (String) The time when the domain name for CDN was added. The time follows the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time is displayed in UTC.
* `gmt_modified` - (String) The last time when the domain name for CDN was modified. The time follows the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time is displayed in UTC.
* `cname` - (String) The CNAME that is assigned to the domain name for CDN. You must add a CNAME record in the system of your Domain Name System (DNS) service provider to map the domain name for CDN to the CNAME.
* `description` - (String) The description of the domain name for CDN.
* `ssl_protocol` - (String) Indicates whether the Secure Sockets Layer (SSL) certificate is enabled. Valid values: `on`,`off`.
* `domain_name` - (String) The domain name for CDN.
* `status` - (String) The status of the resource.
* `id` - (String) The ID of the Domain. Its value is same as Queue Name.
* `sand_box` - (String) Indicates whether the domain name for CDN is in a sandbox environment.
* `sources` - The information about the address of the origin server.

---

### `domains-sources`

The sources supports the following attributes:

* `source_type` - (String) The origin server type. Valid values: `ipaddr`, `domain`, `oss`.
* `source_content` - (String) The address of the origin server. You can specify an IP address or a domain name.
* `source_port` - (String) The port number. You can specify port 443 or 80. If you specify port 443, Alibaba Cloud CDN communicates with the origin server over HTTPS. You can also customize a port.
* `source_priority` - (String) The priority of the origin server if multiple origin servers are specified. Valid values: `20`, `30`. Default value: `20`. A value of 20 indicates that the origin server is the primary origin server. A value of 30 indicates that the origin server is a secondary origin server.
