---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_dns_domains"
sidebar_current: "docs-alicloud-datasource-dns-domains"
description: |-
    Provides a list of domains available to the user.
---

# alicloud_dns_domains

-> **DEPRECATED:**  This resource has been renamed to [alicloud_alidns_domains](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/alidns_domains) from version 1.95.0.

This data source provides a list of DNS Domains in an Alibaba Cloud account according to the specified filters.

## Example Usage

```terraform
data "alicloud_dns_domains" "domains_ds" {
  domain_name_regex = "^hegu"
  output_file       = "domains.txt"
}

output "first_domain_id" {
  value = "${data.alicloud_dns_domains.domains_ds.domains.0.domain_id}"
}
```

## Argument Reference

The following arguments are supported:

* `domain_name_regex` - (Optional, String) A regex string to filter results by the domain name.
* `group_name_regex` - (Optional, String)  A regex string to filter results by the group name.
* `ali_domain` - (Optional, type: bool, Bool) Specifies whether the domain is from Alibaba Cloud or not.
* `instance_id` - (Optional, String) Cloud analysis product ID.
* `version_code` - (Optional, String) Cloud analysis version code.
* `ids` - (Optional, Computed, List, Available since v1.53.0) A list of domain IDs.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String, Available since v1.59.0) The Id of resource group which the dns belongs.
* `group_id` - (Optional, String, Available since v1.87.0) Domain group ID, if not filled, the default is all groups.
* `key_word` - (Optional, String, Available since v1.87.0) The keywords are searched according to the `%KeyWord%` mode, which is not case sensitive.
* `lang` - (Optional, String, Available since v1.87.0) User language.
* `search_mode` - (Optional, String, Available since v1.87.0) Search mode, `LIKE` fuzzy search, `EXACT` exact search.
* `starmark` - (Optional, Bool, Available since v1.87.0) Whether to query the domain name star.
* `tags` - (Optional, Map, Available since v1.87.0) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of domain IDs.
* `names` - (List) A list of domain names.
* `domains` - A list of domains.

---

### `domains`

The domains supports the following attributes:

* `domain_id` - (String) ID of the domain.
* `domain_name` - (String) Name of the domain.
* `ali_domain` - (Bool) Indicates whether the domain is an Alibaba Cloud domain.
* `group_id` - (String) Id of group that contains the domain.
* `group_name` - (String) Name of group that contains the domain.
* `instance_id` - (String) Cloud analysis product ID of the domain.
* `version_code` - (String) Cloud analysis version code of the domain.
* `puny_code` - (String) Punycode of the Chinese domain.
* `dns_servers` - (List) DNS list of the domain in the analysis system.
* `resource_group_id` - (String) The Id of resource group which the dns belongs.
* `dns_servers` - (List) DNS list of domain names in the resolution system.
* `id` - (String) The Id of resource.
* `in_black_hole` - (Bool) Whether it is in black hole.
* `in_clean` - (Bool) Whether it is cleaning.
* `min_ttl` - (Int) Minimum TTL.
* `version_code` - (String) Cloud resolution version ID.
* `record_line_tree_json` - (String) Tree-like analytical line list.
* `region_lines` - (Bool) Whether it is a regional route.
* `remark` - (String) The Id of resource group which the dns belongs.
* `slave_dns` - (Bool) Whether to allow auxiliary dns.
* `available_ttls` - (List) The list of available TTLs.
* `line_type` - (String) The type of the DNS line.
* `tags` - (Map) The tags of the domain.
* `version_name` - (String) The version name of the domain.
* `record_lines` - The list of record lines.

---

### `domains-record_lines`

The record_lines supports the following attributes:

* `father_code` - (String) The code of the parent line.
* `line_code` - (String) The code of the line.
* `line_display_name` - (String) The display name of the line.
* `line_name` - (String) The name of the line.
