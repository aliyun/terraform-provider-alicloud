---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_contacts"
description: |-
  Provides a list of Cloud Monitor (CMS) 2.0 Contacts available to the user.
---

# alicloud_cms_contacts

This data source provides a list of Cloud Monitor (CMS) 2.0 Contacts in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v2.5.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_cms_contact" "default" {
  name  = var.name
  email = "terraform@example.com"
}

data "alicloud_cms_contacts" "default" {
  name_regex = "^${var.name}$"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter results by contact name.
* `ids` - (Optional, Computed, List) A list of contact IDs used to filter the results. When set, the configured list is preserved as-is in the exported `ids` and only `contacts` is narrowed to the intersection of the configured IDs and the other filters, so an explicitly empty list yields no contacts. When omitted, `ids` is computed from the matched contacts.
* `name` - (Optional, String) The name of the contact.
* `email` - (Optional, Sensitive, String) The email address of the contact.
* `phone` - (Optional, Sensitive, String) The phone number of the contact.
* `group_id` - (Optional, String) The ID of a contact group. Only contacts that belong to the group are returned. The group is resolved before listing, so a group id that matches no group returns no contacts instead of every contact of the account.
* `query_ungrouped_contacts` - (Optional, Bool) Whether to return only the contacts that belong to no contact group. It cannot be combined with `group_id`.
* `workspace` - (Optional, String) The name of the CMS workspace.

  -> **NOTE:** When `query_ungrouped_contacts` is set, ListContacts ignores the `name`, `email`, and `phone` filters on the server side; the provider re-applies them locally, so the result is still the intersection of all configured filters.

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `ids` - (List) The configured contact IDs when `ids` is set, or the matched contact IDs when `ids` is omitted.
* `contacts` - (Sensitive) A list of CMS 2.0 contacts. Each element contains the following attributes:
  - `contact_id` - (String) The ID of the contact.
  - `name` - (String) The name of the contact.
  - `email` - (String) The email address of the contact.
  - `phone` - (String) The phone number of the contact.
  - `im_user_ids` - (Map) The IM user IDs of the contact. The map key is the IM type, such as `DING` or `WEIXIN`.
  - `lang` - (String) The language of the notification messages sent to the contact.
  - `workspace` - (String) The name of the CMS workspace the contact belongs to.
  - `group_list` - (List) The names of the contact groups the contact belongs to.
  - `email_verify` - (Bool) Whether the email address of the contact has been verified.
  - `phone_verify` - (Bool) Whether the phone number of the contact has been verified.
  - `update_time` - (String) The last update time of the contact, in `yyyy-MM-dd HH:mm:ss` format.

  -> **NOTE:** The whole `contacts` list is marked sensitive, so every attribute of each contact, including the email, phone and `im_user_ids` contact channels, is redacted from plan and apply output, matching the protection `alicloud_cms_contact` gives the channels. The provider serves the framework schema over protocol version 5, which cannot express per-field sensitivity inside a list, so the whole-list marking is the closest equivalent. ListContacts returns the channels in plaintext, so they are still read back into the state and exported to `output_file`, which is written with owner-only permissions; the separate `ids` attribute stays readable in outputs. The `email` and `phone` filter arguments are marked sensitive as well.
