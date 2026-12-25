---
subcategory: "BSS OpenAPI"
layout: "alicloud"
page_title: "Alicloud: alicloud_bss_open_api_fund_account_alarm"
description: |-
  Provides the Bss Open Api Fund Account Alarm of one fund account.
---

# alicloud_bss_open_api_fund_account_alarm

This data source provides the Bss Open Api Fund Account Alarm of one fund account, which is the low-available-amount alarm of that account.

For information about Bss Open Api Fund Account Alarm and how to use it, see [What is GetFundAccountLowAvailableAmountAlarm](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2023-09-30-getfundaccountlowavailableamountalarm).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The data source answers a fund account without an alarm with `alarm_enabled=false` and a null `threshold_amount` instead of failing, so it can also be used to check whether an alarm exists.

## Example Usage

```terraform
data "alicloud_bss_open_api_fund_account_alarm" "default" {}

output "alarm_enabled" {
  value = data.alicloud_bss_open_api_fund_account_alarm.default.alarm_enabled
}
```

## Argument Reference

The following arguments are supported:

* `fund_account_id` - (Optional, Int) The ID of the fund account whose alarm state is read, for example one returned by the `ListFundAccount` operation. The ID of the calling account itself is not a fund account ID: a read addressed with it is rejected by the service. When omitted, the service returns the alarm state of the fund account owned by the calling account.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source. It is the fund account ID whose alarm state is read, or `owner` when the data source reads the fund account owned by the calling account.
* `alarm_enabled` - (Bool) Whether the low-available-amount alarm is enabled on the fund account. The value is `false` when no alarm is configured or the alarm has been cancelled.
* `threshold_amount` - (String) The available amount that triggers the alarm, as returned by the service. It is null when no alarm is configured.
