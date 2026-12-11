---
subcategory: "Bss Open Api"
layout: "alicloud"
page_title: "Alicloud: alicloud_bss_open_api_report_definition"
description: |-
  Provides a Bss Open Api Report Definition resource.
---

# alicloud_bss_open_api_report_definition

Provides a Bss Open Api Report Definition resource, which is a bill subscription of the current account. A subscription delivers the bill files of one report type to an OSS bucket, a MaxCompute table, or by email, and the service keeps pushing the bill files every day until the subscription is removed.

For information about Bss Open Api Report Definition and how to use it, see [What is ReportDefinition](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2023-09-30-createreportdefinition).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** BssOpenApi exposes no update operation for a bill subscription. Every argument below forces a new resource, so changing any of them destroys the existing subscription and creates another one.

-> **NOTE:** A subscription is created with the account bill data and cannot be created twice for the same report type: the service answers a duplicate request with the `TASK_EXIST` error.

-> **NOTE:** `report_type` and `begin_billing_cycle` are kept as configured on refresh: `ListReportDefinitions` documents the legacy report type names and records the cycle the service uses for a monthly bill PDF subscription, so reading them back could drift state. Their service values are used only when importing. `mc_project`, `mc_table_name` and the email options are not returned by the service either, so set them in the configuration after the import. `nbid` is also absent from the service response; when importing a non-default marketplace subscription, include it in the import ID as `<nbid>:<report_task_id>` so the first read uses the correct marketplace. Changing any of these arguments replaces the subscription.

## Example Usage

Basic Usage

```terraform
resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_oss_bucket" "default" {
  bucket = "terraform-example-${random_integer.default.result}"
}

resource "alicloud_bss_open_api_report_definition" "default" {
  report_type         = "consumeDetailBillV2"
  report_source_type  = "OSS"
  oss_bucket_name     = alicloud_oss_bucket.default.bucket
  oss_bucket_path     = "bills/"
  begin_billing_cycle = formatdate("YYYY-MM", plantimestamp())

  lifecycle {
    ignore_changes = [begin_billing_cycle]
  }
}
```

## Argument Reference

The following arguments are supported:

* `report_type` - (Required, ForceNew, String) The type of bill file to subscribe to. Valid values:
  - `consumeDetailBillV2`: Consumption details. Supported by `OSS` and `MC` subscriptions.
  - `splitDetailBillV2`: Split details. Supported by `OSS` and `MC` subscriptions.
  - `costDetailBillV2`: Cost details. Supported by `OSS` and `MC` subscriptions.
  - `monthBillOverview`: Monthly bill summary. Supported by `OSS` and `MSC_EMAIL` subscriptions.
  - `focus`: FOCUS bill. Supported by `OSS` and `MC` subscriptions.
* `report_source_type` - (Optional, ForceNew, Computed, String) The delivery channel of the subscription. Valid values: `OSS`, `MC` and `MSC_EMAIL`. `OSS` requires `oss_bucket_name`, `MC` requires `mc_project` and `mc_table_name`, and `MSC_EMAIL` delivers the bill by email to the account contact.
* `begin_billing_cycle` - (Required, ForceNew, String) The first billing cycle to push, in `yyyy-MM` format. `CreateReportDefinition` builds the subscription request from this value and fails with an internal error when it is absent, so it is required even though the API reference marks it optional. The service pushes the bill data from this cycle up to the current time and keeps at most one year of history, so choose a cycle within the last year, for example `formatdate("YYYY-MM", timestamp())`. The argument has no effect on the monthly bill PDF subscription, which never replays history; for that subscription the service records the cycle it uses, so Terraform keeps the configured value in state instead of reading it back, and an import reports the cycle the service uses. The example generates the current cycle with `plantimestamp()` and ignores later changes to it, because the value only matters when the subscription is created and every argument forces a new resource.
* `oss_bucket_owner_account_id` - (Optional, ForceNew, Computed, Int) The UID of the OSS bucket owner. Set it when a Bid or Reseller subscription delivers to a bucket of a member account; that account must be a member of the calling account and must be granted the `AliyunConsumeDump2OSSRole` role. When omitted the service uses the calling account.
* `oss_bucket_name` - (Optional, ForceNew, Computed, String) The name of the OSS bucket that receives the bill files. Required when `report_source_type` is `OSS`.
* `oss_bucket_path` - (Optional, ForceNew, Computed, String) The directory in the OSS bucket that receives the bill files. When omitted, the subscription stores no directory and the bill files are written directly under the bucket root. The path may use `/` to create subdirectories but must not start with `/` or `\`, contain consecutive `/`, contain a `..` directory, or exceed 254 characters.
* `mc_project` - (Optional, ForceNew, String) The name of the MaxCompute project that receives the bill data. Required when `report_source_type` is `MC`.
* `mc_table_name` - (Optional, ForceNew, String) The name of the MaxCompute table that receives the bill data. Required when `report_source_type` is `MC`.
* `nbid` - (Optional, ForceNew, String) The ID of the primary marketplace. When omitted the service uses the marketplace of the calling account. To import a subscription from a non-default marketplace, supply this value in the import ID as `<nbid>:<report_task_id>`.
* `split_file_on_user_id` - (Optional, ForceNew, String) Whether the email subscription splits the attachment by user ID. Valid values: `true` and `false`.
* `not_send_on_no_data` - (Optional, ForceNew, String) Whether the email subscription skips the email when there is no bill. Valid values: `true` and `false`.
* `send_with_attach` - (Optional, ForceNew, String) Whether the email subscription carries the bill as an attachment. Valid values: `true` and `false`.
* `include_members` - (Optional, ForceNew, String) Whether the email subscription includes the members of an enterprise account. Valid values: `true` and `false`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It equals `report_task_id`.
* `report_task_id` - (Int) The ID of the bill subscription task, returned by the create operation.
* `report_source_name` - (String) The display name of the delivery channel, returned by the service.
* `subscribe_create_time` - (String) The time the subscription was created, in `YYYY-MM-DD HH:mm:ss` format.

## Import

Bss Open Api Report Definition can be imported using the report task ID for a subscription in the calling account's default marketplace, e.g.

```shell
$ terraform import alicloud_bss_open_api_report_definition.example 123123
```

For a subscription in a non-default marketplace, prefix the report task ID with its `nbid`, e.g.

```shell
$ terraform import alicloud_bss_open_api_report_definition.example 2684201000001:123123
```

The import ID is `<report_task_id>` or `<nbid>:<report_task_id>`. The scoped form restores `nbid` before the first read; the resource `id` remains the report task ID in both forms. An imported state takes `report_type` and `begin_billing_cycle` from the service, so it carries every required argument; for a monthly bill PDF subscription the imported `begin_billing_cycle` is the cycle the service uses, which may differ from the cycle the subscription was created with. The service does not return `mc_project`, `mc_table_name` or the email options, so set them again in the configuration after importing. Because every argument forces a new resource, setting a value the subscription was not created with, including a different `begin_billing_cycle` on a monthly bill PDF subscription, destroys the subscription and creates another one.
