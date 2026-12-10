---
subcategory: "Anti-DDoS Pro (DdosCoo)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ddoscoo_domain_resources"
sidebar_current: "docs-alicloud-datasource-ddoscoo-domain-resources"
description: |-
  Provides a list of Ddoscoo Domain Resources to the user.
---

# alicloud_ddoscoo_domain_resources

This data source provides the Ddoscoo Domain Resources of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.123.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ddoscoo_domain_resources" "example" {
  ids = ["tftestacc1234.abc"]
}

output "first_ddoscoo_domain_resource_id" {
  value = data.alicloud_ddoscoo_domain_resources.example.resources.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Domain Resource IDs.
* `instance_ids` - (Optional, List) A ID list of Ddoscoo instance.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `query_domain_pattern` - (Optional, String) Match the pattern. Valid values: `fuzzy`, `exact`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `resources` - A list of Ddoscoo Domain Resources.

---

### `resources`

The resources supports the following attributes:

* `black_list` - (List) The IP addresses in the blacklist for the domain name.
* `cc_enabled` - (Bool) Whether frequency control guard (CC guard) is enabled. Values: `True`: Opened, `False`: Not enabled.
* `cc_rule_enabled` - (Bool) Whether custom frequency control guard (CC guard) is enabled. Values: `True`: Opened, `False`: Not enabled.
* `cc_template` - (String) The mode of the Frequency Control policy.
* `cert_name` - (String) The name of the certificate.
* `id` - (String) The ID of the Domain Resource.
* `domain` - (String) The domain name of the website that you want to add to the instance.
* `http2_enable` - (Bool) Whether Http2.0 is enabled.
* `https_ext` - (String) The advanced HTTPS settings.
* `instance_ids` - (List) A list ID of instance that you want to associate.
* `policy_mode` - (String) The type of backload algorithm.
* `proxy_enabled` - (Bool) Whether the website service forwarding rules have been turned on.
* `proxy_types` - Protocol type and port number information.
* `real_servers` - (List) Server address information of the source station.
* `rs_type` - (Int) Server address type.
* `ssl_ciphers` - (String) The type of the cipher suite.
* `ssl_protocols` - (String) The version of the TLS protocol.
* `white_list` - (List) The IP addresses in the whitelist for the domain name.

---

### `resources-proxy_types`

The proxy_types supports the following attributes:

* `proxy_ports` - (List) The forwarding port.
* `proxy_type` - (String) Protocol type.
