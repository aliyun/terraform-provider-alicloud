---
subcategory: "Live"
layout: "alicloud"
page_title: "Alicloud: alicloud_live_live_snapshot_notify_config"
description: |-
  Provides an Alicloud Live snapshot notify config resource.
---

# alicloud_live_live_snapshot_notify_config

Provides a Live snapshot notify config resource.

For information about Live snapshot notify config and how to use it, see [What is AddLiveSnapshotNotifyConfig](https://next.api.alibabacloud.com/document/live/2016-11-01/AddLiveSnapshotNotifyConfig).

-> **NOTE:** Available since v2.9.0. Using `notify_auth_key` requires Terraform 1.11 or later because it is write-only.

## Example Usage

Basic Usage

```terraform
variable "domain_name" {
  default = "demo.alicloud.com"
}

resource "alicloud_live_domain" "default" {
  domain_type = "liveVideo"
  domain_name = var.domain_name
  region      = "cn-shanghai"
}

resource "alicloud_live_live_snapshot_notify_config" "default" {
  domain_name = alicloud_live_domain.default.domain_name
  notify_url  = "https://example.com/snapshot/notify"
  region_id   = "cn-shanghai"
}
```

## Argument Reference

The following arguments are supported:

* `domain_name` - (Required, ForceNew, String) The streaming domain name. Changing this parameter will create a new resource.
* `notify_url` - (Required, String) The callback URL. It must be a valid URL no longer than 500 characters, and its domain must be publicly resolvable.
* `notify_req_auth` - (Optional, Computed, String) The callback authentication switch. Valid values: `yes` and `no`. Defaults to `no`. When set to `yes`, `notify_auth_key` is required if no key is stored.
* `notify_auth_key` - (Optional, WriteOnly, Sensitive, String) The callback authentication key. It must be 16 to 32 letters or digits. Required when `notify_req_auth` is `yes` and no key is stored. The value is sent to the API but is not stored in plan or state artifacts. Increment `notify_auth_key_version` together with a new value to rotate the key.
* `notify_auth_key_version` - (Optional, Computed, Int) The local generation of the callback authentication key. It defaults to `1`. Increment it together with a new `notify_auth_key` to rotate the key; omit it to retain the current service-side key. This local trigger is not returned by the API and is ignored during import verification.
* `region_id` - (Optional, ForceNew, Computed, String) The region ID. Defaults to `cn-shanghai`. Changing this parameter will create a new resource.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource supplied above. The ID is the same as `domain_name`.
* `notify_auth_key_present` - (Computed, Boolean) Whether the service currently stores an authentication key. This non-sensitive marker is refreshed from the API without storing the key in Terraform state.

## Timeouts

The `timeouts` block supports `create`, `read`, `update`, and `delete`. Each value is a duration string such as `10m`; the default for every operation is `5m`.

## Import

Live snapshot notify config can be imported using the domain name, or `region_id,domain_name` when the config is not in the default `cn-shanghai` region, e.g.

```shell
$ terraform import alicloud_live_live_snapshot_notify_config.example <domain_name>
$ terraform import alicloud_live_live_snapshot_notify_config.example <region_id>,<domain_name>
```
