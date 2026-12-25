---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_vul_auto_config"
description: |-
  Provides a Alicloud Threat Detection Vul Auto Config resource.
---

# alicloud_threat_detection_vul_auto_config

Provides a Threat Detection automatic vulnerability fixing configuration resource. The configuration schedules automatic vulnerability fixing for the current account and is created and updated in place with `AddOrUpdateAutoFixConfig`.

For information about Threat Detection and how to use it, see [What is Security Center](https://www.aliyun.com/product/sas).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The service keeps one automatic vulnerability fixing configuration: creating resource `alicloud_threat_detection_vul_auto_config` updates the existing configuration and adopts its returned `ConfigId`. Do not manage the same account with multiple configurations at the same time. Optional+Computed arguments that are omitted from an apply keep their last applied values.

-> **NOTE:** The service has no delete operation for the configuration. Destroying this resource only removes it from the Terraform state and leaves the configuration in the account. Set `enable = 0` before destroying the resource if the task should stop running.

-> **NOTE:** Configure at least one of `rules` or `necessity` (both may be set) when creating the resource or changing any attribute other than `enable` or `lang`; changing only `enable` or `lang` does not require them. `AddOrUpdateAutoFixConfig` rejects requests that send neither with `ParameterInvalid` (`rules is null`).

-> **NOTE:** `rules` is returned by `DescribeAutoFixConfig` and refreshed into state, so changes made outside Terraform are detected as drift and importing a configuration restores its rules. Rule order is significant: reordering the configured list sends an update. This resource supports only `cve` rules; other response, imported, or planned rule types fail explicitly because safe round-trip is not guaranteed for them. Removing `rules` from the configuration retains the last applied rules. `lang` selects the language of the read request and is not stored by the service.

-> **NOTE:** Changing only `enable` calls `UpdateAutoFixConfigStatus`. Changing only `lang` sends no write request. Any other change is sent with `AddOrUpdateAutoFixConfig` and includes `enable`.

## Example Usage

```terraform
resource "alicloud_threat_detection_vul_auto_config" "default" {
  type              = "cron"
  start_time        = 1893456000000
  period_unit       = "day"
  necessity         = "asap,later"
  target_start_time = 0
  all_uuid          = 1
  need_snapshot     = 1
  snapshot_name     = "tf-example-snapshot"
  snapshot_time     = 7
  target_end_time   = 24
  enable            = 1
  lang              = "zh"
  rules = [
    {
      type = "cve"
      name = "CVE-2021-44228"
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `type` - (Required, String) The type of the automatic vulnerability fixing task. Valid values: `cron` (periodic task) and `once` (single task).
* `start_time` - (Required, Int) The start time of the task, as a Unix timestamp in milliseconds aligned to whole seconds (a multiple of 1000), because the service stores the value with second precision. Values with sub-second milliseconds are rejected by the provider at plan time.
* `period_unit` - (Optional, Computed, String) The unit of the fixing interval. Valid values: `day` and `week`. Defaults to `day` on the service side. Removing this argument retains the last applied value.
* `necessity` - (Optional, Computed, String) The vulnerability severity levels to fix, as a comma-separated list without spaces. Valid values: `asap` (high), `later` (medium) and `nntf` (low), for example `asap,later`. Configure at least one of `necessity` or `rules` (both may be set) when creating the resource or changing any attribute other than `enable` or `lang`; changing only `enable` or `lang` does not require them. Removing this argument retains the last applied value.
* `target_start_time` - (Optional, Computed, Int) The start hour of the daily execution window. Valid values: `0` to `24`. Defaults to `0`. Removing this argument retains the last applied value.
* `all_uuid` - (Required, Int) Whether the configuration applies to all assets. Valid values: `0` (no) and `1` (yes). `AddOrUpdateAutoFixConfig` carries no asset list, so use `1` to apply the configuration to all assets.
* `need_snapshot` - (Required, Int) Whether to create a snapshot before fixing. Valid values: `0` (no) and `1` (yes).
* `snapshot_name` - (Optional, Computed, String) The name of the snapshot created before fixing. Removing this argument retains the last applied value.
* `snapshot_time` - (Optional, Computed, Int) The retention period of the snapshot created before fixing, in days. Removing this argument retains the last applied value.
* `target_end_time` - (Optional, Computed, Int) The end hour of the daily execution window. Valid values: `0` to `24`. Defaults to `24`. Removing this argument retains the last applied value.
* `enable` - (Required, Int) Whether the configuration is enabled. Valid values: `0` (disabled) and `1` (enabled). Changing only this argument calls `UpdateAutoFixConfigStatus`; changing only `lang` sends no write request; any other change is sent with `AddOrUpdateAutoFixConfig` together with this value.
* `rules` - (Optional, Computed, List) The vulnerability rules to fix. When configured it must contain at least one rule. Rule order is significant and reordering the list sends an update. Creating the resource, or changing any attribute sent with `AddOrUpdateAutoFixConfig`, requires at least one of `rules` and `necessity`; changing only `enable` or `lang` does not require them. Removing this argument retains the last applied rules. The read response returns these rules and refreshes state, including after import. See [`rules`](#rules) below.
* `lang` - (Optional, String) The language of the read request. Valid values: `zh` and `en`. The service does not store or return this value; it only selects the language of the read request.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `rules`

The rules support the following:

* `type` - (Required, String) The vulnerability type. Valid values: `cve` (Linux software vulnerabilities). This resource supports only `cve` rules; other response, imported, or planned rule types fail explicitly because safe round-trip is not guaranteed for them.
* `name` - (Required, String) The vulnerability name.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the automatic vulnerability fixing configuration, which is the `ConfigId` returned by the service.
* `region_id` - (String) The region ID of the configuration, equal to the region of the provider configuration.

## Timeouts

The `timeouts` block allows you to specify [operation timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts). Each value is a Go duration string such as `30m` or `1h`. The budget covers the entire operation, including API retries and read-back convergence:

* `create` - (Optional, String) Used when creating the configuration. Defaults to `5m`.
* `update` - (Optional, String) Used when updating the configuration. Defaults to `5m`.

## Import

Threat Detection Vul Auto Config can be imported using the `ConfigId`, e.g.

```shell
$ terraform import alicloud_threat_detection_vul_auto_config.example <config_id>
```

The configuration has no delete operation: destroying the resource only removes it from the Terraform state. Readable attributes, including `rules`, are restored by the import read; `lang` is a local read-request option and is not stored.
