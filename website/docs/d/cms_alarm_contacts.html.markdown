---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_alarm_contacts"
sidebar_current: "docs-alicloud-resource-cms-alarm-contacts"
description: |-
  Provides a list of alarm contact owned by an Alibaba Cloud account.
---

# alicloud_cms_alarm_contacts

Provides a list of alarm contact owned by an Alibaba Cloud account.

-> **NOTE:** Available since v1.99.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_alarm_contacts" "example" {
  ids = ["tf-testAccCmsAlarmContact"]
}
output "first-contact" {
  value = data.alicloud_cms_alarm_contacts.this.contacts
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of alarm contact IDs.
* `name_regex` - (Optional, String) A regex string to filter results by alarm contact name.
* `chanel_type` - (Optional, String)  The alarm notification method. Alarm notifications can be sent by using `Email` or `DingWebHook`.
* `chanel_value` - (Optional, String)  The alarm notification target.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

  -> **NOTE:** Specify at least one of the following alarm notification targets: phone number, email address, webhook URL of the DingTalk chatbot, and TradeManager ID.

## Attributes Reference

The following attributes are exported:

* `ids` - (List) A list of alarm contact IDs.
* `names` - (List) A list of alarm contact names.
* `contacts` - A list of alarm contacts.

---

### `contacts`

The contacts supports the following attributes:

* `id` - (String) The ID of the alarm contact.
* `alarm_contact_name` - (String) The name of the alarm contact.
* `channels_aliim` - (String) The TradeManager ID of the alarm contact.
* `channels_ding_web_hook` - (String) The webhook URL of the DingTalk chatbot.
* `channels_mail` - (String) The email address of the alarm contact.
* `channels_sms` - (String) The phone number of the alarm contact.
* `describe` - (String) The description of the alarm contact.
* `contact_groups` - (List) The alert groups to which the alarm contact is added.
* `channels_state_aliim` - (String) Indicates whether the TradeManager ID is valid.
* `channels_state_ding_web_hook` - (String) Indicates whether the DingTalk chatbot is normal.
* `channels_state_mail` - (String) The status of the email address.
* `channels_status_sms` - (String) The status of the phone number.
* `lang` - (String) The language type of the alarm.
