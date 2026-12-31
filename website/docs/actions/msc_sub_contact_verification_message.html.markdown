---
subcategory: "Message Center (MscSub)"
layout: "alicloud"
page_title: "Alicloud: alicloud_msc_sub_contact_verification_message"
description: |-
  Provides a Alicloud Msc Sub Contact Verification Message action.
---

# alicloud_msc_sub_contact_verification_message

Provides a Message Center contact verification message action. The action sends the verification message of a contact through the mobile (`type = 1`) or email (`type = 2`) channel, the same operation as "Send Verification Message" in the Message Center console. A contact must confirm this message before it can receive notifications.

For information about Message Center contact verification and how to use it, see [SendVerificationMessage](https://next.api.alibabacloud.com/document/MscOpenSubscription/2021-07-13/SendVerificationMessage).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Actions are imperative operations and require Terraform 1.14 or later. Unlike the deprecated data source of the same name, this action sends the message only when it is invoked, never during `terraform plan`. Whether the service re-issues a message to an already-verified contact is not documented, so treat every invoke as a message that reaches the contact. The invoke retries only throttling rejections; a transient server or network error fails without sending a second message, and you can run the invoke again explicitly to retry. To check whether the contact has confirmed, use the `alicloud_msc_sub_contacts` data source (`is_verified_email`, `is_verified_mobile` and the last verification time stamps).

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_msc_sub_contact" "default" {
  contact_name = "tfexample"
  position     = "CEO"
  email        = "123@163.com"
  mobile       = "15388888888"

  lifecycle {
    action_trigger {
      events = [after_create, after_update]

      actions = [action.alicloud_msc_sub_contact_verification_message.default]
    }
  }
}

action "alicloud_msc_sub_contact_verification_message" "default" {
  config {
    contact_id = alicloud_msc_sub_contact.default.id
    type       = 2
  }
}
```

Invoke once on demand, outside any resource lifecycle:

```terraform
action "alicloud_msc_sub_contact_verification_message" "resend" {
  config {
    contact_id = alicloud_msc_sub_contact.default.id
    type       = 1
  }
}
```

## Argument Reference

The following arguments are supported:

* `contact_id` - (Required, String) The ID of the contact that receives the verification message.
* `type` - (Required, Int) The channel of the verification message. Valid values: `1`, `2`.
  - `1`: Send a verification message through the contact's mobile.
  - `2`: Send a verification message through the contact's email.

## Invoke On Demand

With no `action_trigger` bound to a resource lifecycle, run the declared action directly, without planning the configuration:

```shell
terraform apply -invoke action.alicloud_msc_sub_contact_verification_message.resend
```
