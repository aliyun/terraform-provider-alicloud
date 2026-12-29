---
subcategory: "PrivateLink"
layout: "alicloud"
page_title: "Alicloud: alicloud_privatelink_vpc_endpoint_service_users"
description: |-
  Provides a list of Privatelink Vpc Endpoint Service Users to the user.
---

# alicloud_privatelink_vpc_endpoint_service_users

This data source provides the Privatelink Vpc Endpoint Service Users of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.110.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_account" "current" {}

resource "alicloud_privatelink_vpc_endpoint_service" "example" {
  service_description    = "tf-example-privatelink-users"
  connect_bandwidth      = 103
  auto_accept_connection = false
}

resource "alicloud_privatelink_vpc_endpoint_service_user" "example" {
  service_id = alicloud_privatelink_vpc_endpoint_service.example.id
  user_arn   = "acs:ram:*:${data.alicloud_account.current.id}:*"
}

data "alicloud_privatelink_vpc_endpoint_service_users" "example" {
  service_id = alicloud_privatelink_vpc_endpoint_service.example.id
  user_id    = alicloud_privatelink_vpc_endpoint_service_user.example.user_id
}

output "first_privatelink_vpc_endpoint_service_user_id" {
  value = data.alicloud_privatelink_vpc_endpoint_service_users.example.users.0.id
}
```

List only the ARN-form whitelist entries of the endpoint service:

```terraform
resource "alicloud_privatelink_vpc_endpoint_service" "example" {
  service_description    = "tf-example-privatelink-user-arns"
  connect_bandwidth      = 103
  auto_accept_connection = false
}

resource "alicloud_privatelink_vpc_endpoint_service_user" "example" {
  service_id = alicloud_privatelink_vpc_endpoint_service.example.id
  user_arn   = "*"
}

data "alicloud_privatelink_vpc_endpoint_service_users" "example" {
  service_id     = alicloud_privatelink_vpc_endpoint_service.example.id
  user_arn       = alicloud_privatelink_vpc_endpoint_service_user.example.user_arn
  user_list_type = "UserARNs"
}

output "first_privatelink_vpc_endpoint_service_user_arn" {
  value = data.alicloud_privatelink_vpc_endpoint_service_users.example.users.0.user_arn
}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `service_id` - (Required, String) The Id of Vpc Endpoint Service.
* `user_arn` - (Optional, String) The ARN filter for the whitelist. Valid values include `acs:ram:*:<account_id>:*`, a plain account ID, and `*`. It is sent to the `UserARNs` view query and is also applied to the merged result when `user_list_type` is unset.
* `user_id` - (Optional, String) The ID of the Alibaba Cloud account or RAM user. It is sent to the `Users` view query and is also applied to the merged result when `user_list_type` is unset.
* `user_list_type` - (Optional, String) The view of the whitelist to query. Valid values are `Users` and `UserARNs`. When left unset, both views are queried and the results are merged and deduplicated by user id: the same account shows up in the `Users` view as `<user_id>` and in the `UserARNs` view as `acs:ram:*:<user_id>:*`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Vpc Endpoint Service User IDs. Pure ARN entries use the `<service_id>::<user_arn>` three-segment id.
* `users` - (List) A list of whitelist entries from the queried view(s). Each entry exposes the same member through both `user_id` and `user_arn`.

---

### `users`

The users supports the following attributes:

* `id` - (String) The ID of the Vpc Endpoint Service User in `<service_id>:<user_id>` format, or `<service_id>::<user_arn>` for pure ARN entries.
* `user_id` - (String) The ID of the Alibaba Cloud account or RAM user returned by the service. Pure ARN entries (e.g. `*`) report an empty `user_id`.
* `user_arn` - (String) The ARN of the whitelist entry, in `acs:ram:*:<account_id>:*` format. Pure ARN entries report their raw value, e.g. `*` for a wildcard entry.
