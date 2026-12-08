---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_users"
sidebar_current: "docs-alicloud-datasource-ecd-users"
description: |-
  Provides a list of Elastic Desktop Service (ECD) Users to the user.
---

# alicloud_ecd_users

This data source provides the Elastic Desktop Service (ECD) Users of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.142.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_ecd_user" "default" {
  end_user_id = "example_value"
  email       = "your_email"
  phone       = "your_phone"
  password    = "your_password"
}
data "alicloud_ecd_users" "ids" {}
output "ecd_user_id_1" {
  value = data.alicloud_ecd_users.ids.users.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of User IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values: `Unlocked`, `Locked`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `users` - A list of Ecd Users.

---

### `users`

The users supports the following attributes:

* `email` - (String) The email of the user email.
* `end_user_id` - (String) The Username. The custom setting is composed of lowercase letters, numbers and underscores, and the length is 3~24 characters.
* `id` - (String) The ID of the user id.
* `phone` - (String) The phone of the mobile phone number.
* `status` - (String) The status of the resource.
