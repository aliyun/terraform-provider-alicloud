---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_check_config"
description: |-
  Provides a Alicloud Threat Detection Check Config resource.
---

# alicloud_threat_detection_check_config

Provides a Threat Detection Check Config resource.

CSPM Risk Overview Policy Management.

For information about Threat Detection Check Config and how to use it, see [What is Check Config](https://next.api.alibabacloud.com/document/Sas/2018-12-03/ChangeCheckConfig).

-> **NOTE:** This is a singleton resource. Creating or importing it preserves the current remote selection by default; the selection is cleared only when `clear_selected_checks = true` is explicitly configured.

-> **NOTE:** Available since v1.267.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_threat_detection_check_config&exampleId=68e8f45e-728c-2536-66ca-18b46a8a33a48248df02&activeTab=example&spm=docs.r.threat_detection_check_config.0.68e8f45e72&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_threat_detection_check_config" "default" {
  end_time          = "18"
  enable_auto_check = true
  vendors           = ["ALIYUN"]
  cycle_days        = ["7", "1", "2"]
  enable_add_check  = true
  start_time        = "12"
  configure         = "not"
  system_config     = false
  selected_checks {
    check_id   = 370
    section_id = 515
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_threat_detection_check_config&spm=docs.r.threat_detection_check_config.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `clear_selected_checks` - (Optional, Bool, Available since v2.9.0) Whether to clear every check item currently selected in the policy. Because `selected_checks` is a nested block and Terraform sends the same empty value for an omitted block and a removed block, clearing the remote selection requires this explicit flag:

  - Omit `selected_checks` and set `clear_selected_checks = true` to remove the current selection.
  - `clear_selected_checks` cannot be combined with `selected_checks` blocks, `configure = "all"`, or `system_config = true`; the plan or apply fails before any write request is sent.
  - The flag is applied on creation or when it changes from `false` to `true`; after the clear, a plan with the same configuration reports no changes. Once cleared, the service returns an empty selection, so remove the flag from the configuration to reuse `selected_checks` blocks later.

* `configure` - (Optional, String) The configuration of the check item. Valid value:

  - `all`: Add all check items.

  -> **NOTE:** It is sent when the resource is created or when its value changes; the service does not return this command, so removing the argument resets the attribute in state without a remote write. When `configure = "all"` is combined with `selected_checks`, the provider first applies `Configure = "all"` (which temporarily selects every check item in the account policy), reads the resulting selection, and then converges the declared selection in a separate delta request. If either request fails, the provider reads the live policy back into state and returns an error stating that the remote selection may remain in the command-generated state instead of the declared `selected_checks`; run `terraform apply` again to converge the declared selection from the current remote state. It cannot be combined with `clear_selected_checks`.

* `cycle_days` - (Optional, Computed, List) Cycle detection time. Valid values: `1` to `7`. When omitted or set to an empty list (`cycle_days = []`), the current remote value is kept without a plan diff; `ChangeCheckConfig` cannot express an empty repeat list, so the remote schedule is sent back on writes. Import cannot recover the explicit empty-list configuration choice, so it is excluded from import comparison for that configuration.
* `enable_add_check` - (Optional, Computed, Bool) Whether to check by default when there are new check items in the selected regulation. Values available:
  - `true`: On
  - `false`: off

  -> **NOTE:** When omitted, the value read from the service is kept without a plan diff and is sent back on writes. Set it explicitly to `false` to turn it off.
* `enable_auto_check` - (Optional, Computed, Bool) Whether automatic cycle detection is enabled. Values available:
  - `true`: On
  - `false`: off

  -> **NOTE:** When omitted, the value read from the service is kept without a plan diff and is sent back on writes. Set it explicitly to `false` to turn it off.
* `end_time` - (Optional, Computed, Int) Check the end time of the time period, which indicates the time of day. The start time and end time of the query can only be selected in the following time range.
  - `0~6` When the start time is 0, the end time must be set to 6 o'clock on the current day.
  - `6~12` When the start time is 6, the end time needs to be set to 12:00 on the current day.
  - `12~18` When the start time is 12, the end time needs to be set to 18 o'clock on the current day.
  - `18~24` When the start time is 18, the end time needs to be set to 24 hours of the current day.

  -> **NOTE:** When omitted, the value read from the service is kept without a plan diff and is sent back on writes.
* `start_time` - (Optional, Computed, Int) The start time of the check. The value specifies a point in time in a day. Valid values: `0`, `6`, `12`, `18`. When omitted, the value read from the service is kept without a plan diff and is sent back on writes; an explicit `start_time = 0` is sent as `0`.
* `system_config` - (Optional, Bool) Specifies whether to use the configuration automatically generated by the system. Valid values:
  - `true`
  - `false`

  -> **NOTE:** It is sent when the resource is created or when its value changes; because the service does not return it, removing the argument resets the attribute in state without a remote write. When combined with `selected_checks`, the provider applies the system command first (which temporarily selects the system-generated check items), reads the resulting selection, and then converges the declared selection in a separate delta request. If either request fails, the provider reads the live policy back into state and returns an error stating that the remote selection may remain in the command-generated state instead of the declared `selected_checks`; run `terraform apply` again to converge the declared selection from the current remote state. `system_config = true` cannot be combined with `clear_selected_checks = true`.

* `vendors` - (Optional, List) The cloud service providers. Valid values: `ALIYUN`, `TENCENT`, `AWS`.

  -> **NOTE:** It is sent only when configured and non-empty; because the service does not return it, removing the argument resets the attribute in state without a remote write. An empty list (`vendors = []`) is treated as omitted: no `Vendors` parameter is sent and the current remote value is kept without a plan diff.

* `selected_checks` - (Optional, Computed, List) The check items selected in the policy. See [`selected_checks`](#selected_checks) below.

  -> **NOTE:** When omitted, the selection read from the service is kept without a plan diff. The declared order is preserved on read. Each selection delta is applied in one `ChangeCheckConfig` request that carries both the removed and the added items, so a replacement never leaves the old items removed while the new items are missing. One-shot `configure` or `system_config` commands are applied and read back before that delta when necessary; if the one-shot command request or that convergence delta fails, the provider reads the live policy back into state and returns an error stating that the remote selection may remain in the command-generated state instead of the declared `selected_checks`; run `terraform apply` again to converge the declared selection. To clear the remote selection, remove the `selected_checks` blocks and set `clear_selected_checks = true`. `selected_checks` cannot be combined with `clear_selected_checks = true`; the plan fails.

---

### `selected_checks`

The selected_checks supports the following:

* `check_id` - (Optional, Int) The ID of the check item. When a `selected_checks` block is present, this must be greater than `0`; invalid blocks fail before any write.
* `section_id` - (Optional, Int) The section ID of the check item. When a `selected_checks` block is present, this must be greater than `0`; invalid blocks fail before any write.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as ``.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Check Config.
* `read` - (Defaults to 5 mins) Used when read the Check Config.
* `delete` - (Defaults to 5 mins) Used when delete the Check Config.
* `update` - (Defaults to 5 mins) Used when update the Check Config.

## Import

Threat Detection Check Config can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_check_config.example
```
