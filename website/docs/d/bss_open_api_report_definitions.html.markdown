---
subcategory: "Bss Open Api"
layout: "alicloud"
page_title: "Alicloud: alicloud_bss_open_api_report_definitions"
description: |-
  Provides a list of Bss Open Api Report Definitions owned by an Alibaba Cloud account.
---

# alicloud_bss_open_api_report_definitions

This data source provides the Bss Open Api Report Definitions of the current Alibaba Cloud account. A report definition is a bill subscription that delivers bill files to an OSS bucket, a MaxCompute table, or by email.

For information about Bss Open Api Report Definition and how to use it, see [What is ReportDefinition](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2023-09-30-listreportdefinitions).

-> **NOTE:** Available since v2.5.0.

## Example Usage

```terraform
data "alicloud_bss_open_api_report_definitions" "default" {}

output "alicloud_bss_open_api_report_definition_ids" {
  value = data.alicloud_bss_open_api_report_definitions.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of report task IDs to filter by. The filter runs in the provider over the subscriptions of the account, because the list operation does not accept a report task ID. Every entry must be a report task ID: a null or empty entry is rejected instead of being skipped. When the list is set, only the subscriptions whose task ID is in it are returned, so an empty list matches nothing. When omitted, every subscription of the account is returned.
* `nbid` - (Optional, String) The ID of the primary marketplace sent to the list operation. When omitted the service uses the marketplace of the calling account.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the matched report task IDs.
* `ids` - (List) A list of report task IDs that matched the configured filters.
* `report_definitions` - (List) A list of bill subscriptions visible to the account. The list is not filtered unless `ids` is set. See [`report_definitions`](#report_definitions) below.

---

### `report_definitions`

* `id` - (String) The ID of the subscription. It equals `report_task_id`.
* `report_task_id` - (Int) The ID of the bill subscription task.
* `report_type` - (String) The report type of the subscription, as returned by the list operation. The API reference still documents legacy report type names for this member, but the service returns the type the subscription was created with.
* `report_source_type` - (String) The delivery channel of the subscription.
* `report_source_name` - (String) The display name of the delivery channel.
* `begin_billing_cycle` - (String) The first billing cycle pushed by the subscription, in `yyyy-MM` format.
* `oss_bucket_name` - (String) The name of the OSS bucket that receives the bill files.
* `oss_bucket_path` - (String) The directory in the OSS bucket that receives the bill files.
* `oss_bucket_owner_account_id` - (Int) The UID of the OSS bucket owner.
* `subscribe_create_time` - (String) The time the subscription was created, in `YYYY-MM-DD HH:mm:ss` format.
