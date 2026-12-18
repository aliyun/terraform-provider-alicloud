---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_contact"
description: |-
  Provides a Cloud Monitor (CMS) 2.0 Contact resource.
---

# alicloud_cms_contact

Provides a Cloud Monitor (CMS) 2.0 Contact resource. A contact is the notification receiver of CMS 2.0, identified by an email address, a phone number or IM bindings.

For information about Cloud Monitor (CMS) 2.0 Contact and how to use it, see [What is Contact](https://next.api.alibabacloud.com/document/CMS/2024-03-30/CreateContact).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** This resource manages CMS 2.0 contacts, which are different from the CMS 1.0 contacts managed by `alicloud_cms_alarm_contact`.

-> **NOTE:** `email`, `phone`, `phone_code` and `im_user_ids` are marked sensitive so the contact channels are redacted from plan and apply output. Like the sensitive fields of `alicloud_ssl_certificates_service_contact`, they are not reconciled from the API: the configured value is authoritative, out-of-band changes (e.g. editing in the console) are not detectable by Terraform, and `terraform import` does not populate them.

-> **NOTE:** Terraform omits the sensitive contact channels (`email`, `phone`, `phone_code` and `im_user_ids`) when generating an import configuration, and the imported state keeps them unset because they are not reconciled from the API. The first plan after importing reports them being set once the configuration carries values; removing `email`, `phone` or `phone_code` from the configuration clears the stored value on update only after the configuration carried it — an update right after importing keeps the channels stored server-side, so removing them before any apply preserves the imported contact's channels; `im_user_ids` keeps the stored bindings unless an empty map is configured.

## Example Usage

Basic Usage

```terraform
resource "alicloud_cms_contact" "default" {
  name  = "terraform-example"
  email = "terraform@example.com"
  phone = "13012345678"
  lang  = "zh_CN"
  im_user_ids = {
    DING = "user-id-under-the-dingtalk-key"
  }
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) The name of the contact.
* `email` - (Optional, Sensitive, String) The email address of the contact. The value is not reconciled from the API, so the configured value is authoritative and out-of-band changes are not detectable. Removing the argument clears the stored address on update.
* `phone` - (Optional, Sensitive, String) The phone number of the contact. Only Chinese mainland phone numbers are currently supported. The value is not reconciled from the API, so the configured value is authoritative and out-of-band changes are not detectable. Removing the argument clears the stored number on update.
* `phone_code` - (Optional, Sensitive, String) The country code of the phone number, such as `0086`. The value is not reconciled from the API, so the configured value is authoritative and out-of-band changes are not detectable. Removing the argument clears the stored country code on update.
* `lang` - (Optional, Computed, String) The language of the notification messages sent to the contact. Valid values: `zh_CN`, `en_US`. Removing the argument keeps the language unchanged: the API rejects an empty language, so the value cannot be cleared.
* `im_user_ids` - (Optional, Computed, Sensitive, Map) The IM user IDs of the contact. The map key is the IM type, such as `DING` or `WEIXIN`, and the value is the corresponding user ID. The bindings are not reconciled from the API, so the configured value is authoritative and out-of-band changes are not detectable. Configure an empty map (`{}`) to clear all IM bindings on update; removing the argument leaves the stored bindings unchanged.
* `workspace` - (Optional, ForceNew, Computed, String) The name of the CMS workspace the contact belongs to. Omit it to use the default workspace of the account; an empty string is rejected. The value is immutable after creation, and the state keeps the workspace ListContacts reports — the account default workspace name for an unconfigured contact — so an imported contact converges.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource. Same as `contact_id`.
* `contact_id` - (String) The ID of the contact, returned by CreateContact.
* `group_list` - (List) The names of the contact groups the contact belongs to. The membership is managed by the contact group resources.
* `email_verify` - (Bool) Whether the email address of the contact has been verified.
* `phone_verify` - (Bool) Whether the phone number of the contact has been verified.
* `update_time` - (String) The last update time of the contact, in `yyyy-MM-dd HH:mm:ss` format.

## Import

Cloud Monitor (CMS) 2.0 Contact can be imported using the id, e.g.

```shell
$ terraform import alicloud_cms_contact.example <contact_id>
```
