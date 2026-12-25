---
subcategory: "BSS OpenAPI"
layout: "alicloud"
page_title: "Alicloud: alicloud_bss_open_api_fund_account_alarm"
description: |-
  Provides a Bss Open Api Fund Account Alarm resource.
---

# alicloud_bss_open_api_fund_account_alarm

Provides a Bss Open Api Fund Account Alarm resource, which is the low-available-amount alarm of one fund account. The alarm sends a notification when the available amount of the fund account falls below the configured threshold.

For information about Bss Open Api Fund Account Alarm and how to use it, see [What is SetFundAccountLowAvailableAmountAlarm](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2023-09-30-setfundaccountlowavailableamountalarm).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** `SetFundAccountLowAvailableAmountAlarm` is an upsert: setting the alarm on a fund account that already carries one replaces its threshold. Changing `threshold_amount` therefore updates the alarm in place, while a change of `fund_account_id` replaces the resource, because the resource manages exactly the alarm of one fund account.

-> **NOTE:** Destroying the resource cancels the whole alarm of the addressed fund account, not only the threshold. The service answers a fund account without an alarm with `AlarmEnabled=false`, so a refresh that finds the alarm cancelled removes the resource from the state.

## Example Usage

Basic Usage

```terraform
resource "alicloud_bss_open_api_fund_account_alarm" "default" {
  threshold_amount = "100"
}
```

## Argument Reference

The following arguments are supported:

* `fund_account_id` - (Optional, ForceNew, Int) The ID of the fund account the alarm addresses, for example one returned by the `ListFundAccount` operation. It must be a positive integer. The ID of the calling account itself is not a fund account ID: an alarm addressed with it is rejected by the service. When omitted, the service uses the fund account owned by the calling account. Changing it replaces the resource.
* `threshold_amount` - (Required, String) The available amount that triggers the alarm, as a decimal string, for example `100`. Setting it on a fund account that already carries an alarm replaces the threshold.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the resource. It is the fund account ID the alarm addresses, or `owner` when the alarm addresses the fund account owned by the calling account.
* `alarm_enabled` - (Bool) Whether the alarm is enabled on the fund account, as reported by the service.

## Import

Bss Open Api Fund Account Alarm can be imported using the fund account ID of the alarm, e.g.

```shell
$ terraform import alicloud_bss_open_api_fund_account_alarm.example 123123
```

For the alarm of the fund account owned by the calling account, import it with the `owner` marker, e.g.

```shell
$ terraform import alicloud_bss_open_api_fund_account_alarm.example owner
```

The import ID is the fund account ID, a positive integer, or `owner`. An imported state takes `alarm_enabled` from the service, and the first refresh also reads back `threshold_amount` and reports drift when it differs from the configuration.
