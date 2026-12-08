---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_alidns_domain_groups"
sidebar_current: "docs-alicloud-datasource-alidns-domain-groups"
description: |-
    Provides a list of Domain Groups available to the Alidns.
---

# alicloud_alidns_domain_groups

This data source provides a list of Alidns Domain Groups in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.85.0.

## Example Usage

```terraform
data "alicloud_alidns_domain_groups" "example" {
  ids = ["c5ef2bc43064445787adf182af2****"]
}
output "first_domain_group_id" {
  value = "${data.alicloud_alidns_domain_groups.example.groups.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of instance IDs.
* `name_regex` - (Optional, String) A regex string to filter results by the domain group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of instance IDs.
* `names` - (List) A list of domain group names.
* `groups` - A list of instances.

---

### `groups`

The groups supports the following attributes:

* `id` - (String) Id of the instance.
* `domain_count` - (Int) Number of domain names in the group.
* `group_id` - (String) Id of the domain group.
* `group_name` - (String) The name of the domain group.
