---
subcategory: "RabbitMQ (AMQP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_amqp_static_accounts"
sidebar_current: "docs-alicloud-datasource-ons-static-accounts"
description: |-
  Provides a list of Amqp Static Account owned by an Alibaba Cloud account.
---

# alicloud_amqp_static_accounts

This data source provides Amqp Static Account available to the user.[What is Static Account](https://www.alibabacloud.com/help/doc-detail/184399.htm)

-> **NOTE:** Available since v1.195.0+.

## Example Usage

```terraform
data "alicloud_amqp_static_accounts" "default" {
  instance_id = "amqp-cn-0ju2y01zs001"
}

output "alicloud_amqp_static_account_example_id" {
  value = data.alicloud_amqp_static_accounts.default.accounts.0.id
}
```

## Argument Reference

The following arguments are supported:
* `ids` - (Optional, Computed, List)  The `key` of the resource supplied above.The value is formulated as `<instance_id>:<access_key>`.
* `instance_id` - (Optional, String) InstanceId
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `accounts` - A list of Static Account Entries.

---

### `accounts`

The accounts supports the following attributes:

* `id` - (String) The `key` of the resource supplied above.The value is formulated as `<instance_id>:<access_key>`.
* `access_key` - (String) Access key.
* `create_time` - (String) Create time stamp. Unix timestamp, to millisecond level.
* `instance_id` - (String) Amqp instance ID.
* `master_uid` - (String) The ID of the user's primary account.
* `password` - (Sensitive, String) Static password.
* `user_name` - (String) Static username.
