---
subcategory: "Private Link"
layout: "alicloud"
page_title: "Alicloud: alicloud_privatelink_vpc_endpoint_service_users"
sidebar_current: "docs-alicloud-datasource-privatelink-vpc-endpoint-service-users"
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
* `user_arn` - (Optional, String) The whitelist in the format of ARN, such as `acs:ram:*:<account_id>:*` or `*`.
* `user_id` - (Optional, String) The Id of Ram User.
* `user_list_type` - (Optional, String) The view of the whitelist to query. Valid values: `Users` and `UserARNs`. When unset, both views are queried and the results are merged by `user_id`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Vpc Endpoint Service User IDs.
* `users` - A list of Privatelink Vpc Endpoint Service Users.

---

### `users`

The users supports the following attributes:

* `id` - (String) The ID of the Vpc Endpoint Service User. The value is formulated as `<service_id>:<user_id>` for entries with a `user_id`, or `<service_id>::<user_arn>` for pure ARN entries such as `*`.
* `user_arn` - (String) The whitelist entry in the format of ARN. Entries added by `user_id` are projected to their account-level ARN `acs:ram:*:<user_id>:*`.
* `user_id` - (String) The Id of Ram User. Empty for pure ARN entries such as `*`.
