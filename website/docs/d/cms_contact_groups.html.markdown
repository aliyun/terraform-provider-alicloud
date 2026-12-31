---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_contact_groups"
description: |-
  Provides a list of Cloud Monitor (CMS) 2.0 Contact Groups available to the user.
---

# alicloud_cms_contact_groups

This data source provides a list of Cloud Monitor (CMS) 2.0 Contact Groups in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v2.5.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_cms_contact_group" "default" {
  name = var.name
}

data "alicloud_cms_contact_groups" "default" {
  name_regex = "^${alicloud_cms_contact_group.default.name}$"
}

check "contact_group_listed" {
  assert {
    condition     = contains(data.alicloud_cms_contact_groups.default.ids, alicloud_cms_contact_group.default.contact_group_id)
    error_message = "The contact groups data source must return the contact group created in this configuration."
  }
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter results by contact group name.
* `ids` - (Optional, List of String) A list of contact group IDs used to filter the results. When set, the returned list is the intersection of the configured IDs and the other filters, so an explicitly empty list yields no groups.
* `name` - (Optional, String) The name of the contact group.
* `workspace` - (Optional, String) The name of the CMS workspace.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `ids` - A list of contact group IDs.
* `groups` - A list of CMS 2.0 contact groups. Each element contains the following attributes:
  - `contact_group_id` - The ID of the contact group.
  - `name` - The name of the contact group.
  - `contacts` - The IDs of the contacts that belong to the contact group.
  - `workspace` - The name of the CMS workspace the contact group belongs to.
