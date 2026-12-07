---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_dns_groups"
sidebar_current: "docs-alicloud-datasource-dns-groups"
description: |-
    Provides a list of groups available to the dns.
---

# alicloud_dns_groups

This data source provides a list of DNS Domain Groups in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.2.0+.

## Example Usage

```terraform
data "alicloud_dns_groups" "groups_ds" {
  name_regex  = "^y[A-Za-z]+"
  output_file = "groups.txt"
}

output "first_group_name" {
  value = "${data.alicloud_dns_groups.groups_ds.groups.0.group_name}"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter results by group name.
* `ids` - (Optional, Computed, List, Available 1.52.2+) A list of group IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of group IDs.
* `names` - (List) A list of group names.
* `groups` - A list of groups.

---

### `groups`

The groups supports the following attributes:

* `group_id` - (String) Id of the group.
* `group_name` - (String) Name of the group.
