---
subcategory: "Direct Mail"
layout: "alicloud"
page_title: "Alicloud: alicloud_direct_mail_mail_addresses"
sidebar_current: "docs-alicloud-datasource-direct-mail-mail-addresses"
description: |-
  Provides a list of Direct Mail Mail Addresses to the user.
---

# alicloud_direct_mail_mail_addresses

This data source provides the Direct Mail Mail Addresses of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.134.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_direct_mail_mail_addresses" "ids" {
  ids = ["example_id"]
}
output "direct_mail_mail_address_id_1" {
  value = data.alicloud_direct_mail_mail_addresses.ids.addresses.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Mail Address IDs.
* `key_word` - (Optional, String) The key word about account email address.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `sendtype` - (Optional, String) Account type. Valid values: `batch`, `trigger`.
* `status` - (Optional, String) Account Status. Valid values: `0`, `1`. Freeze: 1, normal: 0.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `addresses` - A list of Direct Mail Mail Addresses.

---

### `addresses`

The addresses supports the following attributes:

* `id` - (String) The ID of the Mail Address.
* `account_name` - (String) The sender address.
* `create_time` - (String) The creation of the record time.
* `daily_count` - (String) On the quota limit.
* `daily_req_count` - (String) On the quota.
* `domain_status` - (String) Domain name status. Valid values: `0`, `1`.
* `mail_address_id` - (String) The sender address ID.
* `month_count` - (String) Monthly quota limit.
* `month_req_count` - (String) Months amount.
* `reply_address` - (String) Return address.
* `reply_status` - (String) If using STMP address status.
* `sendtype` - (String) Account type.
* `status` - (String) Account Status. Valid values: `0`, `1`. Freeze: 1, normal: 0.
