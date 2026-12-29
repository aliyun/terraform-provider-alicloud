---
subcategory: "Message Center (MscSub)"
layout: "alicloud"
page_title: "Alicloud: alicloud_msc_sub_contact_verification_message"
description: |-
    Provide a data source to send the verification message to the user.
---

# alicloud_msc_sub_contact_verification_message

-> **NOTE:** Available since v1.156.0.

-> **DEPRECATED:** This data source has been deprecated since v2.9.0 and will be removed in the next major version. Its read calls SendVerificationMessage, and reads are also evaluated by `terraform plan`, so every plan on an unconfirmed contact re-sends the verification message. Use the [alicloud_msc_sub_contact_verification_message](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/actions/msc_sub_contact_verification_message) action (requires Terraform 1.14 or later) to send the message, and `data.alicloud_msc_sub_contacts` to check the verification status instead.

## Example Usage

Basic Usage

```terraform
resource "alicloud_msc_sub_contact" "default" {
  contact_name = "tfexample"
  position     = "CEO"
  email        = "123@163.com"
  mobile       = "15388888888"
}

data "alicloud_msc_sub_contact_verification_message" "default" {
  contact_id = alicloud_msc_sub_contact.default.id
  type       = 1
}
```

## Argument Reference

The following arguments are supported:

* `contact_id` - (Required, String)  The ID of the Contact.
* `type` - (Required, Int) How a user receives verification messages. Valid values : `1`, `2`.
  - `1`: Send a verification message through the user's mobile.
  - `2`: Send a verification message through the user's mail.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `status` - (String) The sending status of the message. Valid values : `Success`, `Failed`.
