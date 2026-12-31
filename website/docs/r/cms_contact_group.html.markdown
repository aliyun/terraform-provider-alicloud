---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_contact_group"
description: |-
  Provides a Cloud Monitor (CMS) 2.0 Contact Group resource.
---

# alicloud_cms_contact_group

Provides a Cloud Monitor (CMS) 2.0 Contact Group resource. A contact group groups CMS 2.0 contacts so one notification target can reach many receivers.

For information about Cloud Monitor (CMS) 2.0 Contact Group and how to use it, see [What is ContactGroup](https://next.api.alibabacloud.com/document/CMS/2024-03-30/CreateContactGroup).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** This resource manages CMS 2.0 contact groups, which are different from the CMS 1.0 contact groups managed by `alicloud_cms_alarm_contact_group`.

## Example Usage

Basic Usage

```terraform
resource "alicloud_cms_contact_group" "default" {
  name = "terraform-example"

  # Optional: the IDs of the contacts that belong to the group, e.g.
  # contacts = ["<contact_id>"]
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) The name of the contact group.
* `contacts` - (Optional, List of String) The IDs of the contacts that belong to the contact group. A non-empty configured list is the authoritative membership: on update, the stored members are replaced with exactly the configured list. Omitting the argument keeps the current members. Setting an empty list (`contacts = []`) recreates the group without members, because the API keeps the stored members when the field is omitted or empty and cannot detach every member in place.
* `workspace` - (Optional, ForceNew, String) The name of the CMS workspace the contact group belongs to. Omit it to use the default workspace of the account; an empty string is rejected because the API selects the default workspace only when the field is absent. The value is immutable after creation, and the state keeps the workspace the API reports for groups outside the default workspace, so an imported group converges instead of being replaced.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource. Same as `contact_group_id`.
* `contact_group_id` - The ID of the contact group, returned by CreateContactGroup.

## Import

Cloud Monitor (CMS) 2.0 Contact Group can be imported using the id, e.g.

```shell
$ terraform import alicloud_cms_contact_group.example <contact_group_id>
```
